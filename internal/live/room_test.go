package live

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func opened(t *testing.T, settings string) *Room {
	t.Helper()
	r := New([]string{"http://127.0.0.1:8788"})
	quiz := `{"title":"Sample","settings":` + settings + `,"questions":[{"question":"Q","options":["a","b"],"correct":0}]}`
	if err := r.Control(Command{Type: "open", Quiz: json.RawMessage(quiz)}); err != nil {
		t.Fatal(err)
	}
	return r
}

func control(t *testing.T, r *Room, action string) {
	t.Helper()
	v, _ := r.Snapshot(Host, "")
	if err := r.Control(Command{Type: action, Phase: v.Phase, Index: v.Index, Room: v.Room}); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotsAndRoomRotation(t *testing.T) {
	r := opened(t, `{"progress_mode":"hybrid","question_time":0,"speed_bonus":false}`)
	lobby, changed := r.Snapshot(Host, "")
	if !strings.Contains(lobby.Link, lobby.Room) || lobby.QR == "" {
		t.Fatal("invitation")
	}
	join := Command{Type: "join", Name: "  Ada  ", Room: lobby.Room}
	token, err := r.Play(join, "")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-changed:
	default:
		t.Fatal("missing notification")
	}
	if _, err = r.Play(join, ""); err == nil {
		t.Fatal("duplicate name")
	}
	if _, err = r.Play(Command{Type: "start", Room: lobby.Room}, token); err == nil {
		t.Fatal("player controlled host")
	}
	control(t, r, "start")
	choice := 0
	answer := Command{Type: "answer", Room: lobby.Room, Choice: &choice}
	if _, err = r.Play(answer, token); err != nil {
		t.Fatal(err)
	}
	v, _ := r.Snapshot(Player, token)
	if v.Name != "Ada" || v.OwnAnswer == nil || v.Score != nil || v.Correct != nil || v.Link != "" || v.Roster != nil || v.Addresses != nil {
		t.Fatalf("player view: %+v", v)
	}
	if _, err = r.Play(answer, token); err == nil {
		t.Fatal("duplicate accepted")
	}
	control(t, r, "skip")
	stage, _ := r.Snapshot(Stage, "")
	if stage.Counts[0] != 1 || stage.Roster != nil || stage.OwnResult != nil {
		t.Fatal("stage report")
	}
	control(t, r, "skip")
	final, _ := r.Snapshot(Host, "")
	if final.Roster[0].Score != 1000 || final.Roster[0].Right != 1 {
		t.Fatal(final)
	}
	control(t, r, "close")
	if _, err = r.Play(join, ""); err == nil {
		t.Fatal("stale invitation")
	}
}

func TestAutomaticFinish(t *testing.T) {
	r := opened(t, `{"question_time":0,"answer_time":1,"results_time":0}`)
	go r.Run(t.Context())
	if _, err := r.Play(Command{Type: "join", Room: r.id, Name: "Ada"}, ""); err != nil {
		t.Fatal(err)
	}
	control(t, r, "start")
	timeout := time.After(4 * time.Second)
	for {
		state, changed := r.Snapshot(Host, "")
		if state.Phase == "finished" {
			return
		}
		select {
		case <-changed:
		case <-timeout:
			t.Fatal("scheduler timeout")
		}
	}
}

func TestConcurrentClass(t *testing.T) {
	r := opened(t, `{"question_time":0,"unlimited_time":true}`)
	const size = 30
	id := r.id
	var wg sync.WaitGroup
	tokens := make([]string, size)
	for i := range tokens {
		wg.Go(func() {
			token, err := r.Play(Command{Type: "join", Room: id, Name: fmt.Sprint(i)}, "")
			if err != nil {
				t.Error(err)
			}
			tokens[i] = token
		})
	}
	wg.Wait()
	control(t, r, "start")
	for i, token := range tokens {
		wg.Go(func() {
			choice := i % 2
			if _, err := r.Play(Command{Type: "answer", Room: id, Choice: &choice}, token); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	control(t, r, "skip")
	v, _ := r.Snapshot(Stage, "")
	if v.Answered != size || v.Counts[0] != 15 || v.Counts[1] != 15 {
		t.Fatal(v)
	}
}
