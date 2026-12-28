//go:build unit

package routers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/connector/reporter/model"
)

// ask asks a route for system 7, a server that answers as the system of the
// kind does, by path and query; the status and the body.
func ask(t *testing.T, kind string, root string, answers map[string]string, route string, handler fiber.Handler, query string) (int, string) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if answer, there := answers[r.URL.RequestURI()]; there && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(answer))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	saved := model.Systems.List
	model.Systems.List = []model.System{{ID: 7, System: kind, Name: kind, UrlBase: server.URL + root, UrlRoot: "/rest/api/1.0",
		Username: "user", Password: "word"}}
	t.Cleanup(func() { model.Systems.List = saved })

	router := fiber.New()
	router.Get(route, handler)
	resp, err := router.Test(httptest.NewRequest(http.MethodGet, route+"?systemId=7"+query, nil), 10000)
	if err != nil {
		t.Fatalf("GET %s error = %v", route, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// what a bitbucket data center answers
var bitbucketAnswers = map[string]string{
	"/rest/api/1.0/projects?limit=100&start=0":                        `{"values": [{"key": "MOT", "name": "Motor"}], "isLastPage": true}`,
	"/rest/api/1.0/projects/MOT/repos?limit=100&start=0":              `{"values": [{"slug": "ecu", "name": "ECU"}], "isLastPage": true}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/branches?limit=100&start=0": `{"values": [{"displayId": "main", "latestCommit": "c2"}], "isLastPage": true}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/tags?limit=100&start=0":     `{"values": [{"displayId": "v1", "latestCommit": "c1"}], "isLastPage": true}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/commits/c1":                 `{"id": "c1", "committerTimestamp": 1796119200000}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/commits?until=main&limit=100&start=0": `{"values": [
		{"id": "c2", "author": {"name": "anna"}, "authorTimestamp": 1796205600000}], "isLastPage": true}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/commits/c2/changes?limit=100&start=0": `{"values": [{"path": {"toString": "src/a.c"}, "type": "MODIFY"}], "isLastPage": true}`,
}

// the projects of a bitbucket system
//
// @implements TC_2@1.1.1
func Test_BitbucketProjects(t *testing.T) {
	status, body := ask(t, "BITBUCKET", "", bitbucketAnswers, "/bitbucket/projects", GetBitbucketProjects, "")
	if status != 200 || strings.Join(rowsOf(t, body, "key"), " ") != "MOT" {
		t.Errorf("%d %s, want the project", status, body)
	}
}

// the repositories of a bitbucket project
//
// @implements TC_6@1.1.1
func Test_BitbucketRepositories(t *testing.T) {
	status, body := ask(t, "BITBUCKET", "", bitbucketAnswers, "/bitbucket/repositories", GetBitbucketRepositories, "&project=MOT")
	if status != 200 || strings.Join(rowsOf(t, body, "slug"), " ") != "ecu" {
		t.Errorf("%d %s, want the repository", status, body)
	}
}

// the branches and the tags of a bitbucket repository
//
// @implements TC_10@1.1.1
func Test_BitbucketBranchesAndTags(t *testing.T) {
	status, body := ask(t, "BITBUCKET", "", bitbucketAnswers, "/bitbucket/branches", GetBitbucketBranches, "&project=MOT&repository=ecu")
	if status != 200 || strings.Join(rowsOf(t, body, "displayId"), " ") != "main" {
		t.Errorf("branches: %d %s", status, body)
	}
	status, body = ask(t, "BITBUCKET", "", bitbucketAnswers, "/bitbucket/tags", GetBitbucketTags, "&project=MOT&repository=ecu")
	if status != 200 || strings.Join(rowsOf(t, body, "displayId"), " ") != "v1" || !strings.Contains(body, "2026-12-01") {
		t.Errorf("tags: %d %s, want the tag with its date", status, body)
	}
}

// the commits of a branch with their author and their date, and the files a
// commit changed
//
// @implements TC_22@1.1.1, TC_23@1.1.1
func Test_BitbucketCommits(t *testing.T) {
	status, body := ask(t, "BITBUCKET", "", bitbucketAnswers, "/bitbucket/commits", GetBitbucketCommits, "&project=MOT&repository=ecu&branch=main")
	if status != 200 || strings.Join(rowsOf(t, body, "id"), " ") != "c2" || !strings.Contains(body, "anna") || !strings.Contains(body, "1796205600000") {
		t.Errorf("commits: %d %s, want the commit with its author and its date", status, body)
	}
	status, body = ask(t, "BITBUCKET", "", bitbucketAnswers, "/bitbucket/commit", GetBitbucketCommit, "&project=MOT&repository=ecu&commitID=c2")
	if status != 200 || strings.Join(rowsOf(t, body, "type"), " ") != "MODIFY" {
		t.Errorf("commit: %d %s, want the file it changed", status, body)
	}
}

// a system that answers with an error is answered 502 with why; one that
// holds nothing with an empty list
func Test_BitbucketFailedIs502(t *testing.T) {
	status, body := ask(t, "BITBUCKET", "", bitbucketAnswers, "/bitbucket/repositories", GetBitbucketRepositories, "&project=NONE")
	if status != http.StatusBadGateway || !strings.Contains(body, "404") {
		t.Errorf("%d %s, want 502 with the status of the system", status, body)
	}
	answers := map[string]string{"/rest/api/1.0/projects?limit=100&start=0": `{"values": [], "isLastPage": true}`}
	if status, body = ask(t, "BITBUCKET", "", answers, "/bitbucket/projects", GetBitbucketProjects, ""); status != 200 || body != "[]" {
		t.Errorf("%d %s, want an empty list", status, body)
	}
}
