package live

import (
	"math/rand/v2"

	"github.com/artykzxc/quiz-nexus/internal/engine"
)

// Virtual players use the same scoring, pause and phase rules as live players.
func cast(game *engine.Session, limit *int) ([]string, error) {
	names := []string{"Вега", "Сириус", "Альтаир", "Мира", "Капелла", "Ригель"}
	if limit != nil && *limit < len(names) {
		names = names[:*limit]
	}
	var tokens []string
	for _, name := range names {
		token, err := game.Join(name)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}
	return tokens, nil
}

func (r *Room) rehearse() {
	v := r.session.View("")
	if v.Phase != "answering" || v.Clock.Paused || v.Answered == len(r.virtual) {
		return
	}
	duration := int64(7000)
	if left := v.Clock.RemainingMs; left != nil {
		duration = min(duration, *left+v.Clock.ElapsedMs-300)
	}
	// Schedule by active time, so a pause never produces a burst on resume.
	for i := v.Answered; i < len(r.virtual); i++ {
		if v.Clock.ElapsedMs < duration*int64(i+1)/int64(len(r.virtual)+1) {
			break
		}
		if !r.session.Submit(r.virtual[i], v.Index, rand.IntN(len(v.Options))) {
			break
		}
		r.signal()
	}
}
