package client

import (
	"net/http"
)

// NtlmAuth is the login of a server that asks for NTLM: the user, in its
// domain where one is given, and the password
//
//	The handshake itself is the transport's (ntlmClient); Authorize hands
//	it the user and the password as a basic login, which the handshake
//	takes out of the request and never sends as such.
//
// @implements SR_17@1.2.1
type NtlmAuth struct {
	user   string
	pw     string
	domain string
}

// Type identifies the NTLM authenticator
func (n *NtlmAuth) Type() string {
	return "NTLM"
}

// User is the user of the login, DOMAIN\user where a domain is given
func (n *NtlmAuth) User() string {
	if n.domain == "" {
		return n.user
	}
	return n.domain + `\` + n.user
}

// Pass is the password of the login
func (n *NtlmAuth) Pass() string {
	return n.pw
}

// Authorize puts the user and the password into the request for the
// handshake of the transport
func (n *NtlmAuth) Authorize(r *http.Request) {
	r.SetBasicAuth(n.User(), n.pw)
}
