package live

import (
	"github.com/artykzxc/quiz-nexus/internal/workspace"
	"testing"
)

func TestPrivateRehearsal(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	r := New([]string{"http://127.0.0.1"})
	r.Attach(store)
	_, err = r.Studio(`{"action":"rehearse","body":{"quiz":{"title":"Trial","settings":{"max_players":2,"question_time":0},"questions":[{"question":"Q","options":["A","B"],"correct":0}]}}}`)
	if err != nil {
		t.Fatal(err)
	}
	stage, _ := r.Snapshot(Stage, "")
	if !stage.Rehearsal || stage.Players != 2 || stage.Link != "" || stage.QR != "" {
		t.Fatal(stage)
	}
	if _, err = r.Play(Command{Type: "join", Room: stage.Room, Name: "Visitor"}, ""); err == nil {
		t.Fatal("unexpected admission")
	}
	control(t, r, "start")
	control(t, r, "skip")
	control(t, r, "skip")
	host, _ := r.Snapshot(Host, "")
	if host.Phase != "finished" || host.Saved {
		t.Fatal(host)
	}
	control(t, r, "close")
	host, _ = r.Snapshot(Host, "")
	if len(host.Catalog.Quizzes)+len(host.Catalog.Games) != 0 {
		t.Fatal("test data persisted")
	}
}
