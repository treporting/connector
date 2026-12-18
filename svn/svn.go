// Package svn is the connector of SVN: the folders of a repository at a
// revision, their files and the content of a file, through its client. A
// library is a folder at a revision - where it lies is the customer's, so a
// run names it, e.g. trunk@1234; a library named alone is the folder of its
// name below the url, at its last revision. The url is the root of the
// repository or a folder below it; a folder is named from the url.
package svn

import (
	"fmt"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/treporting/connector"
	client "github.com/treporting/connector/svn/client"
)

// SVN is one repository of an SVN server, read from a url.
type SVN struct {
	client *client.SvnClient
	name   string
	url    *url.URL
	access connector.Access

	// the root of the repository and the path of the url from there, asked
	// once the first time they are needed
	mutex sync.Mutex
	root  *client.SvnClient
	below string
}

var _ connector.Connector = (*SVN)(nil)

// New is the connector of the repository at address, the url of its root,
// e.g. https://svn.example.com/repos/motor, or of a folder below it, e.g.
// https://svn.example.com/repos/motor/projects; the password is the token of
// the access, from SVN_TOKEN.
//
// @implements SR_28@2.1.1
func New(address string, access connector.Access) (connector.Connector, error) {

	parsed, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("SVN url %q: %w", address, err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("SVN url %q names no repository: http(s)://<host>/<path of the repository>", address)
	}
	return &SVN{client: client.NewSvnClient(false, address, "", access.User, access.Token, "", false),
		name: "SVN/" + parsed.Host + strings.TrimSuffix(parsed.Path, "/"), url: parsed, access: access}, nil
}

// repository is the client at the root of the repository and the path of the
// url from there, empty at the root.
//
//	A folder or file at a revision, !svn/rvr/<revision>/<path>, is asked at
//	the root of the repository: below it the server answers 404. The server
//	names the path of the url from the root, and the url less that path is
//	the root. Asked once; an error is asked again the next time.
//
// @implements SR_28@2.1.1
func (s *SVN) repository() (*client.SvnClient, string, error) {

	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.root != nil {
		return s.root, s.below, nil
	}
	status, err := s.client.GetStatus("")
	if err != nil {
		return nil, "", err
	}
	below := strings.Trim(status.RelativePath, "/")
	if below == "" {
		s.root = s.client
		return s.root, "", nil
	}
	folder := strings.TrimSuffix(s.url.Path, "/")
	if !strings.HasSuffix(folder, "/"+below) {
		return nil, "", fmt.Errorf("%s: the server names its path from the root of the repository %s, and the url does not end on it",
			s.url.Redacted(), below)
	}
	root := s.url.Scheme + "://" + s.url.Host + strings.TrimSuffix(folder, "/"+below)
	s.root = client.NewSvnClient(false, root, "", s.access.User, s.access.Token, "", false)
	s.below = below
	return s.root, s.below, nil
}

// belowURL is the path of a path from the root of the repository below the
// url, and whether it lies there at all; the url itself is empty.
func belowURL(below, fromRoot string) (string, bool) {

	fromRoot = strings.Trim(fromRoot, "/")
	switch {
	case below == "":
		return fromRoot, true
	case fromRoot == below:
		return "", true
	case strings.HasPrefix(fromRoot, below+"/"):
		return strings.TrimPrefix(fromRoot, below+"/"), true
	}
	return "", false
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

	root, below, err := s.repository()
	if err != nil {
		return nil, err
	}
	status, err := s.client.GetStatus("")
	if err != nil {
		return nil, err
	}
	list, err := root.GetListOfDepth(at(status.Revisions, below), status.Revisions, "immediates")
	if err != nil {
		return nil, err
	}
	var labels []connector.Label
	for _, item := range list.Items {
		folder, there := belowURL(below, item.Path)
		if item.Type != "dir" || !there || folder == "" {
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
	root, below, err := s.repository()
	if err != nil {
		return connector.Label{}, err
	}
	list, err := root.GetListOfDepth(at(revision, path.Join(below, folder)), revision, "empty")
	if err != nil {
		return connector.Label{}, err
	}
	if len(list.Items) != 1 || list.Items[0].Type != "dir" {
		return connector.Label{}, fmt.Errorf("%s holds no folder %s at revision %s", s.name, folder, revision)
	}
	logs, err := root.GetLogs("", revision, revision)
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

	root, below, err := s.repository()
	if err != nil {
		return err
	}
	folder := path.Join(below, label.Folder)
	list, err := root.GetListOfDepth(at(label.ID, folder), label.ID, "infinity")
	if err != nil {
		return err
	}
	prefix := "/" + folder + "/"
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

// Content is the content of a file at the revision of its library; the file
// names its path from the root of the repository.
//
// @implements SR_11@1.1.1
func (s *SVN) Content(label connector.Label, file connector.File) ([]byte, error) {
	root, _, err := s.repository()
	if err != nil {
		return nil, err
	}
	return root.GetFileAsStream(file.InRepository, label.ID)
}

// Revision is the revision that last changed the file, up to the revision
// of the library: the listing named it already.
//
// @implements SR_18@1.1.1
func (s *SVN) Revision(_ connector.Label, file connector.File) (string, error) {
	return file.Ref, nil
}
