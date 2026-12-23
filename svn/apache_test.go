//go:build unit

package svn

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/treporting/connector"
	client "github.com/treporting/connector/svn/client"
)

// the repository of the Apache Software Foundation, which any user reads
const apache = "https://svn.apache.org/repos/asf"

// reachable skips a test where svn.apache.org cannot be reached, or with
// -short.
func reachable(t *testing.T) {
	t.Helper()

	if testing.Short() {
		t.Skip("svn.apache.org is not asked with -short")
	}
	probe := &http.Client{Timeout: 20 * time.Second}
	request, _ := http.NewRequest("OPTIONS", apache+"/", nil)
	answer, err := probe.Do(request)
	if err != nil {
		t.Skipf("svn.apache.org cannot be reached: %v", err)
	}
	_ = answer.Body.Close()
}

// youngest is the newest revision of the repository. The revision of a tag
// lies before the tag was made, and the tag is not there at it.
func youngest(t *testing.T) string {
	t.Helper()

	revision, err := client.NewSvnClient(false, apache, "", "guest", "", "", false).GetYoungestRevision("")
	if err != nil {
		t.Fatal(err)
	}
	return revision
}

// tagFiles connects at url with the user guest and reads the tag at folder,
// named from the url, at the revision asked: its files and the content of
// the first.
func tagFiles(t *testing.T, url, folder, revision string) []connector.File {
	t.Helper()

	conn, err := New(url, connector.Access{User: "guest"})
	if err != nil {
		t.Fatal(err)
	}
	label, err := conn.At("0.18.0", folder, revision)
	if err != nil {
		t.Fatal(err)
	}
	var files []connector.File
	if err := conn.Walk(label, func(f connector.File) error { files = append(files, f); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("%s: no files in %s", url, folder)
	}
	if _, err := conn.Content(label, files[0]); err != nil {
		t.Fatal(err)
	}
	return files
}

// The url of the root of the repository connects.
//
// @implements TC_6@1.1.1
func Test_Apache_TheRoot(t *testing.T) {

	reachable(t)
	tagFiles(t, apache, "subversion/tags/0.18.0/build", youngest(t))
}

// The url of a folder below the root connects, and reads the files the root
// reads.
//
// @implements TC_7@1.1.1
func Test_Apache_AFolderBelowTheRoot(t *testing.T) {

	reachable(t)
	revision := youngest(t)
	fromRoot := tagFiles(t, apache, "subversion/tags/0.18.0/build", revision)
	fromBelow := tagFiles(t, apache+"/subversion", "tags/0.18.0/build", revision)
	if !slices.Equal(fromRoot, fromBelow) {
		t.Errorf("below the root\n%v\nat the root\n%v", fromBelow, fromRoot)
	}
}
