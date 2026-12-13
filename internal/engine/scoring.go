package engine

import (
	"math"
	"time"
)

// ScoreAnswer awards no points for incorrect answers. The speed bonus decreases
// linearly to half the configured points at the nominal deadline.
func ScoreAnswer(s QuizSettings, correct bool, elapsed time.Duration) int {
	if !correct || s.PointsCorrect <= 0 {
		return 0
	}
	if !s.SpeedBonus || s.UnlimitedTime || s.ProgressMode == "manual" || s.AnswerTime <= 0 {
		return s.PointsCorrect
	}
	fraction := math.Max(0, math.Min(1, elapsed.Seconds()/s.AnswerTime))
	return int(math.Round(float64(s.PointsCorrect) * (1 - fraction/2)))
}
