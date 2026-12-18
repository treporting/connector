package routers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	jfrog "github.com/treporting/connector/jfrog/client"
	model "github.com/treporting/connector/reporter/model"
)

// jfrogClientOf is the client of a system, its calls bounded as every
// outbound call here.
func jfrogClientOf(system model.System) *jfrog.Client {
	client := jfrog.NewClient(system.UrlBase, system.UrlRoot, system.Username, system.Password, false, false)
	boundOutbound(client.Client)
	return client
}

// swagger:operation Get /jfrog/repositories jfrog getJfrogRepositories
// The repositories of a jfrog system, each with its key, its kind and its package type.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//
// responses:
//
//	'200':
//	  description: success - what the system answers, as json; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_2@1.2.1
func GetJfrogRepositories(c *fiber.Ctx) error {

	systemId, _ := strconv.Atoi(c.Query("systemId"))
	thisSystem, found := model.GetSystem(systemId)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	repositories, err := jfrogClientOf(thisSystem).GetRepositories()
	return answerFromSystem(c, thisSystem.Name, repositories, err)
}

// swagger:operation Get /jfrog/items jfrog getJfrogItems
// The folders and files directly below a folder of a jfrog repository, each with its path, whether it is a folder, the date of its last change and who made it.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: repository
//     in: query
//     description: the repository, by its key
//     type: string
//   - name: path
//     in: query
//     description: the folder below the repository, e.g. library/1.2.3; none for the repository itself
//     type: string
//
// responses:
//
//	'200':
//	  description: success - the folders and files, each with its path from the repository on; the text "no system" where systemId names none
//	'400':
//	  description: no repository is named
//	'502':
//	  description: the system did not answer, or answered with an error
//
//	One folder at a time, as the system lists it with GET: a search of the
//	whole repository, AQL, is a POST, and the connector sends the system
//	GET requests only. Each item is one more request for its date and who
//	changed it, so a folder of many items may spend the budget of a handler.
//
// @implements SR_4@1.2.1
func GetJfrogItems(c *fiber.Ctx) error {

	systemId, _ := strconv.Atoi(c.Query("systemId"))
	repository := strings.Trim(c.Query("repository"), "/")
	thisSystem, found := model.GetSystem(systemId)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	if repository == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "no repository named"})
	}
	folder := repository
	if path := strings.Trim(c.Query("path"), "/"); path != "" {
		folder += "/" + path
	}
	items, err := jfrogClientOf(thisSystem).GetChildren(folder)
	return answerFromSystem(c, thisSystem.Name, items, err)
}
