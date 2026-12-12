// Package file is the connector of FILE: the folders of a folder of a file
// system - a disk or a share -, their files and the content of a file. A
// library is a folder - a file system keeps no revisions -, where a run
// names it, e.g. -at motor/1.2.3; a library named alone is the folder of its
// name below the url.
package file

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/treporting/connector"
)

// File is one folder of a file system, the url of the configuration. It
// reads only: it opens, lists and stats, and writes nothing.
//
// @implements SR_7@1.1.1
type File struct {
	root string
	name string
}

var _ connector.Connector = (*File)(nil)

// New is the connector of the folder at address, a file url: e.g.
// file:///data/motor, file:///C:/data/motor, or on Windows
// file://server/share/motor for a share - elsewhere a share is named by the
// folder it is mounted at. The access is the file system's own; none is
// asked.
//
// @implements SR_8@1.1.1, SR_12@1.1.1
func New(address string, _ connector.Access) (connector.Connector, error) {

	root, err := rootOf(address)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("FILE url %q: %w", address, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("FILE url %q names no folder", address)
	}
	return &File{root: root, name: "FILE/" + strings.TrimPrefix(filepath.ToSlash(root), "/")}, nil
}

// rootOf is the folder a file url names, as the operating system writes it.
//
// @implements SR_12@1.1.1
func rootOf(address string) (string, error) {

	parsed, err := url.Parse(address)
	if err != nil {
		return "", fmt.Errorf("FILE url %q: %w", address, err)
	}
	if parsed.Scheme != "file" || parsed.Path == "" || parsed.Path == "/" {
		return "", fmt.Errorf("FILE url %q names no folder: file:///<path>, or file://<server>/<share>/<path>", address)
	}
	path := parsed.Path
	switch {
	case parsed.Host != "" && parsed.Host != "localhost" && runtime.GOOS != "windows":
		return "", fmt.Errorf("FILE url %q names a share: name the folder it is mounted at, file:///<path>", address)
	case parsed.Host != "" && parsed.Host != "localhost":
		path = "//" + parsed.Host + path
	case len(path) > 2 && path[0] == '/' && path[2] == ':':
		//	a drive, file:///C:/data
		path = path[1:]
	}
	return filepath.Clean(filepath.FromSlash(strings.TrimSuffix(path, "/"))), nil
}

// Name names the folder as the information is kept under: FILE/<path>.
func (f *File) Name() string { return f.name }

// Labels is every folder directly below the url, each with the date of its
// last change, oldest first by that date.
//
// @implements SR_1@1.1.1
func (f *File) Labels() ([]connector.Label, error) {

	entries, err := os.ReadDir(f.root)
	if err != nil {
		return nil, err
	}
	var labels []connector.Label
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		label, err := f.At(entry.Name(), entry.Name(), "")
		if err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}
	sort.SliceStable(labels, func(i, k int) bool { return labels[i].Date.Before(labels[k].Date) })
	return labels, nil
}

// At is the library named at a folder below the url, with the date of its
// last change and its path as its identity; a file system keeps no
// revisions, so a revision named is an error, and so is a folder it does
// not hold, with its path.
//
// @implements SR_11@1.1.1, SR_2@1.1.1, SR_3@1.1.1
func (f *File) At(name, folder, revision string) (connector.Label, error) {

	if revision != "" {
		return connector.Label{}, fmt.Errorf("FILE keeps no revisions: name the folder alone, e.g. -at %s", folder)
	}
	folder = strings.Trim(filepath.ToSlash(folder), "/")
	path := filepath.Join(f.root, filepath.FromSlash(folder))
	if rel, err := filepath.Rel(f.root, path); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return connector.Label{}, fmt.Errorf("%s: the folder %s is not below the url", f.name, folder)
	}
	info, err := os.Stat(path)
	if err != nil {
		return connector.Label{}, err
	}
	if !info.IsDir() {
		return connector.Label{}, fmt.Errorf("%s holds no folder %s", f.name, folder)
	}
	return connector.Label{Name: name, ID: filepath.ToSlash(path), Date: info.ModTime().UTC(), Folder: folder}, nil
}

// Walk hands visit every file below the folder of a library, with its path
// below that folder; links are not followed.
//
// @implements SR_4@1.1.1
func (f *File) Walk(label connector.Label, visit func(connector.File) error) error {

	top := filepath.Join(f.root, filepath.FromSlash(label.Folder))
	return filepath.WalkDir(top, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(top, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		return visit(connector.File{Path: connector.PathOf(label, rel),
			InRepository: strings.TrimPrefix(label.Folder+"/"+rel, "/")})
	})
}

// Content is the content of a file, byte for byte.
//
// @implements SR_6@1.1.1, SR_10@1.1.1
func (f *File) Content(_ connector.Label, file connector.File) ([]byte, error) {
	//nolint:gosec // G304: the path is a file below the folder the configuration names, as Walk found it
	return os.ReadFile(f.path(file))
}

// Revision is the identity of a file in a file system, which keeps no
// revisions: the date of its last change.
//
// @implements SR_5@1.1.1
func (f *File) Revision(_ connector.Label, file connector.File) (string, error) {

	info, err := os.Stat(f.path(file))
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New(file.InRepository + " is no file")
	}
	return info.ModTime().UTC().Format(time.RFC3339Nano), nil
}

// path is where a file of the url lies in the file system.
func (f *File) path(file connector.File) string {
	return filepath.Join(f.root, filepath.FromSlash(file.InRepository))
}
