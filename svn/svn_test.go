//go:build unit

package svn

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/treporting/connector"
)

// the answers of mod_dav_svn, as a server gave them, for a repository whose
// trunk was read at revision 1234 and moved away later
const (
	trunkAlone = `<?xml version="1.0" encoding="utf-8"?>
<S:list-report xmlns:S="svn:" xmlns:D="DAV:">
<S:item node-kind="dir" created-rev="1230" date="2026-12-01T10:00:00.000000Z">/trunk</S:item>
</S:list-report>`
	trunkAll = `<?xml version="1.0" encoding="utf-8"?>
<S:list-report xmlns:S="svn:" xmlns:D="DAV:">
<S:item node-kind="dir" created-rev="1230" date="2026-12-01T10:00:00.000000Z">/trunk</S:item>
<S:item node-kind="dir" created-rev="1200" date="2026-11-20T10:00:00.000000Z">/trunk/motor</S:item>
<S:item node-kind="file" created-rev="1200" date="2026-11-20T10:00:00.000000Z">/trunk/motor/software-requirements.yaml</S:item>
<S:item node-kind="file" created-rev="1230" date="2026-12-01T10:00:00.000000Z">/trunk/README.md</S:item>
</S:list-report>`
	revision1234 = `<?xml version="1.0" encoding="utf-8"?>
<S:log-report xmlns:S="svn:" xmlns:D="DAV:">
<S:log-item>
<D:version-name>1234</D:version-name>
<S:date>2026-12-02T08:00:00.000000Z</S:date>
<D:comment>release</D:comment>
</S:log-item>
</S:log-report>`
	root = `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:"><D:response><D:propstat><D:prop>
<lp1:version-name xmlns:lp1="DAV:">1240</lp1:version-name>
</D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat></D:response></D:multistatus>`
	rootImmediates = `<?xml version="1.0" encoding="utf-8"?>
<S:list-report xmlns:S="svn:" xmlns:D="DAV:">
<S:item node-kind="dir" created-rev="1240" date="2026-12-03T08:00:00.000000Z">/</S:item>
<S:item node-kind="dir" created-rev="1240" date="2026-12-03T08:00:00.000000Z">/L050.1</S:item>
<S:item node-kind="dir" created-rev="1236" date="2026-12-02T09:00:00.000000Z">/L050.0</S:item>
<S:item node-kind="file" created-rev="1236" date="2026-12-02T09:00:00.000000Z">/README.md</S:item>
</S:list-report>`
)

// server answers by method, path and the depth or kind of report asked, and
// keeps what it was asked; anything else is a 404 of the server.
func server(t *testing.T) (connector.Connector, *[]string) {
	t.Helper()

	return serve(t, "/repos/motor", map[string]string{
		"REPORT /repos/motor/!svn/rvr/1234/trunk empty":                          trunkAlone,
		"REPORT /repos/motor/!svn/rvr/1234/trunk infinity":                       trunkAll,
		"REPORT /repos/motor/ log":                                               revision1234,
		"PROPFIND /repos/motor/ ":                                                root,
		"REPORT /repos/motor/!svn/rvr/1240/ immediates":                          rootImmediates,
		"GET /repos/motor/!svn/rvr/1234/trunk/motor/software-requirements.yaml ": "requirements: []\r\n",
	})
}

// serve is the connector of the url at folder of a server that answers by
// method, path and the depth or kind of report asked, and keeps what it was
// asked; anything else is a 404 of the server.
func serve(t *testing.T, folder string, answers map[string]string) (connector.Connector, *[]string) {
	t.Helper()

	var asked []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		kind := ""
		for _, each := range []string{"empty", "immediates", "infinity"} {
			if strings.Contains(string(body), "<S:depth>"+each+"</S:depth>") {
				kind = each
			}
		}
		if strings.Contains(string(body), "log-report") {
			kind = "log"
		}
		key := r.Method + " " + r.URL.Path + " " + kind
		asked = append(asked, key)
		if answer, there := answers[key]; there {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("<html><body>Not Found</body></html>"))
	}))
	t.Cleanup(s.Close)
	conn, err := New(s.URL+folder, connector.Access{User: "u", Token: "p"})
	if err != nil {
		t.Fatal(err)
	}
	return conn, &asked
}

// trunk@1234: the folder trunk below the url, at revision 1234, though it is
// gone at the latest; each file with its path below trunk, the revision that
// last changed it, and its content at 1234.
//
// @implements TC_15@1.1.1, TC_17@1.1.1, TC_26@1.1.1, TC_33@1.1.1
func Test_At_TheFolderAtTheRevisionNamed(t *testing.T) {

	conn, _ := server(t)
	label, err := conn.At("L050.0", "trunk", "1234")
	if err != nil {
		t.Fatal(err)
	}
	if label.Name != "L050.0" || label.ID != "1234" || label.Folder != "trunk" || label.Date.Format("2006-01-02") != "2026-12-02" {
		t.Errorf("label %+v", label)
	}
	var files []connector.File
	if err := conn.Walk(label, func(f connector.File) error { files = append(files, f); return nil }); err != nil {
		t.Fatal(err)
	}
	want := []connector.File{
		{Path: "/tag/L050.0/motor/software-requirements.yaml", InRepository: "trunk/motor/software-requirements.yaml", Ref: "1200"},
		{Path: "/tag/L050.0/README.md", InRepository: "trunk/README.md", Ref: "1230"},
	}
	if !slices.Equal(files, want) {
		t.Errorf("files\n%v\nwant\n%v", files, want)
	}
	content, err := conn.Content(label, files[0])
	if err != nil || string(content) != "requirements: []\r\n" {
		t.Errorf("content %q, %v: want it byte for byte", content, err)
	}
	if revision, _ := conn.Revision(label, files[0]); revision != "1200" {
		t.Errorf("revision %s, want 1200", revision)
	}
	if !strings.HasPrefix(conn.Name(), "SVN/127.0.0.1:") || !strings.HasSuffix(conn.Name(), "/repos/motor") {
		t.Errorf("name %s", conn.Name())
	}
}

// a folder the repository does not hold at the revision named: an error
// with the url and the revision; a revision that is no number: an error
// before the system is asked.
//
// @implements TC_13@1.1.1, TC_14@1.1.1
func Test_At_AFolderNotHeld(t *testing.T) {

	conn, asked := server(t)
	_, err := conn.At("L050.0", "branches/x", "1234")
	if err == nil || !strings.Contains(err.Error(), "/repos/motor/%21svn/rvr/1234/branches/x") || !strings.Contains(err.Error(), "404") {
		t.Errorf("%v, want the url, the revision and the status", err)
	}
	*asked = nil
	if _, err := conn.At("L050.0", "trunk", "HEAD"); err == nil || len(*asked) != 0 {
		t.Errorf("%v, asked %v: want an error before asking", err, *asked)
	}
}

// a library named alone is the folder of its name below the url, at the
// revision that last changed it and with the date of that revision; oldest
// first.
//
// @implements TC_34@1.1.1
func Test_Labels_TheFoldersBelowTheUrl(t *testing.T) {

	conn, _ := server(t)
	labels, err := conn.Labels()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, label := range labels {
		got = append(got, label.Name+"@"+label.ID+" "+label.Folder+" "+label.Date.Format("2006-01-02T15:04"))
	}
	if !slices.Equal(got, []string{"L050.0@1236 L050.0 2026-12-02T09:00", "L050.1@1240 L050.1 2026-12-03T08:00"}) {
		t.Errorf("labels %v", got)
	}
}

// @implements TC_12@1.1.1
func Test_New_AUrlOfNoRepository(t *testing.T) {
	for _, address := range []string{"svn.example.com/repos/motor", "file:///repos/motor", "https://"} {
		if _, err := New(address, connector.Access{}); err == nil {
			t.Errorf("%s was taken", address)
		}
	}
}

// the url a folder below the root of the repository: the server names its
// path from the root, projects, and a folder at a revision is asked at the
// root, where !svn is - below it the server answers 404
const projects = `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:"><D:response><D:propstat><D:prop>
<lp1:version-name xmlns:lp1="DAV:">1240</lp1:version-name>
<lp3:baseline-relative-path xmlns:lp3="http://subversion.tigris.org/xmlns/dav/">projects</lp3:baseline-relative-path>
</D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat></D:response></D:multistatus>`

// A url below the root of the repository connects: its folders, a library
// in one of them, its files and their content, each named from the url.
//
// @implements TC_7@1.1.1
func Test_AUrlBelowTheRoot(t *testing.T) {

	below := func(answer string) string {
		return strings.NewReplacer(">/trunk", ">/projects/trunk", ">/L050", ">/projects/L050", ">/README.md", ">/projects/README.md",
			`created-rev="1240" date="2026-12-03T08:00:00.000000Z">/<`, `created-rev="1240" date="2026-12-03T08:00:00.000000Z">/projects<`).Replace(answer)
	}
	conn, asked := serve(t, "/repos/motor/projects", map[string]string{
		"PROPFIND /repos/motor/projects/ ":                                                 projects,
		"REPORT /repos/motor/!svn/rvr/1234/projects/trunk empty":                          below(trunkAlone),
		"REPORT /repos/motor/!svn/rvr/1234/projects/trunk infinity":                       below(trunkAll),
		"REPORT /repos/motor/ log":                                                        revision1234,
		"REPORT /repos/motor/!svn/rvr/1240/projects immediates":                           below(rootImmediates),
		"GET /repos/motor/!svn/rvr/1234/projects/trunk/motor/software-requirements.yaml ": "requirements: []\r\n",
	})

	labels, err := conn.Labels()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, label := range labels {
		names = append(names, label.Name+"@"+label.ID+" "+label.Folder)
	}
	if !slices.Equal(names, []string{"L050.0@1236 L050.0", "L050.1@1240 L050.1"}) {
		t.Errorf("labels %v, asked %v", names, *asked)
	}
	label, err := conn.At("L050.0", "trunk", "1234")
	if err != nil {
		t.Fatalf("%v, asked %v", err, *asked)
	}
	var files []connector.File
	if err := conn.Walk(label, func(f connector.File) error { files = append(files, f); return nil }); err != nil {
		t.Fatal(err)
	}
	want := []connector.File{
		{Path: "/tag/L050.0/motor/software-requirements.yaml", InRepository: "projects/trunk/motor/software-requirements.yaml", Ref: "1200"},
		{Path: "/tag/L050.0/README.md", InRepository: "projects/trunk/README.md", Ref: "1230"},
	}
	if !slices.Equal(files, want) {
		t.Fatalf("files\n%v\nwant\n%v", files, want)
	}
	if content, err := conn.Content(label, files[0]); err != nil || string(content) != "requirements: []\r\n" {
		t.Errorf("content %q, %v", content, err)
	}
	for _, each := range *asked {
		if strings.Contains(each, "/projects/!svn") {
			t.Errorf("asked %s: !svn below the root", each)
		}
	}
}
