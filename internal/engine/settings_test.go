package engine

import (
	"encoding/json"
	"testing"
	"time"
)

func TestLegacySettings(t *testing.T) {
	var s QuizSettings
	if err := json.Unmarshal([]byte(`{"answer_time":45,"speed_bonus":false}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.AnswerTime != 45 || s.ResultsTime != 5 || s.SpeedBonus {
		t.Fatal(s)
	}
}
func TestOverrides(t *testing.T) {
	s := DefaultSettings()
	zero := 0.0
	answer := 120.0
	points := 500
	v, err := s.Resolve(QuestionSettings{QuestionTime: &zero, AnswerTime: &answer, PointsCorrect: &points})
	if err != nil || v.QuestionTime != 0 || v.AnswerTime != 120 || v.PointsCorrect != 500 || s.AnswerTime != 20 {
		t.Fatal(v, err)
	}
}
func TestModes(t *testing.T) {
	s := DefaultSettings()
	s.ProgressMode = "hybrid"
	if _, ok := s.Duration("results"); ok {
		t.Fatal("hybrid results must wait")
	}
	if d, ok := s.Duration("answering"); !ok || d != 20*time.Second {
		t.Fatal(d, ok)
	}
	s.UnlimitedTime = true
	v, err := s.Resolve(QuestionSettings{})
	if err != nil || v.SpeedBonus {
		t.Fatal(v, err)
	}
	if _, ok := v.Duration("answering"); ok {
		t.Fatal("unlimited must wait")
	}
	s.ProgressMode = "manual"
	if _, ok := s.Duration("question"); ok {
		t.Fatal("manual must wait")
	}
}
func TestInvalid(t *testing.T) {
	s := DefaultSettings()
	s.AnswerTime = -1
	if s.Validate() == nil {
		t.Fatal("negative time accepted")
	}
}
