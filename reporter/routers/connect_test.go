package routers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
