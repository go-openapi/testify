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
// Error message tests
// ============================================================================

func httpFailCases() iter.Seq[failCase] {
	const badRequest = "failed to build test request, got error: "

	return slices.Values([]failCase{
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
