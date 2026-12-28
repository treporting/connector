//go:build unit

package bitbucket

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/treporting/connector"
)

// the content of requirements/sr.yaml, with bytes no text would carry
const content = "schema: x\n\x00\xff"

// the answers of a Data Center for a repository MOT/ecu and of Bitbucket
// Cloud for a repository motor/ecu, by path and query: two tags, v1 on commit
// c1 and v2 on commit c2, a tree with a folder requirements and a file
// outside it, and the commit c0 that last changed requirements/sr.yaml
var answers = map[string]string{
	"/rest/api/1.0/projects/MOT/repos/ecu/tags?limit=100&start=0": `{"values": [
		{"displayId": "v2", "latestCommit": "c2"}, {"displayId": "v1", "latestCommit": "c1"}], "isLastPage": true}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/commits/c1":                                                     `{"id": "c1", "committerTimestamp": 1796119200000}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/commits/c2":                                                     `{"id": "c2", "committerTimestamp": 1796292000000}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/commits?until=v1&limit=1":                                       `{"values": [{"id": "c1", "committerTimestamp": 1796119200000}]}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/files?at=c1&limit=100&start=0":                                  `{"values": ["README.md", "requirements/sr.yaml"], "isLastPage": true}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/files/requirements?at=c1&limit=100&start=0":                     `{"values": ["sr.yaml"], "isLastPage": true}`,
	"/rest/api/1.0/projects/MOT/repos/ecu/raw/requirements/sr.yaml?at=c1":                                 content,
	"/rest/api/1.0/projects/MOT/repos/ecu/commits?path=requirements%2Fsr.yaml&until=c1&limit=100&start=0": `{"values": [{"id": "c0"}], "isLastPage": true}`,

	"/2.0/repositories/motor/ecu/refs/tags?pagelen=100": `{"values": [
		{"name": "v2", "target": {"hash": "c2", "date": "2026-12-03T10:00:00+00:00"}},
		{"name": "v1", "target": {"hash": "c1", "date": "2026-12-01T10:00:00+00:00"}}]}`,
	"/2.0/repositories/motor/ecu/commit/v1": `{"hash": "c1", "date": "2026-12-01T10:00:00+00:00"}`,
	"/2.0/repositories/motor/ecu/src/c1/?pagelen=100": `{"values": [
		{"path": "README.md", "type": "commit_file"}, {"path": "requirements", "type": "commit_directory"}]}`,
	"/2.0/repositories/motor/ecu/src/c1/requirements/?pagelen=100":                   `{"values": [{"path": "requirements/sr.yaml", "type": "commit_file"}]}`,
	"/2.0/repositories/motor/ecu/src/c1/requirements/sr.yaml":                        content,
	"/2.0/repositories/motor/ecu/commits/c1?path=requirements%2Fsr.yaml&pagelen=100": `{"values": [{"hash": "c0"}]}`,
}

// both are a connector of the repository on a Data Center and on Bitbucket
// Cloud, at a server that answers as each does, and 404 for anything else.
func both(t *testing.T) map[string]connector.Connector {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if answer, there := answers[r.URL.RequestURI()]; there && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors": [{"message": "not found"}]}`))
	}))
	t.Cleanup(server.Close)
	connectors := map[string]connector.Connector{}
	for kind, address := range map[string]string{
		"dc": server.URL + "/rest/api/1.0/projects/MOT/repos/ecu", "cloud": server.URL + "/2.0/repositories/motor/ecu"} {
		conn, err := New(address, connector.Access{User: "user", Token: "token"})
		if err != nil {
			t.Fatal(err)
		}
		connectors[kind] = conn
	}
	return connectors
}

// The url names the repository and the API; one that names none is an
// error.
//
// @implements TC_4@1.1.1
func Test_New_TheUrlNamesTheRepository(t *testing.T) {
	for kind, conn := range both(t) {
		want := map[string]string{"dc": "BITBUCKET/MOT/ecu", "cloud": "BITBUCKET/motor/ecu"}[kind]
		if conn.Name() != want {
			t.Errorf("%s: %s, want %s", kind, conn.Name(), want)
		}
	}
	if _, err := New("https://git.example.com/projects/MOT/repos/ecu", connector.Access{}); err == nil {
		t.Error("a url without the REST API was taken")
	}
}

// The libraries are the tags, each with the commit it names and its date,
// oldest first.
//
// @implements TC_16@1.1.1
func Test_Labels_TheTagsOldestFirst(t *testing.T) {
	for kind, conn := range both(t) {
		labels, err := conn.Labels()
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		var got []string
		for _, label := range labels {
			got = append(got, label.Name+"@"+label.ID+" "+label.Date.Format("2006-01-02"))
		}
		want := map[string]string{"dc": "v1@c1 2026-12-01, v2@c2 2026-12-03", "cloud": "v1@c1 2026-12-01, v2@c2 2026-12-03"}[kind]
		if strings.Join(got, ", ") != want {
			t.Errorf("%s: %v, want %s", kind, got, want)
		}
	}
}

// A folder at a commit named by a tag is the library, with the id and the
// date of that commit; a tag the repository does not hold is an error with
// the workspace or the project and the repository, and a revision not named
// one too.
//
// @implements TC_17@1.1.1, TC_18@1.1.1, TC_19@1.1.1
func Test_At_AFolderAtACommit(t *testing.T) {
	for kind, conn := range both(t) {
		label, err := conn.At("R1", "/requirements/", "v1")
		if err != nil || label.Name != "R1" || label.ID != "c1" || label.Folder != "requirements" || label.Date.Format("2006-01-02") != "2026-12-01" {
			t.Errorf("%s: %+v %v, want R1 at c1 of 2026-12-01 in requirements", kind, label, err)
		}
		_, err = conn.At("R1", "requirements", "v9")
		if err == nil || !strings.Contains(err.Error(), conn.Name()) || !strings.Contains(err.Error(), "v9") {
			t.Errorf("%s: %v, want the repository and the tag it does not hold", kind, err)
		}
		if _, err := conn.At("R1", "requirements", ""); err == nil {
			t.Errorf("%s: a revision not named was taken", kind)
		}
	}
}

// Every file of the tree of the commit of a library, with its path below the
// folder of the library; a folder the tree does not hold is an error with
// the folder and the commit.
//
// @implements TC_20@1.1.1, TC_21@1.1.1, TC_22@1.1.1
func Test_Walk_TheFilesBelowTheFolder(t *testing.T) {
	for kind, conn := range both(t) {
		for folder, want := range map[string]string{
			"":             "/tag/v1/README.md=README.md /tag/v1/requirements/sr.yaml=requirements/sr.yaml",
			"requirements": "/tag/v1/sr.yaml=requirements/sr.yaml",
		} {
			var got []string
			err := conn.Walk(connector.Label{Name: "v1", ID: "c1", Folder: folder}, func(file connector.File) error {
				got = append(got, file.Path+"="+file.InRepository)
				return nil
			})
			if err != nil || strings.Join(got, " ") != want {
				t.Errorf("%s, folder %q: %v %v, want %s", kind, folder, got, err, want)
			}
		}
		err := conn.Walk(connector.Label{Name: "v1", ID: "c1", Folder: "gone"}, func(connector.File) error { return nil })
		if err == nil || !strings.Contains(err.Error(), "gone") || !strings.Contains(err.Error(), "c1") {
			t.Errorf("%s: %v, want the folder and the commit", kind, err)
		}
	}
}

// The content of a file, byte for byte as the system holds it.
//
// @implements TC_24@1.1.1
func Test_Content_ByteForByte(t *testing.T) {
	for kind, conn := range both(t) {
		got, err := conn.Content(connector.Label{Name: "v1", ID: "c1"}, connector.File{InRepository: "requirements/sr.yaml"})
		if err != nil || string(got) != content {
			t.Errorf("%s: %q %v, want %q", kind, got, err, content)
		}
	}
}

// The revision of a file is the commit that last changed it, up to the
// commit of the library.
//
// @implements TC_23@1.1.1
func Test_Revision_TheLastCommitOfTheFile(t *testing.T) {
	for kind, conn := range both(t) {
		got, err := conn.Revision(connector.Label{Name: "v1", ID: "c1"}, connector.File{InRepository: "requirements/sr.yaml"})
		if err != nil || got != "c0" {
			t.Errorf("%s: %q %v, want c0", kind, got, err)
		}
	}
}
