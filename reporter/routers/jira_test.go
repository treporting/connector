//go:build unit

package routers

import (
	"strings"
	"testing"
)

// what a jira data center answers
var jiraAnswers = map[string]string{
	"/rest/api/2/project": `[{"id": "1", "key": "MOT", "name": "Motor"}]`,
	"/rest/api/2/project/MOT/version?maxResults=100": `{"values": [
		{"id": "12", "name": "2.0", "releaseDate": "2026-11-02"}, {"id": "11", "name": "1.0", "releaseDate": "2026-10-01"}], "isLast": true}`,
	"/rest/api/2/project/MOT/components": `[{"id": "5", "name": "brakes", "archived": false}]`,
	"/rest/api/2/search?jql=project+%3D+%22MOT%22+AND+fixVersion+%3D+%222.0%22&fields=issuetype,summary,updated&startAt=0&maxResults=100": `{
		"startAt": 0, "total": 1, "issues": [{"key": "MOT-7", "fields": {"summary": "new pads", "updated": "2026-12-03T10:00:00.000+0000"}}]}`,
}

// the projects of a jira system
//
// @implements TC_4@1.1.1
func Test_JiraProjects(t *testing.T) {
	status, body := ask(t, "JIRA", "", jiraAnswers, "/jira/projects", GetJiraProjects, "")
	if status != 200 || strings.Join(rowsOf(t, body, "key"), " ") != "MOT" {
		t.Errorf("%d %s, want the project", status, body)
	}
}

// the versions of a jira project, oldest first
//
// @implements TC_11@1.1.1
func Test_JiraVersions(t *testing.T) {
	status, body := ask(t, "JIRA", "", jiraAnswers, "/jira/versions", GetJiraVersions, "&project=MOT")
	if status != 200 || strings.Join(rowsOf(t, body, "name"), " ") != "1.0 2.0" {
		t.Errorf("%d %s, want the versions oldest first", status, body)
	}
}

// the components of a jira project, and the issues fixed in a version
func Test_JiraComponentsAndIssues(t *testing.T) {
	status, body := ask(t, "JIRA", "", jiraAnswers, "/jira/components", GetJiraComponents, "&project=MOT")
	if status != 200 || strings.Join(rowsOf(t, body, "name"), " ") != "brakes" {
		t.Errorf("components: %d %s", status, body)
	}
	status, body = ask(t, "JIRA", "", jiraAnswers, "/jira/issues", GetJiraIssues, "&project=MOT&version=2.0")
	if status != 200 || strings.Join(rowsOf(t, body, "key"), " ") != "MOT-7" {
		t.Errorf("issues: %d %s", status, body)
	}
}
