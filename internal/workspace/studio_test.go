package workspace

import (
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
)

func TestUpgradeAndPublish(t *testing.T) {
	dir := t.TempDir()
	legacy, err := sql.Open("sqlite", filepath.Join(dir, "workspace.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacy.Exec(`CREATE TABLE quizzes(id TEXT PRIMARY KEY,title TEXT NOT NULL,updated INTEGER NOT NULL,total INTEGER NOT NULL,body BLOB NOT NULL);
 CREATE TABLE games(id TEXT PRIMARY KEY,title TEXT NOT NULL,finished INTEGER NOT NULL,total INTEGER NOT NULL,players INTEGER NOT NULL,body BLOB NOT NULL);
 INSERT INTO quizzes VALUES('old','Legacy',1,1,'{"title":"Legacy","questions":[{"question":"Question","options":["1","2"],"correct":0}]}');
 INSERT INTO games VALUES('old','Legacy',1,1,1,'{"roster":[{"name":"Ada","score":7}]}');
 PRAGMA user_version=1;`)
	if err != nil {
		t.Fatal(err)
	}
	legacy.Close()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	old, err := store.Result("old")
	if err != nil || old.Roster[0].Score != 7 {
		t.Fatal("result lost")
	}
	source, err := store.Edit(Edit{Action: "source", ID: "old"})
	if err != nil {
		t.Fatal(err)
	}
	incomplete := json.RawMessage(`{"quiz":{"title":"","questions":[{"question":"","options":["",""],"correct":null}]},"composer":"Text"}`)
	d, err := store.Edit(Edit{Action: "save", Body: incomplete})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Edit(Edit{Action: "publish", ID: d.ID, Version: d.Version, Body: incomplete}); err == nil {
		t.Fatal("invalid publication")
	}
	restored, err := store.Edit(Edit{Action: "read", ID: d.ID})
	if err != nil || string(restored.Body) != string(incomplete) {
		t.Fatal("draft lost")
	}
	next, err := store.Edit(Edit{Action: "save", ID: d.ID, Version: d.Version, Body: source.Body})
	if err != nil {
		t.Fatal(err)
	}
	for _, act := range []string{"save", "publish", "discard"} {
		if _, err = store.Edit(Edit{Action: act, ID: d.ID, Version: d.Version, Body: source.Body}); !errors.Is(err, conflict) {
			t.Fatal("stale edit accepted", act, err)
		}
	}
	if _, err = store.db.Exec(`CREATE TRIGGER fail_write BEFORE INSERT ON quizzes BEGIN SELECT RAISE(ABORT, 'test failure'); END;`); err != nil {
		t.Fatal(err)
	}
	pub := Edit{Action: "publish", ID: d.ID, Version: next.Version, Body: source.Body}
	if _, err = store.Edit(pub); err == nil {
		t.Fatal("expected write error")
	}
	if _, err = store.Edit(Edit{Action: "read", ID: d.ID}); err != nil {
		t.Fatal("failed write removed draft")
	}
	if _, err = store.db.Exec("DROP TRIGGER fail_write"); err != nil {
		t.Fatal(err)
	}
	ready, err := store.Edit(pub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Quiz(ready.ID); err != nil {
		t.Fatal(err)
	}
	catalog, err := store.Catalog()
	if err != nil || len(catalog.Drafts) != 0 || len(catalog.Games) != 1 || len(catalog.Quizzes) != 2 {
		t.Fatal("bad migration", catalog, err)
	}
}
