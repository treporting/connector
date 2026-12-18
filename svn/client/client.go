//
// Package provides methodas to access a SVN-server via webdav-protocol.
//
//
// Basic authentication is used.
//
//
package client

import (
	//"bytes"
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"fmt"
	pathpkg "path"
	"strconv"
	"crypto/tls"
	"sync"
	
	//"github.com/vadimi/go-http-ntlm"
)

// Client defines our structure
type SvnClient struct {
	verbose		bool
	root    	string
	headers 	http.Header
	httpClient	*http.Client
	auth    	Authenticator
	// domain is the Windows domain of the user, for NTLM; empty, none
	domain		string
	// guards auth, which the first 401 of a request replaces
	authMutex	sync.Mutex
}

// Authenticator stub
type Authenticator interface {
	Type() string
	User() string
	Pass() string
	// Authorize puts the login into the request's own headers
	Authorize(*http.Request)
}

// NoAuth structure holds our credentials
type NoAuth struct {
	user string
	pw   string
}

// Type identifies the authenticator
func (n *NoAuth) Type() string {
	return "NoAuth"
}

// User returns the current user
func (n *NoAuth) User() string {
	return n.user
}

// Pass returns the current password
func (n *NoAuth) Pass() string {
	return n.pw
}

// Authorize the current request
func (n *NoAuth) Authorize(*http.Request) {
}

// authenticator is the login the next request uses.
func (svnClient *SvnClient) authenticator() Authenticator {
	svnClient.authMutex.Lock()
	defer svnClient.authMutex.Unlock()
	return svnClient.auth
}

// useAuthenticator makes the login the server asked for the one every
// request uses from now on.
func (svnClient *SvnClient) useAuthenticator(auth Authenticator) {
	svnClient.authMutex.Lock()
	defer svnClient.authMutex.Unlock()
	svnClient.auth = auth
}


// creates a new instance of client
// @implements SR_24@1.1.1, SR_25@1.1.1
func NewSvnClient(verbose bool, uri, domain, user, pw string, proxy string, insecureSkipVerify bool) *SvnClient {
	if verbose {
		fmt.Println(". SvnClient v1.4")
	}
	
	// NTLM 
	// https://github.com/vadimi/go-http-ntlm
	//return &Client{verbose, FixSlash(uri), make(http.Header), &http.Client{
    //    Transport: &httpntlm.NtlmTransport{
    //        Domain:   domain,
    //        User:     user,
    //        Password: pw,
    //        // Configure RoundTripper if necessary, otherwise DefaultTransport is used
    //        RoundTripper: &http.Transport{
    //            // provide tls config
    //            TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
    //            // other properties RoundTripper, see http.DefaultTransport
    //        },
    //    },
    //}, &NoAuth{user, pw}}
	
	var httpClient *http.Client
	
	if proxy == "" {
		httpClient = &http.Client{
			Transport: &http.Transport {
				//nolint:gosec // G402: off by default; the operator turns it on for a server with its own certificate
				TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
			},
		}
	} else {
		proxyUrl, _ := url.Parse(proxy)
		httpClient = &http.Client{
			Transport: &http.Transport {
				//nolint:gosec // G402: off by default; the operator turns it on for a server with its own certificate
				TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
				Proxy: http.ProxyURL(proxyUrl),
			},
		}
	}
	
	return &SvnClient{
		verbose:	verbose,
		root:    	FixSlash(uri),
		headers: 	make(http.Header),
		httpClient:	httpClient,
		auth:    	&NoAuth{user, pw},
		domain:		domain,
	}
}

// SetHeader lets us set arbitrary headers for a given client
func (svnClient *SvnClient) SetHeader(key, value string) {
	svnClient.headers.Add(key, value)
}

// SetTimeout exposes the ability to set a time limit for requests
func (svnClient *SvnClient) SetTimeout(timeout time.Duration) {
	svnClient.httpClient.Timeout = timeout
}

// SetTransport exposes the ability to define custom transports
func (svnClient *SvnClient) SetTransport(transport http.RoundTripper) {
	svnClient.httpClient.Transport = transport
}

func newPathError(op string, path string, statusCode int) error {
	return &os.PathError{
		Op:   op,
		Path: path,
		Err:  fmt.Errorf("%d", statusCode),
	}
}

func newPathErrorErr(op string, path string, err error) error {
	return &os.PathError{
		Op:   op,
		Path: path,
		Err:  err,
	}
}

// GetInfo reads the content of a remote item
// @implements SR_23@1.1.1
func (svnClient *SvnClient) GetInfo(path string) (SvnInfo, error) {
	if svnClient.verbose {
		fmt.Println("client.GetInfo")
	}
	
	var info SvnInfo
	skipSelf := true
	path = FixSlashes(path)
	parse := func(resp interface{}) error {
		r := resp.(*propstat)

		// properties are parsed at utilities.parseXML one after another
		// the first property is the root as requested
		if skipSelf {
			skipSelf = false
			if p := getProps(r, "200"); p != nil && p.RType.Local == "collection" {
			
				if ps, err := url.QueryUnescape(r.Href); err == nil {
					info.Name = pathpkg.Base(ps)
				} else {
					info.Name = p.Name
				}
				
				info.Path = path 
				info.Version = p.Version
				info.Type = p.RType.Local
				info.ModifiedAt = parseModified(&p.Modified)
			
				r.Props = nil
				return nil
			}
			return newPathError("ReadDir", path, 405)
		}
		
		// this are childs of the root
		if p := getProps(r, "200"); p != nil {
			var i SvnInfo
			
			if ps, err := url.QueryUnescape(r.Href); err == nil {
				i.Name = pathpkg.Base(ps)
			} else {
				i.Name = p.Name
			}
			
			i.Path = path 
			i.Version = p.Version
			i.Type = p.RType.Local
			i.ModifiedAt = parseModified(&p.Modified)

			if p.RType.Local == "collection" {
				i.Size = 0
			} else {
				i.Type = "File"
				i.Size = parseInt64(&p.Size)
			}

			info.Items = append(info.Items, i)
		}

		r.Props = nil
		return nil
	}

	err := svnClient.propfind(path, false,
		`<d:propfind xmlns:d='DAV:'>
			<d:prop>
				<d:displayname/>
				<d:resourcetype/>
				<d:getcontentlength/>
				<d:getcontenttype/>
				<d:getetag/>
				<d:version-name/>
				<d:getlastmodified/>
			</d:prop>
		</d:propfind>`,
		&propstat{},
		parse)

	if err != nil {
		if _, ok := err.(*os.PathError); !ok {
			err = newPathErrorErr("ReadDir", path, err)
		}
	}
	return info, err
}

// GetStatus returns some information similar to Stat like svn.Info: of the
// path its revision, its date and its author, and its path from the root of
// the repository.
//
//	The revision, version-name, is the one that last changed the path, not
//	the newest of the repository: they are the same at the root only. A copy,
//	such as a tag, answers the revision of what it was copied from, from
//	before the copy was made; GetYoungestRevision is the newest.
//
// @implements SR_23@1.1.1, SR_29@1.1.1
func (svnClient *SvnClient) GetStatus(path string) (SvnStatus, error) {
	if svnClient.verbose {
		fmt.Println("client.GetStatus")
	}
	
	var responseString string
	requestCommand := `<?xml version="1.0" encoding="utf-8" ?>
   <D:propfind xmlns:D="DAV:">
	 <D:prop xmlns:lp1="DAV:" xmlns:lp3="http://subversion.tigris.org/xmlns/dav/">
		  <lp1:resourcetype/>
		  <lp1:getetag/>
		  <lp1:version-name/>
          <lp1:creationdate/>
          <lp1:creator-displayname/>
          <lp3:baseline-relative-path/>
          <lp3:repository-uuid/>
     </D:prop>
   </D:propfind>`
		   
	var status SvnStatus	   
	responseString, err := svnClient.command("PROPFIND", path, requestCommand, "0")
	if err != nil {
		err = newPathErrorErr("Info", path, err)
	} else {
			
		b := strings.NewReader(responseString)
		decoder := xml.NewDecoder(b) 
		var startElement string
		
		for { 
			token, err := decoder.Token() 
			if err != nil { 
				break 
			}
			switch t := token.(type) { 
			case xml.StartElement: 
				startElement = t.Name.Local
				
			case xml.CharData: 
				if startElement == "version-name" {
					s := string(xml.CharData(t))
					s = strings.TrimSpace(s)
					if s != "" {
						status.Revisions = s
					}				
				}
				if startElement == "baseline-relative-path" {
					s := string(xml.CharData(t))
					s = strings.TrimSpace(s)
					if s != "" {
						status.RelativePath = s
					}
				}
				if startElement == "repository-uuid" {
					s := string(xml.CharData(t))
					s = strings.TrimSpace(s)
					if s != "" {
						status.RepositoryID = s
					}		
				}
				if startElement == "creationdate" {
					s := string(xml.CharData(t))
					s = strings.TrimSpace(s)
					if s != "" {
						status.CreatedAt = s
					}		
				}
				if startElement == "creator-displayname" {
					s := string(xml.CharData(t))
					s = strings.TrimSpace(s)
					if s != "" {
						status.UserName = s
					}		
				}
				if startElement == "status" {
					s := string(xml.CharData(t))
					s = strings.TrimSpace(s)
					if s != "" {
						status.Response = s
					}		
				}
			}
		}
	}
	
	if strings.Contains(status.Response, "OK") {
		status.Status = "ok"
	} else {
		status.Status = "connection error"
	}
	
	return status, err
}

// GetLog returns the information similar to "svn log remote-repository"
// using wireshark-capture
// <S:get-locks-report xmlns:S="svn:" depth="infinity"></S:get-locks-report>
//
//	Every revision of the repository in the span, whatever path is asked:
//	the report names no path. GetRevisions is the revisions of a path.
func (svnClient *SvnClient) GetLogs(path string, revisionStart string, revisionEnd string) (*SvnLogReport, error) {
	return svnClient.logReport(path, revisionStart, revisionEnd, false, 0)
}

// GetRevisions is the revisions that changed the folder or file at path,
// from revisionStart down to revisionEnd, the newest first, and at most limit
// of them; a limit of 0 bounds nothing. Each names its number, its author,
// its date and the paths it changed.
//
//	The report names the path asked, empty: the url it is sent to. Without
//	it, as GetLogs asks, the server answers every revision of the
//	repository - 15,686 changed paths for /subversion/branches on
//	svn.apache.org. A span of numbers does not bound them either: a folder
//	changes in few revisions, and the newest hundred numbers there held 4
//	that changed /subversion/branches. The limit does. A span given oldest
//	first is turned, so that the newest come first and the limit keeps them.
//
// @implements SR_20@2.1.1
func (svnClient *SvnClient) GetRevisions(path string, revisionStart string, revisionEnd string, limit int) (*SvnLogReport, error) {

	start, err := strconv.Atoi(revisionStart)
	if err != nil {
		return new(SvnLogReport), newPathErrorErr("REPORT", path, err)
	}
	end, err := strconv.Atoi(revisionEnd)
	if err != nil {
		return new(SvnLogReport), newPathErrorErr("REPORT", path, err)
	}
	if start < end {
		revisionStart, revisionEnd = revisionEnd, revisionStart
	}
	return svnClient.logReport(path, revisionStart, revisionEnd, true, limit)
}

// logReport asks the log report of the span, of the path asked where
// itsPath, at most limit revisions where limit is more than 0.
func (svnClient *SvnClient) logReport(path string, revisionStart string, revisionEnd string, itsPath bool, limit int) (*SvnLogReport, error) {
		
	if svnClient.verbose {
		fmt.Println("client.GetLogs .. revisionStart = " + revisionStart + ", revisionEnd = " + revisionEnd)
	}
	
	var responseString string
	bounds := ""
	if limit > 0 {
		bounds = `
    <S:limit>` + strconv.Itoa(limit) + `</S:limit>`
	}
	paths := ""
	if itsPath {
		paths = `
    <S:path></S:path>`
	}
	requestCommand := `<S:log-report xmlns:S="svn:">
    <S:start-revision>` + revisionStart + `</S:start-revision>
    <S:end-revision>` + revisionEnd + `</S:end-revision>` + bounds + `
    <S:discover-changed-paths/>` + paths + `
  </S:log-report>`
		   
	log := new(SvnLogReport)   
	responseString, err := svnClient.command("REPORT", path, requestCommand, "0")
	
	// write data to file
	
	if err != nil {
		err = newPathErrorErr("REPORT", path, err)
	} else {
	
		b := []byte(responseString)
		//	an error of the answer or of the end revision is the error of
		//	the call - both were printed and the call went on until
		//	2026-12-11
		if err := xml.Unmarshal(b, log); err != nil {
			return log, newPathErrorErr("REPORT", path, err)
		}
		i, err := strconv.Atoi(revisionEnd)
		if err != nil {
			return log, newPathErrorErr("REPORT", path, err)
		}
		log.Repository.Base = svnClient.root
		log.Repository.Root = path
		log.Repository.Revisions = i
		//	no revision, no span: an empty log panicked on Items[0]
		if len(log.Items) > 0 {
			log.Repository.MinDateTime = log.Items[0].CreatedAt
			log.Repository.MaxDateTime = log.Items[len(log.Items)-1].CreatedAt
		}
    }
	
	return log, err
}

// GetList returns the information similar to "svn list -v -R remote-repository"
// using wireshark capture
// <S:list-report xmlns:S="svn:"><S:path></S:path><S:revision>7</S:revision><S:depth>infinity</S:depth><S:prop>DAV:resourcetype</S:prop><S:prop>DAV:getcontentlength</S:prop><S:prop>DAV:version-name</S:prop><S:prop>DAV:creationdate</S:prop><S:prop>DAV:creator-displayname</S:prop></S:list-report>
//
func (svnClient *SvnClient) GetList(path string, revision string) (*SvnListReport, error) {
	return svnClient.GetListOfDepth(path, revision, "infinity")
}

// GetListOfDepth lists a folder at a revision to the depth asked: empty for
// the folder alone, immediates for it and what it holds, infinity for all
// below it. Each item names its path from the root of the repository.
//
// @implements SR_18@1.1.1
func (svnClient *SvnClient) GetListOfDepth(path string, revision string, depth string) (*SvnListReport, error) {

	if svnClient.verbose {
		fmt.Println("client.GetList .. path = " + path)
	}
	
	var responseString string
	var requestCommand string
	var err error
	
	// get locks
	//responseString = "empty response"
	//requestCommand = `<S:get-locks-report xmlns:S="svn:" depth="infinity"></S:get-locks-report>`
	   
	requestCommand = `<S:list-report xmlns:S="svn:">
	<S:path></S:path>
	<S:revision>` + revision + `</S:revision>
	<S:depth>` + depth + `</S:depth>
	<S:prop>DAV:resourcetype</S:prop>
	<S:prop>DAV:getcontentlength</S:prop>
	<S:prop>DAV:version-name</S:prop>
	<S:prop>DAV:creationdate</S:prop>
	<S:prop>DAV:creator-displayname</S:prop>
	</S:list-report>`
	   
	list := new(SvnListReport)    
	responseString, err = svnClient.command("REPORT", path, requestCommand, "0")
	
	if err != nil {
		err = newPathErrorErr("REPORT", path, err)
	} else {
	
		//fmt.Println(responseString)
	
		b := []byte(responseString)
		if err := xml.Unmarshal(b, list); err != nil {
			return list, newPathErrorErr("REPORT", path, err)
		}
		list.Repository.Base = svnClient.root
		list.Repository.Root = path
		//	an empty folder lists nothing, and panicked on Items[0]
		if len(list.Items) > 0 {
			list.Repository.MinDateTime = list.Items[0].CreatedAt
			list.Repository.MaxDateTime = list.Items[len(list.Items)-1].CreatedAt
		}
    }
	
	return list, err
}

// GetProperties is every property of a file or folder at a revision, its
// name and its value, as the system holds them: the properties of the user
// as they are named, SVN's own with "svn:", e.g. svn:externals
//
//	A PROPFIND with allprop on !svn/rvr/<revision>/<path>. The properties of
//	WebDAV itself - getlastmodified and the like - are no properties of the
//	file in SVN and are left out. It asked ten names fixed in code until
//	2026-12-12, and read no other.
//
// @implements SR_22@1.1.1
func (svnClient *SvnClient) GetProperties(path string, revision string) (map[string]string, error) {
	if svnClient.verbose {
		fmt.Println("client.GetProperties")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = "/!svn/rvr/" + revision + path
	answer, err := svnClient.command("PROPFIND", path,
		`<?xml version="1.0" encoding="utf-8"?><propfind xmlns="DAV:"><allprop/></propfind>`, "0")
	if err != nil {
		return nil, newPathErrorErr("PROPFIND", path, err)
	}
	var report propertyReport
	if err := xml.Unmarshal([]byte(answer), &report); err != nil {
		return nil, newPathErrorErr("PROPFIND", path, err)
	}
	properties := map[string]string{}
	for _, propstat := range report.Response.Propstat {
		for _, property := range propstat.Prop.Properties {
			switch property.XMLName.Space {
			case customNamespace:
				properties[property.XMLName.Local] = property.Value
			case svnNamespace:
				properties["svn:"+property.XMLName.Local] = property.Value
			}
		}
	}
	return properties, nil
}
//
// get file as stream for path
//	'/!svn/rvr/' + revision + "/" + path
//
// @implements SR_19@1.1.1
func (svnClient *SvnClient) GetFileAsStream(path string, revision string) ([]byte, error) {
	if svnClient.verbose {
		fmt.Println("client.GetFile")
	}
	
	// build path
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = "/!svn/rvr/" +  revision + path 
	// get content			
	body, err := svnClient.execCmdGetResponseAsByte("GET", path)
	
	if err != nil {
		err = newPathErrorErr("GET", path, err)
	} 
	
	return body, err
}
func between(value string, a string, b string) string {
    // Get substring between two strings.
    posFirst := strings.Index(value, a)
    if posFirst == -1 {
        return ""
    }
    posLast := strings.Index(value, b)
    if posLast == -1 {
        return ""
    }
    posFirstAdjusted := posFirst + len(a)
    if posFirstAdjusted >= posLast {
        return ""
    }
    return value[posFirstAdjusted:posLast]
}

// GetYoungestRevision is the newest revision of the repository, as the
// server names it in the header SVN-Youngest-Rev of its answer to OPTIONS on
// path; an answer without it is an error naming the url.
//
//	A path below the root answers the same as the root. GetStatus is the
//	revision that last changed a path, which for a tag lies before the tag
//	was made: asked at it, the tag does not exist yet.
//
// @implements SR_23@1.1.1
func (svnClient *SvnClient) GetYoungestRevision(path string) (string, error) {
	if svnClient.verbose {
		fmt.Println("client.GetYoungestRevision() path = " + path)
	}

	rs, err := svnClient.req("OPTIONS", path,
		strings.NewReader(`<?xml version="1.0" encoding="utf-8"?><D:options xmlns:D="DAV:"><D:activity-collection-set></D:activity-collection-set></D:options>`),
		func(rq *http.Request) {
			rq.Header.Add("Content-Type", "text/xml")
		})
	if err != nil {
		return "", newPathErrorErr("OPTIONS", path, err)
	}
	defer func() { _ = rs.Body.Close() }()
	if err := svnClient.statusError("OPTIONS", path, rs); err != nil {
		return "", newPathErrorErr("OPTIONS", path, err)
	}
	_, _ = io.Copy(io.Discard, rs.Body)
	youngest := strings.TrimSpace(rs.Header.Get("SVN-Youngest-Rev"))
	if youngest == "" {
		return "", fmt.Errorf("OPTIONS %s answered no SVN-Youngest-Rev", svnClient.urlOf(path))
	}
	return youngest, nil
}

func (svnClient *SvnClient) Options(path string) (error) {
	if svnClient.verbose {
		fmt.Println("client.Options() path = " + path)
	}
	
	//var responseString string = "empty response"
	requestCommand := `<?xml version="1.0" encoding="utf-8"?><D:options xmlns:D="DAV:"><D:activity-collection-set></D:activity-collection-set></D:options>`
		   
	//responseString, err := svnClient.command("OPTIONS", path, requestCommand, "0")
	_, err := svnClient.command("OPTIONS", path, requestCommand, "0")
	
	if err != nil {
		err = newPathErrorErr("OPTIONS", path, err)
	}
	
	return err
}