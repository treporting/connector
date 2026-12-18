// Package contains the methods invoked by router building the REST-API.
package routers

import (
	"github.com/gofiber/fiber/v2"
)

// NotFoundError answers an unknown route.
//
//	A short text and no path. It is the last thing registered, so it also
//	answers a mistyped api path, and what it sends goes to a caller.
func NotFoundError(c *fiber.Ctx) error {
	return c.Status(404).SendString("unknown route")
}
