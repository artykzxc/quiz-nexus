package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/live"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestGatewayIsolation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	room := live.New([]string{"http://127.0.0.1:8788"})
	public := httptest.NewServer(Client(ctx, room, false, ""))
	defer public.Close()
	local := httptest.NewServer(Client(ctx, room, true, ""))
	defer local.Close()
	for _, url := range []string{public.URL + "/host", public.URL + "/ws/host", public.URL + "/stage", public.URL + "/ws/stage", local.URL + "/ws/host", local.URL + "/ws/player"} {
		res, err := http.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 404 {
			t.Fatal(url, res.StatusCode)
		}
	}
	if err := room.Control(live.Command{Type: "open", Quiz: []byte(`{"title":"Q","questions":[{"question":"Q","options":["A","B"],"correct":0}]}`)}); err != nil {
		t.Fatal(err)
	}
	host, _ := room.Snapshot(live.Host, "")
	dial := func(origin string) (*websocket.Conn, error) {
		c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(public.URL, "http")+"/ws/player", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
		return c, err
	}
	if c, err := dial(local.URL); err == nil {
		c.CloseNow()
		t.Fatal("foreign origin accepted")
	}
	exchange := func(cmd live.Command) reply {
		t.Helper()
		c, err := dial(public.URL)
		if err != nil {
			t.Fatal(err)
		}
		defer c.CloseNow()
		if err = wsjson.Write(ctx, c, cmd); err != nil {
			t.Fatal(err)
		}
		var out reply
		if err = wsjson.Read(ctx, c, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if out := exchange(live.Command{Type: "join", Room: "invalid", Name: "A"}); out.Error == "" || out.State != nil {
		t.Fatal("uninvited")
	}
	joined := exchange(live.Command{Type: "join", Room: host.Room, Name: "A"})
	if joined.Token == "" || joined.State == nil || joined.State.Name != "A" {
		t.Fatal("join failed")
	}
	rejoined := exchange(live.Command{Type: "reconnect", Room: host.Room, Token: joined.Token})
	if rejoined.State == nil || rejoined.State.Players != 1 || rejoined.State.Name != "A" {
		t.Fatal("reconnect failed")
	}
}

func TestBrowserHostAuth(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	srv := httptest.NewServer(Client(ctx, live.New([]string{"http://127.0.0.1"}), true, "private"))
	defer srv.Close()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws/host", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {srv.URL}}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	if err = wsjson.Write(ctx, c, live.Command{Type: "auth", Token: "invalid"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err = c.Read(ctx); err == nil || ctx.Err() != nil {
		t.Fatal("expected immediate disconnect")
	}
}

func TestStudioOnlyAvailableToLocalHost(t *testing.T) {
	for _, tc := range []struct {
		admin              bool
		key, authorization string
		expected           int
	}{
		{false, "", "", 404}, {true, "", "", 404}, {true, "private", "", 403}, {true, "private", "Bearer private", 400},
	} {
		srv := httptest.NewServer(Client(t.Context(), live.New(nil), tc.admin, tc.key))
		defer srv.Close()
		req, err := http.NewRequest("POST", srv.URL+"/studio", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", srv.URL)
		req.Header.Set("Authorization", tc.authorization)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.expected {
			t.Fatal(tc, resp.StatusCode)
		}
	}
}
