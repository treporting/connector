//go:build unit

package jfrog

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/treporting/connector"
)

// the answers of Artifactory's storage api for libs-release/motor, as a
// server gives them: two libraries, one with a folder in it
var answers = map[string]string{
	"/artifactory/api/storage/libs-release/motor": `{"repo": "libs-release", "path": "/motor",
		"created": "2026-11-01T10:00:00.000Z", "children": [
		{"uri": "/1.2.4", "folder": true}, {"uri": "/1.2.3", "folder": true}, {"uri": "/README.md", "folder": false}]}`,
	"/artifactory/api/storage/libs-release/motor/1.2.3": `{"repo": "libs-release", "path": "/motor/1.2.3",
		"created": "2026-11-20T10:00:00.000Z", "children": [
		{"uri": "/requirements", "folder": true}, {"uri": "/README.md", "folder": false}]}`,
	"/artifactory/api/storage/libs-release/motor/1.2.4": `{"repo": "libs-release", "path": "/motor/1.2.4",
		"created": "2026-12-01T10:00:00.000Z", "children": []}`,
	"/artifactory/api/storage/libs-release/motor/1.2.3/requirements": `{"repo": "libs-release",
		"path": "/motor/1.2.3/requirements", "created": "2026-11-20T10:00:00.000Z", "children": [
		{"uri": "/software-requirements.yaml", "folder": false}]}`,
	"/artifactory/api/storage/libs-release/motor/1.2.3/requirements/software-requirements.yaml": `{"repo": "libs-release",
		"path": "/motor/1.2.3/requirements/software-requirements.yaml", "created": "2026-11-20T10:00:00.000Z",
		"lastModified": "2026-11-19T08:00:00.000Z", "size": "18"}`,
	"/artifactory/libs-release/motor/1.2.3/requirements/software-requirements.yaml": "requirements: []\r\n",
}

// server answers GET by path and keeps what it was asked; anything else is
// a 404 of the server.
func server(t *testing.T) (connector.Connector, *[]string) {
	t.Helper()

	var asked []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		if answer, there := answers[r.URL.Path]; there && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors": [{"status": 404, "message": "Unable to find item"}]}`))
	}))
	t.Cleanup(s.Close)
	conn, err := New(s.URL+"/artifactory/libs-release/motor", connector.Access{User: "u", Token: "p"})
	if err != nil {
		t.Fatal(err)
	}
	return conn, &asked
}

// -at 1.2.3: the folder 1.2.3 below the url; each file with its path below
// it, its content byte for byte, fetched without changing the download
// statistics, and the date of its last change as its identity - with GET
// requests alone.
//
// @implements TC_3@1.1.1, TC_5@1.1.1, TC_6@1.1.1, TC_7@1.1.1, TC_16@1.1.1, TC_25@1.1.1, TC_27@1.1.1
func Test_At_TheFolderNamed(t *testing.T) {

	conn, asked := server(t)
	label, err := conn.At("L050.0", "1.2.3", "")
	if err != nil {
		t.Fatal(err)
	}
	if label.Name != "L050.0" || label.Folder != "1.2.3" || label.Date.Format("2006-01-02") != "2026-11-20" {
		t.Errorf("label %+v", label)
	}
	var files []connector.File
	if err := conn.Walk(label, func(f connector.File) error { files = append(files, f); return nil }); err != nil {
		t.Fatal(err)
	}
	want := []connector.File{
		{Path: "/tag/L050.0/requirements/software-requirements.yaml", InRepository: "1.2.3/requirements/software-requirements.yaml"},
		{Path: "/tag/L050.0/README.md", InRepository: "1.2.3/README.md"},
	}
	if !slices.Equal(files, want) {
		t.Errorf("files\n%v\nwant\n%v", files, want)
	}
	content, err := conn.Content(label, files[0])
	if err != nil || string(content) != "requirements: []\r\n" {
		t.Errorf("content %q, %v: want it byte for byte", content, err)
	}
	if revision, err := conn.Revision(label, files[0]); err != nil || revision != "2026-11-19T08:00:00.000Z" {
		t.Errorf("revision %s, %v: want the date of the last change", revision, err)
	}
	for _, request := range *asked {
		if !strings.HasPrefix(request, "GET ") {
			t.Errorf("%s: GET requests alone", request)
		}
		if strings.HasPrefix(request, "GET /artifactory/libs-release/") && !strings.Contains(request, "skipUpdateStats=true") {
			t.Errorf("%s: the download statistics changed", request)
		}
	}
	if !strings.HasSuffix(conn.Name(), "/artifactory/libs-release/motor") || !strings.HasPrefix(conn.Name(), "JFROG/127.0.0.1:") {
		t.Errorf("name %s", conn.Name())
	}
}

// a folder the system does not hold: an error with its url; a revision
// named: an error, JFROG keeps none.
//
// @implements TC_1@1.1.1, TC_26@1.1.1
func Test_At_AFolderNotHeldOrARevision(t *testing.T) {

	conn, _ := server(t)
	if _, err := conn.At("L", "1.2.9", ""); err == nil || !strings.Contains(err.Error(), "/artifactory/api/storage/libs-release/motor/1.2.9") ||
		!strings.Contains(err.Error(), "404") {
		t.Errorf("%v, want the url and the status", err)
	}
	if _, err := conn.At("L", "1.2.3", "7"); err == nil || !strings.Contains(err.Error(), "no revisions") {
		t.Errorf("%v, want no revisions", err)
	}
}

// a library named alone is the folder of its name below the url, with the
// date it was created, oldest first by that date; a file beside them is none.
//
// @implements TC_24@1.1.1
func Test_Labels_TheFoldersBelowTheUrl(t *testing.T) {

	conn, _ := server(t)
	labels, err := conn.Labels()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, label := range labels {
		got = append(got, label.Name+" "+label.Folder+" "+label.Date.Format("2006-01-02"))
	}
	if !slices.Equal(got, []string{"1.2.3 1.2.3 2026-11-20", "1.2.4 1.2.4 2026-12-01"}) {
		t.Errorf("labels %v", got)
	}
}

// A url without /artifactory, one of /artifactory/ with no repository, and
// one over a scheme other than http or https are refused.
//
// @implements TC_28@1.1.1, TC_29@1.1.1, TC_30@1.1.1
func Test_New_AUrlOfNoRepository(t *testing.T) {
	for _, address := range []string{"https://jfrog.example.com/libs-release", "https://jfrog.example.com/artifactory/",
		"ftp://jfrog.example.com/artifactory/libs-release"} {
		if _, err := New(address, connector.Access{}); err == nil {
			t.Errorf("%s was taken", address)
		}
	}
}
