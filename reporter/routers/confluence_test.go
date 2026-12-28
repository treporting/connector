//go:build unit

package routers

import (
	"strings"
	"testing"
)

// what a confluence data center answers
var confluenceAnswers = map[string]string{
	"/rest/api/space?limit=100": `{"results": [{"key": "MOT", "name": "Motor"}]}`,
	"/rest/api/content?spaceKey=MOT&type=page&expand=version,ancestors&limit=100": `{"results": [
		{"id": "1", "title": "Home", "version": {"number": 7, "when": "2026-12-01T10:00:00.000Z", "by": {"displayName": "Anna"}}, "ancestors": []},
		{"id": "3", "title": "SYS", "version": {"number": 1, "when": "2026-12-03T10:00:00.000Z", "by": {"displayName": "Ben"}}, "ancestors": [{"id": "1"}, {"id": "2"}]},
		{"id": "2", "title": "Specs", "version": {"number": 2, "when": "2026-12-02T10:00:00.000Z", "by": {"displayName": "Anna"}}, "ancestors": [{"id": "1"}]}]}`,
}

// the spaces of a confluence system
//
// @implements TC_3@1.1.1
func Test_ConfluenceSpaces(t *testing.T) {
	status, body := ask(t, "CONFLUENCE", "", confluenceAnswers, "/confluence/spaces", GetConfluenceSpaces, "")
	if status != 200 || strings.Join(rowsOf(t, body, "key"), " ") != "MOT" {
		t.Errorf("%d %s, want the space", status, body)
	}
}

// the pages of a space, each with its path of page titles from the top of
// the space, in the order of the tree
//
// @implements TC_13@1.1.1
func Test_ConfluencePagesWithTheirPath(t *testing.T) {
	status, body := ask(t, "CONFLUENCE", "", confluenceAnswers, "/confluence/pages", GetConfluencePages, "&space=MOT")
	if status != 200 || strings.Join(rowsOf(t, body, "path"), ", ") != "Home, Home/Specs, Home/Specs/SYS" ||
		strings.Join(rowsOf(t, body, "version"), " ") != "7 2 1" || strings.Join(rowsOf(t, body, "author"), " ") != "Anna Anna Ben" {
		t.Errorf("%d %s, want each page with its path, its version and its author", status, body)
	}
}
