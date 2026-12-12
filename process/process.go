// Package process runs an extractor as a program of its own.
//
// An Extractor here implements the interface every connector asks of its
// listeners - GetName, Check, ReadContent, MarkWithTag - and hands each call
// on to a separate program. That program is not linked in: it is named on
// the command line, so an extractor is added or replaced without building
// the connector again.
//
// The protocol is one JSON object per line. The connector writes a Request
// on the program's stdin; the program answers each one with one Response on
// its stdout. Whatever the program prints on stderr is passed through, so
// stdout stays the protocol only. When the walk is done, Close shuts stdin;
// the program finishes its work - links, for instance - and exits.
//
//	{"op":"hello","organization":"o","project":"p","system":"s",
//	 "configuration":"<base64>"}                                  -> {"name":"yaml v0.2"}
//	{"op":"tag","path":"T045","storedAt":"..","baseline":"<sha>"} -> {}
//	{"op":"tag","path":"0.1.0","release":"T001",...}              -> {}
//	{"op":"check","baseline":"..","action":"modify","path":".."}  -> {"want":true}
//	{"op":"content",...,"content":"<base64>"}                     -> {"want":true}
//	{"op":"revision","path":"..","revision":"<sha>"}              -> {}
//
// hello comes once, for the one repository a run reads, with the
// configuration the operator gathered for its project
// (connector/configuration): the program learns from it what
// the repository does not say - the head, the subsystems, which library a
// release delivers.
//
// tag opens a baseline: the files that follow are its own, until the next
// tag. The host sends it before each walk, for a branch with the branch's
// name. A tag that names a release is a library of a subsystem delivered
// into that release: the files that follow are that release's, with the tag
// as their library - the configuration says which release. A
// program that kept what a file holds answers its content with want,
// and is then told the file's revision - the commit that last changed it up
// to that label, which the host has and the program does not. Asked only for
// the files kept, because it costs a call to the system each: a program that
// wants every yaml to read its type keeps few of them.
//
// A Response with "error" set is the call's error.
package process

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// Request is one call of the connector, as the program reads it.
type Request struct {
	Op           string `json:"op"`
	Organization string `json:"organization,omitempty"`
	Project      string `json:"project,omitempty"`
	Base         string `json:"base,omitempty"`
	System       string `json:"system,omitempty"`
	// the repository the files come from, with hello: the configuration
	// says which levels of it are read
	Repository string    `json:"repository,omitempty"`
	Baseline   string    `json:"baseline,omitempty"`
	Release    string    `json:"release,omitempty"`
	Action     string    `json:"action,omitempty"`
	StoredAt   time.Time `json:"storedAt,omitempty"`
	Path       string    `json:"path,omitempty"`
	// the kind of the file, the extension of its path, e.g. yaml - with
	// check and content, from extractor-trace
	Kind     string `json:"kind,omitempty"`
	Revision string `json:"revision,omitempty"`
	Content  []byte `json:"content,omitempty"`
	// the configuration of the project, with hello
	Configuration []byte `json:"configuration,omitempty"`
}

// Greeting is what the program is told at its start: whose files follow,
// from where, and the configuration of their project.
type Greeting struct {
	Organization, Project, Base, System, Repository string
	Configuration                                   []byte
}

// Response is the program's answer to one Request.
type Response struct {
	Name  string `json:"name,omitempty"`
	Want  bool   `json:"want,omitempty"`
	Error string `json:"error,omitempty"`
}

// Extractor is the program, as a listener of a connector.
type Extractor struct {
	verbose bool
	name    string
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  *bufio.Reader

	// Revision says the revision of a file as the connector names it. Unset,
	// a file is handed over without one.
	Revision func(path string) (string, error)

	// Within says whether a file, as the connector names it, belongs to
	// the run: one below the folder of the subsystem, where a repository
	// holds several. Unset, every file does. A file outside is not offered
	// to the program at all, so it is never asked for it.
	Within func(path string) bool
}

// New starts the program and greets it - hello hands it the configuration;
// its answer names it.
//
// @implements SR_1@1.1.1
func New(verbose bool, greeting Greeting, program string, args ...string) (*Extractor, error) {

	cmd := exec.Command(program, args...) //nolint:gosec // G204: the package the operator names on the command line
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting %s: %w", program, err)
	}

	e := &Extractor{verbose: verbose, name: program, cmd: cmd, stdin: stdin,
		stdout: bufio.NewReaderSize(stdout, 1<<20)}

	if err := e.hello(greeting); err != nil {
		return nil, err
	}
	fmt.Println(". extractor = " + e.name + ", a program of its own: " + program)

	return e, nil
}

// hello greets the program at its start.
func (e *Extractor) hello(greeting Greeting) error {

	answer, err := e.call(Request{Op: "hello", Organization: greeting.Organization, Project: greeting.Project,
		Base: greeting.Base, System: greeting.System, Repository: greeting.Repository,
		Configuration: greeting.Configuration})
	if err != nil {
		return fmt.Errorf("greeting %s: %w", e.name, err)
	}
	if answer.Name != "" {
		e.name = answer.Name
	}
	return nil
}

// call writes one request and reads its one answer.
func (e *Extractor) call(request Request) (Response, error) {

	var answer Response

	line, err := json.Marshal(request)
	if err != nil {
		return answer, err
	}
	if _, err = e.stdin.Write(append(line, '\n')); err != nil {
		return answer, err
	}

	reply, err := e.stdout.ReadBytes('\n')
	if err != nil {
		return answer, fmt.Errorf("no answer to %s: %w", request.Op, err)
	}
	if err = json.Unmarshal(reply, &answer); err != nil {
		return answer, fmt.Errorf("answer to %s is no JSON: %w", request.Op, err)
	}
	if answer.Error != "" {
		return answer, errors.New(answer.Error)
	}
	return answer, nil
}

func (e *Extractor) GetName() string {
	return e.name
}

// Check asks the program whether it wants the content of path.
//
//	An error is a no: the connector has no way to hear it, so it is printed.
func (e *Extractor) Check(baseline string, action string, storedAt time.Time, path string) bool {

	if e.Within != nil && !e.Within(path) {
		return false
	}
	want, err := e.Wants(baseline, action, storedAt, path, "")
	if err != nil {
		fmt.Println(". error: check " + path + " at " + e.name + ": " + err.Error())
		return false
	}
	return want
}

// Wants asks the program whether it wants the content of path, of the kind
// given, and gives the error of the call - for a caller that counts it, as
// extractor-trace does.
func (e *Extractor) Wants(baseline string, action string, storedAt time.Time, path, kind string) (bool, error) {

	answer, err := e.call(Request{Op: "check", Baseline: baseline, Action: action, StoredAt: storedAt, Path: path, Kind: kind})
	if err != nil {
		return false, err
	}
	return answer.Want, nil
}

// ReadContentOfKind is ReadContent with the kind of the file.
func (e *Extractor) ReadContentOfKind(baseline string, action string, storedAt time.Time, path, kind string,
	content []byte) error {

	answer, err := e.call(Request{Op: "content", Baseline: baseline, Action: action, StoredAt: storedAt,
		Path: path, Kind: kind, Content: content})
	if err != nil || !answer.Want || e.Revision == nil {
		return err
	}
	revision, err := e.Revision(path)
	if err != nil {
		return fmt.Errorf("revision of %s: %w", path, err)
	}
	_, err = e.call(Request{Op: "revision", Path: path, Revision: revision})
	return err
}

// ReadContent hands the program the content it asked for, and the revision
// of the file once the program has kept it.
func (e *Extractor) ReadContent(baseline string, action string, storedAt time.Time, path string, content []byte) error {

	answer, err := e.call(Request{Op: "content", Baseline: baseline, Action: action, StoredAt: storedAt,
		Path: path, Content: content})
	if err != nil || !answer.Want || e.Revision == nil {
		return err
	}

	revision, err := e.Revision(path)
	if err != nil {
		return fmt.Errorf("revision of %s: %w", path, err)
	}
	_, err = e.call(Request{Op: "revision", Path: path, Revision: revision})
	return err
}

// MarkWithTag opens the baseline tag for the files that follow.
func (e *Extractor) MarkWithTag(baseline string, storedAt time.Time, tag string) error {

	_, err := e.call(Request{Op: "tag", Baseline: baseline, StoredAt: storedAt, Path: tag})
	return err
}

// MarkWithTagInto opens the library tag of a subsystem, delivered into release.
func (e *Extractor) MarkWithTagInto(baseline string, storedAt time.Time, tag, release string) error {

	_, err := e.call(Request{Op: "tag", Baseline: baseline, StoredAt: storedAt, Path: tag, Release: release})
	return err
}

// Close ends the walk for the program and waits until it has finished.
func (e *Extractor) Close() error {

	if err := e.stdin.Close(); err != nil {
		return err
	}
	return e.cmd.Wait()
}
