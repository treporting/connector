//go:build unit

package client

import (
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

// system is a server that answers as Jira Cloud or a Jira Data Center does,
// by path and query, and keeps what it was asked: the method, the path and
// query, and the login.
type system struct {
	mutex sync.Mutex
	asked []string
	url   string
}

func newSystem(t *testing.T, answers map[string]string) *system {
	t.Helper()

	s := &system{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mutex.Lock()
		s.asked = append(s.asked, r.Method+" "+r.URL.RequestURI()+" "+r.Header.Get("Authorization"))
		s.mutex.Unlock()
		answer, there := answers[r.URL.RequestURI()]
		if !there {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(strings.ReplaceAll(answer, "{server}", s.url)))
	}))
	s.url = server.URL
	t.Cleanup(server.Close)
	return s
}

func (s *system) dataCenter() *Jira {
	return NewJiraClient(s.url, "user", "token", false, false)
}

// cloud is the client as it is for a site of Jira Cloud, at the local server.
func (s *system) cloud() *Jira {
	client := NewJiraClient(s.url, "user", "token", false, false)
	client.Cloud = true
	client.ApiPath = "/rest/api/3"
	return client
}

// The url says which of the two the system is, and so the REST API: 3 of a
// site of Jira Cloud, 2 of a Data Center at a host of its own.
//
// @implements TC_1@1.1.1, TC_2@1.1.1
func Test_TheUrlNamesTheAPI(t *testing.T) {

	for address, want := range map[string]string{
		"https://motor.atlassian.net":       "true /rest/api/3",
		"https://Motor.Atlassian.NET/":      "true /rest/api/3",
		"https://jira.example.com":          "false /rest/api/2",
		"https://example.com/jira/":         "false /rest/api/2",
		"https://atlassian.net.example.com": "false /rest/api/2",
	} {
		client := NewJiraClient(address, "user", "token", false, false)
		got := map[bool]string{true: "true", false: "false"}[client.Cloud] + " " + client.ApiPath
		if got != want {
			t.Errorf("%s: %s, want %s", address, got, want)
		}
		if strings.HasSuffix(client.BaseUrl, "/") {
			t.Errorf("%s: base url %s", address, client.BaseUrl)
		}
	}
}

// Each request is a GET; the user and the token go as a basic login, a token
// alone as a bearer, and without an access no login is sent.
//
// @implements TC_3@1.1.1, TC_4@1.1.1, TC_5@1.1.1, TC_6@1.1.1
func Test_GetWithTheLogin(t *testing.T) {

	s := newSystem(t, map[string]string{"/rest/api/2/project": `[]`})
	must(s.dataCenter().GetProjects())
	must(NewJiraClient(s.url, "", "pat", false, false).GetProjects())
	must(NewJiraClient(s.url, "", "", false, false).GetProjects())
	login := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:token"))
	want := []string{"GET /rest/api/2/project " + login, "GET /rest/api/2/project Bearer pat", "GET /rest/api/2/project "}
	if strings.Join(s.asked, "|") != strings.Join(want, "|") {
		t.Errorf("asked %q\nwant %q", s.asked, want)
	}
}

// The certificate of the system is checked; a server whose certificate is not
// trusted answers nothing, unless the client is made to skip the check.
//
// @implements TC_13@1.1.1, TC_14@1.1.1
func Test_TheCertificateIsChecked(t *testing.T) {

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"key": "MOT"}]`))
	}))
	defer server.Close()
	if projects, err := NewJiraClient(server.URL, "user", "token", false, false).GetProjects(); err == nil {
		t.Errorf("a certificate not trusted gave %v, want an error", projects)
	}
	if projects, err := NewJiraClient(server.URL, "user", "token", false, true).GetProjects(); err != nil || len(projects) != 1 {
		t.Errorf("with the check skipped: %v, want the project", projects)
	}
}

// The versions the system answers with, asked each time: the server as it
// names itself, from its manifest where it does not answer its server info,
// and the REST API the client speaks.
//
// @implements TC_15@1.1.1, TC_16@1.1.1, TC_17@1.1.1, TC_18@1.1.1
func Test_GetServerInfo_TheVersions(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/2/serverInfo":          `{"version": "9.12.2", "deploymentType": "Server"}`,
		"/rest/api/3/serverInfo":          `{"version": "1001.0.0-SNAPSHOT", "deploymentType": "Cloud"}`,
		"/old/rest/applinks/1.0/manifest": `<?xml version="1.0"?><manifest><name>Jira</name><version>8.20.1</version><buildNumber>820001</buildNumber></manifest>`,
	})
	old := NewJiraClient(s.url+"/old", "user", "token", false, false)
	for want, client := range map[string]*Jira{
		"server=9.12.2, rest-api=2": s.dataCenter(), "server=1001.0.0-SNAPSHOT, rest-api=3": s.cloud(), "server=8.20.1, rest-api=2": old} {
		for range 2 {
			if info, err := client.GetServerInfo(); err != nil || info.Status != "ok" || info.Versions() != want {
				t.Errorf("%+v: %s, want ok and %s", info, info.Versions(), want)
			}
		}
	}
	if info, err := NewJiraClient(s.url+"/nothing", "user", "token", false, false).GetServerInfo(); err == nil || info.Status == "ok" {
		t.Errorf("a server that does not answer: %+v", info)
	}
}

// The projects the access sees: of a Data Center in one answer, of Jira Cloud
// every page.
//
// @implements TC_29@1.1.1, TC_30@1.1.1
func Test_TheProjects(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/2/project":                                 `[{"id": "1", "key": "MOT"}, {"id": "2", "key": "BRK"}]`,
		"/rest/api/3/project/search?maxResults=100":           `{"values": [{"id": "1", "key": "MOT"}], "isLast": false, "nextPage": "{server}/rest/api/3/project/search?maxResults=100&startAt=1"}`,
		"/rest/api/3/project/search?maxResults=100&startAt=1": `{"values": [{"id": "2", "key": "BRK"}], "isLast": true}`,
	})
	for kind, client := range map[string]*Jira{"dc": s.dataCenter(), "cloud": s.cloud()} {
		var got []string
		for _, project := range must(client.GetProjects()) {
			got = append(got, project.ID+"="+project.Key)
		}
		if strings.Join(got, " ") != "1=MOT 2=BRK" {
			t.Errorf("%s: %v", kind, got)
		}
	}
}

// The versions of a project, every page, each with its id, its name, its
// release date and whether it is released, oldest first by that date; those
// without one after.
//
// @implements TC_19@1.1.1
func Test_TheVersionsOldestFirst(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/2/project/MOT/version?maxResults=100": `{"values": [
			{"id": "13", "name": "3.0", "released": false},
			{"id": "12", "name": "2.0", "released": true, "releaseDate": "2026-11-02"}],
			"isLast": false, "nextPage": "{server}/rest/api/2/project/MOT/version?maxResults=100&startAt=2"}`,
		"/rest/api/2/project/MOT/version?maxResults=100&startAt=2": `{"values": [
			{"id": "11", "name": "1.0", "released": true, "releaseDate": "2026-10-01"},
			{"id": "14", "name": "next", "released": false}], "isLast": true}`,
	})
	var got []string
	for _, version := range must(s.dataCenter().GetVersions("MOT")) {
		released := map[bool]string{true: "released", false: "open"}[version.Released]
		got = append(got, version.ID+" "+version.Name+" "+version.ReleaseDate+" "+released)
	}
	want := "11 1.0 2026-10-01 released, 12 2.0 2026-11-02 released, 13 3.0  open, 14 next  open"
	if strings.Join(got, ", ") != want {
		t.Errorf("got %v\nwant %s", got, want)
	}
}

// The issues of a project, every page, each with its key, its type, its
// summary and the date of its last change: a Data Center pages by start,
// Jira Cloud by a token.
//
// @implements TC_31@1.1.1, TC_32@1.1.1
func Test_TheIssuesOfAProject(t *testing.T) {

	issue := func(key, kind, summary, updated string) string {
		return `{"key": "` + key + `", "fields": {"issuetype": {"name": "` + kind + `"}, "summary": "` + summary + `", "updated": "` + updated + `"}}`
	}
	jql := "jql=project+%3D+%22MOT%22&fields=issuetype,summary,updated"
	s := newSystem(t, map[string]string{
		"/rest/api/2/search?" + jql + "&startAt=0&maxResults=100": `{"startAt": 0, "total": 2, "issues": [` +
			issue("MOT-1", "Bug", "brakes squeal", "2026-12-01T10:00:00.000+0100") + `]}`,
		"/rest/api/2/search?" + jql + "&startAt=1&maxResults=100": `{"startAt": 1, "total": 2, "issues": [` +
			issue("MOT-2", "Task", "new pads", "2026-12-02T10:00:00.000+0100") + `]}`,
		"/rest/api/3/search/jql?" + jql + "&maxResults=100": `{"isLast": false, "nextPageToken": "t/2", "issues": [` +
			issue("MOT-1", "Bug", "brakes squeal", "2026-12-01T10:00:00.000+0100") + `]}`,
		"/rest/api/3/search/jql?" + jql + "&maxResults=100&nextPageToken=t%2F2": `{"isLast": true, "issues": [` +
			issue("MOT-2", "Task", "new pads", "2026-12-02T10:00:00.000+0100") + `]}`,
	})
	for kind, client := range map[string]*Jira{"dc": s.dataCenter(), "cloud": s.cloud()} {
		var got []string
		for _, issue := range must(client.GetIssues("MOT")) {
			got = append(got, issue.Key+" "+issue.Fields.IssueType.Name+" "+issue.Fields.Summary+" "+issue.Fields.Updated.UTC().Format("2006-01-02T15:04"))
		}
		if strings.Join(got, ", ") != "MOT-1 Bug brakes squeal 2026-12-01T09:00, MOT-2 Task new pads 2026-12-02T09:00" {
			t.Errorf("%s: %v", kind, got)
		}
	}
}

// The issues fixed in a version, each with its key and the date of its last
// change; a version named in quotes, so that a space or a quote in its name
// does not break the query.
//
// @implements TC_28@1.1.1
func Test_TheIssuesOfAVersion(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/2/search?jql=project+%3D+%22MOT%22+AND+fixVersion+%3D+%22Release+2+%5C%22final%5C%22%22&fields=issuetype,summary,updated&startAt=0&maxResults=100": `{
			"startAt": 0, "total": 1, "issues": [{"key": "MOT-7", "fields": {"updated": "2026-12-03T10:00:00.000+0000"}}]}`,
	})
	issues := must(s.dataCenter().GetIssuesByVersion("MOT", `Release 2 "final"`))
	if len(issues) != 1 || issues[0].Key != "MOT-7" || issues[0].Fields.Updated.Format("2006-01-02") != "2026-12-03" {
		t.Errorf("issues %+v, asked %v", issues, s.asked)
	}
}

// The changes of an issue, each with its author, its date and the fields it
// changed, from what to what: of Jira Cloud every page, of a Data Center as
// it holds them with the issue.
//
// @implements TC_33@1.1.1, TC_34@1.1.1
func Test_TheChangesOfAnIssue(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/2/issue/MOT-1?expand=changelog&fields=updated": `{"key": "MOT-1", "changelog": {"total": 2, "histories": [
			{"id": "1", "author": {"name": "anna", "displayName": "Anna"}, "created": "2026-12-01T10:00:00.000+0000",
			 "items": [{"field": "status", "fromString": "Open", "toString": "In Progress"}]},
			{"id": "2", "author": {"name": "ben", "displayName": "Ben"}, "created": "2026-12-02T10:00:00.000+0000",
			 "items": [{"field": "Fix Version", "fromString": "", "toString": "2.0"}]}]}}`,
		"/rest/api/3/issue/MOT-1/changelog?maxResults=100": `{"values": [
			{"id": "1", "author": {"accountId": "a-anna", "displayName": "Anna"}, "created": "2026-12-01T10:00:00.000+0000",
			 "items": [{"field": "status", "fromString": "Open", "toString": "In Progress"}]}],
			"isLast": false, "nextPage": "{server}/rest/api/3/issue/MOT-1/changelog?maxResults=100&startAt=1"}`,
		"/rest/api/3/issue/MOT-1/changelog?maxResults=100&startAt=1": `{"values": [
			{"id": "2", "author": {"accountId": "a-ben", "displayName": "Ben"}, "created": "2026-12-02T10:00:00.000+0000",
			 "items": [{"field": "Fix Version", "fromString": "", "toString": "2.0"}]}], "isLast": true}`,
	})
	for kind, client := range map[string]*Jira{"dc": s.dataCenter(), "cloud": s.cloud()} {
		var got []string
		for _, change := range must(client.GetChanges("MOT-1")) {
			line := change.Author.DisplayName + " " + change.Created.Format("2006-01-02")
			for _, item := range change.Items {
				line += " " + item.Field + ": " + item.FromString + " -> " + item.ToString
			}
			got = append(got, line)
		}
		if strings.Join(got, ", ") != "Anna 2026-12-01 status: Open -> In Progress, Ben 2026-12-02 Fix Version:  -> 2.0" {
			t.Errorf("%s: %v", kind, got)
		}
	}
}

// A search for issues on a Data Center asks its first page alone and then
// the others four at once, and hands every issue in its order: the issues of
// a project as those of a version; Jira Cloud is read page after page.
//
// @implements TC_47@1.1.1, TC_48@1.1.1
func Test_TheIssuesInParallel(t *testing.T) {

	for name, search := range map[string]struct {
		jql  string
		read func(*Jira) ([]Issue, error)
	}{
		"project": {"project+%3D+%22MOT%22", func(c *Jira) ([]Issue, error) { return c.GetIssues("MOT") }},
		"version": {"project+%3D+%22MOT%22+AND+fixVersion+%3D+%222.0%22", func(c *Jira) ([]Issue, error) { return c.GetIssuesByVersion("MOT", "2.0") }},
	} {
		t.Run(name, func(t *testing.T) {
			at := "/rest/api/2/search?jql=" + search.jql + "&fields=issuetype,summary,updated&startAt="
			answers := map[string]string{}
			var want []string
			for page := range 7 {
				var issues []string
				for i := range 100 {
					if n := page*100 + i + 1; n <= 650 {
						key := "MOT-" + strconv.Itoa(n)
						want = append(want, key)
						issues = append(issues, `{"key": "`+key+`"}`)
					}
				}
				answers[at+strconv.Itoa(page*100)+"&maxResults=100"] =
					`{"startAt": ` + strconv.Itoa(page*100) + `, "total": 650, "issues": [` + strings.Join(issues, ",") + `]}`
			}
			var mutex sync.Mutex
			asked, open, most, firstDone := 0, 0, 0, false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				first := r.URL.RequestURI() == at+"0&maxResults=100"
				mutex.Lock()
				asked++
				open++
				most = max(most, open)
				if !first && !firstDone {
					t.Errorf("%s asked before the first page was answered", r.URL.RequestURI())
				}
				mutex.Unlock()
				time.Sleep(50 * time.Millisecond)
				mutex.Lock()
				open--
				firstDone = firstDone || first
				mutex.Unlock()
				answer, there := answers[r.URL.RequestURI()]
				if !there {
					http.NotFound(w, r)
					return
				}
				_, _ = w.Write([]byte(answer))
			}))
			defer server.Close()
			var got []string
			for _, issue := range must(search.read(NewJiraClient(server.URL, "user", "token", false, false))) {
				got = append(got, issue.Key)
			}
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("got %d issues, want %d in their order", len(got), len(want))
			}
			if asked != 7 || most != 4 {
				t.Errorf("asked %d pages, %d at once; want 7, 4 at once", asked, most)
			}
		})
	}
	s := newSystem(t, map[string]string{
		"/rest/api/3/search/jql?jql=project+%3D+%22MOT%22&fields=issuetype,summary,updated&maxResults=100": `{"isLast": true, "issues": [{"key": "MOT-1"}]}`,
	})
	if issues := must(s.cloud().GetIssues("MOT")); len(issues) != 1 {
		t.Errorf("cloud: %v", issues)
	}
}

// A request the system answers with an error is said with its method, its
// url, its status and the first 200 characters of the answer; a system that
// cannot be reached with what the network said.
//
// @implements TC_7@1.1.1, TC_8@1.1.1
func Test_AnErrorIsSaid(t *testing.T) {

	answer := strings.Repeat("ä", 150) + strings.Repeat("x", 100)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(answer))
	}))
	client := NewJiraClient(server.URL, "user", "token", false, false)
	_, err := client.GetProjects()
	want := "GET " + server.URL + "/rest/api/2/project answered 403 Forbidden: " + strings.Repeat("ä", 150) + strings.Repeat("x", 50) + " .."
	if err == nil || err.Error() != want {
		t.Errorf("error %v\nwant %s", err, want)
	}
	server.Close()
	client = NewJiraClient(server.URL, "user", "token", false, false)
	if _, err := client.GetProjects(); err == nil || !strings.Contains(err.Error(), strings.TrimPrefix(server.URL, "http://")) {
		t.Errorf("a system gone: %v, want the url and what the network said", err)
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

// answer is one answer of a system: its status and its headers.
type answer struct {
	status  int
	headers map[string]string
}

// answering is a Data Center that gives the answers in turn, until they run
// out, and then the projects; and how often it was asked.
func answering(t *testing.T, answers ...answer) (*Jira, *int) {
	t.Helper()

	asked := new(int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*asked++
		if *asked > len(answers) {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		for name, value := range answers[*asked-1].headers {
			w.Header().Set(name, value)
		}
		w.WriteHeader(answers[*asked-1].status)
	}))
	t.Cleanup(server.Close)
	return NewJiraClient(server.URL, "user", "token", false, false), asked
}

// A request the system answers with 401 or 5xx is made three times in all,
// one second longer apart each time; another error is said at once.
//
// @implements TC_9@1.1.1, TC_10@1.1.1, TC_11@1.1.1, TC_12@1.1.1
func Test_A401Or5xxIsAskedAgain(t *testing.T) {

	waits := keepWaits(t)
	for _, test := range []struct {
		name    string
		answers []answer
		asked   int
		waits   string
		refused bool
	}{
		{"401, then the answer", []answer{{status: 401}}, 2, "[1s]", false},
		{"503 and 500, then the answer", []answer{{status: 503}, {status: 500}}, 3, "[1s 2s]", false},
		{"three times in all", []answer{{status: 502}, {status: 502}, {status: 502}}, 3, "[1s 2s]", true},
		{"403 at once", []answer{{status: 403}}, 1, "[]", true},
	} {
		*waits = nil
		client, asked := answering(t, test.answers...)
		_, err := client.GetProjects()
		if (err != nil) != test.refused || *asked != test.asked || fmt.Sprint(*waits) != test.waits {
			t.Errorf("%s: asked %d times, waited %v, error %v; want %d, %s, an error %v", test.name, *asked, *waits, err,
				test.asked, test.waits, test.refused)
		}
	}
}

// A request the system answers with 429 is asked again, four times at most:
// after as long as the answer asks, or else twice as long as the time before,
// from one second on.
//
// @implements TC_37@1.1.1, TC_38@1.1.1, TC_39@1.1.1, TC_40@1.1.1
func Test_A429IsAskedAgain(t *testing.T) {

	waits := keepWaits(t)
	none := answer{status: 429}
	retryAfter := func(seconds string) answer { return answer{429, map[string]string{"Retry-After": seconds}} }
	for _, test := range []struct {
		name    string
		answers []answer
		asked   int
		waits   string
		refused bool
	}{
		{"as long as asked", []answer{retryAfter("3"), retryAfter("3")}, 3, "[3s 3s]", false},
		{"from one second on, twice as long", []answer{none, none, none}, 4, "[1s 2s 4s]", false},
		{"twice the time asked before", []answer{retryAfter("3"), none}, 3, "[3s 6s]", false},
		{"four times at most", []answer{none, none, none, none, none}, 5, "[1s 2s 4s 8s]", true},
	} {
		*waits = nil
		client, asked := answering(t, test.answers...)
		_, err := client.GetProjects()
		if (err != nil) != test.refused || *asked != test.asked || fmt.Sprint(*waits) != test.waits {
			t.Errorf("%s: asked %d times, waited %v, error %v; want %d, %s, an error %v", test.name, *asked, *waits, err,
				test.asked, test.waits, test.refused)
		}
	}
}

// Each wait after a 429 is up to a fifth longer at random.
//
// @implements TC_41@1.1.1
func Test_AWaitUpToAFifthLonger(t *testing.T) {

	longer := false
	for range 1000 {
		share := jitter(10 * time.Second)
		if share < 0 || share > 2*time.Second {
			t.Fatalf("a share of %v of 10s, want up to 2s", share)
		}
		longer = longer || share > 0
	}
	if !longer {
		t.Errorf("no share at random in 1000 waits")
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
// @implements TC_42@1.1.1
func Test_NoWaitPastTheDeadline(t *testing.T) {

	waits := keepWaits(t)
	client, asked := answering(t, answer{429, map[string]string{"Retry-After": "60"}})
	client.Client.Transport = bounded{deadline: time.Now().Add(10 * time.Second)}
	_, err := client.GetProjects()
	if err == nil || !strings.Contains(err.Error(), "429") || *asked != 1 || len(*waits) != 0 {
		t.Errorf("asked %d times, waited %v, error %v; want once, no wait, the 429", *asked, *waits, err)
	}
}

// Where an answer says no request is left, the next request waits as long as
// it asks; where one is left, or it asks for no time, it does not.
//
// @implements TC_43@1.1.1, TC_44@1.1.1, TC_45@1.1.1, TC_46@1.1.1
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
		headers := map[string]string{"X-RateLimit-Remaining": test.remaining}
		if test.retryAfter != "" {
			headers["Retry-After"] = test.retryAfter
		}
		if test.reset != "" {
			headers["X-RateLimit-Reset"] = test.reset
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			for name, value := range headers {
				w.Header().Set(name, value)
			}
			_, _ = w.Write([]byte(`[]`))
		}))
		must(NewJiraClient(server.URL, "user", "token", false, false).GetProjects())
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

// must is the value of a call that has to succeed; an error ends the test.
func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// The components of a project, each with its id, its name, its description,
// whether it is archived - named by a Data Center, not by Jira Cloud - and its
// assignee where it has one.
//
// @implements TC_35@1.1.1, TC_36@1.1.1
func Test_TheComponentsOfAProject(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/2/project/MOT/components": `[
			{"id": "1", "name": "brakes", "description": "the brake ECU", "archived": false, "assignee": {"name": "anna", "displayName": "Anna"}},
			{"id": "2", "name": "legacy", "description": "", "archived": true}]`,
		"/rest/api/3/project/MOT/components": `[
			{"id": "1", "name": "brakes", "description": "the brake ECU", "assignee": {"accountId": "a-anna", "displayName": "Anna"}},
			{"id": "2", "name": "legacy", "description": ""}]`,
	})
	for kind, client := range map[string]*Jira{"dc": s.dataCenter(), "cloud": s.cloud()} {
		var got []string
		for _, component := range must(client.GetComponents("MOT")) {
			assignee := ""
			if component.Assignee != nil {
				assignee = component.Assignee.DisplayName
			}
			got = append(got, component.ID+" "+component.Name+" "+component.Description+" "+strconv.FormatBool(component.Archived)+" "+assignee)
		}
		want := map[string]string{"dc": "1 brakes the brake ECU false Anna, 2 legacy  true ", "cloud": "1 brakes the brake ECU false Anna, 2 legacy  false "}[kind]
		if strings.Join(got, ", ") != want {
			t.Errorf("%s: %q\nwant %q", kind, strings.Join(got, ", "), want)
		}
	}
}

// The project of a repository from its url, as a browser shows it, on a site
// of Jira Cloud and on a Data Center below a path of its own; what follows
// the key is the browser's. A url that names no project is an error.
//
// @implements TC_55@1.1.1, TC_56@1.1.1, TC_57@1.1.1
func Test_TheProjectFromTheUrl(t *testing.T) {

	for address, want := range map[string]string{
		"https://example.atlassian.net/projects/MOT":          "https://example.atlassian.net MOT cloud",
		"https://issues.example.com/jira/projects/MOT/issues": "https://issues.example.com/jira MOT dc",
	} {
		c, key, err := Open(address, "user", "token", false)
		if err != nil {
			t.Errorf("%s: %v", address, err)
			continue
		}
		got := c.BaseUrl + " " + key + " " + map[bool]string{true: "cloud", false: "dc"}[c.Cloud]
		if got != want {
			t.Errorf("%s: %s, want %s", address, got, want)
		}
	}
	for _, address := range []string{"https://issues.example.com/jira", "https://issues.example.com/jira/projects/", "issues.example.com/projects/MOT"} {
		if _, _, err := Open(address, "user", "token", false); err == nil || !strings.Contains(err.Error(), "names no project") {
			t.Errorf("%s: %v", address, err)
		}
	}
}

// A version a run names, by its id or by its name, with its release date.
//
// @implements TC_21@1.1.1, TC_22@1.1.1, TC_23@1.1.1
func Test_TheVersionNamed(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/2/project/MOT/version?maxResults=100": `{"values": [
			{"id": "11", "name": "1.0", "releaseDate": "2026-10-01"},
			{"id": "12", "name": "11", "releaseDate": "2026-11-02"}], "isLast": true}`,
	})
	for named, want := range map[string]string{"1.0": "11 1.0 2026-10-01", "12": "12 11 2026-11-02", "11": "11 1.0 2026-10-01"} {
		version := must(s.dataCenter().GetVersion("MOT", named))
		if got := version.ID + " " + version.Name + " " + version.ReleaseDate; got != want {
			t.Errorf("%s: %s, want %s", named, got, want)
		}
	}
}

// A version or a project Jira does not hold is an error with the project and
// the name or the id it was named by.
//
// @implements TC_24@1.1.1, TC_25@1.1.1, TC_26@1.1.1, TC_27@1.1.1
func Test_AVersionOrAProjectNotHeld(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/2/project/MOT/version?maxResults=100": `{"values": [{"id": "11", "name": "1.0"}], "isLast": true}`,
		"/rest/api/2/project/MOT":                        `{"id": "1", "key": "MOT", "name": "motor"}`,
	})
	client := s.dataCenter()
	if _, err := client.GetVersion("MOT", "2.0"); err == nil || !strings.Contains(err.Error(), "project MOT") || !strings.Contains(err.Error(), "no version 2.0") {
		t.Errorf("version: %v", err)
	}
	if _, err := client.GetVersion("GONE", "1.0"); err == nil || !strings.Contains(err.Error(), "no project GONE") || !NotHeld(err) {
		t.Errorf("project of a version: %v", err)
	}
	if _, err := client.GetProject("GONE"); err == nil || !strings.Contains(err.Error(), "no project GONE") {
		t.Errorf("project: %v", err)
	}
	if project := must(client.GetProject("MOT")); project.Name != "motor" {
		t.Errorf("project %+v", project)
	}
}

// An issue as Jira answers it, byte for byte: every field, those the customer
// made among them, unmapped, and its links - each issue link with its type,
// its direction and the key it points to, and the parent of a subtask.
//
// @implements TC_52@1.1.1, TC_53@1.1.1, TC_54@1.1.1
func Test_AnIssueWithEveryField(t *testing.T) {

	issue := `{"key": "MOT-2", "fields": {"summary": "new pads", "customfield_10009": "REQ-7",
		"issuelinks": [{"type": {"name": "Blocks", "inward": "is blocked by", "outward": "blocks"}, "outwardIssue": {"key": "MOT-3"}},
			{"type": {"name": "Relates", "inward": "relates to", "outward": "relates to"}, "inwardIssue": {"key": "MOT-1"}}],
		"parent": {"key": "MOT-1"}}}`
	s := newSystem(t, map[string]string{
		"/rest/api/2/issue/MOT-2?fields=*all": issue,
		"/rest/api/3/issue/MOT-2?fields=*all": issue,
	})
	for kind, client := range map[string]*Jira{"dc": s.dataCenter(), "cloud": s.cloud()} {
		if got := string(must(client.GetIssue("MOT-2"))); got != issue {
			t.Errorf("%s: %s", kind, got)
		}
	}
}
