package transport

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/live"
	"github.com/artykzxc/quiz-nexus/internal/ui"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type reply struct {
	State *live.View `json:"state,omitempty"`
	Token string     `json:"token,omitempty"`
	Error string     `json:"error,omitempty"`
}

func Client(ctx context.Context, room *live.Room, admin bool, key string) http.Handler {
	return client(ctx, room, admin, key, "")
}
func PublicPlayer(ctx context.Context, room *live.Room, id string) http.Handler {
	handler := client(ctx, room, false, "", id)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/assets/") && ((r.URL.Path != "/" && r.URL.Path != "/ws/player") || r.URL.Query().Get("room") != id) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		handler.ServeHTTP(w, r)
	})
}
func client(ctx context.Context, room *live.Room, admin bool, key, id string) http.Handler {
	mux := http.NewServeMux()
	files := http.FileServerFS(ui.Assets())
	mux.Handle("GET /assets/", files)
	page := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		r.URL.Path = "/"
		files.ServeHTTP(w, r)
	}
	if admin {
		mux.Handle("/api/health", Admin())
		mux.HandleFunc("GET /stage", page)
		mux.Handle("GET /ws/stage", socket(ctx, room, live.Stage, "", ""))
		if key != "" {
			mux.HandleFunc("GET /host", page)
			mux.HandleFunc("POST /studio", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("Authorization") != "Bearer "+key {
					http.Error(w, "forbidden", 403)
					return
				}
				data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 3<<20))
				if err != nil {
					http.Error(w, "Слишком большой документ", 413)
					return
				}
				result, err := room.Studio(string(data))
				if err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				io.WriteString(w, result)
			})
			mux.Handle("GET /ws/host", socket(ctx, room, live.Host, key, ""))
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			addr, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
			if !ok || r.Host != addr.String() {
				http.Error(w, "invalid host", 403)
				return
			}
			mux.ServeHTTP(w, r)
		})
	}
	mux.Handle("/api/health", Player())
	mux.HandleFunc("GET /{$}", page)
	mux.Handle("GET /ws/player", socket(ctx, room, live.Player, "", id))
	return mux
}

func socket(parent context.Context, room *live.Room, role live.Role, key, published string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme := "http://"
		if published != "" {
			scheme = "https://"
		}
		if r.Header.Get("Origin") != scheme+r.Host {
			http.Error(w, "invalid origin", 403)
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithCancel(parent)
		defer cancel()
		conn.SetReadLimit(4096)
		if role == live.Host {
			auth, stop := context.WithTimeout(ctx, 5*time.Second)
			var first live.Command
			err = wsjson.Read(auth, conn, &first)
			stop()
			if err != nil || first.Type != "auth" || first.Token != key {
				return
			}
			conn.SetReadLimit(3 << 20)
		}
		input := make(chan live.Command)
		go func() {
			defer cancel()
			for {
				var cmd live.Command
				if wsjson.Read(ctx, conn, &cmd) != nil {
					return
				}
				select {
				case input <- cmd:
				case <-ctx.Done():
					return
				}
			}
		}()
		// Detect connections lost silently when a phone switches networks.
		go func() {
			ticker := time.NewTicker(12 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					ping, end := context.WithTimeout(ctx, 5*time.Second)
					err := conn.Ping(ping)
					end()
					if err != nil {
						cancel()
						return
					}
				}
			}
		}()
		token := ""
		out := reply{}
		for {
			state, changed := room.Snapshot(role, token)
			if role != live.Player || token != "" {
				out.State = &state
			}
			if role == live.Player && token == "" {
				changed = nil
			}
			if out != (reply{}) {
				writeCtx, end := context.WithTimeout(ctx, 4*time.Second)
				err = wsjson.Write(writeCtx, conn, out)
				end()
				if err != nil {
					return
				}
			}
			out = reply{}
			select {
			case <-ctx.Done():
				return
			case <-changed:
			case c := <-input:
				switch role {
				case live.Host:
					err = room.Control(c)
				case live.Stage:
					return
				case live.Player:
					if published != "" && c.Room != published {
						return
					}
					var next string
					next, err = room.Play(c, token)
					if err == nil && token == "" {
						token = next
						defer room.Disconnect(token)
						out.Token = next
					}
				}
				if err != nil {
					out.Error = err.Error()
				}
			}
		}
	}
}
