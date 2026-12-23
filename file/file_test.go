//go:build unit

package file

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/treporting/connector"
)

// folder makes a folder of libraries below a temporary one: 1.2.3 with a
// folder in it, 1.2.4 a day older, a file beside them.
func folder(t *testing.T) (connector.Connector, string) {
	t.Helper()

	root := t.TempDir()
	write := func(path, content string, at time.Time) {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(full, at, at); err != nil {
			t.Fatal(err)
		}
	}
	day := func(d int) time.Time { return time.Date(2026, 12, d, 8, 0, 0, 0, time.UTC) }
	write("1.2.3/requirements/software-requirements.yaml", "requirements: []\r\n", day(1))
	write("1.2.3/README.md", "# motor", day(2))
	write("1.2.4/README.md", "# motor", day(3))
	write("README.md", "# libraries", day(3))
	for path, d := range map[string]int{"1.2.3/requirements": 1, "1.2.3": 5, "1.2.4": 4} {
		if err := os.Chtimes(filepath.Join(root, filepath.FromSlash(path)), day(d), day(d)); err != nil {
			t.Fatal(err)
		}
	}
	conn, err := New("file://"+filepath.ToSlash(root), connector.Access{})
	if err != nil {
		t.Fatal(err)
	}
	return conn, root
}

// -at 1.2.3: the folder 1.2.3 below the url; each file with its path below
// it, its content byte for byte, and the date of its last change as its
// identity.
//
// @verifies SR_11@1.1.1, SR_4@1.1.1, SR_6@1.1.1, SR_5@1.1.1
func Test_At_TheFolderNamed(t *testing.T) {

	conn, root := folder(t)
	label, err := conn.At("L050.0", "1.2.3", "")
	if err != nil {
		t.Fatal(err)
	}
	if label.Name != "L050.0" || label.Folder != "1.2.3" || label.Date.Format("2006-01-02") != "2026-12-05" {
		t.Errorf("label %+v", label)
	}
	var files []connector.File
	if err := conn.Walk(label, func(f connector.File) error { files = append(files, f); return nil }); err != nil {
		t.Fatal(err)
	}
	want := []connector.File{
		{Path: "/tag/L050.0/README.md", InRepository: "1.2.3/README.md"},
		{Path: "/tag/L050.0/requirements/software-requirements.yaml", InRepository: "1.2.3/requirements/software-requirements.yaml"},
	}
	if !slices.Equal(files, want) {
		t.Errorf("files\n%v\nwant\n%v", files, want)
	}
	content, err := conn.Content(label, files[1])
	if err != nil || string(content) != "requirements: []\r\n" {
		t.Errorf("content %q, %v: want it byte for byte", content, err)
	}
	if revision, err := conn.Revision(label, files[1]); err != nil || revision != "2026-12-01T08:00:00Z" {
		t.Errorf("revision %s, %v: want the date of the last change", revision, err)
	}
	if conn.Name() != "FILE/"+strings.TrimPrefix(filepath.ToSlash(root), "/") {
		t.Errorf("name %s", conn.Name())
	}
}

// a folder not held, one above the url, and a revision named: errors.
//
// @verifies SR_2@1.1.1, SR_3@1.1.1
func Test_At_AFolderNotHeldOrARevision(t *testing.T) {

	conn, _ := folder(t)
	for _, c := range []struct{ folder, revision, want string }{
		{"1.2.9", "", "1.2.9"},
		{"README.md", "", "holds no folder README.md"},
		{"../other", "", "not below the url"},
		{"1.2.3", "7", "no revisions"},
	} {
		if _, err := conn.At("L", c.folder, c.revision); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s@%s: %v, want %q", c.folder, c.revision, err, c.want)
		}
	}
}

// a library named alone is the folder of its name below the url; oldest
// first by the date of its last change.
//
// @verifies SR_1@1.1.1
func Test_Labels_TheFoldersBelowTheUrl(t *testing.T) {

	conn, _ := folder(t)
	labels, err := conn.Labels()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, label := range labels {
		got = append(got, label.Name)
	}
	if !slices.Equal(got, []string{"1.2.4", "1.2.3"}) {
		t.Errorf("labels %v, want 1.2.4 before 1.2.3", got)
	}
}

// @verifies SR_12@1.1.1
func Test_RootOf_AFileUrl(t *testing.T) {

	for address, want := range map[string]string{
		"file:///data/motor/":         filepath.FromSlash("/data/motor"),
		"file://localhost/data/motor": filepath.FromSlash("/data/motor"),
		"file:///C:/data/motor":       filepath.FromSlash("C:/data/motor"),
	} {
		if got, err := rootOf(address); err != nil || got != want {
			t.Errorf("%s: %s, %v, want %s", address, got, err, want)
		}
	}
	share, err := rootOf("file://server/share/motor")
	if runtime.GOOS == "windows" && (err != nil || share != `\\server\share\motor`) {
		t.Errorf("a share: %s, %v", share, err)
	}
	if runtime.GOOS != "windows" && err == nil {
		t.Errorf("a share taken as %s, where it is mounted at a folder", share)
	}
	for _, address := range []string{"https://example.com/data", "file:///", "/data/motor"} {
		if _, err := rootOf(address); err == nil {
			t.Errorf("%s was taken", address)
		}
	}
	if _, err := New("file:///no/such/folder", connector.Access{}); err == nil {
		t.Error("a folder that is not there was taken")
	}
}
