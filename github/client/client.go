//
// Package provides methods to access a GITHUB-server via REST-API.
// Basic authentication is used.
//
//
// The GITHUB REST-API is specified here:
//	https://docs.github.com/rest
//
// The go-type-structure is autogenerate from json-response using:
//	https://mholt.github.io/json-to-go/
//
//
// reminder which shouldn't be here:
// 	@todo: move handling of pagination to buildAndExecRequest
// 	@todo: check if pagination is used at GetTree
//
package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"strings"
	"time"
	"crypto/tls"
	"encoding/base64"
)
// show header for requests and response, for development
var flagShowHeader = false
var thisAuth Auth

type Client struct {
	BaseUrl	string
	ApiPath		string
	Client		*http.Client
	Auth		*Auth
	Verbose		bool
}
type Auth struct {
	Type	string
	State	string
	Login    string
	Password string
	SessionCookies	[]*http.Cookie
}

// @implements SR_31@1.1.1
func NewGithubClient(baseUrl string, apiPath string, login string, passw string, verbose bool, insecureSkipVerify bool) *Client {
	if verbose {
		fmt.Println(". GithubClient v1.6")
	}
	
	var thisAuth Auth
	thisAuth.State = "not yet"
	thisAuth.Type = "OAuth"
	thisAuth.Login = login
	thisAuth.Password = passw
	
	client := &http.Client{
		//CheckRedirect: redirectPolicyFunc,
		Transport: &http.Transport {
			//nolint:gosec // G402: off by default; the operator turns it on for a server with its own certificate
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
		},
	}
	
	return &Client{
		BaseUrl:	baseUrl,
		ApiPath:	apiPath,
		Client:		client,
		Auth:		&thisAuth,
		Verbose:	verbose,
	}
}

// buildAndExecRequest performs one request and reports why it failed.
//
//	It used to return nil and an empty header on every failure, and print the
//	reason. A caller could not tell "this system has nothing" from "this
//	request did not happen", and the paging loops below cannot tell either -
//	they see no next link and stop, which is how an empty list came to be
//	returned with status 200. See GetOrganizations.
//
//	Only GetOrganizations reads the error so far. The other nine callers
//	discard it explicitly and keep the old behaviour, so that the ones that
//	still swallow failures are visible as `_` rather than hidden in here.
func (c *Client) buildAndExecRequest(method string, url string, headerRequested string) (contents []byte, headerContent string, err error) {

	contents, header, err := c.requestWithHeader(method, url)
	if headerRequested != "" && header != nil {
		headerContent = header.Get(headerRequested)
	}
	return contents, headerContent, err
}

// requestWithHeader makes a request, asked again as buildAndExecRequest
// says, and gives the answer with every header of it.
func (c *Client) requestWithHeader(method string, url string) (contents []byte, header http.Header, err error) {
	return c.requestAccepting(method, url, "")
}

// requestAccepting is requestWithHeader asking for the media type accept,
// the API's json where it is empty.
// @implements SR_16@1.2.1, SR_30@1.1.1
func (c *Client) requestAccepting(method string, url string, accept string) (contents []byte, header http.Header, err error) {

	//	github answers now and then 401 "Bad credentials" to a token it took a
	//	moment before, and 5xx under load - one file of several hundred, never
	//	the same twice (2026-11-25, the import of tools T048.0). The file was
	//	then missing from the walk, or its revision, and the run failed. Such an
	//	answer is asked again, without the cookies of the answer before, which
	//	the api does not need; a second no is the answer.
	for attempt := 1; ; attempt++ {
		var status int
		contents, header, status, err = c.execRequest(method, url, accept)
		if err == nil || attempt == retries || (status != http.StatusUnauthorized && status < 500) {
			return contents, header, err
		}
		fmt.Printf(".. asked again, attempt %d of %d: %s\n", attempt+1, retries, url)
		c.Auth.SessionCookies = nil
		time.Sleep(time.Duration(attempt) * time.Second)
	}
}

// retries is how often a request github answers 401 or 5xx is made in all
const retries = 3

// execRequest makes one request, and gives the status it was answered with
// @implements SR_14@1.3.1, SR_15@1.2.1, SR_30@1.1.1
func (c *Client) execRequest(method string, url string, accept string) (contents []byte, header http.Header, status int, err error) {
	if c.Verbose {
		fmt.Println(". github.buildAndExecRequest .. url = " + url)
	}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		fmt.Println("error: on url = " + url)
		fmt.Println(err)
		return nil, nil, 0, fmt.Errorf("building the request for %s: %w", url, err)
	}
	
	// set cookies
	for i := range c.Auth.SessionCookies {
		//fmt.Println("add cookie = " + c.Auth.SessionCookies[i].Name)
		req.AddCookie(c.Auth.SessionCookies[i])
	}

	// set headers
	//
	//req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:65.0) Gecko/20100101 Firefox/65.0")
	//req.Header.Set("Accept", "application/json")
    //req.Header.Set("Content-Type", "application/json")
	a := c.Auth.Login + ":" + c.Auth.Password
	req.Header.Add("Authorization","Basic " + base64.StdEncoding.EncodeToString([]byte(a)))
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	
	resp, err := c.Client.Do(req)
	if err != nil {
		fmt.Println(". error: on url = " + url)
		fmt.Println(err)
		return nil, nil, 0, fmt.Errorf("requesting %s: %w", url, err)
	}

	defer func() { _ = resp.Body.Close() }()
	contents, err = io.ReadAll(resp.Body)

	if err != nil {
		fmt.Println(". error: on url = " + url)
		fmt.Println(err)
		return nil, nil, resp.StatusCode, fmt.Errorf("reading the response from %s: %w", url, err)
	}

	// the status, which nothing here used to look at
	//
	//	A rate-limited github answers 403 with a json object explaining itself.
	//	That object unmarshals into none of the slices below, so the failure
	//	arrived as an empty list - which is what made a spent rate limit look
	//	like an account with no organizations. The body is worth carrying into
	//	the error for exactly that reason.
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		//	the first 200 characters, not bytes: a cut in the middle of
		//	a character left half of it, an invalid string - since
		//	2026-12-11 (SR_15)
		detail := string(contents)
		if runes := []rune(detail); len(runes) > 200 {
			detail = string(runes[:200]) + " .."
		}
		// Printed as well as returned, like the three failures above it. The
		// nine callers that discard the error would otherwise leave a 404 or a
		// spent rate limit with no trace at all - what reached the log instead
		// was "unexpected end of JSON input" from the caller, which says
		// nothing about what happened. This print is the same fmt.Println the
		// rest of this package uses: they are replaced all together, not by a
		// second mechanism here.
		fmt.Println(". error: on url = " + url)
		fmt.Println(resp.Status + ": " + detail)
		return nil, nil, resp.StatusCode, fmt.Errorf("%s answered %s: %s", url, resp.Status, detail)
	}


	// store cookies
	c.Auth.SessionCookies = resp.Cookies()

	header = resp.Header
	
	// show response-headers and response-content
	if flagShowHeader {
		// Loop through req headers
		fmt.Println(". request headers ..")
		for name, headers := range req.Header {
			name = strings.ToLower(name)
			for _, h := range headers {
				fmt.Println("header : " + name + " = " + h)
			}
		}	
		// Loop through req cookies
		fmt.Println(". request cookies ..")
		for _, cookie := range req.Cookies() {
			fmt.Println("cookie : " + cookie.Name)
		}
		// Loop through resp headers
		fmt.Println(". response headers ..")
		for name, headers := range resp.Header {
			name = strings.ToLower(name)
			for _, h := range headers {
				fmt.Println("header : " + name + " = " + h)
			}
		}	
		
		// Loop through resp headers
		fmt.Println(". response cookies ..")
		for _, cookie := range resp.Cookies() {
			fmt.Println("cookie : " + cookie.Name)
		}
	}
	

	return contents, header, resp.StatusCode, nil
}
//
// get server info
// there is no real version information as for BitBucket or GitLab
// using the response-header 'server' from the request insteed
//
// 
// example headers from enterprise-server ..
// header : date = Mon, 05 Dec 2022 12:13:58 GMT
// header : server = GitHub.com
// header : x-github-enterprise-version = 3.6.3
// header : x-github-media-type = github.v3; format=json 
//
//
//	The error since 2026-12-11 (SR_19): it was discarded, and a server that
//	did not answer was told from one that did only by the status the info
//	carries.
//
// @implements SR_19@1.1.1
func (c *Client) GetServerInfo() (GithubServerInfo, error) {

	url := c.BaseUrl + c.ApiPath + "/user"
	var serverInfo GithubServerInfo
	if c.Verbose {
		fmt.Println(". github.GetServerInfo .. url = " + url)
	}

	contents, header, err := c.requestWithHeader("GET", url)

	if c.Verbose {
		fmt.Println("response .. ")
		fmt.Println(string(contents))
	}

	if err != nil {
		serverInfo.Status = "connection error"
		return serverInfo, fmt.Errorf("github.GetServerInfo: %w", err)
	}
	//	only a user of the API is an answer of the API: github.com itself
	//	answers /user with 200 and a page of HTML, and was taken as reached
	//	until 2026-12-19, its organizations then refused with 404
	var user struct {
		Login string `json:"login"`
	}
	if json.Unmarshal(contents, &user) != nil || user.Login == "" {
		serverInfo.Status = "connection error"
		return serverInfo, fmt.Errorf("github.GetServerInfo: %s answered no user of the API but %s; the API of github.com is https://api.github.com",
			url, header.Get("Content-Type"))
	}
	serverInfo.Status = "ok"
	serverInfo.ID = "generated"
	serverInfo.Name = header.Get("server")
	//	the versions GitHub names in each answer (SR_19): of the REST API it
	//	answered with, and of the server where it is a GitHub Enterprise
	//	Server - github.com names none. Since 2026-12-11; it read the server
	//	header alone, "GitHub.com".
	serverInfo.Version = header.Get("X-GitHub-Enterprise-Version")
	serverInfo.RestAPI = header.Get("X-GitHub-Api-Version-Selected")
	return serverInfo, nil
}

// GetOrganizations lists the organizations the access sees (SR_20): those
// the user of the token is a member of, GET /user/orgs.
//
//	It asked GET /organizations until 2026-12-11, every organization of the
//	server - against github.com every public one there is, 242 pages and
//	still going when it was measured on 2026-08-26.
//
//	allPages says whether to follow the rel="next" links to the end or to stop
//	after the first page.
//
//	The error is returned rather than printed, and any page failing is enough
//	to produce one. It used to return the organizations gathered so far and
//	nothing else, so a spent rate limit arrived at the caller as an empty list
//	and was shown as "this server has no organizations". The gathered
//	organizations still come back alongside the error - they are real, and a
//	caller that would rather have a partial list than none can say so - but it
//	now has to decide that, instead of not being told.
//
// @implements SR_20@1.3.1
func (c *Client) GetOrganizations(allPages bool) ([]GithubOrganization, error) {

	url := c.BaseUrl + c.ApiPath + "/user/orgs"

	var allOrgs []GithubOrganization
	for {

		if c.Verbose {
			fmt.Println(". github.GetOrganizations .. url = " + url)
		}

		contents, header, err := c.buildAndExecRequest("GET", url, "link")
		if err != nil {
			return allOrgs, fmt.Errorf("github.GetOrganizations: %w", err)
		}

		var orgs []GithubOrganization
		if err := json.Unmarshal(contents, &orgs); err != nil {
			return allOrgs, fmt.Errorf("github.GetOrganizations: reading the answer from %s: %w", url, err)
		}

		allOrgs = append(allOrgs, orgs...)

		if !allPages {
			break
		}

		//
		// pagination is done via header
		//
		var exit = true
		ss := strings.Split(header, ",")
		for i:=0; i < len(ss); i++ {
			sss := strings.Split(strings.TrimSpace(ss[i]), ";")
			if len(sss) == 2 && sss[1] == " rel=\"next\"" {
				url = sss[0]
				url = url[1:]
				url = url[0:len(url)-1]
				exit = false
			}
		}
		if exit {
			break
		}
	}

	return allOrgs, nil
}
//
// get repositories for organization/user
////
//	allPages and the error work as in GetOrganizations: true follows the
//	rel="next" links to the end, false stops after the first page, and a page
//	that fails is reported rather than printed and dropped. What was gathered
//	before the failure comes back alongside the error, so a caller can decide
//	whether a partial answer is worth having - which is the decision it was
//	not being offered before.
// @implements SR_21@1.3.1, SR_29@1.1.1
func (c *Client) GetRepositories(key string, mode string, allPages bool) ([]GithubRepository, error) {
	
	var url string

	//	a mode it does not know is refused: it asked an empty url until
	//	2026-12-11
	switch mode {
	case "organization":
		url = c.BaseUrl + c.ApiPath + "/orgs/" + neturl.PathEscape(key) + "/repos"
	case "user":
		url = c.BaseUrl + c.ApiPath + "/users/" + neturl.PathEscape(key) + "/repos"
	default:
		return nil, fmt.Errorf("github.GetRepositories: mode %q, not organization or user", mode)
	}
	
	var allRepos []GithubRepository
	for {

		if c.Verbose {	
			fmt.Println(". github.GetRepositories .. url = " + url)
		}
		
		contents, header, err := c.buildAndExecRequest("GET", url, "link")
		if err != nil {
			return allRepos, fmt.Errorf("github.GetRepositories: %w", err)
		}

		var repo []GithubRepository
		if err := json.Unmarshal(contents, &repo); err != nil {
			return allRepos, fmt.Errorf("github.GetRepositories: reading the answer from %s: %w", url, err)
		}

		allRepos = append(allRepos, repo...)

		if !allPages {
			break
		}

		//
		// pagination is done via header
		//
		var exit = true
		ss := strings.Split(header, ",")
		for i:=0; i < len(ss); i++ {
			sss := strings.Split(strings.TrimSpace(ss[i]), ";")
			if len(sss) == 2 && sss[1] == " rel=\"next\"" {
				url = sss[0]
				url = url[1:]
				url = url[0:len(url)-1]
				exit = false
			} 
		} 
		if exit {
			break
		}
	}
	
	return allRepos, nil
}

//
// get branches for owner and repository
////
//	allPages and the error work as in GetOrganizations: true follows the
//	rel="next" links to the end, false stops after the first page, and a page
//	that fails is reported rather than printed and dropped. What was gathered
//	before the failure comes back alongside the error, so a caller can decide
//	whether a partial answer is worth having - which is the decision it was
//	not being offered before.
// @implements SR_22@1.3.1
func (c *Client) GetBranches(owner, repository string, allPages bool) ([]GithubBranch, error) {
	
	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) + "/branches"
	
	var allBranches []GithubBranch
	for {

		if c.Verbose {	
			fmt.Println(". github.GetBranches .. url = " + url)
		}
		
		contents, header, err := c.buildAndExecRequest("GET", url, "link")
		if err != nil {
			return allBranches, fmt.Errorf("github.GetBranches: %w", err)
		}

		var branches []GithubBranch
		if err := json.Unmarshal(contents, &branches); err != nil {
			return allBranches, fmt.Errorf("github.GetBranches: reading the answer from %s: %w", url, err)
		}

		allBranches = append(allBranches, branches...)

		if !allPages {
			break
		}

		//
		// pagination is done via header
		// examples:
		// <https://<host>/api/v3/repositories/<id>/branches?page=2>; rel="next", <https://<host>/api/v3/repositories/<id>/branches?page=3>; rel="last"
		// <https://<host>/api/v3/repositories/<id>/branches?page=1>; rel="prev", <https://<host>/api/v3/repositories/<id>/branches?page=3>; rel="next", <https://<host>/api/v3/repositories/<id>/branches?page=3>; rel="last", <https://<host>/api/v3/repositories/<id>/branches?page=1>; rel="first"
		// <https://<host>/api/v3/repositories/<id>/branches?page=2>; rel="prev", <https://<host>/api/v3/repositories/<id>/branches?page=1>; rel="first"
		//
		var exit = true
		ss := strings.Split(header, ",")
		for i:=0; i < len(ss); i++ {
			sss := strings.Split(strings.TrimSpace(ss[i]), ";")
			if len(sss) == 2 && sss[1] == " rel=\"next\"" {
				url = sss[0]
				url = url[1:]
				url = url[0:len(url)-1]
				exit = false
			} 
		} 
		if exit {
			break
		}
	}
	
	return allBranches, nil
}
//
// get tags for owner and repository
//
//	allPages and the error work as in GetOrganizations: true follows the
//	rel="next" links to the end, false stops after the first page, and a page
//	that fails is reported rather than printed and dropped. What was gathered
//	before the failure comes back alongside the error, so a caller can decide
//	whether a partial answer is worth having - which is the decision it was
//	not being offered before.
//
// @implements SR_22@1.3.1
func (c *Client) GetTags(owner, repository string, allPages bool) ([]GithubTag, error) {
	
	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) + "/tags"
	
	var allTags []GithubTag
	for {

		if c.Verbose {	
			fmt.Println(". github.GetTags .. url = " + url)
		}
		
		contents, header, err := c.buildAndExecRequest("GET", url, "link")
		if err != nil {
			return allTags, fmt.Errorf("github.GetTags: %w", err)
		}

		var tags []GithubTag
		if err := json.Unmarshal(contents, &tags); err != nil {
			return allTags, fmt.Errorf("github.GetTags: reading the answer from %s: %w", url, err)
		}

		allTags = append(allTags, tags...)

		if !allPages {
			break
		}

		//
		// pagination is done via header
		//
		var exit = true
		ss := strings.Split(header, ",")
		for i:=0; i < len(ss); i++ {
			sss := strings.Split(strings.TrimSpace(ss[i]), ";")
			if len(sss) == 2 && sss[1] == " rel=\"next\"" {
				url = sss[0]
				url = url[1:]
				url = url[0:len(url)-1]
				exit = false
			} 
		} 
		if exit {
			break
		}
	}
	
	return allTags, nil
}

//
// get commits for owner, repository and branch
//	https://stackoverflow.com/questions/9179828/github-api-retrieve-all-commits-for-all-branches-for-a-repo
//
//	allPages and the error work as in GetOrganizations: true follows the
//	rel="next" links to the end, false stops after the first page, and a page
//	that fails is reported rather than printed and dropped. What was gathered
//	before the failure comes back alongside the error, so a caller can decide
//	whether a partial answer is worth having - which is the decision it was
//	not being offered before.
//
func (c *Client) GetCommits(owner, repository, branch string, allPages bool) ([]GithubCommit, error) {
	
	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) + "/commits?sha=" + neturl.QueryEscape(branch)
	
	var allCommits []GithubCommit
	for {
	
		if c.Verbose {	
			fmt.Println(". github.GetCommits .. url = " + url)
		}
		
		contents, header, err := c.buildAndExecRequest("GET", url, "link")
		if err != nil {
			return allCommits, fmt.Errorf("github.GetCommits: %w", err)
		}

		var commits []GithubCommit
		if err := json.Unmarshal(contents, &commits); err != nil {
			return allCommits, fmt.Errorf("github.GetCommits: reading the answer from %s: %w", url, err)
		}

		allCommits = append(allCommits, commits...)

		if !allPages {
			break
		}

		//
		// pagination is done via header
		//
		var exit = true
		ss := strings.Split(header, ",")
		for i:=0; i < len(ss); i++ {
			sss := strings.Split(strings.TrimSpace(ss[i]), ";")
			if len(sss) == 2 && sss[1] == " rel=\"next\"" {
				url = sss[0]
				url = url[1:]
				url = url[0:len(url)-1]
				exit = false
			} 
		} 
		if exit {
			break
		}
	}
	
	return allCommits, nil
}
//
// GetLastCommitOfPath is the commit that last changed path, reachable from ref
//
//	ref is a tag, a branch or a commit sha. The newest commit comes first, so
//	one of one page is the answer. A path no commit touches is an error, not
//	an empty commit: every file of a tree was put there by some commit.
//
func (c *Client) GetLastCommitOfPath(owner, repository, ref, path string) (GithubCommit, error) {

	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) +
		"/commits?sha=" + neturl.QueryEscape(ref) + "&path=" + neturl.QueryEscape(path) + "&per_page=1"

	if c.Verbose {
		fmt.Println(". github.GetLastCommitOfPath .. url = " + url)
	}

	contents, _, err := c.buildAndExecRequest("GET", url, "link")
	if err != nil {
		return GithubCommit{}, fmt.Errorf("github.GetLastCommitOfPath: %w", err)
	}

	var commits []GithubCommit
	if err := json.Unmarshal(contents, &commits); err != nil {
		return GithubCommit{}, fmt.Errorf("github.GetLastCommitOfPath: reading the answer from %s: %w", url, err)
	}
	if len(commits) == 0 {
		return GithubCommit{}, fmt.Errorf("github.GetLastCommitOfPath: no commit changed %s up to %s", path, ref)
	}

	return commits[0], nil
}
//
// get tree for owner, repository and tree-sha
//
//
//
//	The error since 2026-12-11: it was printed and an empty tree handed back,
//	so a tag github did not answer for - a spent rate limit - was walked as a
//	tag without files, and nothing said the import missed it.
// @implements SR_23@1.3.1
func (c *Client) GetTree(owner, repository, sha string) (GithubTree, error) {

	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) + "/git/trees/" + sha + "?recursive=true"

	var tree GithubTree

	if c.Verbose {
		fmt.Println(". github.GetTree .. url = " + url)
	}

	contents, header, err := c.buildAndExecRequest("GET", url, "link")
	if err != nil {
		return tree, fmt.Errorf("github.GetTree: %w", err)
	}

	// @todo: catch pagination
	if header != "" {
		fmt.Println(". github.GetTree .. url = " + url)
		fmt.Println(header)
	}

	if err := json.Unmarshal(contents, &tree); err != nil {
		return tree, fmt.Errorf("github.GetTree: reading the answer from %s: %w", url, err)
	}
	//	a tree github cut short lists not every file (SR_9, SR_23); it was
	//	used as if it were whole until 2026-12-11
	if tree.Truncated {
		return tree, fmt.Errorf("github.GetTree: %s answered a truncated tree, %d entries and not every file", url, len(tree.Tree))
	}
	return tree, nil
}

//
// get commit for owner, repository and commit-sha
//
// Note from https://docs.github.com/en/rest/commits/commits?apiVersion=2022-11-28
// If there are more than 300 files in the commit diff, 
// the response will include pagination link headers for the remaining files, 
// up to a limit of 3000 files. 
// Each page contains the static commit information, and the only changes are to the file listing.
//
//
// The error since 2026-12-11, as GetTree's.
func (c *Client) GetCommit(owner, repository, sha string) (commit GithubCommit, err error) {
	
	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) + "/commits/" + sha
	
	var firstTime = true
	
	for {
	
		if c.Verbose {	
			fmt.Println(". github.GetCommit .. url = " + url)
		}
		
		//	a value of its own for each page: decoded into the same one, a
		//	page with fewer files left the files of the page before in the
		//	rest of the slice, and a commit of more than 300 files lost some
		//	and repeated others - until 2026-12-11 (SR_25)
		var thisCommit GithubCommit
		contents, header, err := c.buildAndExecRequest("GET", url, "link")
		if err != nil {
			return commit, fmt.Errorf("github.GetCommit: %w", err)
		}

		if err := json.Unmarshal(contents, &thisCommit); err != nil {
			return commit, fmt.Errorf("github.GetCommit: reading the answer from %s: %w", url, err)
		}

		if firstTime {
			commit = thisCommit
			firstTime = false
		} else {
			commit.Files = append(commit.Files, thisCommit.Files...)
		}
		
		//
		// pagination is done via header
		//
		var exit = true
		ss := strings.Split(header, ",")
		for i:=0; i < len(ss); i++ {
			sss := strings.Split(strings.TrimSpace(ss[i]), ";")
			if len(sss) == 2 && sss[1] == " rel=\"next\"" {
				url = sss[0]
				url = url[1:]
				url = url[0:len(url)-1]
				exit = false
			} 
		} 
		if exit {
			break
		}
	}
	
	return commit, nil
}

//
// get blob for owner, repository and commit-sha
//
//
// The error since 2026-12-11, as GetTree's: an empty blob went on as a file
// with no content.
func (c *Client) GetBlob(owner, repository, sha string) (GithubBlob, error) {

	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) + "/git/blobs/" + sha

	var blob GithubBlob

	if c.Verbose {
		fmt.Println(". github.GetBlob .. url = " + url)
	}

	contents, _, err := c.buildAndExecRequest("GET", url, "")
	if err != nil {
		return blob, fmt.Errorf("github.GetBlob: %w", err)
	}
	if err := json.Unmarshal(contents, &blob); err != nil {
		return blob, fmt.Errorf("github.GetBlob: reading the answer from %s: %w", url, err)
	}
	return blob, nil
}

//
// get diff for owner, repository and two commit-sha
//
// @todo: where is the pagination?
//
// example:
// https://api.github.com/repos/git/git/compare/v2.2.0-rc1...v2.2.0-rc2
// githubClient.GetDiff("HCA", repository, "14982ce375c8e3d05b8e927d792ce70d4c95b5b0", "1a0b3894de685342fc846285d19c21a00356d39f")
//
// The error since 2026-12-11: it was discarded, and a failed request came
// back as an empty diff.
// @implements SR_28@1.1.1
func (c *Client) GetDiff(owner, repository, shaOld string, shaNew string) (CommitDiffReport, error) {

	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) + "/compare/" + shaOld + "..." + shaNew

	if c.Verbose {
		fmt.Println(". github.GetDiff .. url = " + url)
	}

	var diff CommitDiffReport
	contents, _, err := c.buildAndExecRequest("GET", url, "link")
	if err != nil {
		return diff, fmt.Errorf("github.GetDiff: %w", err)
	}
	if err := json.Unmarshal(contents, &diff); err != nil {
		return diff, fmt.Errorf("github.GetDiff: reading the answer from %s: %w", url, err)
	}
	return diff, nil
}

// repo is the owner and the repository as a path of the API, each escaped:
// a name with a space, a slash or a question mark went into the URL as it
// was until 2026-12-11, and asked another path than the one it named.
func repo(owner, repository string) string {
	return neturl.PathEscape(owner) + "/" + neturl.PathEscape(repository)
}

// GetContent is the content of a file named by its path, at a branch or a
// tag (SR_24), as the repository holds it, byte for byte (SR_12).
//
//	GET /repos/{owner}/{repo}/contents/{path}?ref= in the raw media type,
//	which answers the bytes themselves - up to 100 MB, where the json of the
//	contents stops at 1 MB. A path that names a folder answers its list in
//	json, which is no content of a file: an error.
//
// @implements SR_24@1.2.1, SR_12@1.3.1
func (c *Client) GetContent(owner, repository, ref, path string) ([]byte, error) {

	segments := strings.Split(strings.Trim(path, "/"), "/")
	for i, segment := range segments {
		segments[i] = neturl.PathEscape(segment)
	}
	url := c.BaseUrl + c.ApiPath + "/repos/" + repo(owner, repository) + "/contents/" + strings.Join(segments, "/") +
		"?ref=" + neturl.QueryEscape(ref)
	if c.Verbose {
		fmt.Println(". github.GetContent .. url = " + url)
	}
	contents, header, err := c.requestAccepting("GET", url, "application/vnd.github.raw+json")
	if err != nil {
		return nil, fmt.Errorf("github.GetContent: %w", err)
	}
	if strings.HasPrefix(header.Get("Content-Type"), "application/json") && strings.HasPrefix(strings.TrimSpace(string(contents)), "[") {
		return nil, fmt.Errorf("github.GetContent: %s is a folder at %s, not a file", path, ref)
	}
	return contents, nil
}

// GetCommitsWithFiles is the commits of a branch, each with its SHA, its
// author, its date and the files it changed (SR_25).
//
//	GetCommits answers the commits without their files, so each commit is
//	asked once more with GetCommit - one request per commit. What was read
//	before a request failed comes back with the error.
//
// @implements SR_25@1.2.1
func (c *Client) GetCommitsWithFiles(owner, repository, branch string) ([]GithubCommit, error) {

	commits, err := c.GetCommits(owner, repository, branch, true)
	if err != nil {
		return commits, err
	}
	for i := range commits {
		commit, err := c.GetCommit(owner, repository, commits[i].Sha)
		if err != nil {
			return commits[:i], err
		}
		commits[i].Files = commit.Files
	}
	return commits, nil
}

// GetCommitAuthors is the authors of the commits of a branch of a
// repository - the default branch where it is empty - each once, by name and
// email, in the order of their first commit in the answer (SR_27).
//
// @implements SR_27@1.2.1
func (c *Client) GetCommitAuthors(owner, repository, branch string) ([]GithubUser, error) {

	commits, err := c.GetCommits(owner, repository, branch, true)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var authors []GithubUser
	for _, commit := range commits {
		author := commit.Commit.Author
		key := author.Name + "\x00" + author.Email
		if seen[key] {
			continue
		}
		seen[key] = true
		authors = append(authors, GithubUser{Name: author.Name, Email: author.Email})
	}
	return authors, nil
}

