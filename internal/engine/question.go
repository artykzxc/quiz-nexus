package engine

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"unicode/utf8"
)

type Question struct {
	Text    string   `json:"question"`
	Options []string `json:"options"`
	Correct *int     `json:"correct"`
	QuestionSettings
}
type Quiz struct {
	Title     string       `json:"title"`
	Settings  QuizSettings `json:"settings"`
	Questions []Question   `json:"questions"`
}

func (q *Quiz) UnmarshalJSON(data []byte) error {
	type plain Quiz
	v := plain{Settings: DefaultSettings()}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*q = Quiz(v)
	return q.Validate()
}
func (q Quiz) Validate() error {
	if n := utf8.RuneCountInString(strings.TrimSpace(q.Title)); n < 1 || n > 80 {
		return fmt.Errorf("invalid title")
	}
	if err := q.Settings.Validate(); err != nil {
		return err
	}
	if len(q.Questions) < 1 || len(q.Questions) > 500 {
		return fmt.Errorf("invalid question count")
	}
	for i, v := range q.Questions {
		if _, err := PrepareQuestion(v, q.Settings, nil); err != nil {
			return fmt.Errorf("question %d: %w", i+1, err)
		}
	}
	return nil
}

type PreparedQuestion struct {
	Text     string
	Options  []string
	Correct  int
	Settings QuizSettings
}

// PrepareQuestion copies input; nil RNG disables shuffling for validation.
func PrepareQuestion(q Question, base QuizSettings, rng *rand.Rand) (PreparedQuestion, error) {
	p := PreparedQuestion{Text: strings.TrimSpace(q.Text), Options: append([]string(nil), q.Options...)}
	if n := utf8.RuneCountInString(p.Text); n < 1 || n > 500 {
		return p, fmt.Errorf("invalid question text")
	}
	if len(p.Options) < 2 || len(p.Options) > 12 || q.Correct == nil || *q.Correct < 0 || *q.Correct >= len(p.Options) {
		return p, fmt.Errorf("invalid options or correct index")
	}
	p.Correct = *q.Correct
	for i, v := range p.Options {
		p.Options[i] = strings.TrimSpace(v)
		if n := utf8.RuneCountInString(p.Options[i]); n < 1 || n > 500 {
			return p, fmt.Errorf("invalid option")
		}
	}
	s, err := base.Resolve(q.QuestionSettings)
	if err != nil {
		return p, err
	}
	p.Settings = s
	if rng != nil && s.ShuffleOptions && len(p.Options) > 2 {
		rng.Shuffle(len(p.Options), func(i, j int) {
			p.Options[i], p.Options[j] = p.Options[j], p.Options[i]
			if p.Correct == i {
				p.Correct = j
			} else if p.Correct == j {
				p.Correct = i
			}
		})
	}
	return p, nil
}
