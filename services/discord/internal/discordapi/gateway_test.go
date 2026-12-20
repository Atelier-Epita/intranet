package discordapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/disgoorg/disgo/gateway"
	"github.com/gorilla/websocket"
)

// TestGatewayRun runs against a fake gateway that dispatches GUILD_CREATE, then closes with
// 4014 (disallowed intents), which is fatal.
func TestGatewayRun(t *testing.T) {
	if raceEnabled {
		t.Skip("disgo v0.20.0 gateway races between heartbeat and close")
	}
	up := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"op":10,"d":{"heartbeat_interval":45000}}`))
		var identify map[string]any
		if err := c.ReadJSON(&identify); err != nil {
			return
		}
		d, _ := identify["d"].(map[string]any)
		if d["intents"] != float64(3) {
			t.Errorf("intents %v", d["intents"])
		}
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"op":0,"t":"READY","s":1,"d":{"v":10,"session_id":"s","resume_gateway_url":"`+
			"ws://"+r.Host+`","user":{"id":"1","username":"bot"},"guilds":[],"application":{"id":"42"}}}`))
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"op":0,"t":"GUILD_CREATE","s":2,"d":{"id":"100","name":"Lab"}}`))
		time.Sleep(50 * time.Millisecond)
		_ = c.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(4014, "Disallowed intent(s)."))
		time.Sleep(50 * time.Millisecond)
	}))
	defer srv.Close()
	r := &recorder{called: make(chan struct{}, 4)}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	g := &DisgoGateway{Token: "x", URL: "ws" + strings.TrimPrefix(srv.URL, "http"),
		Options: []gateway.ConfigOpt{gateway.WithCompression(gateway.CompressionNone)}}
	err := g.Run(ctx, r)
	if err == nil || ctx.Err() != nil {
		t.Fatalf("fatal close expected: %v", err)
	}
	select {
	case <-r.called:
	case <-time.After(time.Second):
		t.Fatal("GUILD_CREATE not dispatched")
	}
}
