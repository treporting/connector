//
// Package provides methods to access a ARTIFACTORY/JFROG-server via REST-API.
// Basic authentication is used.
//
//
// The REST-API is specified here:
//	https://jfrog.com/help/r/jfrog-rest-apis
//
//
// reminder which shouldn't be here:
// 	@hint: for getFile '/artifactory', not '/artifactory/api' is used. This is inconsistent!
//  @hint: there is an inconsistency on the api-endpoint for client.GetArtefacts() .. children.path within children.uri
//
package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"strings"
	"crypto/tls"
	"encoding/base64"
	"time"
)

var version string = "ArtifactoryClient v1.4"
var flagShowRequestResponse = false
var thisAuth Auth

type Client struct {
	BaseUrl		string
	ApiPath		string
	Client		*http.Client
	Auth		*Auth
	Verbose		bool
	Statistic	*Statistic
}
type Auth struct {
	Type	string
	State	string
	Login    string
	Password string
	SessionCookies	[]*http.Cookie
}
type Statistic struct {	
	CountGetArtifacts int
	CountGetProperties int
	CountGetFile int
}
// @implements SR_24@1.1.1
func NewClient(baseUrl string, apiPath string, login string, passw string, verbose bool, insecureSkipVerify bool) *Client {

	if verbose {
		fmt.Println(". " + version)
	}
	
	var thisStatistic Statistic
	
	var thisAuth Auth
	thisAuth.State = "not yet"
	//	Basic is what every request sends; it said OAuth until 2026-12-11
	thisAuth.Type = "Basic"
	thisAuth.Login = login
	thisAuth.Password = passw
	
	//	a time limit for each request, so that a server that never answers
	//	does not block for ever - there was none until 2026-12-11. Ten
	//	minutes, as a file may be large.
	client := &http.Client{
		Timeout: requestTimeout,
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
		Statistic:	&thisStatistic,
	}
}
// requestTimeout is how long a request may take in all.
const requestTimeout = 10 * time.Minute

func (c *Client) GetVersion() string {
	return version
}
//
//	The error since 2026-12-11: it was printed and nil returned, so a
//	caller could not tell an empty answer from a failed one - and the status
//	was never read, so an error page came back as the data or the content
//	of a file (SR_6, SR_11, SR_15). An answer that is not a success is an
//	error with the url, the status and the first 200 characters of it.
// @implements SR_13@1.1.1, SR_15@1.1.1, SR_19@1.2.1, SR_25@1.1.1
func (c *Client) buildAndExecRequest(method string, url string, body io.Reader) ([]byte, error) {
	if c.Verbose {	
		fmt.Println(". artifactory.buildAndExecRequest .. url = " + url)
	}
	
	var req *http.Request
	var err error
	
	if body == nil {
		req, err = http.NewRequest(method, url, nil)
	} else {
		req, err = http.NewRequest(method, url, body)
	}
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, url, err)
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
	
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, url, err)
	}

	defer func() { _ = resp.Body.Close() }()
	contents, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, fmt.Errorf("%s %s: reading the answer: %w", method, url, err)
	}

	// store cookies
	//
	//	the ones this answer sets, each in place of the one of its name: an
	//	answer that set none dropped every cookie kept until 2026-12-11
	c.Auth.SessionCookies = keptCookies(c.Auth.SessionCookies, resp.Cookies())

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		detail := string(contents)
		if runes := []rune(detail); len(runes) > 200 {
			detail = string(runes[:200]) + " .."
		}
		return nil, fmt.Errorf("%s %s answered %s: %s", method, url, resp.Status, strings.TrimSpace(detail))
	}

	if flagShowRequestResponse {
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
	

	return contents, nil
}

// keptCookies is the cookies kept, each one set anew replaced, a new one
// added.
// @implements SR_25@1.1.1
func keptCookies(kept, set []*http.Cookie) []*http.Cookie {

	for _, cookie := range set {
		replaced := false
		for i := range kept {
			if kept[i].Name == cookie.Name {
				kept[i], replaced = cookie, true
			}
		}
		if !replaced {
			kept = append(kept, cookie)
		}
	}
	return kept
}

// escapedPath is a path of the repository as part of a URL: each segment
// escaped, the slashes kept. A name with a space, a question mark or a hash
// went in as it was until 2026-12-11, and asked another path.
func escapedPath(path string) string {

	segments := strings.Split(path, "/")
	for i, segment := range segments {
		segments[i] = neturl.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}
//
// get server info
//	the ping answers whether the server is there (SR_18), and
//	/api/system/version which version it runs - the version was never set
//	until 2026-12-11. A server that answers the ping and not the version - an
//	access that may not ask it - is there, with no version.
//
// @implements SR_18@2.1.1
func (c *Client) GetServerInfo() (ArtifactoryServerInfo, error) {

	url := c.BaseUrl + c.ApiPath + "/api/system/ping"
	var serverInfo ArtifactoryServerInfo
	if c.Verbose {
		fmt.Println(". artifactory.GetServerInfo .. url = " + url)
	}

	contents, err := c.buildAndExecRequest("GET", url, nil)
	if err != nil || strings.TrimSpace(string(contents)) != "OK" {
		serverInfo.Status = "connection error"
		if err == nil {
			err = fmt.Errorf("GET %s answered %q, not OK", url, contents)
		}
		return serverInfo, err
	}
	serverInfo.Status = "ok"

	if contents, err := c.buildAndExecRequest("GET", c.BaseUrl+c.ApiPath+"/api/system/version", nil); err == nil {
		var version struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(contents, &version) == nil {
			serverInfo.Version = version.Version
		}
	}
	return serverInfo, nil
}

// get decodes the answer of a GET into answer.
func (c *Client) get(what, url string, answer any) error {

	if c.Verbose {
		fmt.Println(". artifactory." + what + " .. url = " + url)
	}
	contents, err := c.buildAndExecRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("artifactory.%s: %w", what, err)
	}
	if err := json.Unmarshal(contents, answer); err != nil {
		return fmt.Errorf("artifactory.%s: reading the answer from %s: %w", what, url, err)
	}
	return nil
}

//
// get repositories
//
// @implements SR_20@1.1.1
func (c *Client) GetRepositories() ([]ArtifactoryRepository, error) {

	var response []ArtifactoryRepository
	err := c.get("GetRepositories", c.BaseUrl+c.ApiPath+"/api/repositories", &response)
	return response, err
}

//
// get repository by key
//
// @implements SR_26@1.1.1
func (c *Client) GetRepository(repositoryKey string) (ArtifactoryRepository, error) {

	var response ArtifactoryRepository
	err := c.get("GetRepository", c.BaseUrl+c.ApiPath+"/api/repositories/"+neturl.PathEscape(repositoryKey), &response)
	return response, err
}

//
// get artifacts for path
//	the path must include the repositoryKey
//
//	Each child carries its path in the form the path was given, the
//	repository first: JFrog names a child by its uri below the folder, and
//	the path stayed empty until 2026-12-11 (SR_21).
//
func (c *Client) GetArtifacts(path string) (ArtifactoryArtifact, error) {
	c.Statistic.CountGetArtifacts++

	var response ArtifactoryArtifact
	if err := c.get("GetArtifacts", c.BaseUrl+c.ApiPath+"/api/storage/"+escapedPath(path), &response); err != nil {
		return response, err
	}
	for i := range response.Children {
		if response.Children[i].Path == "" {
			response.Children[i].Path = strings.TrimSuffix(path, "/") + response.Children[i].Uri
		}
	}
	return response, nil
}

// GetChildren is the folders and files directly below a folder, each with
// its path, whether it is a folder, the date of its last change and who made
// it
//
//	The storage info of a folder names its children by path and kind only;
//	the date and the person are in the storage info of each child, one GET
//	for each. GetArtifacts, which Walk asks folder by folder, stays one GET.
//
// @implements SR_21@1.1.1
func (c *Client) GetChildren(path string) ([]ArtifactoryChild, error) {

	folder, err := c.GetArtifacts(path)
	if err != nil {
		return nil, err
	}
	children := make([]ArtifactoryChild, 0, len(folder.Children))
	for _, child := range folder.Children {
		info, err := c.GetArtifacts(child.Path)
		if err != nil {
			return children, err
		}
		children = append(children, ArtifactoryChild{Path: child.Path, Folder: child.Folder,
			LastModified: info.LastModified, ModifiedBy: info.ModifiedBy})
	}
	return children, nil
}

//
// get properties for artefact on path
//	the path must include the repositoryKey
//
// @implements SR_23@1.1.1
func (c *Client) GetProperties(path string) (ArtifactoryProperties, error) {
	c.Statistic.CountGetProperties++

	var response ArtifactoryProperties
	err := c.get("GetProperties", c.BaseUrl+c.ApiPath+"/api/storage/"+escapedPath(path)+"?properties", &response)
	return response, err
}

//
// get file for path
// 	@hint: endpoint '/artifactory', not '/artifactory/api' is used. This is inconsistent!
//
// @implements SR_14@1.1.1, SR_22@1.1.1
func (c *Client) GetFile(path string) ([]byte, error) {
	c.Statistic.CountGetFile++

	url := c.BaseUrl + c.ApiPath + "/" + escapedPath(path) + "?skipUpdateStats=true"
	if c.Verbose {
		fmt.Println(". artifactory.GetFile .. url = " + url)
	}
	content, err := c.buildAndExecRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("artifactory.GetFile: %w", err)
	}
	return content, nil
}

