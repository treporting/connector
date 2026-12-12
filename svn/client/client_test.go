package client

import (
	"crypto/md5" //nolint:gosec // digest is MD5, as the server asks (RFC 7616)
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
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
// @verifies SR_11@1.1.1, SR_14@1.1.1, SR_19@1.1.1
func Test_AnErrorPageIsAnError(t *testing.T) {

	client := svn(t, nil)
	_, logErr := client.GetLogs("/trunk", "1", "2")
	_, listErr := client.GetList("/trunk", "2")
	_, fileErr := client.GetFileAsStream("/trunk/a.txt", "2")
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
// @verifies SR_8@1.1.1, SR_20@1.1.1
func Test_AnEmptyLogOrList(t *testing.T) {

	client := svn(t, map[string]string{
		"REPORT /svn/repo/trunk": `<S:log-report xmlns:S="svn:"></S:log-report>`,
		"REPORT /svn/repo/empty": `<S:list-report xmlns:S="svn:"></S:list-report>`,
	})
	if log, err := client.GetLogs("/trunk", "1", "2"); err != nil || len(log.Items) != 0 {
		t.Errorf("GetLogs = %+v, %v", log, err)
	}
	if list, err := client.GetList("/empty", "2"); err != nil || len(list.Items) != 0 {
		t.Errorf("GetList = %+v, %v", list, err)
	}
}

// An answer that is no XML, and an end revision that is no number, are the
// error of the call, and not only printed.
//
// @verifies SR_20@1.1.1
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
// @verifies SR_17@1.2.1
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

// Requests at the same time each carry their own login: it went into the
// headers every request shares. Run with -race to see the difference.
//
// @verifies SR_17@1.2.1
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
// @verifies SR_22@1.1.1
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
// the first 200 characters of the answer - it named the root of the
// repository and the status alone.
//
// @verifies SR_14@1.1.1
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
// @verifies SR_17@1.2.1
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
// @verifies SR_18@1.1.1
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
