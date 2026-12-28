//go:build unit

package process

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// asPackage is set in the environment of the test binary when a test starts
// it as a package: it then answers the protocol instead of running the tests
const asPackage = "PROCESS_TEST_AS_PACKAGE"

// TestMain runs the tests, or the test binary as a package where a test
// started it as one.
func TestMain(m *testing.M) {

	if kind := os.Getenv(asPackage); kind != "" {
		os.Exit(answer(kind))
	}
	os.Exit(m.Run())
}

// answer is a package of the kind given: to hello it answers its name, the
// kind, its process and the configuration it was handed; to every other
// request nothing. It ends when its stdin closes.
func answer(kind string) int {

	lines := bufio.NewScanner(os.Stdin)
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	out := json.NewEncoder(os.Stdout)
	for lines.Scan() {
		var request Request
		if err := json.Unmarshal(lines.Bytes(), &request); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var response Response
		if request.Op == "hello" {
			response.Name = fmt.Sprintf("%s %d %s", kind, os.Getpid(), request.Configuration)
		}
		if err := out.Encode(response); err != nil {
			return 1
		}
	}
	return 0
}

// started is a package of the kind given, started from the test binary and
// greeted with the configuration given
func started(t *testing.T, kind string, configuration []byte) *Extractor {

	t.Helper()
	t.Setenv(asPackage, kind)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(false, Greeting{Organization: "o", Project: "p", System: "FILE", Repository: "r",
		Configuration: configuration}, program)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := e.Close(); err != nil {
			t.Error(err)
		}
	})
	return e
}

// Two kinds of content, two packages: each a program of its own, each
// handed the configuration with hello, and each named by its answer.
//
// @implements TC_1@1.1.1
func Test_New_APackagePerKindAsAProgramOfItsOwn(t *testing.T) {

	configuration := []byte("organization: o\n")
	pids := map[string]bool{}
	for _, kind := range []string{"yaml", "tests"} {
		name := strings.SplitN(started(t, kind, configuration).GetName(), " ", 3)
		if len(name) != 3 || name[0] != kind {
			t.Fatalf("the package of %s is named %q, want its kind, its process and its configuration", kind, name)
		}
		if name[1] == strconv.Itoa(os.Getpid()) || pids[name[1]] {
			t.Errorf("the package of %s runs in the process %s, the tests in %d: want one of its own each",
				kind, name[1], os.Getpid())
		}
		pids[name[1]] = true
		if name[2] != string(configuration) {
			t.Errorf("the package of %s was handed %q, want %q", kind, name[2], configuration)
		}
	}
}
