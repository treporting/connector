// Package client does the single requests of connector-jira to JIRA, Jira
// Cloud over its REST API 3 or a Jira Data Center over its REST API 2: the
// projects, the versions of a project, the issues of a project or of a
// version, an issue with every field, the changes of an issue, and the
// versions the system answers with.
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
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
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

// retries is how often a request the system answers 401 or 5xx is made in
// all.
const retries = 3

// rateLimitRetries is how often a request the system answers 429 is asked
// again at most.
const rateLimitRetries = 4

// firstRateLimitWait is the wait after the first 429 where the answer asks
// for none.
const firstRateLimitWait = time.Second

// sleep waits; a test sets it to keep the waits instead.
var sleep = time.Sleep

// jitter is a random share of a wait, up to a fifth of it; a test sets it.
var jitter = func(wait time.Duration) time.Duration {
	return rand.N(wait/5 + 1) //nolint:gosec // G404: spreads the waits of clients apart, no secret
}

// the fields of an issue the client asks for: its type, its summary, the date
// of its last change
const issueFields = "issuetype,summary,updated"

type Jira struct {
	BaseUrl string
	ApiPath string
	Client  *http.Client
	Auth    *Auth
	Verbose bool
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

// Open is the client of the Jira a repository url names, and the key of its
// project: <site>/projects/<key> of Jira Cloud, <host>/projects/<key> of a
// Data Center, as a browser shows a project, e.g.
// https://issues.apache.org/jira/projects/SVN; what follows the key, e.g.
// /issues, is the browser's own. A url that names no project is an error.
//
// @implements SR_24@1.1.1
func Open(repositoryURL string, login string, token string, insecureSkipVerify bool) (*Jira, string, error) {

	parsed, err := url.Parse(repositoryURL)
	if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
		if at := strings.Index(parsed.Path, projectsPath); at >= 0 {
			key := strings.Split(parsed.Path[at+len(projectsPath):], "/")[0]
			if key != "" {
				base := parsed.Scheme + "://" + parsed.Host + parsed.Path[:at]
				return NewJiraClient(base, login, token, false, insecureSkipVerify), key, nil
			}
		}
	}
	return nil, "", fmt.Errorf("JIRA url %q names no project: <site>%s<key> on Jira Cloud, <host>%s<key> of a Data Center",
		repositoryURL, projectsPath, projectsPath)
}

// projectsPath is where the url of a project names its key.
const projectsPath = "/projects/"

// api is the url of a path of the REST API.
func (c *Jira) api(path string) string {
	return c.BaseUrl + c.ApiPath + path
}

// failed prints why a request failed, for the log, and answers it as the
// error.
func failed(err error) error {
	fmt.Println(". error: " + err.Error())
	return err
}

// buildAndExecRequest sends a request with the login, and answers its body;
// the error where it failed: the url, and the status and the first 200
// characters of an answer with an error, or what the network said. A request
// answered 401 or 5xx is made three times in all, one second longer apart
// each time. It keeps to the rate limit of the system: a request answered 429
// is asked again, four times at most, after as long as the answer asks, or
// else twice as long as the time before, from one second on, each wait up to
// a fifth longer at random; where an answer says no request is left, the next
// waits as long as it asks. No wait goes past the deadline of the transport.
//
// @implements SR_1@1.1.1, SR_2@1.1.1, SR_3@1.1.1, SR_4@2.1.1, SR_19@1.1.1, SR_20@1.1.1
func (c *Jira) buildAndExecRequest(method string, url string, accept string) ([]byte, error) {
	if c.Verbose {
		fmt.Println(". jira.buildAndExecRequest .. url = " + url)
	}

	attempt, limited := 1, 0
	var previous time.Duration
	for {
		resp, contents, err := c.send(method, url, accept)
		if err != nil {
			return nil, err
		}
		status := resp.StatusCode
		switch {
		case status == http.StatusTooManyRequests && limited < rateLimitRetries:
			wait := askedWait(resp.Header)
			if wait <= 0 {
				wait = firstRateLimitWait
				if previous > 0 {
					wait = 2 * previous
				}
			}
			previous = wait
			wait += jitter(wait)
			if !c.mayWait(wait) {
				return nil, failed(answerError(method, url, resp, contents))
			}
			limited++
			fmt.Printf(".. asked again after %v, attempt %d of %d: %s\n", wait, limited, rateLimitRetries, url)
			sleep(wait)
			continue
		case (status == http.StatusUnauthorized || status >= 500) && attempt < retries:
			wait := time.Duration(attempt) * time.Second
			if c.mayWait(wait) {
				attempt++
				fmt.Printf(".. asked again, attempt %d of %d: %s\n", attempt, retries, url)
				sleep(wait)
				continue
			}
		}
		if status != http.StatusTooManyRequests && resp.Header.Get("X-RateLimit-Remaining") == "0" {
			if wait := askedWait(resp.Header); wait > 0 && c.mayWait(wait) {
				fmt.Printf(".. no request left, waiting %v: %s\n", wait, url)
				sleep(wait)
			}
		}
		if status < 200 || status > 299 {
			return nil, failed(answerError(method, url, resp, contents))
		}
		return contents, nil
	}
}

// AnswerError is a request the system answered with an error: its method, its
// url, its status and the first 200 characters of the answer.
type AnswerError struct {
	Method, URL, Status string
	StatusCode          int
	Detail              string
}

func (e *AnswerError) Error() string {
	return e.Method + " " + e.URL + " answered " + e.Status + ": " + e.Detail
}

// NotHeld is whether an error is the answer that the system holds nothing
// at the url asked, 404.
func NotHeld(err error) bool {
	var answer *AnswerError
	return errors.As(err, &answer) && answer.StatusCode == http.StatusNotFound
}

// answerError is an answer with an error, with the first 200 characters of
// its body.
func answerError(method string, url string, resp *http.Response, contents []byte) error {
	//	the first 200 characters, not bytes: a cut in a character would leave
	//	half of it
	detail := string(contents)
	if runes := []rune(detail); len(runes) > 200 {
		detail = string(runes[:200]) + " .."
	}
	return &AnswerError{Method: method, URL: url, Status: resp.Status, StatusCode: resp.StatusCode,
		Detail: strings.TrimSpace(detail)}
}

// askedWait is how long an answer asks to wait before the next request: the
// seconds or the date of Retry-After, or else the date of X-RateLimit-Reset;
// none where it names neither, or a time gone.
func askedWait(header http.Header) time.Duration {
	if after := header.Get("Retry-After"); after != "" {
		if seconds, err := strconv.Atoi(after); err == nil {
			return time.Duration(seconds) * time.Second
		}
		if date, err := http.ParseTime(after); err == nil {
			return time.Until(date)
		}
	}
	if reset, err := time.Parse(time.RFC3339, header.Get("X-RateLimit-Reset")); err == nil {
		return time.Until(reset)
	}
	return 0
}

// mayWait is whether a wait ends before the deadline the transport of the
// client keeps, where it keeps one, e.g. the budget of a handler of
// reporter-connector: a wait past it would only end in a request refused.
func (c *Jira) mayWait(wait time.Duration) bool {
	bounded, keeps := c.Client.Transport.(interface{ Deadline() time.Time })
	return !keeps || time.Now().Add(wait).Before(bounded.Deadline())
}

// send makes one request with the login, and answers the answer and its body;
// the error where the network failed.
func (c *Jira) send(method string, url string, accept string) (*http.Response, []byte, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, nil, failed(fmt.Errorf("%s %s: %w", method, url, err))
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
		return nil, nil, failed(fmt.Errorf("%s %s: %w", method, url, err))
	}
	defer func() { _ = resp.Body.Close() }()
	contents, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, failed(fmt.Errorf("reading the answer of %s %s: %w", method, url, err))
	}
	return resp, contents, nil
}

// get decodes the answer of a GET into answer.
func (c *Jira) get(url string, answer any) error {
	contents, err := c.buildAndExecRequest("GET", url, "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(contents, answer); err != nil {
		return failed(fmt.Errorf("reading the answer of GET %s: %w", url, err))
	}
	return nil
}

// values reads every page of a list that names whether it is the last and
// the url of the next one.
func values[T any](c *Jira, url string) ([]T, error) {

	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	var all []T
	next := url + sep + "maxResults=" + strconv.Itoa(pageSize)
	for next != "" {
		var page pageOfValues[T]
		if err := c.get(next, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Values...)
		next = ""
		if !page.IsLast && page.NextPage != "" && len(page.Values) > 0 {
			next = page.NextPage
		}
	}
	return all, nil
}

// GetServerInfo asks the system, each time it is called, whether it answers
// and with which versions: the server as it names itself in its server info,
// or in its manifest where it does not answer that, and the REST API the
// client speaks; where neither answers, the error of the server info.
//
// @implements SR_7@1.1.1
func (c *Jira) GetServerInfo() (JiraServerInfo, error) {

	restAPI := c.ApiPath[strings.LastIndex(c.ApiPath, "/")+1:]
	var info JiraServerInfo
	failure := c.get(c.api("/serverInfo"), &info)
	if failure == nil {
		info.Status = "ok"
		info.RestAPI = restAPI
		return info, nil
	}
	info = JiraServerInfo{Status: "connection error", RestAPI: restAPI}
	url := c.BaseUrl + "/rest/applinks/1.0/manifest"
	contents, err := c.buildAndExecRequest("GET", url, "application/xml")
	if err != nil {
		return info, failure
	}
	if err := xml.Unmarshal(contents, &info); err != nil {
		//	printed for the log; the error answered is that of the server info
		_ = failed(fmt.Errorf("reading the answer of GET %s: %w", url, err))
		return info, failure
	}
	info.Status = "ok"
	info.BaseUrl = c.BaseUrl
	return info, nil
}

// GetProjects lists the projects the access sees: of a Data Center in one
// answer, of Jira Cloud every page.
//
// @implements SR_12@1.1.1
func (c *Jira) GetProjects() ([]JiraProject, error) {
	if c.Cloud {
		return values[JiraProject](c, c.api("/project/search"))
	}
	var projects []JiraProject
	if err := c.get(c.api("/project"), &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

// GetVersions lists the versions of a project, every page, each with its id,
// its name, its release date and whether it is released, oldest first by that
// date; a version without one after those with one, as Jira orders them.
//
// @implements SR_8@1.1.1
func (c *Jira) GetVersions(projectKey string) ([]IssueVersion, error) {
	versions, err := values[IssueVersion](c, c.api("/project/"+url.PathEscape(projectKey)+"/version"))
	if err != nil {
		return nil, err
	}
	sort.SliceStable(versions, func(i, j int) bool {
		a, b := versions[i].ReleaseDate, versions[j].ReleaseDate
		if a == "" || b == "" {
			return a != "" && b == ""
		}
		return a < b
	})
	return versions, nil
}

// GetComponents lists the components of a project, each with its id, its
// name, its description, whether it is archived where Jira names it, and its
// assignee; in one answer, on both.
//
// @implements SR_18@1.1.1
func (c *Jira) GetComponents(projectKey string) ([]IssueComponent, error) {
	var components []IssueComponent
	if err := c.get(c.api("/project/"+url.PathEscape(projectKey)+"/components"), &components); err != nil {
		return nil, err
	}
	return components, nil
}

// GetIssues lists the issues of a project, every page, each with its key, its
// type, its summary and the date of its last change.
//
// @implements SR_13@1.1.1
func (c *Jira) GetIssues(projectKey string) ([]Issue, error) {
	return c.search("project = " + quote(projectKey))
}

// GetIssuesByVersion lists the issues fixed in a version of a project, every
// page, each with its key and the date of its last change; the version named
// by its name or its id.
//
// @implements SR_11@1.1.1
func (c *Jira) GetIssuesByVersion(projectKey string, version string) ([]Issue, error) {
	return c.search("project = " + quote(projectKey) + " AND fixVersion = " + quote(version))
}

// quote is a value of JQL in quotes, a quote or a backslash in it escaped.
func quote(value string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`
}

// search lists the issues a JQL finds, every page: a Data Center pages by
// start, several pages at once, Jira Cloud by the token of the next page.
func (c *Jira) search(jql string) ([]Issue, error) {

	if !c.Cloud {
		return c.searchParallel(jql)
	}

	var issues []Issue
	next := c.api("/search/jql?jql=" + url.QueryEscape(jql) + "&fields=" + issueFields + "&maxResults=" + strconv.Itoa(pageSize))
	token := ""
	for {
		var page searchCloud
		at := next
		if token != "" {
			at += "&nextPageToken=" + url.QueryEscape(token)
		}
		if err := c.get(at, &page); err != nil {
			return nil, err
		}
		issues = append(issues, page.Issues...)
		if page.IsLast || page.NextPageToken == "" || len(page.Issues) == 0 {
			return issues, nil
		}
		token = page.NextPageToken
	}
}

// workers is how many requests the parallel reading of issues asks at once.
const workers = 4

// searchParallel lists the issues a JQL finds on a Data Center, every page:
// the first alone, as it names how many issues there are, the others by four
// requests at once, and all put in their order; the error of the first page
// that failed. Jira Cloud names the next page only with the one before, so
// its pages are read one after the other.
//
// @implements SR_21@1.1.1
func (c *Jira) searchParallel(jql string) ([]Issue, error) {

	at := func(start int) string {
		return c.api("/search?jql=" + url.QueryEscape(jql) + "&fields=" + issueFields +
			"&startAt=" + strconv.Itoa(start) + "&maxResults=" + strconv.Itoa(pageSize))
	}
	var first searchDataCenter
	if err := c.get(at(0), &first); err != nil {
		return nil, err
	}
	size := len(first.Issues)
	if size == 0 || size >= first.Total {
		return first.Issues, nil
	}
	pages := make([][]Issue, (first.Total+size-1)/size)
	failures := make([]error, len(pages))
	pages[0] = first.Issues
	starts := make(chan int)
	var wait sync.WaitGroup
	for range workers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for page := range starts {
				var answer searchDataCenter
				failures[page] = c.get(at(page*size), &answer)
				pages[page] = answer.Issues
			}
		}()
	}
	for page := 1; page < len(pages); page++ {
		starts <- page
	}
	close(starts)
	wait.Wait()
	var issues []Issue
	for page := range pages {
		if failures[page] != nil {
			return nil, failures[page]
		}
		issues = append(issues, pages[page]...)
	}
	return issues, nil
}

// GetChanges lists the changes of an issue, each with its author, its date
// and the fields it changed, from what to what: of Jira Cloud every page, of a
// Data Center all it holds with the issue.
//
// @implements SR_15@1.1.1
func (c *Jira) GetChanges(issueKey string) ([]IssueChange, error) {
	if c.Cloud {
		return values[IssueChange](c, c.api("/issue/"+url.PathEscape(issueKey)+"/changelog"))
	}
	var issue struct {
		Changelog struct {
			Total     int           `json:"total"`
			Histories []IssueChange `json:"histories"`
		} `json:"changelog"`
	}
	if err := c.get(c.api("/issue/"+url.PathEscape(issueKey)+"?expand=changelog&fields=updated"), &issue); err != nil {
		return nil, err
	}
	if issue.Changelog.Total > len(issue.Changelog.Histories) {
		fmt.Println(". error: issue " + issueKey + " answered " + strconv.Itoa(len(issue.Changelog.Histories)) +
			" of its " + strconv.Itoa(issue.Changelog.Total) + " changes")
	}
	return issue.Changelog.Histories, nil
}

// GetProject is the project of a key; a project Jira does not hold is an
// error with its key.
//
// @implements SR_10@1.1.1
func (c *Jira) GetProject(projectKey string) (JiraProject, error) {
	var project JiraProject
	if err := c.get(c.api("/project/"+url.PathEscape(projectKey)), &project); err != nil {
		if NotHeld(err) {
			return JiraProject{}, fmt.Errorf("%s holds no project %s: %w", c.BaseUrl, projectKey, err)
		}
		return JiraProject{}, err
	}
	return project, nil
}

// GetVersion is the version of a project a run names, by its id or else by
// its name, with its release date; a project or a version Jira does not hold
// is an error with the project and the name or the id.
//
// @implements SR_9@1.1.1, SR_10@1.1.1
func (c *Jira) GetVersion(projectKey string, version string) (IssueVersion, error) {

	versions, err := c.GetVersions(projectKey)
	if err != nil {
		if NotHeld(err) {
			return IssueVersion{}, fmt.Errorf("%s holds no project %s: %w", c.BaseUrl, projectKey, err)
		}
		return IssueVersion{}, err
	}
	for _, v := range versions {
		if v.ID == version {
			return v, nil
		}
	}
	for _, v := range versions {
		if v.Name == version {
			return v, nil
		}
	}
	return IssueVersion{}, fmt.Errorf("the project %s of %s holds no version %s", projectKey, c.BaseUrl, version)
}

// GetIssue is an issue as Jira answers it, byte for byte: its key and every
// field it has, those the customer made among them, unmapped; its links to
// other issues among them, each with its type, its direction and the key of
// the issue it points to, and the parent of a subtask.
//
// @implements SR_22@1.1.1, SR_23@1.1.1
func (c *Jira) GetIssue(issueKey string) ([]byte, error) {
	return c.buildAndExecRequest("GET", c.api("/issue/"+url.PathEscape(issueKey)+"?fields=*all"), "application/json")
}
