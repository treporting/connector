package client

import (
	"time"
)

//
// bitbucket rest api
// https://docs.github.com
//

type GithubStorage struct {
	Company			string	`json:"company,omitempty"`
	Type			string	`json:"type,omitempty"`
	Version			string	`json:"version,omitempty"`
	BaseUrl			string	`json:"baseUrl,omitempty"`
	RootUrl			string	`json:"rootUrl,omitempty"`
	Organizations	[]GithubOrganization	`json:"organizations,omitempty"`
}	
type GithubServerInfo struct {
	Status			string	`json:"status,omitempty"`
	ID         		string	`xml:"id" json:"id,omitempty"`
	Name        	string	`xml:"name" json:"name,omitempty"`
	Type			string	`xml:"typeId" json:"typeId,omitempty"`
	// the version of a GitHub Enterprise Server, empty for github.com
	Version			string	`xml:"version" json:"version,omitempty"`
	// the version of the REST API the server answered with
	RestAPI			string	`json:"restApi,omitempty"`
	BuildNumber		int		`xml:"buildNumber" json:"buildNumber,omitempty"`
	ApplinksVersion	string	`xml:"applinksVersion" json:"applinksVersion,omitempty"`
	Url				string	`xml:"url" json:"url,omitempty"`
}	

type GithubOrganization struct {
	Login    		string `json:"login,omitempty"`
	ID     			int    `json:"id,omitempty"`
	Name   			string `json:"name,omitempty"`
	Company 		string `json:"company,omitempty"`
	Description 	string `json:"description,omitempty"`
	Projects		[]GithubProject	`json:"projects,omitempty"`
	Repositories	[]GithubRepository	`json:"repositories,omitempty"`
}
type GithubProject struct {
	ID     			int    `json:"id,omitempty"`
	Name   			string `json:"name,omitempty"`
	Description 	string `json:"description,omitempty"`
}
type GithubUser struct {
	Login    		string `json:"login,omitempty"`
	ID     			int    `json:"id,omitempty"`
	Name   			string `json:"name,omitempty"`
	Email   		string `json:"email,omitempty"`
	Type 			string `json:"type,omitempty"`
	Date 			time.Time `json:"date,omitempty"`
}
type GithubRepository struct {
	ID            	int    `json:"id,omitempty"`
	Name          	string `json:"name,omitempty"`
	Description 	string `json:"description,omitempty"`
	Owner			GithubUser `json:"owner,omitempty"`
	Visibility 		string `json:"visibility,omitempty"`
	Archived	    bool   `json:"archived,omitempty"`
	Disabled	    bool   `json:"disabled,omitempty"`
	Branches     	[]GithubBranch `json:"branches,omitempty"`
	Tags     		[]GithubTag `json:"tags,omitempty"`
}
type GithubBranch struct {
	Name            string `json:"name,omitempty"`
	Commit     		GithubCommit `json:"commit,omitempty"`
	Commits     	[]GithubCommit `json:"commits,omitempty"`
}
type GithubTag struct {
	Name            string `json:"name,omitempty"`
	Commit     		GithubCommit `json:"commit,omitempty"`
}
type GithubCommit struct {
	Sha				string	`json:"sha,omitempty"`
	Url				string	`json:"url,omitempty"`
	Commit			GithubCommitRecord	`json:"commit,omitempty"`
	Parents     	[]GithubCommit `json:"parents"`
	Files     		[]GithubFileRecord `json:"files"`
}
type GithubFileRecord struct {
	Sha				string	`json:"sha,omitempty"`
	Filename		string	`json:"filename,omitempty"`
	Status			string	`json:"status,omitempty"`
	Additions		int		`json:"additions,omitempty"`
	Deletions		int		`json:"deletions,omitempty"`
	Changes			int		`json:"changes,omitempty"`
}
type GithubCommitRecord struct {
	Author			GithubUser	`json:"author,omitempty"`
	Committer		GithubUser	`json:"committer,omitempty"`
	Message			string	`json:"message,omitempty"`
	Tree			GithubTree	`json:"tree,omitempty"`
}
type GithubShaRecord struct {
	Sha				string	`json:"sha,omitempty"`
	Url				string	`json:"url,omitempty"`
}
type GithubTree struct {
	Sha				string	`json:"sha,omitempty"`
	Url				string	`json:"url,omitempty"`
	Tree			[]GithubTreeRecord	`json:"tree,omitempty"`
	Truncated		bool	`json:"truncated"`
}
type GithubTreeRecord struct {
	Path			string	`json:"path,omitempty"`
	Mode			string	`json:"mode,omitempty"`
	Type			string	`json:"type,omitempty"`
	Sha				string	`json:"sha,omitempty"`
	Url				string	`json:"url,omitempty"`
}
type GithubBlob struct {
	Content			string	`json:"content,omitempty"`
	Encoding		string	`json:"encoding,omitempty"`
	Url				string	`json:"url,omitempty"`
	Sha				string	`json:"sha,omitempty"`
	Size			int	`json:"size,omitempty"`
}


type CommitDiffReport struct {
	URL          string `json:"url"`
	HTMLURL      string `json:"html_url"`
	PermalinkURL string `json:"permalink_url"`
	DiffURL      string `json:"diff_url"`
	PatchURL     string `json:"patch_url"`
	BaseCommit   struct {
		Sha    string `json:"sha"`
		NodeID string `json:"node_id"`
		Commit struct {
			Author struct {
				Name  string    `json:"name"`
				Email string    `json:"email"`
				Date  time.Time `json:"date"`
			} `json:"author"`
			Committer struct {
				Name  string    `json:"name"`
				Email string    `json:"email"`
				Date  time.Time `json:"date"`
			} `json:"committer"`
			Message string `json:"message"`
			Tree    struct {
				Sha string `json:"sha"`
				URL string `json:"url"`
			} `json:"tree"`
			URL          string `json:"url"`
			CommentCount int    `json:"comment_count"`
			Verification struct {
				Verified  bool   `json:"verified"`
				Reason    string `json:"reason"`
				Signature any    `json:"signature"`
				Payload   any    `json:"payload"`
			} `json:"verification"`
		} `json:"commit"`
		URL         string `json:"url"`
		HTMLURL     string `json:"html_url"`
		CommentsURL string `json:"comments_url"`
		Author      struct {
			Login             string `json:"login"`
			ID                int    `json:"id"`
			NodeID            string `json:"node_id"`
			AvatarURL         string `json:"avatar_url"`
			GravatarID        string `json:"gravatar_id"`
			URL               string `json:"url"`
			HTMLURL           string `json:"html_url"`
			FollowersURL      string `json:"followers_url"`
			FollowingURL      string `json:"following_url"`
			GistsURL          string `json:"gists_url"`
			StarredURL        string `json:"starred_url"`
			SubscriptionsURL  string `json:"subscriptions_url"`
			OrganizationsURL  string `json:"organizations_url"`
			ReposURL          string `json:"repos_url"`
			EventsURL         string `json:"events_url"`
			ReceivedEventsURL string `json:"received_events_url"`
			Type              string `json:"type"`
			SiteAdmin         bool   `json:"site_admin"`
		} `json:"author"`
		Committer struct {
			Login             string `json:"login"`
			ID                int    `json:"id"`
			NodeID            string `json:"node_id"`
			AvatarURL         string `json:"avatar_url"`
			GravatarID        string `json:"gravatar_id"`
			URL               string `json:"url"`
			HTMLURL           string `json:"html_url"`
			FollowersURL      string `json:"followers_url"`
			FollowingURL      string `json:"following_url"`
			GistsURL          string `json:"gists_url"`
			StarredURL        string `json:"starred_url"`
			SubscriptionsURL  string `json:"subscriptions_url"`
			OrganizationsURL  string `json:"organizations_url"`
			ReposURL          string `json:"repos_url"`
			EventsURL         string `json:"events_url"`
			ReceivedEventsURL string `json:"received_events_url"`
			Type              string `json:"type"`
			SiteAdmin         bool   `json:"site_admin"`
		} `json:"committer"`
		Parents []struct {
			Sha     string `json:"sha"`
			URL     string `json:"url"`
			HTMLURL string `json:"html_url"`
		} `json:"parents"`
	} `json:"base_commit"`
	MergeBaseCommit struct {
		Sha    string `json:"sha"`
		NodeID string `json:"node_id"`
		Commit struct {
			Author struct {
				Name  string    `json:"name"`
				Email string    `json:"email"`
				Date  time.Time `json:"date"`
			} `json:"author"`
			Committer struct {
				Name  string    `json:"name"`
				Email string    `json:"email"`
				Date  time.Time `json:"date"`
			} `json:"committer"`
			Message string `json:"message"`
			Tree    struct {
				Sha string `json:"sha"`
				URL string `json:"url"`
			} `json:"tree"`
			URL          string `json:"url"`
			CommentCount int    `json:"comment_count"`
			Verification struct {
				Verified  bool   `json:"verified"`
				Reason    string `json:"reason"`
				Signature any    `json:"signature"`
				Payload   any    `json:"payload"`
			} `json:"verification"`
		} `json:"commit"`
		URL         string `json:"url"`
		HTMLURL     string `json:"html_url"`
		CommentsURL string `json:"comments_url"`
		Author      struct {
			Login             string `json:"login"`
			ID                int    `json:"id"`
			NodeID            string `json:"node_id"`
			AvatarURL         string `json:"avatar_url"`
			GravatarID        string `json:"gravatar_id"`
			URL               string `json:"url"`
			HTMLURL           string `json:"html_url"`
			FollowersURL      string `json:"followers_url"`
			FollowingURL      string `json:"following_url"`
			GistsURL          string `json:"gists_url"`
			StarredURL        string `json:"starred_url"`
			SubscriptionsURL  string `json:"subscriptions_url"`
			OrganizationsURL  string `json:"organizations_url"`
			ReposURL          string `json:"repos_url"`
			EventsURL         string `json:"events_url"`
			ReceivedEventsURL string `json:"received_events_url"`
			Type              string `json:"type"`
			SiteAdmin         bool   `json:"site_admin"`
		} `json:"author"`
		Committer struct {
			Login             string `json:"login"`
			ID                int    `json:"id"`
			NodeID            string `json:"node_id"`
			AvatarURL         string `json:"avatar_url"`
			GravatarID        string `json:"gravatar_id"`
			URL               string `json:"url"`
			HTMLURL           string `json:"html_url"`
			FollowersURL      string `json:"followers_url"`
			FollowingURL      string `json:"following_url"`
			GistsURL          string `json:"gists_url"`
			StarredURL        string `json:"starred_url"`
			SubscriptionsURL  string `json:"subscriptions_url"`
			OrganizationsURL  string `json:"organizations_url"`
			ReposURL          string `json:"repos_url"`
			EventsURL         string `json:"events_url"`
			ReceivedEventsURL string `json:"received_events_url"`
			Type              string `json:"type"`
			SiteAdmin         bool   `json:"site_admin"`
		} `json:"committer"`
		Parents []struct {
			Sha     string `json:"sha"`
			URL     string `json:"url"`
			HTMLURL string `json:"html_url"`
		} `json:"parents"`
	} `json:"merge_base_commit"`
	Status       string `json:"status"`
	AheadBy      int    `json:"ahead_by"`
	BehindBy     int    `json:"behind_by"`
	TotalCommits int    `json:"total_commits"`
	Commits      []struct {
		Sha    string `json:"sha"`
		NodeID string `json:"node_id"`
		Commit struct {
			Author struct {
				Name  string    `json:"name"`
				Email string    `json:"email"`
				Date  time.Time `json:"date"`
			} `json:"author"`
			Committer struct {
				Name  string    `json:"name"`
				Email string    `json:"email"`
				Date  time.Time `json:"date"`
			} `json:"committer"`
			Message string `json:"message"`
			Tree    struct {
				Sha string `json:"sha"`
				URL string `json:"url"`
			} `json:"tree"`
			URL          string `json:"url"`
			CommentCount int    `json:"comment_count"`
			Verification struct {
				Verified  bool   `json:"verified"`
				Reason    string `json:"reason"`
				Signature any    `json:"signature"`
				Payload   any    `json:"payload"`
			} `json:"verification"`
		} `json:"commit"`
		URL         string `json:"url"`
		HTMLURL     string `json:"html_url"`
		CommentsURL string `json:"comments_url"`
		Author      struct {
			Login             string `json:"login"`
			ID                int    `json:"id"`
			NodeID            string `json:"node_id"`
			AvatarURL         string `json:"avatar_url"`
			GravatarID        string `json:"gravatar_id"`
			URL               string `json:"url"`
			HTMLURL           string `json:"html_url"`
			FollowersURL      string `json:"followers_url"`
			FollowingURL      string `json:"following_url"`
			GistsURL          string `json:"gists_url"`
			StarredURL        string `json:"starred_url"`
			SubscriptionsURL  string `json:"subscriptions_url"`
			OrganizationsURL  string `json:"organizations_url"`
			ReposURL          string `json:"repos_url"`
			EventsURL         string `json:"events_url"`
			ReceivedEventsURL string `json:"received_events_url"`
			Type              string `json:"type"`
			SiteAdmin         bool   `json:"site_admin"`
		} `json:"author"`
		Committer struct {
			Login             string `json:"login"`
			ID                int    `json:"id"`
			NodeID            string `json:"node_id"`
			AvatarURL         string `json:"avatar_url"`
			GravatarID        string `json:"gravatar_id"`
			URL               string `json:"url"`
			HTMLURL           string `json:"html_url"`
			FollowersURL      string `json:"followers_url"`
			FollowingURL      string `json:"following_url"`
			GistsURL          string `json:"gists_url"`
			StarredURL        string `json:"starred_url"`
			SubscriptionsURL  string `json:"subscriptions_url"`
			OrganizationsURL  string `json:"organizations_url"`
			ReposURL          string `json:"repos_url"`
			EventsURL         string `json:"events_url"`
			ReceivedEventsURL string `json:"received_events_url"`
			Type              string `json:"type"`
			SiteAdmin         bool   `json:"site_admin"`
		} `json:"committer"`
		Parents []struct {
			Sha     string `json:"sha"`
			URL     string `json:"url"`
			HTMLURL string `json:"html_url"`
		} `json:"parents"`
	} `json:"commits"`
	Files []struct {
		Sha         string `json:"sha"`
		Filename    string `json:"filename"`
		Status      string `json:"status"`
		Additions   int    `json:"additions"`
		Deletions   int    `json:"deletions"`
		Changes     int    `json:"changes"`
		BlobURL     string `json:"blob_url"`
		RawURL      string `json:"raw_url"`
		ContentsURL string `json:"contents_url"`
		Patch       string `json:"patch,omitempty"`
	} `json:"files"`
}

// Versions is the versions of the server and of its REST API as a log names
// them (SR_19): server=x.y.z, rest-api=yyyy-mm-dd, the server empty where
// the system has none, as github.com.
//
// @implements SR_19@1.1.1
func (i GithubServerInfo) Versions() string {
	return "server=" + i.Version + ", rest-api=" + i.RestAPI
}

