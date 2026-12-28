//go:build unit

package github

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/treporting/connector"
)

// the answers of GitHub's REST API for a repository treporting/tools with
// two tags, T046.0 on commit c1 and T046.1 on commit c2, a tree with a
// folder requirements and a file outside it
var answers = map[string]string{
	"/repos/treporting/tools/tags": `[{"name": "T046.1", "commit": {"sha": "c2"}},
		{"name": "T046.0", "commit": {"sha": "c1"}}]`,
	"/repos/treporting/tools/commits/c1": `{"sha": "c1", "commit": {"committer": {"date": "2026-12-01T10:00:00Z"}}}`,
	"/repos/treporting/tools/commits/c2": `{"sha": "c2", "commit": {"committer": {"date": "2026-12-05T10:00:00Z"}}}`,
	"/repos/treporting/tools/commits/T046.0": `{"sha": "c1", "commit": {"committer": {"date": "2026-12-01T10:00:00Z"}}}`,
	"/repos/treporting/tools/git/trees/c1": `{"sha": "t1", "truncated": false, "tree": [
		{"path": "README.md", "type": "blob", "sha": "b0"},
		{"path": "requirements", "type": "tree", "sha": "t2"},
		{"path": "requirements/software-requirements.yaml", "type": "blob", "sha": "b1"},
		{"path": "requirements/old", "type": "commit", "sha": "s1"}]}`,
	"/repos/treporting/tools/git/blobs/b1": `{"sha": "b1", "encoding": "base64", "content": "c2NoZW1hOiB4Cg=="}`,
	"/repos/treporting/tools/git/blobs/b2": `{"sha": "b2", "encoding": "utf-8", "content": "schema: x"}`,
}

// github is a connector of treporting/tools on a server that answers as
// GitHub does: what answers holds, the last commit of a path, and 404 for
// anything else.
func github(t *testing.T) connector.Connector {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/treporting/tools/commits" && r.URL.Query().Get("sha") == "c1" &&
			r.URL.Query().Get("path") == "requirements/software-requirements.yaml" {
			_, _ = w.Write([]byte(`[{"sha": "c0"}]`))
			return
		}
		if answer, there := answers[r.URL.Path]; there {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message": "Not Found"}`))
	}))
	t.Cleanup(server.Close)
	conn, err := New(server.URL+"/repos/treporting/tools", connector.Access{Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

// The url names the repository below the API, at api.github.com or on a
// GitHub Enterprise Server below /api/v3; one without /repos/<owner>/<repo>
// is an error.
//
// @implements TC_38@1.1.1, TC_39@1.1.1, TC_40@2.1.1, TC_42@1.1.1, TC_43@1.1.1
func Test_New_TheRepositoryOfTheUrl(t *testing.T) {

	for _, address := range []string{"https://api.github.com/repos/treporting/tools",
		"https://git.example.com/api/v3/repos/treporting/tools/"} {
		conn, err := New(address, connector.Access{Token: "secret"})
		if err != nil || conn.Name() != "GITHUB/treporting/tools" {
			t.Errorf("%s: %v, %v", address, conn, err)
		}
	}
	for _, address := range []string{"https://api.github.com/treporting/tools",
		"https://api.github.com/repos/treporting", "https://api.github.com/repos//tools"} {
		if _, err := New(address, connector.Access{}); err == nil {
			t.Errorf("%s names no repository and gave no error", address)
		}
	}
}

// The libraries are the tags, each with the commit it names and its date,
// oldest first.
//
// @implements TC_1@1.1.1
func Test_Labels_TheTagsOldestFirst(t *testing.T) {

	labels, err := github(t).Labels()
	if err != nil {
		t.Fatal(err)
	}
	want := []connector.Label{
		{Name: "T046.0", ID: "c1", Date: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)},
		{Name: "T046.1", ID: "c2", Date: time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)},
	}
	if len(labels) != len(want) {
		t.Fatalf("labels %v, want %v", labels, want)
	}
	for i := range want {
		if labels[i].Name != want[i].Name || labels[i].ID != want[i].ID || !labels[i].Date.Equal(want[i].Date) {
			t.Errorf("label %d: %v, want %v", i, labels[i], want[i])
		}
	}
}

// A folder at a commit named - here by its tag - is the library with the
// sha and the date of that commit; a tag the repository does not hold is an
// error that names the owner and the repository, and so is no commit.
//
// @implements TC_2@1.1.1, TC_34@1.1.1, TC_35@1.1.1
func Test_At_AFolderAtACommit(t *testing.T) {

	conn := github(t)
	label, err := conn.At("T046.0", "/requirements/", "T046.0")
	if err != nil {
		t.Fatal(err)
	}
	if label.Name != "T046.0" || label.ID != "c1" || label.Folder != "requirements" ||
		!label.Date.Equal(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("label %v", label)
	}
	_, err = conn.At("T099.0", "requirements", "T099.0")
	if err == nil || !strings.Contains(err.Error(), "/repos/treporting/tools/") || !strings.Contains(err.Error(), "404") {
		t.Errorf("a tag not held: %v, want an error with the owner and the repository", err)
	}
	if _, err := conn.At("T046.0", "requirements", ""); err == nil {
		t.Error("no commit named gave no error")
	}
}

// A library hands every file below its folder - no folder, no submodule,
// nothing outside it - with its path below the folder; a folder the tree
// does not hold is an error naming the folder and the commit.
//
// @implements TC_3@1.1.1, TC_36@1.1.1
func Test_Walk_TheFilesBelowTheFolder(t *testing.T) {

	conn := github(t)
	label := connector.Label{Name: "T046.0", ID: "c1", Folder: "requirements"}
	var files []connector.File
	err := conn.Walk(label, func(file connector.File) error {
		files = append(files, file)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := connector.File{Path: "/tag/T046.0/software-requirements.yaml",
		InRepository: "requirements/software-requirements.yaml", Ref: "b1"}
	if len(files) != 1 || files[0] != want {
		t.Errorf("files %v, want %v", files, want)
	}
	label.Folder = "design"
	err = conn.Walk(label, func(connector.File) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "design") || !strings.Contains(err.Error(), "c1") {
		t.Errorf("a folder the tree does not hold: %v, want an error naming the folder and the commit", err)
	}
}

// The content of a file is the blob, decoded from base64 byte for byte;
// another encoding is an error.
//
// @implements TC_5@1.1.1, TC_6@1.1.1
func Test_Content_TheBlobDecoded(t *testing.T) {

	conn := github(t)
	content, err := conn.Content(connector.Label{}, connector.File{Path: "a", Ref: "b1"})
	if err != nil || string(content) != "schema: x\n" {
		t.Errorf("content %q, %v", content, err)
	}
	if _, err := conn.Content(connector.Label{}, connector.File{Path: "b", Ref: "b2"}); err == nil {
		t.Error("a blob not in base64 gave no error")
	}
}

// The revision of a file is the commit that last changed it, up to the
// commit of the library.
//
// @implements TC_37@1.1.1
func Test_Revision_TheLastCommitOfTheFile(t *testing.T) {

	revision, err := github(t).Revision(connector.Label{ID: "c1"},
		connector.File{InRepository: "requirements/software-requirements.yaml"})
	if err != nil || revision != "c0" {
		t.Errorf("revision %q, %v; want c0", revision, err)
	}
}

// A library that names no folder hands every file of the tree of its
// commit, each with its path in the tree.
//
// @implements TC_41@1.1.1
func Test_Walk_EveryFileWhereNoFolderIsNamed(t *testing.T) {

	var paths []string
	err := github(t).Walk(connector.Label{Name: "T046.0", ID: "c1"}, func(file connector.File) error {
		paths = append(paths, file.InRepository)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"README.md", "requirements/software-requirements.yaml"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Errorf("files %v, want %v", paths, want)
	}
}
