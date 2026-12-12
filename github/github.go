// Package github is the connector of GITHUB: the tags of a repository, the
// files of a tag and their content, through its client.
package github

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/treporting/connector"
	client "github.com/treporting/connector/github/client"
)

// GitHub is one repository of a GitHub server.
type GitHub struct {
	client      *client.Client
	owner, repo string
}

var _ connector.Connector = (*GitHub)(nil)

// New is the connector of the repository at address, the address of the
// REST API the configuration names, e.g.
// https://api.github.com/repos/<owner>/<repo>, or on a GitHub Enterprise
// Server https://<host>/api/v3/repos/<owner>/<repo>.
//
// @implements SR_35@1.1.1
func New(address string, access connector.Access) (connector.Connector, error) {

	parsed, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("GITHUB url %q: %w", address, err)
	}
	api, rest, found := strings.Cut(parsed.Path, "/repos/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if !found || len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("GITHUB url %q names no repository: <api>/repos/<owner>/<repo>", address)
	}
	user := access.User
	if user == "" {
		user = "token"
	}
	base := parsed.Scheme + "://" + parsed.Host + api
	return &GitHub{client: client.NewGithubClient(base, "", user, access.Token, false, false),
		owner: parts[0], repo: parts[1]}, nil
}

// Name names the repository as the information is kept under:
// GITHUB/<owner>/<repo>.
func (g *GitHub) Name() string {
	return "GITHUB/" + g.owner + "/" + g.repo
}

// Labels is every tag, with the commit it names and that commit's date,
// oldest first by that date.
//
// @implements SR_5@1.3.1
func (g *GitHub) Labels() ([]connector.Label, error) {

	tags, err := g.client.GetTags(g.owner, g.repo, true)
	if err != nil {
		return nil, err
	}
	labels := make([]connector.Label, 0, len(tags))
	for _, tag := range tags {
		commit, err := g.client.GetCommit(g.owner, g.repo, tag.Commit.Sha)
		if err != nil {
			return nil, fmt.Errorf("the date of tag %s: %w", tag.Name, err)
		}
		labels = append(labels, connector.Label{Name: tag.Name, ID: tag.Commit.Sha, Date: commit.Commit.Committer.Date})
	}
	sort.SliceStable(labels, func(i, j int) bool { return labels[i].Date.Before(labels[j].Date) })
	return labels, nil
}

// At is the library named at a folder of the repository at a commit - its
// sha, a tag or a branch - with the sha and the date of that commit.
//
// @implements SR_7@1.2.1, SR_32@1.1.1
func (g *GitHub) At(name, folder, revision string) (connector.Label, error) {

	if revision == "" {
		return connector.Label{}, fmt.Errorf("-at %s names no commit: <folder>@<commit, tag or branch>", folder)
	}
	commit, err := g.client.GetCommit(g.owner, g.repo, revision)
	if err != nil {
		return connector.Label{}, fmt.Errorf("%s at %s: %w", folder, revision, err)
	}
	return connector.Label{Name: name, ID: commit.Sha, Date: commit.Commit.Committer.Date,
		Folder: strings.Trim(folder, "/")}, nil
}

// Walk hands visit every file of the tree of the commit a library names -
// folders and submodules not - below the folder of the library, with its
// path below that folder. A tree GitHub cut short, or one without the
// folder, is the error of the library.
//
// @implements SR_9@2.1.1, SR_33@1.1.1
func (g *GitHub) Walk(label connector.Label, visit func(connector.File) error) error {

	tree, err := g.client.GetTree(g.owner, g.repo, label.ID)
	if err != nil {
		return err
	}
	prefix, held := "", label.Folder == ""
	if label.Folder != "" {
		prefix = label.Folder + "/"
	}
	for _, entry := range tree.Tree {
		if entry.Type == "tree" && entry.Path == label.Folder {
			held = true
		}
		if entry.Type != "blob" || !strings.HasPrefix(entry.Path, prefix) {
			continue
		}
		file := connector.File{Path: connector.PathOf(label, strings.TrimPrefix(entry.Path, prefix)),
			InRepository: entry.Path, Ref: entry.Sha}
		if err := visit(file); err != nil {
			return err
		}
	}
	if !held {
		return fmt.Errorf("%s holds no folder %s at %s", g.Name(), label.Folder, label.ID)
	}
	return nil
}

// Content is the content of a file, decoded from the base64 GitHub sends.
//
// @implements SR_12@1.3.1
func (g *GitHub) Content(_ connector.Label, file connector.File) ([]byte, error) {

	blob, err := g.client.GetBlob(g.owner, g.repo, file.Ref)
	if err != nil {
		return nil, err
	}
	if blob.Encoding != "base64" {
		return nil, fmt.Errorf("GitHub handed %s as %q, not as base64", file.Path, blob.Encoding)
	}
	return base64.StdEncoding.DecodeString(blob.Content)
}

// Revision is the commit that last changed the file, up to the commit of
// the library.
//
// @implements SR_34@1.1.1
func (g *GitHub) Revision(label connector.Label, file connector.File) (string, error) {

	commit, err := g.client.GetLastCommitOfPath(g.owner, g.repo, label.ID, file.InRepository)
	if err != nil {
		return "", err
	}
	return commit.Sha, nil
}
