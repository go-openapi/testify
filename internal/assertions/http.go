// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

// Ranges of HTTP status codes.
const (
	minSuccess  = 200
	maxSuccess  = 299
	minRedirect = 300
	maxRedirect = 399
)

// HTTPSuccess asserts that a specified handler returns a success status code (2xx).
//
// Returns whether the assertion was successful (true) or not (false).
//
// # Usage
//
//	assertions.HTTPSuccess(t, myHandler, "POST", "http://www.google.com", nil)
//
// # Examples
//
//	success: httpOK, "GET", "/", nil
//	failure: httpError, "GET", "/", nil
func HTTPSuccess(t T, handler http.HandlerFunc, method, url string, values url.Values, msgAndArgs ...any) bool {
	// Domain: http
	if h, ok := t.(H); ok {
		h.Helper()
	}

	err := httpCodeInRange(handler, minSuccess, maxSuccess, "HTTP success", method, url, values)
	if err != nil {
		return Fail(t, err.Error(), msgAndArgs...)
	}

	return true
}

// HTTPRedirect asserts that a specified handler returns a redirect status code (3xx).
//
// Returns whether the assertion was successful (true) or not (false).
//
// # Usage
//
//	assertions.HTTPRedirect(t, myHandler, "GET", "/a/b/c", url.Values{"a": []string{"b", "c"}}
//
// # Examples
//
//	success: httpRedirect, "GET", "/", nil
//	failure: httpError, "GET", "/", nil
func HTTPRedirect(t T, handler http.HandlerFunc, method, url string, values url.Values, msgAndArgs ...any) bool {
	// Domain: http
	if h, ok := t.(H); ok {
		h.Helper()
	}

	err := httpCodeInRange(handler, minRedirect, maxRedirect, "HTTP redirect", method, url, values)
	if err != nil {
		return Fail(t, err.Error(), msgAndArgs...)
	}

	return true
}

// HTTPError asserts that a specified handler returns an error status code (4xx or 5xx).
//
// Returns whether the assertion was successful (true) or not (false).
//
// # Usage
//
//	assertions.HTTPError(t, myHandler, "POST", "/a/b/c", url.Values{"a": []string{"b", "c"}}
//
// # Examples
//
//	success: httpError, "GET", "/", nil
//	failure: httpOK, "GET", "/", nil
func HTTPError(t T, handler http.HandlerFunc, method, url string, values url.Values, msgAndArgs ...any) bool {
	// Domain: http
	if h, ok := t.(H); ok {
		h.Helper()
	}

	err := httpCodeInRange(handler, http.StatusBadRequest, -1, "HTTP error", method, url, values)
	if err != nil {
		return Fail(t, err.Error(), msgAndArgs...)
	}

	return true
}

// HTTPStatusCode asserts that a specified handler returns a specified status code.
//
// Returns whether the assertion was successful (true) or not (false).
//
// # Usage
//
//	assertions.HTTPStatusCode(t, myHandler, "GET", "/notImplemented", nil, 501)
//
// # Examples
//
//	success: httpOK, "GET", "/", nil, http.StatusOK
//	failure: httpError, "GET", "/", nil, http.StatusOK
func HTTPStatusCode(t T, handler http.HandlerFunc, method, url string, values url.Values, statuscode int, msgAndArgs ...any) bool {
	// Domain: http
	if h, ok := t.(H); ok {
		h.Helper()
	}

	err := httpCodeInRange(handler, statuscode, statuscode, fmt.Sprintf("HTTP status code %d", statuscode), method, url, values)
	if err != nil {
		return Fail(t, err.Error(), msgAndArgs...)
	}

	return true
}

// HTTPBody is a helper that returns the HTTP body of the response.
//
// The values are added to the query of the URL.
// It returns the empty string if building a new request fails.
func HTTPBody(handler http.HandlerFunc, method, url string, values url.Values) string {
	// Domain: http
	w, _, err := httpRecord(handler, method, url, values)
	if err != nil {
		return ""
	}

	return w.Body.String()
}

// HTTPBodyContains asserts that a specified handler returns a body that contains a string.
//
// Returns whether the assertion was successful (true) or not (false).
//
// # Usage
//
//	assertions.HTTPBodyContains(t, myHandler, "GET", "www.google.com", nil, "I'm Feeling Lucky")
//
// # Examples
//
//	success: httpBody, "GET", "/", url.Values{"name": []string{"World"}}, "Hello, World!"
//	failure: httpBody, "GET", "/", url.Values{"name": []string{"Bob"}}, "Hello, World!"
func HTTPBodyContains(t T, handler http.HandlerFunc, method, url string, values url.Values, str any, msgAndArgs ...any) bool {
	// Domain: http
	// Opposite: HTTPBodyNotContains
	if h, ok := t.(H); ok {
		h.Helper()
	}
	w, requestURL, err := httpRecord(handler, method, url, values)
	if err != nil {
		return Fail(t, err.Error(), msgAndArgs...)
	}

	body := w.Body.String()
	contains := strings.Contains(body, fmt.Sprint(str))
	if !contains {
		Fail(t, fmt.Sprintf("Expected response body for %q to contain %q but found %q", requestURL, str, body), msgAndArgs...)
	}

	return contains
}

// HTTPBodyNotContains asserts that a specified handler returns a
// body that does not contain a string.
//
// Returns whether the assertion was successful (true) or not (false).
//
// # Usage
//
//	assertions.HTTPBodyNotContains(t, myHandler, "GET", "www.google.com", nil, "I'm Feeling Lucky")
//
// # Examples
//
//	success: httpBody, "GET", "/", url.Values{"name": []string{"World"}}, "Hello, Bob!"
//	failure: httpBody, "GET", "/", url.Values{"name": []string{"Bob"}}, "Hello, Bob!"
func HTTPBodyNotContains(t T, handler http.HandlerFunc, method, url string, values url.Values, str any, msgAndArgs ...any) bool {
	// Domain: http
	if h, ok := t.(H); ok {
		h.Helper()
	}
	w, requestURL, err := httpRecord(handler, method, url, values)
	if err != nil {
		return Fail(t, err.Error(), msgAndArgs...)
	}

	body := w.Body.String()
	contains := strings.Contains(body, fmt.Sprint(str))
	if contains {
		Fail(t, fmt.Sprintf("Expected response body for %q to NOT contain %q but found %q", requestURL, str, body), msgAndArgs...)
	}

	return !contains
}

func httpCodeInRange(handler http.HandlerFunc, minStatusCode, maxStatusCode int, expectedStatus, method, url string, values url.Values) error {
	w, requestURL, err := httpRecord(handler, method, url, values)
	if err != nil {
		return err
	}

	if (w.Code < minStatusCode && minStatusCode != -1) || (w.Code > maxStatusCode && maxStatusCode != -1) {
		return fmt.Errorf("expected %s status code for %q but received %d", expectedStatus, requestURL, w.Code)
	}

	return nil
}

// httpRecord calls the handler and returns the recorded response, with the URL of the request.
//
// The values are added to the query of the URL. It returns an error if building a new request fails.
func httpRecord(
	handler http.HandlerFunc, method, url string, values url.Values,
) (w *httptest.ResponseRecorder, requestURL string, err error) {
	// maintainer: should inject t.Context()
	req, err := http.NewRequestWithContext(context.Background(), method, url, http.NoBody)
	if err != nil {
		return nil, "", fmt.Errorf("failed to build test request, got error: %w", err)
	}

	if len(values) > 0 {
		// append to the raw query, to keep the order and the encoding of its parameters
		if req.URL.RawQuery != "" {
			req.URL.RawQuery += "&"
		}
		req.URL.RawQuery += values.Encode()
	}

	requestURL = req.URL.String() // the handler may change the request
	w = httptest.NewRecorder()
	handler(w, req)

	return w, requestURL, nil
}
