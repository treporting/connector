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

// dataCenter is a server that answers as the REST API 1.0 of a Bitbucket Data
// Center does, by path and query, and keeps what it was asked.
type dataCenter struct {
	mutex sync.Mutex
	asked []string
}

func newDataCenter(t *testing.T, answers map[string]string) (*Bitbucket, *dataCenter) {
	t.Helper()

	d := &dataCenter{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.mutex.Lock()
		d.asked = append(d.asked, r.Method+" "+r.URL.RequestURI()+" "+r.Header.Get("Authorization")+" "+r.Header.Get("Cookie"))
		d.mutex.Unlock()
		if answer, there := answers[r.URL.RequestURI()]; there {
			http.SetCookie(w, &http.Cookie{Name: "BITBUCKETSESSIONID", Value: "s" + fmt.Sprint(len(d.asked)), HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
			_, _ = w.Write([]byte(answer))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	return NewBitbucketClient(server.URL, "/rest/api/1.0", "user", "token", false, false), d
}

// A list of more than one page is read to its end: the projects, the
// repositories of a project, the branches and the tags of a repository, a tag
// with the commit it names.
//
// @verifies SR_8@1.1.1, SR_15@1.1.1, SR_16@1.1.1, SR_17@1.1.1
func Test_EveryPage(t *testing.T) {

	client, _ := newDataCenter(t, map[string]string{
		"/rest/api/1.0/projects?limit=50&start=0":                        `{"values": [{"key": "MOT"}], "isLastPage": false, "nextPageStart": 1}`,
		"/rest/api/1.0/projects?limit=50&start=1":                        `{"values": [{"key": "BRK"}], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos?limit=50&start=0":              `{"values": [{"slug": "ecu"}], "isLastPage": false, "nextPageStart": 1}`,
		"/rest/api/1.0/projects/MOT/repos?limit=50&start=1":              `{"values": [{"slug": "docs"}], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/branches?limit=50&start=0": `{"values": [{"displayId": "main"}], "isLastPage": false, "nextPageStart": 1}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/branches?limit=50&start=1": `{"values": [{"displayId": "release"}], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/tags?limit=50&start=0":     `{"values": [{"displayId": "L050.0", "latestCommit": "c1"}], "isLastPage": false, "nextPageStart": 1}`,
		"/rest/api/1.0/projects/MOT/repos/ecu/tags?limit=50&start=1":     `{"values": [{"displayId": "L050.1", "latestCommit": "c2"}], "isLastPage": true}`,
	})
	var got []string
	for _, p := range client.GetProjects() {
		got = append(got, p.Key)
	}
	for _, r := range client.GetRepositories("MOT") {
		got = append(got, r.Slug)
	}
	for _, b := range client.GetBranches("MOT", "ecu") {
		got = append(got, b.Displayid)
	}
	for _, tag := range client.GetTags("MOT", "ecu") {
		got = append(got, tag.Displayid+"@"+tag.Latestcommit)
	}
	if strings.Join(got, " ") != "MOT BRK ecu docs main release L050.0@c1 L050.1@c2" {
		t.Errorf("got %v", got)
	}
}

// Each request is a GET with the user and the token as basic login, and
// carries the cookies the system set in the answer before.
//
// @verifies SR_1@1.1.1, SR_2@1.1.1, SR_5@1.1.1
func Test_GetWithTheLoginAndTheCookies(t *testing.T) {

	client, d := newDataCenter(t, map[string]string{
		"/rest/api/1.0/projects?limit=50&start=0":           `{"values": [], "isLastPage": true}`,
		"/rest/api/1.0/projects/MOT/repos?limit=50&start=0": `{"values": [], "isLastPage": true}`,
	})
	client.GetProjects()
	client.GetRepositories("MOT")
	login := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:token"))
	if len(d.asked) != 2 {
		t.Fatalf("asked %v", d.asked)
	}
	for _, each := range d.asked {
		if !strings.HasPrefix(each, "GET ") || !strings.Contains(each, login) {
			t.Errorf("asked %q: want GET with the basic login", each)
		}
	}
	if strings.Contains(d.asked[0], "BITBUCKETSESSIONID") || !strings.HasSuffix(d.asked[1], "BITBUCKETSESSIONID=s1") {
		t.Errorf("asked %v: want the cookie of the first answer with the second request only", d.asked)
	}
}

// The certificate of the system is checked; a server whose certificate is not
// trusted answers nothing, unless the client is made to skip the check.
//
// @verifies SR_6@1.1.1
func Test_TheCertificateIsChecked(t *testing.T) {

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"values": [{"key": "MOT"}], "isLastPage": true}`))
	}))
	defer server.Close()
	if projects := NewBitbucketClient(server.URL, "/rest/api/1.0", "user", "token", false, false).GetProjects(); len(projects) != 0 {
		t.Errorf("a certificate not trusted gave %v", projects)
	}
	if projects := NewBitbucketClient(server.URL, "/rest/api/1.0", "user", "token", false, true).GetProjects(); len(projects) != 1 {
		t.Errorf("with the check skipped: %v, want the project", projects)
	}
}

// The version of a Data Center, from its applinks manifest.
//
// @verifies SR_7@1.1.1
func Test_GetServerInfo_TheVersion(t *testing.T) {

	client, _ := newDataCenter(t, map[string]string{
		"/rest/applinks/1.0/manifest": `<manifest><id>i</id><name>Bitbucket</name><typeId>stash</typeId><version>8.19.1</version></manifest>`,
	})
	if info := client.GetServerInfo(); info.Status != "ok" || info.Version != "8.19.1" {
		t.Errorf("info %+v, want ok and the version", info)
	}
}

// The commits of master are those it includes; of another branch those not on
// master. Each comes with its id, its author and its date, and the files a
// commit changed with their path and how.
//
// @verifies SR_20@1.1.1, SR_21@1.1.1
func Test_TheCommitsOfABranchAndTheirChanges(t *testing.T) {

	commits := `{"values": [{"id": "c2", "author": {"name": "anna"}, "authorTimestamp": 1765000000000}], "isLastPage": true}`
	client, _ := newDataCenter(t, map[string]string{
		"/rest/api/1.0/projects/MOT/repos/ecu/commits?include=master&merges=include&limit=200&start=0":                               commits,
		"/rest/api/1.0/projects/MOT/repos/ecu/compare/commits?to=feature&exclude=refs/heads/master&merges=include&limit=200&start=0": commits,
		"/rest/api/1.0/projects/MOT/repos/ecu/commits/c2/changes?limit=200&start=0":                                                  `{"values": [{"path": {"toString": "src/a.c"}, "type": "MODIFY"}], "isLastPage": true}`,
	})
	for _, branch := range []string{"master", "feature"} {
		got := client.GetCommitsOnBranch("MOT", "ecu", branch)
		if len(got) != 1 || got[0].ID != "c2" || got[0].Author.Name != "anna" || got[0].Authortimestamp == 0 {
			t.Errorf("%s: %+v, want the commit with its author and its date", branch, got)
		}
	}
	changes := client.GetChangesOnCommit("MOT", "ecu", "c2")
	if len(changes) != 1 || changes[0].Path.Tostring != "src/a.c" || changes[0].Type != "MODIFY" {
		t.Errorf("changes %+v, want the path and how it changed", changes)
	}
}
