package discord

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
)

func closeDispatcher() (*dispatcher, *bytes.Buffer) {
	log := &bytes.Buffer{}
	cfg := BotConfig{Token: "secret-token", Logger: slog.New(slog.NewTextHandler(log, nil))}
	return &dispatcher{cfg: cfg, gatewayClosed: make(chan error, 1)}, log
}

func TestGatewayClose_Positive_LogsTheCauseWithoutTheToken(t *testing.T) {
	d, log := closeDispatcher()

	d.gatewayClose(nil, errors.New("close 4004 for secret-token"))

	if got := log.String(); !strings.Contains(got, "close 4004") || strings.Contains(got, "secret-token") {
		t.Errorf("log = %q, want the cause without the token", got)
	}
}

func TestGatewayClose_Negative_AlreadyConnectedIsNoClose(t *testing.T) {
	d, log := closeDispatcher()

	d.gatewayClose(nil, fmt.Errorf("reopen: %w", discord.ErrGatewayAlreadyConnected))

	if n := len(d.gatewayClosed); n != 0 {
		t.Fatalf("reported closes = %d, want 0", n)
	}
	if log.Len() != 0 {
		t.Errorf("log = %q, want none", log)
	}
}

func TestGatewayClose_Boundary_KeepsTheFirstErrorAndNeverBlocks(t *testing.T) {
	d, _ := closeDispatcher()
	first := errors.New("first")

	d.gatewayClose(nil, first)
	d.gatewayClose(nil, errors.New("second"))

	if got := <-d.gatewayClosed; !errors.Is(got, first) {
		t.Fatalf("reported close = %v, want %v", got, first)
	}
}

func TestWaitForEnd_Negative_ReportedCloseWinsOverTheStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	closed := errors.New("close 4004")
	// Both are ready, and select picks one at random: one round proves nothing.
	for range 100 {
		d, _ := closeDispatcher()
		d.gatewayClose(nil, closed)
		if err := d.waitForEnd(ctx); !errors.Is(err, closed) {
			t.Fatalf("waitForEnd = %v, want %v", err, closed)
		}
	}
}

func TestWaitForEnd_Positive_StopAloneIsNoError(t *testing.T) {
	d, _ := closeDispatcher()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := d.waitForEnd(ctx); err != nil {
		t.Fatalf("waitForEnd = %v, want nil", err)
	}
}
