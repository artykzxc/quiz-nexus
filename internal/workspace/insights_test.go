package workspace

import (
	"testing"

	"github.com/artykzxc/quiz-nexus/internal/engine"
)

func TestComparisonUsesVersionAndDisplayedAnswer(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	save := func(id, key string, correct int, counts []int) {
		t.Helper()
		q := engine.Breakdown{Text: "Q", Correct: correct, Counts: counts}
		if err := s.SaveResult(id, "Quiz", key, Result{Roster: make([]engine.Standing, 3), Questions: []engine.Breakdown{q}}); err != nil {
			t.Fatal(err)
		}
	}
	save("first", "same", 1, []int{0, 2, 1})
	save("other", "different", 0, []int{3, 0, 0})
	save("second", "same", 2, []int{0, 2, 1})
	save("last", "same", 0, []int{0, 3, 0})
	// Also exercise the tie-breaker for reports created in the same millisecond.
	if _, err := s.db.Exec("UPDATE games SET finished=42"); err != nil {
		t.Fatal(err)
	}
	check := func(id string, right int) {
		t.Helper()
		r, err := s.Result(id)
		if err != nil {
			t.Fatal(err)
		}
		prev := r.Previous
		if right < 0 && prev == nil {
			return
		}
		if prev == nil || prev.Players != 3 || len(prev.Right) != 1 || prev.Right[0] != right {
			t.Fatalf("%s: %+v", id, prev)
		}
	}
	check("first", -1)
	check("other", -1)
	check("second", 2)
	check("last", 1)
	if err := s.Delete("second", true); err != nil {
		t.Fatal(err)
	}
	check("last", 2)
}
