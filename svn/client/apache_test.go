//go:build unit

package client

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// the repository of the Apache Software Foundation, which any user reads,
// and a tag in it that is a copy below its root
const (
	apache    = "https://svn.apache.org/repos/asf"
	apacheTag = "/subversion/tags/0.18.0/build"
)

// apacheClient is a client of the repository of the Apache Software
// Foundation, with the user guest; a test is skipped where the server
// cannot be reached, or with -short.
func apacheClient(t *testing.T, url string) *SvnClient {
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
	client := NewSvnClient(false, url, "", "guest", "", "", false)
	client.SetTimeout(60 * time.Second)
	return client
}

// number is a revision as a number, or the end of the test.
func number(t *testing.T, revision string) int {
	t.Helper()

	n, err := strconv.Atoi(revision)
	if err != nil {
		t.Fatalf("revision %q: %v", revision, err)
	}
	return n
}

// youngest is the newest revision of the repository, or the end of the test.
func youngest(t *testing.T, client *SvnClient, path string) int {
	t.Helper()

	revision, err := client.GetYoungestRevision(path)
	if err != nil {
		t.Fatal(err)
	}
	return number(t, revision)
}

// changedPaths is every path a revision changed.
func changedPaths(item SvnLogItem) []string {

	var paths []string
	for _, a := range item.ActionsAdd {
		paths = append(paths, a.Path)
	}
	for _, m := range item.ActionsMod {
		paths = append(paths, m.Path)
	}
	for _, r := range item.ActionsRep {
		paths = append(paths, r.Path)
	}
	for _, d := range item.ActionsDel {
		paths = append(paths, d.Path)
	}
	return paths
}

// newestFirst says where revisions do not run from the newest to the oldest.
func newestFirst(t *testing.T, items []SvnLogItem) {
	t.Helper()

	for i := 1; i < len(items); i++ {
		if items[i].Revision >= items[i-1].Revision {
			t.Errorf("revision %d after %d: want the newest first", items[i].Revision, items[i-1].Revision)
		}
	}
}

// A folder below the root and a limit of 5: at most five revisions, the
// newest first, each with its number, its author, its date and the paths it
// changed, one of them in the folder.
//
// @implements TC_1@1.1.1
func Test_Apache_TheRevisionsOfAFolder(t *testing.T) {

	client := apacheClient(t, apache)
	revisions, err := client.GetRevisions("/subversion/trunk", strconv.Itoa(youngest(t, client, "")), "0", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(revisions.Items) == 0 || len(revisions.Items) > 5 {
		t.Fatalf("%d revisions, want 1 to 5", len(revisions.Items))
	}
	newestFirst(t, revisions.Items)
	for _, item := range revisions.Items {
		paths := changedPaths(item)
		inFolder := false
		for _, p := range paths {
			inFolder = inFolder || strings.HasPrefix(p, "/subversion/trunk")
		}
		if item.Revision <= 0 || item.CreatedFrom == "" || item.CreatedAt.IsZero() || !inFolder {
			t.Errorf("r%d by %q at %s changed %v: want a number, an author, a date and a path in /subversion/trunk",
				item.Revision, item.CreatedFrom, item.CreatedAt, paths)
		}
	}
}

// A folder and a limit of 1: one revision, the revision of the folder.
//
// @implements TC_2@1.1.1
func Test_Apache_TheNewestRevisionOfAFolder(t *testing.T) {

	client := apacheClient(t, apache)
	revisions, err := client.GetRevisions("/subversion/trunk", strconv.Itoa(youngest(t, client, "")), "0", 1)
	if err != nil {
		t.Fatal(err)
	}
	status, err := client.GetStatus("/subversion/trunk")
	if err != nil {
		t.Fatal(err)
	}
	if len(revisions.Items) != 1 || strconv.Itoa(revisions.Items[0].Revision) != status.Revisions {
		t.Errorf("%d revisions %v, want one, the revision %s of the folder", len(revisions.Items), revisions.Items, status.Revisions)
	}
}

// The root and a limit of 100: a hundred revisions, the newest first, the
// first of them the newest of the repository - asked before and after, as
// a revision may come in between.
//
// @implements TC_3@1.1.1
func Test_Apache_TheRevisionsOfTheRoot(t *testing.T) {

	client := apacheClient(t, apache)
	before := youngest(t, client, "")
	revisions, err := client.GetRevisions("", strconv.Itoa(before), "0", 100)
	if err != nil {
		t.Fatal(err)
	}
	after := youngest(t, client, "")
	if len(revisions.Items) != 100 {
		t.Fatalf("%d revisions, want 100", len(revisions.Items))
	}
	newestFirst(t, revisions.Items)
	if first := revisions.Items[0].Revision; first < before || first > after {
		t.Errorf("the first revision %d, want the newest of the repository, %d to %d", first, before, after)
	}
}

// A tag below the root: the newest revision of the repository asked there is
// the one asked at the root - asked before and after, as a revision may come
// in between.
//
// @implements TC_4@1.1.1
func Test_Apache_TheNewestRevisionAtATag(t *testing.T) {

	client := apacheClient(t, apache)
	before := youngest(t, client, "")
	atTag := youngest(t, client, apacheTag)
	after := youngest(t, client, "")
	if atTag < before || atTag > after {
		t.Errorf("at the tag %d, at the root %d to %d", atTag, before, after)
	}
}

// A tag below the root: its revision lies before the newest of the
// repository, with a date and an author.
//
// @implements TC_5@1.1.1
func Test_Apache_TheRevisionOfATag(t *testing.T) {

	client := apacheClient(t, apache)
	status, err := client.GetStatus(apacheTag)
	if err != nil {
		t.Fatal(err)
	}
	if number(t, status.Revisions) >= youngest(t, client, "") || status.CreatedAt == "" || status.UserName == "" {
		t.Errorf("the tag %+v: want a revision before the newest, a date and an author", status)
	}
}

// The url of a folder below the root names its path from the root; the
// root names none.
//
// @implements TC_8@1.1.1, TC_9@1.1.1
func Test_Apache_ThePathFromTheRoot(t *testing.T) {

	for url, want := range map[string]string{apache + "/subversion": "subversion", apache: ""} {
		status, err := apacheClient(t, url).GetStatus("")
		if err != nil || status.RelativePath != want {
			t.Errorf("%s: %+v, %v; want the path %q", url, status, err, want)
		}
	}
}
