package routers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/connector/reporter/model"
	svn "github.com/treporting/connector/svn/client"
)

// what an svn system holds, for the svn page of viewer-connector
//
//	Two levels, as the svn connector reads them - the entries of a folder,
//	and the revisions that changed it.

// how many revisions the revisions route answers
//
//	The newest hundred, of the system or of the folder asked: a repository
//	holds tens of thousands, and a table cannot show them. Asked as a limit
//	and not as a span of numbers, since a folder's revisions are spread over
//	the whole history - the newest hundred numbers of a large repository may
//	hold four that changed a folder.
const svnRevisionsShown = 100

// the header that carries the youngest revision of the system
//
//	The revision the entries were read at, and the first the revisions
//	count down from - the page shows it in its status band. Named as the
//	svn server names it in its answer to OPTIONS.
const youngestHeader = "SVN-Youngest-Rev"

// the url of the folder read, in the header HTTP has for it
//
//	url-base, url-root and path put together, so the page shows the one url
//	it read rather than three parts to be added up in the head - a path from
//	the root of the repository after a url-base below it read as doubled.
func setFolderUrl(c *fiber.Ctx, system model.System, folder string) {
	c.Set(fiber.HeaderContentLocation, svn.PathEscape(svn.Join(system.UrlBase, folder)))
}

// the client of a system, its calls bounded as every outbound call here
func svnClientOf(system model.System) *svn.SvnClient {
	client := svn.NewSvnClient(false, system.UrlBase, "", system.Username, system.Password, "", false)
	client.SetTimeout(outboundTimeout)
	return client
}

// the folder asked, as a path below the url-base of the system
//
//	A path with a / in front is in the form a list of svn shows it, from the
//	root of the repository: /subversion/branches. The url-base can lie below that
//	root - <repository>/subversion is the folder subversion of the
//	repository - and a path was put after it as it stood, which asked for
//	/subversion/subversion/branches. So the part of
//	the url-base is taken off, as the server names it.
//
//	A path without a / in front counts from the url-root, as a relative path
//	does in a file system: build, for the url-root /subversion/trunk, is
//	/subversion/trunk/build. No path is the url-root itself. A path that is
//	not below the url-base is an error of the request, not of the system.
func svnFolderOf(client *svn.SvnClient, system model.System, path string) (folder string, outside error, err error) {
	if !strings.HasPrefix(path, "/") {
		folder = "/" + strings.Trim(system.UrlRoot, "/")
		if rest := strings.Trim(path, "/"); rest != "" {
			folder = strings.TrimSuffix(folder, "/") + "/" + rest
		}
		return strings.TrimSuffix(folder, "/") + "/", nil, nil
	}
	base, err := client.GetStatus("")
	if err != nil {
		return "", nil, err
	}
	prefix := "/" + strings.Trim(base.RelativePath, "/")
	asked := "/" + strings.Trim(path, "/")
	if prefix != "/" {
		if asked != prefix && !strings.HasPrefix(asked, prefix+"/") {
			return "", fmt.Errorf("the path %s is not below the url-base of the system, which is %s", path, prefix), nil
		}
		asked = strings.TrimPrefix(asked, prefix)
	}
	return strings.TrimSuffix(asked, "/") + "/", nil, nil
}

// swagger:operation Get /svn/entries svn getSvnEntries
// The entries of a folder of an svn system: its files and folders, at the youngest revision.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: path
//     in: query
//     description: the folder - with a / in front from the root of the repository as the entries name it, e.g. /subversion/branches, without from the url-root of the system, e.g. build; none for the url-root
//     type: string
//
// responses:
//
//	'200':
//	  description: success - the entries, each with its path, its kind, its size, its revision, its date and its author, the youngest revision in the header SVN-Youngest-Rev, the url of the folder in Content-Location; the text "no system" where systemId names none
//	'400':
//	  description: the path is not below the url-base of the system
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_4@1.2.1
func GetSvnEntries(c *fiber.Ctx) error {
	systemId, _ := strconv.Atoi(c.Query("systemId"))
	path := c.Query("path")

	thisSystem, found := model.GetSystem(systemId)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	client := svnClientOf(thisSystem)
	folder, outside, err := svnFolderOf(client, thisSystem, path)
	if outside != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": outside.Error()})
	}
	if err != nil {
		return answerFromSystem(c, thisSystem.Name, nil, err)
	}

	//	at the youngest revision and not at the one the folder last changed
	//	in, which for a copy - a tag, a branch - is before the copy was made
	youngest, err := client.GetYoungestRevision(folder)
	if err != nil {
		return answerFromSystem(c, thisSystem.Name, nil, err)
	}
	c.Set(youngestHeader, youngest)
	setFolderUrl(c, thisSystem, folder)
	list, err := client.GetListOfDepth(folder, youngest, "immediates")
	var entries []svn.SvnListItem
	if list != nil {
		entries = list.Items
	}
	return answerFromSystem(c, thisSystem.Name, entries, err)
}

// swagger:operation Get /svn/revisions svn getSvnRevisions
// The newest hundred revisions of an svn system, or of a folder of it, each with its author, its date and the paths it changed.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to ask, as GET /systems lists it; none or an unknown one answers "no system"
//     type: integer
//   - name: path
//     in: query
//     description: the folder - with a / in front from the root of the repository as the entries name it, e.g. /subversion/branches, without from the url-root of the system, e.g. build; none for every revision of the system
//     type: string
//
// responses:
//
//	'200':
//	  description: success - the revisions, the newest first, the youngest revision of the system in the header SVN-Youngest-Rev, the url asked in Content-Location; the text "no system" where systemId names none
//	'400':
//	  description: the path is not below the url-base of the system
//	'502':
//	  description: the system did not answer, or answered with an error
//
// @implements SR_6@2.1.1
func GetSvnRevisions(c *fiber.Ctx) error {
	systemId, _ := strconv.Atoi(c.Query("systemId"))
	path := c.Query("path")

	thisSystem, found := model.GetSystem(systemId)
	if !found {
		return c.Status(http.StatusOK).SendString("no system")
	}
	client := svnClientOf(thisSystem)

	//	no path: every revision of the system; a path: those that changed it
	folder := ""
	if path != "" {
		var outside error
		var err error
		folder, outside, err = svnFolderOf(client, thisSystem, path)
		if outside != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": outside.Error()})
		}
		if err != nil {
			return answerFromSystem(c, thisSystem.Name, nil, err)
		}
	}

	//	from the youngest revision down to the first, so the table begins with
	//	the newest, and stopped after the hundredth - the youngest and not
	//	the one the folder last changed in, as for the entries
	youngest, err := client.GetYoungestRevision(folder)
	if err != nil {
		return answerFromSystem(c, thisSystem.Name, nil, err)
	}
	c.Set(youngestHeader, youngest)
	setFolderUrl(c, thisSystem, folder)
	logs, err := client.GetRevisions(folder, youngest, "1", svnRevisionsShown)
	var revisions []svn.SvnLogItem
	if logs != nil {
		revisions = logs.Items
	}
	return answerFromSystem(c, thisSystem.Name, revisions, err)
}
