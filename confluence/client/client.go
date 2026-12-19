// Package client does the single requests of connector-confluence to
// CONFLUENCE, Confluence Cloud or a Confluence Data Center, over the REST API
// 1.0 both answer: the spaces, the pages of a space as a tree, the
// attachments of a page, the text of a page in its storage format and an
// attachment byte for byte, the versions of a page, and the versions the
// system answers with.
//
// Which of the two it is the client takes from the url: <site>.atlassian.net
// is Confluence Cloud, any other host a Data Center. They differ where the
// versions of a page are listed and in that Confluence Cloud names no version
// of its server.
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
	"strconv"
	"strings"
	"time"
)

// the path of the REST API, the same on both
const restAPI = "/rest/api"

// the version of the REST API at that path
const restAPIVersion = "1"

// the hosts of Confluence Cloud end in it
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

type Confluence struct {
	BaseUrl string
	Client  *http.Client
	Auth    *Auth
	Verbose bool
	// Confluence Cloud; otherwise a Data Center
	Cloud bool
}
type Auth struct {
	Login          string
	Token          string
	SessionCookies []*http.Cookie
}

// NewConfluenceClient is the client of the system at its url, <site>/wiki on
// Confluence Cloud or <host> of a Data Center, with the user and the token of
// the access: both as a basic login, the token alone - a personal access
// token of a Data Center - as a bearer; the certificate is checked unless
// insecureSkipVerify.
//
// @implements SR_1@1.1.1, SR_6@1.1.1
func NewConfluenceClient(baseUrl string, login string, token string, verbose bool, insecureSkipVerify bool) *Confluence {
	if verbose {
		fmt.Println(".ConfluenceClient v2.0")
	}
	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			//nolint:gosec // G402: off by default; the access asks for it for a server with its own certificate
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
		},
	}
	baseUrl = strings.TrimSuffix(baseUrl, "/")
	return &Confluence{
		BaseUrl: baseUrl,
		Client:  client,
		Auth:    &Auth{Login: login, Token: token},
		Verbose: verbose,
		Cloud:   isCloud(baseUrl),
	}
}

// isCloud is whether the url names a site of Confluence Cloud.
//
// @implements SR_1@1.1.1
func isCloud(baseUrl string) bool {
	parsed, err := url.Parse(baseUrl)
	return err == nil && strings.HasSuffix(strings.ToLower(parsed.Hostname()), cloudHost)
}

// api is the url of a path of the REST API.
func (c *Confluence) api(path string) string {
	return c.BaseUrl + restAPI + path
}

// keepCookies keeps the cookies an answer set: a cookie set anew replaces the
// one of its name, the others stay.
//
// @implements SR_5@1.1.1
func (c *Confluence) keepCookies(set []*http.Cookie) {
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

// ErrNotHeld is what the system does not hold, e.g. a page of a title.
var ErrNotHeld = errors.New("not held")

// NotHeld is whether an error says the system holds nothing at what was
// asked: an answer 404, or ErrNotHeld.
func NotHeld(err error) bool {
	var answer *AnswerError
	return errors.Is(err, ErrNotHeld) || (errors.As(err, &answer) && answer.StatusCode == http.StatusNotFound)
}

// failed prints why a request failed, for the log, and answers it as the
// error.
func failed(err error) error {
	fmt.Println(". error: " + err.Error())
	return err
}

// buildAndExecRequest sends a request with the login and the cookies the
// system set, and answers its body as it came; the error where it failed: the
// url, and the status and the first 200 characters of an answer with an
// error, or what the network said. A request answered 401 or 5xx is made
// three times in all, one second longer apart each time, and a request asked
// again goes without the cookies. It keeps to the rate limit of the system:
// a request answered 429 is asked again, four times at most, after as long as
// the answer asks, or else twice as long as the time before, from one second
// on, each wait up to a fifth longer at random; where an answer says no
// request is left, the next waits as long as it asks.
//
// @implements SR_2@1.1.1, SR_3@1.1.1, SR_4@1.1.1, SR_5@1.1.1, SR_22@1.1.1, SR_23@1.1.1
func (c *Confluence) buildAndExecRequest(method string, url string, accept string) ([]byte, error) {
	if c.Verbose {
		fmt.Println(". confluence.buildAndExecRequest .. url = " + url)
	}

	attempt, limited := 1, 0
	var previous time.Duration
	for again := false; ; again = true {
		resp, contents, err := c.send(method, url, accept, !again)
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
		if resp.StatusCode != http.StatusTooManyRequests && resp.Header.Get("X-RateLimit-Remaining") == "0" {
			if wait := askedWait(resp.Header); wait > 0 && c.mayWait(wait) {
				fmt.Printf(".. no request left, waiting %v: %s\n", wait, url)
				sleep(wait)
			}
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return nil, failed(answerError(method, url, resp, contents))
		}
		return contents, nil
	}
}

// answerError is an answer with an error, with the first 200 characters of
// its body.
func answerError(method string, url string, resp *http.Response, contents []byte) *AnswerError {
	//	the first 200 characters, not bytes: a cut in a character would leave
	//	half of it
	detail := string(contents)
	if runes := []rune(detail); len(runes) > 200 {
		detail = string(runes[:200]) + " .."
	}
	return &AnswerError{Method: method, URL: url, Status: resp.Status, StatusCode: resp.StatusCode,
		Detail: strings.TrimSpace(detail)}
}

// mayWait is whether a wait ends before the deadline the transport of the
// client keeps, where it keeps one, e.g. the budget of a handler of
// reporter-connector: a wait past it would only end in a request refused.
func (c *Confluence) mayWait(wait time.Duration) bool {
	bounded, keeps := c.Client.Transport.(interface{ Deadline() time.Time })
	return !keeps || time.Now().Add(wait).Before(bounded.Deadline())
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

// send makes one request with the login, and the cookies the system set where
// withCookies, and answers the answer and its body; the error where the
// network failed.
func (c *Confluence) send(method string, url string, accept string, withCookies bool) (*http.Response, []byte, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, nil, failed(fmt.Errorf("%s %s: %w", method, url, err))
	}
	for i := range c.Auth.SessionCookies {
		if withCookies {
			req.AddCookie(c.Auth.SessionCookies[i])
		}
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
	c.keepCookies(resp.Cookies())
	return resp, contents, nil
}

// get decodes the answer of a GET into answer.
func (c *Confluence) get(url string, answer any) error {
	contents, err := c.buildAndExecRequest("GET", url, "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(contents, answer); err != nil {
		return failed(fmt.Errorf("reading the answer of GET %s: %w", url, err))
	}
	return nil
}

// list reads every page of a list, following the url of the next one.
func list[T any](c *Confluence, url string) ([]T, error) {

	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	var all []T
	next := url + sep + "limit=" + strconv.Itoa(pageSize)
	for next != "" {
		var one page[T]
		if err := c.get(next, &one); err != nil {
			return nil, err
		}
		all = append(all, one.Results...)
		next = ""
		if one.Links.Next != "" && len(one.Results) > 0 {
			next = c.BaseUrl + one.Links.Next
		}
	}
	return all, nil
}

// GetServerInfo asks the system, each time it is called, whether it answers
// and with which versions: the server of a Data Center from its manifest,
// none of Confluence Cloud, and the REST API the client speaks.
//
// @implements SR_7@1.1.1
func (c *Confluence) GetServerInfo() (ConfluenceServerInfo, error) {

	info := ConfluenceServerInfo{Status: "connection error", RestAPI: restAPIVersion}
	url := c.BaseUrl + "/rest/applinks/1.0/manifest"
	contents, err := c.buildAndExecRequest("GET", url, "application/xml")
	if err != nil {
		return info, err
	}
	if err := xml.Unmarshal(contents, &info); err != nil {
		return info, failed(fmt.Errorf("reading the answer of GET %s: %w", url, err))
	}
	info.Status = "ok"
	info.RestAPI = restAPIVersion
	if c.Cloud {
		//	the manifest of Confluence Cloud names a build, no version of a server
		info.Version = ""
		info.BuildNumber = ""
	}
	return info, nil
}

// GetSpaces lists the spaces the access sees, every page.
//
// @implements SR_14@1.1.1
func (c *Confluence) GetSpaces() ([]ConfluenceSpace, error) {
	return list[ConfluenceSpace](c, c.api("/space"))
}

// GetPages lists the pages of a space, every page, each with its id, its
// title, its version - its number and date - and the pages above it.
//
// @implements SR_12@1.1.1, SR_15@1.1.1
func (c *Confluence) GetPages(spaceKey string) ([]ConfluencePage, error) {
	return list[ConfluencePage](c, c.api("/content?spaceKey="+url.QueryEscape(spaceKey)+"&type=page&expand=version,ancestors"))
}

// GetPageTree lists the pages of a space as a tree: the pages at its top,
// each with the pages right below it, as Confluence orders them.
//
// @implements SR_15@1.1.1
func (c *Confluence) GetPageTree(spaceKey string) ([]*ConfluencePage, error) {
	pages, err := c.GetPages(spaceKey)
	if err != nil {
		return nil, err
	}
	return Tree(pages), nil
}

// Tree puts pages into a tree by the page right above each, the last of its
// ancestors; a page whose parent is not among them is at the top.
//
// @implements SR_15@1.1.1
func Tree(pages []ConfluencePage) []*ConfluencePage {

	byID := make(map[string]*ConfluencePage, len(pages))
	nodes := make([]*ConfluencePage, len(pages))
	for i := range pages {
		node := pages[i]
		node.Children = nil
		nodes[i] = &node
		byID[node.ID] = &node
	}
	var top []*ConfluencePage
	for _, node := range nodes {
		if len(node.Ancestors) > 0 {
			if parent, there := byID[node.Ancestors[len(node.Ancestors)-1].ID]; there && parent != node {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		top = append(top, node)
	}
	return top
}

// GetPage fetches the text of a page named by its id, at its newest version,
// in the storage format Confluence holds it in.
//
// @implements SR_13@1.1.1, SR_17@1.1.1
func (c *Confluence) GetPage(pageID string) (string, error) {
	var page content
	if err := c.get(c.api("/content/"+url.PathEscape(pageID)+"?expand=body.storage"), &page); err != nil {
		return "", err
	}
	return page.Body.Storage.Value, nil
}

// GetPageForVersion fetches the text of a page named by its id at a version
// of it, in the storage format.
//
// @implements SR_13@1.1.1, SR_17@1.1.1
func (c *Confluence) GetPageForVersion(pageID string, version int) (string, error) {
	var page content
	if err := c.get(c.api("/content/"+url.PathEscape(pageID)+"?status=historical&version="+strconv.Itoa(version)+"&expand=body.storage"), &page); err != nil {
		return "", err
	}
	return page.Body.Storage.Value, nil
}

// GetAttachments lists the attachments of a page, every page, each with its
// id, its file name, its version - its number and date -, its labels and its
// media type.
//
// @implements SR_12@1.1.1, SR_16@1.1.1, SR_21@1.1.1
func (c *Confluence) GetAttachments(pageID string) ([]ConfluenceAttachment, error) {
	return list[ConfluenceAttachment](c, c.api("/content/"+url.PathEscape(pageID)+"/child/attachment?expand=version,metadata.labels"))
}

// GetAttachment fetches an attachment named by its id, at its newest
// version, byte for byte as Confluence holds it.
//
// @implements SR_13@1.1.1, SR_17@1.1.1
func (c *Confluence) GetAttachment(attachmentID string) ([]byte, error) {
	var attachment content
	if err := c.get(c.api("/content/"+url.PathEscape(attachmentID)), &attachment); err != nil {
		return nil, err
	}
	if attachment.Links.Download == "" {
		return nil, failed(fmt.Errorf("CONFLUENCE attachment %s names nothing to download", attachmentID))
	}
	return c.buildAndExecRequest("GET", c.BaseUrl+attachment.Links.Download, "*/*")
}

// GetPageVersions lists the versions of a page, every page, each with its
// number, its author and its date: the REST API of Confluence Cloud names
// them, a Data Center its experimental REST API.
//
// @implements SR_18@1.1.1
func (c *Confluence) GetPageVersions(pageID string) ([]ConfluenceVersion, error) {
	path := restAPI
	if !c.Cloud {
		path = "/rest/experimental"
	}
	return list[ConfluenceVersion](c, c.BaseUrl+path+"/content/"+url.PathEscape(pageID)+"/version")
}

// GetContent is a page or an attachment named by its id: its id, its type,
// its title and its version - its number and date. One the system does not
// hold is an error NotHeld says so of.
//
// @implements SR_8@1.1.1, SR_12@1.1.1
func (c *Confluence) GetContent(id string) (ConfluencePage, error) {
	var content ConfluencePage
	if err := c.get(c.api("/content/"+url.PathEscape(id)+"?expand=version"), &content); err != nil {
		return ConfluencePage{}, err
	}
	return content, nil
}

// FindPage is the page of a title in a space, with its id and its version.
// A space without a page of that title is an error NotHeld says so of.
//
// @implements SR_8@1.1.1, SR_9@1.1.1
func (c *Confluence) FindPage(spaceKey string, title string) (ConfluencePage, error) {
	var found page[ConfluencePage]
	if err := c.get(c.api("/content?spaceKey="+url.QueryEscape(spaceKey)+"&title="+url.QueryEscape(title)+"&type=page&expand=version"), &found); err != nil {
		return ConfluencePage{}, err
	}
	if len(found.Results) == 0 {
		return ConfluencePage{}, fmt.Errorf("CONFLUENCE space %s holds no page %q: %w", spaceKey, title, ErrNotHeld)
	}
	return found.Results[0], nil
}

// GetChildPages lists the pages right below a page, every page, each with
// its id, its title and its version.
//
// @implements SR_11@1.1.1
func (c *Confluence) GetChildPages(pageID string) ([]ConfluencePage, error) {
	return list[ConfluencePage](c, c.api("/content/"+url.PathEscape(pageID)+"/child/page?expand=version"))
}

// GetLabels lists the labels of a page or an attachment, as Confluence holds
// them.
//
// @implements SR_21@1.1.1
func (c *Confluence) GetLabels(id string) ([]string, error) {
	labels, err := list[ConfluenceLabel](c, c.api("/content/"+url.PathEscape(id)+"/label"))
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(labels))
	for _, label := range labels {
		names = append(names, label.Name)
	}
	return names, nil
}

// GetProperties lists the content properties of a page, each with its key
// and its value as Confluence holds it.
//
// @implements SR_21@1.1.1
func (c *Confluence) GetProperties(pageID string) ([]ConfluenceProperty, error) {
	return list[ConfluenceProperty](c, c.api("/content/"+url.PathEscape(pageID)+"/property"))
}
