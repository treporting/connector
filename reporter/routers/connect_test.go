package routers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp/packet"
	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/connector/reporter/model"
)

// a github system is connected to - the selection of the viewer offers it -
// and answers "ok", which is what enables the add button
//
// @verifies SR_12@1.1.1
func Test_Connect_AGithubSystemAnswersOk(t *testing.T) {
	githubServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/user" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("server", "GitHub.com")
		_, _ = w.Write([]byte(`{"login": "someone"}`))
	}))
	defer githubServer.Close()

	got := connect(t, model.System{System: "GITHUB", Name: "GITHUB", UrlBase: githubServer.URL, UrlRoot: "/api/v3", Password: "token"})
	if got["status"] != "ok" {
		t.Errorf("status = %v, want ok; answer %v", got["status"], got)
	}
}

// a system this does not know says which system it is, not the name it
// was given
//
// @verifies SR_12@1.1.1
func Test_Connect_AnUnknownSystemIsNamedBySystem(t *testing.T) {
	got := connect(t, model.System{System: "CODEBEAMER", Name: "SVN"})
	if want := "connect CODEBEAMER : not implemented yet"; got["status"] != want {
		t.Errorf("status = %v, want %q", got["status"], want)
	}
}

// connect posts the system encrypted, as the viewer does, and answers the json
func connect(t *testing.T, system model.System) map[string]any {
	t.Helper()
	saved := model.PgpPassword
	model.PgpPassword = []byte("test")
	defer func() { model.PgpPassword = saved }()

	//nolint:gosec // G117: the system of the test, encrypted below as the viewer sends it
	plain, err := json.Marshal(system)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := model.Encrypt(plain, model.PgpPassword, &packet.Config{DefaultCipher: packet.CipherAES256})
	if err != nil {
		t.Fatal(err)
	}

	router := fiber.New()
	router.Post("/connect", GetStatus)
	resp, err := router.Test(httptest.NewRequest(http.MethodPost, "/connect", bytes.NewReader(encrypted)), 10000)
	if err != nil {
		t.Fatalf("POST /connect error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var got map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("POST /connect answered no json: %v", err)
	}
	return got
}

// a system that cannot be reached is said so, and why not, for every kind:
// a server that refuses the access names its status, one that is not there
// what the network said
//
// @verifies SR_12@1.1.1
func Test_Connect_WhyASystemCannotBeReached(t *testing.T) {
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message": "Bad credentials"}`))
	}))
	defer refusing.Close()
	gone := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	goneURL := gone.URL
	gone.Close()

	for _, kind := range []struct{ system, root string }{{"SVN", "/repos/motor"}, {"GITHUB", "/api/v3"}, {"JFROG", "/artifactory"},
		{"BITBUCKET", "/rest/api/1.0"}, {"CONFLUENCE", ""}, {"JIRA", ""}} {
		for url, want := range map[string]string{refusing.URL: "401", goneURL: "127.0.0.1"} {
			got := connect(t, model.System{System: kind.system, Name: kind.system, UrlBase: url, UrlRoot: kind.root, Username: "user", Password: "word"})
			reason, _ := got["reason"].(string)
			if got["status"] != "connection error" || !strings.Contains(reason, want) {
				t.Errorf("%s at %s: %v, want connection error and why, with %s", kind.system, url, got, want)
			}
		}
	}
}

// a request that is no system encrypted with the passphrase is said so, and
// why not
//
// @verifies SR_12@1.1.1
func Test_Connect_ARequestItCannotRead(t *testing.T) {
	router := fiber.New()
	router.Post("/connect", GetStatus)
	resp, err := router.Test(httptest.NewRequest(http.MethodPost, "/connect", strings.NewReader("no system")), 10000)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var got map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "error on decoding request" || got["reason"] == "" || got["reason"] == nil {
		t.Errorf("%v, want the error and why", got)
	}
}

// a bitbucket, a confluence and a jira system are connected to, and answer
// "ok" with the versions they answer with
//
// @verifies SR_12@1.1.1
func Test_Connect_BitbucketConfluenceJiraAnswerOk(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rest/api/1.0/application-properties":
			_, _ = w.Write([]byte(`{"version": "8.19.1", "displayName": "Bitbucket"}`))
		case "/wiki/rest/applinks/1.0/manifest":
			_, _ = w.Write([]byte(`<manifest><name>Confluence</name><version>8.5.4</version></manifest>`))
		case "/rest/api/2/serverInfo":
			_, _ = w.Write([]byte(`{"version": "9.12.2"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	for _, system := range []model.System{
		{System: "BITBUCKET", UrlBase: server.URL, UrlRoot: "/rest/api/1.0"},
		{System: "CONFLUENCE", UrlBase: server.URL + "/wiki"},
		{System: "JIRA", UrlBase: server.URL},
	} {
		system.Name, system.Username, system.Password = system.System, "user", "token"
		if got := connect(t, system); got["status"] != "ok" || got["version"] == "" {
			t.Errorf("%s: %v, want ok and the version", system.System, got)
		}
	}
}
