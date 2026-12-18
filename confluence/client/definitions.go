package client

import (
	"encoding/json"
	"time"
)

// The answers of the client, one shape for Confluence Cloud and a Confluence
// Data Center: both answer the REST API 1.0 in it.
//
// REST API of a Data Center: https://developer.atlassian.com/server/confluence/confluence-server-rest-api/
// REST API of Confluence Cloud: https://developer.atlassian.com/cloud/confluence/rest/v1/

// ConfluenceServerInfo is whether the system answered, and the versions it
// answers with: of the server, empty for Confluence Cloud, and of the REST API.
type ConfluenceServerInfo struct {
	Status      string `json:"status"`
	Name        string `xml:"name" json:"name"`
	Version     string `xml:"version" json:"version"`
	BuildNumber string `xml:"buildNumber" json:"buildNumber"`
	RestAPI     string `json:"restApi"`
}

// Versions is the versions as a log names them: server=x.y.z, rest-api=n.
func (s ConfluenceServerInfo) Versions() string {
	return "server=" + s.Version + ", rest-api=" + s.RestAPI
}

// ConfluenceSpace is a space.
type ConfluenceSpace struct {
	ID   int    `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// ConfluencePage is a page with its version, the pages above it from the top
// of its space down, and - in a tree - the pages right below it.
type ConfluencePage struct {
	ID        string               `json:"id"`
	Type      string               `json:"type"`
	Status    string               `json:"status"`
	Title     string               `json:"title"`
	Version   ConfluenceVersion    `json:"version"`
	Ancestors []ConfluenceAncestor `json:"ancestors"`
	Children  []*ConfluencePage    `json:"children,omitempty"`
}

// ConfluenceAttachment is an attachment of a page: its id, its file name, its
// version, and its media type and labels.
type ConfluenceAttachment struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Version  ConfluenceVersion `json:"version"`
	Metadata struct {
		MediaType string `json:"mediaType"`
		Labels    struct {
			Results []ConfluenceLabel `json:"results"`
		} `json:"labels"`
	} `json:"metadata"`
}

// ConfluenceLabel is a label of a page or an attachment.
type ConfluenceLabel struct {
	Prefix string `json:"prefix"`
	Name   string `json:"name"`
}

// ConfluenceProperty is a content property of a page: its key and its value
// as Confluence holds it.
type ConfluenceProperty struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}

// ConfluenceVersion is a version of a page or an attachment: its number, its
// author and its date. A Data Center names the author by the username,
// Confluence Cloud by the account id.
type ConfluenceVersion struct {
	By struct {
		Type        string `json:"type"`
		Username    string `json:"username,omitempty"`
		AccountID   string `json:"accountId,omitempty"`
		DisplayName string `json:"displayName"`
	} `json:"by"`
	When   time.Time `json:"when"`
	Number int       `json:"number"`
}

// ConfluenceAncestor is a page above a page.
type ConfluenceAncestor struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// the page of a list: the url of the next one, relative to the url of the
// system, empty on the last
type page[T any] struct {
	Results []T `json:"results"`
	Links   struct {
		Next string `json:"next"`
	} `json:"_links"`
}

// a page or an attachment with what the client reads of it beyond the list
type content struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Body   struct {
		Storage struct {
			Value string `json:"value"`
		} `json:"storage"`
	} `json:"body"`
	Version ConfluenceVersion `json:"version"`
	Links   struct {
		Download string `json:"download"`
	} `json:"_links"`
}
