// Package confluence is the connector of CONFLUENCE, Confluence Cloud or a
// Confluence Data Center: a page the run names with the pages below it, and
// their attachments, as the files of a library, through its client.
package confluence

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/treporting/connector"
	client "github.com/treporting/connector/confluence/client"
)

// Confluence is one site of Confluence Cloud or one Data Center.
type Confluence struct {
	client *client.Confluence
	name   string
}

var _ connector.Connector = (*Confluence)(nil)

// the kinds of what a file of a library is, in its Ref
const (
	pageRef       = "page:"
	attachmentRef = "attachment:"
)

// New is the connector of the system at address, the url the configuration
// names: <site>/wiki on Confluence Cloud, <host> of a Data Center.
//
// @implements SR_1@1.1.1
func New(address string, access connector.Access) (connector.Connector, error) {
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("CONFLUENCE url %q names no system: <site>/wiki or <host>", address)
	}
	return &Confluence{client: client.NewConfluenceClient(address, access.User, access.Token, false, false),
		name: "CONFLUENCE/" + parsed.Host + strings.TrimSuffix(parsed.Path, "/")}, nil
}

// Name names the system as the information is kept under:
// CONFLUENCE/<host>[/<path>].
func (c *Confluence) Name() string { return c.name }

// Labels is none: Confluence keeps no tags or other baselines of its own, so
// a library is the page a run names (At).
//
// @implements SR_8@1.1.1
func (c *Confluence) Labels() ([]connector.Label, error) {
	return nil, nil
}

// At is the library named at a page, by its id - 123456 - or by its title in
// a space - SPACE/Title -, with the id of the page and the date of its
// version. A page Confluence does not hold is an error with the id, or the
// space and the title; a revision named is an error too, as a tree of pages
// keeps none of its own.
//
// @implements SR_8@1.1.1, SR_9@1.1.1, SR_10@1.1.1
func (c *Confluence) At(name, folder, revision string) (connector.Label, error) {

	if revision != "" {
		return connector.Label{}, fmt.Errorf("CONFLUENCE keeps no revision of a tree of pages: name the page alone, e.g. -at %s", folder)
	}
	folder = strings.Trim(folder, "/")
	var page client.ConfluencePage
	var err error
	space, title, inSpace := strings.Cut(folder, "/")
	if inSpace {
		page, err = c.client.FindPage(space, title)
	} else {
		page, err = c.client.GetContent(folder)
	}
	if err != nil {
		if client.NotHeld(err) {
			if inSpace {
				return connector.Label{}, fmt.Errorf("%s holds no page %q in the space %s: %w", c.name, title, space, err)
			}
			return connector.Label{}, fmt.Errorf("%s holds no page %s: %w", c.name, folder, err)
		}
		return connector.Label{}, err
	}
	return connector.Label{Name: name, ID: page.ID, Date: page.Version.When, Folder: folder}, nil
}

// Walk hands visit the page of a library, every page below it and the
// attachments of each, with its path of page titles from the page of the
// library down to it, an attachment with its file name after them.
//
// @implements SR_11@1.1.1
func (c *Confluence) Walk(label connector.Label, visit func(connector.File) error) error {

	top, err := c.client.GetContent(label.ID)
	if err != nil {
		return err
	}
	var walk func(page client.ConfluencePage, path string) error
	walk = func(page client.ConfluencePage, path string) error {
		if err := visit(connector.File{Path: connector.PathOf(label, path), InRepository: path, Ref: pageRef + page.ID}); err != nil {
			return err
		}
		attachments, err := c.client.GetAttachments(page.ID)
		if err != nil {
			return err
		}
		for _, attachment := range attachments {
			at := path + "/" + attachment.Title
			if err := visit(connector.File{Path: connector.PathOf(label, at), InRepository: at, Ref: attachmentRef + attachment.ID}); err != nil {
				return err
			}
		}
		children, err := c.client.GetChildPages(page.ID)
		if err != nil {
			return err
		}
		for _, child := range children {
			if err := walk(child, path+"/"+child.Title); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(top, top.Title)
}

// Content is the text of a page in the storage format Confluence holds it
// in, or an attachment byte for byte.
//
// @implements SR_13@1.1.1
func (c *Confluence) Content(_ connector.Label, file connector.File) ([]byte, error) {
	if id, ok := strings.CutPrefix(file.Ref, attachmentRef); ok {
		return c.client.GetAttachment(id)
	}
	id, ok := strings.CutPrefix(file.Ref, pageRef)
	if !ok {
		return nil, fmt.Errorf("%s: %s is neither a page nor an attachment", c.name, file.Path)
	}
	text, err := c.client.GetPage(id)
	if err != nil {
		return nil, err
	}
	return []byte(text), nil
}

// Revision is the version of a page or an attachment and the date of that
// version, <number>@<date>, e.g. 7@2026-12-01T10:00:00Z.
//
// @implements SR_12@1.1.1
func (c *Confluence) Revision(_ connector.Label, file connector.File) (string, error) {
	_, id, found := strings.Cut(file.Ref, ":")
	if !found {
		return "", fmt.Errorf("%s: %s is neither a page nor an attachment", c.name, file.Path)
	}
	content, err := c.client.GetContent(id)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d@%s", content.Version.Number, content.Version.When.UTC().Format(time.RFC3339)), nil
}
