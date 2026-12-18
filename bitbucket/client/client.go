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
	"errors"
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

// failed prints why a request failed, for the log, and answers it as the
// error.
func failed(err error) error {
	fmt.Println(". error: " + err.Error())
	return err
}

// buildAndExecRequest sends a request with the login and the cookies the
// system set, and answers its body; the error where it failed: the url, and
// the status and the first 200 characters of an answer with an error, or what
// the network said.
//
// @implements SR_2@1.1.1, SR_3@1.1.1, SR_5@1.1.1
func (c *Bitbucket) buildAndExecRequest(method string, url string, accept string) ([]byte, error) {
	if c.Verbose {
		fmt.Println(". bitbucket.buildAndExecRequest .. url = " + url)
	}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, failed(fmt.Errorf("%s %s: %w", method, url, err))
	}
	for i := range c.Auth.SessionCookies {
		req.AddCookie(c.Auth.SessionCookies[i])
	}
	//	no access, no login: an empty one is refused where reading is open
	if c.Auth.Login != "" || c.Auth.Password != "" {
		a := c.Auth.Login + ":" + c.Auth.Password
		req.Header.Add("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(a)))
	}
	req.Header.Set("Accept", accept)

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, failed(fmt.Errorf("%s %s: %w", method, url, err))
	}
	defer func() { _ = resp.Body.Close() }()
	contents, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, failed(fmt.Errorf("reading the answer of %s %s: %w", method, url, err))
	}
	c.keepCookies(resp.Cookies())
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		//	the first 200 characters, not bytes: a cut in a character would
		//	leave half of it
		detail := string(contents)
		if runes := []rune(detail); len(runes) > 200 {
			detail = string(runes[:200]) + " .."
		}
		return nil, failed(&AnswerError{Method: method, URL: url, Status: resp.Status, StatusCode: resp.StatusCode,
			Detail: strings.TrimSpace(detail)})
	}
	return contents, nil
}

// get decodes the answer of a GET into answer.
func (c *Bitbucket) get(url string, answer any) error {
	contents, err := c.buildAndExecRequest("GET", url, "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(contents, answer); err != nil {
		return failed(fmt.Errorf("reading the answer of GET %s: %w", url, err))
	}
	return nil
}

// list hands each value of a list, decoded into a T, to each, page by page to
// the end, or until each says stop: a Data Center pages by start and
// nextPageStart, Bitbucket Cloud by the url of the next page.
func list[T any](c *Bitbucket, url string, each func(T) bool) error {

	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	hand := func(values []json.RawMessage, at string) (bool, error) {
		for _, raw := range values {
			var value T
			if err := json.Unmarshal(raw, &value); err != nil {
				return false, failed(fmt.Errorf("reading a value of GET %s: %w", at, err))
			}
			if !each(value) {
				return false, nil
			}
		}
		return true, nil
	}
	if c.Cloud {
		next := url + sep + "pagelen=" + strconv.Itoa(pageSize)
		for next != "" {
			var page pageCloud
			if err := c.get(next, &page); err != nil {
				return err
			}
			if more, err := hand(page.Values, next); !more || err != nil {
				return err
			}
			next = page.Next
		}
		return nil
	}
	start := 0
	for {
		var page pageDataCenter
		at := url + sep + "limit=" + strconv.Itoa(pageSize) + "&start=" + strconv.Itoa(start)
		if err := c.get(at, &page); err != nil {
			return err
		}
		if more, err := hand(page.Values, at); !more || err != nil {
			return err
		}
		if page.Islastpage || page.Nextpagestart <= start {
			return nil
		}
		start = page.Nextpagestart
	}
}

// all lists every value of a list.
func all[T any](c *Bitbucket, url string) ([]T, error) {
	var values []T
	err := list(c, url, func(value T) bool {
		values = append(values, value)
		return true
	})
	if err != nil {
		return nil, err
	}
	return values, nil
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
func (c *Bitbucket) GetServerInfo() (BitbucketServerInfo, error) {

	info := BitbucketServerInfo{Status: "connection error", RestAPI: strings.TrimPrefix(c.ApiPath[strings.LastIndex(c.ApiPath, "/"):], "/")}
	if c.Cloud {
		var user struct {
			DisplayName string `json:"display_name"`
		}
		if err := c.get(c.api("/user"), &user); err != nil {
			return info, err
		}
		info.Status = "ok"
		info.Name = "Bitbucket Cloud"
		return info, nil
	}
	var properties struct {
		Version     string `json:"version"`
		BuildNumber string `json:"buildNumber"`
		DisplayName string `json:"displayName"`
	}
	if err := c.get(c.api("/application-properties"), &properties); err != nil {
		return info, err
	}
	info.Status = "ok"
	info.Name = properties.DisplayName
	info.Version = properties.Version
	info.BuildNumber = properties.BuildNumber
	return info, nil
}

// GetProjects lists the projects of a Data Center, or the workspaces of
// Bitbucket Cloud, the access sees, every page; a workspace as a project, its
// slug as the key.
//
// @implements SR_15@1.1.1
func (c *Bitbucket) GetProjects() ([]BitbucketProject, error) {

	if !c.Cloud {
		return all[BitbucketProject](c, c.api("/projects"))
	}
	var projects []BitbucketProject
	err := list(c, c.api("/user/workspaces"), func(access cloudWorkspaceAccess) bool {
		workspace := access.cloudWorkspace
		if access.Workspace != nil {
			workspace = *access.Workspace
		}
		projects = append(projects, BitbucketProject{Key: workspace.Slug, Name: workspace.Name, Type: "workspace"})
		return true
	})
	if err != nil {
		return nil, err
	}
	return projects, nil
}

// GetRepositories lists the repositories of a project or a workspace, every
// page.
//
// @implements SR_16@1.1.1
func (c *Bitbucket) GetRepositories(owner string) ([]BitbucketRepository, error) {

	if !c.Cloud {
		return all[BitbucketRepository](c, c.api("/projects/"+url.PathEscape(owner)+"/repos"))
	}
	var repositories []BitbucketRepository
	err := list(c, c.api("/repositories/"+url.PathEscape(owner)), func(repository cloudRepository) bool {
		repositories = append(repositories, BitbucketRepository{Slug: repository.Slug, Name: repository.Name,
			Scmid: "git", Public: !repository.IsPrivate})
		return true
	})
	if err != nil {
		return nil, err
	}
	return repositories, nil
}

// GetBranches lists the branches of a repository, each with the commit it
// points to, every page.
//
// @implements SR_17@1.1.1
func (c *Bitbucket) GetBranches(owner string, repository string) ([]BitbucketBranch, error) {

	if !c.Cloud {
		return all[BitbucketBranch](c, c.api(c.repo(owner, repository)+"/branches"))
	}
	var branches []BitbucketBranch
	err := list(c, c.api(c.repo(owner, repository)+"/refs/branches"), func(ref cloudRef) bool {
		branches = append(branches, BitbucketBranch{ID: "refs/heads/" + ref.Name, Displayid: ref.Name,
			Type: "BRANCH", Latestcommit: ref.Target.Hash})
		return true
	})
	if err != nil {
		return nil, err
	}
	return branches, nil
}

// GetTags lists the tags of a repository, each with the commit it names and
// the date of that commit, oldest first by that date, every page.
//
//	Bitbucket Cloud names the date with the tag; a Data Center does not, so
//	the commit of each tag is asked for its date, one request each.
//
// @implements SR_8@1.1.1, SR_17@1.1.1
func (c *Bitbucket) GetTags(owner string, repository string) ([]BitbucketTag, error) {

	var tags []BitbucketTag
	if c.Cloud {
		err := list(c, c.api(c.repo(owner, repository)+"/refs/tags"), func(ref cloudRef) bool {
			tags = append(tags, BitbucketTag{ID: "refs/tags/" + ref.Name, Displayid: ref.Name, Type: "TAG",
				Latestcommit: ref.Target.Hash, Date: ref.Target.Date})
			return true
		})
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		if tags, err = all[BitbucketTag](c, c.api(c.repo(owner, repository)+"/tags")); err != nil {
			return nil, err
		}
		for i := range tags {
			var commit BitbucketCommit
			if err := c.get(c.api(c.repo(owner, repository)+"/commits/"+url.PathEscape(tags[i].Latestcommit)), &commit); err != nil {
				return nil, err
			}
			tags[i].Date = time.UnixMilli(commit.Committertimestamp).UTC()
		}
	}
	sort.SliceStable(tags, func(i, j int) bool { return tags[i].Date.Before(tags[j].Date) })
	return tags, nil
}

// GetCommitsOnBranch lists the commits of a branch, the newest first, each
// with its id, its author, its date and the files it changed, every page and
// at most limit of them; a limit of 0 bounds nothing.
//
//	The commits a branch reaches, whatever branch it is. The files of each
//	are asked for it, one request each.
//
// @implements SR_20@1.1.1
func (c *Bitbucket) GetCommitsOnBranch(owner string, repository string, branch string, limit int) ([]BitbucketCommit, error) {
	commits, err := c.GetCommits(owner, repository, branch, limit)
	if err != nil {
		return nil, err
	}
	for i := range commits {
		if commits[i].Changes, err = c.GetChangesOnCommit(owner, repository, commits[i].ID); err != nil {
			return nil, err
		}
	}
	return commits, nil
}

// GetCommits lists the commits of a branch as GetCommitsOnBranch does, but
// without the files each changed: one request a page, not one a commit.
//
// @implements SR_20@1.1.1
func (c *Bitbucket) GetCommits(owner string, repository string, branch string, limit int) ([]BitbucketCommit, error) {

	var commits []BitbucketCommit
	take := func(commit BitbucketCommit) bool {
		commits = append(commits, commit)
		return limit <= 0 || len(commits) < limit
	}
	var err error
	if c.Cloud {
		err = list(c, c.api(c.repo(owner, repository)+"/commits/"+url.PathEscape(branch)), func(commit cloudCommit) bool {
			return take(commitOfCloud(commit))
		})
	} else {
		err = list(c, c.api(c.repo(owner, repository)+"/commits?until="+url.QueryEscape(branch)), take)
	}
	if err != nil {
		return nil, err
	}
	return commits, nil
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
func (c *Bitbucket) GetChangesOnCommit(owner string, repository string, commitID string) ([]BitbucketChange, error) {
	if c.Cloud {
		return c.diffstat(c.api(c.repo(owner, repository) + "/diffstat/" + url.PathEscape(commitID)))
	}
	return all[BitbucketChange](c, c.api(c.repo(owner, repository)+"/commits/"+url.PathEscape(commitID)+"/changes"))
}

// GetChangesBetween lists the files changed from the commit older to the
// commit newer, each with its path and how, every page.
//
// @implements SR_21@1.1.1
func (c *Bitbucket) GetChangesBetween(owner string, repository string, older string, newer string) ([]BitbucketChange, error) {
	if c.Cloud {
		//	topic=false: the difference of the two commits themselves, not of
		//	newer against the merge base of both
		return c.diffstat(c.api(c.repo(owner, repository) + "/diffstat/" + url.PathEscape(newer) + ".." + url.PathEscape(older) + "?topic=false"))
	}
	return all[BitbucketChange](c, c.api(c.repo(owner, repository)+"/compare/changes?from="+url.QueryEscape(newer)+"&to="+url.QueryEscape(older)))
}

// how a change of Bitbucket Cloud is named on a Data Center
var changeTypes = map[string]string{"added": "ADD", "removed": "DELETE", "modified": "MODIFY", "renamed": "MOVE"}

// diffstat lists the changes Bitbucket Cloud answers, in the shape of a Data
// Center: the new path, or the old one of a file removed.
func (c *Bitbucket) diffstat(url string) ([]BitbucketChange, error) {
	var changes []BitbucketChange
	err := list(c, url, func(stat cloudDiffstat) bool {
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
	if err != nil {
		return nil, err
	}
	return changes, nil
}

// GetCommit is the commit a revision names - its id, a tag or a branch -
// with its id and its date.
//
//	A Data Center takes no tag or branch for a commit asked by its id, so it
//	is asked for the newest commit until the revision, which is the one the
//	revision names.
//
// @implements SR_10@1.1.1
func (c *Bitbucket) GetCommit(owner string, repository string, revision string) (BitbucketCommit, error) {
	if c.Cloud {
		var commit cloudCommit
		if err := c.get(c.api(c.repo(owner, repository)+"/commit/"+url.PathEscape(revision)), &commit); err != nil {
			return BitbucketCommit{}, err
		}
		return commitOfCloud(commit), nil
	}
	var page struct {
		Values []BitbucketCommit `json:"values"`
	}
	if err := c.get(c.api(c.repo(owner, repository)+"/commits?until="+url.QueryEscape(revision)+"&limit=1"), &page); err != nil {
		return BitbucketCommit{}, err
	}
	if len(page.Values) == 0 {
		return BitbucketCommit{}, fmt.Errorf("BITBUCKET %s/%s names no commit at %s", owner, repository, revision)
	}
	return page.Values[0], nil
}

// pathOf is a path of a repository in a url, each part of it escaped.
func pathOf(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

// GetFiles lists every file below a folder of the tree of a commit - its id,
// a tag or a branch -, with its path below that folder; every file of the
// tree where no folder is named. A
// folder the tree does not hold is an error NotHeld says so of.
//
//	A Data Center lists the files below a folder in one list. Bitbucket Cloud
//	lists one folder at a time, so each folder below is one more list.
//
// @implements SR_12@1.1.1, SR_18@1.1.1
func (c *Bitbucket) GetFiles(owner string, repository string, commitID string, folder string) ([]string, error) {

	folder = strings.Trim(folder, "/")
	if !c.Cloud {
		at := c.api(c.repo(owner, repository) + "/files")
		if folder != "" {
			at += "/" + pathOf(folder)
		}
		return all[string](c, at+"?at="+url.QueryEscape(commitID))
	}
	var files []string
	var walk func(dir string) error
	walk = func(dir string) error {
		at := c.api(c.repo(owner, repository) + "/src/" + url.PathEscape(commitID) + "/")
		if dir != "" {
			at += pathOf(dir) + "/"
		}
		entries, err := all[cloudSrcEntry](c, at)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			switch entry.Type {
			case "commit_directory":
				if err := walk(entry.Path); err != nil {
					return err
				}
			case "commit_file":
				path := entry.Path
				if folder != "" {
					path = strings.TrimPrefix(path, folder+"/")
				}
				files = append(files, path)
			}
		}
		return nil
	}
	if err := walk(folder); err != nil {
		return nil, err
	}
	return files, nil
}

// GetContent is the content of a file of the tree of a commit - its id, a tag
// or a branch -, named by its path in the repository, byte for byte as the
// system holds it.
//
// @implements SR_14@1.1.1, SR_19@1.1.1
func (c *Bitbucket) GetContent(owner string, repository string, commitID string, path string) ([]byte, error) {
	if c.Cloud {
		return c.buildAndExecRequest("GET", c.api(c.repo(owner, repository)+"/src/"+url.PathEscape(commitID)+"/"+pathOf(path)), "*/*")
	}
	return c.buildAndExecRequest("GET", c.api(c.repo(owner, repository)+"/raw/"+pathOf(path)+"?at="+url.QueryEscape(commitID)), "*/*")
}

// GetLastCommitOfPath is the id of the commit that last changed a file, up
// to a commit.
//
// @implements SR_13@1.1.1
func (c *Bitbucket) GetLastCommitOfPath(owner string, repository string, commitID string, path string) (string, error) {

	var at string
	if c.Cloud {
		at = c.api(c.repo(owner, repository) + "/commits/" + url.PathEscape(commitID) + "?path=" + url.QueryEscape(strings.Trim(path, "/")))
	} else {
		at = c.api(c.repo(owner, repository) + "/commits?path=" + url.QueryEscape(strings.Trim(path, "/")) + "&until=" + url.QueryEscape(commitID))
	}
	var last string
	take := func(id string) bool {
		last = id
		return false
	}
	var err error
	if c.Cloud {
		err = list(c, at, func(commit cloudCommit) bool { return take(commit.Hash) })
	} else {
		err = list(c, at, func(commit BitbucketCommit) bool { return take(commit.ID) })
	}
	if err != nil {
		return "", err
	}
	if last == "" {
		return "", fmt.Errorf("BITBUCKET %s/%s: no commit up to %s changed %s", owner, repository, commitID, path)
	}
	return last, nil
}
