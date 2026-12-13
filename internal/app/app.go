package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/artykzxc/quiz-nexus/internal/config"
	"github.com/artykzxc/quiz-nexus/internal/transport"
	"log/slog"
	"net"
	"net/http"
	"time"
)

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	admin, err := net.Listen("tcp", cfg.AdminAddr)
	if err != nil {
		return fmt.Errorf("admin listener: %w", err)
	}
	defer admin.Close()
	player, err := net.Listen("tcp", cfg.PlayerAddr)
	if err != nil {
		return fmt.Errorf("player listener: %w", err)
	}
	defer player.Close()
	servers := []*http.Server{
		{Handler: transport.Admin(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second},
		{Handler: transport.Player(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second},
	}
	listeners := []net.Listener{admin, player}
	errs := make(chan error, len(servers))
	for i, srv := range servers {
		l := listeners[i]
		logger.Info("gateway listening", "address", l.Addr().String())
		go func(s *http.Server, ln net.Listener) { errs <- s.Serve(ln) }(srv, l)
	}
	var result error
	select {
	case <-ctx.Done():
	case err := <-errs:
		if !errors.Is(err, http.ErrServerClosed) {
			result = err
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, srv := range servers {
		if err := srv.Shutdown(shutdown); err != nil {
			_ = srv.Close()
			result = errors.Join(result, err)
		}
	}
	return result
}
