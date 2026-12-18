package routers

import (
	"github.com/gofiber/fiber/v2"
)

// swagger:operation Get /health health getHealth
// Whether the reporter is up.
// ---
// responses:
//
//	'200':
//	  description: {"status": "UP"}
func HealthGET(c *fiber.Ctx) error {
	return c.Status(200).JSON(fiber.Map{
		"status": "UP",
	})
}
