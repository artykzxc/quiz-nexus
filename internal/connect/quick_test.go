package connect

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/live"
	"github.com/artykzxc/quiz-nexus/internal/transport"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// Explicit opt-in only. The ephemeral room contains synthetic data.
func TestQuickTunnel(t *testing.T) {
	if os.Getenv("NEXUS_TUNNEL_TEST") != "1" {
		t.Skip("requires cloudflared and internet access")
	}
	testGame(t, true)
}

func TestLocalTLS(t *testing.T) {
	testGame(t, false)
}

func testGame(t *testing.T, external bool) {
	timeout := 6 * time.Second
	if external {
		timeout = 65 * time.Second
	}
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	r := live.New([]string{"http://127.0.0.1"})
	var client *http.Client
	r.EnableInternet(ctx, func(ctx context.Context, id string, ready func(string)) error {
		gateway := transport.PublicPlayer(ctx, r, id)
		if external {
			return Run(ctx, id, gateway, ready)
		}
		// A clean checkout has no built Svelte assets yet. Supply only the HTML fixture.
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.RequestURI() == "/?room="+id {
				w.Write([]byte("<title>Quiz Nexus</title>"))
				return
			}
			gateway.ServeHTTP(w, req)
		}))
		defer srv.Close()
		client = srv.Client()
		if err := verify(ctx, srv.URL, id, client.Transport); err != nil {
			return err
		}
		ready(srv.URL + "/?room=" + id)
		<-ctx.Done()
		return ctx.Err()
	})
	defer r.ShutdownInternet()
	if err := r.Control(live.Command{Type: "open", Quiz: []byte(`{"title":"Test","settings":{"question_time":0,"unlimited_time":true},"questions":[{"question":"2+2","options":["4","5"],"correct":0}]}`)}); err != nil {
		t.Fatal(err)
	}
	act := func(action string) {
		v, _ := r.Snapshot(live.Host, "")
		if err := r.Control(live.Command{Room: v.Room, Index: v.Index, Phase: v.Phase, Type: action}); err != nil {
			t.Fatal(err)
		}
	}
	lobby, _ := r.Snapshot(live.Host, "")
	local, err := r.Play(live.Command{Type: "join", Name: "Local", Room: lobby.Room}, "")
	if err != nil {
		t.Fatal(err)
	}
	act("internetOn")
	var host live.View
	for {
		v, changed := r.Snapshot(live.Host, "")
		if v.Internet.State == "error" {
			t.Fatal(v.Internet.Message)
		}
		if v.Internet.State == "online" {
			host = v
			break
		}
		select {
		case <-changed:
		case <-ctx.Done():
			t.Fatal("timeout")
		}
	}
	t.Log("HTTPS page and WSS ping verified")
	base, _, _ := strings.Cut(host.Internet.Link, "/?")
	if !external {
		for _, path := range []string{"/host", "/stage", "/studio", "/ws/host", "/api/health", "/ws/player?room=wrong", "/?room=wrong"} {
			res, err := client.Get(base + path)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != 404 {
				t.Fatalf("route %q: %d", path, res.StatusCode)
			}
		}
		res, err := client.Get(base + "/ws/player?room=" + host.Room)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 403 {
			t.Fatal("missing origin accepted")
		}
	}
	c, _, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(base, "https")+"/ws/player?room="+host.Room, &websocket.DialOptions{HTTPClient: client, HTTPHeader: http.Header{"Origin": {base}}})
	if err != nil {
		t.Fatal("WSS dial failed")
	}
	defer c.CloseNow()
	send := func(cmd live.Command) {
		cmd.Room = host.Room
		if err := wsjson.Write(ctx, c, cmd); err != nil {
			t.Fatal(err)
		}
	}
	receive := func() live.View {
		var msg struct{ State live.View }
		if err := wsjson.Read(ctx, c, &msg); err != nil {
			t.Fatal(err)
		}
		return msg.State
	}
	send(live.Command{Type: "join", Name: "Guest"})
	if v := receive(); v.Name != "Guest" || v.Internet != nil || v.Catalog != nil {
		t.Fatal("join failed")
	}
	act("start")
	if receive().Phase != "answering" {
		t.Fatal("start failed")
	}
	zero := 0
	send(live.Command{Type: "answer", Choice: &zero})
	if receive().OwnAnswer == nil {
		t.Fatal("answer missing")
	}
	t.Log("guest joined and submitted via public WSS")
	act("internetOff")
	for {
		v, changed := r.Snapshot(live.Host, "")
		if v.Connected == 1 {
			break
		}
		select {
		case <-changed:
		case <-ctx.Done():
			t.Fatal("remote player still connected")
		}
	}
	if _, err := r.Play(live.Command{Room: host.Room, Type: "answer", Choice: &zero}, local); err != nil {
		t.Fatal(err)
	}
	if v, _ := r.Snapshot(live.Host, ""); v.Internet != nil || v.Answered != 2 {
		t.Fatal("lost room")
	}
}
