//go:build unit

package client

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// GetBlob, GetCommit and GetTree give the error of a request github refused
// or answered with what is no json, rather than an empty result the caller
// could not tell from an empty file or tree.
func Test_GetBlobCommitTree_GiveTheirError(t *testing.T) {

	answers := map[string]string{
		"/repos/o/r/git/blobs/b1":  `{"encoding": "base64", "content": "YTogMQ=="}`,
		"/repos/o/r/commits/c1":    `{"sha": "c1", "commit": {"tree": {"sha": "t1"}}}`,
		"/repos/o/r/git/trees/t1":  `{"tree": [{"path": "a.yaml", "type": "blob", "sha": "b1"}]}`,
		"/repos/o/r/git/blobs/bad": `not json`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if answer, there := answers[r.URL.Path]; there {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message": "API rate limit exceeded"}`))
	}))
	defer server.Close()
	client := NewGithubClient(server.URL, "", "user", "token", false, false)

	if blob, err := client.GetBlob("o", "r", "b1"); err != nil || blob.Content != "YTogMQ==" {
		t.Errorf("GetBlob = %+v, %v", blob, err)
	}
	if commit, err := client.GetCommit("o", "r", "c1"); err != nil || commit.Commit.Tree.Sha != "t1" {
		t.Errorf("GetCommit = %+v, %v", commit, err)
	}
	if tree, err := client.GetTree("o", "r", "t1"); err != nil || len(tree.Tree) != 1 {
		t.Errorf("GetTree = %+v, %v", tree, err)
	}

	for name, call := range map[string]func() error{
		"GetBlob":   func() error { _, err := client.GetBlob("o", "r", "b2"); return err },
		"GetCommit": func() error { _, err := client.GetCommit("o", "r", "c2"); return err },
		"GetTree":   func() error { _, err := client.GetTree("o", "r", "t2"); return err },
	} {
		if err := call(); err == nil || !strings.Contains(err.Error(), "403") ||
			!strings.Contains(err.Error(), "rate limit") || !strings.Contains(err.Error(), name) {
			t.Errorf("%s of what github refused: %v, want the error with the status and the cause", name, err)
		}
	}
	if _, err := client.GetBlob("o", "r", "bad"); err == nil || !strings.Contains(err.Error(), "reading the answer") {
		t.Errorf("GetBlob of what is no json: %v", err)
	}
}

// github serves the answers of a test: by path, with a Link header where
// a page has a next one; anything else as a spent rate limit. seen keeps
// each request as it arrived, escaped.
func github(t *testing.T, answers map[string]string, links map[string]string) (*Client, *[]string) {
	t.Helper()

	var seen []string
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.RequestURI())
		if next, there := links[r.URL.RequestURI()]; there {
			w.Header().Set("Link", "<"+server.URL+next+`>; rel="next"`)
		}
		if answer, there := answers[r.URL.RequestURI()]; there {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message": "API rate limit exceeded"}`))
	}))
	t.Cleanup(server.Close)
	return NewGithubClient(server.URL, "", "user", "token", false, false), &seen
}

// A tree github cut short lists not every file: it is an error, not a
// tree to use as if it were whole.
//
// @implements TC_4@1.1.1
func Test_GetTree_ATruncatedTreeIsAnError(t *testing.T) {

	client, _ := github(t, map[string]string{
		"/repos/o/r/git/trees/t1?recursive=true": `{"truncated": true, "tree": [{"path": "a.yaml", "type": "blob"}]}`,
	}, nil)
	if _, err := client.GetTree("o", "r", "t1"); err == nil || !strings.Contains(err.Error(), "truncated") {
		t.Errorf("GetTree of a truncated tree: %v, want an error saying so", err)
	}
}

// A commit read over several pages keeps the files of every page, each once.
//
// @implements TC_23@1.1.1
func Test_GetCommit_TheFilesOfEveryPage(t *testing.T) {

	client, _ := github(t, map[string]string{
		"/repos/o/r/commits/c1":        `{"sha": "c1", "files": [{"filename": "a"}, {"filename": "b"}, {"filename": "c"}]}`,
		"/repos/o/r/commits/c1?page=2": `{"sha": "c1", "files": [{"filename": "d"}]}`,
	}, map[string]string{"/repos/o/r/commits/c1": "/repos/o/r/commits/c1?page=2"})

	commit, err := client.GetCommit("o", "r", "c1")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range commit.Files {
		names = append(names, file.Filename)
	}
	if strings.Join(names, ",") != "a,b,c,d" {
		t.Errorf("files %v, want a, b, c and d", names)
	}
}

// The answer of an error is cut at 200 characters, not bytes: a character
// is never split.
//
// @implements TC_8@1.1.1
func Test_AnError_TheFirst200Characters(t *testing.T) {

	long := strings.Repeat("ä", 300)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(long))
	}))
	defer server.Close()
	client := NewGithubClient(server.URL, "", "user", "token", false, false)

	_, err := client.GetBlob("o", "r", "b1")
	if err == nil {
		t.Fatal("no error")
	}
	if !utf8.ValidString(err.Error()) {
		t.Errorf("the error splits a character: %q", err.Error())
	}
	if !strings.Contains(err.Error(), strings.Repeat("ä", 200)+" ..") || strings.Contains(err.Error(), strings.Repeat("ä", 201)) {
		t.Errorf("not the first 200 characters: %q", err.Error())
	}
}

// The names of an owner, a repository and a branch go into the URL
// escaped: a space, a slash or an ampersand names what it says, and not
// another path or another query.
func Test_Names_EscapedInTheURL(t *testing.T) {

	client, seen := github(t, map[string]string{
		"/repos/my%20org/my%20repo/branches":     `[]`,
		"/repos/o/r/commits?sha=feature%2Fx%26y": `[]`,
		"/orgs/my%20org/repos":                   `[]`,
	}, nil)
	if _, err := client.GetBranches("my org", "my repo", true); err != nil {
		t.Error(err)
	}
	if _, err := client.GetCommits("o", "r", "feature/x&y", true); err != nil {
		t.Error(err)
	}
	if _, err := client.GetRepositories("my org", "organization", true); err != nil {
		t.Error(err)
	}
	if len(*seen) != 3 {
		t.Errorf("asked %v", *seen)
	}
}

// A mode other than organization or user is refused, and nothing is asked.
func Test_GetRepositories_AModeItDoesNotKnow(t *testing.T) {

	client, seen := github(t, nil, nil)
	if _, err := client.GetRepositories("o", "team", true); err == nil || !strings.Contains(err.Error(), "team") {
		t.Errorf("mode team: %v, want an error naming it", err)
	}
	if len(*seen) != 0 {
		t.Errorf("asked %v", *seen)
	}
}

// Reading the server and reading a diff give their error, and do not
// discard it.
//
// @implements TC_12@1.1.1, TC_28@1.1.1
func Test_GetServerInfoAndGetDiff_GiveTheirError(t *testing.T) {

	client, _ := github(t, map[string]string{
		"/repos/o/r/compare/c1...c2": `{"files": [{"filename": "a"}]}`,
	}, nil)
	if info, err := client.GetServerInfo(); err == nil || info.Status == "ok" {
		t.Errorf("GetServerInfo of what github refused = %+v, %v", info, err)
	}
	if _, err := client.GetDiff("o", "r", "c1", "c3"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("GetDiff of what github refused: %v", err)
	}
	if diff, err := client.GetDiff("o", "r", "c1", "c2"); err != nil || len(diff.Files) != 1 {
		t.Errorf("GetDiff = %+v, %v", diff, err)
	}
}

// A comparison github answers with as many files as it lists at most is an
// error, as it may have left files out without saying so; one file fewer is
// the diff.
//
// @implements TC_26@1.1.1, TC_27@1.1.1
func Test_GetDiff_AtTheMostFilesGithubListsIsAnError(t *testing.T) {

	files := func(n int) string {
		names := make([]string, n)
		for i := range names {
			names[i] = `{"filename": "f` + strconv.Itoa(i) + `", "status": "modified"}`
		}
		return `{"files": [` + strings.Join(names, ", ") + `]}`
	}
	client, _ := github(t, map[string]string{
		"/repos/o/r/compare/c1...c2": files(compareFiles - 1),
		"/repos/o/r/compare/c1...c3": files(compareFiles),
	}, nil)
	if diff, err := client.GetDiff("o", "r", "c1", "c2"); err != nil || len(diff.Files) != compareFiles-1 {
		t.Errorf("GetDiff of %d files = %d files, %v", compareFiles-1, len(diff.Files), err)
	}
	if _, err := client.GetDiff("o", "r", "c1", "c3"); err == nil || !strings.Contains(err.Error(), "300 files") {
		t.Errorf("GetDiff of %d files: %v, want an error naming the 300 files", compareFiles, err)
	}
}

// The versions GitHub names in its answer, as a log names them: the
// server's empty for github.com, which names none.
//
// @implements TC_13@1.1.1, TC_14@1.1.1
func Test_GetServerInfo_TheVersions(t *testing.T) {

	for _, c := range []struct {
		name       string
		enterprise string
		want       string
	}{
		{"github.com", "", "server=, rest-api=2022-11-28"},
		{"an enterprise server", "3.12.0", "server=3.12.0, rest-api=2022-11-28"},
	} {
		t.Run(c.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-GitHub-Api-Version-Selected", "2022-11-28")
				if c.enterprise != "" {
					w.Header().Set("X-GitHub-Enterprise-Version", c.enterprise)
				}
				_, _ = w.Write([]byte(`{"login": "user"}`))
			}))
			defer server.Close()
			info, err := NewGithubClient(server.URL, "", "user", "token", false, false).GetServerInfo()
			if err != nil || info.Versions() != c.want {
				t.Errorf("Versions = %q, %v; want %q", info.Versions(), err, c.want)
			}
		})
	}
}

// A server that answers /user with something else than a user of the API -
// github.com itself, a page of HTML - is not reached, and says the address
// of the API of github.com.
//
// @implements TC_15@1.1.1
func Test_GetServerInfo_OnlyAnAnswerOfTheAPI(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!DOCTYPE html><html><body>Sign in to GitHub</body></html>`))
	}))
	defer server.Close()
	info, err := NewGithubClient(server.URL, "", "user", "token", false, false).GetServerInfo()
	if err == nil || info.Status == "ok" || !strings.Contains(err.Error(), "text/html") || !strings.Contains(err.Error(), "https://api.github.com") {
		t.Errorf("GetServerInfo of a page of HTML = %+v, %v", info, err)
	}
}

// The organizations are those the access sees - GET /user/orgs - and not
// every one of the server.
//
// @implements TC_16@1.1.1
func Test_GetOrganizations_TheOnesTheAccessSees(t *testing.T) {

	client, seen := github(t, map[string]string{"/user/orgs": `[{"login": "treporting"}]`}, nil)
	orgs, err := client.GetOrganizations(true)
	if err != nil || len(orgs) != 1 || orgs[0].Login != "treporting" {
		t.Errorf("GetOrganizations = %+v, %v", orgs, err)
	}
	if len(*seen) != 1 || (*seen)[0] != "/user/orgs" {
		t.Errorf("asked %v", *seen)
	}
}

// The content of a file named by its path at a branch or a tag, byte for
// byte, in the raw media type; a folder is no file.
//
// @implements TC_20@1.1.1, TC_21@1.1.1, TC_22@1.1.1
func Test_GetContent_AFileByItsPath(t *testing.T) {

	bytes := "a: 1\n\xff\x00ü"
	var accepted string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accepted = r.Header.Get("Accept")
		switch r.URL.RequestURI() {
		case "/repos/o/r/contents/docs/my%20file.yaml?ref=P048":
			w.Header().Set("Content-Type", "application/vnd.github.raw+json; charset=utf-8")
			_, _ = w.Write([]byte(bytes))
		case "/repos/o/r/contents/docs?ref=P048":
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write([]byte(`[{"name": "my file.yaml", "type": "file"}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message": "Not Found"}`))
		}
	}))
	defer server.Close()
	client := NewGithubClient(server.URL, "", "user", "token", false, false)

	content, err := client.GetContent("o", "r", "P048", "/docs/my file.yaml")
	if err != nil || string(content) != bytes {
		t.Errorf("GetContent = %q, %v", content, err)
	}
	if accepted != "application/vnd.github.raw+json" {
		t.Errorf("asked as %q", accepted)
	}
	if _, err := client.GetContent("o", "r", "P048", "docs"); err == nil || !strings.Contains(err.Error(), "folder") {
		t.Errorf("GetContent of a folder: %v", err)
	}
	if _, err := client.GetContent("o", "r", "P048", "missing.yaml"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("GetContent of no file: %v", err)
	}
}

// The commits of a branch, each with its SHA, author, date and the files it
// changed - the files asked per commit.
//
// @implements TC_24@1.1.1
func Test_GetCommitsWithFiles(t *testing.T) {

	client, seen := github(t, map[string]string{
		"/repos/o/r/commits?sha=main": `[{"sha": "c2", "commit": {"author": {"name": "B", "email": "b@x", "date": "2026-12-02T00:00:00Z"}}},` +
			`{"sha": "c1", "commit": {"author": {"name": "A", "email": "a@x", "date": "2026-12-01T00:00:00Z"}}}]`,
		"/repos/o/r/commits/c2": `{"sha": "c2", "files": [{"filename": "b.yaml"}]}`,
		"/repos/o/r/commits/c1": `{"sha": "c1", "files": [{"filename": "a.yaml"}, {"filename": "c.yaml"}]}`,
	}, nil)
	commits, err := client.GetCommitsWithFiles("o", "r", "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 2 || commits[0].Sha != "c2" || commits[0].Commit.Author.Name != "B" ||
		commits[0].Commit.Author.Date.IsZero() || len(commits[0].Files) != 1 || len(commits[1].Files) != 2 {
		t.Errorf("commits %+v", commits)
	}
	if len(*seen) != 3 {
		t.Errorf("asked %v", *seen)
	}
}

// The authors of the commits of a branch, each once.
//
// @implements TC_25@1.1.1
func Test_GetCommitAuthors_EachOnce(t *testing.T) {

	client, _ := github(t, map[string]string{
		"/repos/o/r/commits?sha=": `[{"sha": "c3", "commit": {"author": {"name": "A", "email": "a@x"}}},` +
			`{"sha": "c2", "commit": {"author": {"name": "B", "email": "b@x"}}},` +
			`{"sha": "c1", "commit": {"author": {"name": "A", "email": "a@x"}}}]`,
	}, nil)
	authors, err := client.GetCommitAuthors("o", "r", "")
	if err != nil || len(authors) != 2 || authors[0].Name != "A" || authors[1].Email != "b@x" {
		t.Errorf("authors %+v, %v", authors, err)
	}
}

// Listing and fetching send the system only requests that read: every
// request it receives is a GET.
//
// @implements TC_7@1.1.1
func Test_EveryRequestIsAGet(t *testing.T) {

	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		switch {
		case strings.Contains(r.URL.Path, "/contents/"):
			w.Header().Set("Content-Type", "application/vnd.github.raw+json")
			_, _ = w.Write([]byte("a: 1"))
		case strings.Contains(r.URL.Path, "/git/"):
			_, _ = w.Write([]byte(`{}`))
		default:
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer server.Close()
	client := NewGithubClient(server.URL, "", "user", "token", false, false)

	for name, call := range map[string]func() error{
		"GetOrganizations": func() error { _, err := client.GetOrganizations(true); return err },
		"GetRepositories":  func() error { _, err := client.GetRepositories("o", "organization", true); return err },
		"GetBranches":      func() error { _, err := client.GetBranches("o", "r", true); return err },
		"GetTags":          func() error { _, err := client.GetTags("o", "r", true); return err },
		"GetCommits":       func() error { _, err := client.GetCommits("o", "r", "main", true); return err },
		"GetTree":          func() error { _, err := client.GetTree("o", "r", "t1"); return err },
		"GetBlob":          func() error { _, err := client.GetBlob("o", "r", "b1"); return err },
		"GetContent":       func() error { _, err := client.GetContent("o", "r", "main", "a.yaml"); return err },
	} {
		if err := call(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(methods) != 8 {
		t.Errorf("%d requests, want 8: %v", len(methods), methods)
	}
	for _, method := range methods {
		if method != http.MethodGet {
			t.Errorf("a request %s, want only GET: %v", method, methods)
		}
	}
}

// answering serves the statuses in turn, the last one for every request
// after, sets the cookie session=s1 with every 200, and keeps when each
// request arrived and the cookies it carried.
func answering(t *testing.T, statuses ...int) (*Client, *[]time.Time, *[]string) {
	t.Helper()

	var arrived []time.Time
	var cookies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrived = append(arrived, time.Now())
		cookies = append(cookies, r.Header.Get("Cookie"))
		status := statuses[min(len(arrived), len(statuses))-1]
		if status == http.StatusOK {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "s1", HttpOnly: true, Secure: true,
				SameSite: http.SameSiteStrictMode})
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"sha": "b` + strconv.Itoa(len(arrived)) + `"}`))
	}))
	t.Cleanup(server.Close)
	return NewGithubClient(server.URL, "", "user", "token", false, false), &arrived, &cookies
}

// A request the system answers with 503 twice is asked again, one second
// after the first answer and two after the second, and the third answer is
// the one handed back.
//
// @implements TC_9@1.1.1
func Test_A503IsAskedAgain(t *testing.T) {

	client, arrived, _ := answering(t, http.StatusServiceUnavailable, http.StatusServiceUnavailable, http.StatusOK)
	blob, err := client.GetBlob("o", "r", "b1")
	if err != nil || blob.Sha != "b3" {
		t.Fatalf("GetBlob = %+v, %v; want the answer of the third request", blob, err)
	}
	if len(*arrived) != 3 {
		t.Fatalf("%d requests, want 3", len(*arrived))
	}
	for i, want := range []time.Duration{time.Second, 2 * time.Second} {
		if waited := (*arrived)[i+1].Sub((*arrived)[i]); waited < want || waited > want+time.Second {
			t.Errorf("request %d asked %v after the one before, want %v", i+2, waited, want)
		}
	}
}

// A request the system answers with 401 three times is an error with that
// status, after three requests in all.
//
// @implements TC_10@1.1.1
func Test_A401ThreeTimesIsAnError(t *testing.T) {

	client, arrived, _ := answering(t, http.StatusUnauthorized)
	if _, err := client.GetBlob("o", "r", "b1"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("GetBlob of three 401: %v, want an error with the status 401", err)
	}
	if len(*arrived) != 3 {
		t.Errorf("%d requests, want 3", len(*arrived))
	}
}

// A request the system answers with 404 is an error with that status, and
// is not asked again.
//
// @implements TC_11@1.1.1
func Test_A404IsNotAskedAgain(t *testing.T) {

	client, arrived, _ := answering(t, http.StatusNotFound)
	if _, err := client.GetBlob("o", "r", "b1"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("GetBlob of a 404: %v, want an error with the status 404", err)
	}
	if len(*arrived) != 1 {
		t.Errorf("%d requests, want 1", len(*arrived))
	}
}

// The cookie an answer sets goes with the next request; a request asked
// again after a 503 goes without it.
//
// @implements TC_30@1.1.1, TC_31@1.1.1
func Test_TheCookiesSetGoWithTheNextRequestOnly(t *testing.T) {

	client, _, cookies := answering(t, http.StatusOK, http.StatusOK, http.StatusServiceUnavailable, http.StatusOK)
	for i := 0; i < 3; i++ {
		if _, err := client.GetBlob("o", "r", "b1"); err != nil {
			t.Fatal(err)
		}
	}
	// the first answer sets session=s1, the second request carries it, and
	// so does the third, answered 503; asked again as the fourth, without it
	want := []string{"", "session=s1", "session=s1", ""}
	if strings.Join(*cookies, "|") != strings.Join(want, "|") {
		t.Errorf("cookies %q, want %q", *cookies, want)
	}
}

// The repositories of an organization are those of every page, each once.
//
// @implements TC_17@1.1.1
func Test_GetRepositories_OfEveryPage(t *testing.T) {

	client, _ := github(t, map[string]string{
		"/orgs/o/repos":        `[{"name": "a"}]`,
		"/orgs/o/repos?page=2": `[{"name": "b"}]`,
	}, map[string]string{"/orgs/o/repos": "/orgs/o/repos?page=2"})
	repos, err := client.GetRepositories("o", "organization", true)
	if err != nil || len(repos) != 2 || repos[0].Name != "a" || repos[1].Name != "b" {
		t.Errorf("GetRepositories = %+v, %v; want a and b", repos, err)
	}
}

// The repositories of a user are asked for the user, not for an
// organization.
//
// @implements TC_29@1.1.1
func Test_GetRepositories_OfAUser(t *testing.T) {

	client, seen := github(t, map[string]string{"/users/u/repos": `[{"name": "a"}, {"name": "b"}]`}, nil)
	repos, err := client.GetRepositories("u", "user", true)
	if err != nil || len(repos) != 2 {
		t.Errorf("GetRepositories = %+v, %v; want a and b", repos, err)
	}
	if len(*seen) != 1 || (*seen)[0] != "/users/u/repos" {
		t.Errorf("asked %v, want /users/u/repos", *seen)
	}
}

// The branches of a repository are those of every page, each once.
//
// @implements TC_18@1.1.1
func Test_GetBranches_OfEveryPage(t *testing.T) {

	client, _ := github(t, map[string]string{
		"/repos/o/r/branches":        `[{"name": "main"}]`,
		"/repos/o/r/branches?page=2": `[{"name": "dev"}]`,
	}, map[string]string{"/repos/o/r/branches": "/repos/o/r/branches?page=2"})
	branches, err := client.GetBranches("o", "r", true)
	if err != nil || len(branches) != 2 || branches[0].Name != "main" || branches[1].Name != "dev" {
		t.Errorf("GetBranches = %+v, %v; want main and dev", branches, err)
	}
}

// The tags of a repository, each with its name.
//
// @implements TC_19@1.1.1
func Test_GetTags_EachWithItsName(t *testing.T) {

	client, _ := github(t, map[string]string{
		"/repos/o/r/tags": `[{"name": "T046.1", "commit": {"sha": "c2"}}, {"name": "T046.0", "commit": {"sha": "c1"}}]`,
	}, nil)
	tags, err := client.GetTags("o", "r", true)
	if err != nil || len(tags) != 2 || tags[0].Name != "T046.1" || tags[1].Name != "T046.0" {
		t.Errorf("GetTags = %+v, %v; want T046.1 and T046.0", tags, err)
	}
}

// A server whose certificate no trusted authority signed is an error of the
// certificate, unless the access asks to skip the check: then its answer.
//
// @implements TC_32@1.1.1, TC_33@1.1.1
func Test_TheCertificateIsChecked(t *testing.T) {

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"login": "treporting"}]`))
	}))
	defer server.Close()

	orgs, err := NewGithubClient(server.URL, "", "user", "token", false, false).GetOrganizations(true)
	if err == nil || !strings.Contains(err.Error(), "certificate") || len(orgs) != 0 {
		t.Errorf("a certificate not trusted, checked: %+v, %v; want an error of the certificate", orgs, err)
	}
	orgs, err = NewGithubClient(server.URL, "", "user", "token", false, true).GetOrganizations(true)
	if err != nil || len(orgs) != 1 || orgs[0].Login != "treporting" {
		t.Errorf("a certificate not trusted, check skipped: %+v, %v; want the answer", orgs, err)
	}
}
