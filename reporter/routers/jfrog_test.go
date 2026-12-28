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

// askJfrog asks a route for system 7 of a server that answers as a jfrog
// system does, with GET only; the status, the body and what it was asked.
func askJfrog(t *testing.T, route string, handler fiber.Handler, query string) (int, string, []string) {
	t.Helper()

	answers := map[string]string{
		"/artifactory/api/repositories":                       `[{"key": "libs-release", "type": "LOCAL", "packageType": "generic"}]`,
		"/artifactory/api/storage/libs-release":               `{"children": [{"uri": "/library", "folder": true}, {"uri": "/README.md", "folder": false}]}`,
		"/artifactory/api/storage/libs-release/library":       `{"lastModified": "2026-12-02T10:00:00.000Z", "modifiedBy": "anna", "children": [{"uri": "/1.2.3", "folder": true}]}`,
		"/artifactory/api/storage/libs-release/README.md":     `{"lastModified": "2026-12-03T10:00:00.000Z", "modifiedBy": "ben"}`,
		"/artifactory/api/storage/libs-release/library/1.2.3": `{"lastModified": "2026-12-04T10:00:00.000Z", "modifiedBy": "anna"}`,
	}
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.Path)
		if answer, there := answers[r.URL.Path]; there && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(answer))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	saved := model.Systems.List
	model.Systems.List = []model.System{{ID: 7, System: "JFROG", Name: "JFROG", UrlBase: server.URL, UrlRoot: "/artifactory",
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
	return resp.StatusCode, string(body), asked
}

// the repositories of the system, each with its key, its kind and its
// package type
//
// @implements TC_7@1.1.1
func Test_JfrogRepositories(t *testing.T) {
	status, body, _ := askJfrog(t, "/jfrog/repositories", GetJfrogRepositories, "")
	if status != 200 || strings.Join(rowsOf(t, body, "key"), " ") != "libs-release" ||
		strings.Join(rowsOf(t, body, "type"), " ") != "LOCAL" || strings.Join(rowsOf(t, body, "packageType"), " ") != "generic" {
		t.Errorf("%d %s, want the repository with its key, its kind and its package type", status, body)
	}
}

// the items of a repository: the folders and files directly below it, or
// below a folder of it, each with its path from the repository on - asked
// with GET only, one folder at a time
//
// @implements TC_14@1.1.1, TC_15@1.1.1
func Test_JfrogItems_OneFolderAtATime(t *testing.T) {
	status, body, asked := askJfrog(t, "/jfrog/items", GetJfrogItems, "&repository=libs-release")
	if status != 200 || strings.Join(rowsOf(t, body, "path"), " ") != "libs-release/library libs-release/README.md" ||
		strings.Join(rowsOf(t, body, "modifiedBy"), " ") != "anna ben" {
		t.Errorf("%d %s, want the folder and the file below the repository", status, body)
	}
	status, body, _ = askJfrog(t, "/jfrog/items", GetJfrogItems, "&repository=libs-release&path=library")
	if status != 200 || strings.Join(rowsOf(t, body, "path"), " ") != "libs-release/library/1.2.3" {
		t.Errorf("%d %s, want the folder below library", status, body)
	}
	for _, each := range asked {
		if !strings.HasPrefix(each, "GET ") {
			t.Errorf("asked %s: want GET only", each)
		}
	}
	if status, _, _ := askJfrog(t, "/jfrog/items", GetJfrogItems, ""); status != 400 {
		t.Errorf("no repository named: %d, want 400", status)
	}
}
