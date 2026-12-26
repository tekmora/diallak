package health

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// checkHealthHeaders asserts content-type and cache-control headers on the response.
func checkHealthHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/plain; charset=utf-8", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

// verifyHealthzEndpoints checks GET and HEAD requests against /healthz.
func verifyHealthzEndpoints(t *testing.T, ctx context.Context, handler http.Handler) {
	t.Helper()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /healthz code = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "ok\n" {
		t.Errorf("GET /healthz body = %q, want ok\\n", rec.Body.String())
	}
	checkHealthHeaders(t, rec)

	req = httptest.NewRequestWithContext(ctx, http.MethodHead, "/healthz", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("HEAD /healthz code = %d, want 200", rec.Code)
	}
	checkHealthHeaders(t, rec)
}

// verifyReadyzUnready checks GET and HEAD requests against /readyz before ready is set.
func verifyReadyzUnready(t *testing.T, ctx context.Context, handler http.Handler) {
	t.Helper()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz (not ready) code = %d, want 503", rec.Code)
	}
	if rec.Body.String() != "not ready\n" {
		t.Errorf("GET /readyz body = %q, want not ready\\n", rec.Body.String())
	}
	checkHealthHeaders(t, rec)

	req = httptest.NewRequestWithContext(ctx, http.MethodHead, "/readyz", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("HEAD /readyz (not ready) code = %d, want 503", rec.Code)
	}
	checkHealthHeaders(t, rec)
}

// verifyReadyzReady sets ready to true and verifies GET and HEAD requests against /readyz.
func verifyReadyzReady(t *testing.T, ctx context.Context, handler http.Handler, state *State) {
	t.Helper()
	state.SetReady(true)
	if !state.Ready() {
		t.Errorf("state.Ready() = false, want true")
	}

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /readyz (ready) code = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "ready\n" {
		t.Errorf("GET /readyz body = %q, want ready\\n", rec.Body.String())
	}
	checkHealthHeaders(t, rec)

	req = httptest.NewRequestWithContext(ctx, http.MethodHead, "/readyz", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("HEAD /readyz (ready) code = %d, want 200", rec.Code)
	}
	checkHealthHeaders(t, rec)
}

// verifyReadyzCleared sets ready to false and verifies GET request against /readyz.
func verifyReadyzCleared(t *testing.T, ctx context.Context, handler http.Handler, state *State) {
	t.Helper()
	state.SetReady(false)
	if state.Ready() {
		t.Errorf("state.Ready() = true, want false")
	}

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz (cleared) code = %d, want 503", rec.Code)
	}
	if rec.Body.String() != "not ready\n" {
		t.Errorf("GET /readyz body = %q, want not ready\\n", rec.Body.String())
	}
	checkHealthHeaders(t, rec)
}

func TestHandler_Positive_HealthzAndReadyz(t *testing.T) {
	state := &State{}
	handler := NewHandler(state)
	ctx := context.Background()

	verifyHealthzEndpoints(t, ctx, handler)
	verifyReadyzUnready(t, ctx, handler)
	verifyReadyzReady(t, ctx, handler, state)
	verifyReadyzCleared(t, ctx, handler, state)
}

func TestHandler_Negative_MethodNotAllowed(t *testing.T) {
	state := &State{}
	handler := NewHandler(state)
	ctx := context.Background()

	for _, path := range []string{"/healthz", "/readyz"} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
			t.Run(method+" "+path, func(t *testing.T) {
				req := httptest.NewRequestWithContext(ctx, method, path, nil)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusMethodNotAllowed {
					t.Errorf("%s %s code = %d, want 405", method, path, rec.Code)
				}
				if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
					t.Errorf("%s %s Allow = %q, want GET, HEAD", method, path, got)
				}
			})
		}
	}
}

func TestHandler_Negative_NotFound(t *testing.T) {
	state := &State{}
	handler := NewHandler(state)
	ctx := context.Background()

	paths := []string{"/", "/health", "/ready", "/healthz/", "/readyz/sub", "/nonexistent"}
	for _, p := range paths {
		t.Run(p, func(t *testing.T) {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, p, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Errorf("GET %s code = %d, want 404", p, rec.Code)
			}
		})
	}
}

func TestServer_Negative_ListenerDownAfterContextEnded(t *testing.T) {
	ln, err := Listen(context.Background(), "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	addr := ln.Addr().String()

	state := &State{}
	srv := NewServer(state, nil)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ctx, ln)
	}()

	client := &http.Client{Timeout: 5 * time.Second}

	// Verify server answers /healthz while active
	req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/healthz", nil)
	if reqErr != nil {
		t.Fatalf("NewRequest: %v", reqErr)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("initial GET /healthz failed: %v", err)
	}
	if closeErr := resp.Body.Close(); closeErr != nil {
		t.Errorf("close body: %v", closeErr)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("initial GET /healthz status = %d, want 200", resp.StatusCode)
	}

	// Cancel context to end server
	cancel()

	select {
	case serveErr := <-errCh:
		if serveErr != nil {
			t.Fatalf("Serve returned error on normal shutdown: %v", serveErr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not exit within deadline after context cancel")
	}

	// REQUIRED: after the context ends, a request to the same address FAILS (connection error) = listener down, probe fails
	probeCtx, probeCancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer probeCancel()
	probeReq, probeReqErr := http.NewRequestWithContext(probeCtx, http.MethodGet, "http://"+addr+"/healthz", nil)
	if probeReqErr != nil {
		t.Fatalf("probe NewRequest: %v", probeReqErr)
	}
	probeResp, err := client.Do(probeReq)
	if err == nil {
		if closeErr := probeResp.Body.Close(); closeErr != nil {
			t.Errorf("close probe body: %v", closeErr)
		}
		t.Fatal("request succeeded after context ended; expected connection error (listener down)")
	}
}

func TestServer_Boundary_MaxHeaderBytesRefusedWithoutPanic(t *testing.T) {
	ln, err := Listen(context.Background(), "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	srv := NewServer(&State{}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ctx, ln)
	}()
	defer func() {
		cancel()
		select {
		case serveErr := <-errCh:
			if serveErr != nil {
				t.Errorf("Serve returned error on normal shutdown: %v", serveErr)
			}
		case <-time.After(5 * time.Second):
		}
	}()

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+ln.Addr().String()+"/healthz", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	// Add oversized header exceeding MaxHeaderBytes + Go internal buffer
	req.Header.Set("X-Large-Header", strings.Repeat("A", MaxHeaderBytes+8192))

	resp, err := client.Do(req)
	if err != nil {
		// Connection reset/closed is an acceptable refusal
		return
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			t.Errorf("close body: %v", closeErr)
		}
	}()
	if resp.StatusCode != http.StatusRequestHeaderFieldsTooLarge && resp.StatusCode < 400 {
		t.Errorf("status = %d, want >= 400 refusal without panic", resp.StatusCode)
	}
}

func TestServer_Boundary_ReadHeaderTimeoutDropsIdleClient(t *testing.T) {
	ln, err := Listen(context.Background(), "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	const shortTimeout = 25 * time.Millisecond
	srv := NewServer(&State{}, nil, withReadHeaderTimeout(shortTimeout))
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ctx, ln)
	}()
	defer func() {
		cancel()
		select {
		case serveErr := <-errCh:
			if serveErr != nil {
				t.Errorf("Serve returned error on normal shutdown: %v", serveErr)
			}
		case <-time.After(5 * time.Second):
		}
	}()

	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer func() {
		if closeErr := conn.Close(); closeErr != nil && !strings.Contains(closeErr.Error(), "use of closed network connection") {
			t.Errorf("close conn: %v", closeErr)
		}
	}()

	// The client sends nothing. The server must close the connection after its header timeout,
	// well before the second this client is willing to wait. With the built-in timeout, or with
	// none, the client's own deadline would end the read first.
	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatalf("SetReadDeadline: %v", err)
	}

	buf := make([]byte, 1)
	_, readErr := conn.Read(buf)
	if readErr == nil {
		t.Fatal("the idle client received data")
	}
	var netErr net.Error
	if errors.As(readErr, &netErr) && netErr.Timeout() {
		t.Fatalf("the server did not drop the idle client within a second: %v", readErr)
	}
}

func TestNewServer_Positive_ServerErrorsGoToTheLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	srv := NewServer(&State{}, logger)

	// The standard library reports through this logger; a line it writes must arrive as a
	// structured warning.
	srv.server.ErrorLog.Print("accept failed")

	got := buf.String()
	if !strings.Contains(got, `"level":"WARN"`) || !strings.Contains(got, "accept failed") {
		t.Fatalf("log output = %q, want a warning that holds the message", got)
	}

	// Without a logger nothing is written and nothing panics.
	NewServer(&State{}, nil).server.ErrorLog.Print("dropped")
}

func TestNewServer_Boundary_EveryTimeoutAndTheHeaderLimitAreSet(t *testing.T) {
	srv := NewServer(&State{}, nil).server

	// A server field left at zero means "no limit" to the standard library, so each one is
	// compared with its constant, and each constant has to be a real limit.
	limits := []struct {
		name     string
		got      time.Duration
		constant time.Duration
	}{
		{"ReadHeaderTimeout", srv.ReadHeaderTimeout, ReadHeaderTimeout},
		{"ReadTimeout", srv.ReadTimeout, ReadTimeout},
		{"WriteTimeout", srv.WriteTimeout, WriteTimeout},
		{"IdleTimeout", srv.IdleTimeout, IdleTimeout},
	}
	for _, l := range limits {
		if l.constant <= 0 {
			t.Errorf("%s constant = %v, want a positive limit", l.name, l.constant)
		}
		if l.got != l.constant {
			t.Errorf("server %s = %v, want %v", l.name, l.got, l.constant)
		}
	}
	if MaxHeaderBytes <= 0 || srv.MaxHeaderBytes != MaxHeaderBytes {
		t.Errorf("server MaxHeaderBytes = %d, want %d", srv.MaxHeaderBytes, MaxHeaderBytes)
	}
	if ShutdownDeadline <= 0 {
		t.Errorf("ShutdownDeadline = %v, want a positive limit", ShutdownDeadline)
	}
}

func TestHandler_Positive_Modelz(t *testing.T) {
	state := &State{}
	handler := NewHandler(state)
	ctx := context.Background()

	// GET /modelz without report -> 200 "model: not configured\n"
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/modelz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /modelz (not configured) code = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "model: not configured\n" {
		t.Errorf("GET /modelz body = %q, want 'model: not configured\\n'", rec.Body.String())
	}

	// HEAD /modelz without report -> 200, empty body
	req = httptest.NewRequestWithContext(ctx, http.MethodHead, "/modelz", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("HEAD /modelz code = %d, want 200", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("HEAD /modelz body len = %d, want 0", rec.Body.Len())
	}

	// Set report function -> "ready"
	val := "ready"
	state.SetModelState(func() string { return val })

	req = httptest.NewRequestWithContext(ctx, http.MethodGet, "/modelz", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /modelz (ready) code = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "model: ready\n" {
		t.Errorf("GET /modelz body = %q, want 'model: ready\\n'", rec.Body.String())
	}

	// Update report function -> "not ready"
	val = "not ready"
	req = httptest.NewRequestWithContext(ctx, http.MethodGet, "/modelz", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /modelz (not ready) code = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "model: not ready\n" {
		t.Errorf("GET /modelz body = %q, want 'model: not ready\\n'", rec.Body.String())
	}
}

func TestHandler_Negative_ModelzMethodNotAllowed(t *testing.T) {
	state := &State{}
	handler := NewHandler(state)
	ctx := context.Background()

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequestWithContext(ctx, method, "/modelz", nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s /modelz code = %d, want 405", method, rec.Code)
			}
			if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
				t.Errorf("%s /modelz Allow = %q, want 'GET, HEAD'", method, got)
			}
			if got := rec.Body.String(); got != "method not allowed\n" {
				t.Errorf("%s /modelz body = %q, want only the refusal", method, got)
			}
		})
	}
}

func TestHandler_Positive_IndependenceOfReadyzAndModelz(t *testing.T) {
	state := &State{}
	handler := NewHandler(state)
	ctx := context.Background()

	// Case 1: readyz 503, modelz ready
	state.SetReady(false)
	state.SetModelState(func() string { return "ready" })

	recReadyz := httptest.NewRecorder()
	handler.ServeHTTP(recReadyz, httptest.NewRequestWithContext(ctx, http.MethodGet, "/readyz", nil))
	if recReadyz.Code != http.StatusServiceUnavailable {
		t.Errorf("readyz code = %d, want 503", recReadyz.Code)
	}

	recModelz := httptest.NewRecorder()
	handler.ServeHTTP(recModelz, httptest.NewRequestWithContext(ctx, http.MethodGet, "/modelz", nil))
	if recModelz.Code != http.StatusOK || recModelz.Body.String() != "model: ready\n" {
		t.Errorf("modelz = (%d, %q), want (200, 'model: ready\\n')", recModelz.Code, recModelz.Body.String())
	}

	// Case 2: readyz 200, modelz not ready
	state.SetReady(true)
	state.SetModelState(func() string { return "not ready" })

	recReadyz = httptest.NewRecorder()
	handler.ServeHTTP(recReadyz, httptest.NewRequestWithContext(ctx, http.MethodGet, "/readyz", nil))
	if recReadyz.Code != http.StatusOK {
		t.Errorf("readyz code = %d, want 200", recReadyz.Code)
	}

	recModelz = httptest.NewRecorder()
	handler.ServeHTTP(recModelz, httptest.NewRequestWithContext(ctx, http.MethodGet, "/modelz", nil))
	if recModelz.Code != http.StatusOK || recModelz.Body.String() != "model: not ready\n" {
		t.Errorf("modelz = (%d, %q), want (200, 'model: not ready\\n')", recModelz.Code, recModelz.Body.String())
	}
}

func TestState_Positive_SetModelStateNilSafe(t *testing.T) {
	var s *State
	s.SetModelState(func() string { return "ready" })
	s.SetModelState(nil)
}

func TestHandler_Boundary_ModelzWithoutState(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/modelz", nil)
	NewHandler(nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "model: not configured\n" {
		t.Errorf("/modelz without a state = %d %q, want 200 %q", rec.Code, rec.Body.String(), "model: not configured\n")
	}
}
