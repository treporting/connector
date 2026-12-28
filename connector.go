// Package connector is what extractor-trace asks of the system that holds a
// repository - GITHUB, SVN, JFROG, FILE, BITBUCKET, CONFLUENCE or JIRA: its
// libraries, their files and the content of a file. The
// connector gives access only; the run of an extraction is extractor-trace's,
// and so is the choice of the connector by the system the configuration names
// (Of in extractor-trace).
//
// The interface and its types are the contract between extractor-trace and a
// connector, no behaviour of their own: no requirement names them.
//
// One interface for every system, so the run is written once. A connector
// gives values and errors back - no listeners, no state between two calls:
// what it needs to fetch a file travels in the File.
package connector

import (
	"strings"
	"time"
)

// Label is a library of a repository: a tag in GITHUB, a folder at a
// revision in SVN, a folder in JFROG, a version or the project as it is now
// in JIRA.
type Label struct {
	// the name, e.g. T046.0
	Name string
	// its identity in the system, e.g. the commit a tag names
	ID string
	// the date of that identity, which orders the libraries
	Date time.Time
	// the folder of the library in the repository, e.g. trunk; empty where
	// the library is the whole repository at its identity, as a tag is
	Folder string
}

// File is a file of a library.
type File struct {
	// the path as the packages get it: the library in front, then the path
	// below the folder of the library, e.g.
	// /tag/T046.0/requirements/software-requirements.yaml
	Path string
	// the path in the repository, e.g. requirements/software-requirements.yaml
	InRepository string
	// what the connector needs to fetch it, e.g. the blob of a file in GITHUB
	Ref string
}

// Connector is the access to the system that holds one repository.
type Connector interface {
	// Name names the repository in the system, e.g. GITHUB/treporting/tools:
	// the system the information is kept under.
	Name() string
	// Labels is every library of the repository, oldest first by its date:
	// a tag or a folder of its name.
	Labels() ([]Label, error)
	// At is the library named at the folder and revision a run names, e.g.
	// trunk and 1234: an error with the url and the revision where the
	// repository does not hold that folder at that revision.
	At(name, folder, revision string) (Label, error)
	// Walk hands visit every file of a library, and stops at the first error
	// visit gives; a library it cannot list is its error.
	Walk(label Label, visit func(File) error) error
	// Content is the content of a file of a library, byte for byte.
	Content(label Label, file File) ([]byte, error)
	// Revision is the revision that last changed a file, up to the library.
	Revision(label Label, file File) (string, error)
}

// Access is what a connector logs in with, from the environment or a file
// the operator names - never from the configuration.
type Access struct {
	User, Token string
}

// New makes a connector of a system at an address.
type New func(url string, access Access) (Connector, error)

// PathOf is the path a package gets for a file of a library, inLibrary the
// path of the file below the folder of the library.
func PathOf(label Label, inLibrary string) string {
	return "/tag/" + label.Name + "/" + inLibrary
}

// InLibrary is the path of a file below the folder of its library.
func InLibrary(label Label, file File) string {
	return strings.TrimPrefix(file.Path, "/tag/"+label.Name+"/")
}
