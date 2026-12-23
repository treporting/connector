//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// the version answers the service and what the build stamped, "unknown"
// where it stamped nothing - also where a flag stamped the empty string
func Test_Version_AnswersWhatTheBuildStamped(t *testing.T) {
	for _, stamp := range []struct{ revision, built, wantRevision, wantBuilt string }{
		{"abc1234", "2026-12-15T10:00Z", "abc1234", "2026-12-15T10:00Z"},
		{"", "", "unknown", "unknown"},
	} {
		revision, built = stamp.revision, stamp.built

		router := fiber.New()
		router.Get("/version", GetVersion)
		resp, err := router.Test(httptest.NewRequest(http.MethodGet, "/version", nil), 10000)
		if err != nil {
			t.Fatalf("GET /version error = %v", err)
		}
		var got buildInfo
		err = json.NewDecoder(resp.Body).Decode(&got)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatalf("GET /version answered no json: %v", err)
		}
		want := buildInfo{Service: "reporter-connector", Revision: stamp.wantRevision, Built: stamp.wantBuilt}
		if got != want {
			t.Errorf("stamped %q, %q: got %+v, want %+v", stamp.revision, stamp.built, got, want)
		}
	}
	revision, built = "unknown", "unknown"
}
