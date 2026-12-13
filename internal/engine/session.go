package engine

import (
	crand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

var ErrNameTaken = errors.New("name taken")

type SessionAnswer struct {
	Choice    int   `json:"choice"`
	Correct   bool  `json:"correct"`
	Points    int   `json:"points"`
	ElapsedMs int64 `json:"elapsedMs"`
}
type sessionPlayer struct {
	name    string
	score   int
	answers map[int]SessionAnswer
}
type Session struct {
	mu         sync.Mutex
	answered   int
	clock      *Clock
	phase      string
	index      int
	title      string
	maxPlayers int
	questions  []PreparedQuestion
	players    map[string]*sessionPlayer
}
type SessionView struct {
	Name      string         `json:"name,omitempty"`
	Phase     string         `json:"phase"`
	Index     int            `json:"index"`
	Total     int            `json:"total"`
	Title     string         `json:"title"`
	Clock     ClockState     `json:"clock"`
	Players   int            `json:"players"`
	Text      string         `json:"text,omitempty"`
	Options   []string       `json:"options,omitempty"`
	Correct   *int           `json:"correct,omitempty"`
	Answered  int            `json:"answered"`
	OwnAnswer *int           `json:"ownAnswer,omitempty"`
	OwnResult *SessionAnswer `json:"ownResult,omitempty"`
	Score     *int           `json:"score,omitempty"`
}

func NewSession(q Quiz, now func() time.Time, rng *rand.Rand) (*Session, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	s := &Session{clock: NewClock(now), phase: "lobby", index: -1, title: q.Title, maxPlayers: 1000, players: make(map[string]*sessionPlayer)}
	if q.Settings.MaxPlayers != nil {
		s.maxPlayers = *q.Settings.MaxPlayers
	}
	for _, v := range q.Questions {
		p, err := PrepareQuestion(v, q.Settings, rng)
		if err != nil {
			return nil, err
		}
		s.questions = append(s.questions, p)
	}
	return s, nil
}
func (s *Session) Join(raw string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, raw)), " ")
	r := []rune(name)
	if len(r) > 20 {
		name = string(r[:20])
	}
	if name == "" || s.phase != "lobby" || len(s.players) >= s.maxPlayers {
		return "", fmt.Errorf("join unavailable")
	}
	for _, p := range s.players {
		if strings.EqualFold(p.name, name) {
			return "", ErrNameTaken
		}
	}
	var b [32]byte
	if _, err := crand.Read(b[:]); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b[:])
	if _, ok := s.players[token]; ok {
		return "", fmt.Errorf("token collision")
	}
	s.players[token] = &sessionPlayer{name: name, answers: make(map[int]SessionAnswer)}
	return token, nil
}
func (s *Session) Kick(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.phase != "lobby" || s.players[token] == nil {
		return false
	}
	delete(s.players, token)
	return true
}
func (s *Session) Reconnect(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.players[token] != nil
}
func (s *Session) running() bool { return s.phase != "lobby" && s.phase != "finished" }
func (s *Session) advance() {
	switch s.phase {
	case "lobby", "results":
		s.answered = 0
		s.index++
		if s.index >= len(s.questions) {
			s.phase = "finished"
			s.clock.Stop()
			return
		}
		s.phase = "question"
	case "question":
		s.phase = "answering"
	case "answering":
		s.phase = "results"
	}
	d, timed := s.questions[s.index].Settings.Duration(s.phase)
	if timed {
		if s.phase == "answering" {
			d += 300 * time.Millisecond
		}
		s.clock.Start(&d)
	} else {
		s.clock.Start(nil)
	}
}
func (s *Session) Start() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.phase != "lobby" || len(s.players) == 0 {
		return false
	}
	s.advance()
	return true
}
func (s *Session) Tick() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.clock.Snapshot()
	if !s.running() || c.Paused || !c.Expired {
		return false
	}
	s.advance()
	return true
}
func (s *Session) Skip() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running() {
		return false
	}
	s.advance()
	return true
}
func (s *Session) Pause() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running() && s.clock.Pause()
}
func (s *Session) Resume() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running() && s.clock.Resume()
}
func (s *Session) Submit(token string, index, choice int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.players[token]
	if p == nil || s.phase != "answering" || index != s.index {
		return false
	}
	c := s.clock.Snapshot()
	q := s.questions[index]
	if c.Paused || c.Expired || choice < 0 || choice >= len(q.Options) {
		return false
	}
	if _, ok := p.answers[index]; ok {
		return false
	}
	correct := choice == q.Correct
	points := ScoreAnswer(q.Settings, correct, time.Duration(c.ElapsedMs)*time.Millisecond)
	p.answers[index] = SessionAnswer{choice, correct, points, c.ElapsedMs}
	s.answered++
	p.score += points
	return true
}
func (s *Session) View(token string) SessionView {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := SessionView{Phase: s.phase, Index: s.index, Total: len(s.questions), Title: s.title, Clock: s.clock.Snapshot(), Players: len(s.players)}
	if s.running() {
		q := s.questions[s.index]
		v.Text = q.Text
		if s.phase != "question" {
			v.Options = append([]string(nil), q.Options...)
		}
		if s.phase == "results" {
			correct := q.Correct
			v.Correct = &correct
		}
		v.Answered = s.answered
	}
	if p := s.players[token]; p != nil {
		v.Name = p.name
		if a, ok := p.answers[s.index]; ok {
			choice := a.Choice
			v.OwnAnswer = &choice
			if s.phase == "results" {
				v.OwnResult = &a
			}
		}
		if s.phase == "results" || s.phase == "finished" {
			score := p.score
			v.Score = &score
		}
	}
	return v
}

// Standing deliberately excludes the credential used for reconnecting.
type Standing struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
	Right int    `json:"right"`
}

// Report is for the local host and the projector after answers close.
func (s *Session) Report() ([]Standing, []int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var counts []int
	if s.phase == "results" {
		counts = make([]int, len(s.questions[s.index].Options))
	}
	rows := make([]Standing, 0, len(s.players))
	for _, p := range s.players {
		row := Standing{Name: p.name}
		if s.phase == "results" || s.phase == "finished" {
			row.Score = p.score
			for _, a := range p.answers {
				if a.Correct {
					row.Right++
				}
			}
		}
		if a, ok := p.answers[s.index]; ok && counts != nil {
			counts[a.Choice]++
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Score != rows[j].Score {
			return rows[i].Score > rows[j].Score
		}
		return rows[i].Name < rows[j].Name
	})
	return rows, counts
}

// Breakdown preserves the actual displayed order of shuffled options.
type Breakdown struct {
	Text    string   `json:"text"`
	Options []string `json:"options"`
	Correct int      `json:"correct"`
	Counts  []int    `json:"counts"`
	Skipped int      `json:"skipped"`
}

func (s *Session) Breakdown() []Breakdown {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.phase != "finished" {
		return nil
	}
	rows := make([]Breakdown, len(s.questions))
	for i, q := range s.questions {
		b := Breakdown{q.Text, append([]string(nil), q.Options...), q.Correct, make([]int, len(q.Options)), 0}
		for _, p := range s.players {
			if a, ok := p.answers[i]; ok {
				b.Counts[a.Choice]++
			} else {
				b.Skipped++
			}
		}
		rows[i] = b
	}
	return rows
}
