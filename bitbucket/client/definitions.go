package client

import (
	"encoding/json"
	"time"
)

// The answers of the client, one shape for both REST APIs: what Bitbucket
// Cloud names differently is put where a Data Center has it, e.g. a workspace
// as a project, its slug as the key.
//
// REST API 1.0 of a Data Center: https://developer.atlassian.com/server/bitbucket/rest/
// REST API 2.0 of Bitbucket Cloud: https://developer.atlassian.com/cloud/bitbucket/rest/

// BitbucketServerInfo is whether the system answered, and the versions it
// answers with: of the server, empty for Bitbucket Cloud, and of the REST API.
type BitbucketServerInfo struct {
	Status      string `json:"status"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	BuildNumber string `json:"buildNumber"`
	RestAPI     string `json:"restApi"`
}

// Versions is the versions as a log names them: server=x.y.z, rest-api=n.m.
func (s BitbucketServerInfo) Versions() string {
	return "server=" + s.Version + ", rest-api=" + s.RestAPI
}

// BitbucketProject is a project of a Data Center, or a workspace of Bitbucket
// Cloud: its key the slug of the workspace.
type BitbucketProject struct {
	Key         string `json:"key"`
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Public      bool   `json:"public"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// BitbucketRepository is a repository of a project or a workspace.
type BitbucketRepository struct {
	Slug     string `json:"slug"`
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Scmid    string `json:"scmId"`
	State    string `json:"state"`
	Forkable bool   `json:"forkable"`
	Public   bool   `json:"public"`
}

// BitbucketBranch is a branch with the commit it points to.
type BitbucketBranch struct {
	ID           string `json:"id"`
	Displayid    string `json:"displayId"`
	Type         string `json:"type"`
	Latestcommit string `json:"latestCommit"`
	Isdefault    bool   `json:"isDefault"`
}

// BitbucketTag is a tag with the commit it names and the date of that commit.
type BitbucketTag struct {
	ID           string    `json:"id"`
	Displayid    string    `json:"displayId"`
	Type         string    `json:"type"`
	Latestcommit string    `json:"latestCommit"`
	Date         time.Time `json:"date"`
}

// BitbucketCommit is a commit with its id, its author, its date - in
// milliseconds since 1970, as a Data Center names it - and the files it
// changed.
type BitbucketCommit struct {
	ID                 string                      `json:"id"`
	Displayid          string                      `json:"displayId"`
	Authortimestamp    int64                       `json:"authorTimestamp"`
	Author             BitbucketUser               `json:"author,omitempty"`
	Committertimestamp int64                       `json:"committerTimestamp"`
	Committer          BitbucketUser               `json:"committer,omitempty"`
	Message            string                      `json:"message"`
	Parents            []BitbucketCommitIdentifier `json:"parents"`
	Changes            []BitbucketChange           `json:"changes"`
}

// BitbucketCommitIdentifier names a commit.
type BitbucketCommitIdentifier struct {
	ID string `json:"id"`
}

// BitbucketUser is the author or the committer of a commit.
type BitbucketUser struct {
	Name         string `json:"name"`
	Emailaddress string `json:"emailAddress"`
	Displayname  string `json:"displayName"`
}

// BitbucketChange is a file a commit changed: its path and how, ADD, MODIFY,
// DELETE, MOVE or COPY, as a Data Center names it.
type BitbucketChange struct {
	Path struct {
		Tostring string `json:"toString"`
	} `json:"path"`
	Type     string `json:"type"`
	Nodetype string `json:"nodeType"`
}

// the page of a list of a Data Center
type pageDataCenter struct {
	Values        []json.RawMessage `json:"values"`
	Islastpage    bool              `json:"isLastPage"`
	Nextpagestart int               `json:"nextPageStart"`
}

// the page of a list of Bitbucket Cloud
type pageCloud struct {
	Values []json.RawMessage `json:"values"`
	Next   string            `json:"next"`
}

// the answers of Bitbucket Cloud the client turns into the shapes above
type (
	cloudWorkspace struct {
		Slug string `json:"slug"`
		Name string `json:"name"`
		UUID string `json:"uuid"`
	}
	cloudWorkspaceAccess struct {
		cloudWorkspace
		Workspace *cloudWorkspace `json:"workspace"`
	}
	cloudRepository struct {
		Slug      string `json:"slug"`
		Name      string `json:"name"`
		IsPrivate bool   `json:"is_private"`
	}
	cloudRef struct {
		Name   string `json:"name"`
		Type   string `json:"type"`
		Target struct {
			Hash string    `json:"hash"`
			Date time.Time `json:"date"`
		} `json:"target"`
	}
	cloudCommit struct {
		Hash    string    `json:"hash"`
		Date    time.Time `json:"date"`
		Message string    `json:"message"`
		Author  struct {
			Raw  string `json:"raw"`
			User *struct {
				DisplayName string `json:"display_name"`
			} `json:"user"`
		} `json:"author"`
		Parents []struct {
			Hash string `json:"hash"`
		} `json:"parents"`
	}
	cloudSrcEntry struct {
		Path string `json:"path"`
		Type string `json:"type"`
	}
	cloudDiffstat struct {
		Status string `json:"status"`
		Old    *struct {
			Path string `json:"path"`
		} `json:"old"`
		New *struct {
			Path string `json:"path"`
		} `json:"new"`
	}
)
