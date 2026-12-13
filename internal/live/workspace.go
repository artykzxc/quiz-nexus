package live

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/artykzxc/quiz-nexus/internal/engine"
	"github.com/artykzxc/quiz-nexus/internal/workspace"
)

type archive struct {
	quizKey  string
	store    *workspace.Store
	catalog  *workspace.Catalog
	report   *workspace.Result
	reportID string
	warning  string
	saved    bool
}

func (r *Room) Attach(store *workspace.Store) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store = store
	r.refreshCatalog()
	r.signal()
}

func (r *Room) refreshCatalog() {
	r.report = nil
	r.catalog = nil
	if r.store == nil {
		r.warning = "Локальное хранилище недоступно. Викторины и результаты не сохранятся."
		return
	}
	catalog, err := r.store.Catalog()
	if err != nil {
		slog.Error("read workspace", "error", err)
		r.warning = "Не удалось прочитать библиотеку. Проверьте доступ к рабочей папке."
		return
	}
	r.catalog = catalog
	r.warning = ""
}

func (r *Room) idle(c Command) error {
	var quiz engine.Quiz
	if c.Type == "open" || c.Type == "rehearse" {
		if len(c.Quiz) > 2<<20 {
			return errors.New("Размер файла превышает 2 МБ")
		}
		if err := json.Unmarshal(c.Quiz, &quiz); err != nil {
			return fmt.Errorf("Проверьте файл викторины (%v)", err)
		}
	} else {
		if r.store == nil {
			return errors.New("Локальное хранилище недоступно")
		}
		switch c.Type {
		case "library":
			r.refreshCatalog()
			r.signal()
			return nil
		case "inspect":
			report, err := r.store.Result(c.ID)
			if err != nil {
				return errors.New("Не удалось открыть отчёт")
			}
			r.reportID = c.ID
			r.report = report
			r.signal()
			return nil
		case "deleteQuiz", "deleteGame":
			if err := r.store.Delete(c.ID, c.Type == "deleteGame"); err != nil {
				return errors.New("Не удалось удалить запись")
			}
			r.refreshCatalog()
			r.signal()
			return nil
		case "replay":
			saved, err := r.store.Quiz(c.ID)
			if err != nil {
				return errors.New("Не удалось открыть викторину")
			}
			quiz = saved
		default:
			return errors.New("Откройте викторину")
		}
	}
	if len(r.networks) == 0 {
		return errors.New("Сетевой адрес пока недоступен")
	}
	game, err := engine.NewSession(quiz, nil, nil)
	if err != nil {
		return err
	}
	if c.Type == "rehearse" {
		r.virtual, err = cast(game, quiz.Settings.MaxPlayers)
		if err != nil {
			return err
		}
	} else if r.store != nil {
		r.quizKey, err = r.store.SaveQuiz(quiz)
		if err != nil {
			slog.Error("save quiz", "error", err)
			r.warning = "Викторина открыта, но не сохранена в библиотеке. Сохраните исходный файл."
		} else {
			r.warning = ""
		}
	}
	r.saved = false
	r.reportID = rand.Text()
	r.report = nil
	r.connections = make(map[string]int)
	r.session = game
	r.id = rand.Text()
	r.manual = false
	r.networkChanged = false
	if len(r.virtual) == 0 {
		r.invite(r.networks[0].Address)
	} else {
		for _, t := range r.virtual {
			r.connections[t] = 1
		}
	}
	r.signal()
	return nil
}

func (r *Room) saveFinished() {
	if len(r.virtual) > 0 || r.store == nil || r.saved {
		return
	}
	v := r.session.View("")
	if v.Phase != "finished" {
		return
	}
	roster, _ := r.session.Report()
	err := r.store.SaveResult(r.reportID, v.Title, r.quizKey, workspace.Result{Roster: roster, Questions: r.session.Breakdown()})
	if err != nil {
		slog.Error("save results", "error", err)
		r.warning = "Не удалось записать результаты. Проверьте свободное место и повторите сохранение перед закрытием комнаты."
		return
	}
	r.saved = true
	r.warning = ""
}

// Studio is exposed only through the native bridge or authenticated local host.
// Documents are returned to the caller and never included in game broadcasts.
func (r *Room) Studio(payload string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.session != nil || r.store == nil {
		return "", errors.New("Редактор сейчас недоступен")
	}
	var c workspace.Edit
	if err := json.Unmarshal([]byte(payload), &c); err != nil {
		return "", err
	}
	if c.Action == "rehearse" {
		var doc struct{ Quiz json.RawMessage }
		if err := json.Unmarshal(c.Body, &doc); err != nil {
			return "", err
		}
		return "{}", r.idle(Command{Type: "rehearse", Quiz: doc.Quiz})
	}
	doc, err := r.store.Edit(c)
	if err != nil {
		return "", err
	}
	if c.Action == "publish" || c.Action == "discard" {
		r.refreshCatalog()
		r.signal()
	}
	data, err := json.Marshal(doc)
	return string(data), err
}
