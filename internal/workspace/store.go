// Package workspace keeps host-owned data independent of live credentials.
package workspace

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/engine"
	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

type Entry struct {
	Version int    `json:"version,omitempty"`
	ID      string `json:"id"`
	Title   string `json:"title"`
	Time    int64  `json:"time"`
	Total   int    `json:"total"`
	Players int    `json:"players"`
}
type Catalog struct {
	Drafts  []Entry `json:"drafts"`
	Quizzes []Entry `json:"quizzes"`
	Games   []Entry `json:"games"`
}
type Result struct {
	Roster    []engine.Standing  `json:"roster"`
	Questions []engine.Breakdown `json:"questions"`
}

func Open(dir string) (*Store, error) {
	if dir == "" {
		home, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, "QuizNexus")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "workspace.sqlite")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = f.Close(); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = initSchema(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func initSchema(db *sql.DB) error {
	if _, err := db.Exec("PRAGMA busy_timeout=1000"); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err = tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch version {
	case 0:
		_, err = tx.Exec(`
   CREATE TABLE quizzes(id TEXT PRIMARY KEY,title TEXT NOT NULL,updated INTEGER NOT NULL,total INTEGER NOT NULL,body BLOB NOT NULL);
   CREATE TABLE games(id TEXT PRIMARY KEY,title TEXT NOT NULL,finished INTEGER NOT NULL,total INTEGER NOT NULL,players INTEGER NOT NULL,body BLOB NOT NULL);
   PRAGMA user_version=1;`)
		if err != nil {
			return err
		}
		fallthrough
	case 1:
		if _, err = tx.Exec(`CREATE TABLE drafts(id TEXT PRIMARY KEY,title TEXT NOT NULL,updated INTEGER NOT NULL,total INTEGER NOT NULL,body BLOB NOT NULL,version INTEGER NOT NULL); PRAGMA user_version=2;`); err != nil {
			return err
		}
	case 2:
	default:
		return fmt.Errorf("unsupported workspace version %d", version)
	}
	return tx.Commit()
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) SaveQuiz(q engine.Quiz) error {
	_, err := saveQuiz(s.db, q)
	return err
}

type executor interface {
	Exec(string, ...any) (sql.Result, error)
}

func saveQuiz(db executor, q engine.Quiz) (string, error) {
	body, err := json.Marshal(q)
	if err != nil {
		return "", err
	}
	id := fmt.Sprintf("%x", sha256.Sum256(body))
	_, err = db.Exec(`INSERT INTO quizzes VALUES(?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET updated=excluded.updated`, id, q.Title, time.Now().UnixMilli(), len(q.Questions), body)
	return id, err
}

func (s *Store) SaveResult(id, title string, result Result) error {
	body, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO games VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, id, title, time.Now().UnixMilli(), len(result.Questions), len(result.Roster), body)
	return err
}

func (s *Store) Catalog() (*Catalog, error) {
	rows, err := s.db.Query(`SELECT 0,id,title,updated AS stamp,total,0,0 FROM quizzes
 UNION ALL SELECT 1,id,title,finished,total,players,0 FROM games UNION ALL SELECT 2,id,title,updated,total,0,version FROM drafts ORDER BY stamp DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	c := &Catalog{Drafts: []Entry{}, Quizzes: []Entry{}, Games: []Entry{}}
	for rows.Next() {
		var e Entry
		var kind int
		if err = rows.Scan(&kind, &e.ID, &e.Title, &e.Time, &e.Total, &e.Players, &e.Version); err != nil {
			return nil, err
		}
		if kind == 2 {
			c.Drafts = append(c.Drafts, e)
		} else if kind == 1 {
			c.Games = append(c.Games, e)
		} else {
			c.Quizzes = append(c.Quizzes, e)
		}
	}
	return c, rows.Err()
}

func (s *Store) Quiz(id string) (engine.Quiz, error) {
	var body []byte
	var q engine.Quiz
	if err := s.db.QueryRow("SELECT body FROM quizzes WHERE id=?", id).Scan(&body); err != nil {
		return q, err
	}
	err := json.Unmarshal(body, &q)
	return q, err
}
func (s *Store) Result(id string) (*Result, error) {
	var body []byte
	var r Result
	if err := s.db.QueryRow("SELECT body FROM games WHERE id=?", id).Scan(&body); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) Delete(id string, game bool) error {
	query := "DELETE FROM quizzes WHERE id=?"
	if game {
		query = "DELETE FROM games WHERE id=?"
	}
	res, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.New("entry missing")
	}
	return nil
}
