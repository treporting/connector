package routers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp/packet"
	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/connector/reporter/model"
)

// GET /system as a page asks it for its status band
func askSystem(t *testing.T, query string) (int, map[string]any) {
	t.Helper()
	saved := model.Systems.List
	model.Systems.List = []model.System{{ID: 7, System: "SVN", Name: "motor",
		UrlBase: "https://svn.example.com/repos/motor", UrlRoot: "/trunk",
		Email: "someone@example.com", Username: "user", Password: "word", Keys: "k"}}
	t.Cleanup(func() { model.Systems.List = saved })

	router := fiber.New()
	router.Get("/system", GetSystem)
	resp, err := router.Test(httptest.NewRequest(http.MethodGet, "/system"+query, nil))
	if err != nil {
		t.Fatalf("GET /system error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("answered no json: %v: %s", err, body)
	}
	return resp.StatusCode, got
}

// the type and the urls of the system, and nothing of who reads it
//
// @verifies SR_10@1.1.1
func Test_System_IsItsTypeAndItsUrlsOnly(t *testing.T) {
	status, got := askSystem(t, "?systemId=7")
	want := map[string]any{"id": float64(7), "system": "SVN",
		"urlBase": "https://svn.example.com/repos/motor", "urlRoot": "/trunk"}
	if status != 200 || len(got) != len(want) {
		t.Fatalf("%d %v, want %v", status, got, want)
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s = %v, want %v", key, got[key], value)
		}
	}
}

// an id no system has is said as such
//
// @verifies SR_10@1.1.1
func Test_System_UnknownIsNotFound(t *testing.T) {
	status, got := askSystem(t, "?systemId=8")
	if status != 404 || got["error"] != "no system 8" {
		t.Errorf("%d %v, want 404 and no system 8", status, got)
	}
}

// sendSystem sends a request with a system encrypted, as the viewer does,
// and answers the status and the body.
func sendSystem(t *testing.T, router *fiber.App, method, route string, body []byte) (int, []byte) {
	t.Helper()

	resp, err := router.Test(httptest.NewRequest(method, route, bytes.NewReader(body)), 10000)
	if err != nil {
		t.Fatalf("%s %s error = %v", method, route, err)
	}
	defer func() { _ = resp.Body.Close() }()
	answer, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, answer
}

// a system added with its kind, its address and its access is answered
// with them and without its password, added once only, and removed by its
// number
//
// @verifies SR_9@1.1.1, SR_10@1.1.1, SR_11@1.1.1
func Test_Systems_AddedAnsweredRemoved(t *testing.T) {

	savedList, savedPass, savedLast := model.Systems.List, model.PgpPassword, model.Systems.LastUsedSystemID
	t.Cleanup(func() {
		model.Systems.List, model.PgpPassword, model.Systems.LastUsedSystemID = savedList, savedPass, savedLast
	})
	model.Systems.List, model.Systems.LastUsedSystemID = nil, 0
	model.PgpPassword = []byte("passphrase of the test")
	t.Chdir(t.TempDir())
	config := &packet.Config{DefaultCipher: packet.CipherAES256}

	router := fiber.New()
	router.Put("/systems", AddSystem)
	router.Get("/systems", GetSystems)
	router.Delete("/systems", DeleteSystem)

	//nolint:gosec // G117: the system of the test, encrypted below as the viewer sends it
	plain, _ := json.Marshal(model.System{System: "GITHUB", Name: "code", UrlBase: "https://github.example.com", UrlRoot: "/api/v3",
		Username: "someone", Password: "word-of-the-test"})
	encrypted, err := model.Encrypt(plain, model.PgpPassword, config)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"new system added", "system already exists"} {
		if status, body := sendSystem(t, router, http.MethodPut, "/systems", encrypted); status != 200 || !strings.Contains(string(body), want) {
			t.Errorf("PUT: %d %s, want %s", status, body, want)
		}
	}

	status, body := sendSystem(t, router, http.MethodGet, "/systems", nil)
	decrypted, err := model.Decrypt(body, model.PgpPassword, config)
	if status != 200 || err != nil {
		t.Fatalf("GET: %d %v %s", status, err, body)
	}
	var systems []model.System
	if err := json.Unmarshal(decrypted, &systems); err != nil {
		t.Fatal(err)
	}
	if len(systems) != 1 || systems[0].ID != 1 || systems[0].System != "GITHUB" || systems[0].UrlBase != "https://github.example.com" ||
		systems[0].Username != "someone" || systems[0].Password != "" {
		t.Errorf("GET: %+v, want the one system with its kind and address, without its password", systems)
	}

	if status, _ := sendSystem(t, router, http.MethodDelete, "/systems?systemId=1", nil); status != 200 || len(model.Systems.List) != 0 {
		t.Errorf("DELETE: %d, %d systems left", status, len(model.Systems.List))
	}
}

// a system kept is changed by its number: what it was added with, but not
// its kind; a password left empty keeps the one kept, and a number no
// system has is said as such
//
// @verifies SR_14@1.1.1
func Test_Systems_Changed(t *testing.T) {

	savedList, savedPass, savedLast := model.Systems.List, model.PgpPassword, model.Systems.LastUsedSystemID
	t.Cleanup(func() {
		model.Systems.List, model.PgpPassword, model.Systems.LastUsedSystemID = savedList, savedPass, savedLast
	})
	model.Systems.List = []model.System{{ID: 3, System: "GITHUB", Name: "code", UrlBase: "https://github.com",
		Username: "someone", Password: "word-of-the-test"}}
	model.PgpPassword = []byte("passphrase of the test")
	t.Chdir(t.TempDir())
	config := &packet.Config{DefaultCipher: packet.CipherAES256}
	router := fiber.New()
	router.Patch("/systems", ChangeSystem)
	encrypted := func(system model.System) []byte {
		//nolint:gosec // G117: the system of the test, encrypted as the viewer sends it
		plain, _ := json.Marshal(system)
		body, err := model.Encrypt(plain, model.PgpPassword, config)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}

	status, body := sendSystem(t, router, http.MethodPatch, "/systems?systemId=3",
		encrypted(model.System{System: "GITHUB", Name: "code", UrlBase: "https://api.github.com", Username: "someone"}))
	if status != 200 || !strings.Contains(string(body), "system changed") {
		t.Fatalf("PATCH: %d %s", status, body)
	}
	got := model.Systems.List[0]
	if got.ID != 3 || got.UrlBase != "https://api.github.com" || got.Password != "word-of-the-test" {
		t.Errorf("changed to %+v, want the new address and the password kept", got)
	}

	status, _ = sendSystem(t, router, http.MethodPatch, "/systems?systemId=3",
		encrypted(model.System{System: "GITHUB", UrlBase: "https://api.github.com", Password: "a-new-token"}))
	if status != 200 || model.Systems.List[0].Password != "a-new-token" {
		t.Errorf("PATCH with a password: %d, %q", status, model.Systems.List[0].Password)
	}

	for _, c := range []struct {
		route  string
		system string
		want   int
	}{
		{"/systems?systemId=3", "SVN", http.StatusBadRequest},
		{"/systems?systemId=9", "GITHUB", http.StatusNotFound},
	} {
		if status, body := sendSystem(t, router, http.MethodPatch, c.route, encrypted(model.System{System: c.system})); status != c.want {
			t.Errorf("PATCH %s as %s: %d %s, want %d", c.route, c.system, status, body, c.want)
		}
	}
	if model.Systems.List[0].System != "GITHUB" {
		t.Errorf("the kind became %s", model.Systems.List[0].System)
	}
}

// the test of a system being changed takes the password kept where none is
// entered, and the one entered where there is one
//
// @verifies SR_14@1.1.1
func Test_Connect_ThePasswordKept(t *testing.T) {

	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{"version": "10.3.0"}`))
	}))
	defer server.Close()
	savedList, savedPass := model.Systems.List, model.PgpPassword
	t.Cleanup(func() { model.Systems.List, model.PgpPassword = savedList, savedPass })
	model.Systems.List = []model.System{{ID: 4, System: "JIRA", UrlBase: server.URL, Username: "someone", Password: "kept"}}
	model.PgpPassword = []byte("passphrase of the test")
	router := fiber.New()
	router.Post("/connect", GetStatus)

	for _, password := range []string{"", "entered"} {
		//nolint:gosec // G117: the system of the test, encrypted as the viewer sends it
		plain, _ := json.Marshal(model.System{System: "JIRA", UrlBase: server.URL, Username: "someone", Password: password})
		body, _ := model.Encrypt(plain, model.PgpPassword, &packet.Config{DefaultCipher: packet.CipherAES256})
		if status, answer := sendSystem(t, router, http.MethodPost, "/connect?systemId=4", body); status != 200 || !strings.Contains(string(answer), `"ok"`) {
			t.Errorf("connect with %q: %d %s", password, status, answer)
		}
	}
	want := []string{"Basic " + base64.StdEncoding.EncodeToString([]byte("someone:kept")),
		"Basic " + base64.StdEncoding.EncodeToString([]byte("someone:entered"))}
	if len(asked) != 2 || asked[0] != want[0] || asked[1] != want[1] {
		t.Errorf("asked with %v, want %v", asked, want)
	}
}
