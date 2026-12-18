package routers

import (
	"github.com/gofiber/fiber/v2"
)

// what the build stamped into this binary
//
//	Set at link time: go build -ldflags "-X github.com/treporting/connector/reporter/routers.revision=... -X ...built=..."
//	Both default to "unknown" rather than to the empty string, so a build that
//	forgot the flags says so; the viewer leaves an empty value out.
//
//	The build passes them; where it runs, .git may not be there to read.
var (
	revision = "unknown"
	built    = "unknown"
)

// stamped is a value the build stamped, "unknown" where it stamped nothing
//
//	-X with an empty value - a REVISION= - stamps the empty string over the
//	defaults above.
func stamped(value string) string {
	if value == "" {
		return "unknown"
	}
	return value
}

// the build, as this service knows it
// swagger:model
type buildInfo struct {
	Service  string `json:"service"`
	Revision string `json:"revision"`
	Built    string `json:"built"`
}

// the name this service answers under, in the route and in the startup line
const service = "reporter-connector"

// BuildLine is what the service logs about itself when it starts, out of the
// same two values the route answers.
func BuildLine() string {
	return service + " " + stamped(revision) + ", built " + stamped(built)
}

// swagger:operation Get /version version getVersion
// Get the revision and the build time of this service.
// ---
// responses:
//
//	'200':
//	  description: the revision this binary was built from, and when
//	  schema:
//	    "$ref": "#/definitions/buildInfo"
func GetVersion(c *fiber.Ctx) error {
	return c.Status(200).JSON(buildInfo{
		Service:  service,
		Revision: stamped(revision),
		Built:    stamped(built),
	})
}
