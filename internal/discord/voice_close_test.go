package discord

import (
	"context"
	"log/slog"
	"testing"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/gateway"
)

func voiceTestClient(t *testing.T) *bot.Client {
	t.Helper()
	cfg := BotConfig{Token: makeFakeToken(gatewayAppID), Logger: slog.New(slog.DiscardHandler)}
	d := &dispatcher{cfg: cfg, gatewayClosed: make(chan error, 1)}
	client, err := buildClient(t.Context(), cfg, d, clientOptions{})
	if err != nil {
		t.Fatalf("buildClient: %v", err)
	}
	return client
}

func TestBuildClient_Boundary_NoVoiceManager(t *testing.T) {
	client := voiceTestClient(t)
	defer client.Close(context.Background())

	if client.VoiceManager != nil {
		t.Errorf("VoiceManager = %T, want none: the bot uses no voice", client.VoiceManager)
	}
}

func TestBuildClient_Negative_RefusesABadToken(t *testing.T) {
	cfg := BotConfig{Token: "no-application-id", Logger: slog.New(slog.DiscardHandler)}

	client, err := buildClient(t.Context(), cfg, &dispatcher{cfg: cfg}, clientOptions{})

	if err == nil || client != nil {
		t.Errorf("buildClient = %v, %v, want no client and an error", client, err)
	}
}

// The race detector reports a shutdown that touches what the READY handler still reads.
func TestBuildClient_Boundary_CloseWhileReadyIsHandled(t *testing.T) {
	const rounds = 50
	for range rounds {
		client := voiceTestClient(t)
		handled := make(chan struct{})
		go func() {
			defer close(handled)
			client.EventManager.HandleGatewayEvent(client.Gateway, gateway.EventTypeReady, 1, gateway.EventReady{})
		}()
		client.Close(context.Background())
		<-handled
	}
}
