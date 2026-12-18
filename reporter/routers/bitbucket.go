package routers

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"

	bitbucket "github.com/treporting/connector/bitbucket/client"
	model "github.com/treporting/connector/reporter/model"
)

// commitsOfABranch is how many commits of a branch a page shows, the newest.
const commitsOfABranch = 100

// bitbucketOf is the system a request names and its client, its calls
// bounded as every outbound call here; false where it names none.
func bitbucketOf(c *fiber.Ctx) (model.System, *bitbucket.Bitbucket, bool) {
	systemId, _ := strconv.Atoi(c.Query("systemId"))
	system, found := model.GetSystem(systemId)
	if !found {
		return system, nil, false
	}
	client := bitbucket.NewBitbucketClient(system.UrlBase, system.UrlRoot, system.Username, system.Password, false, false)
	boundOutbound(client.Client)
	return system, client, true
}

// swagger:operation Get /bitbucket/projects bitbucket getBitbucketProjects
// The projects of a bitbucket data center, or the workspaces of bitbucket cloud, each with its key and its name.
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
func GetBitbucketProjects(c *fiber.Ctx) error {
	system, client, found := bitbucketOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	projects := client.GetProjects()
	return answerFromSystem(c, system.Name, orEmpty(projects), client.LastError)
}

// swagger:operation Get /bitbucket/repositories bitbucket getBitbucketRepositories
// The repositories of a bitbucket project or workspace, each with its slug and its name.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: project
//     in: query
//     description: the project or the workspace, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: success - what the system answers, as json; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_2@1.2.1
func GetBitbucketRepositories(c *fiber.Ctx) error {
	system, client, found := bitbucketOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	repositories := client.GetRepositories(c.Query("project"))
	return answerFromSystem(c, system.Name, orEmpty(repositories), client.LastError)
}

// swagger:operation Get /bitbucket/branches bitbucket getBitbucketBranches
// The branches of a bitbucket repository, each with the commit it points to.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: project
//     in: query
//     description: the project or the workspace, by its key
//     type: string
//   - name: repository
//     in: query
//     description: the repository, by its slug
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
func GetBitbucketBranches(c *fiber.Ctx) error {
	system, client, found := bitbucketOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	branches := client.GetBranches(c.Query("project"), c.Query("repository"))
	return answerFromSystem(c, system.Name, orEmpty(branches), client.LastError)
}

// swagger:operation Get /bitbucket/tags bitbucket getBitbucketTags
// The tags of a bitbucket repository, each with the commit it names and the date of that commit, oldest first.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: project
//     in: query
//     description: the project or the workspace, by its key
//     type: string
//   - name: repository
//     in: query
//     description: the repository, by its slug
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
func GetBitbucketTags(c *fiber.Ctx) error {
	system, client, found := bitbucketOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	tags := client.GetTags(c.Query("project"), c.Query("repository"))
	return answerFromSystem(c, system.Name, orEmpty(tags), client.LastError)
}

// swagger:operation Get /bitbucket/commits bitbucket getBitbucketCommits
// The commits of a branch of a bitbucket repository, the newest 100, each with its author and its date; the files of one as GET /bitbucket/commit answers them.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: project
//     in: query
//     description: the project or the workspace, by its key
//     type: string
//   - name: repository
//     in: query
//     description: the repository, by its slug
//     type: string
//   - name: branch
//     in: query
//     description: the branch
//     type: string
//
// responses:
//
//	'200':
//	  description: success - what the system answers, as json; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_6@2.1.1
func GetBitbucketCommits(c *fiber.Ctx) error {
	system, client, found := bitbucketOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	//	the files of each commit would be one request a commit, more than the
	//	budget of a handler allows; they come one commit at a time
	commits := client.GetCommits(c.Query("project"), c.Query("repository"), c.Query("branch"), commitsOfABranch)
	return answerFromSystem(c, system.Name, orEmpty(commits), client.LastError)
}

// swagger:operation Get /bitbucket/commit bitbucket getBitbucketCommit
// The files a commit of a bitbucket repository changed, each with its path and how.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: project
//     in: query
//     description: the project or the workspace, by its key
//     type: string
//   - name: repository
//     in: query
//     description: the repository, by its slug
//     type: string
//   - name: commitID
//     in: query
//     description: the commit
//     type: string
//
// responses:
//
//	'200':
//	  description: success - what the system answers, as json; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_6@2.1.1
func GetBitbucketCommit(c *fiber.Ctx) error {
	system, client, found := bitbucketOf(c)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	changes := client.GetChangesOnCommit(c.Query("project"), c.Query("repository"), c.Query("commitID"))
	return answerFromSystem(c, system.Name, orEmpty(changes), client.LastError)
}

// orEmpty is a list as json answers it: an empty list, not null, where there
// is none.
func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
