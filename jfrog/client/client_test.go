//go:build unit

package client

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// jfrog serves the answers of a test by method and escaped path; anything
// else is answered 404 with a page of the server's. asked keeps each
// request as it arrived, with its body.
type jfrog struct {
	mutex sync.Mutex
	asked []string
}

func newJfrog(t *testing.T, answer func(w http.ResponseWriter, r *http.Request, body string) bool) (*Client, *jfrog) {
	t.Helper()

	j := &jfrog{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		j.mutex.Lock()
		j.asked = append(j.asked, r.Method+" "+r.URL.EscapedPath()+" "+string(body))
		j.mutex.Unlock()
		if answer != nil && answer(w, r, string(body)) {
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors": [{"status": 404, "message": "` + strings.Repeat("ü", 300) + `"}]}`))
	}))
	t.Cleanup(server.Close)
	return NewClient(server.URL, "/artifactory", "user", "secret", false, false), j
}

// An error answer is an error, with the url, the status and the first 200
// characters of the answer - and not the data, nor the content of a file.
// An empty answer is no error.
//
// @implements TC_4@1.1.1, TC_8@1.1.1, TC_9@1.1.1
func Test_AnErrorAnswerIsAnError(t *testing.T) {

	client, _ := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		if r.URL.Path == "/artifactory/api/repositories" {
			_, _ = w.Write([]byte(`[]`))
			return true
		}
		return false
	})
	if repositories, err := client.GetRepositories(); err != nil || len(repositories) != 0 {
		t.Errorf("GetRepositories of none = %v, %v; want empty and no error", repositories, err)
	}
	_, artifactsErr := client.GetArtifacts("libs/missing")
	_, fileErr := client.GetFile("libs/missing.txt")
	_, propsErr := client.GetProperties("libs/missing.txt")
	for name, err := range map[string]error{"GetArtifacts": artifactsErr, "GetFile": fileErr,
		"GetProperties": propsErr} {
		if err == nil {
			t.Errorf("%s of a 404 gave no error", name)
			continue
		}
		text := err.Error()
		//	the answer's first 200 characters: its start, and as many ü as
		//	make 200 with it
		start := `{"errors": [{"status": 404, "message": "`
		first200 := start + strings.Repeat("ü", 200-len([]rune(start)))
		if !strings.Contains(text, "404") || !strings.Contains(text, "/artifactory/") ||
			!strings.Contains(text, first200+" ..") || strings.Contains(text, first200+"ü") {
			t.Errorf("%s: %q, want the url, the status and the first 200 characters", name, text)
		}
	}
}

// Paths go into the URL escaped: a space or a hash names what it says.
func Test_PathsAndNamesEscaped(t *testing.T) {

	client, j := newJfrog(t, func(w http.ResponseWriter, _ *http.Request, _ string) bool {
		_, _ = w.Write([]byte(`{"results": []}`))
		return true
	})
	if _, err := client.GetArtifacts("libs/my folder/a#b"); err != nil {
		t.Error(err)
	}
	if !strings.HasPrefix(j.asked[0], "GET /artifactory/api/storage/libs/my%20folder/a%23b ") {
		t.Errorf("asked %q", j.asked[0])
	}
}

// A request has a time limit: a server that never answers does not block
// for ever.
func Test_ARequestHasATimeLimit(t *testing.T) {

	client := NewClient("http://host", "/artifactory", "user", "secret", false, false)
	if client.Client.Timeout != requestTimeout || requestTimeout <= 0 {
		t.Errorf("timeout %v", client.Client.Timeout)
	}
}

// Each child of a folder carries its path, the repository first, as the
// path of the folder was given; JFrog names it by its uri below the folder.
//
// @implements TC_14@1.1.1
func Test_GetArtifacts_ThePathOfEachChild(t *testing.T) {

	client, _ := newJfrog(t, func(w http.ResponseWriter, _ *http.Request, _ string) bool {
		_, _ = w.Write([]byte(`{"repo": "libs", "path": "/folder", "children": [` +
			`{"uri": "/a.yaml", "folder": false}, {"uri": "/sub", "folder": true}]}`))
		return true
	})
	folder, err := client.GetArtifacts("libs/folder")
	if err != nil {
		t.Fatal(err)
	}
	if len(folder.Children) != 2 || folder.Children[0].Path != "libs/folder/a.yaml" ||
		folder.Children[1].Path != "libs/folder/sub" {
		t.Errorf("children %+v", folder.Children)
	}
}

// The server info says whether the server answers, and its version.
//
// @implements TC_10@1.1.1, TC_11@1.1.1
func Test_GetServerInfo_ItsVersion(t *testing.T) {

	client, _ := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		switch r.URL.Path {
		case "/artifactory/api/system/ping":
			_, _ = w.Write([]byte("OK"))
		case "/artifactory/api/system/version":
			_, _ = w.Write([]byte(`{"version": "7.77.3", "revision": "77703900"}`))
		default:
			return false
		}
		return true
	})
	if info, err := client.GetServerInfo(); err != nil || info.Status != "ok" || info.Version != "7.77.3" {
		t.Errorf("GetServerInfo = %+v, %v", info, err)
	}
	down, _ := newJfrog(t, nil)
	if info, err := down.GetServerInfo(); err == nil || info.Status == "ok" {
		t.Errorf("GetServerInfo of a server that does not answer = %+v, %v", info, err)
	}
}

// The cookies kept stay where an answer sets none, and one set anew
// replaces the one of its name; the login says Basic, which it sends.
//
// @implements TC_12@1.1.1, TC_21@1.1.1
func Test_CookiesKeptAndTheLogin(t *testing.T) {

	var cookies []string
	client, _ := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		cookies = append(cookies, r.Header.Get("Cookie"))
		if len(cookies) == 1 {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "s1", HttpOnly: true, Secure: true,
				SameSite: http.SameSiteStrictMode})
		}
		if user, _, ok := r.BasicAuth(); !ok || user != "user" {
			t.Errorf("no basic login: %q", r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`[]`))
		return true
	})
	for range 3 {
		if _, err := client.GetRepositories(); err != nil {
			t.Fatal(err)
		}
	}
	if fmt.Sprint(cookies) != "[ session=s1 session=s1]" {
		t.Errorf("cookies sent %q, want none and then the one kept", cookies)
	}
	if client.Auth.Type != "Basic" {
		t.Errorf("the login says %q", client.Auth.Type)
	}
}


// The children of a folder come each with its path, its kind, the date of
// its last change and who made it - asked of each child's own storage info.
//
// @implements TC_2@1.1.1, TC_15@1.1.1
func Test_GetChildren_TheDateAndWhoChangedEach(t *testing.T) {

	answers := map[string]string{
		"/artifactory/api/storage/libs/1.2.3": `{"uri": "x/api/storage/libs/1.2.3", "lastModified": "2026-12-01T10:00:00.000Z",
			"modifiedBy": "admin", "children": [{"uri": "/docs", "folder": true}, {"uri": "/a.yaml", "folder": false}]}`,
		"/artifactory/api/storage/libs/1.2.3/docs":   `{"lastModified": "2026-12-02T10:00:00.000Z", "modifiedBy": "anna"}`,
		"/artifactory/api/storage/libs/1.2.3/a.yaml": `{"lastModified": "2026-12-03T10:00:00.000Z", "modifiedBy": "ben"}`,
	}
	client, j := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		answer, there := answers[r.URL.Path]
		if there {
			_, _ = w.Write([]byte(answer))
		}
		return there
	})
	children, err := client.GetChildren("libs/1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	want := []ArtifactoryChild{
		{Path: "libs/1.2.3/docs", Folder: true, LastModified: "2026-12-02T10:00:00.000Z", ModifiedBy: "anna"},
		{Path: "libs/1.2.3/a.yaml", LastModified: "2026-12-03T10:00:00.000Z", ModifiedBy: "ben"},
	}
	if fmt.Sprint(children) != fmt.Sprint(want) {
		t.Errorf("children %v, want %v", children, want)
	}
	if len(j.asked) != 3 {
		t.Errorf("asked %v, want the folder and each child once", j.asked)
	}
	if _, err := client.GetChildren("libs/missing"); err == nil {
		t.Error("a folder the system does not hold gave no error")
	}
}

// The repositories of the system, each with its key, its kind and its
// package type.
//
// @implements TC_13@1.1.1
func Test_GetRepositories_EachWithItsKeyKindAndPackageType(t *testing.T) {

	client, _ := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		if r.URL.Path != "/artifactory/api/repositories" {
			return false
		}
		_, _ = w.Write([]byte(`[{"key": "libs-release", "type": "LOCAL", "packageType": "Generic"},` +
			`{"key": "npm-remote", "type": "REMOTE", "packageType": "Npm"}]`))
		return true
	})
	repositories, err := client.GetRepositories()
	want := []ArtifactoryRepository{{Key: "libs-release", Type: "LOCAL", PackageType: "Generic"},
		{Key: "npm-remote", Type: "REMOTE", PackageType: "Npm"}}
	if err != nil || fmt.Sprint(repositories) != fmt.Sprint(want) {
		t.Errorf("GetRepositories = %+v, %v; want %+v", repositories, err, want)
	}
}

// A repository named by its key, with its key, its kind and its package
// type.
//
// @implements TC_23@1.1.1
func Test_GetRepository_ByItsKey(t *testing.T) {

	client, _ := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		if r.URL.Path != "/artifactory/api/repositories/libs-release" {
			return false
		}
		_, _ = w.Write([]byte(`{"key": "libs-release", "rclass": "local", "type": "LOCAL", "packageType": "Generic"}`))
		return true
	})
	repository, err := client.GetRepository("libs-release")
	if err != nil || repository.Key != "libs-release" || repository.Type != "LOCAL" || repository.PackageType != "Generic" {
		t.Errorf("GetRepository = %+v, %v", repository, err)
	}
}

// The content of a file named by its path, byte for byte, bytes that are
// no UTF-8 among them.
//
// @implements TC_17@1.1.1
func Test_GetFile_ByteForByte(t *testing.T) {

	content := "a: 1\n\xff\xfe\x00ü"
	client, _ := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		if r.URL.Path != "/artifactory/libs/1.2.3/a.bin" {
			return false
		}
		_, _ = w.Write([]byte(content))
		return true
	})
	got, err := client.GetFile("libs/1.2.3/a.bin")
	if err != nil || string(got) != content {
		t.Errorf("GetFile = %q, %v; want %q", got, err, content)
	}
}

// The properties of a file, each with its name and its values as the
// system holds them.
//
// @implements TC_18@1.1.1
func Test_GetProperties_AsTheSystemHoldsThem(t *testing.T) {

	client, _ := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		if r.URL.Path != "/artifactory/api/storage/libs/1.2.3/a.yaml" || r.URL.RawQuery != "properties" {
			return false
		}
		_, _ = w.Write([]byte(`{"uri": "x/api/storage/libs/1.2.3/a.yaml", "properties": {` +
			`"build.name": ["motor"], "platform": ["linux", "windows"]}}`))
		return true
	})
	properties, err := client.GetProperties("libs/1.2.3/a.yaml")
	if err != nil || len(properties.Properties) != 2 ||
		fmt.Sprint(properties.Properties["build.name"]) != "[motor]" ||
		fmt.Sprint(properties.Properties["platform"]) != "[linux windows]" {
		t.Errorf("GetProperties = %+v, %v", properties, err)
	}
}

// A cookie set anew with the name of one already sent goes with the next
// request once, with its new value.
//
// @implements TC_22@1.1.1
func Test_ACookieSetAnewReplacesTheOneOfItsName(t *testing.T) {

	var cookies []string
	client, _ := newJfrog(t, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		cookies = append(cookies, r.Header.Get("Cookie"))
		switch len(cookies) {
		case 1:
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "s1", HttpOnly: true, Secure: true,
				SameSite: http.SameSiteStrictMode})
		case 2:
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "s2", HttpOnly: true, Secure: true,
				SameSite: http.SameSiteStrictMode})
		}
		_, _ = w.Write([]byte(`[]`))
		return true
	})
	for range 3 {
		if _, err := client.GetRepositories(); err != nil {
			t.Fatal(err)
		}
	}
	if fmt.Sprint(cookies) != "[ session=s1 session=s2]" {
		t.Errorf("cookies sent %q, want none, then s1, then s2 alone", cookies)
	}
}

// A server whose certificate no trusted authority signed is an error of the
// certificate, unless the access asks to skip the check: then its answer.
//
// @implements TC_19@1.1.1, TC_20@1.1.1
func Test_TheCertificateIsChecked(t *testing.T) {

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"key": "libs-release", "type": "LOCAL", "packageType": "Generic"}]`))
	}))
	defer server.Close()

	repositories, err := NewClient(server.URL, "/artifactory", "user", "secret", false, false).GetRepositories()
	if err == nil || !strings.Contains(err.Error(), "certificate") || len(repositories) != 0 {
		t.Errorf("a certificate not trusted, checked: %+v, %v; want an error of the certificate", repositories, err)
	}
	repositories, err = NewClient(server.URL, "/artifactory", "user", "secret", false, true).GetRepositories()
	if err != nil || len(repositories) != 1 || repositories[0].Key != "libs-release" {
		t.Errorf("a certificate not trusted, check skipped: %+v, %v; want the answer", repositories, err)
	}
}
