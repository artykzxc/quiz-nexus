// Package connect runs an opt-in, temporary Cloudflare Quick Tunnel.
package connect

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

var hostname = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com\b`)

// The application passes only a player handler bound to one room. Reject
// traffic until cloudflared supplies its actual hostname.
func Run(parent context.Context, room string, handler http.Handler, ready func(string)) error {
	exe, err := exec.LookPath("cloudflared")
	if err != nil {
		return errors.New("Установите cloudflared и перезапустите приложение. Локальный вход работает отдельно.")
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("Не удалось открыть временный вход")
	}
	defer ln.Close()
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	var origin atomic.Value
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, WriteTimeout: 15 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin.Load() != "https://"+r.Host || ctx.Err() != nil {
			http.NotFound(w, r)
			return
		}
		handler.ServeHTTP(w, r)
	})}
	defer srv.Close()
	go func() {
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			cancel()
		}
	}()
	home, err := os.MkdirTemp("", "nexus-connect-")
	if err != nil {
		return errors.New("Недоступна временная папка")
	}
	defer os.RemoveAll(home)
	cmd := exec.CommandContext(ctx, exe, "tunnel", "--no-autoupdate", "--metrics", "127.0.0.1:0", "--url", "http://"+ln.Addr().String())
	configureWindow(cmd)
	cmd.Dir = home
	cmd.Env = []string{"HOME=" + home, "USERPROFILE=" + home}
	for _, k := range []string{"PATH", "SystemRoot", "TEMP", "TMP", "TMPDIR", "LOCALAPPDATA", "APPDATA"} {
		if v := os.Getenv(k); v != "" {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	stream, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err = cmd.Start(); err != nil {
		return errors.New("Не удалось запустить cloudflared")
	}
	urls := make(chan string, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		scanner := bufio.NewScanner(stream)
		for scanner.Scan() {
			if u := hostname.FindString(scanner.Text()); u != "" {
				select {
				case urls <- u:
				default:
				}
			}
		}
		cancel()
	}()
	defer func() { cancel(); <-done; cmd.Wait() }()
	startup, stop := context.WithTimeout(ctx, 45*time.Second)
	defer stop()
	var base string
	select {
	case base = <-urls:
	case <-startup.Done():
		return errors.New("Cloudflare не выдал адрес. Проверьте подключение и повторите попытку")
	}
	origin.Store(base)
	// Allow the temporary hostname to propagate before the first DNS lookup.
	select {
	case <-time.After(4 * time.Second):
	case <-startup.Done():
		return errors.New("Подключение прервано")
	}
	var last error
	for {
		probe, end := context.WithTimeout(startup, 5*time.Second)
		last = verify(probe, base, room, http.DefaultTransport)
		end()
		if last == nil {
			break
		}
		select {
		case <-startup.Done():
			return fmt.Errorf("Туннель не прошёл проверку %v. Локальная игра доступна", last)
		case <-time.After(time.Second):
		}
	}
	stop()
	ready(base + "/?room=" + room)
	<-ctx.Done()
	return errors.New("Соединение с Cloudflare прервано")
}

func verify(ctx context.Context, base, room string, transport http.RoundTripper) error {
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/?room="+room, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		var dns *net.DNSError
		if errors.As(err, &dns) {
			return errors.New("DNS (адрес Cloudflare не найден)")
		}
		return errors.New("HTTPS")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 8192))
	res.Body.Close()
	if err != nil || res.StatusCode != 200 || !strings.Contains(string(data), "Quiz Nexus") {
		return fmt.Errorf("HTTPS (%d)", res.StatusCode)
	}
	c, _, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(base, "https")+"/ws/player?room="+room, &websocket.DialOptions{HTTPClient: client, HTTPHeader: http.Header{"Origin": {base}}})
	if err != nil {
		return errors.New("WSS")
	}
	defer c.CloseNow()
	c.CloseRead(ctx)
	if c.Ping(ctx) != nil {
		return errors.New("WSS ping")
	}
	return nil
}
