package client

import (
	"bytes"
	"encoding/xml"
	"net/http"
	"net/url"
	"fmt"
	"strings"
	"time"
	"io"
	"strconv"
)

// PathEscape escapes all segemnts of a given path
func PathEscape(path string) string {
	s := strings.Split(path, "/")
	for i, e := range s {
		s[i] = url.PathEscape(e)
	}
	return strings.Join(s, "/")
}

// FixSlash appends a trailing / to our string
func FixSlash(s string) string {
	if !strings.HasSuffix(s, "/") {
		s += "/"
	}
	return s
}

// FixSlashes appends and prepends a / if they are missing
func FixSlashes(s string) string {
	//	an empty path is the root, and panicked on s[0] until 2026-12-11
	if s == "" || s[0] != '/' {
		s = "/" + s
	}
	return FixSlash(s)
}

// Join joins two paths
func Join(path0 string, path1 string) string {
	return strings.TrimSuffix(path0, "/") + "/" + strings.TrimPrefix(path1, "/")
}

func parseUint(s *string) uint {
	if n, e := strconv.ParseUint(*s, 10, 32); e == nil {
		return uint(n)
	}
	return 0
}

func parseInt64(s *string) int64 {
	if n, e := strconv.ParseInt(*s, 10, 64); e == nil {
		return n
	}
	return 0
}

func parseModified(s *string) time.Time {
	// Wed, 26 Feb 2014 13:01:34 GMT
	
	if t, e := time.Parse(time.RFC1123, *s); e == nil {
		return t
	}
	return time.Unix(0, 0)
}

func parseXML(data io.Reader, resp interface{}, parse func(resp interface{}) error) error {
	decoder := xml.NewDecoder(data)
	for t, _ := decoder.Token(); t != nil; t, _ = decoder.Token() {
		switch se := t.(type) {
		case xml.StartElement:
			if se.Name.Local == "response" {
				if e := decoder.DecodeElement(resp, &se); e == nil {
					if err := parse(resp); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}



// generates ascii representation of a request
func ToStringRequestFormatted(r *http.Request) string {
	// create return string
	var s []string
	s = append(s, "+ start:request")
	s = append(s, "++ headers")
	// Add the request string
	url := fmt.Sprintf("%v %v %v", r.Method, r.URL, r.Proto)
	s = append(s, url)
	// Add the host
	s = append(s, fmt.Sprintf("Host: %v", r.Host))
	// Loop through headers
	for name, headers := range r.Header {
		name = strings.ToLower(name)
		for _, h := range headers {
			s = append(s, fmt.Sprintf("%v: %v", name, h))
		}
	}

	if r.Body != nil {
		s = append(s, "++ body")
		body, err := io.ReadAll(r.Body)
		if (err != nil) {
			s = append(s, err.Error())
		} else {
			bodyString := string(body)
			s = append(s, bodyString)
		}
		// sets the body for further reading in the chain
		r.Body = io.NopCloser(bytes.NewBuffer(body))
	}
	
	s = append(s, "+ end:request")
	
	// Return the request as a string
	return strings.Join(s, "\n")
}

// generates ascii representation of a response
func ToStringResponseFormatted(r *http.Response) string {
	
	// create return string
	var s []string
	s = append(s, "+ start:response")
	s = append(s, "++ status: " + strconv.Itoa(r.StatusCode))
	s = append(s, "++ headers")
	// Loop through headers
	for name, headers := range r.Header {
		name = strings.ToLower(name)
		for _, h := range headers {
			s = append(s, fmt.Sprintf("%v: %v", name, h))
		}
	}
	 
	if r.Body != nil {
		s = append(s, "++ body")
		body, err := io.ReadAll(r.Body)
		if (err != nil) {
			s = append(s, err.Error())
		} else {
			bodyString := string(body)
			s = append(s, bodyString)
		}
		// sets the body for further reading in the chain
		r.Body = io.NopCloser(bytes.NewBuffer(body))
	}
	
	
	s = append(s, "+ end:response")
	
	// Return the response as a string
	return strings.Join(s, "\n")
}