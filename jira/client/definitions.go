package client

import (
	"strings"
	"time"
)

// The answers of the client, one shape for Jira Cloud and a Jira Data Center.
//
// REST API 2 of a Data Center: https://developer.atlassian.com/server/jira/platform/rest/
// REST API 3 of Jira Cloud: https://developer.atlassian.com/cloud/jira/platform/rest/v3/

// JiraServerInfo is whether the system answered, and the versions it answers
// with: of the server as the system names it, and of the REST API the client
// speaks.
type JiraServerInfo struct {
	Status         string `json:"status"`
	BaseUrl        string `json:"baseUrl"`
	Version        string `json:"version" xml:"version"`
	DeploymentType string `json:"deploymentType"`
	BuildNumber    int    `json:"buildNumber" xml:"buildNumber"`
	ServerTitle    string `json:"serverTitle" xml:"name"`
	RestAPI        string `json:"restApi"`
}

// Versions is the versions as a log names them: server=x.y.z, rest-api=n.
func (s JiraServerInfo) Versions() string {
	return "server=" + s.Version + ", rest-api=" + s.RestAPI
}

// JiraProject is a project.
type JiraProject struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

// IssueVersion is a version of a project: its id, its name, its release date,
// yyyy-mm-dd or empty, and whether it is released.
type IssueVersion struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Archived    bool   `json:"archived"`
	Released    bool   `json:"released"`
	ReleaseDate string `json:"releaseDate"`
}

// IssueComponent is a component of a project: its id, its name, its
// description, whether it is archived - a Data Center names it, Jira Cloud
// does not - and its assignee, where it has one of its own.
type IssueComponent struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Archived    bool   `json:"archived"`
	Assignee    *User  `json:"assignee,omitempty"`
}

// Issue is an issue with its key, its type, its summary and the date of its
// last change.
type Issue struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Fields struct {
		IssueType struct {
			Name    string `json:"name"`
			Subtask bool   `json:"subtask"`
		} `json:"issuetype"`
		Summary string `json:"summary"`
		Updated Time   `json:"updated"`
	} `json:"fields"`
}

// IssueChange is a change of an issue: its author, its date and the fields it
// changed, each from what to what.
type IssueChange struct {
	ID      string `json:"id"`
	Author  User   `json:"author"`
	Created Time   `json:"created"`
	Items   []struct {
		Field      string `json:"field"`
		FieldID    string `json:"fieldId,omitempty"`
		Fieldtype  string `json:"fieldtype"`
		From       string `json:"from"`
		FromString string `json:"fromString"`
		To         string `json:"to"`
		ToString   string `json:"toString"`
	} `json:"items"`
}

// User is the author of a change: a Data Center names it by its key and its
// name, Jira Cloud by its account id.
type User struct {
	Key          string `json:"key,omitempty"`
	Name         string `json:"name,omitempty"`
	AccountID    string `json:"accountId,omitempty"`
	EmailAddress string `json:"emailAddress,omitempty"`
	DisplayName  string `json:"displayName"`
}

// Time is a date as Jira writes it, 2026-12-18T06:03:13.516-0800, its offset
// without a colon.
type Time struct {
	time.Time
}

// the layouts Jira writes a date in
var timeLayouts = []string{"2006-01-02T15:04:05.000-0700", time.RFC3339Nano}

// UnmarshalJSON reads a date as Jira writes it; null or empty is no date.
func (t *Time) UnmarshalJSON(data []byte) error {
	text := strings.Trim(string(data), `"`)
	if text == "" || text == "null" {
		t.Time = time.Time{}
		return nil
	}
	var err error
	for _, layout := range timeLayouts {
		var parsed time.Time
		if parsed, err = time.Parse(layout, text); err == nil {
			t.Time = parsed
			return nil
		}
	}
	return err
}

// the page of a list that names whether it is the last, and the url of the
// next one
type pageOfValues[T any] struct {
	Values   []T    `json:"values"`
	IsLast   bool   `json:"isLast"`
	NextPage string `json:"nextPage"`
}

// the page of a search of a Data Center, paged by start
type searchDataCenter struct {
	StartAt int     `json:"startAt"`
	Total   int     `json:"total"`
	Issues  []Issue `json:"issues"`
}

// the page of a search of Jira Cloud, paged by a token
type searchCloud struct {
	Issues        []Issue `json:"issues"`
	IsLast        bool    `json:"isLast"`
	NextPageToken string  `json:"nextPageToken"`
}
