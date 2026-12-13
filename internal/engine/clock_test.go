package engine

import (
	"testing"
	"time"
)

func TestClockPauseResume(t *testing.T) {
	now := time.Unix(0, 0)
	c := NewClock(func() time.Time { return now })
	d := 20 * time.Second
	if !c.Start(&d) {
		t.Fatal("start")
	}
	now = now.Add(5 * time.Second)
	if !c.Pause() {
		t.Fatal("pause")
	}
	now = now.Add(time.Hour)
	s := c.Snapshot()
	if !s.Paused || *s.RemainingMs != 15000 {
		t.Fatal(s)
	}
	if !c.Resume() {
		t.Fatal("resume")
	}
	now = now.Add(15 * time.Second)
	if !c.Snapshot().Expired || c.Pause() {
		t.Fatal("expiry")
	}
}
func TestClockUnlimitedAndZero(t *testing.T) {
	now := time.Unix(0, 0)
	c := NewClock(func() time.Time { return now })
	c.Start(nil)
	now = now.Add(time.Hour)
	s := c.Snapshot()
	if !s.Unlimited || s.Expired || s.RemainingMs != nil {
		t.Fatal(s)
	}
	c.Stop()
	if c.Snapshot().Active {
		t.Fatal("stop")
	}
	d := time.Duration(0)
	c.Start(&d)
	if !c.Snapshot().Expired {
		t.Fatal("zero")
	}
	d = -time.Second
	if c.Start(&d) {
		t.Fatal("negative accepted")
	}
}
