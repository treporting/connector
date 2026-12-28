//go:build unit

package jira

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/treporting/connector"
)

// an issue as a Data Center answers it, with a field of the customer and its
// links
const issue = `{"key": "MOT-2", "fields": {"summary": "new pads", "customfield_10009": "REQ-7",
	"issuelinks": [{"type": {"name": "Blocks", "inward": "is blocked by", "outward": "blocks"}, "outwardIssue": {"key": "MOT-1"}}]}}`

// the fields the search of the issues asks for
const search = "&fields=issuetype,summary,updated&startAt=0&maxResults=100"

// the answers of a Data Center below /jira for a project MOT, by path and
// query: two versions, 1.0 released on 2026-10-01 and 2.0 on 2026-11-02, the
// two issues of the project, of which MOT-2 is fixed in 1.0, and MOT-2 with
// every field
var answers = map[string]string{
	"/jira/rest/api/2/project/MOT": `{"id": "1", "key": "MOT", "name": "motor"}`,
	"/jira/rest/api/2/project/MOT/version?maxResults=100": `{"values": [
		{"id": "12", "name": "2.0", "releaseDate": "2026-11-02"},
		{"id": "11", "name": "1.0", "releaseDate": "2026-10-01"}], "isLast": true}`,
	"/jira/rest/api/2/search?jql=project+%3D+%22MOT%22" + search: `{"startAt": 0, "total": 2, "issues": [
		{"key": "MOT-1", "fields": {"updated": "2026-12-01T10:00:00.000+0100"}},
		{"key": "MOT-2", "fields": {"updated": "2026-12-02T10:00:00.000+0100"}}]}`,
	"/jira/rest/api/2/search?jql=project+%3D+%22MOT%22+AND+fixVersion+%3D+%221.0%22" + search: `{"startAt": 0, "total": 1, "issues": [
		{"key": "MOT-2", "fields": {"updated": "2026-12-02T10:00:00.000+0100"}}]}`,
	"/jira/rest/api/2/issue/MOT-2?fields=*all": issue,
}

// project is the connector of the project MOT at a server that answers as a
// Data Center does, and 404 for anything else.
func project(t *testing.T) connector.Connector {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if answer, there := answers[r.URL.RequestURI()]; there && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errorMessages": ["not found"]}`))
	}))
	t.Cleanup(server.Close)
	conn, err := New(server.URL+"/jira/projects/MOT/issues", connector.Access{User: "user", Token: "token"})
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

// paths is the paths of the files Walk hands, each with its revision.
func paths(t *testing.T, conn connector.Connector, label connector.Label) string {
	t.Helper()

	var got []string
	err := conn.Walk(label, func(file connector.File) error {
		revision, err := conn.Revision(label, file)
		got = append(got, file.Path+" "+revision)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(got, ", ")
}

// The url names the project; one that names none is an error.
//
// @implements TC_56@1.1.1, TC_57@1.1.1
func Test_TheProjectOfTheUrl(t *testing.T) {

	if name := project(t).Name(); name != "JIRA/MOT" {
		t.Errorf("name %s", name)
	}
	if _, err := New("https://issues.example.com/jira", connector.Access{}); err == nil || !strings.Contains(err.Error(), "names no project") {
		t.Errorf("no project: %v", err)
	}
}

// The libraries are the versions, with their id and their release date,
// oldest first.
//
// @implements TC_20@1.1.1
func Test_TheVersionsAreTheLabels(t *testing.T) {

	labels, err := project(t).Labels()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, label := range labels {
		got = append(got, label.Name+" "+label.ID+" "+label.Date.Format(time.DateOnly)+" "+label.Folder)
	}
	if strings.Join(got, ", ") != "1.0 11 2026-10-01 1.0, 2.0 12 2026-11-02 2.0" {
		t.Errorf("labels %v", got)
	}
}

// A run names a version by its name or its id, or none for the project as it
// is at the time of the import; a revision, or a version or a project Jira
// does not hold, is an error.
//
// @implements TC_21@1.1.1, TC_22@1.1.1, TC_24@1.1.1, TC_26@1.1.1
func Test_TheLibraryNamed(t *testing.T) {

	conn := project(t)
	for _, folder := range []string{"1.0", "11"} {
		label, err := conn.At("R1", folder, "")
		if err != nil || label.Name != "R1" || label.ID != "11" || label.Folder != "1.0" || label.Date.Format(time.DateOnly) != "2026-10-01" {
			t.Errorf("%s: %+v %v", folder, label, err)
		}
	}
	before := time.Now().UTC()
	label, err := conn.At("now", "", "")
	if err != nil || label.ID != "MOT" || label.Folder != "" || label.Date.Before(before) {
		t.Errorf("project: %+v %v", label, err)
	}
	if _, err := conn.At("R1", "1.0", "1234"); err == nil || !strings.Contains(err.Error(), "keeps no revisions") {
		t.Errorf("revision: %v", err)
	}
	if _, err := conn.At("R3", "3.0", ""); err == nil || !strings.Contains(err.Error(), "no version 3.0") {
		t.Errorf("version: %v", err)
	}
	gone := *conn.(*Jira)
	gone.project = "GONE"
	if _, err := gone.At("now", "", ""); err == nil || !strings.Contains(err.Error(), "no project GONE") {
		t.Errorf("project: %v", err)
	}
}

// The files of a library are its issues, the key the path and the date of
// the last change the revision: of the project every issue, of a version the
// issues fixed in it.
//
// @implements TC_49@1.1.1, TC_50@1.1.1, TC_51@1.1.1
func Test_TheIssuesAreTheFiles(t *testing.T) {

	conn := project(t)
	now := connector.Label{Name: "now", ID: "MOT"}
	if got := paths(t, conn, now); got != "/tag/now/MOT-1 2026-12-01T09:00:00Z, /tag/now/MOT-2 2026-12-02T09:00:00Z" {
		t.Errorf("project: %s", got)
	}
	version := connector.Label{Name: "R1", ID: "11", Folder: "1.0"}
	if got := paths(t, conn, version); got != "/tag/R1/MOT-2 2026-12-02T09:00:00Z" {
		t.Errorf("version: %s", got)
	}
	if _, err := conn.Revision(version, connector.File{InRepository: "MOT-2"}); err == nil {
		t.Error("a file not from Walk has a revision")
	}
}

// The content of a file is the issue as Jira answers it, byte for byte: every
// field, unmapped, and its links.
//
// @implements TC_52@1.1.1
func Test_TheContentIsTheIssue(t *testing.T) {

	conn := project(t)
	label := connector.Label{Name: "R1", ID: "11", Folder: "1.0"}
	content, err := conn.Content(label, connector.File{Path: "/tag/R1/MOT-2", InRepository: "MOT-2"})
	if err != nil || string(content) != issue {
		t.Errorf("content %s %v", content, err)
	}
}
