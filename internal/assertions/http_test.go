// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestHTTPStatus runs all HTTP status assertions against a unified set of handlers.
//
// The expected pass/fail is determined by [expectedHTTPStatus].
func TestHTTPStatus(t *testing.T) {
	t.Parallel()

	for tc := range httpStatusCases() {
		t.Run(tc.name, testAllHTTPStatusAssertions(tc))
	}
}

// TestHTTPBody runs all HTTP body assertions against a unified set of cases.
//
// The expected pass/fail is determined by [expectedHTTPBody].
func TestHTTPBody(t *testing.T) {
	t.Parallel()

	for tc := range httpBodyCases() {
		t.Run(tc.name, testAllHTTPBodyAssertions(tc))
	}
}

// TestHTTPStatusRanges checks the bounds of the ranges of status codes.
func TestHTTPStatusRanges(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		code int
		kind handlerKind
	}{
		{199, otherHandler},
		{http.StatusOK, successHandler},
		{http.StatusPartialContent, successHandler},
		{http.StatusMultiStatus, successHandler},
		{http.StatusAlreadyReported, successHandler},
		{http.StatusIMUsed, successHandler},
		{299, successHandler},
		{http.StatusMultipleChoices, redirectHandler},
		{http.StatusPermanentRedirect, redirectHandler},
		{399, redirectHandler},
		{http.StatusBadRequest, errorHandler},
		{599, errorHandler},
	} {
		handler := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.code) }

		t.Run(strconv.Itoa(tc.code), testAllHTTPStatusAssertions(httpStatusTestCase{
			handler: handler, kind: tc.kind, code: tc.code, method: http.MethodGet,
		}))
	}
}

// TestHTTPQuery checks that the values are added to the query of the URL.
func TestHTTPQuery(t *testing.T) {
	t.Parallel()

	name := url.Values{"name": {"World"}}
	for title, tc := range map[string]struct {
		url    string
		values url.Values
		want   string // the URL received by the handler, and shown in failures
	}{
		"no query":                {"/hello", nil, "/hello"},
		"no query, empty values":  {"/hello", url.Values{}, "/hello"},
		"values only":             {"/hello", name, "/hello?name=World"},
		"query only":              {"/hello?lang=en", nil, "/hello?lang=en"},
		"query and values":        {"/hello?lang=en", name, "/hello?lang=en&name=World"},
		"query order is kept":     {"/hello?z=1&a=2", name, "/hello?z=1&a=2&name=World"},
		"same key":                {"/hello?name=Bob", name, "/hello?name=Bob&name=World"},
		"empty query and values":  {"/hello?", name, "/hello?name=World"},
		"fragment":                {"/hello#sec", name, "/hello?name=World#sec"},
		"query, fragment, values": {"/hello?lang=en#sec", name, "/hello?lang=en&name=World#sec"},
		"absolute URL":            {"http://localhost/a?lang=en", name, "http://localhost/a?lang=en&name=World"},
	} {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			echo := func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.URL.String()) } //nolint:gosec // G705: XSS via taint analysis but okay in tests
			if got := HTTPBody(echo, http.MethodGet, tc.url, tc.values); got != tc.want {
				t.Errorf("HTTPBody: expected the handler to receive %q, got %q", tc.want, got)
			}

			var got string
			record := func(_ http.ResponseWriter, r *http.Request) { got = r.URL.String() }
			HTTPSuccess(new(mockT), record, http.MethodGet, tc.url, tc.values)
			if got != tc.want {
				t.Errorf("HTTPSuccess: expected the handler to receive %q, got %q", tc.want, got)
			}

			for assertionName, assertion := range map[string]func(T) bool{
				"HTTPError": func(t T) bool { return HTTPError(t, echo, http.MethodGet, tc.url, tc.values) },
				"HTTPBodyContains": func(t T) bool {
					return HTTPBodyContains(t, httpOK, http.MethodGet, tc.url, tc.values, "missing")
				},
				"HTTPBodyNotContains": func(t T) bool {
					return HTTPBodyNotContains(t, httpReadBody, http.MethodGet, tc.url, tc.values, "hello")
				},
			} {
				mock := new(captureT)
				if assertion(mock) {
					t.Errorf("%s: expected the assertion to fail", assertionName)
				}
				if want := strconv.Quote(tc.want); !strings.Contains(mock.msg, want) {
					t.Errorf("%s: expected the failure to contain %s, got:%s", assertionName, want, mock.msg)
				}
			}
		})
	}
}

// TestURLEq checks each pair of URLs in both directions.
func TestURLEq(t *testing.T) {
	t.Parallel()

	for tc := range urlEqCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			shouldPassOrFail(t, mock, URLEq(mock, tc.left, tc.right), tc.shouldPass)

			mock = new(mockT)
			shouldPassOrFail(t, mock, URLEq(mock, tc.right, tc.left), tc.shouldPass)
		})
	}
}

// FuzzURLEq checks that a URL is equivalent to itself, and to the same URL with its query sorted.
func FuzzURLEq(f *testing.F) {
	for _, seed := range []string{
		"", "/", "//", "a:b", "http://u:p@HOST:80/a%2Fb/../c d?x=1&x=2&y#f", "mailto:a@host", "/?a=%zz", "http://[::1%25en0]/", "*",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		_, query, err := parseURL(raw)
		if err != nil {
			if URLEq(new(mockT), raw, raw) {
				t.Errorf("expected %q to be rejected", raw)
			}

			return
		}

		URLEq(t, raw, raw)
		beforeFragment, fragment, _ := strings.Cut(raw, "#")
		beforeQuery, _, _ := strings.Cut(beforeFragment, "?")
		if sorted := beforeQuery + "?" + query.Encode() + "#" + fragment; !URLEq(t, raw, sorted) {
			t.Errorf("%q should be equivalent to %q", raw, sorted)
		}
	})
}

func TestHTTPErrorMessages(t *testing.T) {
	t.Parallel()

	runFailCases(t, httpFailCases())
}

// ============================================================================
// Unified HTTP status assertion tests (truth matrix pattern)
// ============================================================================

// handlerKind represents the HTTP response category of a handler.
type handlerKind int

const (
	successHandler    handlerKind = iota // 2xx
	redirectHandler                      // 3xx
	errorHandler                         // 4xx/5xx
	otherHandler                         // 1xx or other non-standard
	badRequestHandler                    // request construction fails (e.g. invalid method)
)

type httpAssertionKind int

const (
	httpSuccessAssertion httpAssertionKind = iota
	httpRedirectAssertion
	httpErrorAssertion
)

func testAllHTTPStatusAssertions(tc httpStatusTestCase) func(*testing.T) {
	return func(t *testing.T) {
		t.Run("HTTPSuccess", func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			res := HTTPSuccess(mock, tc.handler, tc.method, "/", tc.params)
			shouldPassOrFail(t, mock, res, expectedHTTPStatus(httpSuccessAssertion, tc.kind))
		})

		t.Run("HTTPRedirect", func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			res := HTTPRedirect(mock, tc.handler, tc.method, "/", tc.params)
			shouldPassOrFail(t, mock, res, expectedHTTPStatus(httpRedirectAssertion, tc.kind))
		})

		t.Run("HTTPError", func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			res := HTTPError(mock, tc.handler, tc.method, "/", tc.params)
			shouldPassOrFail(t, mock, res, expectedHTTPStatus(httpErrorAssertion, tc.kind))
		})

		t.Run("HTTPStatusCode/match", func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			res := HTTPStatusCode(mock, tc.handler, tc.method, "/", tc.params, tc.code)
			shouldPassOrFail(t, mock, res, tc.kind != badRequestHandler)
		})

		t.Run("HTTPStatusCode/mismatch", func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			res := HTTPStatusCode(mock, tc.handler, tc.method, "/", tc.params, 0)
			shouldPassOrFail(t, mock, res, false)
		})
	}
}

// ============================================================================
// Unified HTTP body assertion tests (truth matrix pattern)
// ============================================================================

// bodyMatchKind represents whether a string is found in the response body.
type bodyMatchKind int

const (
	bodyMatches    bodyMatchKind = iota // string is found in response body
	bodyMisses                          // string is not found in response body
	badRequestBody                      // request construction fails (e.g. invalid method)
)

type httpBodyAssertionKind int

const (
	httpBodyContainsAssertion httpBodyAssertionKind = iota
	httpBodyNotContainsAssertion
)

func testAllHTTPBodyAssertions(tc httpBodyTestCase) func(*testing.T) {
	return func(t *testing.T) {
		t.Run("HTTPBodyContains", func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			res := HTTPBodyContains(mock, tc.handler, tc.method, "/", tc.params, tc.str)
			shouldPassOrFail(t, mock, res, expectedHTTPBody(httpBodyContainsAssertion, tc.kind))
		})

		t.Run("HTTPBodyNotContains", func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			res := HTTPBodyNotContains(mock, tc.handler, tc.method, "/", tc.params, tc.str)
			shouldPassOrFail(t, mock, res, expectedHTTPBody(httpBodyNotContainsAssertion, tc.kind))
		})
	}
}

// ============================================================================
// HTTP status test cases
// ============================================================================

type httpStatusTestCase struct {
	name    string
	handler http.HandlerFunc
	kind    handlerKind
	code    int        // actual HTTP status code returned by the handler
	method  string     // HTTP method for the request
	params  url.Values // optional query params (nil for none)
}

func httpStatusCases() iter.Seq[httpStatusTestCase] {
	return slices.Values([]httpStatusTestCase{
		{"ok", httpOK, successHandler, http.StatusOK, "GET", nil},
		{"ok/with-params", httpOK, successHandler, http.StatusOK, "GET", url.Values{"id": {"12345"}}},
		{"redirect", httpRedirect, redirectHandler, http.StatusTemporaryRedirect, "GET", nil},
		{"error", httpError, errorHandler, http.StatusInternalServerError, "GET", nil},
		{"status-code-1xx", httpStatusCode, otherHandler, http.StatusSwitchingProtocols, "GET", nil},
		{"read-body", httpReadBody, successHandler, http.StatusOK, "GET", nil},
		{"bad-method", httpOK, badRequestHandler, http.StatusOK, "BAD METHOD", nil},
	})
}

// expectedHTTPStatus determines the expected pass/fail for each assertion based on handler kind.
func expectedHTTPStatus(assertion httpAssertionKind, kind handlerKind) bool {
	switch assertion {
	case httpSuccessAssertion:
		return kind == successHandler
	case httpRedirectAssertion:
		return kind == redirectHandler
	case httpErrorAssertion:
		return kind == errorHandler
	default:
		panic(fmt.Errorf("test case configuration error: invalid httpAssertionKind: %d", assertion))
	}
}

// ============================================================================
// HTTP Body tests
// ============================================================================

type httpBodyTestCase struct {
	name    string
	handler http.HandlerFunc
	method  string
	params  url.Values
	str     string
	kind    bodyMatchKind
}

func httpBodyCases() iter.Seq[httpBodyTestCase] {
	p := url.Values{"name": []string{"World"}}

	return slices.Values([]httpBodyTestCase{
		{"full-match", httpHelloName, "GET", p, "Hello, World!", bodyMatches},
		{"partial-match", httpHelloName, "GET", p, "World", bodyMatches},
		{"case-sensitive-miss", httpHelloName, "GET", p, "world", bodyMisses},
		{"read-body-handler", httpReadBody, "GET", nil, "hello", bodyMatches},
		{"bad-method", httpHelloName, "BAD METHOD", nil, "Hello", badRequestBody},
		{"bad-method/empty-string", httpHelloName, "BAD METHOD", nil, "", badRequestBody},
	})
}

// expectedHTTPBody determines the expected pass/fail for each assertion based on body match kind.
func expectedHTTPBody(assertion httpBodyAssertionKind, kind bodyMatchKind) bool {
	switch assertion {
	case httpBodyContainsAssertion:
		return kind == bodyMatches
	case httpBodyNotContainsAssertion:
		return kind == bodyMisses
	default:
		panic(fmt.Errorf("test case configuration error: invalid httpBodyAssertionKind: %d", assertion))
	}
}

// ============================================================================
// URLEq test cases
// ============================================================================

type urlEqCase struct {
	name        string
	left, right string
	shouldPass  bool
}

func urlEqCases() iter.Seq[urlEqCase] {
	return slices.Values([]urlEqCase{
		{"empty", "", "", true},
		{"identical", "http://u:p@host:80/a/b?x=1#f", "http://u:p@host:80/a/b?x=1#f", true},
		{"scheme case", "HTTP://host/a", "http://host/a", true},
		{"scheme", "http://host/a", "https://host/a", false},
		{"no scheme", "http://host/a", "//host/a", false},
		{"host case", "http://HOST/a", "http://host/a", true},
		{"host", "http://host/a", "http://other/a", false},
		{"no host", "http://host/a", "/a", false},
		{"default port", "http://host:80/a", "http://host/a", false},
		{"user", "http://u@host/a", "http://v@host/a", false},
		{"no user", "http://u@host/a", "http://host/a", false},
		{"password", "http://u:p@host/a", "http://u:q@host/a", false},
		{"opaque", "mailto:a@host", "mailto:b@host", false},
		{"path", "/a", "/b", false},
		{"path case", "/a", "/A", false},
		{"path encoding", "/a b/é", "/a%20b/%c3%A9", true},
		{"path unreserved encoding", "/%61", "/a", true},
		{"path encoded slash", "/a%2Fb", "/a/b", false},
		{"path encoded slash, equal", "/a%2Fb c", "/a%2fb%20c", true},
		{"path encoded slash, space", "/a%2Fb c", "/a/b c", false},
		{"path plus is not a space", "/a+b", "/a%20b", false},
		{"path trailing slash", "/a/", "/a", false},
		{"path dot segments", "/a/../b", "/b", false},
		{"relative path", "a", "/a", false},
		{"query key order", "/?a=1&b=2", "/?b=2&a=1", true},
		{"query value order", "/?a=1&a=2", "/?a=2&a=1", false},
		{"query interleaved keys", "/?a=1&b=3&a=2", "/?a=1&a=2&b=3", true},
		{"query encoding", "/?a=x y|z", "/?a=x%20y%7Cz", true},
		{"query plus is a space", "/?a=x+y", "/?a=x%20y", true},
		{"query encoded ampersand", "/?a=1%26b=2", "/?a=1&b=2", false},
		{"query value", "/?a=1", "/?a=2", false},
		{"query missing key", "/?a=1&b=2", "/?a=1", false},
		{"query missing empty value", "/?a=", "/", false},
		{"query key without value", "/?a", "/?a=", true},
		{"query empty", "/?", "/", true},
		{"fragment", "/#a", "/#b", false},
		{"fragment encoding", "/#a b", "/#a%20b", true},
		{"invalid URL", "http://[::1", "/", false},
		{"invalid path", "/%zz", "/", false},
		{"invalid query", "/?a=%zz", "/", false},
		{"invalid query separator", "/?a=1;b=2", "/", false},
	})
}

// ============================================================================
// Error message tests
// ============================================================================

func httpFailCases() iter.Seq[failCase] {
	const badRequest = "failed to build test request, got error: "

	return slices.Values([]failCase{
		{
			name:      "URLEq/bad-expected",
			assertion: func(t T) bool { return URLEq(t, "/?a=%zz", "/") },
			wantError: `Expected value ("/?a=%zz") is not a valid URL: invalid URL escape "%zz"`,
		},
		{
			name:         "URLEq/bad-actual",
			assertion:    func(t T) bool { return URLEq(t, "/", "http://[::1") },
			wantContains: []string{`Actual value ("http://[::1") is not a valid URL: `},
		},
		{
			name: "URLEq/all-parts",
			assertion: func(t T) bool {
				return URLEq(t, "http://u@Host/a%2Fb?x=1&y=2&same=0#f", "https://v@other/a/b?z=3&x=2&x=1&same=0#g")
			},
			wantError: `URLs are not equivalent:
expected: "http://u@Host/a%2Fb?x=1&y=2&same=0#f"
actual  : "https://v@other/a/b?z=3&x=2&x=1&same=0#g"

scheme: expected "http", actual "https"
user: expected "u", actual "v"
host: expected "host", actual "other"
path: expected "/a%2Fb", actual "/a/b"
fragment: expected "f", actual "g"
query "x": expected ["1"], actual ["2" "1"]
query "y": expected ["2"], actual []
query "z": expected [], actual ["3"]`,
		},
		{
			name:         "HTTPBodyContains/bad-url",
			assertion:    func(t T) bool { return HTTPBodyContains(t, httpHelloName, "GET", "http://[::1", nil, "") },
			wantContains: []string{badRequest, "http://[::1"},
		},
		{
			name:         "HTTPBodyNotContains/bad-url",
			assertion:    func(t T) bool { return HTTPBodyNotContains(t, httpHelloName, "GET", "http://[::1", nil, "x") },
			wantContains: []string{badRequest, "http://[::1"},
		},
		{
			name:         "HTTPSuccess/error-handler",
			assertion:    func(t T) bool { return HTTPSuccess(t, httpError, "GET", "/", nil) },
			wantContains: []string{"expected HTTP success status code"},
		},
		{
			name:         "HTTPRedirect/ok-handler",
			assertion:    func(t T) bool { return HTTPRedirect(t, httpOK, "GET", "/", nil) },
			wantContains: []string{"expected HTTP redirect status code"},
		},
		{
			name:         "HTTPError/redirect-handler",
			assertion:    func(t T) bool { return HTTPError(t, httpRedirect, "GET", "/", nil) },
			wantContains: []string{"expected HTTP error status code"},
		},
	})
}

// ============================================================================
// Test HTTP handlers
// ============================================================================

func httpHelloName(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 100)
	name := r.FormValue("name")
	_, _ = fmt.Fprintf(w, "Hello, %s!", name) //nolint:gosec // G705: XSS via taint analysis but okay in tests
}

func httpOK(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func httpReadBody(w http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("hello"))
}

func httpRedirect(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusTemporaryRedirect)
}

func httpError(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
}

func httpStatusCode(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusSwitchingProtocols)
}
