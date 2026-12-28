//go:build unit

package client

import (
	"crypto/md5" //nolint:gosec // digest is MD5, as the server asks (RFC 7616)
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// svn serves the answers of a test by method and path; anything else is
// answered 404 with a page of the server's.
func svn(t *testing.T, answers map[string]string) *SvnClient {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if answer, there := answers[r.Method+" "+r.URL.Path]; there {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("<html><body>" + strings.Repeat("ö", 300) + "</body></html>"))
	}))
	t.Cleanup(server.Close)
	return NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)
}

// An error page is an error, with the url, the status and the first 200
// characters of the answer - REPORT, OPTIONS and GET handed it back as
// content with no error.
//
// @implements TC_18@1.1.1, TC_20@1.1.1
func Test_AnErrorPageIsAnError(t *testing.T) {

	client := svn(t, nil)
	_, logErr := client.GetLogs("/trunk", "1", "2")
	_, listErr := client.GetList("/trunk", "2")
	content, fileErr := client.GetFileAsStream("/trunk/a.txt", "2")
	if len(content) != 0 {
		t.Errorf("GetFileAsStream of a 404 handed back %q as content", content)
	}
	for name, err := range map[string]error{"GetLogs": logErr, "GetList": listErr, "GetFileAsStream": fileErr,
		"Options": client.Options("/trunk")} {
		if err == nil {
			t.Errorf("%s of a 404 gave no error", name)
			continue
		}
		text := err.Error()
		//	the page is <html><body> and 300 characters: its first 200 are
		//	the 12 of the tags and 188 of the rest
		if !strings.Contains(text, "404") || !strings.Contains(text, "/svn/repo/") ||
			!strings.Contains(text, "<html><body>"+strings.Repeat("ö", 188)+" ..") ||
			strings.Contains(text, strings.Repeat("ö", 189)) {
			t.Errorf("%s: %q, want the url, the status and the first 200 characters", name, text)
		}
	}
}

// An empty log or list is no panic: a folder with no revision in the span,
// or with no file.
//
// @implements TC_10@1.1.1, TC_16@1.1.1
func Test_AnEmptyLogOrList(t *testing.T) {

	client := svn(t, map[string]string{
		"REPORT /svn/repo/trunk": `<S:log-report xmlns:S="svn:"></S:log-report>`,
		"REPORT /svn/repo/empty": `<S:list-report xmlns:S="svn:"></S:list-report>`,
	})
	if log, err := client.GetLogs("/trunk", "1", "2"); err != nil || len(log.Items) != 0 {
		t.Errorf("GetLogs = %+v, %v", log, err)
	}
	if revisions, err := client.GetRevisions("/trunk", "2", "1", 5); err != nil || len(revisions.Items) != 0 {
		t.Errorf("GetRevisions = %+v, %v", revisions, err)
	}
	if list, err := client.GetList("/empty", "2"); err != nil || len(list.Items) != 0 {
		t.Errorf("GetList = %+v, %v", list, err)
	}
}

// An answer that is no XML, and an end revision that is no number, are the
// error of the call, and not only printed.
//
// @implements TC_11@1.1.1
func Test_AnAnswerOrARevisionItCannotRead(t *testing.T) {

	client := svn(t, map[string]string{
		"REPORT /svn/repo/trunk":  `<S:log-report xmlns:S="svn:"></S:log-report>`,
		"REPORT /svn/repo/broken": `<html>not a report`,
	})
	if _, err := client.GetLogs("/broken", "1", "2"); err == nil {
		t.Error("GetLogs of what is no XML gave no error")
	}
	if _, err := client.GetList("/broken", "2"); err == nil {
		t.Error("GetList of what is no XML gave no error")
	}
	if _, err := client.GetLogs("/trunk", "1", "HEADS"); err == nil || !strings.Contains(err.Error(), "HEADS") {
		t.Errorf("GetLogs to the revision HEADS: %v", err)
	}
	if revisions, err := client.GetRevisions("/broken", "2", "1", 5); err == nil || len(revisions.Items) != 0 {
		t.Errorf("GetRevisions of what is no XML = %+v, %v", revisions, err)
	}
	if revisions, err := client.GetRevisions("/trunk", "2", "HEADS", 5); err == nil || !strings.Contains(err.Error(), "HEADS") ||
		len(revisions.Items) != 0 {
		t.Errorf("GetRevisions to the revision HEADS = %+v, %v", revisions, err)
	}
}

// The revisions of a folder: the report names the path asked and the limit,
// and runs from the newer revision to the older, also where the span is
// given oldest first. The log of the repository names neither.
//
// @implements TC_1@1.1.1
func Test_GetRevisions_ThePathAndTheLimit(t *testing.T) {

	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
<S:log-report xmlns:S="svn:" xmlns:D="DAV:">
<S:log-item><D:version-name>9</D:version-name><D:creator-displayname>ben</D:creator-displayname><S:date>2026-12-12T08:51:54.770528Z</S:date><S:modified-path node-kind="file">/trunk/a.yaml</S:modified-path></S:log-item>
<S:log-item><D:version-name>4</D:version-name><D:creator-displayname>anna</D:creator-displayname><S:date>2026-12-10T08:51:54.770528Z</S:date><S:added-path node-kind="file">/trunk/b.md</S:added-path></S:log-item>
</S:log-report>`))
	}))
	defer server.Close()
	client := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)

	revisions, err := client.GetRevisions("/trunk", "0", "9", 5)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, item := range revisions.Items {
		got = append(got, fmt.Sprintf("r%d %s %s %d %d", item.Revision, item.CreatedFrom, item.CreatedAt.Format("2006-01-02"),
			len(item.ActionsMod), len(item.ActionsAdd)))
	}
	if strings.Join(got, ", ") != "r9 ben 2026-12-12 1 0, r4 anna 2026-12-10 0 1" {
		t.Errorf("revisions %v", got)
	}
	if _, err := client.GetLogs("/trunk", "9", "0"); err != nil {
		t.Fatal(err)
	}
	asked, logged := bodies[0], bodies[1]
	for _, part := range []string{"<S:start-revision>9</S:start-revision>", "<S:end-revision>0</S:end-revision>",
		"<S:limit>5</S:limit>", "<S:path></S:path>"} {
		if !strings.Contains(asked, part) {
			t.Errorf("the report of the revisions has no %s:\n%s", part, asked)
		}
	}
	if strings.Contains(logged, "<S:path>") || strings.Contains(logged, "<S:limit>") {
		t.Errorf("the log of the repository names a path or a limit:\n%s", logged)
	}
}

// The status names the path of the url from the root of the repository, as
// the server answers it: subversion below the root, nothing at the root.
//
// @implements TC_8@1.1.1, TC_9@1.1.1
func Test_GetStatus_ThePathFromTheRoot(t *testing.T) {

	answer := func(relative string) string {
		return `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:" xmlns:ns1="http://subversion.tigris.org/xmlns/dav/" xmlns:ns0="DAV:">
<D:response xmlns:lp1="DAV:" xmlns:lp3="http://subversion.tigris.org/xmlns/dav/">
<D:href>/repos/asf/subversion/</D:href>
<D:propstat><D:prop>
<lp1:version-name>1942247</lp1:version-name>
<lp3:baseline-relative-path>` + relative + `</lp3:baseline-relative-path>
</D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat>
</D:response></D:multistatus>`
	}
	client := svn(t, map[string]string{
		"PROPFIND /svn/repo/subversion":  answer("subversion"),
		"PROPFIND /svn/repo/":            strings.Replace(answer(""), "<lp3:baseline-relative-path></lp3:baseline-relative-path>", "<lp3:baseline-relative-path/>", 1),
	})
	for path, want := range map[string]string{"/subversion": "subversion", "": ""} {
		status, err := client.GetStatus(path)
		if err != nil || status.RelativePath != want || status.Revisions != "1942247" {
			t.Errorf("GetStatus(%q) = %+v, %v; want the path %q", path, status, err, want)
		}
	}
}

// The newest revision of the repository is the header SVN-Youngest-Rev of
// the answer to OPTIONS, the same at a tag as at the root.
//
// @implements TC_4@1.1.1
func Test_GetYoungestRevision_TheHeaderOfOptions(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "OPTIONS" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("SVN-Youngest-Rev", "1942247")
		w.Header().Set("SVN-Repository-Root", "/svn/repo")
	}))
	defer server.Close()
	client := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)
	for _, path := range []string{"", "/subversion/tags/0.18.0/build"} {
		if youngest, err := client.GetYoungestRevision(path); err != nil || youngest != "1942247" {
			t.Errorf("GetYoungestRevision(%q) = %q, %v", path, youngest, err)
		}
	}
}

// An answer to OPTIONS without SVN-Youngest-Rev is an error naming the url:
// no server of SVN, or one in front of it that drops the header.
func Test_GetYoungestRevision_NoHeader(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer server.Close()
	client := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)
	if youngest, err := client.GetYoungestRevision("/trunk"); err == nil || !strings.Contains(err.Error(), "/svn/repo/trunk") ||
		!strings.Contains(err.Error(), "SVN-Youngest-Rev") {
		t.Errorf("GetYoungestRevision = %q, %v; want an error with the url", youngest, err)
	}
}


// An empty path is the root, and no panic.
func Test_FixSlashes_AnEmptyPath(t *testing.T) {

	if got := FixSlashes(""); got != "/" {
		t.Errorf("FixSlashes(\"\") = %q, want /", got)
	}
	if got := FixSlashes("trunk"); got != "/trunk/" {
		t.Errorf("FixSlashes(trunk) = %q", got)
	}
}

// Digest as RFC 7616 has it: the challenge of the Digest header, also where
// a Basic one comes first; a quoted qop with a comma; the uri the request
// asks; nc as eight hex digits, counting.
//
// @implements TC_23@1.1.1
func Test_Digest_AsTheServerAsks(t *testing.T) {

	ha1 := md5hex("user:svn:secret")
	var mutex sync.Mutex
	var ncs []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := digestParts(r.Header.Get("Authorization"))
		if got["username"] == "" {
			w.Header().Add("WWW-Authenticate", `Basic realm="svn"`)
			w.Header().Add("WWW-Authenticate", `Digest realm="svn", nonce="n1", qop="auth,auth-int", algorithm=MD5`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		ha2 := md5hex(r.Method + ":" + r.URL.RequestURI())
		want := md5hex(ha1 + ":n1:" + got["nc"] + ":" + got["cnonce"] + ":auth:" + ha2)
		if got["uri"] != r.URL.RequestURI() || got["qop"] != "auth" || got["response"] != want || len(got["nc"]) != 8 {
			t.Errorf("Authorization %v, want uri %s, qop auth, 8 digits of nc and the right response",
				got, r.URL.RequestURI())
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mutex.Lock()
		ncs = append(ncs, got["nc"])
		mutex.Unlock()
		_, _ = w.Write([]byte("a: 1"))
	}))
	defer server.Close()

	client := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)
	for range 2 {
		if body, err := client.GetFileAsStream("/trunk/a b.txt", "2"); err != nil || string(body) != "a: 1" {
			t.Fatalf("GetFileAsStream = %q, %v", body, err)
		}
	}
	if fmt.Sprint(ncs) != "[00000001 00000002]" {
		t.Errorf("nc %v, want 00000001 then 00000002", ncs)
	}
}

func md5hex(text string) string {
	sum := md5.Sum([]byte(text)) //nolint:gosec // digest is MD5, as the server asks (RFC 7616)
	return hex.EncodeToString(sum[:])
}

// Requests at the same time each carry their own login, not one in the
// headers every request shares. Run with -race to see the difference.
//
// @implements TC_22@1.1.1
func Test_RequestsAtTheSameTime(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, _, ok := r.BasicAuth(); !ok || user != "user" {
			w.Header().Add("WWW-Authenticate", `Basic realm="svn"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte("a: 1"))
	}))
	defer server.Close()

	client := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)
	var group sync.WaitGroup
	for i := range 20 {
		group.Add(1)
		go func() {
			defer group.Done()
			path := fmt.Sprintf("/trunk/%d.txt", i)
			if body, err := client.GetFileAsStream(path, "2"); err != nil || string(body) != "a: 1" {
				t.Errorf("%s = %q, %v", path, body, err)
			}
		}()
	}
	group.Wait()
}

// The properties of a file are every one the system holds, the user's as
// they are named and SVN's with "svn:", and none of WebDAV's - no name is
// fixed in code.
//
// @implements TC_27@1.1.1, TC_28@1.1.1
func Test_GetProperties_EveryOneAsTheSystemHoldsIt(t *testing.T) {

	client := svn(t, map[string]string{"PROPFIND /svn/repo/!svn/rvr/2/trunk/a.txt": `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:" xmlns:ns0="DAV:">
<D:response xmlns:C="http://subversion.tigris.org/xmlns/custom/" xmlns:S="http://subversion.tigris.org/xmlns/svn/" xmlns:lp1="DAV:">
<D:href>/svn/repo/!svn/rvr/2/trunk/a.txt</D:href>
<D:propstat>
<D:prop>
<C:owner>team-a</C:owner>
<C:review-state>open</C:review-state>
<S:externals>lib https://svn.example.com/lib</S:externals>
<lp1:getlastmodified>Fri, 11 Dec 2026 10:00:00 GMT</lp1:getlastmodified>
</D:prop>
<D:status>HTTP/1.1 200 OK</D:status>
</D:propstat>
</D:response>
</D:multistatus>`})
	properties, err := client.GetProperties("trunk/a.txt", "2")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"owner": "team-a", "review-state": "open", "svn:externals": "lib https://svn.example.com/lib"}
	if fmt.Sprint(properties) != fmt.Sprint(want) {
		t.Errorf("properties %v, want %v", properties, want)
	}
	if _, err := client.GetProperties("trunk/b.txt", "2"); err == nil {
		t.Error("a file the server does not hold gave no error")
	}
}

// A login the server refuses is an error with the url asked, the status and
// the first 200 characters of the answer - not the root of the repository
// and the status alone.
//
// @implements TC_21@1.1.1
func Test_ARefusedLoginNamesTheUrlAndTheAnswer(t *testing.T) {

	for _, scheme := range []string{`Basic realm="svn"`, `Negotiate`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("WWW-Authenticate", scheme)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("<html><body>" + strings.Repeat("ö", 300) + "</body></html>"))
		}))
		client := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "wrong", "", false)
		_, err := client.GetFileAsStream("/trunk/a.txt", "2")
		server.Close()
		if err == nil {
			t.Errorf("%s: a refused login gave no error", scheme)
			continue
		}
		text := err.Error()
		if !strings.Contains(text, "/svn/repo/%21svn/rvr/2/trunk/a.txt") || !strings.Contains(text, "401") ||
			!strings.Contains(text, "<html><body>"+strings.Repeat("ö", 188)+" ..") {
			t.Errorf("%s: %q, want the url asked, the status and the first 200 characters", scheme, text)
		}
	}
}

// A server that asks for NTLM gets the handshake: the negotiation, and on
// its challenge the answer with the user - and the file. The domain goes
// with the negotiation; the answer takes the server's name of it.
//
// @implements TC_24@1.1.1
func Test_NTLM_TheHandshake(t *testing.T) {

	var mutex sync.Mutex
	var steps []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization := r.Header.Get("Authorization")
		message, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(authorization, "NTLM "))
		mutex.Lock()
		defer mutex.Unlock()
		switch {
		case strings.HasPrefix(authorization, "NTLM ") && len(message) > 8 && message[8] == 1:
			steps = append(steps, "negotiate")
			if !strings.Contains(string(message), "DOMAIN") {
				t.Errorf("the negotiation names no domain: %q", message)
			}
			w.Header().Set("WWW-Authenticate", "NTLM "+base64.StdEncoding.EncodeToString(ntlmChallenge()))
			w.WriteHeader(http.StatusUnauthorized)
		case strings.HasPrefix(authorization, "NTLM ") && len(message) > 8 && message[8] == 3:
			steps = append(steps, "authenticate")
			if !strings.Contains(string(message), utf16le("user")) {
				t.Errorf("the answer to the challenge names no user: %q", message)
			}
			_, _ = w.Write([]byte("a: 1"))
		default:
			steps = append(steps, "anonymous")
			w.Header().Set("WWW-Authenticate", "NTLM")
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer server.Close()
	client := NewSvnClient(false, server.URL+"/svn/repo", "DOMAIN", "user", "secret", "", false)
	content, err := client.GetFileAsStream("/trunk/a.txt", "2")
	if err != nil || string(content) != "a: 1" {
		t.Fatalf("content %q, %v", content, err)
	}
	if strings.Join(steps, ",") != "anonymous,anonymous,negotiate,authenticate" {
		t.Errorf("steps %v", steps)
	}
}

// ntlmChallenge is a challenge of a server, NTLM's message 2: unicode,
// NTLM, extended session security and target info, with an empty list of
// target info.
func ntlmChallenge() []byte {

	message := make([]byte, 56)
	copy(message, "NTLMSSP\x00")
	binary.LittleEndian.PutUint32(message[8:], 2)
	binary.LittleEndian.PutUint32(message[16:], 48)       // target name: empty, at the end
	binary.LittleEndian.PutUint32(message[20:], 0x00880201) // flags
	copy(message[24:32], "12345678")                     // the challenge
	binary.LittleEndian.PutUint16(message[40:], 4)       // target info: 4 bytes
	binary.LittleEndian.PutUint16(message[42:], 4)
	binary.LittleEndian.PutUint32(message[44:], 48) // at 48: MsvAvEOL
	return message
}

// utf16le is s as NTLM writes names, in UTF-16 little endian.
func utf16le(s string) string {

	var b strings.Builder
	for _, r := range s {
		b.WriteRune(r)
		b.WriteByte(0)
	}
	return b.String()
}

// A listing names each folder and file with its path, its kind, its
// revision and its author - the author as the element creator-displayname
// of each item, as SVN 1.14 on Apache 2.4 answers it (recorded there).
//
// @implements TC_25@1.1.1
func Test_GetList_TheAuthorOfEachItem(t *testing.T) {

	client := svn(t, map[string]string{"REPORT /svn/repo/!svn/rvr/2/trunk": `<?xml version="1.0" encoding="utf-8"?>
<S:list-report xmlns:S="svn:" xmlns:D="DAV:">
<S:item node-kind="dir" size="-1" created-rev="2" date="2026-12-12T08:51:54.770528Z">/trunk<D:creator-displayname>ben</D:creator-displayname></S:item>
<S:item node-kind="file" size="5" created-rev="2" date="2026-12-12T08:51:54.770528Z">/trunk/a.yaml<D:creator-displayname>ben</D:creator-displayname></S:item>
<S:item node-kind="dir" size="-1" created-rev="1" date="2026-12-12T08:51:54.717169Z">/trunk/docs<D:creator-displayname>anna</D:creator-displayname></S:item>
<S:item node-kind="file" size="2" created-rev="1" date="2026-12-12T08:51:54.717169Z">/trunk/docs/b.md<D:creator-displayname>anna</D:creator-displayname></S:item>
</S:list-report>`})
	list, err := client.GetListOfDepth("/!svn/rvr/2/trunk", "2", "infinity")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, item := range list.Items {
		got = append(got, fmt.Sprintf("%s %s r%d %s", item.Type, item.Path, item.Revision, item.CreatedFrom))
	}
	want := "dir /trunk r2 ben, file /trunk/a.yaml r2 ben, dir /trunk/docs r1 anna, file /trunk/docs/b.md r1 anna"
	if strings.Join(got, ", ") != want {
		t.Errorf("items %v, want %s", got, want)
	}
}

// Every kind of request the client makes - the options, a log, a list, the
// properties and the content of a file - only reads: each asks OPTIONS,
// PROPFIND, REPORT or GET.
//
// @implements TC_19@1.1.1
func Test_EveryRequestOnlyReads(t *testing.T) {

	var mutex sync.Mutex
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		methods = append(methods, r.Method)
		mutex.Unlock()
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)
	_ = client.Options("/trunk")
	_, _ = client.GetLogs("/trunk", "1", "2")
	_, _ = client.GetList("/trunk", "2")
	_, _ = client.GetProperties("trunk/a.txt", "2")
	_, _ = client.GetFileAsStream("/trunk/a.txt", "2")
	if len(methods) < 5 {
		t.Fatalf("methods %v: want a request of each kind", methods)
	}
	for _, method := range methods {
		switch method {
		case http.MethodOptions, "PROPFIND", "REPORT", http.MethodGet:
		default:
			t.Errorf("a request asked %s, which may change the repository; all: %v", method, methods)
		}
	}
}

// An access that names a proxy reaches the system through that proxy: the
// proxy is asked for the url of the system, and its answer is the content.
//
// @implements TC_29@1.1.1
func Test_AProxyNamedIsAsked(t *testing.T) {

	var asked string
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.String()
		_, _ = w.Write([]byte("a: 1"))
	}))
	defer proxy.Close()
	client := NewSvnClient(false, "http://svn.example.invalid/svn/repo", "", "user", "secret", proxy.URL, false)
	content, err := client.GetFileAsStream("/trunk/a.txt", "2")
	if err != nil || string(content) != "a: 1" {
		t.Fatalf("content %q, %v", content, err)
	}
	if asked != "http://svn.example.invalid/svn/repo/%21svn/rvr/2/trunk/a.txt" {
		t.Errorf("the proxy was asked %q, want the url of the system", asked)
	}
}

// An access that names no proxy reaches the system directly: the system is
// asked for its own path, not as a proxy for another url.
//
// @implements TC_30@1.1.1
func Test_NoProxyNamedTheSystemIsAskedDirectly(t *testing.T) {

	var asked string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.RequestURI
		_, _ = w.Write([]byte("a: 1"))
	}))
	defer server.Close()
	client := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)
	content, err := client.GetFileAsStream("/trunk/a.txt", "2")
	if err != nil || string(content) != "a: 1" {
		t.Fatalf("content %q, %v", content, err)
	}
	if asked != "/svn/repo/%21svn/rvr/2/trunk/a.txt" {
		t.Errorf("the system was asked %q, want its own path", asked)
	}
}

// A server whose certificate no authority the client trusts has signed is
// an error, and no content, unless the access asks to skip the check: then
// the content is read.
//
// @implements TC_31@1.1.1, TC_32@1.1.1
func Test_TheCertificateIsChecked(t *testing.T) {

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("a: 1"))
	}))
	defer server.Close()
	checked := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", false)
	if content, err := checked.GetFileAsStream("/trunk/a.txt", "2"); err == nil || len(content) != 0 {
		t.Errorf("content %q, %v: want an error and no content", content, err)
	}
	skipped := NewSvnClient(false, server.URL+"/svn/repo", "", "user", "secret", "", true)
	if content, err := skipped.GetFileAsStream("/trunk/a.txt", "2"); err != nil || string(content) != "a: 1" {
		t.Errorf("content %q, %v: want the content, the check skipped", content, err)
	}
}

// The content of a file at a revision is the content it had then: read at
// the older of two revisions, byte for byte that one, not the newer.
//
// @implements TC_35@1.1.1
func Test_GetFileAsStream_TheContentAtTheRevision(t *testing.T) {

	client := svn(t, map[string]string{
		"GET /svn/repo/!svn/rvr/1/trunk/a.txt": "a: 1\r\n",
		"GET /svn/repo/!svn/rvr/2/trunk/a.txt": "a: 2\r\n",
	})
	if content, err := client.GetFileAsStream("/trunk/a.txt", "1"); err != nil || string(content) != "a: 1\r\n" {
		t.Errorf("content at revision 1 %q, %v: want the content of revision 1", content, err)
	}
}
