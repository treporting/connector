//go:build unit

package routers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/connector/reporter/model"
)

// a github that answers the branches of one repository on two pages, as
// github does past 30 - main on the second, where it is for a repository
// with many branches, sorted by name
//
// @implements TC_8@1.1.1
func Test_GithubBranches_AreThoseOfEveryPage(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case "/api/v3/repos/org/repo/branches":
			w.Header().Set("Link", "<"+server.URL+`/api/v3/repos/org/repo/branches?page=2>; rel="next"`)
			_, _ = w.Write([]byte(`[{"name": "1-feature"}, {"name": "2-feature"}]`))
		case "/api/v3/repos/org/repo/branches?page=2":
			_, _ = w.Write([]byte(`[{"name": "main"}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	saved := model.Systems.List
	model.Systems.List = []model.System{{ID: 7, System: "GITHUB", Name: "GITHUB", UrlBase: server.URL, UrlRoot: "/api/v3", Password: "token"}}
	t.Cleanup(func() { model.Systems.List = saved })

	router := fiber.New()
	router.Get("/github/branches", GetGithubBranches)
	resp, err := router.Test(httptest.NewRequest(http.MethodGet, "/github/branches?systemId=7&organization=org&repository=repo", nil), 10000)
	if err != nil {
		t.Fatalf("GET /github/branches error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	var branches []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &branches); err != nil {
		t.Fatalf("answered no json list: %v: %s", err, body)
	}
	var names []string
	for _, b := range branches {
		names = append(names, b.Name)
	}
	if len(names) != 3 || names[2] != "main" {
		t.Errorf("branches = %v, want both pages, main last", names)
	}
}

// askGithub asks a route for system 7 of a server that answers as github
// does, one page each; the status and the body.
func askGithub(t *testing.T, route string, handler fiber.Handler, query string) (int, string) {
	t.Helper()

	answers := map[string]string{
		"/api/v3/user/orgs":                     `[{"login": "org", "id": 1}]`,
		"/api/v3/orgs/org/repos":                `[{"name": "repo", "full_name": "org/repo"}]`,
		"/api/v3/repos/org/repo/tags":           `[{"name": "v1.0"}]`,
		"/api/v3/repos/org/repo/git/trees/v1.0": `{"sha": "t1", "tree": [{"path": "docs", "type": "tree"}, {"path": "docs/a.md", "type": "blob"}], "truncated": false}`,
		"/api/v3/repos/org/repo/commits":        `[{"sha": "c2", "commit": {"author": {"name": "anna", "date": "2026-12-02T10:00:00Z"}}}]`,
		"/api/v3/repos/org/repo/commits/c2":     `{"sha": "c2", "commit": {"author": {"name": "anna", "date": "2026-12-02T10:00:00Z"}}, "files": [{"filename": "docs/a.md"}]}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if answer, there := answers[r.URL.Path]; there {
			_, _ = w.Write([]byte(answer))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	saved := model.Systems.List
	model.Systems.List = []model.System{{ID: 7, System: "GITHUB", Name: "GITHUB", UrlBase: server.URL, UrlRoot: "/api/v3", Password: "token"}}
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

// the organizations of the system
//
// @implements TC_1@1.1.1
func Test_GithubOrganizations(t *testing.T) {
	if status, body := askGithub(t, "/github/organizations", GetGithubOrganizations, ""); status != 200 || !strings.Contains(body, `"login":"org"`) {
		t.Errorf("%d %s, want the organization", status, body)
	}
}

// the repositories of an organization
//
// @implements TC_5@1.1.1
func Test_GithubRepositories(t *testing.T) {
	if status, body := askGithub(t, "/github/repositories", GetGithubRepositories, "&organization=org"); status != 200 || !strings.Contains(body, `"name":"repo"`) {
		t.Errorf("%d %s, want the repository", status, body)
	}
}

// the tags of a repository
//
// @implements TC_9@1.1.1
func Test_GithubTags(t *testing.T) {
	if status, body := askGithub(t, "/github/tags", GetGithubTags, "&organization=org&repository=repo"); status != 200 || !strings.Contains(body, `"name":"v1.0"`) {
		t.Errorf("%d %s, want the tag", status, body)
	}
}

// the files of a tag, each with its path in the repository
//
// @implements TC_12@1.1.1
func Test_GithubFiles(t *testing.T) {
	status, body := askGithub(t, "/github/files", GetGithubFiles, "&organization=org&repository=repo&treeID=v1.0")
	if status != 200 || !strings.Contains(body, `"path":"docs/a.md"`) {
		t.Errorf("%d %s, want the file with its path", status, body)
	}
}

// the commits of a branch with their author and their date, and of one
// commit the files it changed
//
// @implements TC_20@1.1.1, TC_21@1.1.1
func Test_GithubCommits(t *testing.T) {
	status, body := askGithub(t, "/github/commits", GetGithubCommits, "&organization=org&repository=repo&branch=main")
	if status != 200 || !strings.Contains(body, `"name":"anna"`) || !strings.Contains(body, "2026-12-02T10:00:00Z") {
		t.Errorf("%d %s, want the commit with its author and its date", status, body)
	}
	status, body = askGithub(t, "/github/commit", GetGithubCommit, "&organization=org&repository=repo&commitID=c2")
	if status != 200 || !strings.Contains(body, `"filename":"docs/a.md"`) {
		t.Errorf("%d %s, want the commit with the files it changed", status, body)
	}
}
