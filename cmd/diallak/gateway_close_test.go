package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	disgodiscord "github.com/disgoorg/disgo/discord"
	"github.com/gorilla/websocket"

	"github.com/tekmora/diallak/internal/discord"
)

const (
	gatewayWait     = 10 * time.Second
	gatewayEndWait  = 5 * time.Second
	gatewayConnLife = 30 * time.Second
)

// closingGateway is a fake gateway that closes its first connection on demand.
type closingGateway struct {
	wsURL       string
	connections atomic.Int32
	closeCode   chan int
	// closeText is the reason sent with the close.
	closeText string
	// second serves every connection after the first one.
	second func(conn *websocket.Conn, send func([]byte) error)
}

func (g *closingGateway) serve(t *testing.T, conn *websocket.Conn, useZstd bool) {
	defer func() {
		if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Logf("close ws connection: %v", err)
		}
	}()
	if err := conn.SetReadDeadline(time.Now().Add(gatewayConnLife)); err != nil {
		t.Errorf("set read deadline: %v", err)
		return
	}
	if err := conn.SetWriteDeadline(time.Now().Add(gatewayConnLife)); err != nil {
		t.Errorf("set write deadline: %v", err)
		return
	}
	send, closeEnc, err := createWSSender(conn, useZstd)
	if err != nil {
		t.Errorf("create ws sender: %v", err)
		return
	}
	defer func() {
		if err := closeEnc(); err != nil {
			t.Logf("close zstd encoder: %v", err)
		}
	}()
	if g.connections.Add(1) == 1 {
		g.first(t, conn, send)
		return
	}
	g.second(conn, send)
}

func (g *closingGateway) first(t *testing.T, conn *websocket.Conn, send func([]byte) error) {
	if err := sendHelloAndReadIdentify(t, conn, send); err != nil {
		return
	}
	if err := sendReadyFrame(send, testAppID, g.wsURL); err != nil {
		t.Errorf("send ready: %v", err)
		return
	}
	clientDone := make(chan struct{})
	go handleClientFrames(conn, send, clientDone)
	select {
	case code := <-g.closeCode:
		msg := websocket.FormatCloseMessage(code, g.closeText)
		if err := conn.WriteControl(websocket.CloseMessage, msg, time.Now().Add(time.Second)); err != nil {
			t.Errorf("write close %d: %v", code, err)
		}
	case <-clientDone:
		return
	}
	<-clientDone
}

func startClosingGateway(t *testing.T, second func(*websocket.Conn, func([]byte) error)) *closingGateway {
	t.Helper()
	g := &closingGateway{closeCode: make(chan int, 1), closeText: "closed by the test", second: second}
	upgrader := websocket.Upgrader{
		HandshakeTimeout: gatewayWait,
		CheckOrigin:      func(_ *http.Request) bool { return true },
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		useZstd := r.URL.Query().Get("compress") == "zstd-stream"
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("ws upgrade: %v", err)
			return
		}
		g.serve(t, conn, useZstd)
	}))
	g.wsURL = "ws://" + srv.Listener.Addr().String()
	srv.Start()
	t.Cleanup(srv.Close)
	return g
}

// readyRecord keeps every readiness value the bot reported.
type readyRecord struct {
	mu     sync.Mutex
	values []bool
}

func (r *readyRecord) add(v bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values = append(r.values, v)
}

func (r *readyRecord) all() []bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.values)
}

type runningBot struct {
	addr   string
	cancel context.CancelFunc
	done   chan struct{}
	err    error
	ready  readyRecord
}

// startBot drives the real entry against g and returns once /readyz answers 200.
func startBot(t *testing.T, g *closingGateway) *runningBot {
	t.Helper()
	restSrv := startFakeREST(t, testAppID, g.wsURL)
	redirectDiscord(t, restSrv.URL)
	ctx, cancel := context.WithCancel(context.Background())
	addr, listen := holdHealthListener(t)
	b := &runningBot{addr: addr, cancel: cancel, done: make(chan struct{})}
	getenv := setupBotEnv(t, testAppID, testGuildID, b.addr)
	deps := defaultDependencies()
	deps.listenHealth = listen
	deps.runDiscord = func(ctx context.Context, cfg discord.BotConfig) error {
		report := cfg.ReportReady
		cfg.ReportReady = func(v bool) {
			b.ready.add(v)
			report(v)
		}
		return discord.Run(ctx, cfg)
	}
	go func() {
		defer close(b.done)
		b.err = run(ctx, nil, getenv, io.Discard, deps)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-b.done:
		case <-time.After(gatewayWait):
			t.Errorf("run did not return within %v of the cancel", gatewayWait)
		}
	})
	if err := pollReadyz(ctx, b.addr, http.StatusOK, gatewayWait); err != nil {
		t.Fatalf("poll /readyz ready: %v", err)
	}
	return b
}

// endedWith waits for run to end by itself and returns its error.
func (b *runningBot) endedWith(t *testing.T) error {
	t.Helper()
	select {
	case <-b.done:
	case <-time.After(gatewayEndWait):
		t.Fatalf("run did not return within %v", gatewayEndWait)
	}
	if b.err == nil {
		t.Fatal("run returned nil, want an error")
	}
	got := b.ready.all()
	if len(got) == 0 || got[len(got)-1] {
		t.Errorf("readiness reports = %v, want the last one false", got)
	}
	return b.err
}

func TestRun_Negative_TerminalGatewayCloseEndsTheBot(t *testing.T) {
	for _, code := range []int{4004, 4010, 4011, 4012, 4013, 4014} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			g := startClosingGateway(t, func(*websocket.Conn, func([]byte) error) {})
			b := startBot(t, g)

			g.closeCode <- code

			err := b.endedWith(t)
			var closeErr *websocket.CloseError
			if !errors.As(err, &closeErr) || closeErr.Code != code {
				t.Errorf("run error = %v, want a close error with code %d", err, code)
			}
			if n := g.connections.Load(); n != 1 {
				t.Errorf("gateway connections = %d, want 1", n)
			}
		})
	}
}

func TestRun_Negative_TerminalCloseErrorHidesTheToken(t *testing.T) {
	g := startClosingGateway(t, func(*websocket.Conn, func([]byte) error) {})
	token := makeFakeToken(testAppID)
	g.closeText = "bad token " + token
	b := startBot(t, g)

	g.closeCode <- 4004

	msg := b.endedWith(t).Error()
	if strings.Contains(msg, token) || !strings.Contains(msg, "bad token [redacted]") {
		t.Errorf("run error = %q, want the reason without the token", msg)
	}
}

func TestRun_Negative_UndecodableHandshakeEndsTheBot(t *testing.T) {
	g := startClosingGateway(t, func(conn *websocket.Conn, send func([]byte) error) {
		if err := send([]byte(`{"op":10,"d":"x"}`)); err != nil {
			t.Errorf("send undecodable frame: %v", err)
			return
		}
		handleClientFrames(conn, send, make(chan struct{}))
	})
	b := startBot(t, g)

	g.closeCode <- 4000

	if err := b.endedWith(t); !errors.Is(err, disgodiscord.ErrGatewayPayload) {
		t.Errorf("run error = %v, want %v", err, disgodiscord.ErrGatewayPayload)
	}
}

// readOp reads one client frame and returns its opcode.
func readOp(conn *websocket.Conn) (int, error) {
	_, msg, err := conn.ReadMessage()
	if err != nil {
		return 0, fmt.Errorf("read frame: %w", err)
	}
	var frame struct {
		Op int `json:"op"`
	}
	if err := json.Unmarshal(msg, &frame); err != nil {
		return 0, fmt.Errorf("unmarshal frame: %w", err)
	}
	return frame.Op, nil
}

// completeHandshake answers a reconnect up to READY and then asks for a heartbeat: the answer shows
// that the client has read READY.
func completeHandshake(conn *websocket.Conn, send func([]byte) error, wsURL string) error {
	if err := send([]byte(`{"op":10,"d":{"heartbeat_interval":45000}}`)); err != nil {
		return fmt.Errorf("send hello: %w", err)
	}
	op, err := readOp(conn)
	if err != nil {
		return err
	}
	if op != 2 && op != 6 {
		return fmt.Errorf("op = %d, want identify or resume", op)
	}
	if err := sendReadyFrame(send, testAppID, wsURL); err != nil {
		return fmt.Errorf("send ready: %w", err)
	}
	if err := send([]byte(`{"op":1,"d":1}`)); err != nil {
		return fmt.Errorf("send heartbeat request: %w", err)
	}
	op, err = readOp(conn)
	if err != nil {
		return err
	}
	if op != 1 {
		return fmt.Errorf("op = %d, want a heartbeat", op)
	}
	return nil
}

// assertStillReady fails when run returns or the bot reports anything but ready.
func (b *runningBot) assertStillReady(t *testing.T) {
	t.Helper()
	select {
	case <-b.done:
		t.Fatalf("run returned after a reconnectable close: %v", b.err)
	case <-time.After(200 * time.Millisecond):
	}
	code, err := probeReadyzSingle(context.Background(), b.addr)
	if err != nil || code != http.StatusOK {
		t.Errorf("/readyz after the reconnect = %d, %v, want 200", code, err)
	}
	if got := b.ready.all(); slices.Contains(got, false) {
		t.Errorf("readiness reports = %v, want no false before the cancel", got)
	}
}

func TestRun_Positive_ReconnectableGatewayCloseKeepsTheBot(t *testing.T) {
	reconnected := make(chan error, 1)
	var g *closingGateway
	g = startClosingGateway(t, func(conn *websocket.Conn, send func([]byte) error) {
		err := completeHandshake(conn, send, g.wsURL)
		reconnected <- err
		if err == nil {
			handleClientFrames(conn, send, make(chan struct{}))
		}
	})
	b := startBot(t, g)

	g.closeCode <- 4000

	select {
	case err := <-reconnected:
		if err != nil {
			t.Fatalf("reconnect: %v", err)
		}
	case <-time.After(gatewayWait):
		t.Fatalf("no reconnect within %v", gatewayWait)
	}
	b.assertStillReady(t)

	b.cancel()
	select {
	case <-b.done:
		if b.err != nil {
			t.Errorf("run returned error: %v", b.err)
		}
	case <-time.After(gatewayWait):
		t.Fatalf("run did not return within %v", gatewayWait)
	}
}
