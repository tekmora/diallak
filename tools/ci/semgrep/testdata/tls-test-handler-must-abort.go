//go:build semgrep_fixture

package fixture

import (
	"net/http"
	"net/http/httptest"
)

func returnsFromSelect(release chan struct{}) *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		// ruleid: tls-test-handler-must-abort
		case <-r.Context().Done():
		}
	}))
}

func returnsAfterWait() *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		// ruleid: tls-test-handler-must-abort
		<-r.Context().Done()
	}))
}

func abortsFromSelect(release chan struct{}) *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		// ok: tls-test-handler-must-abort
		case <-r.Context().Done():
			// A line comment may stand between the wait and the abort.
			panic(http.ErrAbortHandler)
		}
	}))
}

func commentedOutAbort(release chan struct{}) *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		// ruleid: tls-test-handler-must-abort
		case <-r.Context().Done():
			// panic(http.ErrAbortHandler)
		}
	}))
}

func plainServerReturns() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		// ok: tls-test-handler-must-abort
		<-r.Context().Done()
	}))
}
