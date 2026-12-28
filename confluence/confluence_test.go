//go:build unit

package confluence

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/treporting/connector"
)

// the bytes of an attachment, with bytes no text would carry
const attachment = "%PDF\x00\xff"

// the answers of a Data Center with a page Specs, id 1, in the space MOT, a
// page SYS below it and an attachment plan.pdf of Specs
var answers = map[string]string{
	"/rest/api/content/1?expand=version": `{"id": "1", "type": "page", "title": "Specs", "version": {"number": 7, "when": "2026-12-01T10:00:00.000Z"}}`,
	"/rest/api/content/2?expand=version": `{"id": "2", "type": "page", "title": "SYS", "version": {"number": 3, "when": "2026-12-02T10:00:00.000Z"}}`,
	"/rest/api/content/11?expand=version": `{"id": "11", "type": "attachment", "title": "plan.pdf",
		"version": {"number": 2, "when": "2026-12-03T10:00:00.000Z"}}`,
	"/rest/api/content?spaceKey=MOT&title=Specs&type=page&expand=version": `{"results": [{"id": "1", "title": "Specs",
		"version": {"number": 7, "when": "2026-12-01T10:00:00.000Z"}}]}`,
	"/rest/api/content?spaceKey=MOT&title=Gone&type=page&expand=version":            `{"results": []}`,
	"/rest/api/content/1/child/attachment?expand=version,metadata.labels&limit=100": `{"results": [{"id": "11", "title": "plan.pdf"}]}`,
	"/rest/api/content/1/child/page?expand=version&limit=100":                       `{"results": [{"id": "2", "title": "SYS"}]}`,
	"/rest/api/content/2/child/attachment?expand=version,metadata.labels&limit=100": `{"results": []}`,
	"/rest/api/content/2/child/page?expand=version&limit=100":                       `{"results": []}`,
	"/rest/api/content/1?expand=body.storage":                                       `{"id": "1", "body": {"storage": {"value": "<p>specs</p>"}}}`,
	"/rest/api/content/11":             `{"id": "11", "_links": {"download": "/download/attachments/1/plan.pdf"}}`,
	"/download/attachments/1/plan.pdf": attachment,
}

// confluence is a connector of a server that answers as a Data Center does,
// and 404 for anything else.
func confluence(t *testing.T) connector.Connector {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if answer, there := answers[r.URL.RequestURI()]; there && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(answer))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"statusCode": 404, "message": "not found"}`))
	}))
	t.Cleanup(server.Close)
	conn, err := New(server.URL, connector.Access{User: "user", Token: "token"})
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

// The url names the system; one that names none is an error.
//
// @implements TC_6@1.1.1, TC_7@1.1.1
func Test_New_TheUrlNamesTheSystem(t *testing.T) {
	conn, err := New("https://motor.example.com/wiki/", connector.Access{})
	if err != nil || conn.Name() != "CONFLUENCE/motor.example.com/wiki" {
		t.Errorf("%v %v", conn, err)
	}
	if _, err := New("motor.example.com", connector.Access{}); err == nil {
		t.Error("a url without a scheme was taken")
	}
}

// Confluence keeps no baselines of its own: there is no library but the one
// a run names.
//
// @implements TC_22@1.1.1
func Test_Labels_None(t *testing.T) {
	if labels, err := confluence(t).Labels(); err != nil || len(labels) != 0 {
		t.Errorf("%v %v, want none", labels, err)
	}
}

// A page named by its id or by its title in a space is the library, with
// its id and the date of its version; a page Confluence does not hold is an
// error with the id, or the space and the title; a revision named is an
// error.
//
// @implements TC_23@1.1.1, TC_24@1.1.1, TC_25@1.1.1, TC_26@1.1.1, TC_27@1.1.1
func Test_At_APageByItsIdOrItsTitle(t *testing.T) {
	conn := confluence(t)
	for _, folder := range []string{"1", "MOT/Specs"} {
		label, err := conn.At("R1", folder, "")
		if err != nil || label.ID != "1" || label.Date.Format("2006-01-02") != "2026-12-01" {
			t.Errorf("%s: %+v %v, want page 1 of 2026-12-01", folder, label, err)
		}
	}
	for folder, want := range map[string][]string{"9": {"9"}, "MOT/Gone": {"MOT", "Gone"}} {
		_, err := conn.At("R1", folder, "")
		for _, part := range want {
			if err == nil || !strings.Contains(err.Error(), part) {
				t.Errorf("%s: %v, want an error naming %s", folder, err, part)
			}
		}
	}
	if _, err := conn.At("R1", "1", "5"); err == nil {
		t.Error("a revision named for a page was taken")
	}
}

// The page of a library, every page below it and their attachments, each
// with its path of page titles from that page down, an attachment with its
// file name after them.
//
// @implements TC_28@1.1.1
func Test_Walk_ThePagesAndTheirAttachments(t *testing.T) {
	var got []string
	err := confluence(t).Walk(connector.Label{Name: "R1", ID: "1"}, func(file connector.File) error {
		got = append(got, file.Path+"="+file.Ref)
		return nil
	})
	want := "/tag/R1/Specs=page:1 /tag/R1/Specs/plan.pdf=attachment:11 /tag/R1/Specs/SYS=page:2"
	if err != nil || strings.Join(got, " ") != want {
		t.Errorf("%v %v\nwant %s", got, err, want)
	}
}

// The text of a page in its storage format, an attachment byte for byte.
//
// @implements TC_33@1.1.1, TC_34@1.1.1
func Test_Content_TheTextAndTheBytes(t *testing.T) {
	conn := confluence(t)
	for ref, want := range map[string]string{"page:1": "<p>specs</p>", "attachment:11": attachment} {
		got, err := conn.Content(connector.Label{}, connector.File{Ref: ref})
		if err != nil || string(got) != want {
			t.Errorf("%s: %q %v, want %q", ref, got, err, want)
		}
	}
}

// The revision of a page or an attachment is its version and the date of
// that version.
//
// @implements TC_29@1.1.1, TC_30@1.1.1
func Test_Revision_TheVersionAndItsDate(t *testing.T) {
	conn := confluence(t)
	for ref, want := range map[string]string{"page:2": "3@2026-12-02T10:00:00Z", "attachment:11": "2@2026-12-03T10:00:00Z"} {
		got, err := conn.Revision(connector.Label{}, connector.File{Ref: ref})
		if err != nil || got != want {
			t.Errorf("%s: %q %v, want %s", ref, got, err, want)
		}
	}
}
