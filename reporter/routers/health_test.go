//go:build unit

package routers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

//
// api test for the health endpoint.
//
// The service runs on fiber, so the handler is driven through app.Test
// instead of the http.Handler interface gin offered.
//

func TestHealth(t *testing.T) {

	router := fiber.New()
	router.Get("/health", HealthGET)

	resp, err := router.Test(httptest.NewRequest(http.MethodGet, "/health", nil), 10000)
	if err != nil {
		t.Fatalf("GET /health error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("You received a %v error.", resp.StatusCode)
	}
}
