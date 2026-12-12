// Package jfrog is the connector of JFROG: the folders of a repository of an
// Artifactory, their files and the content of a file, through its client,
// with GET requests alone. A library is a folder - JFROG keeps no revisions
// -, where a run names it, e.g. -at motor/1.2.3; a library named alone is the
// folder of its name below the url.
package jfrog

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/treporting/connector"
	client "github.com/treporting/connector/jfrog/client"
)

// JFrog is one folder of a repository of an Artifactory, the url of the
// configuration.
type JFrog struct {
	client *client.Client
	// the path of the url below the api, the repository first, e.g.
	// libs-release/motor
	root string
	name string
}

var _ connector.Connector = (*JFrog)(nil)

// New is the connector of the folder at address, e.g.
// https://jfrog.example.com/artifactory/libs-release/motor: the server, its
// /artifactory, and the repository with the folder in it. The password is
// the token of the access, from JFROG_TOKEN.
//
// @implements SR_30@1.1.1
func New(address string, access connector.Access) (connector.Connector, error) {

	parsed, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("JFROG url %q: %w", address, err)
	}
	api, root, found := strings.Cut(parsed.Path, "/artifactory/")
	root = strings.Trim(root, "/")
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || !found || root == "" {
		return nil, fmt.Errorf("JFROG url %q names no repository: http(s)://<host>/artifactory/<repository>[/<folder>]", address)
	}
	base := parsed.Scheme + "://" + parsed.Host
	return &JFrog{client: client.NewClient(base, api+"/artifactory", access.User, access.Token, false, false),
		root: root, name: "JFROG/" + parsed.Host + api + "/artifactory/" + root}, nil
}

// Name names the repository as the information is kept under:
// JFROG/<host>/artifactory/<repository>[/<folder>].
func (j *JFrog) Name() string { return j.name }

// below is the path of the system for a path below the url.
func (j *JFrog) below(path string) string {
	if path = strings.Trim(path, "/"); path == "" {
		return j.root
	}
	return j.root + "/" + path
}

// Labels is every folder directly below the url, each with the date it was
// created, oldest first by that date.
//
// @implements SR_27@1.1.1
func (j *JFrog) Labels() ([]connector.Label, error) {

	folder, err := j.client.GetArtifacts(j.root)
	if err != nil {
		return nil, err
	}
	var labels []connector.Label
	for _, child := range folder.Children {
		if !child.Folder {
			continue
		}
		name := strings.Trim(child.Uri, "/")
		label, err := j.At(name, name, "")
		if err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}
	sort.SliceStable(labels, func(i, k int) bool { return labels[i].Date.Before(labels[k].Date) })
	return labels, nil
}

// At is the library named at a folder below the url, with the date the
// folder was created and its path as its identity; JFROG keeps no
// revisions, so a revision named is an error. A folder the system does not
// hold is its error, with the url (SR_6).
//
// @implements SR_28@1.1.1, SR_29@1.1.1, SR_6@1.1.1
func (j *JFrog) At(name, folder, revision string) (connector.Label, error) {

	if revision != "" {
		return connector.Label{}, fmt.Errorf("JFROG keeps no revisions: name the folder alone, e.g. -at %s", folder)
	}
	folder = strings.Trim(folder, "/")
	item, err := j.client.GetArtifacts(j.below(folder))
	if err != nil {
		return connector.Label{}, err
	}
	if item.Children == nil && !item.Folder {
		return connector.Label{}, fmt.Errorf("%s holds no folder %s", j.name, folder)
	}
	created, err := time.Parse(time.RFC3339, item.Created)
	if err != nil {
		return connector.Label{}, fmt.Errorf("the date %s was created: %w", folder, err)
	}
	return connector.Label{Name: name, ID: j.below(folder), Date: created, Folder: folder}, nil
}

// Walk hands visit every file below the folder of a library, with its path
// below that folder, a folder at a time.
//
// @implements SR_8@1.1.1
func (j *JFrog) Walk(label connector.Label, visit func(connector.File) error) error {

	var walk func(inLibrary string) error
	walk = func(inLibrary string) error {
		folder, err := j.client.GetArtifacts(j.below(strings.Trim(label.Folder+"/"+inLibrary, "/")))
		if err != nil {
			return err
		}
		for _, child := range folder.Children {
			path := strings.TrimPrefix(inLibrary+child.Uri, "/")
			if child.Folder {
				if err := walk(path); err != nil {
					return err
				}
				continue
			}
			file := connector.File{Path: connector.PathOf(label, path), InRepository: strings.Trim(label.Folder+"/"+path, "/")}
			if err := visit(file); err != nil {
				return err
			}
		}
		return nil
	}
	return walk("")
}

// Content is the content of a file, fetched without changing its download
// statistics.
//
// @implements SR_11@1.1.1, SR_14@1.1.1
func (j *JFrog) Content(_ connector.Label, file connector.File) ([]byte, error) {
	return j.client.GetFile(j.below(file.InRepository))
}

// Revision is the identity of a file in JFROG, which keeps no revisions: the
// date of its last change.
//
// @implements SR_21@1.1.1
func (j *JFrog) Revision(_ connector.Label, file connector.File) (string, error) {

	item, err := j.client.GetArtifacts(j.below(file.InRepository))
	if err != nil {
		return "", err
	}
	return item.LastModified, nil
}
