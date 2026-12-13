// Package live coordinates a single in-memory game across independent clients.
package live

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/engine"
	"github.com/skip2/go-qrcode"
)

type Role int

const (
	Player Role = iota
	Stage
	Host
)

type Command struct {
	Type    string          `json:"type"`
	Room    string          `json:"room"`
	Phase   string          `json:"phase"`
	Index   int             `json:"index"`
	Choice  *int            `json:"choice"`
	Name    string          `json:"name"`
	Token   string          `json:"token"`
	Quiz    json.RawMessage `json:"quiz"`
	Address string          `json:"address"`
}

type View struct {
	engine.SessionView
	Connected int               `json:"connected"`
	Revision  int               `json:"revision"`
	Room      string            `json:"room"`
	Addresses []string          `json:"addresses,omitempty"`
	Link      string            `json:"link,omitempty"`
	QR        string            `json:"qr,omitempty"`
	Roster    []engine.Standing `json:"roster,omitempty"`
	Counts    []int             `json:"counts,omitempty"`
}

type Room struct {
	mu          sync.Mutex
	connections map[string]int
	revision    int
	changed     chan struct{}
	session     *engine.Session
	id          string
	addresses   []string
	link, qr    string
}

func New(addresses []string) *Room {
	return &Room{changed: make(chan struct{}), addresses: addresses}
}

func (r *Room) signal() {
	r.revision++
	close(r.changed)
	r.changed = make(chan struct{})
}

func (r *Room) Run(ctx context.Context) {
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.mu.Lock()
			if r.session != nil && r.session.Tick() {
				r.advanceInstant()
				r.signal()
			}
			r.mu.Unlock()
		}
	}
}

// Zero-length preview and results phases should never flash on screen.
func (r *Room) advanceInstant() {
	for r.session.Tick() {
	}
}

func (r *Room) invite(addr string) {
	r.link = addr + "/?room=" + r.id
	png, err := qrcode.Encode(r.link, qrcode.Medium, 384)
	if err != nil {
		r.qr = ""
		return
	}
	r.qr = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}

// Snapshot and subscription are acquired together to avoid lost notifications.
func (r *Room) Snapshot(role Role, token string) (View, <-chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := View{Revision: r.revision}
	v.Phase = "empty"
	if role == Host {
		v.Addresses = r.addresses
	}
	if r.session == nil {
		return v, r.changed
	}
	if role == Player {
		if token == "" || !r.session.Reconnect(token) {
			return v, r.changed
		}
	}
	v.Room = r.id
	v.Connected = len(r.connections)
	v.SessionView = r.session.View(token)
	if role != Player {
		if v.Phase == "lobby" {
			v.Link = r.link
			v.QR = r.qr
		}
		if (role == Host && v.Phase == "lobby") || v.Phase == "results" || v.Phase == "finished" {
			v.Roster, v.Counts = r.session.Report()
			if v.Phase == "results" {
				v.Roster = nil
			}
		}
	}
	return v, r.changed
}

func (r *Room) Control(c Command) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c.Room != r.id {
		return fmt.Errorf("Комната уже изменилась")
	}
	if c.Type == "open" && r.session == nil {
		var quiz engine.Quiz
		if len(c.Quiz) > 2<<20 {
			return fmt.Errorf("Размер файла превышает 2 МБ")
		}
		if err := json.Unmarshal(c.Quiz, &quiz); err != nil {
			return fmt.Errorf("Проверьте файл викторины (%v)", err)
		}
		game, err := engine.NewSession(quiz, nil, nil)
		if err != nil {
			return err
		}
		r.connections = make(map[string]int)
		r.session = game
		r.id = rand.Text()
		r.invite(r.addresses[0])
		r.signal()
		return nil
	}
	if r.session == nil {
		return fmt.Errorf("Откройте викторину")
	}
	v := r.session.View("")
	if v.Index != c.Index || v.Phase != c.Phase {
		return fmt.Errorf("Этап уже изменился")
	}
	var ok bool
	switch c.Type {
	case "address":
		for _, addr := range r.addresses {
			if addr == c.Address && v.Phase == "lobby" {
				r.invite(addr)
				ok = true
				break
			}
		}
	case "close":
		r.connections = nil
		r.session = nil
		r.id, r.link, r.qr = "", "", ""
		r.signal()
		return nil
	case "start":
		ok = len(r.connections) > 0 && r.session.Start()
	case "skip":
		ok = !v.Clock.Paused && r.session.Skip()
	case "pause":
		ok = r.session.Pause()
	case "resume":
		ok = r.session.Resume()
	}
	if !ok {
		return fmt.Errorf("Команда сейчас недоступна")
	}
	r.advanceInstant()
	r.signal()
	return nil
}

// A connection can only answer as the player authenticated on that connection.
func (r *Room) Play(c Command, token string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.session == nil || c.Room != r.id {
		return "", fmt.Errorf("Комната закрыта. Отсканируйте новый QR-код")
	}
	switch c.Type {
	case "join":
		if token != "" {
			break
		}
		t, err := r.session.Join(c.Name)
		if err != nil {
			if err == engine.ErrNameTaken {
				return "", fmt.Errorf("Имя занято. Выберите другое")
			}
			return "", fmt.Errorf("Проверьте имя. Вход возможен только до старта при наличии мест")
		}
		r.connections[t] = 1
		r.signal()
		return t, nil
	case "reconnect":
		if token == "" && r.session.Reconnect(c.Token) {
			r.connections[c.Token]++
			r.signal()
			return c.Token, nil
		}
		return "", fmt.Errorf("Участник не найден. Войдите заново")
	case "answer":
		if token == "" || c.Choice == nil {
			break
		}
		if r.session.Submit(token, c.Index, *c.Choice) {
			r.signal()
			return token, nil
		}
		v := r.session.View(token)
		if v.Index != c.Index || v.Phase != "answering" || v.Clock.Expired {
			return token, fmt.Errorf("Время ответа истекло")
		}
		if v.Clock.Paused {
			return token, fmt.Errorf("Игра на паузе")
		}
		if v.OwnAnswer != nil {
			return token, fmt.Errorf("Ответ уже принят")
		}
	}
	return token, fmt.Errorf("Недоступное действие")
}

// Disconnect releases a socket, preserving the participant and their answers.
// A reload may create a new connection before the old one closes.
func (r *Room) Disconnect(token string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch r.connections[token] {
	case 0:
		return
	case 1:
		delete(r.connections, token)
		r.signal()
	default:
		r.connections[token]--
	}
}
