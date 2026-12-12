// Package svn is the connector of SVN: the folders of a repository at a
// revision, their files and the content of a file, through its client. A
// library is a folder at a revision - where it lies is the customer's, so a
// run names it, e.g. trunk@1234; a library named alone is the folder of its
// name below the url, at its last revision.
package svn

import (
	"fmt"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/treporting/connector"
	client "github.com/treporting/connector/svn/client"
)

// SVN is one repository of an SVN server.
type SVN struct {
	client *client.SvnClient
	name   string
}

var _ connector.Connector = (*SVN)(nil)

// New is the connector of the repository at address, the url of its root,
// e.g. https://svn.example.com/repos/motor; the password is the token of the
// access, from SVN_TOKEN.
//
// @implements SR_28@1.1.1
func New(address string, access connector.Access) (connector.Connector, error) {

	parsed, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("SVN url %q: %w", address, err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("SVN url %q names no repository: http(s)://<host>/<path of the repository>", address)
	}
	return &SVN{client: client.NewSvnClient(false, address, "", access.User, access.Token, "", false),
		name: "SVN/" + parsed.Host + strings.TrimSuffix(parsed.Path, "/")}, nil
}

// Name names the repository as the information is kept under:
// SVN/<host>/<path of the repository>.
func (s *SVN) Name() string { return s.name }

// at is the path that asks a folder or file at a revision, whether or not
// it is still there at the latest one.
func at(revision, inRepository string) string {
	return "!svn/rvr/" + revision + "/" + strings.Trim(inRepository, "/")
}

// Labels is every folder directly below the url at the latest revision, each
// at the revision that last changed it, oldest first by its date.
//
// @implements SR_27@1.1.1
func (s *SVN) Labels() ([]connector.Label, error) {

	status, err := s.client.GetStatus("")
	if err != nil {
		return nil, err
	}
	list, err := s.client.GetListOfDepth(at(status.Revisions, ""), status.Revisions, "immediates")
	if err != nil {
		return nil, err
	}
	var labels []connector.Label
	for _, item := range list.Items {
		folder := strings.Trim(item.Path, "/")
		if item.Type != "dir" || folder == "" {
			continue
		}
		labels = append(labels, connector.Label{Name: folder, ID: strconv.Itoa(item.Revision), Date: item.CreatedAt, Folder: folder})
	}
	sort.SliceStable(labels, func(i, j int) bool { return labels[i].Date.Before(labels[j].Date) })
	return labels, nil
}

// At is the library named at a folder at a revision, with the date of that
// revision; a folder the repository does not hold there is the error of the
// system, with the url and the revision (SR_6).
//
// @implements SR_26@1.1.1, SR_6@1.1.1
func (s *SVN) At(name, folder, revision string) (connector.Label, error) {

	if number, err := strconv.Atoi(revision); err != nil || number < 0 {
		return connector.Label{}, fmt.Errorf("the revision of %s is %q, no number", folder, revision)
	}
	folder = strings.Trim(folder, "/")
	list, err := s.client.GetListOfDepth(at(revision, folder), revision, "empty")
	if err != nil {
		return connector.Label{}, err
	}
	if len(list.Items) != 1 || list.Items[0].Type != "dir" {
		return connector.Label{}, fmt.Errorf("%s holds no folder %s at revision %s", s.name, folder, revision)
	}
	logs, err := s.client.GetLogs("", revision, revision)
	if err != nil {
		return connector.Label{}, err
	}
	if len(logs.Items) != 1 {
		return connector.Label{}, fmt.Errorf("%s holds no revision %s", s.name, revision)
	}
	return connector.Label{Name: name, ID: revision, Date: logs.Items[0].CreatedAt, Folder: folder}, nil
}

// Walk hands visit every file below the folder of a library at its revision,
// with its path below that folder; the revision that last changed it travels
// in the Ref.
//
// @implements SR_8@1.1.1
func (s *SVN) Walk(label connector.Label, visit func(connector.File) error) error {

	list, err := s.client.GetListOfDepth(at(label.ID, label.Folder), label.ID, "infinity")
	if err != nil {
		return err
	}
	prefix := "/" + label.Folder + "/"
	for _, item := range list.Items {
		if item.Type != "file" || !strings.HasPrefix(item.Path, prefix) {
			continue
		}
		file := connector.File{Path: connector.PathOf(label, strings.TrimPrefix(item.Path, prefix)),
			InRepository: path.Clean(strings.TrimPrefix(item.Path, "/")), Ref: strconv.Itoa(item.Revision)}
		if err := visit(file); err != nil {
			return err
		}
	}
	return nil
}

// Content is the content of a file at the revision of its library.
//
// @implements SR_11@1.1.1
func (s *SVN) Content(label connector.Label, file connector.File) ([]byte, error) {
	return s.client.GetFileAsStream(file.InRepository, label.ID)
}

// Revision is the revision that last changed the file, up to the revision
// of the library: the listing named it already.
//
// @implements SR_18@1.1.1
func (s *SVN) Revision(_ connector.Label, file connector.File) (string, error) {
	return file.Ref, nil
}
