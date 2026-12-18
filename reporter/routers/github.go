package routers

import (
	//"fmt"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"

	github "github.com/treporting/connector/github/client"
	model "github.com/treporting/connector/reporter/model"
)

// swagger:operation Get /github/organizations github getGithubOrganizations
// The organizations of a github system, every page of them.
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
func GetGithubOrganizations(c *fiber.Ctx) error {
	//fmt.Println(". GetGithubOrganizations")

	vars := c.Queries()
	systemId := 0

	if _, ok := vars["systemId"]; ok {
		systemId, _ = strconv.Atoi(c.Query("systemId"))
	}

	thisSystem, found := model.GetSystem(systemId)
	if found {

		// github client
		githubClient := github.NewGithubClient(thisSystem.UrlBase, thisSystem.UrlRoot, thisSystem.Username, thisSystem.Password, false, false)
		boundOutbound(githubClient.Client)

		// the first page only
		//
		//	Against the public GITHUB this endpoint lists every public organization
		//	there is. Following it to the end took 77 seconds and 242 pages on
		//	2026-08-26, which is a minute past what nginx in front of this will
		//	wait for and a quantity the page could not show anyway.
		organizations, err := githubClient.GetOrganizations(true)
		return answerFromSystem(c, thisSystem.Name, organizations, err)

	} else {
		return c.Status(http.StatusOK).SendString("no system")
	}
}

// swagger:operation Get /github/repositories github getGithubRepositories
// The repositories of a github organization, every page of them.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: organization
//     in: query
//     description: the organization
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
func GetGithubRepositories(c *fiber.Ctx) error {
	//fmt.Println(". GetGithubRepositories")

	vars := c.Queries()
	var organization string
	systemId := 0

	if _, ok := vars["systemId"]; ok {
		systemId, _ = strconv.Atoi(c.Query("systemId"))
	}
	if _, ok := vars["organization"]; ok {
		organization = c.Query("organization")
	}

	thisSystem, found := model.GetSystem(systemId)
	if found {

		// github client
		githubClient := github.NewGithubClient(thisSystem.UrlBase, thisSystem.UrlRoot, thisSystem.Username, thisSystem.Password, false, false)
		boundOutbound(githubClient.Client)

		repositories, err := githubClient.GetRepositories(organization, "organization", true)
		return answerFromSystem(c, thisSystem.Name, repositories, err)

	} else {
		return c.Status(http.StatusOK).SendString("no system")
	}
}

// swagger:operation Get /github/branches github getGithubBranches
// The branches of a github repository, every page of them.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: repository
//     in: query
//     description: the repository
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
func GetGithubBranches(c *fiber.Ctx) error {
	//fmt.Println(". GetGithubBranches")

	vars := c.Queries()
	var organization string
	var repository string
	systemId := 0

	if _, ok := vars["systemId"]; ok {
		systemId, _ = strconv.Atoi(c.Query("systemId"))
	}
	if _, ok := vars["organization"]; ok {
		organization = c.Query("organization")
	}
	if _, ok := vars["repository"]; ok {
		repository = c.Query("repository")
	}

	thisSystem, found := model.GetSystem(systemId)
	if found {

		// github client
		githubClient := github.NewGithubClient(thisSystem.UrlBase, thisSystem.UrlRoot, thisSystem.Username, thisSystem.Password, false, false)
		boundOutbound(githubClient.Client)

		branches, err := githubClient.GetBranches(organization, repository, true)
		return answerFromSystem(c, thisSystem.Name, branches, err)

	} else {
		return c.Status(http.StatusOK).SendString("no system")
	}
}

// swagger:operation Get /github/tags github getGithubTags
// The tags of a github repository, every page of them.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: repository
//     in: query
//     description: the repository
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
func GetGithubTags(c *fiber.Ctx) error {
	//fmt.Println(". GetGithubTags")

	vars := c.Queries()
	var organization string
	var repository string
	systemId := 0

	if _, ok := vars["systemId"]; ok {
		systemId, _ = strconv.Atoi(c.Query("systemId"))
	}
	if _, ok := vars["organization"]; ok {
		organization = c.Query("organization")
	}
	if _, ok := vars["repository"]; ok {
		repository = c.Query("repository")
	}

	thisSystem, found := model.GetSystem(systemId)
	if found {

		// github client
		githubClient := github.NewGithubClient(thisSystem.UrlBase, thisSystem.UrlRoot, thisSystem.Username, thisSystem.Password, false, false)
		boundOutbound(githubClient.Client)

		tags, err := githubClient.GetTags(organization, repository, true)
		return answerFromSystem(c, thisSystem.Name, tags, err)

	} else {
		return c.Status(http.StatusOK).SendString("no system")
	}
}

// swagger:operation Get /github/commits github getGithubCommits
// The commits on a branch of a github repository, the newest 30 - the first page only.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: repository
//     in: query
//     description: the repository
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
func GetGithubCommits(c *fiber.Ctx) error {
	//fmt.Println(". GetGithubCommits")

	vars := c.Queries()
	var organization string
	var repository string
	var branch string
	systemId := 0

	if _, ok := vars["systemId"]; ok {
		systemId, _ = strconv.Atoi(c.Query("systemId"))
	}
	if _, ok := vars["organization"]; ok {
		organization = c.Query("organization")
	}
	if _, ok := vars["repository"]; ok {
		repository = c.Query("repository")
	}
	if _, ok := vars["branch"]; ok {
		branch = c.Query("branch")
	}

	thisSystem, found := model.GetSystem(systemId)
	if found {

		// github client
		githubClient := github.NewGithubClient(thisSystem.UrlBase, thisSystem.UrlRoot, thisSystem.Username, thisSystem.Password, false, false)
		boundOutbound(githubClient.Client)

		commits, err := githubClient.GetCommits(organization, repository, branch, false)
		return answerFromSystem(c, thisSystem.Name, commits, err)

	} else {
		return c.Status(http.StatusOK).SendString("no system")
	}
}

// swagger:operation Get /github/commit github getGithubCommit
// One commit of a github repository, with the files it changed.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: repository
//     in: query
//     description: the repository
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
func GetGithubCommit(c *fiber.Ctx) error {
	//fmt.Println(". GetGithubCommit")

	vars := c.Queries()
	var organization string
	var repository string
	var commitID string
	systemId := 0

	if _, ok := vars["systemId"]; ok {
		systemId, _ = strconv.Atoi(c.Query("systemId"))
	}
	if _, ok := vars["organization"]; ok {
		organization = c.Query("organization")
	}
	if _, ok := vars["repository"]; ok {
		repository = c.Query("repository")
	}
	if _, ok := vars["commitID"]; ok {
		commitID = c.Query("commitID")
	}

	thisSystem, found := model.GetSystem(systemId)
	if found {

		// github client
		githubClient := github.NewGithubClient(thisSystem.UrlBase, thisSystem.UrlRoot, thisSystem.Username, thisSystem.Password, false, false)
		boundOutbound(githubClient.Client)

		commit, err := githubClient.GetCommit(organization, repository, commitID)
		return answerFromSystem(c, thisSystem.Name, commit, err)

	} else {
		return c.Status(http.StatusOK).SendString("no system")
	}
}

// swagger:operation Get /github/files github getGithubFiles
// The files of a tree of a github repository.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: repository
//     in: query
//     description: the repository
//     type: string
//   - name: treeID
//     in: query
//     description: the tree, e.g. a branch, a tag or a commit
//     type: string
//
// responses:
//
//	'200':
//	  description: success - what the system answers, as json; the text "no system" where systemId names none
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_4@1.2.1
func GetGithubFiles(c *fiber.Ctx) error {
	//fmt.Println(". GetGithubFiles")

	vars := c.Queries()
	systemId := 0
	var organization string
	var repository string
	var treeID string

	if _, ok := vars["systemId"]; ok {
		systemId, _ = strconv.Atoi(c.Query("systemId"))
	}
	if _, ok := vars["organization"]; ok {
		organization = c.Query("organization")
	}
	if _, ok := vars["repository"]; ok {
		repository = c.Query("repository")
	}
	if _, ok := vars["treeID"]; ok {
		treeID = c.Query("treeID")
	}

	thisSystem, found := model.GetSystem(systemId)
	if found {

		// github client
		githubClient := github.NewGithubClient(thisSystem.UrlBase, thisSystem.UrlRoot, thisSystem.Username, thisSystem.Password, false, false)
		boundOutbound(githubClient.Client)

		tree, err := githubClient.GetTree(organization, repository, treeID)
		return answerFromSystem(c, thisSystem.Name, tree, err)

	} else {
		return c.Status(http.StatusOK).SendString("no system")
	}
}
