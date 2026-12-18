package client

import (
	"encoding/xml"
	"time"
	"strings"
)
//
// help for automatically discovery from xml-file, thanks!
// https://www.onlinetool.io/xmltogo/
//

//
// SvnLogReport
//
type SvnLogReport struct {
    XMLName		xml.Name		`xml:"svn: log-report" json:"-"`
	Repository	SvnRepository	`json:"repository"`
    Items 		[]SvnLogItem 	`xml:"svn: log-item" json:"items"`
}
type SvnLogItem struct {
    XMLName		struct{}	`xml:"svn: log-item" json:"-"`
    Revision	int			`xml:"DAV: version-name" json:"id,omitempty"`
	Comment		string		`xml:"DAV: comment" json:"comment,omitempty"`
	CreatedFrom	string		`xml:"DAV: creator-displayname" json:"createdFrom,omitempty"`
	CreatedAt	time.Time	`xml:"svn: date" json:"createdAt,omitempty"`
	ActionsAdd	[]ActionAdd    `xml:"svn: added-path" json:"added,omitempty"`
	ActionsMod	[]ActionMod    `xml:"svn: modified-path" json:"modified,omitempty"`
	ActionsRep	[]ActionRep    `xml:"svn: replaced-path" json:"replaced,omitempty"`
	ActionsDel	[]ActionDel    `xml:"svn: deleted-path" json:"deleted,omitempty"`
}
type ActionAdd struct {
	XMLName 	xml.Name	`xml:"svn: added-path" json:"-"`
    Path		string		`xml:",chardata" json:"path"`
	NodeKind	string		`xml:"node-kind,attr" json:"node-kind,omitempty"`
	TextMods	bool		`xml:"text-mods,attr" json:"text-mods,omitempty"`
	PropMods	bool		`xml:"prop-mods,attr" json:"prop-mods,omitempty"`
	CopyFromPath	string		`xml:"copyfrom-path,attr" json:"copyfrom-path,omitempty"`
	CopyFromRevision	int		`xml:"copyfrom-rev,attr" json:"copyfrom-rev,omitempty"`
}
type ActionMod struct {
	XMLName 	xml.Name	`xml:"svn: modified-path" json:"-"`
    Path		string		`xml:",chardata" json:"path"`
	NodeKind	string		`xml:"node-kind,attr" json:"node-kind,omitempty"`
	TextMods	bool		`xml:"text-mods,attr" json:"text-mods,omitempty"`
	PropMods	bool		`xml:"prop-mods,attr" json:"prop-mods,omitempty"`
}
type ActionRep struct {
	XMLName 	xml.Name	`xml:"svn: replaced-path" json:"-"`
    Path		string		`xml:",chardata" json:"path"`
	NodeKind	string		`xml:"node-kind,attr" json:"node-kind,omitempty"`
	TextMods	bool		`xml:"text-mods,attr" json:"text-mods,omitempty"`
	PropMods	bool		`xml:"prop-mods,attr" json:"prop-mods,omitempty"`
}
type ActionDel struct {
	XMLName 	xml.Name	`xml:"svn: deleted-path" json:"-"`
    Path		string		`xml:",chardata" json:"path"`
	NodeKind	string		`xml:"node-kind,attr" json:"node-kind,omitempty"`
	TextMods	bool		`xml:"text-mods,attr" json:"text-mods,omitempty"`
	PropMods	bool		`xml:"prop-mods,attr" json:"prop-mods,omitempty"`
}
//
// SvnListReport
//
type SvnListReport struct {
    XMLName 	xml.Name 		`xml:"svn: list-report" json:"-"`
	Repository	SvnRepository	`json:"repository"`
    Items   	[]SvnListItem   `xml:"svn: item"`
}

type SvnListItem struct {
    XMLName 		xml.Name 	`xml:"svn: item" json:"-"`
    Path	 		string 		`xml:",chardata" json:"path"`
    Type    		string   	`xml:"node-kind,attr" json:"type,omitempty"`
    Size    		int   		`xml:"size,attr" json:"size,omitempty"`
    Revision  		int  		`xml:"created-rev,attr" json:"revisionID,omitempty"`
	CreatedAt		time.Time   `xml:"date,attr" json:"createdAt,omitempty"`
	CreatedFrom    	string   	`xml:"DAV: creator-displayname" json:"createdFrom,omitempty"`
	Properties		map[string]string	`xml:"-" json:"properties,omitempty"`
}
// customNamespace and svnNamespace are where a PROPFIND answers the
// properties of the user and SVN's own.
const (
	customNamespace = "http://subversion.tigris.org/xmlns/custom/"
	svnNamespace    = "http://subversion.tigris.org/xmlns/svn/"
)

// propertyReport is the answer to a PROPFIND with allprop: every property
// with its namespace, its name and its value.
type propertyReport struct {
	XMLName  xml.Name `xml:"multistatus"`
	Response struct {
		Propstat []struct {
			Prop struct {
				Properties []struct {
					XMLName xml.Name
					Value   string `xml:",chardata"`
				} `xml:",any"`
			} `xml:"prop"`
		} `xml:"propstat"`
	} `xml:"response"`
}
//
//
//
//
type SvnRepository struct {
	Base			string		`json:"base"`
	Root			string		`json:"path"`
	UUID			string		`json:"uuid"`
	Revisions		int			`json:"revisions"` 
	MinDateTime		time.Time   `json:"minDateTime"` 
	MaxDateTime		time.Time   `json:"maxDateTime"` 
}

type SvnInfo struct {
	Version		string   
	Path		string   
	Name		string  
	Type		string    
	ModifiedAt	time.Time   
	Size		int64
	Items		[]SvnInfo   
}

type SvnStatus struct {
	Status			string	`json:"status"`
	Response		string	`json:"response"`
	UserName		string	`json:"userName"`
	Revisions		string	`json:"revisions"`
	CreatedAt    	string	`json:"createdAt"`
	RepositoryID    string	`json:"repositoryID"`
	// the path of the url asked from the root of the repository, e.g.
	// subversion for .../repos/asf/subversion; empty at the root
	RelativePath	string	`json:"relativePath"`
}

//
// internal for reading webdav properties
//
type props struct {
	Status      string   	`xml:"DAV: status"`
	Name        string   	`xml:"DAV: prop>displayname,omitempty"`
	RType       xml.Name 	`xml:"DAV: prop>resourcetype>collection,omitempty"`
	Size        string   	`xml:"DAV: prop>getcontentlength,omitempty"`
	CType 		string   	`xml:"DAV: prop>getcontenttype,omitempty"`
	ETag        string   	`xml:"DAV: prop>getetag,omitempty"`
    Version		string		`xml:"DAV: prop>version-name,omitempty"`
	Modified    string   	`xml:"DAV: prop>getlastmodified,omitempty"`
}

type propstat struct {
	Href  string  `xml:"DAV: href"`
	Props []props `xml:"DAV: propstat"`
}

func getProps(r *propstat, status string) *props {
	for _, prop := range r.Props {
		if strings.Contains(prop.Status, status) {
			return &prop
		}
	}
	return nil
}