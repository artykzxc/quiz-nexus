// Package live coordinates a single in-memory game across independent clients.
package live

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/engine"
	"github.com/artykzxc/quiz-nexus/internal/workspace"
	"github.com/skip2/go-qrcode"
)

type Role int

const (
	Player Role = iota
	Stage
	Host
)

type Atmosphere struct {
	Theme  string `json:"theme"`
	Motion bool   `json:"motion"`
}
type Command struct {
	Atmosphere Atmosphere      `json:"atmosphere"`
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Room       string          `json:"room"`
	Phase      string          `json:"phase"`
	Index      int             `json:"index"`
	Choice     *int            `json:"choice"`
	Name       string          `json:"name"`
	Token      string          `json:"token"`
	Quiz       json.RawMessage `json:"quiz"`
	Address    string          `json:"address"`
}

type View struct {
	engine.SessionView
	Atmosphere     Atmosphere         `json:"atmosphere"`
	Internet       *Internet          `json:"internet,omitempty"`
	Rehearsal      bool               `json:"rehearsal,omitempty"`
	CanRetry       bool               `json:"canRetry,omitempty"`
	ReportID       string             `json:"reportID,omitempty"`
	Catalog        *workspace.Catalog `json:"catalog,omitempty"`
	Report         *workspace.Result  `json:"report,omitempty"`
	Warning        string             `json:"warning,omitempty"`
	Saved          bool               `json:"saved,omitempty"`
	Connected      int                `json:"connected"`
	Revision       int                `json:"revision"`
	Room           string             `json:"room"`
	Networks       []Network          `json:"networks,omitempty"`
	NetworkChanged bool               `json:"networkChanged,omitempty"`
	Link           string             `json:"link,omitempty"`
	QR             string             `json:"qr,omitempty"`
	Roster         []engine.Standing  `json:"roster,omitempty"`
	Counts         []int              `json:"counts,omitempty"`
}

type Room struct {
	atmosphere Atmosphere
	broadcast
	virtual []string
	archive
	mu                     sync.Mutex
	connections            map[string]int
	revision               int
	changed                chan struct{}
	session                *engine.Session
	id                     string
	networks               []Network
	selected               string
	manual, networkChanged bool
	link, qr               string
}

func New(addresses []string) *Room {
	r := &Room{atmosphere: Atmosphere{"cosmic", true}, changed: make(chan struct{})}
	for _, addr := range addresses {
		r.networks = append(r.networks, Network{Address: addr, Label: addr, Kind: "lan"})
	}
	return r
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
			if len(r.virtual) > 0 {
				r.rehearse()
			}
			r.mu.Unlock()
		}
	}
}

// Zero-length preview and results phases should never flash on screen.
func (r *Room) advanceInstant() {
	for r.session.Tick() {
	}
	r.saveFinished()
}

func (r *Room) invite(addr string) {
	r.selected = addr
	r.link = addr + "/?room=" + r.id
	r.qr = qrImage(r.link)
}
func qrImage(link string) string {
	png, err := qrcode.Encode(link, qrcode.Medium, 384)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}

// Snapshot and subscription are acquired together to avoid lost notifications.
func (r *Room) Snapshot(role Role, token string) (View, <-chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := View{Revision: r.revision, Atmosphere: r.atmosphere}
	v.Phase = "empty"
	if role == Host {
		v.Networks = r.networks
		v.NetworkChanged = r.networkChanged
		v.Warning = r.warning
		v.Saved = r.saved
		v.CanRetry = r.store != nil && !r.saved
		if r.session == nil {
			v.Catalog = r.catalog
			v.Report = r.report
			if r.report != nil {
				v.ReportID = r.reportID
			}
		}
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
		if v.Phase == "lobby" && (role == Host || (r.status != nil && r.status.State == "online")) {
			v.Internet = r.status
		} else if role == Host && r.status != nil {
			v.Internet = &Internet{State: r.status.State, Message: r.status.Message}
		}
		v.Rehearsal = len(r.virtual) > 0
		if v.Phase == "lobby" && !v.Rehearsal {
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
	if r.session == nil {
		return r.idle(c)
	}
	v := r.session.View("")
	if v.Index != c.Index || v.Phase != c.Phase {
		return fmt.Errorf("Этап уже изменился")
	}
	var ok bool
	switch c.Type {
	case "atmosphere":
		switch c.Atmosphere.Theme {
		case "cosmic", "academic", "cyber", "festival":
			r.atmosphere = c.Atmosphere
			r.signal()
			return nil
		}
	case "address":
		if len(r.virtual) > 0 {
			break
		}
		for _, n := range r.networks {
			addr := n.Address
			if addr == c.Address && v.Phase == "lobby" {
				r.manual = true
				r.networkChanged = false
				r.invite(addr)
				ok = true
				break
			}
		}
	case "internetOn":
		return r.startInternet()
	case "internetOff":
		r.stopInternet()
		r.signal()
		return nil
	case "close":
		r.stopInternet()
		r.virtual = nil
		r.connections = nil
		r.session = nil
		r.saved = false
		r.refreshCatalog()
		r.id, r.link, r.qr = "", "", ""
		r.signal()
		return nil
	case "retry":
		ok = v.Phase == "finished" && r.store != nil
	case "start":
		ok = len(r.connections) > 0 && r.session.Start()
		if ok && r.status != nil && r.status.State != "online" {
			r.stopInternet()
		}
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
	if len(r.virtual) > 0 || r.session == nil || c.Room != r.id {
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
