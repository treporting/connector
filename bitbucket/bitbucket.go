// Package bitbucket is the connector of BITBUCKET, a Bitbucket Data Center or
// Bitbucket Cloud: the tags of a repository, the files of a tag or of a
// folder at a commit, and their content, through its client.
package bitbucket

import (
	"fmt"
	"strings"
	"time"

	"github.com/treporting/connector"
	client "github.com/treporting/connector/bitbucket/client"
)

// Bitbucket is one repository of a Bitbucket Data Center or of Bitbucket
// Cloud.
type Bitbucket struct {
	client     *client.Bitbucket
	repository client.Repository
}

var _ connector.Connector = (*Bitbucket)(nil)

// New is the connector of the repository at address, the url the
// configuration names: <api>/2.0/repositories/<workspace>/<repository> on
// Bitbucket Cloud, <host>/rest/api/1.0/projects/<project>/repos/<repository>
// on a Data Center.
//
// @implements SR_1@1.1.1
func New(address string, access connector.Access) (connector.Connector, error) {
	c, repository, err := client.Open(address, access.User, access.Token, false)
	if err != nil {
		return nil, err
	}
	return &Bitbucket{client: c, repository: repository}, nil
}

// Name names the repository as the information is kept under:
// BITBUCKET/<workspace or project>/<repository>.
func (b *Bitbucket) Name() string {
	return "BITBUCKET/" + b.repository.Owner + "/" + b.repository.Slug
}

// Labels is every tag, with the commit it names and that commit's date,
// oldest first by that date.
//
// @implements SR_8@1.1.1
func (b *Bitbucket) Labels() ([]connector.Label, error) {

	tags, err := b.client.GetTags(b.repository.Owner, b.repository.Slug)
	if err != nil {
		return nil, err
	}
	labels := make([]connector.Label, 0, len(tags))
	for _, tag := range tags {
		labels = append(labels, connector.Label{Name: tag.Displayid, ID: tag.Latestcommit, Date: tag.Date})
	}
	return labels, nil
}

// At is the library named at a folder of the repository at a commit - its
// id, a tag or a branch - with the id and the date of that commit; a
// revision the repository does not hold is an error with the workspace or
// the project and the repository.
//
// @implements SR_9@1.1.1, SR_10@1.1.1
func (b *Bitbucket) At(name, folder, revision string) (connector.Label, error) {

	if revision == "" {
		return connector.Label{}, fmt.Errorf("-at %s names no commit: <folder>@<commit, tag or branch>", folder)
	}
	commit, err := b.client.GetCommit(b.repository.Owner, b.repository.Slug, revision)
	if err != nil {
		if client.NotHeld(err) {
			return connector.Label{}, fmt.Errorf("%s holds no tag, branch or commit %s: %w", b.Name(), revision, err)
		}
		return connector.Label{}, fmt.Errorf("%s at %s: %w", folder, revision, err)
	}
	return connector.Label{Name: name, ID: commit.ID, Date: time.UnixMilli(commit.Committertimestamp).UTC(),
		Folder: strings.Trim(folder, "/")}, nil
}

// Walk hands visit every file of the tree of the commit a library names
// below the folder of the library, with its path below that folder. A tree
// without the folder is the error of the library, with the folder and the
// commit.
//
// @implements SR_11@1.1.1, SR_12@1.1.1
func (b *Bitbucket) Walk(label connector.Label, visit func(connector.File) error) error {

	files, err := b.client.GetFiles(b.repository.Owner, b.repository.Slug, label.ID, label.Folder)
	if err != nil {
		if client.NotHeld(err) {
			return fmt.Errorf("%s holds no folder %s at %s: %w", b.Name(), label.Folder, label.ID, err)
		}
		return err
	}
	prefix := ""
	if label.Folder != "" {
		prefix = label.Folder + "/"
	}
	for _, path := range files {
		file := connector.File{Path: connector.PathOf(label, path), InRepository: prefix + path, Ref: label.ID}
		if err := visit(file); err != nil {
			return err
		}
	}
	return nil
}

// Content is the content of a file at the commit of its library, byte for
// byte as the system holds it.
//
// @implements SR_14@1.1.1
func (b *Bitbucket) Content(label connector.Label, file connector.File) ([]byte, error) {
	return b.client.GetContent(b.repository.Owner, b.repository.Slug, label.ID, file.InRepository)
}

// Revision is the commit that last changed the file, up to the commit of the
// library.
//
// @implements SR_13@1.1.1
func (b *Bitbucket) Revision(label connector.Label, file connector.File) (string, error) {
	return b.client.GetLastCommitOfPath(b.repository.Owner, b.repository.Slug, label.ID, file.InRepository)
}
