//go:build unit

package client

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// system is a server that answers as Confluence Cloud or a Confluence Data
// Center does, by path and query, and keeps what it was asked: the method,
// the path and query, the login and the cookies.
type system struct {
	mutex sync.Mutex
	asked []string
	url   string
}

func newSystem(t *testing.T, answers map[string]string, cookies map[string]string) *system {
	t.Helper()

	s := &system{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mutex.Lock()
		s.asked = append(s.asked, r.Method+" "+r.URL.RequestURI()+" "+r.Header.Get("Authorization")+" "+r.Header.Get("Cookie"))
		s.mutex.Unlock()
		answer, there := answers[r.URL.RequestURI()]
		if !there {
			http.NotFound(w, r)
			return
		}
		if cookie, set := cookies[r.URL.RequestURI()]; set {
			name, value, _ := strings.Cut(cookie, "=")
			http.SetCookie(w, &http.Cookie{Name: name, Value: value, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
		}
		_, _ = w.Write([]byte(answer))
	}))
	s.url = server.URL
	t.Cleanup(server.Close)
	return s
}

func (s *system) dataCenter() *Confluence {
	return NewConfluenceClient(s.url, "user", "token", false, false)
}

// cloud is the client as it is for a site of Confluence Cloud, at the local
// server.
func (s *system) cloud() *Confluence {
	client := NewConfluenceClient(s.url+"/wiki", "user", "token", false, false)
	client.Cloud = true
	return client
}

// The url says which of the two the system is: a site of Confluence Cloud,
// or a Data Center at a host of its own.
//
// @implements TC_1@1.1.1, TC_2@1.1.1
func Test_TheUrlNamesTheSystem(t *testing.T) {

	for address, cloud := range map[string]bool{
		"https://motor.atlassian.net/wiki":   true,
		"https://Motor.Atlassian.NET/wiki/":  true,
		"https://wiki.example.com":           false,
		"https://example.com/confluence":     false,
		"https://atlassian.net.example.com/": false,
	} {
		client := NewConfluenceClient(address, "user", "token", false, false)
		if client.Cloud != cloud {
			t.Errorf("%s: cloud %v, want %v", address, client.Cloud, cloud)
		}
		if strings.HasSuffix(client.BaseUrl, "/") {
			t.Errorf("%s: base url %s", address, client.BaseUrl)
		}
	}
}

// Each request is a GET; the user and the token go as a basic login, a token
// alone as a bearer, and without an access no login is sent. Each request
// carries the cookies the system set before: a cookie set anew replaces the
// one of its name, an answer that sets none keeps them.
//
// @implements TC_3@1.1.1, TC_4@1.1.1, TC_5@1.1.1, TC_14@1.1.1
func Test_GetWithTheLoginAndTheCookies(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/space?limit=100": `{"results": []}`,
		"/rest/api/content/1/child/attachment?expand=version,metadata.labels&limit=100": `{"results": []}`,
		"/rest/api/content/2/child/attachment?expand=version,metadata.labels&limit=100": `{"results": []}`,
		"/rest/api/content/3/child/attachment?expand=version,metadata.labels&limit=100": `{"results": []}`,
	}, map[string]string{
		"/rest/api/space?limit=100": "session=s1",
		"/rest/api/content/1/child/attachment?expand=version,metadata.labels&limit=100": "route=r1",
		"/rest/api/content/2/child/attachment?expand=version,metadata.labels&limit=100": "session=s2",
	})
	client := s.dataCenter()
	must(client.GetSpaces())
	must(client.GetAttachments("1"))
	must(client.GetAttachments("2"))
	must(client.GetAttachments("3"))
	login := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:token"))
	if len(s.asked) != 4 {
		t.Fatalf("asked %v", s.asked)
	}
	for _, each := range s.asked {
		if !strings.HasPrefix(each, "GET ") || !strings.Contains(each, login) {
			t.Errorf("asked %q: want GET with the basic login", each)
		}
	}
	for i, want := range []string{"", "session=s1", "session=s1; route=r1", "session=s2; route=r1"} {
		if got := s.asked[i][strings.LastIndex(s.asked[i], login)+len(login)+1:]; got != want {
			t.Errorf("request %d carried the cookies %q, want %q", i+1, got, want)
		}
	}

	s.asked = nil
	must(NewConfluenceClient(s.url, "", "pat", false, false).GetSpaces())
	must(NewConfluenceClient(s.url, "", "", false, false).GetSpaces())
	if len(s.asked) != 2 || !strings.Contains(s.asked[0], " Bearer pat ") || strings.Contains(s.asked[1], "Basic") || strings.Contains(s.asked[1], "Bearer") {
		t.Errorf("asked %v: want the token alone as bearer, then no login", s.asked)
	}
}

// The certificate of the system is checked; a server whose certificate is not
// trusted answers nothing, unless the client is made to skip the check.
//
// @implements TC_17@1.1.1, TC_18@1.1.1
func Test_TheCertificateIsChecked(t *testing.T) {

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"results": [{"key": "MOT"}]}`))
	}))
	defer server.Close()
	if spaces, err := NewConfluenceClient(server.URL, "user", "token", false, false).GetSpaces(); err == nil {
		t.Errorf("a certificate not trusted gave %v, want an error", spaces)
	}
	if spaces, err := NewConfluenceClient(server.URL, "user", "token", false, true).GetSpaces(); err != nil || len(spaces) != 1 {
		t.Errorf("with the check skipped: %v, want the space", spaces)
	}
}

// The versions the system answers with, asked each time: of a Data Center
// the server from its manifest, of Confluence Cloud none; the REST API 1 of
// both.
//
// @implements TC_19@1.1.1, TC_20@1.1.1, TC_21@1.1.1
func Test_GetServerInfo_TheVersions(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/applinks/1.0/manifest":      `<?xml version="1.0"?><manifest><name>Confluence</name><version>8.5.4</version><buildNumber>9012</buildNumber></manifest>`,
		"/wiki/rest/applinks/1.0/manifest": `<?xml version="1.0"?><manifest><name>Confluence</name><version>1000.0.0-abc</version><buildNumber>6452</buildNumber></manifest>`,
	}, nil)
	for want, client := range map[string]*Confluence{"server=8.5.4, rest-api=1": s.dataCenter(), "server=, rest-api=1": s.cloud()} {
		for range 2 {
			if info, err := client.GetServerInfo(); err != nil || info.Status != "ok" || info.Versions() != want {
				t.Errorf("%+v: %s, want ok and %s", info, info.Versions(), want)
			}
		}
	}
	if len(s.asked) != 4 {
		t.Errorf("asked %v: want the system asked each time", s.asked)
	}
	if info, err := NewConfluenceClient(s.url+"/nothing", "user", "token", false, false).GetServerInfo(); err == nil || info.Status == "ok" {
		t.Errorf("a server that does not answer: %+v", info)
	}
}

// A list of more than one page is read to its end, by the url of the next
// one: the spaces, the pages of a space, the attachments of a page.
//
// @implements TC_37@1.1.1, TC_38@1.1.1, TC_39@1.1.1
func Test_EveryPage(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/wiki/rest/api/space?limit=100":                   `{"results": [{"key": "MOT"}], "_links": {"next": "/rest/api/space?next=true&limit=100&start=1"}}`,
		"/wiki/rest/api/space?next=true&limit=100&start=1": `{"results": [{"key": "BRK"}], "_links": {}}`,
		"/wiki/rest/api/content?spaceKey=MOT&type=page&expand=version,ancestors&limit=100": `{"results": [{"id": "1", "title": "Home"}],
			"_links": {"next": "/rest/api/content?spaceKey=MOT&type=page&expand=version,ancestors&limit=100&start=1"}}`,
		"/wiki/rest/api/content?spaceKey=MOT&type=page&expand=version,ancestors&limit=100&start=1": `{"results": [{"id": "2", "title": "Specs"}]}`,
		"/wiki/rest/api/content/1/child/attachment?expand=version,metadata.labels&limit=100": `{"results": [{"id": "att3", "title": "a.pdf"}],
			"_links": {"next": "/rest/api/content/1/child/attachment?expand=version,metadata.labels&limit=100&start=1"}}`,
		"/wiki/rest/api/content/1/child/attachment?expand=version,metadata.labels&limit=100&start=1": `{"results": [{"id": "att4", "title": "b.png"}]}`,
	}, nil)
	client := s.cloud()
	var got []string
	for _, space := range must(client.GetSpaces()) {
		got = append(got, space.Key)
	}
	for _, page := range must(client.GetPages("MOT")) {
		got = append(got, page.ID+"="+page.Title)
	}
	for _, attachment := range must(client.GetAttachments("1")) {
		got = append(got, attachment.ID+"="+attachment.Title)
	}
	if strings.Join(got, " ") != "MOT BRK 1=Home 2=Specs att3=a.pdf att4=b.png" {
		t.Errorf("got %v", got)
	}
}

// The pages of a space as a tree, each with its id, its title and its
// version, the number and the date of it.
//
// @implements TC_31@1.1.1
func Test_ThePagesAsATree(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/content?spaceKey=MOT&type=page&expand=version,ancestors&limit=100": `{"results": [
			{"id": "1", "title": "Home", "version": {"number": 7, "when": "2026-12-01T10:00:00.000Z"}, "ancestors": []},
			{"id": "2", "title": "Specs", "version": {"number": 3, "when": "2026-12-02T10:00:00.000Z"}, "ancestors": [{"id": "1"}]},
			{"id": "4", "title": "SYS", "version": {"number": 1, "when": "2026-12-04T10:00:00.000Z"}, "ancestors": [{"id": "1"}, {"id": "2"}]},
			{"id": "3", "title": "Notes", "version": {"number": 2, "when": "2026-12-03T10:00:00.000Z"}, "ancestors": [{"id": "1"}]},
			{"id": "5", "title": "Other", "version": {"number": 1, "when": "2026-12-05T10:00:00.000Z"}, "ancestors": []}]}`,
	}, nil)
	var lines []string
	var walk func(pages []*ConfluencePage, indent string)
	walk = func(pages []*ConfluencePage, indent string) {
		for _, page := range pages {
			lines = append(lines, indent+page.ID+" "+page.Title+" v"+strconv.Itoa(page.Version.Number)+" "+page.Version.When.Format("2006-01-02"))
			walk(page.Children, indent+"  ")
		}
	}
	walk(must(s.dataCenter().GetPageTree("MOT")), "")
	want := strings.Join([]string{
		"1 Home v7 2026-12-01",
		"  2 Specs v3 2026-12-02",
		"    4 SYS v1 2026-12-04",
		"  3 Notes v2 2026-12-03",
		"5 Other v1 2026-12-05",
	}, "\n")
	if got := strings.Join(lines, "\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// The attachments of a page, each with its id, its file name and its version,
// the number and the date of it.
//
// @implements TC_32@1.1.1
func Test_TheAttachmentsWithTheirVersion(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/content/1/child/attachment?expand=version,metadata.labels&limit=100": `{"results": [
			{"id": "11", "title": "plan.pdf", "version": {"number": 2, "when": "2026-12-02T10:00:00.000Z"}},
			{"id": "12", "title": "logo.png", "version": {"number": 1, "when": "2026-12-01T10:00:00.000Z"}}]}`,
	}, nil)
	var got []string
	for _, attachment := range must(s.dataCenter().GetAttachments("1")) {
		got = append(got, attachment.ID+" "+attachment.Title+" v"+strconv.Itoa(attachment.Version.Number)+" "+attachment.Version.When.Format("2006-01-02"))
	}
	if strings.Join(got, ", ") != "11 plan.pdf v2 2026-12-02, 12 logo.png v1 2026-12-01" {
		t.Errorf("got %v", got)
	}
}

// The text of a page named by its id, in the storage format, at its newest
// version and at a version named; an attachment named by its id, byte for
// byte as Confluence holds it.
//
// @implements TC_35@1.1.1, TC_36@1.1.1, TC_40@1.1.1, TC_41@1.1.1
func Test_TheTextOfAPageAndAnAttachment(t *testing.T) {

	data := "\x89PNG\r\n\x1a\n\x00\x01\xff"
	s := newSystem(t, map[string]string{
		"/rest/api/content/1?expand=body.storage":                             `{"id": "1", "body": {"storage": {"value": "<p>newest <ac:link/></p>", "representation": "storage"}}}`,
		"/rest/api/content/1?status=historical&version=2&expand=body.storage": `{"id": "1", "body": {"storage": {"value": "<p>second</p>", "representation": "storage"}}}`,
		"/rest/api/content/11":                                                `{"id": "11", "_links": {"download": "/download/attachments/1/logo.png?version=1&api=v2"}}`,
		"/download/attachments/1/logo.png?version=1&api=v2":                   data,
	}, nil)
	client := s.dataCenter()
	if got := must(client.GetPage("1")); got != "<p>newest <ac:link/></p>" {
		t.Errorf("the newest text %q", got)
	}
	if got := must(client.GetPageForVersion("1", 2)); got != "<p>second</p>" {
		t.Errorf("the text of version 2 %q", got)
	}
	if got := must(client.GetAttachment("11")); !bytes.Equal(got, []byte(data)) {
		t.Errorf("the attachment %q, want %q", got, data)
	}
	if got, err := client.GetAttachment("99"); err == nil {
		t.Errorf("an attachment not there %q, want an error", got)
	}
}

// The versions of a page, each with its number, its author and its date:
// from the REST API of Confluence Cloud, from the experimental one of a Data
// Center, every page.
//
// @implements TC_42@1.1.1, TC_43@1.1.1
func Test_TheVersionsOfAPage(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/experimental/content/1/version?limit=100": `{"results": [
			{"number": 3, "when": "2026-12-03T10:00:00.000Z", "by": {"username": "ben", "displayName": "Ben"}}],
			"_links": {"next": "/rest/experimental/content/1/version?limit=100&start=1"}}`,
		"/rest/experimental/content/1/version?limit=100&start=1": `{"results": [
			{"number": 2, "when": "2026-12-02T10:00:00.000Z", "by": {"username": "anna", "displayName": "Anna"}}]}`,
		"/wiki/rest/api/content/1/version?limit=100": `{"results": [
			{"number": 3, "when": "2026-12-03T10:00:00.000Z", "by": {"accountId": "a-ben", "displayName": "Ben"}},
			{"number": 2, "when": "2026-12-02T10:00:00.000Z", "by": {"accountId": "a-anna", "displayName": "Anna"}}]}`,
	}, nil)
	for kind, client := range map[string]*Confluence{"dc": s.dataCenter(), "cloud": s.cloud()} {
		var got []string
		for _, version := range must(client.GetPageVersions("1")) {
			got = append(got, strconv.Itoa(version.Number)+" "+version.By.DisplayName+" "+version.By.Username+version.By.AccountID+" "+version.When.Format("2006-01-02"))
		}
		want := map[string]string{"dc": "3 Ben ben 2026-12-03, 2 Anna anna 2026-12-02", "cloud": "3 Ben a-ben 2026-12-03, 2 Anna a-anna 2026-12-02"}[kind]
		if strings.Join(got, ", ") != want {
			t.Errorf("%s: %v, want %s", kind, got, want)
		}
	}
}

// keepWaits makes the client keep its waits instead of waiting, with no
// share at random, and answers them.
func keepWaits(t *testing.T) *[]time.Duration {
	t.Helper()

	waits := &[]time.Duration{}
	kept, share := sleep, jitter
	sleep = func(wait time.Duration) { *waits = append(*waits, wait) }
	jitter = func(time.Duration) time.Duration { return 0 }
	t.Cleanup(func() { sleep, jitter = kept, share })
	return waits
}

// limited is a system that answers 429, with the headers of each answer in
// turn, until they run out, and then the spaces.
func limited(t *testing.T, headers ...map[string]string) (*Confluence, *int) {
	t.Helper()

	asked := new(int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*asked++
		if *asked > len(headers) {
			_, _ = w.Write([]byte(`{"results": []}`))
			return
		}
		for name, value := range headers[*asked-1] {
			w.Header().Set(name, value)
		}
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)
	return NewConfluenceClient(server.URL, "user", "token", false, false), asked
}

// A request the system answers with 401 or 5xx is made three times in all,
// one second longer apart each time; another error is said at once.
//
// @implements TC_10@1.1.1, TC_11@1.1.1, TC_12@1.1.1, TC_13@1.1.1
func Test_A401Or5xxIsAskedAgain(t *testing.T) {

	waits := keepWaits(t)
	for _, test := range []struct {
		name     string
		statuses []int
		asked    int
		waits    string
		refused  bool
	}{
		{"401, then the answer", []int{401}, 2, "[1s]", false},
		{"503 and 500, then the answer", []int{503, 500}, 3, "[1s 2s]", false},
		{"three times in all", []int{502, 502, 502}, 3, "[1s 2s]", true},
		{"403 at once", []int{403}, 1, "[]", true},
	} {
		*waits = nil
		asked := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			asked++
			if asked > len(test.statuses) {
				_, _ = w.Write([]byte(`{"results": []}`))
				return
			}
			w.WriteHeader(test.statuses[asked-1])
		}))
		_, err := NewConfluenceClient(server.URL, "user", "token", false, false).GetSpaces()
		server.Close()
		if (err != nil) != test.refused || asked != test.asked || fmt.Sprint(*waits) != test.waits {
			t.Errorf("%s: asked %d times, waited %v, error %v; want %d, %s, an error %v", test.name, asked, *waits, err,
				test.asked, test.waits, test.refused)
		}
	}
}

// A request asked again goes without the cookies the system set; the request
// after it carries them again.
//
// @implements TC_15@1.1.1, TC_16@1.1.1
func Test_AskedAgainWithoutTheCookies(t *testing.T) {

	keepWaits(t)
	for _, status := range []int{http.StatusServiceUnavailable, http.StatusTooManyRequests} {
		var cookies []string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookies = append(cookies, r.Header.Get("Cookie"))
			switch len(cookies) {
			case 1:
				http.SetCookie(w, &http.Cookie{Name: "session", Value: "s1", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
			case 2:
				w.WriteHeader(status)
				return
			}
			_, _ = w.Write([]byte(`{"results": []}`))
		}))
		client := NewConfluenceClient(server.URL, "user", "token", false, false)
		must(client.GetSpaces())
		must(client.GetSpaces())
		must(client.GetSpaces())
		server.Close()
		//	the first sets the cookie, the second is answered with the
		//	status and asked again, the third carries the cookie again
		if want := "[ session=s1  session=s1]"; fmt.Sprint(cookies) != want {
			t.Errorf("%d: the requests carried %q, want %s", status, cookies, want)
		}
	}
}

// A request the system answers with 429 is asked again, four times at most:
// after as long as the answer asks, or else twice as long as the time before,
// from one second on.
//
// @implements TC_46@1.1.1, TC_47@1.1.1, TC_48@1.1.1, TC_49@1.1.1
func Test_A429IsAskedAgain(t *testing.T) {

	waits := keepWaits(t)
	none := map[string]string{}
	retryAfter := func(seconds string) map[string]string { return map[string]string{"Retry-After": seconds} }
	for _, test := range []struct {
		name    string
		headers []map[string]string
		asked   int
		waits   string
		refused bool
	}{
		{"as long as asked", []map[string]string{retryAfter("3"), retryAfter("3")}, 3, "[3s 3s]", false},
		{"from one second on, twice as long", []map[string]string{none, none, none}, 4, "[1s 2s 4s]", false},
		{"twice the time asked before", []map[string]string{retryAfter("3"), none}, 3, "[3s 6s]", false},
		{"four times at most", []map[string]string{none, none, none, none, none}, 5, "[1s 2s 4s 8s]", true},
	} {
		*waits = nil
		client, asked := limited(t, test.headers...)
		_, err := client.GetSpaces()
		if (err != nil) != test.refused || *asked != test.asked || fmt.Sprint(*waits) != test.waits {
			t.Errorf("%s: asked %d times, waited %v, error %v; want %d, %s, an error %v", test.name, *asked, *waits, err,
				test.asked, test.waits, test.refused)
		}
	}
}

// bounded is a transport with a deadline, as reporter-connector keeps one per
// handler.
type bounded struct{ deadline time.Time }

func (b bounded) RoundTrip(req *http.Request) (*http.Response, error) {
	return http.DefaultTransport.RoundTrip(req)
}
func (b bounded) Deadline() time.Time { return b.deadline }

// A wait that would end after the deadline of the transport is not waited:
// the 429 is said at once.
//
// @implements TC_50@1.1.1
func Test_NoWaitPastTheDeadline(t *testing.T) {

	waits := keepWaits(t)
	client, asked := limited(t, map[string]string{"Retry-After": "60"})
	client.Client.Transport = bounded{deadline: time.Now().Add(10 * time.Second)}
	_, err := client.GetSpaces()
	if err == nil || !strings.Contains(err.Error(), "429") || *asked != 1 || len(*waits) != 0 {
		t.Errorf("asked %d times, waited %v, error %v; want once, no wait, the 429", *asked, *waits, err)
	}
}

// Each wait after a 429 is up to a fifth longer at random.
//
// @implements TC_51@1.1.1
func Test_AWaitUpToAFifthLonger(t *testing.T) {

	longer := map[bool]bool{}
	for range 1000 {
		share := jitter(10 * time.Second)
		if share < 0 || share > 2*time.Second {
			t.Fatalf("a share of %v of 10s, want up to 2s", share)
		}
		longer[share > 0] = true
	}
	if !longer[true] {
		t.Errorf("no share at random in 1000 waits")
	}
}

// Where an answer says no request is left, the next request waits as long as
// it asks; where one is left, or it asks for no time, it does not.
//
// @implements TC_52@1.1.1, TC_53@1.1.1, TC_54@1.1.1, TC_55@1.1.1
func Test_NoRequestLeft(t *testing.T) {

	waits := keepWaits(t)
	for _, test := range []struct {
		remaining, retryAfter, reset string
		wait                         bool
	}{
		{"0", "7", "", true},
		{"0", "", time.Now().Add(time.Hour).UTC().Format(time.RFC3339), true},
		{"0", "0", "", false},
		{"1", "7", "", false},
	} {
		*waits = nil
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-RateLimit-Remaining", test.remaining)
			if test.retryAfter != "" {
				w.Header().Set("Retry-After", test.retryAfter)
			}
			if test.reset != "" {
				w.Header().Set("X-RateLimit-Reset", test.reset)
			}
			_, _ = w.Write([]byte(`{"results": []}`))
		}))
		must(NewConfluenceClient(server.URL, "user", "token", false, false).GetSpaces())
		server.Close()
		switch {
		case !test.wait && len(*waits) != 0:
			t.Errorf("%+v: waited %v, want no wait", test, *waits)
		case test.wait && test.retryAfter == "7" && fmt.Sprint(*waits) != "[7s]":
			t.Errorf("%+v: waited %v, want [7s]", test, *waits)
		case test.wait && test.reset != "" && (len(*waits) != 1 || (*waits)[0] < 59*time.Minute || (*waits)[0] > time.Hour):
			t.Errorf("%+v: waited %v, want an hour, until the reset", test, *waits)
		}
	}
}

// A request the system answers with an error is said with its method, its
// url, its status and the first 200 characters of the answer; a system that
// cannot be reached with what the network said.
//
// @implements TC_8@1.1.1, TC_9@1.1.1
func Test_AnErrorIsSaid(t *testing.T) {

	answer := strings.Repeat("ä", 150) + strings.Repeat("x", 100)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(answer))
	}))
	client := NewConfluenceClient(server.URL, "user", "token", false, false)
	_, err := client.GetSpaces()
	want := "GET " + server.URL + "/rest/api/space?limit=100 answered 403 Forbidden: " + strings.Repeat("ä", 150) + strings.Repeat("x", 50) + " .."
	if err == nil || err.Error() != want {
		t.Errorf("error %v\nwant %s", err, want)
	}
	server.Close()
	client = NewConfluenceClient(server.URL, "user", "token", false, false)
	if _, err := client.GetSpaces(); err == nil || !strings.Contains(err.Error(), strings.TrimPrefix(server.URL, "http://")) {
		t.Errorf("a system gone: %v, want the url and what the network said", err)
	}
}

// must is the value of a call that has to succeed; an error ends the test.
func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// The labels and the content properties of a page, the labels and the media
// type of an attachment, as Confluence holds them.
//
// @implements TC_44@1.1.1, TC_45@1.1.1
func Test_TheLabelsPropertiesAndMediaType(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/content/1/label?limit=100":    `{"results": [{"prefix": "global", "name": "sys"}, {"prefix": "global", "name": "approved"}]}`,
		"/rest/api/content/1/property?limit=100": `{"results": [{"key": "status", "value": {"state": "released"}}]}`,
		"/rest/api/content/1/child/attachment?expand=version,metadata.labels&limit=100": `{"results": [
			{"id": "11", "title": "plan.pdf", "metadata": {"mediaType": "application/pdf", "labels": {"results": [{"name": "draft"}]}}}]}`,
	}, nil)
	client := s.dataCenter()
	if labels := must(client.GetLabels("1")); strings.Join(labels, " ") != "sys approved" {
		t.Errorf("labels %v", labels)
	}
	if properties := must(client.GetProperties("1")); len(properties) != 1 || properties[0].Key != "status" || string(properties[0].Value) != `{"state": "released"}` {
		t.Errorf("properties %+v", properties)
	}
	attachments := must(client.GetAttachments("1"))
	if len(attachments) != 1 || attachments[0].Metadata.MediaType != "application/pdf" || attachments[0].Metadata.Labels.Results[0].Name != "draft" {
		t.Errorf("attachments %+v", attachments)
	}
}
