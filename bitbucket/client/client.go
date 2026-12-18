// Package client does the single requests of connector-bitbucket to
// BITBUCKET, over either of its two REST APIs - 1.0 of a Bitbucket Data
// Center, 2.0 of Bitbucket Cloud - with basic authentication: the projects or
// workspaces, the repositories of one, the branches and the tags of a
// repository, the commits of a branch with the files each changed, the files
// changed between two commits, and the versions the system answers with.
//
// Which API it speaks it takes from the url: <host>/rest/api/1.0 is a Data
// Center, <api>/2.0 Bitbucket Cloud. Every answer comes in one shape for
// both, that of a Data Center.
package client

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// the paths of the two REST APIs
const (
	dataCenterAPI = "/rest/api/1.0"
	cloudAPI      = "/2.0"
)

// pageSize is how many values one page of a list asks for.
const pageSize = 100

type Bitbucket struct {
	BaseUrl string
	ApiPath string
	Client  *http.Client
	Auth    *Auth
	Verbose bool
	// LastError is the last request that failed, and why: its url, and the
	// status and the first 200 characters of the answer, or what the network
	// said; nil where none failed.
	LastError error
	// Bitbucket Cloud, REST API 2.0; otherwise a Data Center, REST API 1.0
	Cloud bool
}
type Auth struct {
	Login          string
	Password       string
	SessionCookies []*http.Cookie
}

// Repository is a repository the url of which names it: its workspace or
// project, and its slug.
type Repository struct {
	Owner string
	Slug  string
}

// NewBitbucketClient is the client of the system at baseUrl, its REST API at
// apiPath - /rest/api/1.0 of a Data Center, /2.0 of Bitbucket Cloud - with the
// user and the token of the access; the certificate is checked unless
// insecureSkipVerify.
//
// @implements SR_1@1.1.1, SR_6@1.1.1
func NewBitbucketClient(baseUrl string, apiPath string, login string, passw string, verbose bool, insecureSkipVerify bool) *Bitbucket {
	if verbose {
		fmt.Println(".BitbucketClient v1.4")
	}
	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			//nolint:gosec // G402: off by default; the access asks for it for a server with its own certificate
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
		},
	}
	apiPath = strings.TrimSuffix(apiPath, "/")
	return &Bitbucket{
		BaseUrl: strings.TrimSuffix(baseUrl, "/"),
		ApiPath: apiPath,
		Client:  client,
		Auth:    &Auth{Login: login, Password: passw},
		Verbose: verbose,
		Cloud:   strings.HasSuffix(apiPath, cloudAPI),
	}
}

// Open is the client of the repository at its url and the repository it
// names: <api>/2.0/repositories/<workspace>/<repository> on Bitbucket Cloud,
// <host>/rest/api/1.0/projects/<project>/repos/<repository> on a Data Center.
// The url says which REST API the client speaks.
//
// @implements SR_1@1.1.1
func Open(repositoryURL string, login string, token string, insecureSkipVerify bool) (*Bitbucket, Repository, error) {

	parsed, err := url.Parse(repositoryURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, Repository{}, fmt.Errorf("BITBUCKET url %q names no repository", repositoryURL)
	}
	path := strings.TrimSuffix(parsed.Path, "/")
	for _, form := range []struct{ api, owners, repos string }{
		{cloudAPI, "/repositories/", ""},
		{dataCenterAPI, "/projects/", "/repos/"},
	} {
		at := strings.Index(path, form.api+form.owners)
		if at < 0 {
			continue
		}
		rest := strings.Split(path[at+len(form.api+form.owners):], "/")
		var owner, slug string
		switch {
		case form.repos == "" && len(rest) == 2:
			owner, slug = rest[0], rest[1]
		case form.repos != "" && len(rest) == 3 && "/"+rest[1]+"/" == form.repos:
			owner, slug = rest[0], rest[2]
		default:
			return nil, Repository{}, fmt.Errorf("BITBUCKET url %q names no repository: %s", repositoryURL, form.api+form.owners+"<owner>"+form.repos+"<repository>")
		}
		base := parsed.Scheme + "://" + parsed.Host + path[:at]
		return NewBitbucketClient(base, form.api, login, token, false, insecureSkipVerify), Repository{Owner: owner, Slug: slug}, nil
	}
	return nil, Repository{}, fmt.Errorf("BITBUCKET url %q names neither %s/repositories/<workspace>/<repository> nor %s/projects/<project>/repos/<repository>",
		repositoryURL, cloudAPI, dataCenterAPI)
}

// api is the url of a path of the REST API.
func (c *Bitbucket) api(path string) string {
	return c.BaseUrl + c.ApiPath + path
}

// keepCookies keeps the cookies an answer set: a cookie set anew replaces the
// one of its name, the others stay.
//
// @implements SR_5@1.1.1
func (c *Bitbucket) keepCookies(set []*http.Cookie) {
	for _, cookie := range set {
		replaced := false
		for i, kept := range c.Auth.SessionCookies {
			if kept.Name == cookie.Name {
				c.Auth.SessionCookies[i] = cookie
				replaced = true
			}
		}
		if !replaced {
			c.Auth.SessionCookies = append(c.Auth.SessionCookies, cookie)
		}
	}
}

// failed keeps why a request failed as the last error, prints it, and
// answers nothing.
//
// @implements SR_3@1.1.1
func (c *Bitbucket) failed(err error) []byte {
	c.LastError = err
	fmt.Println(". error: " + err.Error())
	return nil
}

// buildAndExecRequest sends a request with the login and the cookies the
// system set, and answers its body; nil where it failed or the system
// answered with an error, the reason printed.
//
// @implements SR_2@1.1.1, SR_5@1.1.1, SR_3@1.1.1
func (c *Bitbucket) buildAndExecRequest(method string, url string) []byte {
	if c.Verbose {
		fmt.Println(". bitbucket.buildAndExecRequest .. url = " + url)
	}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return c.failed(fmt.Errorf("%s: %w", url, err))
	}
	for i := range c.Auth.SessionCookies {
		req.AddCookie(c.Auth.SessionCookies[i])
	}
	//	no access, no login: an empty one is refused where reading is open
	if c.Auth.Login != "" || c.Auth.Password != "" {
		a := c.Auth.Login + ":" + c.Auth.Password
		req.Header.Add("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(a)))
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return c.failed(fmt.Errorf("%s: %w", url, err))
	}
	defer func() { _ = resp.Body.Close() }()
	contents, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.failed(fmt.Errorf("reading the answer from %s: %w", url, err))
	}
	c.keepCookies(resp.Cookies())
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
func (c *Bitbucket) get(url string, answer any) bool {
	contents := c.buildAndExecRequest("GET", url)
	if contents == nil {
		return false
	}
	if err := json.Unmarshal(contents, answer); err != nil {
		c.failed(fmt.Errorf("reading the answer from %s: %w", url, err))
		return false
	}
	return true
}

// list hands each value of a list to each, page by page to the end, or until
// each says stop: a Data Center pages by start and nextPageStart, Bitbucket
// Cloud by the url of the next page.
func (c *Bitbucket) list(url string, each func(json.RawMessage) bool) {

	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	if c.Cloud {
		next := url + sep + "pagelen=" + strconv.Itoa(pageSize)
		for next != "" {
			var page pageCloud
			if !c.get(next, &page) {
				return
			}
			for _, value := range page.Values {
				if !each(value) {
					return
				}
			}
			next = page.Next
		}
		return
	}
	start := 0
	for {
		var page pageDataCenter
		if !c.get(url+sep+"limit="+strconv.Itoa(pageSize)+"&start="+strconv.Itoa(start), &page) {
			return
		}
		for _, value := range page.Values {
			if !each(value) {
				return
			}
		}
		if page.Islastpage || page.Nextpagestart <= start {
			return
		}
		start = page.Nextpagestart
	}
}

// decode reads a value of a list into value; false where it cannot.
func decode(raw json.RawMessage, value any) bool {
	if err := json.Unmarshal(raw, value); err != nil {
		fmt.Println(". error: reading a value .. " + err.Error())
		return false
	}
	return true
}

// repo is the path of a repository: of a project on a Data Center, of a
// workspace on Bitbucket Cloud.
func (c *Bitbucket) repo(owner, repository string) string {
	if c.Cloud {
		return "/repositories/" + url.PathEscape(owner) + "/" + url.PathEscape(repository)
	}
	return "/projects/" + url.PathEscape(owner) + "/repos/" + url.PathEscape(repository)
}

// GetServerInfo asks the system, each time it is called, whether it answers
// and with which versions: the server and the REST API of a Data Center from
// its application properties; Bitbucket Cloud names no server, its REST API
// is 2.0, and it answers the user of the access.
//
// @implements SR_7@1.1.1
func (c *Bitbucket) GetServerInfo() BitbucketServerInfo {

	info := BitbucketServerInfo{Status: "connection error", RestAPI: strings.TrimPrefix(c.ApiPath[strings.LastIndex(c.ApiPath, "/"):], "/")}
	if c.Cloud {
		var user struct {
			DisplayName string `json:"display_name"`
		}
		if c.get(c.api("/user"), &user) {
			info.Status = "ok"
			info.Name = "Bitbucket Cloud"
		}
		return info
	}
	var properties struct {
		Version     string `json:"version"`
		BuildNumber string `json:"buildNumber"`
		DisplayName string `json:"displayName"`
	}
	if c.get(c.api("/application-properties"), &properties) {
		info.Status = "ok"
		info.Name = properties.DisplayName
		info.Version = properties.Version
		info.BuildNumber = properties.BuildNumber
	}
	return info
}

// GetProjects lists the projects of a Data Center, or the workspaces of
// Bitbucket Cloud, the access sees, every page; a workspace as a project, its
// slug as the key.
//
// @implements SR_15@1.1.1
func (c *Bitbucket) GetProjects() []BitbucketProject {

	var projects []BitbucketProject
	if c.Cloud {
		c.list(c.api("/user/workspaces"), func(raw json.RawMessage) bool {
			var access cloudWorkspaceAccess
			if decode(raw, &access) {
				workspace := access.cloudWorkspace
				if access.Workspace != nil {
					workspace = *access.Workspace
				}
				projects = append(projects, BitbucketProject{Key: workspace.Slug, Name: workspace.Name, Type: "workspace"})
			}
			return true
		})
		return projects
	}
	c.list(c.api("/projects"), func(raw json.RawMessage) bool {
		var project BitbucketProject
		if decode(raw, &project) {
			projects = append(projects, project)
		}
		return true
	})
	return projects
}

// GetRepositories lists the repositories of a project or a workspace, every
// page.
//
// @implements SR_16@1.1.1
func (c *Bitbucket) GetRepositories(owner string) []BitbucketRepository {

	var repositories []BitbucketRepository
	if c.Cloud {
		c.list(c.api("/repositories/"+url.PathEscape(owner)), func(raw json.RawMessage) bool {
			var repository cloudRepository
			if decode(raw, &repository) {
				repositories = append(repositories, BitbucketRepository{Slug: repository.Slug, Name: repository.Name,
					Scmid: "git", Public: !repository.IsPrivate})
			}
			return true
		})
		return repositories
	}
	c.list(c.api("/projects/"+url.PathEscape(owner)+"/repos"), func(raw json.RawMessage) bool {
		var repository BitbucketRepository
		if decode(raw, &repository) {
			repositories = append(repositories, repository)
		}
		return true
	})
	return repositories
}

// GetBranches lists the branches of a repository, each with the commit it
// points to, every page.
//
// @implements SR_17@1.1.1
func (c *Bitbucket) GetBranches(owner string, repository string) []BitbucketBranch {

	var branches []BitbucketBranch
	if c.Cloud {
		c.list(c.api(c.repo(owner, repository)+"/refs/branches"), func(raw json.RawMessage) bool {
			var ref cloudRef
			if decode(raw, &ref) {
				branches = append(branches, BitbucketBranch{ID: "refs/heads/" + ref.Name, Displayid: ref.Name,
					Type: "BRANCH", Latestcommit: ref.Target.Hash})
			}
			return true
		})
		return branches
	}
	c.list(c.api(c.repo(owner, repository)+"/branches"), func(raw json.RawMessage) bool {
		var branch BitbucketBranch
		if decode(raw, &branch) {
			branches = append(branches, branch)
		}
		return true
	})
	return branches
}

// GetTags lists the tags of a repository, each with the commit it names and
// the date of that commit, oldest first by that date, every page.
//
//	Bitbucket Cloud names the date with the tag; a Data Center does not, so
//	the commit of each tag is asked for its date, one request each.
//
// @implements SR_8@1.1.1, SR_17@1.1.1
func (c *Bitbucket) GetTags(owner string, repository string) []BitbucketTag {

	var tags []BitbucketTag
	if c.Cloud {
		c.list(c.api(c.repo(owner, repository)+"/refs/tags"), func(raw json.RawMessage) bool {
			var ref cloudRef
			if decode(raw, &ref) {
				tags = append(tags, BitbucketTag{ID: "refs/tags/" + ref.Name, Displayid: ref.Name, Type: "TAG",
					Latestcommit: ref.Target.Hash, Date: ref.Target.Date})
			}
			return true
		})
	} else {
		c.list(c.api(c.repo(owner, repository)+"/tags"), func(raw json.RawMessage) bool {
			var tag BitbucketTag
			if decode(raw, &tag) {
				tags = append(tags, tag)
			}
			return true
		})
		for i := range tags {
			var commit BitbucketCommit
			if c.get(c.api(c.repo(owner, repository)+"/commits/"+url.PathEscape(tags[i].Latestcommit)), &commit) {
				tags[i].Date = time.UnixMilli(commit.Committertimestamp).UTC()
			}
		}
	}
	sort.SliceStable(tags, func(i, j int) bool { return tags[i].Date.Before(tags[j].Date) })
	return tags
}

// GetCommitsOnBranch lists the commits of a branch, the newest first, each
// with its id, its author, its date and the files it changed, every page and
// at most limit of them; a limit of 0 bounds nothing.
//
//	The commits a branch reaches, whatever branch it is. The files of each
//	are asked for it, one request each.
//
// @implements SR_20@1.1.1
func (c *Bitbucket) GetCommitsOnBranch(owner string, repository string, branch string, limit int) []BitbucketCommit {
	commits := c.GetCommits(owner, repository, branch, limit)
	for i := range commits {
		commits[i].Changes = c.GetChangesOnCommit(owner, repository, commits[i].ID)
	}
	return commits
}

// GetCommits lists the commits of a branch as GetCommitsOnBranch does, but
// without the files each changed: one request a page, not one a commit.
//
// @implements SR_20@1.1.1
func (c *Bitbucket) GetCommits(owner string, repository string, branch string, limit int) []BitbucketCommit {

	var commits []BitbucketCommit
	take := func(commit BitbucketCommit) bool {
		commits = append(commits, commit)
		return limit <= 0 || len(commits) < limit
	}
	if c.Cloud {
		c.list(c.api(c.repo(owner, repository)+"/commits/"+url.PathEscape(branch)), func(raw json.RawMessage) bool {
			var commit cloudCommit
			if !decode(raw, &commit) {
				return true
			}
			return take(commitOfCloud(commit))
		})
	} else {
		c.list(c.api(c.repo(owner, repository)+"/commits?until="+url.QueryEscape(branch)), func(raw json.RawMessage) bool {
			var commit BitbucketCommit
			if !decode(raw, &commit) {
				return true
			}
			return take(commit)
		})
	}
	return commits
}

// commitOfCloud is a commit of Bitbucket Cloud in the shape of a Data Center:
// its author from "Name <email>", its date in milliseconds.
func commitOfCloud(commit cloudCommit) BitbucketCommit {

	author := BitbucketUser{Name: strings.TrimSpace(commit.Author.Raw)}
	if open := strings.LastIndex(commit.Author.Raw, "<"); open >= 0 && strings.HasSuffix(commit.Author.Raw, ">") {
		author.Name = strings.TrimSpace(commit.Author.Raw[:open])
		author.Emailaddress = commit.Author.Raw[open+1 : len(commit.Author.Raw)-1]
	}
	if commit.Author.User != nil {
		author.Displayname = commit.Author.User.DisplayName
	}
	converted := BitbucketCommit{ID: commit.Hash, Displayid: shortID(commit.Hash), Author: author,
		Authortimestamp: commit.Date.UnixMilli(), Committertimestamp: commit.Date.UnixMilli(), Message: commit.Message}
	for _, parent := range commit.Parents {
		converted.Parents = append(converted.Parents, BitbucketCommitIdentifier{ID: parent.Hash})
	}
	return converted
}

// shortID is the first eleven characters of a commit id, as a Data Center
// shows it.
func shortID(id string) string {
	if len(id) > 11 {
		return id[:11]
	}
	return id
}

// GetChangesOnCommit lists the files a commit changed against its parent,
// each with its path and how, every page.
//
// @implements SR_20@1.1.1
func (c *Bitbucket) GetChangesOnCommit(owner string, repository string, commitID string) []BitbucketChange {
	if c.Cloud {
		return c.diffstat(c.api(c.repo(owner, repository) + "/diffstat/" + url.PathEscape(commitID)))
	}
	return c.changes(c.api(c.repo(owner, repository) + "/commits/" + url.PathEscape(commitID) + "/changes"))
}

// GetChangesBetween lists the files changed from the commit older to the
// commit newer, each with its path and how, every page.
//
// @implements SR_21@1.1.1
func (c *Bitbucket) GetChangesBetween(owner string, repository string, older string, newer string) []BitbucketChange {
	if c.Cloud {
		//	topic=false: the difference of the two commits themselves, not of
		//	newer against the merge base of both
		return c.diffstat(c.api(c.repo(owner, repository) + "/diffstat/" + url.PathEscape(newer) + ".." + url.PathEscape(older) + "?topic=false"))
	}
	return c.changes(c.api(c.repo(owner, repository) + "/compare/changes?from=" + url.QueryEscape(newer) + "&to=" + url.QueryEscape(older)))
}

// changes lists the changes a Data Center answers.
func (c *Bitbucket) changes(url string) []BitbucketChange {
	var changes []BitbucketChange
	c.list(url, func(raw json.RawMessage) bool {
		var change BitbucketChange
		if decode(raw, &change) {
			changes = append(changes, change)
		}
		return true
	})
	return changes
}

// how a change of Bitbucket Cloud is named on a Data Center
var changeTypes = map[string]string{"added": "ADD", "removed": "DELETE", "modified": "MODIFY", "renamed": "MOVE"}

// diffstat lists the changes Bitbucket Cloud answers, in the shape of a Data
// Center: the new path, or the old one of a file removed.
func (c *Bitbucket) diffstat(url string) []BitbucketChange {
	var changes []BitbucketChange
	c.list(url, func(raw json.RawMessage) bool {
		var stat cloudDiffstat
		if !decode(raw, &stat) {
			return true
		}
		var change BitbucketChange
		change.Type = changeTypes[stat.Status]
		if change.Type == "" {
			change.Type = strings.ToUpper(stat.Status)
		}
		change.Nodetype = "FILE"
		if stat.New != nil {
			change.Path.Tostring = stat.New.Path
		} else if stat.Old != nil {
			change.Path.Tostring = stat.Old.Path
		}
		changes = append(changes, change)
		return true
	})
	return changes
}
