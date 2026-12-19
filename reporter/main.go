// Package main is reporter-connector: it answers over a REST API what a source
// system holds, through the connector of its kind, and keeps the source
// systems with their access.
//
// The source systems known, whether one can be reached, and the
// organizations, repositories, branches, tags, commits, files and items
// listed from them, for viewer-connector.
//
//	Schemes: http, https
//	BasePath: /api/v1
//	Version: v1
//
//	Produces:
//	- application/json
//	- text/plain
//
// swagger:meta
package main

import (
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	log "github.com/sirupsen/logrus"

	model "github.com/treporting/connector/reporter/model"
	routers "github.com/treporting/connector/reporter/routers"
)

// the port the reporter listens on where PORT names none, and -port
var serverPort = "5003"

func main() {
	fmt.Println(routers.BuildLine())

	// the passphrase, before anything that could use it
	//
	//	Stops rather than falls back. Everything this service does with the
	//	systems file - reading it at startup, answering /api/v1/systems,
	//	accepting a new system - goes through it, so starting without it would
	//	only mean failing later and less clearly.
	if err := model.LoadPgpPassword(); err != nil {
		fmt.Println(err.Error())
		fmt.Println("set PGP_PASSPHRASE in the environment")
		os.Exit(-1)
	}

	// command line arguments
	args := os.Args[1:]
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-port" {
			serverPort = args[i+1]
		}
	}

	// the systems, from the encrypted file
	model.SystemsReadFromFileDecrypt(model.FileForSystems + ".pgp")

	log.SetFormatter(&log.JSONFormatter{})
	log.SetOutput(os.Stdout)

	router := fiber.New()
	router.Use(recover.New())
	router.Use(logger.New())

	router.Get("/api/v1/health", routers.HealthGET)
	router.Get("/api/v1/version", routers.GetVersion)
	// systems
	router.Post("/api/v1/connect", routers.GetStatus)
	router.Put("/api/v1/systems", routers.AddSystem)
	router.Patch("/api/v1/systems", routers.ChangeSystem)
	router.Get("/api/v1/systems", routers.GetSystems)
	router.Get("/api/v1/system", routers.GetSystem)
	router.Delete("/api/v1/systems", routers.DeleteSystem)
	// github
	router.Get("/api/v1/github/organizations", routers.GetGithubOrganizations)
	router.Get("/api/v1/github/repositories", routers.GetGithubRepositories)
	router.Get("/api/v1/github/branches", routers.GetGithubBranches)
	router.Get("/api/v1/github/tags", routers.GetGithubTags)
	router.Get("/api/v1/github/commits", routers.GetGithubCommits)
	router.Get("/api/v1/github/commit", routers.GetGithubCommit)
	router.Get("/api/v1/github/files", routers.GetGithubFiles)
	// jfrog
	router.Get("/api/v1/bitbucket/projects", routers.GetBitbucketProjects)
	router.Get("/api/v1/bitbucket/repositories", routers.GetBitbucketRepositories)
	router.Get("/api/v1/bitbucket/branches", routers.GetBitbucketBranches)
	router.Get("/api/v1/bitbucket/tags", routers.GetBitbucketTags)
	router.Get("/api/v1/bitbucket/commits", routers.GetBitbucketCommits)
	router.Get("/api/v1/bitbucket/commit", routers.GetBitbucketCommit)

	router.Get("/api/v1/confluence/spaces", routers.GetConfluenceSpaces)
	router.Get("/api/v1/confluence/pages", routers.GetConfluencePages)

	router.Get("/api/v1/jira/projects", routers.GetJiraProjects)
	router.Get("/api/v1/jira/versions", routers.GetJiraVersions)
	router.Get("/api/v1/jira/components", routers.GetJiraComponents)
	router.Get("/api/v1/jira/issues", routers.GetJiraIssues)

	router.Get("/api/v1/jfrog/repositories", routers.GetJfrogRepositories)
	router.Get("/api/v1/jfrog/items", routers.GetJfrogItems)
	// svn
	router.Get("/api/v1/svn/entries", routers.GetSvnEntries)
	router.Get("/api/v1/svn/revisions", routers.GetSvnRevisions)

	log.Info("Starting server on port " + port())
	// registered last, so it answers everything no route matched
	router.Use(routers.NotFoundError)

	if err := router.Listen(port()); err != nil {
		fmt.Println(err.Error())
	}
}

func port() string {
	port := os.Getenv("PORT")
	if len(port) == 0 {
		port = serverPort
	}
	return ":" + port
}
