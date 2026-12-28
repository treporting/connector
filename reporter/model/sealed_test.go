//go:build unit

package model

import (
	"strings"
	"testing"
)

// a message sealed is opened with the same passphrase, and not with another
//
// @implements TC_32@1.1.1
func Test_Seal_Open(t *testing.T) {

	sealed, err := Seal([]byte("the systems"), []byte("passphrase of the test"))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"salt"`, `"iv"`, `"ciphertext"`} {
		if !strings.Contains(string(sealed), field) {
			t.Errorf("%s has no %s", sealed, field)
		}
	}
	opened, err := Open(sealed, []byte("passphrase of the test"))
	if err != nil || string(opened) != "the systems" {
		t.Errorf("Open = %q, %v", opened, err)
	}
	if _, err := Open(sealed, []byte("another")); err == nil {
		t.Error("opened with another passphrase")
	}
}

// what the Web Crypto API of the browser sealed - written once by sealed.js
// of viewer-connector, in node - is opened here
//
// @implements TC_28@1.1.1
func Test_Open_WhatTheBrowserSealed(t *testing.T) {

	const browser = `{"salt":"3Bkqde0nfiQxCImq/iQTPQ==","iv":"eAn49j69I6GiIwXd","ciphertext":"C6YGSowqf10hijTDtJxGEzAoiZec1tj5W3VrkAGG0mqfhtBIxsz/8fP55SQ9E+JGVg=="}`
	opened, err := Open([]byte(browser), []byte("passphrase of the test"))
	if err != nil || string(opened) != `{"system":"GITHUB","name":"code"}` {
		t.Errorf("Open = %q, %v", opened, err)
	}
}

// what is no sealed message is said so
//
// @implements TC_40@1.1.1
func Test_Open_NoSealedMessage(t *testing.T) {

	for _, body := range []string{"no system", `{"salt":"x","iv":"y","ciphertext":"z"}`, `{}`} {
		if _, err := Open([]byte(body), []byte("passphrase of the test")); err == nil {
			t.Errorf("Open(%s) answered no error", body)
		}
	}
}
