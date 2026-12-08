package middlewares

import (
	"mini-advertisement-api/pkg/dtos"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

func RateLimiter(maxLimit int, expiration time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        maxLimit,
		Expiration: expiration,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(http.StatusTooManyRequests).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "too many request data",
			})
		},
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP()
		},
	})
}
