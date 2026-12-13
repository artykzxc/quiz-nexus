package workspace

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/engine"
)

// The editor can hold incomplete questions and unparsed composer text.
// Only published documents pass through the engine's full validation.
type Edit struct {
	Action  string          `json:"action"`
	ID      string          `json:"id"`
	Version int             `json:"version"`
	Body    json.RawMessage `json:"body"`
}
type Document struct {
	ID      string          `json:"id"`
	Version int             `json:"version"`
	Body    json.RawMessage `json:"body,omitempty"`
}

var conflict = errors.New("Черновик изменён в другом окне или удалён. Сохраните отдельную копию.")

func (s *Store) Edit(c Edit) (Document, error) {
	var d Document
	switch c.Action {
	case "read":
		d.ID = c.ID
		err := s.db.QueryRow("SELECT version,body FROM drafts WHERE id=?", d.ID).Scan(&d.Version, &d.Body)
		return d, err
	case "source":
		q, err := s.Quiz(c.ID)
		if err != nil {
			return d, err
		}
		d.Body, err = json.Marshal(struct {
			Quiz engine.Quiz `json:"quiz"`
		}{q})
		return d, err
	case "discard":
		res, err := s.db.Exec("DELETE FROM drafts WHERE id=? AND version=?", c.ID, c.Version)
		return d, checkVersion(res, err)
	case "save", "publish":
	default:
		return d, errors.New("Неизвестная команда редактора")
	}
	if len(c.Body) > 2<<20 {
		return d, errors.New("Размер черновика превышает 2 МБ")
	}
	var doc struct {
		Quiz     json.RawMessage
		Composer string
	}
	var meta struct {
		Title     string
		Questions []struct{ Options []string }
	}
	if json.Unmarshal(c.Body, &doc) != nil || json.Unmarshal(doc.Quiz, &meta) != nil || len(meta.Questions) < 1 || len(meta.Questions) > 500 {
		return d, errors.New("Проверьте структуру викторины и число вопросов")
	}
	for _, q := range meta.Questions {
		if len(q.Options) < 2 || len(q.Options) > 12 {
			return d, errors.New("Нужно от 2 до 12 вариантов")
		}
	}
	if c.Action == "publish" {
		if strings.TrimSpace(doc.Composer) != "" {
			return d, errors.New("Добавьте вопросы из быстрого ввода или очистите текст")
		}
		var q engine.Quiz
		if err := json.Unmarshal(doc.Quiz, &q); err != nil {
			return d, err
		}
		tx, err := s.db.Begin()
		if err != nil {
			return d, err
		}
		defer tx.Rollback()
		if c.ID != "" {
			if err = checkVersion(tx.Exec("DELETE FROM drafts WHERE id=? AND version=?", c.ID, c.Version)); err != nil {
				return d, err
			}
		}
		d.ID, err = saveQuiz(tx, q)
		if err != nil {
			return d, err
		}
		return d, tx.Commit()
	}
	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = "Без названия"
	}
	now := time.Now().UnixMilli()
	if c.ID == "" {
		d.ID = rand.Text()
		d.Version = 1
		_, err := s.db.Exec("INSERT INTO drafts(id,title,updated,total,body,version) VALUES(?,?,?,?,?,1)", d.ID, title, now, len(meta.Questions), []byte(c.Body))
		return d, err
	}
	d.ID = c.ID
	d.Version = c.Version + 1
	return d, checkVersion(s.db.Exec("UPDATE drafts SET title=?,updated=?,total=?,body=?,version=version+1 WHERE id=? AND version=?", title, now, len(meta.Questions), []byte(c.Body), c.ID, c.Version))
}

func checkVersion(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return conflict
	}
	return nil
}
