package routers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	confluence "github.com/treporting/connector/confluence/client"
	model "github.com/treporting/connector/reporter/model"
)

// confluenceOf is the system a request names and its client, its calls
// bounded as every outbound call here; false where it names none.
func confluenceOf(c *fiber.Ctx) (model.System, *confluence.Confluence, bool) {
	systemId, _ := strconv.Atoi(c.Query("systemId"))
	system, found := model.GetSystem(systemId)
	if !found {
		return system, nil, false
	}
	client := confluence.NewConfluenceClient(system.UrlBase, system.Username, system.Password, false, false)
	boundOutbound(client.Client)
	return system, client, true
}

// swagger:operation Get /confluence/spaces confluence getConfluenceSpaces
// The spaces of a confluence system, each with its key and its name.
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
// @implements SR_1@1.2.1
func GetConfluenceSpaces(c *fiber.Ctx) error {
	system, client, found := confluenceOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	spaces, err := client.GetSpaces()
	return answerFromSystem(c, system.Name, orEmpty(spaces), err)
}

// ConfluencePageRow is a page of a space as a row: its path of page titles
// from the top of the space down to it, and its version.
type ConfluencePageRow struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Path    string    `json:"path"`
	Version int       `json:"version"`
	When    time.Time `json:"when"`
	Author  string    `json:"author"`
}

// swagger:operation Get /confluence/pages confluence getConfluencePages
// The pages of a confluence space, each with its path of page titles from the top of the space, its version, the date of that version and who made it.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: space
//     in: query
//     description: the space, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: success - the pages, in the order of the tree of the space; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_4@1.2.1
func GetConfluencePages(c *fiber.Ctx) error {
	system, client, found := confluenceOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	rows := []ConfluencePageRow{}
	var walk func(pages []*confluence.ConfluencePage, above []string)
	walk = func(pages []*confluence.ConfluencePage, above []string) {
		for _, page := range pages {
			path := append(append([]string{}, above...), page.Title)
			rows = append(rows, ConfluencePageRow{ID: page.ID, Title: page.Title, Path: strings.Join(path, "/"),
				Version: page.Version.Number, When: page.Version.When, Author: page.Version.By.DisplayName})
			walk(page.Children, path)
		}
	}
	tree, err := client.GetPageTree(c.Query("space"))
	if err != nil {
		return answerFromSystem(c, system.Name, nil, err)
	}
	walk(tree, nil)
	return answerFromSystem(c, system.Name, rows, nil)
}
