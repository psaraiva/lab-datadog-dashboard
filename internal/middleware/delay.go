package middleware

import (
	"math/rand"
	"time"

	"github.com/gofiber/fiber/v2"
)

// DelayMiddleware simulates application processing time (e.g. business logic,
// DB queries, cache lookups) by sleeping a random duration before the handler.
// Range: 50ms – 900ms.
func DelayMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		time.Sleep(time.Duration(50+rand.Intn(851)) * time.Millisecond)
		return c.Next()
	}
}
