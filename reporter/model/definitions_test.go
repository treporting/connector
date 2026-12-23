//go:build unit

package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp/packet"
)

// The passphrase has no length the format requires.
//
//	OpenPGP derives the session key from it with S2K, so any non-empty string
//	works. The value that stood in the source until 2026-08-26 was 32 characters,
//	which looks like someone took it for a 256 bit key; it was not one, and
//	nothing depended on the length.
//
//	Worth having as a test rather than as a note, because it is the question
//	anyone setting PGP_PASSPHRASE asks first.
func Test_Encrypt_Decrypt_AnyPassphraseLength(t *testing.T) {

	config := &packet.Config{DefaultCipher: packet.CipherAES256}
	plain := []byte(`[{"id":1,"system":"JIRA","username":"u","password":"p"}]`)

	for _, pass := range []string{
		"x",
		"short",
		"abcdefghijklmnopqrstuvwxyz012345", // 32, the length the old value had
		strings.Repeat("long ", 100),
		"ümläute und leerzeichen",
	} {
		encrypted, err := Encrypt(plain, []byte(pass), config)
		if err != nil {
			t.Fatalf("Encrypt with %d characters: %v", len(pass), err)
		}
		decrypted, err := Decrypt(encrypted, []byte(pass), config)
		if err != nil {
			t.Fatalf("Decrypt with %d characters: %v", len(pass), err)
		}
		if string(decrypted) != string(plain) {
			t.Errorf("round trip with %d characters did not come back the same", len(pass))
		}
	}
}

// A wrong passphrase has to fail, which is what the viewer's gate relies on.
//
// @verifies SR_13@1.1.1
func Test_Decrypt_WrongPassphraseFails(t *testing.T) {

	config := &packet.Config{DefaultCipher: packet.CipherAES256}

	encrypted, err := Encrypt([]byte("secret"), []byte("right"), config)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	if _, err := Decrypt(encrypted, []byte("wrong"), config); err == nil {
		t.Error("Decrypt accepted the wrong passphrase")
	}
	if _, err := Decrypt(encrypted, []byte(""), config); err == nil {
		t.Error("Decrypt accepted an empty passphrase")
	}
}

// LoadPgpPassword refuses an unset variable rather than falling back.
func Test_LoadPgpPassword(t *testing.T) {

	t.Setenv("PGP_PASSPHRASE", "")
	if err := LoadPgpPassword(); err == nil {
		t.Error("LoadPgpPassword accepted an empty PGP_PASSPHRASE")
	}

	t.Setenv("PGP_PASSPHRASE", "x")
	if err := LoadPgpPassword(); err != nil {
		t.Fatalf("LoadPgpPassword: %v", err)
	}
	if string(PgpPassword) != "x" {
		t.Errorf("PgpPassword = %q, want %q", string(PgpPassword), "x")
	}
}

// The systems are kept encrypted: the file holds no password and no user in
// plain, and the same passphrase reads them back with their access.
//
// @verifies SR_13@1.1.1
func Test_TheSystemsAreKeptEncrypted(t *testing.T) {

	saved, savedPass, savedLast := Systems.List, PgpPassword, Systems.LastUsedSystemID
	t.Cleanup(func() { Systems.List, PgpPassword, Systems.LastUsedSystemID = saved, savedPass, savedLast })
	PgpPassword = []byte("passphrase of the test")
	Systems.List = []System{{ID: 3, System: "GITHUB", UrlBase: "https://github.example.com", Username: "someone", Password: "word-of-the-test"}}

	file := filepath.Join(t.TempDir(), "systems.json.pgp")
	SystemsWriteToFileEncrypted(file)
	kept, err := os.ReadFile(file) //nolint:gosec // G304: the file of the test, in its own directory
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(kept), "word-of-the-test") || strings.Contains(string(kept), "someone") ||
		!strings.Contains(string(kept), "BEGIN PGP MESSAGE") {
		t.Errorf("the file holds the access in plain:\n%s", kept)
	}

	Systems.List, Systems.LastUsedSystemID = nil, 0
	SystemsReadFromFileDecrypt(file)
	if len(Systems.List) != 1 || Systems.List[0].Password != "word-of-the-test" || Systems.LastUsedSystemID != 3 {
		t.Errorf("read back %+v, last id %d", Systems.List, Systems.LastUsedSystemID)
	}
}
