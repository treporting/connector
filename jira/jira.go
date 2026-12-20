// Package jira is the connector of JIRA, Jira Cloud or a Jira Data Center:
// the versions of a project, its issues, and an issue with every field,
// through its client. A repository is a project. Jira keeps no state of a
// project as it was at a time, so a library is the project as it is read at
// the time of the import, or a version of it, the issues fixed in it; a file
// is an issue, its key the path and the date of its last change the
// revision. The fields go unmapped: mapping them is converter-trace's.
package jira

import (
	"errors"
	"fmt"
	"time"

	"github.com/treporting/connector"
	client "github.com/treporting/connector/jira/client"
)

// Jira is one project of Jira Cloud or of a Jira Data Center.
type Jira struct {
	client  *client.Jira
	project string
}

var _ connector.Connector = (*Jira)(nil)

// New is the connector of the project at address, the url the configuration
// names: <site>/projects/<key> on Jira Cloud, <host>/projects/<key> of a Data
// Center.
//
// @implements SR_24@1.1.1
func New(address string, access connector.Access) (connector.Connector, error) {
	c, project, err := client.Open(address, access.User, access.Token, false)
	if err != nil {
		return nil, err
	}
	return &Jira{client: c, project: project}, nil
}

// Name names the project as the information is kept under: JIRA/<key>.
func (j *Jira) Name() string {
	return "JIRA/" + j.project
}

// Labels is every version of the project, with its id and its release date,
// oldest first by that date.
//
// @implements SR_8@1.1.1
func (j *Jira) Labels() ([]connector.Label, error) {

	versions, err := j.client.GetVersions(j.project)
	if err != nil {
		return nil, err
	}
	labels := make([]connector.Label, 0, len(versions))
	for _, version := range versions {
		labels = append(labels, labelOf(version.Name, version))
	}
	return labels, nil
}

// At is the library a run names: with no folder the project as it is now, at
// the time of the import; with a folder the version of that name or id, with
// its release date. Jira keeps no revisions, so a revision named is an
// error, and so is a project or a version Jira does not hold.
//
// @implements SR_9@1.1.1, SR_10@1.1.1
func (j *Jira) At(name, folder, revision string) (connector.Label, error) {

	if revision != "" {
		return connector.Label{}, fmt.Errorf("JIRA keeps no revisions: name a version alone, e.g. -at %s, or none for the project as it is now", folder)
	}
	if folder == "" {
		if _, err := j.client.GetProject(j.project); err != nil {
			return connector.Label{}, err
		}
		return connector.Label{Name: name, ID: j.project, Date: time.Now().UTC()}, nil
	}
	version, err := j.client.GetVersion(j.project, folder)
	if err != nil {
		return connector.Label{}, err
	}
	return labelOf(name, version), nil
}

// labelOf is the library of a version: its name the folder, its id the
// identity, its release date the date, none where it has none.
func labelOf(name string, version client.IssueVersion) connector.Label {
	date, _ := time.Parse(time.DateOnly, version.ReleaseDate)
	return connector.Label{Name: name, ID: version.ID, Date: date, Folder: version.Name}
}

// Walk hands visit every issue of a library, the project or the version, its
// key the path, and the date of its last change kept to give as its revision.
//
// @implements SR_11@1.1.1, SR_13@1.1.1, SR_22@1.1.1
func (j *Jira) Walk(label connector.Label, visit func(connector.File) error) error {

	var issues []client.Issue
	var err error
	if label.Folder == "" {
		issues, err = j.client.GetIssues(j.project)
	} else {
		issues, err = j.client.GetIssuesByVersion(j.project, label.Folder)
	}
	if err != nil {
		return err
	}
	for _, issue := range issues {
		file := connector.File{Path: connector.PathOf(label, issue.Key), InRepository: issue.Key,
			Ref: issue.Fields.Updated.UTC().Format(time.RFC3339Nano)}
		if err := visit(file); err != nil {
			return err
		}
	}
	return nil
}

// Content is an issue as Jira answers it, byte for byte: every field,
// unmapped, and its links to other issues.
//
// @implements SR_22@1.1.1, SR_23@1.1.1
func (j *Jira) Content(_ connector.Label, file connector.File) ([]byte, error) {
	return j.client.GetIssue(file.InRepository)
}

// Revision is the date of the last change of an issue, as Walk found it:
// Jira counts no versions of an issue.
//
// @implements SR_22@1.1.1
func (j *Jira) Revision(_ connector.Label, file connector.File) (string, error) {
	if file.Ref == "" {
		return "", errors.New(file.InRepository + " has no date of its last change: hand the file Walk gave")
	}
	return file.Ref, nil
}
