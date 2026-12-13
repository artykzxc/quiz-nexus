package live

import (
	"context"
	"errors"
	"sync"
)

type Publisher func(context.Context, string, func(string)) error
type Internet struct {
	State   string `json:"state"`
	Link    string `json:"link,omitempty"`
	QR      string `json:"qr,omitempty"`
	Message string `json:"message,omitempty"`
}
type broadcast struct {
	parent     context.Context
	run        Publisher
	workers    sync.WaitGroup
	cancel     context.CancelFunc
	status     *Internet
	generation int
}

func (r *Room) EnableInternet(ctx context.Context, run Publisher) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.parent = ctx
	r.run = run
}

func (r *Room) stopInternet() {
	if r.cancel != nil {
		r.cancel()
	}
	r.generation++
	r.cancel = nil
	r.status = nil
}

func (r *Room) ShutdownInternet() {
	r.mu.Lock()
	r.stopInternet()
	r.run = nil
	r.mu.Unlock()
	r.workers.Wait()
}

func (r *Room) startInternet() error {
	if r.run == nil || r.cancel != nil || len(r.virtual) != 0 || r.session.View("").Phase != "lobby" {
		return errors.New("Интернет-вход сейчас недоступен")
	}
	ctx, cancel := context.WithCancel(r.parent)
	r.cancel = cancel
	r.generation++
	generation, id, run := r.generation, r.id, r.run
	r.status = &Internet{State: "starting"}
	r.signal()
	r.workers.Go(func() {
		defer cancel()
		err := run(ctx, id, func(link string) {
			r.mu.Lock()
			defer r.mu.Unlock()
			if generation != r.generation || ctx.Err() != nil {
				return
			}
			r.status = &Internet{State: "online", Link: link, QR: qrImage(link)}
			r.signal()
		})
		r.mu.Lock()
		defer r.mu.Unlock()
		if generation != r.generation {
			return
		}
		r.cancel = nil
		r.status = &Internet{State: "error", Message: "Публичный вход отключён"}
		if err != nil {
			r.status.Message = err.Error()
		}
		r.signal()
	})
	return nil
}
