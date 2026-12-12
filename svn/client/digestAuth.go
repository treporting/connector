package client

import (
	"crypto/md5" //nolint:gosec // G501: digest is MD5, as the server asks (RFC 7616)
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
)

// DigestAuth structure holds our credentials
//
//	The parts the server named in its challenge, read once and not written
//	again: each request makes its own copy with its method and uri, so that
//	requests at the same time do not write into one map. nc counts the
//	requests made with the server's nonce, as RFC 7616 asks.
type DigestAuth struct {
	user        string
	pw          string
	digestParts map[string]string
	nc          atomic.Uint32
}

// Type identifies the DigestAuthenticator
func (d *DigestAuth) Type() string {
	return "DigestAuth"
}

// User holds the DigestAuth username
func (d *DigestAuth) User() string {
	return d.user
}

// Pass holds the DigestAuth password
func (d *DigestAuth) Pass() string {
	return d.pw
}

// Authorize the current request
//
//	The uri is the one the request asks, path and query, as the server
//	checks it - it was the path relative to the root of the repository until
//	2026-12-11, which no server accepts (SR_17).
func (d *DigestAuth) Authorize(r *http.Request) {
	parts := make(map[string]string, len(d.digestParts)+5)
	for k, v := range d.digestParts {
		parts[k] = v
	}
	parts["uri"] = r.URL.RequestURI()
	parts["method"] = r.Method
	parts["username"] = d.user
	parts["password"] = d.pw
	parts["nc"] = fmt.Sprintf("%08x", d.nc.Add(1))
	r.Header.Set("Authorization", getDigestAuthorization(parts))
}

// digestParts are the parts of a digest challenge, e.g.
// Digest realm="svn", nonce="abc", qop="auth,auth-int", algorithm=MD5.
//
//	The challenge given, which the caller picked out of the
//	WWW-Authenticate headers - the first of them was read until 2026-12-11,
//	also where it was Basic's. A quoted value keeps its commas: it was split
//	at every comma, so qop="auth,auth-int" became "auth and a part with no
//	name. Of the qops offered auth is taken, the one this client answers.
func digestParts(challenge string) map[string]string {

	result := map[string]string{}
	rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(challenge), "Digest"))
	for rest != "" {
		name, value, found := strings.Cut(rest, "=")
		if !found {
			break
		}
		name = strings.ToLower(strings.TrimSpace(name))
		value = strings.TrimLeft(value, " ")
		if strings.HasPrefix(value, `"`) {
			end := strings.Index(value[1:], `"`)
			if end < 0 {
				end = len(value) - 1
			}
			result[name] = value[1 : end+1]
			rest = value[end+2:]
		} else {
			comma := strings.Index(value, ",")
			if comma < 0 {
				comma = len(value)
			}
			result[name] = strings.TrimSpace(value[:comma])
			rest = value[comma:]
		}
		rest = strings.TrimLeft(rest, ", ")
	}
	if qops, there := result["qop"]; there {
		result["qop"] = ""
		for _, qop := range strings.Split(qops, ",") {
			if strings.TrimSpace(qop) == "auth" {
				result["qop"] = "auth"
			}
		}
	}
	return result
}

func getMD5(text string) string {
	hasher := md5.New() //nolint:gosec // G401: digest is MD5, as the server asks (RFC 7616)
	hasher.Write([]byte(text))
	return hex.EncodeToString(hasher.Sum(nil))
}

func getCnonce() string {
	b := make([]byte, 8)
	//	crypto/rand never fails to fill it (Go 1.24 on)
	_, _ = io.ReadFull(rand.Reader, b)
	return fmt.Sprintf("%x", b)[:16]
}

func getDigestAuthorization(digestParts map[string]string) string {
	d := digestParts
	// These are the correct ha1 and ha2 for qop=auth. We should probably check for other types of qop.

	var (
		ha1        string
		ha2        string
		nonceCount = d["nc"]
		cnonce     = getCnonce()
		response   string
	)

	// 'ha1' value depends on value of "algorithm" field
	switch d["algorithm"] {
	case "MD5", "":
		ha1 = getMD5(d["username"] + ":" + d["realm"] + ":" + d["password"])
	case "MD5-sess":
		ha1 = getMD5(
			fmt.Sprintf("%s:%v:%s",
				getMD5(d["username"]+":"+d["realm"]+":"+d["password"]),
				nonceCount,
				cnonce,
			),
		)
	}

	// 'ha2' value depends on value of "qop" field
	switch d["qop"] {
	case "auth", "":
		ha2 = getMD5(d["method"] + ":" + d["uri"])
	case "auth-int":
		if d["entityBody"] != "" {
			ha2 = getMD5(d["method"] + ":" + d["uri"] + ":" + getMD5(d["entityBody"]))
		}
	}

	// 'response' value depends on value of "qop" field
	switch d["qop"] {
	case "":
		response = getMD5(
			fmt.Sprintf("%s:%s:%s",
				ha1,
				d["nonce"],
				ha2,
			),
		)
	case "auth", "auth-int":
		response = getMD5(
			fmt.Sprintf("%s:%s:%v:%s:%s:%s",
				ha1,
				d["nonce"],
				nonceCount,
				cnonce,
				d["qop"],
				ha2,
			),
		)
	}

	authorization := fmt.Sprintf(`Digest username="%s", realm="%s", nonce="%s", uri="%s", nc=%v, cnonce="%s", response="%s"`,
		d["username"], d["realm"], d["nonce"], d["uri"], nonceCount, cnonce, response)

	if d["qop"] != "" {
		authorization += fmt.Sprintf(`, qop=%s`, d["qop"])
	}

	if d["opaque"] != "" {
		authorization += fmt.Sprintf(`, opaque="%s"`, d["opaque"])
	}

	return authorization
}