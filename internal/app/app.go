package app

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/config"
	"github.com/artykzxc/quiz-nexus/internal/live"
	"github.com/artykzxc/quiz-nexus/internal/transport"
)

type App struct {
	Room              *live.Room
	StageURL, HostURL string
	servers           []*http.Server
	cancel            context.CancelFunc
	Done              chan error
}

func addresses(addr net.Addr) []string {
	host, port, _ := net.SplitHostPort(addr.String())
	var urls []string
	if net.ParseIP(host).IsUnspecified() {
		networks, _ := net.Interfaces()
		for _, n := range networks {
			if n.Flags&net.FlagUp == 0 || n.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, _ := n.Addrs()
			for _, a := range addrs {
				ip, _, err := net.ParseCIDR(a.String())
				if err == nil && ip.To4() != nil && ip.IsPrivate() {
					urls = append(urls, "http://"+net.JoinHostPort(ip.String(), port))
				}
			}
		}
		sort.Strings(urls)
		host = "127.0.0.1"
	}
	return append(urls, "http://"+net.JoinHostPort(host, port))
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
	a := &App{Room: live.New(addresses(player.Addr())), StageURL: base + "/stage", cancel: cancel, Done: make(chan error, 2)}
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
