package live

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestInternetFailureAndStaleCallback(t *testing.T) {
	r := opened(t, "{}")
	defer r.ShutdownInternet()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	r.EnableInternet(ctx, func(context.Context, string, func(string)) error { return errors.New("offline") })
	control(t, r, "internetOn")
	for {
		v, changed := r.Snapshot(Host, "")
		if v.Internet.State == "error" {
			if v.Internet.Message != "offline" || v.QR == "" {
				t.Fatal("error or LAN invitation missing")
			}
			break
		}
		select {
		case <-changed:
		case <-ctx.Done():
			t.Fatal("no failure notification")
		}
	}
	if stage, _ := r.Snapshot(Stage, ""); stage.Internet != nil {
		t.Fatal("stage shows diagnostics")
	}
	r.EnableInternet(ctx, func(ctx context.Context, id string, ready func(string)) error {
		<-ctx.Done()
		ready("https://late.invalid/?room=" + id)
		return ctx.Err()
	})
	control(t, r, "internetOn")
	control(t, r, "close")
	r.workers.Wait()
	if v, _ := r.Snapshot(Host, ""); v.Internet != nil || v.Phase != "empty" {
		t.Fatal("late publication after close")
	}
}
