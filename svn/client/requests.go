package client

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	//"path"
	"strings"
	//"strconv"
	//"encoding/xml"
	//b64 "encoding/base64"
	//"strconv"

	"github.com/Azure/go-ntlmssp"
)

var debug bool

// @implements SR_13@1.2.1, SR_17@1.2.1
func (svnClient *SvnClient) req(method, path string, body io.Reader, intercept func(*http.Request)) (req *http.Response, err error) {
	if svnClient.verbose {
		fmt.Println(". requests.req")
	}
	
	// Tee the body, because if authorization fails we will need to read from it again.
	var r *http.Request
	var ba bytes.Buffer
	bb := io.TeeReader(body, &ba)

	if body == nil {
		r, err = http.NewRequest(method, svnClient.urlOf(path), nil)
	} else {
		r, err = http.NewRequest(method, svnClient.urlOf(path), bb)
	}

	if err != nil {
		return nil, err
	}

	for k, vals := range svnClient.headers {
		for _, v := range vals {
			r.Header.Add(k, v)
		}
	}

	//	the login into this request's headers, and not into the ones every
	//	request shares: two requests at the same time each wrote the other's
	//	there until 2026-12-11 - and the uri of digest is the one requested
	auth := svnClient.authenticator()
	auth.Authorize(r)

	if intercept != nil {
		//fmt.Println("intercept")
		intercept(r)
	}
	
	// +++
	if debug {
		fmt.Println(ToStringRequestFormatted(r))
	}
	
	httpClient := svnClient.httpClient
	if auth.Type() == "NTLM" {
		httpClient = svnClient.ntlmClient()
	}
	rs, err := httpClient.Do(r)

	if err != nil {
		return nil, err
	}
	
	if debug {
		fmt.Println(ToStringResponseFormatted(rs))
	}
	// +++
		
	if rs.StatusCode == 401 && auth.Type() == "NoAuth" {
		//fmt.Println("rs.StatusCode == 401 && svnClient.auth.Type() == NoAuth")
		
		
		// retrieve Www-Authenticate header from response
		authHeaders := rs.Header.Values("WWW-Authenticate")
		
		// there could be multiple WWW-Authenticate headers .. we pick the ones we need
		var digestString string
		var basicString string
		var ntlmChallengeString string
		
		//fmt.Println("check WWW-Authenticate headers ..")
		for _, h := range authHeaders {
			//fmt.Println(h)
			if strings.HasPrefix(h, "Digest") {
				digestString = h
			} else if strings.HasPrefix(h, "Basic") {
				basicString = h
			} else if strings.HasPrefix(h, "NTLM") {
				ntlmChallengeString = strings.ReplaceAll(h, "NTLM ", "")
			}
		}
		//fmt.Println(".. done check WWW-Authenticate headers")
		
		if strings.Compare(digestString, "") != 0 {
			fmt.Println(".. do authorization using = Digest")
			svnClient.useAuthenticator(&DigestAuth{user: auth.User(), pw: auth.Pass(), digestParts: digestParts(digestString)})

		} else if strings.Compare(basicString, "") != 0 {
			fmt.Println(".. do authorization using = Basic")
			svnClient.useAuthenticator(&BasicAuth{auth.User(), auth.Pass()})

		} else if strings.Compare(ntlmChallengeString, "") != 0 {
			fmt.Println(".. do authorization using = NTLM")
			svnClient.useAuthenticator(&NtlmAuth{user: auth.User(), pw: auth.Pass(), domain: svnClient.domain})

		} else {
			return nil, svnClient.refused(method, path, rs)
		}
		//	the answer of the first try is read to its end and closed, so
		//	that the connection serves the next
		_, _ = io.Copy(io.Discard, rs.Body)
		_ = rs.Body.Close()

		if body == nil {
			return svnClient.req(method, path, nil, intercept)
		} else {
			return svnClient.req(method, path, &ba, intercept)
		}

	} else if rs.StatusCode == 401 {
		return nil, svnClient.refused(method, path, rs)
	}

	return rs, err
}

func (svnClient *SvnClient) propfind(path string, self bool, body string, resp interface{}, parse func(resp interface{}) error) error {
	if svnClient.verbose {
		fmt.Println(". requests.propfind")
	}
	
	rs, err := svnClient.req("PROPFIND", path, strings.NewReader(body), func(rq *http.Request) {
		if self {
			rq.Header.Add("Depth", "0")
		} else {
			rq.Header.Add("Depth", "1") //"infinity")
		}
		rq.Header.Add("Content-Type", "application/xml;charset=UTF-8")
		rq.Header.Add("Accept", "application/xml,text/xml")
		rq.Header.Add("Accept-Charset", "utf-8")
		// TODO add support for 'gzip,deflate;q=0.8,q=0.7'
		rq.Header.Add("Accept-Encoding", "")
	})
	if err != nil {
		return err
	}
	defer func() { _ = rs.Body.Close() }()

	if err := svnClient.statusError("PROPFIND", path, rs); err != nil {
		return err
	}
	if rs.StatusCode != 207 {
		return fmt.Errorf("%s - %s %s", rs.Status, "PROPFIND", path)
	}

	return parseXML(rs.Body, resp, parse)
}
func (svnClient *SvnClient) command(method string, path string, body string, depth string) (string, error) {
	if svnClient.verbose {
		fmt.Println(". requests.command")
	}

	//encodedPath := b64.URLEncoding.EncodeToString([]byte(path))
	rs, err := svnClient.req(method, path, strings.NewReader(body), func(rq *http.Request) {
		rq.Header.Set("connection", "keep-alive")
		rq.Header.Add("Depth", depth)
		rq.Header.Add("User-Agent", "SVN/1.14.0 (x64-microsoft-windows) serf/1.3.9")
		rq.Header.Add("DAV", "http://subversion.tigris.org/xmlns/dav/svn/depth")
		rq.Header.Add("DAV", "http://subversion.tigris.org/xmlns/dav/svn/mergeinfo")
		rq.Header.Add("DAV", "http://subversion.tigris.org/xmlns/dav/svn/log-revprops")

		rq.Header.Add("Content-Type", "text/xml")
		//rq.Header.Add("Content-Type", "application/xml;charset=UTF-8")
		rq.Header.Add("Accept", "application/xml,text/xml")
		//rq.Header.Add("Accept-Charset", "utf-8")
		// TODO add support for 'gzip,deflate;q=0.8,q=0.7'
		//rq.Header.Add("Accept-Encoding", "gzip")
	})
	if err != nil {
		return "error on request", err
	}
	defer func() { _ = rs.Body.Close() }()

	//	an error page is an error, not the content asked for (SR_14) - it
	//	came back as content with no error until 2026-12-11
	if err := svnClient.statusError(method, path, rs); err != nil {
		return "", err
	}

	b, err := io.ReadAll(rs.Body)
	if (err != nil) {
		return "error read body", err
	} 
	 
	responseString := string(b)
	return responseString, err
}
func (svnClient *SvnClient) execCmdGetResponseAsByte(method string, path string) ([]byte, error) {
	if svnClient.verbose {
		fmt.Println(". requests.execCmdGetByte() path = " + path)
	}
	
	//encodedPath := b64.URLEncoding.EncodeToString([]byte(path))
	rs, err := svnClient.req(method, path, strings.NewReader(""), func(rq *http.Request) {
		rq.Header.Set("connection", "keep-alive")
		rq.Header.Add("User-Agent", "SVN/1.14.0 (x64-microsoft-windows) serf/1.3.9")
		rq.Header.Add("Content-Type", "text/xml")
		//rq.Header.Add("Content-Type", "application/xml;charset=UTF-8")
		//rq.Header.Add("Accept", "application/xml,text/xml")
		//rq.Header.Add("Accept-Charset", "utf-8")
		// TODO add support for 'gzip,deflate;q=0.8,q=0.7'
		//rq.Header.Add("Accept-Encoding", "gzip")
	})
	
	if err != nil {
		fmt.Println(".. error in response from remote .. " + err.Error())
		return nil, err
	}
	defer func() { _ = rs.Body.Close() }()
	if err := svnClient.statusError(method, path, rs); err != nil {
		return nil, err
	}

	body, err := io.ReadAll(rs.Body)
    if err != nil {
		fmt.Println(".. error in response.body from remote .. " + err.Error())
		return nil, err
	}
	
	return body, err 
}

// urlOf is the url a request for path asks.
func (svnClient *SvnClient) urlOf(path string) string {
	return PathEscape(Join(svnClient.root, path))
}

// statusError is the error of an answer that is not a success - with the
// url, the status and the first 200 characters of the answer (SR_14) - and
// nil for one that is.
// @implements SR_14@1.1.1
func (svnClient *SvnClient) statusError(method, path string, rs *http.Response) error {

	if rs.StatusCode >= 200 && rs.StatusCode <= 299 {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(rs.Body, 4*200))
	detail := string(body)
	if runes := []rune(detail); len(runes) > 200 {
		detail = string(runes[:200]) + " .."
	}
	return fmt.Errorf("%s %s answered %s: %s", method, svnClient.urlOf(path), rs.Status, strings.TrimSpace(detail))
}

// refused is the error of a request the system refused the login for: the
// url asked, the status and the first 200 characters of the answer, as for
// every other error (SR_14). It named the root of the repository and the
// status alone until 2026-12-12. The answer is closed.
// @implements SR_14@1.1.1
func (svnClient *SvnClient) refused(method, path string, rs *http.Response) error {

	defer func() { _ = rs.Body.Close() }()
	return svnClient.statusError(method, path, rs)
}

// ntlmClient is the http client of a server that asks for NTLM: the
// transport of the client - its proxy and its check of the certificate -
// with the handshake of NTLM on top, which takes the user and the password
// from the basic login NtlmAuth puts into each request.
func (svnClient *SvnClient) ntlmClient() *http.Client {

	transport := svnClient.httpClient.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	return &http.Client{Transport: ntlmssp.Negotiator{RoundTripper: transport}, Timeout: svnClient.httpClient.Timeout}
}
