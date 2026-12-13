package live

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/artykzxc/quiz-nexus/internal/workspace"
)

func TestChangingNetwork(t *testing.T) {
	r := opened(t, `{}`)
	first, _ := r.Snapshot(Host, "")
	wifi := Network{Address: "http://192.168.0.8:8080", Kind: "wifi"}
	local := Network{Address: first.Networks[0].Address, Kind: "local"}
	r.UpdateNetworks([]Network{wifi, local})
	host, _ := r.Snapshot(Host, "")
	stage, _ := r.Snapshot(Stage, "")
	if host.Room != first.Room || host.QR == first.QR || stage.Link != host.Link || !host.NetworkChanged || stage.Networks != nil {
		t.Fatal("no automatic update or stage leak")
	}
	if err := r.Control(Command{Type: "address", Room: host.Room, Phase: "lobby", Index: -1, Address: local.Address}); err != nil {
		t.Fatal(err)
	}
	wired := Network{Address: "http://10.0.0.8:8080", Kind: "ethernet"}
	r.UpdateNetworks([]Network{wifi, wired, local})
	host, _ = r.Snapshot(Host, "")
	if host.Link != first.Link {
		t.Fatal("manual choice overridden")
	}
	r.UpdateNetworks([]Network{wired})
	host, _ = r.Snapshot(Host, "")
	if !strings.HasPrefix(host.Link, wired.Address) || !host.NetworkChanged {
		t.Fatal("failed to replace stale address")
	}
}

func TestWorkspaceRestart(t *testing.T) {
	dir := t.TempDir()
	store, err := workspace.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := New([]string{"http://127.0.0.1:8788"})
	r.Attach(store)
	quiz := json.RawMessage(`{"title":"Local","settings":{"question_time":0,"unlimited_time":true},"questions":[{"question":"Q","options":["A","B","C"],"correct":1,"points_correct":7}]}`)
	if err = r.Control(Command{Type: "open", Quiz: quiz}); err != nil {
		t.Fatal(err)
	}
	id := r.id
	token, err := r.Play(Command{Type: "join", Name: "Ada", Room: id}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.Play(Command{Type: "join", Name: "Bo", Room: id}, ""); err != nil {
		t.Fatal(err)
	}
	control(t, r, "start")
	v, _ := r.Snapshot(Player, token)
	for i, opt := range v.Options {
		if opt == "B" {
			if _, err = r.Play(Command{Type: "answer", Room: id, Choice: &i}, token); err != nil {
				t.Fatal(err)
			}
		}
	}
	control(t, r, "skip")
	control(t, r, "skip")
	host, _ := r.Snapshot(Host, "")
	if !host.Saved {
		t.Fatal(host.Warning)
	}
	control(t, r, "retry")
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = workspace.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	r = New([]string{"http://127.0.0.1:8788"})
	r.Attach(store)
	host, _ = r.Snapshot(Host, "")
	if len(host.Catalog.Quizzes) != 1 || len(host.Catalog.Games) != 1 {
		t.Fatal("unexpected catalog")
	}
	quizID, gameID := host.Catalog.Quizzes[0].ID, host.Catalog.Games[0].ID
	if err = r.Control(Command{Type: "inspect", ID: gameID}); err != nil {
		t.Fatal(err)
	}
	host, _ = r.Snapshot(Host, "")
	q := host.Report.Questions[0]
	if q.Skipped != 1 || q.Options[q.Correct] != "B" || q.Counts[q.Correct] != 1 || host.Report.Roster[0].Score != 7 {
		t.Fatal(host.Report)
	}
	raw, _ := json.Marshal(host.Report)
	if strings.Contains(string(raw), token) || strings.Contains(string(raw), id) {
		t.Fatal("credentials retained")
	}
	for _, role := range []Role{Player, Stage} {
		v, _ := r.Snapshot(role, token)
		if v.Catalog != nil || v.Report != nil || v.ReportID != "" {
			t.Fatal("private workspace exposed")
		}
	}
	if err = r.Control(Command{Type: "replay", ID: quizID}); err != nil {
		t.Fatal(err)
	}
	if r.id == id {
		t.Fatal("invitation reused")
	}
	control(t, r, "close")
	host, _ = r.Snapshot(Host, "")
	if len(host.Catalog.Quizzes) != 1 {
		t.Fatal("duplicate quiz")
	}
	if err = r.Control(Command{Type: "deleteQuiz", ID: quizID}); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Result(gameID); err != nil {
		t.Fatal(err)
	}
	if err = r.Control(Command{Type: "deleteGame", ID: gameID}); err != nil {
		t.Fatal(err)
	}
	host, _ = r.Snapshot(Host, "")
	if len(host.Catalog.Games)+len(host.Catalog.Quizzes) != 0 {
		t.Fatal("deletion failed")
	}
}

func TestFailedWriteKeepsLiveScore(t *testing.T) {
	db, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := opened(t, `{"question_time":0,"unlimited_time":true}`)
	r.Attach(db)
	_, err = r.Play(Command{Type: "join", Room: r.id, Name: "Ada"}, "")
	if err != nil {
		t.Fatal(err)
	}
	control(t, r, "start")
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	control(t, r, "skip")
	control(t, r, "skip")
	v, _ := r.Snapshot(Host, "")
	if v.Saved || !v.CanRetry || v.Warning == "" || len(v.Roster) != 1 {
		t.Fatal("failed persistence was not reported")
	}
	stage, _ := r.Snapshot(Stage, "")
	if stage.Warning != "" || stage.CanRetry {
		t.Fatal("storage warning leaked to projector")
	}
}
