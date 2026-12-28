//go:build unit

package file

import (
	"io/fs"
	"maps"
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
// @implements TC_6@1.1.1, TC_7@1.1.1, TC_8@1.1.1, TC_14@1.1.1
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
// @implements TC_2@1.1.1, TC_3@1.1.1, TC_4@1.1.1, TC_5@1.1.1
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
// @implements TC_1@1.1.1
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

// @implements TC_15@1.1.1, TC_16@1.1.1, TC_17@1.1.1, TC_18@1.1.1, TC_19@1.1.1, TC_20@1.1.1, TC_21@1.1.1, TC_22@1.1.1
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

// snapshot is every file and folder below root, each with the date of its
// last change and, of a file, its content.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()

	got := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		got[path] = info.ModTime().UTC().Format(time.RFC3339Nano)
		if entry.Type().IsRegular() {
			content, err := os.ReadFile(path) //nolint:gosec // G304: a file of the test's own temporary folder
			if err != nil {
				return err
			}
			got[path] += " " + string(content)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// Reading a library in full - its folders listed, every file walked, its
// content and its revision read - leaves every file and folder as it was,
// and adds none.
//
// @implements TC_9@1.1.1
func Test_Read_ChangesNothing(t *testing.T) {

	conn, root := folder(t)
	before := snapshot(t, root)
	if _, err := conn.Labels(); err != nil {
		t.Fatal(err)
	}
	label, err := conn.At("L050.0", "1.2.3", "")
	if err != nil {
		t.Fatal(err)
	}
	err = conn.Walk(label, func(f connector.File) error {
		if _, err := conn.Content(label, f); err != nil {
			return err
		}
		_, err := conn.Revision(label, f)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if after := snapshot(t, root); !maps.Equal(before, after) {
		t.Errorf("after the read\n%v\nwant\n%v", after, before)
	}
}

// An access with no user, no password and no token reads what the process
// may read.
//
// @implements TC_10@1.1.1
func Test_NoAccess_ReadsWhatTheProcessMay(t *testing.T) {

	conn, _ := folder(t)
	label, err := conn.At("L050.0", "1.2.3", "")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	err = conn.Walk(label, func(f connector.File) error {
		n++
		_, err := conn.Content(label, f)
		return err
	})
	if err != nil || n != 2 {
		t.Errorf("%d files read, %v: want both files of the library", n, err)
	}
}

// A file the process may not read is an error naming the file; the
// connector asks for no access of its own.
//
// @implements TC_11@1.1.1
func Test_NoAccess_AFileTheProcessMayNotRead(t *testing.T) {

	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the mode of a file keeps neither Windows nor root from reading it")
	}
	conn, root := folder(t)
	locked := filepath.Join(root, "1.2.3", "README.md")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o600) })
	label, err := conn.At("L050.0", "1.2.3", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.Content(label, connector.File{Path: "/tag/L050.0/README.md", InRepository: "1.2.3/README.md"})
	if err == nil || !strings.Contains(err.Error(), filepath.Join("1.2.3", "README.md")) {
		t.Errorf("a file the process may not read: %v, want an error naming it", err)
	}
}

// A file named by its path below the folder of a library is read; a path
// that names no file is an error naming the path.
//
// @implements TC_12@1.1.1, TC_13@1.1.1
func Test_Content_AFileByItsPath(t *testing.T) {

	conn, _ := folder(t)
	label, err := conn.At("L050.0", "1.2.3", "")
	if err != nil {
		t.Fatal(err)
	}
	content, err := conn.Content(label, connector.File{InRepository: "1.2.3/README.md"})
	if err != nil || string(content) != "# motor" {
		t.Errorf("content %q, %v", content, err)
	}
	_, err = conn.Content(label, connector.File{InRepository: "1.2.3/no-such-file.md"})
	if err == nil || !strings.Contains(err.Error(), filepath.Join("1.2.3", "no-such-file.md")) {
		t.Errorf("a path that names no file: %v, want an error naming it", err)
	}
}

// A link in the folder of a library to a folder outside it is not followed:
// the files of the library alone, none below the link.
//
// @implements TC_23@1.1.1
func Test_Walk_FollowsNoLink(t *testing.T) {

	if runtime.GOOS == "windows" {
		t.Skip("a link needs a privilege on Windows")
	}
	conn, root := folder(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "1.2.3", "linked")); err != nil {
		t.Fatal(err)
	}
	label, err := conn.At("L050.0", "1.2.3", "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := conn.Walk(label, func(f connector.File) error { got = append(got, f.InRepository); return nil }); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"1.2.3/README.md", "1.2.3/requirements/software-requirements.yaml"}) {
		t.Errorf("files %v, want the two of the library and nothing below the link", got)
	}
}
