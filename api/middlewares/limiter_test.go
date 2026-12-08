package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func TestRateLimiterBlocksRequestsAfterLimit(t *testing.T) {
	app := fiber.New()
	app.Post("/", RateLimiter(1, time.Minute), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusNoContent)
	})

	for i, wantStatus := range []int{http.StatusNoContent, http.StatusTooManyRequests} {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request %d failed: %v", i+1, err)
		}
		resp.Body.Close()

		if resp.StatusCode != wantStatus {
			t.Errorf("request %d: got status %d, want %d", i+1, resp.StatusCode, wantStatus)
		}
	}
}
