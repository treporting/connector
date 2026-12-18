// Package client does the single requests of connector-bitbucket to
// BITBUCKET, over the REST API 1.0 of a Bitbucket Data Center, with basic
// authentication: the projects, the repositories of a project, the branches
// and the tags of a repository, the commits of a branch and the changes of a
// commit.
//
// The REST API 1.0 is specified at
// https://developer.atlassian.com/server/bitbucket/rest/
package client

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type Bitbucket struct {
	BaseUrl string
	ApiPath string
	Client  *http.Client
	Auth    *Auth
	Verbose bool
}
type Auth struct {
	Type           string
	State          string
	Login          string
	Password       string
	SessionCookies []*http.Cookie
}

// NewBitbucketClient is the client of a Data Center at baseUrl, its REST API
// at apiPath, with the user and the token of the access; the certificate is
// checked unless insecureSkipVerify.
//
// @implements SR_1@1.1.1, SR_6@1.1.1
func NewBitbucketClient(baseUrl string, apiPath string, login string, passw string, verbose bool, insecureSkipVerify bool) *Bitbucket {
	if verbose {
		fmt.Println(".BitbucketClient v1.4")
	}

	var thisAuth Auth
	thisAuth.State = "not yet"
	thisAuth.Type = "OAuth"
	thisAuth.Login = login
	thisAuth.Password = passw

	client := &http.Client{
		//CheckRedirect: redirectPolicyFunc,
		Transport: &http.Transport{
			//nolint:gosec // G402: off by default; the access asks for it for a server with its own certificate
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
		},
	}

	return &Bitbucket{
		BaseUrl: baseUrl,
		ApiPath: apiPath,
		Client:  client,
		Auth:    &thisAuth,
		Verbose: verbose,
	}
}

// buildAndExecRequest sends a request with the login and the cookies the
// system set, and answers its body; nil where it failed, the reason printed.
//
// @implements SR_2@1.1.1, SR_5@1.1.1
func (c *Bitbucket) buildAndExecRequest(method string, url string) []byte {
	if c.Verbose {
		fmt.Println(". bitbucket.buildAndExecRequest .. url = " + url)
	}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		fmt.Println("error: on url = " + url)
		fmt.Println(err.Error())
		return nil
	}
	for i := range c.Auth.SessionCookies {
		req.AddCookie(c.Auth.SessionCookies[i])
	}
	a := c.Auth.Login + ":" + c.Auth.Password
	req.Header.Add("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(a)))

	resp, err := c.Client.Do(req)
	if err != nil {
		fmt.Println(". error: on url = " + url)
		fmt.Println(err.Error())
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	contents, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(". error: on url = " + url)
		fmt.Println(err.Error())
		return nil
	}

	// store cookies
	c.Auth.SessionCookies = resp.Cookies()

	if c.Verbose {
		for name, headers := range resp.Header {
			for _, h := range headers {
				fmt.Println("header : " + strings.ToLower(name) + " = " + h)
			}
		}
	}
	return contents
}

// GetServerInfo is the version of a Data Center, from its applinks manifest.
//
// @implements SR_7@1.1.1
func (c *Bitbucket) GetServerInfo() BitbucketServerInfo {

	url := c.BaseUrl + "/rest/applinks/1.0/manifest"
	var serverInfo BitbucketServerInfo
	if c.Verbose {
		fmt.Println(". bitbucket.GetServerInfo .. url = " + url)
	}

	contents := c.buildAndExecRequest("GET", url)

	if c.Verbose {
		fmt.Println("response .. ")
		fmt.Println(string(contents))
	}

	if contents != nil {
		err := xml.Unmarshal(contents, &serverInfo)
		if err != nil {
			fmt.Println(err.Error())
		}
		serverInfo.Status = "ok"
	} else {
		serverInfo.Status = "connection error"
	}

	return serverInfo
}

// GetProjects lists the projects of a Data Center the access sees, every page.
//
// @implements SR_15@1.1.1
func (c *Bitbucket) GetProjects() []BitbucketProject {

	url := c.BaseUrl + c.ApiPath + "/projects"
	indexLimit := 50
	indexStart := 0

	if c.Verbose {
		fmt.Println(". bitbucket.GetProjects .. url = " + url)
	}

	var allProjects []BitbucketProject
	for {

		newUrl := url + "?limit=" + strconv.Itoa(indexLimit) + "&start=" + strconv.Itoa(indexStart)
		if c.Verbose {
			fmt.Println(".. newUrl = " + newUrl)
		}

		contents := c.buildAndExecRequest("GET", newUrl)

		var response ResponseBitbucketProject
		err := json.Unmarshal(contents, &response)
		if err != nil {
			fmt.Println(err.Error())
		}

		allProjects = append(allProjects, response.Values...)
		indexStart = response.Nextpagestart

		if response.Islastpage || indexStart == 0 {
			break
		}
	}

	return allProjects
}

// GetRepositories lists the repositories of a project, every page.
//
// @implements SR_16@1.1.1
func (c *Bitbucket) GetRepositories(projectKey string) []BitbucketRepository {

	url := c.BaseUrl + c.ApiPath + "/projects/" + projectKey + "/repos"
	indexLimit := 50
	indexStart := 0

	if c.Verbose {
		fmt.Println(". bitbucket.GetRepositories .. url = " + url)
	}

	var allRepositories []BitbucketRepository
	for {

		newUrl := url + "?limit=" + strconv.Itoa(indexLimit) + "&start=" + strconv.Itoa(indexStart)
		if c.Verbose {
			fmt.Println(".. newUrl = " + newUrl)
		}

		contents := c.buildAndExecRequest("GET", newUrl)

		var response ResponseBitbucketRepositories
		err := json.Unmarshal(contents, &response)
		if err != nil {
			fmt.Println(err.Error())
		}

		allRepositories = append(allRepositories, response.Values...)
		indexStart = response.Nextpagestart

		if response.Islastpage || indexStart == 0 {
			break
		}
	}

	return allRepositories
}

// GetBranches lists the branches of a repository, every page.
//
// @implements SR_17@1.1.1
func (c *Bitbucket) GetBranches(projectKey string, repositoryKey string) []BitbucketBranch {

	url := c.BaseUrl + c.ApiPath + "/projects/" + projectKey + "/repos/" + repositoryKey + "/branches"
	indexLimit := 50
	indexStart := 0

	if c.Verbose {
		fmt.Println(". bitbucket.GetBranches .. url = " + url)
	}

	var allBranches []BitbucketBranch
	for {

		newUrl := url + "?limit=" + strconv.Itoa(indexLimit) + "&start=" + strconv.Itoa(indexStart)
		if c.Verbose {
			fmt.Println(".. newUrl = " + newUrl)
		}

		contents := c.buildAndExecRequest("GET", newUrl)

		var response ResponseBitbucketBranch
		err := json.Unmarshal(contents, &response)
		if err != nil {
			fmt.Println(err.Error())
		}

		allBranches = append(allBranches, response.Values...)
		indexStart = response.Nextpagestart

		if response.Islastpage || indexStart == 0 {
			break
		}
	}

	return allBranches
}

// GetTags lists the tags of a repository, each with the commit it names,
// every page.
//
// @implements SR_8@1.1.1, SR_17@1.1.1
func (c *Bitbucket) GetTags(projectKey string, repositoryKey string) []BitbucketTag {

	url := c.BaseUrl + c.ApiPath + "/projects/" + projectKey + "/repos/" + repositoryKey + "/tags"
	indexLimit := 50
	indexStart := 0

	if c.Verbose {
		fmt.Println(". bitbucket.GetTags .. url = " + url)
	}

	var allTags []BitbucketTag
	for {

		newUrl := url + "?limit=" + strconv.Itoa(indexLimit) + "&start=" + strconv.Itoa(indexStart)
		if c.Verbose {
			fmt.Println(".. newUrl = " + newUrl)
		}

		contents := c.buildAndExecRequest("GET", newUrl)

		var response ResponseBitbucketTag
		err := json.Unmarshal(contents, &response)
		if err != nil {
			fmt.Println(err.Error())
		}

		allTags = append(allTags, response.Values...)
		indexStart = response.Nextpagestart

		if response.Islastpage || indexStart == 0 {
			break
		}
	}

	return allTags
}

// GetCommitsOnBranch lists the commits of a branch, each with its id, its
// author and its date, every page; a branch other than master as the commits
// not on master.
//
// @implements SR_20@1.1.1
func (c *Bitbucket) GetCommitsOnBranch(projectKey string, repositoryKey string, branchKey string) []BitbucketCommit {

	var url string

	//
	// if branchKey is using the displayId only than
	// branchKey = strings.Replace(branchKey,"refs/heads/", "", -1)
	//

	//
	// /commits .. all commits until this branch
	// url = c.BaseUrl + c.ApiPath + "/projects/" + projectKey + "/repos/" + repositoryKey + "/commits?until=" + branchKey + "&merges=include"
	//

	if strings.Contains(branchKey, "master") {
		// /commits .. all commits on this branch
		url = c.BaseUrl + c.ApiPath + "/projects/" + projectKey + "/repos/" + repositoryKey + "/commits?include=" + branchKey + "&merges=include"
	} else {
		// /compare/commits .. all commits on this branch .. works for all but not master (!)
		url = c.BaseUrl + c.ApiPath + "/projects/" + projectKey + "/repos/" + repositoryKey + "/compare/commits?to=" + branchKey + "&exclude=refs/heads/master&merges=include"
	}

	indexLimit := 200
	indexStart := 0

	if c.Verbose {
		fmt.Println(". bitbucket.GetCommitsOnBranch .. url = " + url)
	}

	var allCommits []BitbucketCommit
	for {

		newUrl := url + "&limit=" + strconv.Itoa(indexLimit) + "&start=" + strconv.Itoa(indexStart)
		if c.Verbose {
			fmt.Println(".. newUrl = " + newUrl)
		}

		contents := c.buildAndExecRequest("GET", newUrl)

		var response ResponseBitbucketCommit
		err := json.Unmarshal(contents, &response)
		if err != nil {
			fmt.Println(err.Error())
		}

		allCommits = append(allCommits, response.Values...)
		indexStart = response.Nextpagestart

		if response.Islastpage || indexStart == 0 {
			break
		}
	}

	return allCommits
}

// GetChangesOnCommit lists the files a commit changed, each with its path and
// how, every page.
//
// @implements SR_20@1.1.1, SR_21@1.1.1
func (c *Bitbucket) GetChangesOnCommit(projectKey string, repositoryKey string, commitID string) []BitbucketChange {

	url := c.BaseUrl + c.ApiPath + "/projects/" + projectKey + "/repos/" + repositoryKey + "/commits/" + commitID + "/changes"

	indexLimit := 200
	indexStart := 0

	if c.Verbose {
		fmt.Println(". bitbucket.GetChangesOnCommit .. url = " + url)
	}

	var allChanges []BitbucketChange
	for {

		newUrl := url + "?limit=" + strconv.Itoa(indexLimit) + "&start=" + strconv.Itoa(indexStart)
		if c.Verbose {
			fmt.Println(".. newUrl = " + newUrl)
		}

		contents := c.buildAndExecRequest("GET", newUrl)

		var response ResponseBitbucketChange
		err := json.Unmarshal(contents, &response)
		if err != nil {
			fmt.Println(err.Error())
		}

		allChanges = append(allChanges, response.Values...)
		indexStart = response.Nextpagestart

		if response.Islastpage || indexStart == 0 {
			break
		}
	}

	return allChanges
}
