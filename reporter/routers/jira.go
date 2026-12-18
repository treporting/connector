package routers

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"

	jira "github.com/treporting/connector/jira/client"
	model "github.com/treporting/connector/reporter/model"
)

// jiraOf is the system a request names and its client, its calls bounded as
// every outbound call here; false where it names none.
func jiraOf(c *fiber.Ctx) (model.System, *jira.Jira, bool) {
	systemId, _ := strconv.Atoi(c.Query("systemId"))
	system, found := model.GetSystem(systemId)
	if !found {
		return system, nil, false
	}
	client := jira.NewJiraClient(system.UrlBase, system.Username, system.Password, false, false)
	boundOutbound(client.Client)
	return system, client, true
}

// swagger:operation Get /jira/projects jira getJiraProjects
// The projects of a jira system, each with its id, its key and its name.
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
func GetJiraProjects(c *fiber.Ctx) error {
	system, client, found := jiraOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	projects := client.GetProjects()
	return answerFromSystem(c, system.Name, orEmpty(projects), client.LastError)
}

// swagger:operation Get /jira/versions jira getJiraVersions
// The versions of a jira project, each with its id, its name, its release date and whether it is released, oldest first.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: project
//     in: query
//     description: the project, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: success - what the system answers, as json; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_3@1.2.1
func GetJiraVersions(c *fiber.Ctx) error {
	system, client, found := jiraOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	versions := client.GetVersions(c.Query("project"))
	return answerFromSystem(c, system.Name, orEmpty(versions), client.LastError)
}

// swagger:operation Get /jira/components jira getJiraComponents
// The components of a jira project, each with its id, its name, its description, whether it is archived and its assignee.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: project
//     in: query
//     description: the project, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: success - what the system answers, as json; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
func GetJiraComponents(c *fiber.Ctx) error {
	system, client, found := jiraOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	components := client.GetComponents(c.Query("project"))
	return answerFromSystem(c, system.Name, orEmpty(components), client.LastError)
}

// swagger:operation Get /jira/issues jira getJiraIssues
// The issues of a jira project fixed in a version, each with its key, its type, its summary and the date of its last change.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: project
//     in: query
//     description: the project, by its key
//     type: string
//   - name: version
//     in: query
//     description: the version the issues are fixed in, by its name or its id
//     type: string
//
// responses:
//
//	'200':
//	  description: success - what the system answers, as json; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
func GetJiraIssues(c *fiber.Ctx) error {
	system, client, found := jiraOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	issues := client.GetIssuesByVersion(c.Query("project"), c.Query("version"))
	return answerFromSystem(c, system.Name, orEmpty(issues), client.LastError)
}
