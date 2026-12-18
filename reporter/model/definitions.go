// Package contains the definition of model=system and the methods for encryption/decryption a message from/to client.
package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
)

type System struct {
	ID       int    `json:"id"`
	System   string `json:"system"`
	UrlBase  string `json:"urlBase"`
	UrlRoot  string `json:"urlRoot"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
	Project  string `json:"project"`
	Name     string `json:"name"`
	Keys     string `json:"keys"`
}

// The passphrase that Encrypt and Decrypt use, read from the environment.
//
//	Empty until LoadPgpPassword has run. Nothing else in this package fills it,
//	deliberately: a default is how a value like this survives for years.
var PgpPassword []byte

// LoadPgpPassword takes the passphrase out of PGP_PASSPHRASE.
//
//	It returns an error rather than falling back to anything, and the caller is
//	expected to stop. A service that silently encrypts with a placeholder is
//	worse than one that refuses to start, because it looks like it works.
//
//	viewer-connector asks the person for the same passphrase and decrypts
//	the systems in the browser with it, so the two have to agree.
func LoadPgpPassword() error {

	v := os.Getenv("PGP_PASSPHRASE")
	if v == "" {
		return errors.New("PGP_PASSPHRASE is not set - the systems file cannot be read or written without it")
	}

	PgpPassword = []byte(v)
	return nil
}

const FileForSystems = "./data/systems.json"

type SystemsMutex struct {
	Mu               sync.Mutex
	LastUsedSystemID int
	List             []System
}

var Systems SystemsMutex

func GetSystem(systemId int) (thisSystem System, found bool) {

	for i := 0; i < len(Systems.List); i++ {
		if Systems.List[i].ID == systemId {
			thisSystem = Systems.List[i]
			found = true
			break
		}
	}

	return thisSystem, found
}

// Systems .. write to file encrypted
//
//	Readable and writable by the owner only, though encrypted: it holds the
//	access of every system.
//
// @implements SR_13@1.1.1
func SystemsWriteToFileEncrypted(fileName string) {
	fmt.Println(". SystemsWriteToFileEncrypted .. fileName = " + fileName)

	Systems.Mu.Lock()
	defer Systems.Mu.Unlock()
	//nolint:gosec // G117: the list goes into the file encrypted, below
	messageByte, err := json.Marshal(Systems.List)
	if err != nil {
		fmt.Println(err)
		return
	}
	packetConfig := &packet.Config{
		DefaultCipher: packet.CipherAES256,
	}
	encrypted, err := Encrypt(messageByte, PgpPassword, packetConfig)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := os.WriteFile(fileName, encrypted, 0o600); err != nil {
		fmt.Println(err.Error())
	}
}

// Systems .. read from file
//
//	The plain file encryptsystems turns into the encrypted one.
func SystemsReadFromFile(fileName string) {
	fmt.Println(". SystemsReadFromFile .. fileName = " + fileName)

	//nolint:gosec // G304: the file is the one the operator names
	if byteValue, err := os.ReadFile(fileName); err == nil {
		if err := json.Unmarshal(byteValue, &Systems.List); err != nil {
			fmt.Println(err.Error())
		}
	}
	lastUsedSystemID()
}

// Systems .. read from file decrypt
//
// @implements SR_13@1.1.1
func SystemsReadFromFileDecrypt(fileName string) {
	fmt.Println(". SystemsReadFromFileDecrypt .. fileName = " + fileName)

	//nolint:gosec // G304: the file is the one of the systems, named in code
	encrypted, err := os.ReadFile(fileName)
	if err != nil {
		return
	}
	packetConfig := &packet.Config{
		DefaultCipher: packet.CipherAES256,
	}
	decrypted, err := Decrypt(encrypted, PgpPassword, packetConfig)
	if err != nil {
		fmt.Println(fileName + ": " + err.Error())
		return
	}
	if err := json.Unmarshal(decrypted, &Systems.List); err != nil {
		fmt.Println(err.Error())
	}
	lastUsedSystemID()
}

// lastUsedSystemID finds the highest id the systems carry: a new system gets
// the next, so that an id is never used twice, even after a system was
// deleted.
func lastUsedSystemID() {
	for i := 0; i < len(Systems.List); i++ {
		if Systems.List[i].ID > Systems.LastUsedSystemID {
			Systems.LastUsedSystemID = Systems.List[i].ID
		}
	}
}

//
// pgp
//

// Encrypt encrypts plaintext with the passphrase, armored.
func Encrypt(plaintext []byte, password []byte, packetConfig *packet.Config) ([]byte, error) {

	encbuf := bytes.NewBuffer(nil)
	w, err := armor.Encode(encbuf, "PGP MESSAGE", nil)
	if err != nil {
		return nil, err
	}
	pt, err := openpgp.SymmetricallyEncrypt(w, password, nil, packetConfig)
	if err != nil {
		return nil, err
	}
	if _, err := pt.Write(plaintext); err != nil {
		return nil, err
	}
	if err := pt.Close(); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return encbuf.Bytes(), nil
}

// Decrypt decrypts an armored message with the passphrase; what is no such
// message, or another passphrase, is an error.
func Decrypt(ciphertext []byte, password []byte, packetConfig *packet.Config) ([]byte, error) {

	armorBlock, err := armor.Decode(bytes.NewBuffer(ciphertext))
	if err != nil {
		return nil, err
	}
	failed := false
	prompt := func(keys []openpgp.Key, symmetric bool) ([]byte, error) {
		if failed {
			return nil, errors.New("decryption failed")
		}
		failed = true
		return password, nil
	}
	md, err := openpgp.ReadMessage(armorBlock.Body, nil, prompt, packetConfig)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(md.UnverifiedBody)
}
