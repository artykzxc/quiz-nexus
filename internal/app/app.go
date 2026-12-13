package app

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/config"
	"github.com/artykzxc/quiz-nexus/internal/connect"
	"github.com/artykzxc/quiz-nexus/internal/live"
	"github.com/artykzxc/quiz-nexus/internal/transport"
	"github.com/artykzxc/quiz-nexus/internal/workspace"
)

type App struct {
	store             *workspace.Store
	Room              *live.Room
	StageURL, HostURL string
	servers           []*http.Server
	cancel            context.CancelFunc
	Done              chan error
}

func Start(parent context.Context, cfg config.Config, browserHost bool) (*App, error) {
	admin, err := net.Listen("tcp4", cfg.AdminAddr)
	if err != nil {
		return nil, fmt.Errorf("admin listener: %w", err)
	}
	if !admin.Addr().(*net.TCPAddr).IP.IsLoopback() {
		admin.Close()
		return nil, errors.New("admin must be loopback")
	}
	player, err := net.Listen("tcp4", cfg.PlayerAddr)
	if err != nil {
		admin.Close()
		return nil, fmt.Errorf("player listener: %w", err)
	}
	ctx, cancel := context.WithCancel(parent)
	base := "http://" + admin.Addr().String()
	a := &App{Room: live.New(nil), StageURL: base + "/stage", cancel: cancel, Done: make(chan error, 2)}
	_, port, _ := net.SplitHostPort(player.Addr().String())
	a.Room.UpdateNetworks([]live.Network{{Address: "http://127.0.0.1:" + port, Label: "Этот компьютер", Kind: "local"}})
	a.Room.UpdateNetworks(discover(player.Addr()))
	go monitor(ctx, a.Room, player.Addr())
	a.store, err = workspace.Open(os.Getenv("QUIZ_NEXUS_HOME"))
	if err != nil {
		slog.Error("open workspace", "error", err)
	}
	a.Room.Attach(a.store)
	a.Room.EnableInternet(ctx, func(ctx context.Context, id string, ready func(string)) error {
		return connect.Run(ctx, id, transport.PublicPlayer(ctx, a.Room, id), ready)
	})
	key := ""
	if browserHost {
		key = rand.Text()
		a.HostURL = base + "/host#" + key
	}
	go a.Room.Run(ctx)
	for i, ln := range []net.Listener{admin, player} {
		srv := &http.Server{Handler: transport.Client(ctx, a.Room, i == 0, key), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
		a.servers = append(a.servers, srv)
		go func() {
			if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
				a.Done <- err
			}
		}()
	}
	return a, nil
}

func (a *App) Close() {
	a.cancel()
	a.Room.ShutdownInternet()
	if a.store != nil {
		defer a.store.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	for _, srv := range a.servers {
		if srv.Shutdown(ctx) != nil {
			srv.Close()
		}
	}
}

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	a, err := Start(ctx, cfg, true)
	if err != nil {
		return err
	}
	defer a.Close()
	logger.Info("Private host link", "url", a.HostURL)
	select {
	case <-ctx.Done():
		return nil
	case err := <-a.Done:
		return err
	}
}
