package engine

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSessionLifecycle(t *testing.T) {
	var q Quiz
	if err := json.Unmarshal([]byte(`{"title":"T","questions":[{"question":"Q","options":["a","b"],"correct":0,"question_time":0,"answer_time":10,"results_time":2}]}`), &q); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(0, 0)
	s, err := NewSession(q, func() time.Time { return now }, nil)
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.Join("Ada")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Start() || !s.Tick() {
		t.Fatal("start")
	}
	if s.View(token).Correct != nil || s.Submit(token, 1, 0) {
		t.Fatal("leak or stale")
	}
	now = now.Add(5 * time.Second)
	if !s.Pause() || s.Submit(token, 0, 0) {
		t.Fatal("pause")
	}
	now = now.Add(time.Hour)
	if !s.Resume() || !s.Submit(token, 0, 0) || s.Submit(token, 0, 0) {
		t.Fatal("submit")
	}
	if s.View(token).Score != nil {
		t.Fatal("score leak")
	}
	now = now.Add(5300 * time.Millisecond)
	if !s.Tick() {
		t.Fatal("results")
	}
	v := s.View(token)
	if v.OwnResult == nil || v.OwnResult.Points != 750 || v.Correct == nil {
		t.Fatal(v)
	}
	now = now.Add(2 * time.Second)
	if !s.Tick() || s.View(token).Phase != "finished" {
		t.Fatal("finish")
	}
}
