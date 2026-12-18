// Package client does the single requests of connector-jira to JIRA, Jira
// Cloud over its REST API 3 or a Jira Data Center over its REST API 2: the
// projects, the versions of a project, the issues of a project or of a
// version, the changes of an issue, and the versions the system answers with.
//
// Which of the two it is the client takes from the url: <site>.atlassian.net
// is Jira Cloud, any other host a Data Center. Every answer comes in one shape
// for both.
package client

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// the REST APIs the client speaks
const (
	dataCenterAPI = "2"
	cloudAPI      = "3"
)

// the hosts of Jira Cloud end in it
const cloudHost = ".atlassian.net"

// pageSize is how many values one page of a list asks for.
const pageSize = 100

// the fields of an issue the client asks for: its type, its summary, the date
// of its last change
const issueFields = "issuetype,summary,updated"

type Jira struct {
	BaseUrl string
	ApiPath string
	Client  *http.Client
	Auth    *Auth
	Verbose bool
	// LastError is the last request that failed, and why: its url, and the
	// status and the first 200 characters of the answer, or what the network
	// said; nil where none failed.
	LastError error
	// Jira Cloud, REST API 3; otherwise a Data Center, REST API 2
	Cloud bool
}

type Auth struct {
	Login string
	Token string
}

// NewJiraClient is the client of the system at its url, <site> of Jira Cloud
// or <host> of a Data Center, with the user and the token of the access: both
// as a basic login, the token alone - a personal access token of a Data
// Center - as a bearer; the certificate is checked unless insecureSkipVerify.
//
// @implements SR_1@1.1.1, SR_6@1.1.1
func NewJiraClient(baseUrl string, login string, token string, verbose bool, insecureSkipVerify bool) *Jira {
	if verbose {
		fmt.Println(". JiraClient v2.0")
	}
	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			//nolint:gosec // G402: off by default; the access asks for it for a server with its own certificate
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
		},
	}
	baseUrl = strings.TrimSuffix(baseUrl, "/")
	cloud := isCloud(baseUrl)
	api := dataCenterAPI
	if cloud {
		api = cloudAPI
	}
	return &Jira{
		BaseUrl: baseUrl,
		ApiPath: "/rest/api/" + api,
		Client:  client,
		Auth:    &Auth{Login: login, Token: token},
		Verbose: verbose,
		Cloud:   cloud,
	}
}

// isCloud is whether the url names a site of Jira Cloud.
//
// @implements SR_1@1.1.1
func isCloud(baseUrl string) bool {
	parsed, err := url.Parse(baseUrl)
	return err == nil && strings.HasSuffix(strings.ToLower(parsed.Hostname()), cloudHost)
}

// api is the url of a path of the REST API.
func (c *Jira) api(path string) string {
	return c.BaseUrl + c.ApiPath + path
}

// failed keeps why a request failed as the last error, prints it, and
// answers nothing.
//
// @implements SR_3@1.1.1
func (c *Jira) failed(err error) []byte {
	c.LastError = err
	fmt.Println(". error: " + err.Error())
	return nil
}

// buildAndExecRequest sends a request with the login, and answers its body;
// nil where it failed or the system answered with an error, the reason
// printed.
//
// @implements SR_1@1.1.1, SR_2@1.1.1, SR_3@1.1.1
func (c *Jira) buildAndExecRequest(method string, url string, accept string) []byte {
	if c.Verbose {
		fmt.Println(". jira.buildAndExecRequest .. url = " + url)
	}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return c.failed(fmt.Errorf("%s: %w", url, err))
	}
	//	no access, no login: an empty one is refused where reading is open
	switch {
	case c.Auth.Login != "":
		a := c.Auth.Login + ":" + c.Auth.Token
		req.Header.Add("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(a)))
	case c.Auth.Token != "":
		req.Header.Add("Authorization", "Bearer "+c.Auth.Token)
	}
	req.Header.Set("Accept", accept)

	resp, err := c.Client.Do(req)
	if err != nil {
		return c.failed(fmt.Errorf("%s: %w", url, err))
	}
	defer func() { _ = resp.Body.Close() }()
	contents, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.failed(fmt.Errorf("reading the answer from %s: %w", url, err))
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		//	the first 200 characters, not bytes: a cut in a character would
		//	leave half of it
		detail := string(contents)
		if runes := []rune(detail); len(runes) > 200 {
			detail = string(runes[:200]) + " .."
		}
		return c.failed(fmt.Errorf("%s answered %s: %s", url, resp.Status, detail))
	}
	return contents
}

// get decodes the answer of a GET into answer; false where there is none.
func (c *Jira) get(url string, answer any) bool {
	contents := c.buildAndExecRequest("GET", url, "application/json")
	if contents == nil {
		return false
	}
	if err := json.Unmarshal(contents, answer); err != nil {
		c.failed(fmt.Errorf("reading the answer from %s: %w", url, err))
		return false
	}
	return true
}

// values reads every page of a list that names whether it is the last and
// the url of the next one.
func values[T any](c *Jira, url string) []T {

	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	var all []T
	next := url + sep + "maxResults=" + strconv.Itoa(pageSize)
	for next != "" {
		var page pageOfValues[T]
		if !c.get(next, &page) {
			break
		}
		all = append(all, page.Values...)
		next = ""
		if !page.IsLast && page.NextPage != "" && len(page.Values) > 0 {
			next = page.NextPage
		}
	}
	return all
}

// GetServerInfo asks the system, each time it is called, whether it answers
// and with which versions: the server as it names itself in its server info,
// or in its manifest where it does not answer that, and the REST API the
// client speaks.
//
// @implements SR_7@1.1.1
func (c *Jira) GetServerInfo() JiraServerInfo {

	restAPI := c.ApiPath[strings.LastIndex(c.ApiPath, "/")+1:]
	var info JiraServerInfo
	if c.get(c.api("/serverInfo"), &info) {
		info.Status = "ok"
		info.RestAPI = restAPI
		return info
	}
	info = JiraServerInfo{Status: "connection error", RestAPI: restAPI}
	url := c.BaseUrl + "/rest/applinks/1.0/manifest"
	contents := c.buildAndExecRequest("GET", url, "application/xml")
	if contents == nil {
		return info
	}
	if err := xml.Unmarshal(contents, &info); err != nil {
		c.failed(fmt.Errorf("reading the answer from %s: %w", url, err))
		return info
	}
	//	the server info failed, the manifest answered: no failure is left
	c.LastError = nil
	info.Status = "ok"
	info.BaseUrl = c.BaseUrl
	return info
}

// GetProjects lists the projects the access sees: of a Data Center in one
// answer, of Jira Cloud every page.
//
// @implements SR_12@1.1.1
func (c *Jira) GetProjects() []JiraProject {
	if c.Cloud {
		return values[JiraProject](c, c.api("/project/search"))
	}
	var projects []JiraProject
	c.get(c.api("/project"), &projects)
	return projects
}

// GetVersions lists the versions of a project, every page, each with its id,
// its name, its release date and whether it is released, oldest first by that
// date; a version without one after those with one, as Jira orders them.
//
// @implements SR_8@1.1.1
func (c *Jira) GetVersions(projectKey string) []IssueVersion {
	versions := values[IssueVersion](c, c.api("/project/"+url.PathEscape(projectKey)+"/version"))
	sort.SliceStable(versions, func(i, j int) bool {
		a, b := versions[i].ReleaseDate, versions[j].ReleaseDate
		if a == "" || b == "" {
			return a != "" && b == ""
		}
		return a < b
	})
	return versions
}

// GetComponents lists the components of a project, each with its id, its
// name, its description, whether it is archived where Jira names it, and its
// assignee; in one answer, on both.
//
// @implements SR_18@1.1.1
func (c *Jira) GetComponents(projectKey string) []IssueComponent {
	var components []IssueComponent
	c.get(c.api("/project/"+url.PathEscape(projectKey)+"/components"), &components)
	return components
}

// GetIssues lists the issues of a project, every page, each with its key, its
// type, its summary and the date of its last change; in parallel, the pages
// of a Data Center are asked by several requests at once.
//
// @implements SR_13@1.1.1
func (c *Jira) GetIssues(projectKey string, parallel bool) []Issue {
	jql := "project = " + quote(projectKey)
	if parallel && !c.Cloud {
		return c.searchParallel(jql)
	}
	return c.search(jql)
}

// GetIssuesByVersion lists the issues fixed in a version of a project, every
// page, each with its key and the date of its last change; the version named
// by its name or its id.
//
// @implements SR_11@1.1.1
func (c *Jira) GetIssuesByVersion(projectKey string, version string) []Issue {
	return c.search("project = " + quote(projectKey) + " AND fixVersion = " + quote(version))
}

// quote is a value of JQL in quotes, a quote or a backslash in it escaped.
func quote(value string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`
}

// search lists the issues a JQL finds, every page: a Data Center pages by
// start, Jira Cloud by the token of the next page.
func (c *Jira) search(jql string) []Issue {

	var issues []Issue
	if c.Cloud {
		next := c.api("/search/jql?jql=" + url.QueryEscape(jql) + "&fields=" + issueFields + "&maxResults=" + strconv.Itoa(pageSize))
		token := ""
		for {
			var page searchCloud
			at := next
			if token != "" {
				at += "&nextPageToken=" + url.QueryEscape(token)
			}
			if !c.get(at, &page) {
				return issues
			}
			issues = append(issues, page.Issues...)
			if page.IsLast || page.NextPageToken == "" || len(page.Issues) == 0 {
				return issues
			}
			token = page.NextPageToken
		}
	}
	for start := 0; ; {
		var page searchDataCenter
		if !c.get(c.api("/search?jql="+url.QueryEscape(jql)+"&fields="+issueFields+
			"&startAt="+strconv.Itoa(start)+"&maxResults="+strconv.Itoa(pageSize)), &page) {
			return issues
		}
		issues = append(issues, page.Issues...)
		start += len(page.Issues)
		if len(page.Issues) == 0 || start >= page.Total {
			return issues
		}
	}
}

// workers is how many requests the parallel reading of issues asks at once.
const workers = 4

// searchParallel lists the issues a JQL finds on a Data Center, every page,
// the pages after the first asked by several requests at once and put in
// their order. Jira Cloud names the next page only with the one before, so
// its pages are read one after the other.
func (c *Jira) searchParallel(jql string) []Issue {

	at := func(start int) string {
		return c.api("/search?jql=" + url.QueryEscape(jql) + "&fields=" + issueFields +
			"&startAt=" + strconv.Itoa(start) + "&maxResults=" + strconv.Itoa(pageSize))
	}
	var first searchDataCenter
	if !c.get(at(0), &first) {
		return nil
	}
	size := len(first.Issues)
	if size == 0 || size >= first.Total {
		return first.Issues
	}
	pages := make([][]Issue, (first.Total+size-1)/size)
	pages[0] = first.Issues
	starts := make(chan int)
	var wait sync.WaitGroup
	for range workers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for page := range starts {
				var answer searchDataCenter
				if c.get(at(page*size), &answer) {
					pages[page] = answer.Issues
				}
			}
		}()
	}
	for page := 1; page < len(pages); page++ {
		starts <- page
	}
	close(starts)
	wait.Wait()
	var issues []Issue
	for _, page := range pages {
		issues = append(issues, page...)
	}
	return issues
}

// GetChanges lists the changes of an issue, each with its author, its date
// and the fields it changed, from what to what: of Jira Cloud every page, of a
// Data Center all it holds with the issue.
//
// @implements SR_15@1.1.1
func (c *Jira) GetChanges(issueKey string) []IssueChange {
	if c.Cloud {
		return values[IssueChange](c, c.api("/issue/"+url.PathEscape(issueKey)+"/changelog"))
	}
	var issue struct {
		Changelog struct {
			Total     int           `json:"total"`
			Histories []IssueChange `json:"histories"`
		} `json:"changelog"`
	}
	if !c.get(c.api("/issue/"+url.PathEscape(issueKey)+"?expand=changelog&fields=updated"), &issue) {
		return nil
	}
	if issue.Changelog.Total > len(issue.Changelog.Histories) {
		fmt.Println(". error: issue " + issueKey + " answered " + strconv.Itoa(len(issue.Changelog.Histories)) +
			" of its " + strconv.Itoa(issue.Changelog.Total) + " changes")
	}
	return issue.Changelog.Histories
}
