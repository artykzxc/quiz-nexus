package engine

import (
	"encoding/json"
	"math/rand"
	"testing"
	"time"
)

func TestQuestionPreparation(t *testing.T) {
	var q Quiz
	err := json.Unmarshal([]byte(`{"title":"Test","questions":[{"question":"Q","options":["a","b","c"],"correct":0,"answer_time":60,"points_correct":200}]}`), &q)
	if err != nil {
		t.Fatal(err)
	}
	p, err := PrepareQuestion(q.Questions[0], q.Settings, rand.New(rand.NewSource(42)))
	if err != nil || p.Options[p.Correct] != "a" || p.Settings.AnswerTime != 60 || p.Settings.PointsCorrect != 200 || q.Questions[0].Options[0] != "a" {
		t.Fatalf("bad preparation: %+v %v", p, err)
	}
	if ScoreAnswer(p.Settings, true, 30*time.Second) != 150 {
		t.Fatal("bad score")
	}
}
func TestMissingCorrect(t *testing.T) {
	var q Quiz
	if json.Unmarshal([]byte(`{"title":"T","questions":[{"question":"Q","options":["a","b"]}]}`), &q) == nil {
		t.Fatal("missing correct accepted")
	}
}
func TestScoringModes(t *testing.T) {
	s := DefaultSettings()
	if ScoreAnswer(s, false, 0) != 0 || ScoreAnswer(s, true, 0) != 1000 || ScoreAnswer(s, true, 20*time.Second) != 500 {
		t.Fatal("bad score")
	}
	s.UnlimitedTime = true
	if ScoreAnswer(s, true, time.Hour) != 1000 {
		t.Fatal("unlimited")
	}
	s.PointsCorrect = 0
	if ScoreAnswer(s, true, 0) != 0 {
		t.Fatal("zero")
	}
}
