package client

// bitbucket rest api
// https://developer.atlassian.com/server/bitbucket/how-tos/example-basic-authentication/
// https://docs.atlassian.com/bitbucket-server/rest/5.0.1/bitbucket-rest.html
//
// autogenerate json-to-go .. https://mholt.github.io/json-to-go/

type BitbucketServerInfo struct {
	Status          string `json:"status"`
	ID              string `xml:"id" json:"id"`
	Name            string `xml:"name" json:"name"`
	Type            string `xml:"typeId" json:"typeId"`
	Version         string `xml:"version" json:"version"`
	BuildNumber     int    `xml:"buildNumber" json:"buildNumber"`
	ApplinksVersion string `xml:"applinksVersion" json:"applinksVersion"`
	Url             string `xml:"url" json:"url"`
}
type BitbucketProject struct {
	Key          string                `json:"key"`
	ID           int                   `json:"id"`
	Name         string                `json:"name"`
	Public       bool                  `json:"public"`
	Type         string                `json:"type"`
	Description  string                `json:"description,omitempty"`
	Repositories []BitbucketRepository `json:"repositories"`
}
type ResponseBitbucketProject struct {
	Size          int                `json:"size"`
	Limit         int                `json:"limit"`
	Islastpage    bool               `json:"isLastPage"`
	Values        []BitbucketProject `json:"values"`
	Start         int                `json:"start"`
	Nextpagestart int                `json:"nextPageStart"`
}
type BitbucketRepository struct {
	Slug          string            `json:"slug"`
	ID            int               `json:"id"`
	Name          string            `json:"name"`
	Hierarchyid   string            `json:"hierarchyId"`
	Scmid         string            `json:"scmId"`
	State         string            `json:"state"`
	Statusmessage string            `json:"statusMessage"`
	Forkable      bool              `json:"forkable"`
	Public        bool              `json:"public"`
	Branches      []BitbucketBranch `json:"branches"`
	Tags          []BitbucketTag    `json:"tags"`
	Commits       []BitbucketCommit `json:"commits"`
}
type ResponseBitbucketRepositories struct {
	Size          int                   `json:"size"`
	Limit         int                   `json:"limit"`
	Islastpage    bool                  `json:"isLastPage"`
	Values        []BitbucketRepository `json:"values"`
	Start         int                   `json:"start"`
	Nextpagestart int                   `json:"nextPageStart"`
}

type BitbucketBranch struct {
	ID              string            `json:"id"`
	Displayid       string            `json:"displayId"`
	Type            string            `json:"type"`
	Latestcommit    string            `json:"latestCommit"`
	Latestchangeset string            `json:"latestChangeset"`
	Isdefault       bool              `json:"isDefault"`
	Commits         []BitbucketCommit `json:"commits"`
}
type ResponseBitbucketBranch struct {
	Size          int               `json:"size"`
	Limit         int               `json:"limit"`
	Islastpage    bool              `json:"isLastPage"`
	Values        []BitbucketBranch `json:"values"`
	Start         int               `json:"start"`
	Nextpagestart int               `json:"nextPageStart"`
}
type BitbucketTag struct {
	ID              string `json:"id"`
	Displayid       string `json:"displayId"`
	Type            string `json:"type"`
	Latestcommit    string `json:"latestCommit"`
	Latestchangeset string `json:"latestChangeset"`
	Hash            string `json:"hash"`
}
type ResponseBitbucketTag struct {
	Size          int            `json:"size"`
	Limit         int            `json:"limit"`
	Islastpage    bool           `json:"isLastPage"`
	Values        []BitbucketTag `json:"values"`
	Start         int            `json:"start"`
	Nextpagestart int            `json:"nextPageStart"`
}
type BitbucketCommit struct {
	Column  int
	Changes []BitbucketChange
	//
	Action             string
	Branch             string
	ID                 string                      `json:"id"`
	Displayid          string                      `json:"displayId"`
	Authortimestamp    int64                       `json:"authorTimestamp"`
	Author             BitbucketUser               `json:"author,omitempty"`
	Committertimestamp int64                       `json:"committerTimestamp"`
	Committer          BitbucketUser               `json:"committer,omitempty"`
	Message            string                      `json:"message"`
	Parents            []BitbucketCommitIdentifier `json:"parents"`
	Childs             []BitbucketCommitIdentifier `json:"childs"`
	Properties         struct {
		JiraKey []string `json:"jira-key"`
	} `json:"properties,omitempty"`
}
type BitbucketCommitIdentifier struct {
	ID     string `json:"id"`
	Row    int
	Column int
	// Displayid string `json:"displayId"`
}

type ResponseBitbucketCommit struct {
	Values        []BitbucketCommit `json:"values"`
	Size          int               `json:"size"`
	Islastpage    bool              `json:"isLastPage"`
	Start         int               `json:"start"`
	Limit         int               `json:"limit"`
	Nextpagestart int               `json:"nextPageStart"`
}
type BitbucketUser struct {
	Name         string `json:"name"`
	Emailaddress string `json:"emailAddress"`
	ID           int    `json:"id"`
	Displayname  string `json:"displayName"`
	Active       bool   `json:"active"`
	Slug         string `json:"slug"`
	Type         string `json:"type"`
}
type BitbucketChange struct {
	//Contentid     string `json:"contentId"`
	//Fromcontentid string `json:"fromContentId"`
	Path struct {
		//Components []string `json:"components"`
		//Parent     string   `json:"parent"`
		//Name       string   `json:"name"`
		//Extension  string   `json:"extension"`
		Tostring string `json:"toString"`
	} `json:"path"`
	//Executable       bool   `json:"executable"`
	//Percentunchanged int    `json:"percentUnchanged"`
	Type     string `json:"type"`
	Nodetype string `json:"nodeType"`
	//Srcexecutable    bool   `json:"srcExecutable"`
	Properties struct {
		Gitchangetype string `json:"gitChangeType"`
	} `json:"properties"`
}

type ResponseBitbucketChange struct {
	Values        []BitbucketChange `json:"values"`
	Size          int               `json:"size"`
	Islastpage    bool              `json:"isLastPage"`
	Start         int               `json:"start"`
	Limit         int               `json:"limit"`
	Nextpagestart int               `json:"nextPageStart"`
}
