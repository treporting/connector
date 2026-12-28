//go:build unit

package routers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/connector/reporter/model"
)

// the routes of the svn page, asked of a server that answers as mod_dav_svn
// does: its url-base the folder subversion of a repository, its url-root the
// trunk

// the answers of the server, as mod_dav_svn gives them
const (
	svnBase = `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:"><D:response><D:propstat><D:prop>
<lp1:version-name xmlns:lp1="DAV:">1230</lp1:version-name>
<lp3:baseline-relative-path xmlns:lp3="http://subversion.tigris.org/xmlns/dav/">subversion</lp3:baseline-relative-path>
</D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat></D:response></D:multistatus>`
	svnRevisions = `<?xml version="1.0" encoding="utf-8"?>
<S:log-report xmlns:S="svn:" xmlns:D="DAV:">
<S:log-item><D:version-name>1240</D:version-name><D:creator-displayname>ben</D:creator-displayname><S:date>2026-12-03T08:00:00.000000Z</S:date><S:modified-path node-kind="file">/subversion/trunk/a.c</S:modified-path></S:log-item>
<S:log-item><D:version-name>1236</D:version-name><D:creator-displayname>anna</D:creator-displayname><S:date>2026-12-02T09:00:00.000000Z</S:date><S:added-path node-kind="dir">/subversion/tags/1.0</S:added-path></S:log-item>
</S:log-report>`
)

// svnEntries is a list report of a folder and the one entry it holds.
func svnEntries(folder string) string {
	return `<?xml version="1.0" encoding="utf-8"?>
<S:list-report xmlns:S="svn:" xmlns:D="DAV:">
<S:item node-kind="dir" created-rev="1230" date="2026-12-01T10:00:00.000000Z">` + folder + `<D:creator-displayname>anna</D:creator-displayname></S:item>
<S:item node-kind="file" size="5" created-rev="1230" date="2026-12-01T10:00:00.000000Z">` + folder + `/a.c<D:creator-displayname>anna</D:creator-displayname></S:item>
</S:list-report>`
}

// askSvn asks a route for system 7 of the server, the query after its id;
// the status, the body, the headers and what the server was asked, each as
// its method, its path and the report.
func askSvn(t *testing.T, route string, handler fiber.Handler, query string) (int, string, http.Header, []string) {
	t.Helper()

	var mutex sync.Mutex
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mutex.Lock()
		asked = append(asked, r.Method+" "+r.URL.Path+" "+string(body))
		mutex.Unlock()
		switch {
		case r.Method == "OPTIONS":
			w.Header().Set("SVN-Youngest-Rev", "1240")
		case r.Method == "PROPFIND" && r.URL.Path == "/repos/asf/subversion/":
			_, _ = w.Write([]byte(svnBase))
		case r.Method == "REPORT" && strings.Contains(string(body), "list-report"):
			folder := "/subversion" + strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/repos/asf/subversion"), "/")
			_, _ = w.Write([]byte(svnEntries(folder))) //nolint:gosec // G705: the server of the test answers the folder it was asked
		case r.Method == "REPORT" && strings.Contains(string(body), "log-report"):
			_, _ = w.Write([]byte(svnRevisions))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	saved := model.Systems.List
	model.Systems.List = []model.System{{ID: 7, System: "SVN", Name: "SVN",
		UrlBase: server.URL + "/repos/asf/subversion", UrlRoot: "/trunk", Username: "user", Password: "word"}}
	t.Cleanup(func() { model.Systems.List = saved })

	router := fiber.New()
	router.Get(route, handler)
	resp, err := router.Test(httptest.NewRequest(http.MethodGet, route+"?systemId=7"+query, nil), 10000)
	if err != nil {
		t.Fatalf("GET %s error = %v", route, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	header := resp.Header.Clone()
	header.Set("Content-Location", strings.TrimPrefix(header.Get("Content-Location"), server.URL))
	mutex.Lock()
	defer mutex.Unlock()
	return resp.StatusCode, string(body), header, append([]string(nil), asked...)
}

// the answer as a list, each row by its key
func rowsOf(t *testing.T, body string, key string) []string {
	t.Helper()
	var got []map[string]any
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("answered no json list: %v: %.300s", err, body)
	}
	var rows []string
	for _, row := range got {
		b, _ := json.Marshal(row[key])
		rows = append(rows, strings.Trim(string(b), `"`))
	}
	return rows
}

// no path: the entries of the url-root of the system, at the youngest
// revision, which the header names
//
// @implements TC_16@1.1.1
func Test_SvnEntries_AreThoseOfTheRootOfTheSystem(t *testing.T) {
	status, body, header, _ := askSvn(t, "/svn/entries", GetSvnEntries, "")
	paths := rowsOf(t, body, "path")
	if status != 200 || strings.Join(paths, " ") != "/subversion/trunk /subversion/trunk/a.c" {
		t.Errorf("%d %v, want the trunk and what it holds", status, paths)
	}
	if header.Get("SVN-Youngest-Rev") != "1240" {
		t.Errorf("SVN-Youngest-Rev = %q, want the youngest revision 1240", header.Get("SVN-Youngest-Rev"))
	}
}

// a path as the entries name it, from the root of the repository: the part
// of the url-base is taken off, as the server names it
//
// @implements TC_17@1.1.1
func Test_SvnEntries_OfATagAsTheEntriesNameIt(t *testing.T) {
	status, body, _, asked := askSvn(t, "/svn/entries", GetSvnEntries, "&path=/subversion/tags/1.0/build")
	paths := rowsOf(t, body, "path")
	if status != 200 || len(paths) == 0 || paths[0] != "/subversion/tags/1.0/build" {
		t.Fatalf("%d %.300s, want the entries of the tag", status, body)
	}
	listed := false
	for _, each := range asked {
		listed = listed || strings.HasPrefix(each, "REPORT /repos/asf/subversion/tags/1.0/build/ ")
	}
	if !listed {
		t.Errorf("asked %v, want the list of /tags/1.0/build below the url-base", asked)
	}
}

// a path without a / in front counts from the url-root, and the url read is
// the three put together
//
// @implements TC_18@1.1.1
func Test_SvnEntries_OfAPathFromTheUrlRoot(t *testing.T) {
	status, body, header, _ := askSvn(t, "/svn/entries", GetSvnEntries, "&path=build")
	paths := rowsOf(t, body, "path")
	if status != 200 || len(paths) == 0 || paths[0] != "/subversion/trunk/build" {
		t.Errorf("%d %v, want /subversion/trunk/build and what it holds", status, paths)
	}
	if want := "/repos/asf/subversion/trunk/build/"; header.Get("Content-Location") != want {
		t.Errorf("Content-Location = %q, want %q", header.Get("Content-Location"), want)
	}
}

// a path not below the url-base is an error of the request, said as such
//
// @implements TC_19@1.1.1
func Test_SvnEntries_RefuseAPathNotBelowTheUrlBase(t *testing.T) {
	status, body, _, _ := askSvn(t, "/svn/entries", GetSvnEntries, "&path=/other/trunk")
	if status != 400 || !strings.Contains(body, "not below the url-base") {
		t.Errorf("%d %s, want 400 and why", status, body)
	}
}

// no path: the newest hundred revisions of the system, the newest first,
// each with its author, its date and the paths it changed
//
// @implements TC_24@1.1.1
func Test_SvnRevisions_OfNoPathAreTheNewestOfTheSystem(t *testing.T) {
	status, body, header, asked := askSvn(t, "/svn/revisions", GetSvnRevisions, "")
	if status != 200 || strings.Join(rowsOf(t, body, "id"), " ") != "1240 1236" ||
		strings.Join(rowsOf(t, body, "createdFrom"), " ") != "ben anna" || !strings.Contains(body, "/subversion/trunk/a.c") {
		t.Fatalf("%d %.400s; want the revisions with author, date and paths, the newest first", status, body)
	}
	if header.Get("SVN-Youngest-Rev") != "1240" {
		t.Errorf("SVN-Youngest-Rev = %q, want the newest revision", header.Get("SVN-Youngest-Rev"))
	}
	report := ""
	for _, each := range asked {
		if strings.HasPrefix(each, "REPORT ") {
			report = each
		}
	}
	for _, part := range []string{"<S:start-revision>1240</S:start-revision>", "<S:end-revision>1</S:end-revision>", "<S:limit>100</S:limit>"} {
		if !strings.Contains(report, part) {
			t.Errorf("the report %q has no %s", report, part)
		}
	}
}

// a tag: the revisions that changed it, asked of the tag
//
// @implements TC_25@1.1.1
func Test_SvnRevisions_OfATag(t *testing.T) {
	status, _, _, asked := askSvn(t, "/svn/revisions", GetSvnRevisions, "&path=/subversion/tags/1.0/build")
	report := ""
	for _, each := range asked {
		if strings.HasPrefix(each, "REPORT ") {
			report = each
		}
	}
	if status != 200 || !strings.HasPrefix(report, "REPORT /repos/asf/subversion/tags/1.0/build/ ") || !strings.Contains(report, "<S:path></S:path>") {
		t.Errorf("%d, asked %q; want the revisions of the tag", status, report)
	}
}
