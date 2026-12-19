package routers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Two limits on what a handler here may spend talking to a technical system.
//
//	This service answers a browser. A request that never returns costs more
//	than a request that fails: nginx gives up after 60 seconds and reports 504,
//	while the handler behind it keeps running - fiber does not cancel it when
//	the client disconnects. Measured on 2026-08-26, one abandoned call to
//	/github/organizations went on for 9m31s after nginx had already answered
//	504, and the container sat at 43 MiB with two of them still running.
//
//	Both limits are set here rather than in the client packages. The
//	connectors extractor-trace runs use the same clients to extract for minutes
//	at a time with nobody waiting on them; ten seconds would be wrong for them
//	and is right here, and that difference belongs to the caller.
const (
	// outboundTimeout bounds one request - a host that accepts the connection
	// and then goes quiet.
	outboundTimeout = 5 * time.Second

	// outboundBudget bounds all requests one handler makes, together.
	//
	//	outboundTimeout alone does not do this, and that is not a subtlety:
	//	http.Client.Timeout applies per request. Against the public GITHUB the
	//	organizations call returned 200 after 77 seconds having fetched 242
	//	pages, every single one of them well inside five seconds. A host that
	//	answers quickly and forever is bounded only by the loop, and the loops
	//	live in the client packages.
	//
	//	Ten seconds because nginx allows 60 and a person watching a page has
	//	given up long before that. A request already in flight when the budget
	//	runs out still gets its five seconds, so the true ceiling is fifteen.
	outboundBudget = 10 * time.Second
)

// deadlineTransport refuses to start a request once the budget is spent.
//
//	It wraps rather than replaces, because the transport it is given carries
//	the TLS configuration the client was built with - replacing it would
//	quietly re-enable certificate validation on a system configured to skip it,
//	or the reverse.
//
//	Refusing is enough to end a paging loop: the loops break when a request
//	fails and return what they have gathered so far.
type deadlineTransport struct {
	inner    http.RoundTripper
	deadline time.Time
}

// Deadline is when the budget is spent; a client that waits for the rate
// limit of its system waits no longer than this.
func (t *deadlineTransport) Deadline() time.Time { return t.deadline }

func (t *deadlineTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !time.Now().Before(t.deadline) {
		return nil, fmt.Errorf("outbound budget of %s spent, not starting %s", outboundBudget, req.URL)
	}
	return t.inner.RoundTrip(req)
}

// boundOutbound puts both limits on one client, for one handler.
//
//	Call it on every client a handler builds, and build a client per handler -
//	the deadline starts now, so a client kept between requests would arrive at
//	the second one with its budget already gone.
//
//	The svn client is the exception and gets only the per-request timeout,
//	through its SetTimeout. Its http.Client is unexported, and its SetTransport
//	is no way in: there is no matching getter, so wrapping would mean guessing
//	what to wrap, and what it builds is an NTLM transport. Losing that to a
//	deadline nobody needed would be the worse trade - the two places it is used
//	here test a connection with a single request and do not page.
func boundOutbound(c *http.Client) {
	c.Timeout = outboundTimeout

	inner := c.Transport
	if inner == nil {
		inner = http.DefaultTransport
	}
	c.Transport = &deadlineTransport{
		inner:    inner,
		deadline: time.Now().Add(outboundBudget),
	}
}

// answerFromSystem sends what a technical system returned, or says why it did not.
//
//	502 rather than 500, because the failure is the system behind us and not the
//	request that arrived here. The distinction matters to whoever reads the log:
//	a 500 sends them into this code, a 502 sends them to jira or github.
//
//	The alternative these handlers used until 2026-08-26 was to answer 200 with
//	whatever the client had returned, which for a failure was an empty list. A
//	page cannot tell that from an empty system, and neither could anyone
//	reading the log.
func answerFromSystem(c *fiber.Ctx, system string, data any, err error) error {
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{
			"error":  err.Error(),
			"system": system,
		})
	}
	return c.Status(http.StatusOK).JSON(data)
}

// What neither limit fixes, and it is the more serious of the three
//
//	When a request fails, those loops break and return what they have gathered
//	so far - so a short list arrives with status 200 and no sign that it is
//	short. Seen at its worst on 2026-08-26: the first page failed and the
//	handler answered 200 with `null` in 1.28 seconds, which a page cannot tell
//	from "this system has no organizations".
//
//	The budget above makes that outcome more likely rather than less, since a
//	spent budget is exactly such a failure. It is being repaired in the client
//	itself, where the loop is.
