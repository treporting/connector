package routers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/ProtonMail/go-crypto/openpgp/packet"
	"github.com/gofiber/fiber/v2"

	bitbucket "github.com/treporting/connector/bitbucket/client"
	confluence "github.com/treporting/connector/confluence/client"
	github "github.com/treporting/connector/github/client"
	jfrog "github.com/treporting/connector/jfrog/client"
	jira "github.com/treporting/connector/jira/client"
	model "github.com/treporting/connector/reporter/model"
	svn "github.com/treporting/connector/svn/client"
)

// swagger:operation Post /connect systems connect
// Connect to a system and answer its status.
// ---
// parameters:
//   - name: body
//     in: body
//     description: the system, as json encrypted with pgp: name, system (GITHUB, SVN, JFROG, BITBUCKET, CONFLUENCE or JIRA), urls, user and password
//     schema:
//     type: string
//   - name: systemId
//     in: query
//     description: the system being changed, whose password is taken where the body names none
//     type: integer
//
// responses:
//
//	'200':
//	  description: success - the server info of the system; where it cannot be reached, the status "connection error" and in reason why not, as the system or the network said it
//
// @implements SR_12@1.1.1, SR_14@1.1.1
func GetStatus(c *fiber.Ctx) error {

	packetConfig := &packet.Config{
		DefaultCipher: packet.CipherAES256,
	}

	fmt.Println(".get response.body .. encrypted")
	// fiber hands the body over directly; there is no net/http Request behind
	// it to read from
	encrypted := c.Body()
	fmt.Println(string(encrypted))

	var msg model.System
	decrypted, err := model.Decrypt(encrypted, model.PgpPassword, packetConfig)
	if err == nil {
		err = json.Unmarshal(decrypted, &msg)
	}
	if err != nil {
		return c.Status(http.StatusOK).JSON(fiber.Map{"status": "error on decoding request", "reason": err.Error()})
	}
	//	a system being changed is tested with the password kept, where none
	//	is entered: the viewer never gets it back to send it (SR_10)
	if msg.Password == "" && c.Query("systemId") != "" {
		systemId, _ := strconv.Atoi(c.Query("systemId"))
		if kept, found := model.GetSystem(systemId); found && kept.System == msg.System {
			msg.Password = kept.Password
		}
	}

	switch msg.System {
	case "":
		return c.Status(http.StatusOK).JSON(fiber.Map{"status": "error on decoding request", "reason": "the request names no kind of system"})

	case "SVN":
		// svn client
		svnClient := svn.NewSvnClient(false, msg.UrlBase, "", msg.Username, msg.Password, "", false)
		svnClient.SetTimeout(outboundTimeout)

		if !strings.HasSuffix(msg.UrlRoot, "/") {
			msg.UrlRoot = msg.UrlRoot + "/"
		}
		if err := svnClient.Options(msg.UrlRoot); err != nil {
			return unreachable(c, err)
		}
		status, err := svnClient.GetStatus(msg.UrlRoot)
		if err != nil {
			return unreachable(c, err)
		}
		return c.Status(http.StatusOK).JSON(status)

	case "GITHUB":
		// github client
		githubClient := github.NewGithubClient(msg.UrlBase, msg.UrlRoot, msg.Username, msg.Password, false, false)
		boundOutbound(githubClient.Client)
		serverInfo, err := githubClient.GetServerInfo()
		if err != nil {
			return unreachable(c, err)
		}
		return c.Status(http.StatusOK).JSON(serverInfo)

	case "JFROG":
		// jfrog client
		jfrogClient := jfrog.NewClient(msg.UrlBase, msg.UrlRoot, msg.Username, msg.Password, false, false)
		boundOutbound(jfrogClient.Client)
		serverInfo, err := jfrogClient.GetServerInfo()
		if err != nil {
			return unreachable(c, err)
		}
		return c.Status(http.StatusOK).JSON(serverInfo)

	case "BITBUCKET":
		client := bitbucket.NewBitbucketClient(msg.UrlBase, msg.UrlRoot, msg.Username, msg.Password, false, false)
		boundOutbound(client.Client)
		serverInfo, err := client.GetServerInfo()
		if err != nil {
			return unreachable(c, err)
		}
		return c.Status(http.StatusOK).JSON(serverInfo)

	case "CONFLUENCE":
		client := confluence.NewConfluenceClient(msg.UrlBase, msg.Username, msg.Password, false, false)
		boundOutbound(client.Client)
		serverInfo, err := client.GetServerInfo()
		if err != nil {
			return unreachable(c, err)
		}
		return c.Status(http.StatusOK).JSON(serverInfo)

	case "JIRA":
		client := jira.NewJiraClient(msg.UrlBase, msg.Username, msg.Password, false, false)
		boundOutbound(client.Client)
		serverInfo, err := client.GetServerInfo()
		if err != nil {
			return unreachable(c, err)
		}
		return c.Status(http.StatusOK).JSON(serverInfo)

	default:
		return c.Status(http.StatusOK).JSON(fiber.Map{"status": "connect " + msg.System + " : not implemented yet"})
	}
}

// unreachable answers that a system cannot be reached, and why not: the
// error of its client, which names the url asked and the status and the
// beginning of the answer, or what the network said.
//
//	The reason went to the log only, and the answer said the step that
//	failed, or nothing; whoever added a system could not tell a wrong
//	address from a wrong password.
//
// @implements SR_12@1.1.1
func unreachable(c *fiber.Ctx, err error) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{"status": "connection error", "reason": err.Error()})
}

// swagger:operation Delete /systems systems deleteSystem
// Delete a system from the systems known.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to delete
//     type: integer
//
// responses:
//
//	'200':
//	  description: {"status": "system deleted"}
//
// @implements SR_11@1.1.1, SR_13@1.1.1
func DeleteSystem(c *fiber.Ctx) error {

	vars := c.Queries()
	systemId := 0

	if _, ok := vars["systemId"]; ok {
		systemId, _ = strconv.Atoi(c.Query("systemId"))
	}

	var newSystems []model.System
	for i := 0; i < len(model.Systems.List); i++ {
		if model.Systems.List[i].ID != systemId {
			newSystems = append(newSystems, model.Systems.List[i])
		}
	}
	// here we replace the old with the new one
	// there is a good chance that we will run into side effects if another procedure loops on model.Systems
	model.Systems.Mu.Lock()
	model.Systems.List = newSystems
	model.Systems.Mu.Unlock()
	model.SystemsWriteToFileEncrypted(model.FileForSystems + ".pgp")
	//

	return c.Status(http.StatusOK).JSON(fiber.Map{"status": "system deleted"})
}

// swagger:operation Put /systems systems addSystem
// Add a system to the systems known, unless one with the same name and urls is there.
// ---
// parameters:
//   - name: body
//     in: body
//     description: the system, as json encrypted with pgp
//     schema:
//     type: string
//
// responses:
//
//	'200':
//	  description: {"status": "new system added"} or {"status": "system already exists"}
//
// @implements SR_9@1.1.1, SR_13@1.1.1
func AddSystem(c *fiber.Ctx) error {

	// decrypt
	packetConfig := &packet.Config{
		DefaultCipher: packet.CipherAES256,
	}

	fmt.Println(".get response.body .. encrypted")
	// fiber hands the body over directly; there is no net/http Request behind
	// it to read from
	encrypted := c.Body()
	fmt.Println(string(encrypted))

	decrypted, _ := model.Decrypt(encrypted, model.PgpPassword, packetConfig)
	//fmt.Println("\n\nDecrypted:", string(decrypted))

	var msg model.System
	if err := json.Unmarshal(decrypted, &msg); err != nil {
		fmt.Println(err.Error())
	}

	// here we add the new system if not already exists and store it afterwards
	var found bool

	for i := 0; i < len(model.Systems.List); i++ {
		if model.Systems.List[i].Name == msg.Name && model.Systems.List[i].UrlBase == msg.UrlBase && model.Systems.List[i].UrlRoot == msg.UrlRoot {
			found = true
			break
		}
	}

	if !found {
		model.Systems.LastUsedSystemID++
		msg.ID = model.Systems.LastUsedSystemID
		model.Systems.List = append(model.Systems.List, msg)

		//fmt.Println("systems = ", Systems.List)
		//model.SystemsWriteToFile(model.FileForSystems)
		model.SystemsWriteToFileEncrypted(model.FileForSystems + ".pgp")

		return c.Status(http.StatusOK).JSON(fiber.Map{"status": "new system added"})
	} else {

		return c.Status(http.StatusOK).JSON(fiber.Map{"status": "system already exists"})
	}
}

// swagger:operation Patch /systems systems changeSystem
// Change a system known: what it was added with, but its kind; a password left empty keeps the one kept.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system to change, as GET /systems lists it
//     type: integer
//   - name: body
//     in: body
//     description: the system, as json encrypted with pgp
//     schema:
//     type: string
//
// responses:
//
//	'200':
//	  description: {"status": "system changed"}
//	'400':
//	  description: the body cannot be decrypted, or names another kind than the system has
//	'404':
//	  description: no system has this id
//
// @implements SR_14@1.1.1, SR_13@1.1.1
func ChangeSystem(c *fiber.Ctx) error {

	systemId, _ := strconv.Atoi(c.Query("systemId"))
	var msg model.System
	decrypted, err := model.Decrypt(c.Body(), model.PgpPassword, &packet.Config{DefaultCipher: packet.CipherAES256})
	if err == nil {
		err = json.Unmarshal(decrypted, &msg)
	}
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "error on decoding request: " + err.Error()})
	}

	model.Systems.Mu.Lock()
	index := -1
	for i := range model.Systems.List {
		if model.Systems.List[i].ID == systemId {
			index = i
			break
		}
	}
	if index < 0 {
		model.Systems.Mu.Unlock()
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": fmt.Sprintf("no system %d", systemId)})
	}
	kept := model.Systems.List[index]
	if msg.System != "" && msg.System != kept.System {
		model.Systems.Mu.Unlock()
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("system %d is of kind %s and stays so, not %s", systemId, kept.System, msg.System)})
	}
	msg.ID, msg.System = kept.ID, kept.System
	if msg.Password == "" {
		msg.Password = kept.Password
	}
	model.Systems.List[index] = msg
	model.Systems.Mu.Unlock()
	//	it locks the list itself
	model.SystemsWriteToFileEncrypted(model.FileForSystems + ".pgp")

	return c.Status(http.StatusOK).JSON(fiber.Map{"status": "system changed"})
}

// swagger:operation Get /system systems getSystem
// What a page shows of the system it lists: its type and its urls, unencrypted, without the user and the password.
// ---
// parameters:
//   - name: systemId
//     in: query
//     description: the system, as GET /systems lists it
//     type: integer
//
// responses:
//
//	'200':
//	  description: success - {"id", "system", "urlBase", "urlRoot"}
//	'404':
//	  description: no system has this id
//
// @implements SR_10@1.1.1
func GetSystem(c *fiber.Ctx) error {
	//	The pages of the systems name the one they list in the status band,
	//	and had only its number to name it by: GET /systems is encrypted with
	//	the key the settings page holds. The type and the urls are what the
	//	user reads to know the system; the credentials stay out.
	systemId, _ := strconv.Atoi(c.Query("systemId"))
	thisSystem, found := model.GetSystem(systemId)
	if !found {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": fmt.Sprintf("no system %d", systemId)})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"id":      thisSystem.ID,
		"system":  thisSystem.System,
		"urlBase": thisSystem.UrlBase,
		"urlRoot": thisSystem.UrlRoot,
	})
}

// swagger:operation Get /systems systems getSystems
// The systems known, without their passwords.
// ---
// responses:
//
//	'200':
//	  description: success - the systems as json, encrypted with pgp, as text
//
// @implements SR_10@1.1.1
func GetSystems(c *fiber.Ctx) error {

	var transmitSystems []model.System
	// clear password before transmitting ..
	for i := 0; i < len(model.Systems.List); i++ {
		transmitSystem := model.Systems.List[i]
		transmitSystem.Password = ""
		transmitSystems = append(transmitSystems, transmitSystem)
	}

	// struc => json => string
	//nolint:gosec // G117: the passwords are emptied above, and the list goes out encrypted
	messageByte, err := json.Marshal(transmitSystems)
	if err != nil {
		fmt.Println(err)
	}

	// encrypt
	packetConfig := &packet.Config{
		DefaultCipher: packet.CipherAES256,
	}

	encrypted, _ := model.Encrypt(messageByte, model.PgpPassword, packetConfig)
	fmt.Println("\nEncrypted:\n\n", string(encrypted))

	// gin's c.Data is c.Status().Type().Send() here
	return c.Status(200).Type("txt").Send(encrypted)
	//return c.Status(http.StatusOK).JSON(model.SystemsMutex.Systems)
}
