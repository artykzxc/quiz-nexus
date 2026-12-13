package engine

import (
	"encoding/json"
	"fmt"
	"math"
	"time"
)

type QuizSettings struct {
	QuestionTime   float64 `json:"question_time"`
	AnswerTime     float64 `json:"answer_time"`
	ResultsTime    float64 `json:"results_time"`
	PointsCorrect  int     `json:"points_correct"`
	SpeedBonus     bool    `json:"speed_bonus"`
	ShuffleOptions bool    `json:"shuffle_options"`
	MaxPlayers     *int    `json:"max_players"`
	ProgressMode   string  `json:"progress_mode"`
	UnlimitedTime  bool    `json:"unlimited_time"`
}
type QuestionSettings struct {
	QuestionTime  *float64 `json:"question_time,omitempty"`
	AnswerTime    *float64 `json:"answer_time,omitempty"`
	ResultsTime   *float64 `json:"results_time,omitempty"`
	PointsCorrect *int     `json:"points_correct,omitempty"`
	SpeedBonus    *bool    `json:"speed_bonus,omitempty"`
	Shuffle       *bool    `json:"shuffle,omitempty"`
	UnlimitedTime *bool    `json:"unlimited_time,omitempty"`
}

func DefaultSettings() QuizSettings {
	return QuizSettings{QuestionTime: 5, AnswerTime: 20, ResultsTime: 5, PointsCorrect: 1000, SpeedBonus: true, ShuffleOptions: true, ProgressMode: "automatic"}
}
func (s *QuizSettings) UnmarshalJSON(data []byte) error {
	type plain QuizSettings
	v := plain(DefaultSettings())
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*s = QuizSettings(v)
	return s.Validate()
}
func (s QuizSettings) Validate() error {
	for _, v := range []struct {
		name            string
		value, min, max float64
	}{
		{"question_time", s.QuestionTime, 0, 3600}, {"answer_time", s.AnswerTime, 1, 86400}, {"results_time", s.ResultsTime, 0, 3600},
	} {
		if math.IsNaN(v.value) || math.IsInf(v.value, 0) || v.value < v.min || v.value > v.max {
			return fmt.Errorf("invalid %s: expected %g..%g seconds", v.name, v.min, v.max)
		}
	}
	if s.PointsCorrect < 0 || s.PointsCorrect > 100000 {
		return fmt.Errorf("invalid points_correct")
	}
	if s.MaxPlayers != nil && (*s.MaxPlayers < 1 || *s.MaxPlayers > 1000) {
		return fmt.Errorf("invalid max_players")
	}
	switch s.ProgressMode {
	case "automatic", "manual", "hybrid":
	default:
		return fmt.Errorf("invalid progress_mode")
	}
	return nil
}
func (s QuizSettings) Resolve(q QuestionSettings) (QuizSettings, error) {
	if q.QuestionTime != nil {
		s.QuestionTime = *q.QuestionTime
	}
	if q.AnswerTime != nil {
		s.AnswerTime = *q.AnswerTime
	}
	if q.ResultsTime != nil {
		s.ResultsTime = *q.ResultsTime
	}
	if q.PointsCorrect != nil {
		s.PointsCorrect = *q.PointsCorrect
	}
	if q.SpeedBonus != nil {
		s.SpeedBonus = *q.SpeedBonus
	}
	if q.Shuffle != nil {
		s.ShuffleOptions = *q.Shuffle
	}
	if q.UnlimitedTime != nil {
		s.UnlimitedTime = *q.UnlimitedTime
	}
	if s.UnlimitedTime || s.ProgressMode == "manual" {
		s.SpeedBonus = false
	}
	return s, s.Validate()
}

// Duration returns false for phases requiring manual advancement.
func (s QuizSettings) Duration(phase string) (time.Duration, bool) {
	if s.ProgressMode == "manual" {
		return 0, false
	}
	var seconds float64
	switch phase {
	case "question":
		seconds = s.QuestionTime
	case "answering":
		if s.UnlimitedTime {
			return 0, false
		}
		seconds = s.AnswerTime
	case "results":
		if s.ProgressMode == "hybrid" {
			return 0, false
		}
		seconds = s.ResultsTime
	default:
		return 0, false
	}
	return time.Duration(seconds * float64(time.Second)), true
}
