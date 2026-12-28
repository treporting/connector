//go:build unit

package client

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// system is a server that answers as a Bitbucket Data Center or Bitbucket
// Cloud does, by path and query, and keeps what it was asked: the method, the
// path and query, the login and the cookies.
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
		_, _ = w.Write([]byte(strings.ReplaceAll(answer, "{server}", s.url)))
	}))
	s.url = server.URL
	t.Cleanup(server.Close)
	return s
}

func (s *system) dataCenter() *Bitbucket {
	return NewBitbucketClient(s.url, "/rest/api/1.0", "user", "token", false, false)
}

func (s *system) cloud() *Bitbucket {
	return NewBitbucketClient(s.url, "/2.0", "user", "token", false, false)
}

// The url of a repository says which REST API the client speaks, and names
// the workspace or the project and the repository; a url that names neither
// is an error.
//
// @implements TC_1@1.1.1, TC_2@1.1.1, TC_3@1.1.1
func Test_Open_TheUrlNamesTheAPI(t *testing.T) {

	for address, want := range map[string]string{
		"https://api.bitbucket.example.com/2.0/repositories/motor/ecu":           "cloud https://api.bitbucket.example.com /2.0 motor ecu",
		"https://git.example.com/bitbucket/rest/api/1.0/projects/MOT/repos/ecu/": "dc https://git.example.com/bitbucket /rest/api/1.0 MOT ecu",
		"https://git.example.com/rest/api/1.0/projects/MOT/repos/ecu":            "dc https://git.example.com /rest/api/1.0 MOT ecu",
	} {
		client, repository, err := Open(address, "user", "token", false)
		if err != nil {
			t.Errorf("%s: %v", address, err)
			continue
		}
		kind := "dc"
		if client.Cloud {
			kind = "cloud"
		}
		if got := strings.Join([]string{kind, client.BaseUrl, client.ApiPath, repository.Owner, repository.Slug}, " "); got != want {
			t.Errorf("%s: %s, want %s", address, got, want)
		}
		if client.Auth.Login != "user" || client.Auth.Password != "token" {
			t.Errorf("%s: the access %+v", address, client.Auth)
		}
	}
	for _, address := range []string{"git.example.com/rest/api/1.0/projects/MOT/repos/ecu", "https://git.example.com/projects/MOT/repos/ecu",
		"https://git.example.com/rest/api/1.0/projects/MOT", "https://api.bitbucket.example.com/2.0/repositories/motor"} {
		if _, _, err := Open(address, "user", "token", false); err == nil {
			t.Errorf("%s was taken", address)
		}
	}
}

// A list of more than one page is read to its end on a Data Center: the
// projects, the repositories of a project, the branches of a repository.
//
// @implements TC_25@1.1.1, TC_27@1.1.1, TC_29@1.1.1
func Test_EveryPage_DataCenter(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/1.0/projects?limit=100&start=0":                        `{"values": [{"key": "MOT"}], "isLastPage": false, "nextPageStart": 1}`,
		"/rest/api/1.0/projects?limit=100&start=1":                        `{"values": [{"key": "BRK"}], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos?limit=100&start=0":              `{"values": [{"slug": "ecu"}], "isLastPage": false, "nextPageStart": 1}`,
		"/rest/api/1.0/projects/MOT/repos?limit=100&start=1":              `{"values": [{"slug": "docs"}], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/branches?limit=100&start=0": `{"values": [{"displayId": "main", "latestCommit": "c1"}], "isLastPage": false, "nextPageStart": 1}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/branches?limit=100&start=1": `{"values": [{"displayId": "release", "latestCommit": "c2"}], "isLastPage": true}`,
	}, nil)
	client := s.dataCenter()
	var got []string
	for _, p := range must(client.GetProjects()) {
		got = append(got, p.Key)
	}
	for _, r := range must(client.GetRepositories("MOT")) {
		got = append(got, r.Slug)
	}
	for _, b := range must(client.GetBranches("MOT", "ecu")) {
		got = append(got, b.Displayid+"@"+b.Latestcommit)
	}
	if strings.Join(got, " ") != "MOT BRK ecu docs main@c1 release@c2" {
		t.Errorf("got %v", got)
	}
}

// A list of more than one page is read to its end on Bitbucket Cloud, by the
// url of the next page: the workspaces, the repositories of a workspace, the
// branches of a repository.
//
// @implements TC_26@1.1.1, TC_28@1.1.1, TC_30@1.1.1
func Test_EveryPage_Cloud(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/2.0/user/workspaces?pagelen=100":                             `{"values": [{"workspace": {"slug": "motor", "name": "Motor"}}], "next": "{server}/2.0/user/workspaces?pagelen=100&page=2"}`,
		"/2.0/user/workspaces?pagelen=100&page=2":                      `{"values": [{"workspace": {"slug": "brake", "name": "Brake"}}]}`,
		"/2.0/repositories/motor?pagelen=100":                          `{"values": [{"slug": "ecu"}], "next": "{server}/2.0/repositories/motor?pagelen=100&page=2"}`,
		"/2.0/repositories/motor?pagelen=100&page=2":                   `{"values": [{"slug": "docs"}]}`,
		"/2.0/repositories/motor/ecu/refs/branches?pagelen=100":        `{"values": [{"name": "main", "target": {"hash": "c1"}}], "next": "{server}/2.0/repositories/motor/ecu/refs/branches?pagelen=100&page=2"}`,
		"/2.0/repositories/motor/ecu/refs/branches?pagelen=100&page=2": `{"values": [{"name": "release", "target": {"hash": "c2"}}]}`,
	}, nil)
	client := s.cloud()
	var got []string
	for _, p := range must(client.GetProjects()) {
		got = append(got, p.Key+"="+p.Name)
	}
	for _, r := range must(client.GetRepositories("motor")) {
		got = append(got, r.Slug)
	}
	for _, b := range must(client.GetBranches("motor", "ecu")) {
		got = append(got, b.Displayid+"@"+b.Latestcommit)
	}
	if strings.Join(got, " ") != "motor=Motor brake=Brake ecu docs main@c1 release@c2" {
		t.Errorf("got %v", got)
	}
}

// The tags of a repository, each with the commit it names and the date of
// that commit, oldest first by that date - on a Data Center the date of the
// commit asked, on Bitbucket Cloud the date of the tag's target.
//
// @implements TC_15@1.1.1
func Test_Tags_OldestFirstWithTheDate(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/1.0/projects/MOT/repos/ecu/tags?limit=100&start=0": `{"values": [{"displayId": "L050.1", "latestCommit": "c2"}, {"displayId": "L050.0", "latestCommit": "c1"}], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/commits/c1":             `{"id": "c1", "committerTimestamp": 1796119200000}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/commits/c2":             `{"id": "c2", "committerTimestamp": 1796205600000}`,
		"/2.0/repositories/motor/ecu/refs/tags?pagelen=100": `{"values": [{"name": "L050.1", "target": {"hash": "c2", "date": "2026-12-02T10:00:00+00:00"}},
			{"name": "L050.0", "target": {"hash": "c1", "date": "2026-12-01T10:00:00+00:00"}}]}`,
	}, nil)
	for kind, tags := range map[string][]BitbucketTag{"dc": must(s.dataCenter().GetTags("MOT", "ecu")), "cloud": must(s.cloud().GetTags("motor", "ecu"))} {
		var got []string
		for _, tag := range tags {
			got = append(got, tag.Displayid+"@"+tag.Latestcommit+" "+tag.Date.UTC().Format("2006-01-02T15:04"))
		}
		if strings.Join(got, ", ") != "L050.0@c1 2026-12-01T10:00, L050.1@c2 2026-12-02T10:00" {
			t.Errorf("%s: %v, want each with its commit and its date, oldest first", kind, got)
		}
	}
}

// Each request is a GET with the user and the token as basic login, and
// carries the cookies the system set before: a cookie set anew replaces the
// one of its name, an answer that sets none keeps them.
//
// @implements TC_6@1.1.1, TC_9@1.1.1
func Test_GetWithTheLoginAndTheCookies(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/1.0/projects?limit=100&start=0":                    `{"values": [], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos?limit=100&start=0":          `{"values": [], "isLastPage": true}`,
		"/rest/api/1.0/projects/BRK/repos?limit=100&start=0":          `{"values": [], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/tags?limit=100&start=0": `{"values": [], "isLastPage": true}`,
	}, map[string]string{
		"/rest/api/1.0/projects?limit=100&start=0":           "session=s1",
		"/rest/api/1.0/projects/MOT/repos?limit=100&start=0": "route=r1",
		"/rest/api/1.0/projects/BRK/repos?limit=100&start=0": "session=s2",
	})
	client := s.dataCenter()
	must(client.GetProjects())
	must(client.GetRepositories("MOT"))
	must(client.GetRepositories("BRK"))
	must(client.GetTags("MOT", "ecu"))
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
}

// The certificate of the system is checked; a server whose certificate is not
// trusted answers nothing, unless the client is made to skip the check.
//
// @implements TC_10@1.1.1, TC_11@1.1.1
func Test_TheCertificateIsChecked(t *testing.T) {

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"values": [{"key": "MOT"}], "isLastPage": true}`))
	}))
	defer server.Close()
	if projects, err := NewBitbucketClient(server.URL, "/rest/api/1.0", "user", "token", false, false).GetProjects(); err == nil {
		t.Errorf("a certificate not trusted gave %v, want an error", projects)
	}
	if projects, err := NewBitbucketClient(server.URL, "/rest/api/1.0", "user", "token", false, true).GetProjects(); err != nil || len(projects) != 1 {
		t.Errorf("with the check skipped: %v, want the project", projects)
	}
}

// The versions the system answers with, asked each time: of a Data Center
// the server and the REST API 1.0; of Bitbucket Cloud no server and the REST
// API 2.0.
//
// @implements TC_12@1.1.1, TC_13@1.1.1, TC_14@1.1.1
func Test_GetServerInfo_TheVersions(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/1.0/application-properties": `{"version": "8.19.1", "buildNumber": "8019001", "displayName": "Bitbucket"}`,
		"/2.0/user":                            `{"display_name": "someone"}`,
	}, nil)
	for kind, client := range map[string]*Bitbucket{"server=8.19.1, rest-api=1.0": s.dataCenter(), "server=, rest-api=2.0": s.cloud()} {
		for range 2 {
			if info, err := client.GetServerInfo(); err != nil || info.Status != "ok" || info.Versions() != kind {
				t.Errorf("%+v: %s, want ok and %s", info, info.Versions(), kind)
			}
		}
	}
	if len(s.asked) != 4 {
		t.Errorf("asked %v: want the system asked each time", s.asked)
	}
	if info, err := NewBitbucketClient(s.url, "/rest/api/9.9", "user", "token", false, false).GetServerInfo(); err == nil || info.Status == "ok" {
		t.Errorf("a server that does not answer: %+v", info)
	}
}

// The commits of a branch, the newest first, each with its id, its author,
// its date and the files it changed - of any branch, at most as many as asked
// for.
//
// @implements TC_35@1.1.1, TC_36@1.1.1
func Test_TheCommitsOfABranch(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/1.0/projects/MOT/repos/ecu/commits?until=feature%2Fx&limit=100&start=0": `{"values": [
			{"id": "c3", "author": {"name": "ben", "emailAddress": "ben@example.com"}, "authorTimestamp": 1796292000000},
			{"id": "c2", "author": {"name": "anna", "emailAddress": "anna@example.com"}, "authorTimestamp": 1796205600000}], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/commits/c3/changes?limit=100&start=0": `{"values": [{"path": {"toString": "src/a.c"}, "type": "MODIFY"}], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/commits/c2/changes?limit=100&start=0": `{"values": [{"path": {"toString": "src/b.c"}, "type": "ADD"}], "isLastPage": true}`,
		"/2.0/repositories/motor/ecu/commits/feature%2Fx?pagelen=100": `{"values": [
			{"hash": "c3", "date": "2026-12-03T10:00:00+00:00", "author": {"raw": "ben <ben@example.com>"}},
			{"hash": "c2", "date": "2026-12-02T10:00:00+00:00", "author": {"raw": "anna <anna@example.com>", "user": {"display_name": "Anna"}}}]}`,
		"/2.0/repositories/motor/ecu/diffstat/c3?pagelen=100": `{"values": [{"status": "modified", "old": {"path": "src/a.c"}, "new": {"path": "src/a.c"}}]}`,
		"/2.0/repositories/motor/ecu/diffstat/c2?pagelen=100": `{"values": [{"status": "added", "old": null, "new": {"path": "src/b.c"}}]}`,
	}, nil)
	for kind, client := range map[string]*Bitbucket{"dc": s.dataCenter(), "cloud": s.cloud()} {
		owner := map[string]string{"dc": "MOT", "cloud": "motor"}[kind]
		var got []string
		for _, commit := range must(client.GetCommitsOnBranch(owner, "ecu", "feature/x", 0)) {
			line := fmt.Sprintf("%s %s <%s> %d", commit.ID, commit.Author.Name, commit.Author.Emailaddress, commit.Authortimestamp)
			for _, change := range commit.Changes {
				line += " " + change.Type + " " + change.Path.Tostring
			}
			got = append(got, line)
		}
		want := "c3 ben <ben@example.com> 1796292000000 MODIFY src/a.c, c2 anna <anna@example.com> 1796205600000 ADD src/b.c"
		if strings.Join(got, ", ") != want {
			t.Errorf("%s: %v\nwant %s", kind, got, want)
		}
		if limited := must(client.GetCommitsOnBranch(owner, "ecu", "feature/x", 1)); len(limited) != 1 || limited[0].ID != "c3" {
			t.Errorf("%s with a limit of 1: %+v, want the newest", kind, limited)
		}
	}
}

// The files changed from one commit to another, each with its path and how.
//
// @implements TC_37@1.1.1
func Test_TheChangesBetweenTwoCommits(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/1.0/projects/MOT/repos/ecu/compare/changes?from=c3&to=c1&limit=100&start=0": `{"values": [
			{"path": {"toString": "src/a.c"}, "type": "MODIFY"}, {"path": {"toString": "src/old.c"}, "type": "DELETE"}], "isLastPage": true}`,
		"/2.0/repositories/motor/ecu/diffstat/c3..c1?topic=false&pagelen=100": `{"values": [
			{"status": "modified", "old": {"path": "src/a.c"}, "new": {"path": "src/a.c"}}, {"status": "removed", "old": {"path": "src/old.c"}, "new": null}]}`,
	}, nil)
	for kind, changes := range map[string][]BitbucketChange{
		"dc": must(s.dataCenter().GetChangesBetween("MOT", "ecu", "c1", "c3")), "cloud": must(s.cloud().GetChangesBetween("motor", "ecu", "c1", "c3"))} {
		var got []string
		for _, change := range changes {
			got = append(got, change.Type+" "+change.Path.Tostring)
		}
		if strings.Join(got, ", ") != "MODIFY src/a.c, DELETE src/old.c" {
			t.Errorf("%s: %v, want each file with its path and how it changed", kind, got)
		}
	}
}

// Without an access the client sends no login: an empty one is refused where
// reading is open to anyone.
//
// @implements TC_5@1.1.1
func Test_NoAccessNoLogin(t *testing.T) {

	s := newSystem(t, map[string]string{"/2.0/repositories/motor?pagelen=100": `{"values": [{"slug": "ecu"}]}`}, nil)
	if repositories := must(NewBitbucketClient(s.url, "/2.0", "", "", false, false).GetRepositories("motor")); len(repositories) != 1 {
		t.Errorf("repositories %v", repositories)
	}
	if len(s.asked) != 1 || strings.Contains(s.asked[0], "Basic") {
		t.Errorf("asked %v: want no login", s.asked)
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
	client := NewBitbucketClient(server.URL, "/rest/api/1.0", "user", "token", false, false)
	_, err := client.GetProjects()
	want := "GET " + server.URL + "/rest/api/1.0/projects?limit=100&start=0 answered 403 Forbidden: " + strings.Repeat("ä", 150) + strings.Repeat("x", 50) + " .."
	if err == nil || err.Error() != want {
		t.Errorf("error %v\nwant %s", err, want)
	}
	server.Close()
	client = NewBitbucketClient(server.URL, "/rest/api/1.0", "user", "token", false, false)
	if _, err := client.GetProjects(); err == nil || !strings.Contains(err.Error(), strings.TrimPrefix(server.URL, "http://")) {
		t.Errorf("a system gone: %v, want the url and what the network said", err)
	}
}

// The files of a tag and of a branch, each with its path in the repository,
// on a Data Center and on Bitbucket Cloud.
//
// @implements TC_31@1.1.1, TC_32@1.1.1
func Test_GetFiles_OfATagAndOfABranch(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/1.0/projects/MOT/repos/ecu/files?at=v1&limit=100&start=0":   `{"values": ["README.md", "requirements/sr.yaml"], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/files?at=main&limit=100&start=0": `{"values": ["README.md", "requirements/sr.yaml"], "isLastPage": true}`,
		"/2.0/repositories/motor/ecu/src/v1/?pagelen=100": `{"values": [
			{"path": "README.md", "type": "commit_file"}, {"path": "requirements", "type": "commit_directory"}]}`,
		"/2.0/repositories/motor/ecu/src/v1/requirements/?pagelen=100": `{"values": [{"path": "requirements/sr.yaml", "type": "commit_file"}]}`,
		"/2.0/repositories/motor/ecu/src/main/?pagelen=100": `{"values": [
			{"path": "README.md", "type": "commit_file"}, {"path": "requirements", "type": "commit_directory"}]}`,
		"/2.0/repositories/motor/ecu/src/main/requirements/?pagelen=100": `{"values": [{"path": "requirements/sr.yaml", "type": "commit_file"}]}`,
	}, nil)
	for kind, client := range map[string]*Bitbucket{"dc": s.dataCenter(), "cloud": s.cloud()} {
		owner := map[string]string{"dc": "MOT", "cloud": "motor"}[kind]
		for _, ref := range []string{"v1", "main"} {
			files, err := client.GetFiles(owner, "ecu", ref, "")
			if err != nil || strings.Join(files, " ") != "README.md requirements/sr.yaml" {
				t.Errorf("%s at %s: %v %v, want README.md and requirements/sr.yaml", kind, ref, files, err)
			}
		}
	}
}

// The content of a file named by its path at a tag and at a branch, on a
// Data Center and on Bitbucket Cloud.
//
// @implements TC_33@1.1.1, TC_34@1.1.1
func Test_GetContent_AtATagAndAtABranch(t *testing.T) {

	s := newSystem(t, map[string]string{
		"/rest/api/1.0/projects/MOT/repos/ecu/raw/requirements/sr.yaml?at=v1":   "at the tag",
		"/rest/api/1.0/projects/MOT/repos/ecu/raw/requirements/sr.yaml?at=main": "at the branch",
		"/2.0/repositories/motor/ecu/src/v1/requirements/sr.yaml":               "at the tag",
		"/2.0/repositories/motor/ecu/src/main/requirements/sr.yaml":             "at the branch",
	}, nil)
	for kind, client := range map[string]*Bitbucket{"dc": s.dataCenter(), "cloud": s.cloud()} {
		owner := map[string]string{"dc": "MOT", "cloud": "motor"}[kind]
		for ref, want := range map[string]string{"v1": "at the tag", "main": "at the branch"} {
			got, err := client.GetContent(owner, "ecu", ref, "requirements/sr.yaml")
			if err != nil || string(got) != want {
				t.Errorf("%s at %s: %q %v, want %q", kind, ref, got, err, want)
			}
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
