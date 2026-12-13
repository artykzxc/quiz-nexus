package main

import (
	"context"
	"encoding/json"
	"log"
	"sync/atomic"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/app"
	"github.com/artykzxc/quiz-nexus/internal/config"
	"github.com/artykzxc/quiz-nexus/internal/live"
	"github.com/artykzxc/quiz-nexus/internal/ui"
	"github.com/pkg/browser"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Host struct {
	editing atomic.Bool
	server  *app.App
	ctx     context.Context
}

func (h *Host) Stage() error { return browser.OpenURL(h.server.StageURL) }

func (h *Host) Preview() error {
	v, _ := h.server.Room.Snapshot(live.Host, "")
	if v.Link == "" {
		return nil
	}
	return browser.OpenURL(v.Link)
}

func (h *Host) Control(payload string) error {
	var cmd live.Command
	if err := json.Unmarshal([]byte(payload), &cmd); err != nil {
		return err
	}
	return h.server.Room.Control(cmd)
}

func (h *Host) Watch(revision int) (string, error) {
	v, changed := h.server.Room.Snapshot(live.Host, "")
	if revision == v.Revision {
		select {
		case <-changed:
		case <-time.After(10 * time.Second):
		case <-h.ctx.Done():
			return "", h.ctx.Err()
		}
		v, _ = h.server.Room.Snapshot(live.Host, "")
	}
	data, err := json.Marshal(v)
	return string(data), err
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server, err := app.Start(ctx, config.Config{AdminAddr: "127.0.0.1:0", PlayerAddr: "0.0.0.0:0"}, false)
	if err != nil {
		log.Fatal(err)
	}
	defer server.Close()
	host := &Host{server: server, ctx: ctx}
	err = wails.Run(&options.App{
		Title: "Quiz Nexus", Width: 1180, Height: 820, MinWidth: 780, MinHeight: 600,
		BackgroundColour: options.NewRGB(15, 16, 26),
		AssetServer:      &assetserver.Options{Assets: ui.Assets()},
		Bind:             []interface{}{host},
		OnBeforeClose: func(ctx context.Context) bool {
			if !host.editing.Load() {
				return false
			}
			runtime.EventsEmit(ctx, "studio:close")
			return true
		},
		OnShutdown: func(context.Context) { cancel() },
	})
	if err != nil {
		log.Print(err)
	}
}

func (h *Host) Studio(payload string) (string, error) {
	return h.server.Room.Studio(payload)
}

func (h *Host) Editing(active bool) { h.editing.Store(active) }
