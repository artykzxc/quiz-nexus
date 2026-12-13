package engine

import (
	"sync"
	"time"
)

// Clock measures active time. A nil limit means unlimited time.
type Clock struct {
	mu                        sync.Mutex
	now                       func() time.Time
	started                   time.Time
	frozen                    time.Time
	limit                     time.Duration
	active, paused, unlimited bool
}

type ClockState struct {
	Active      bool   `json:"active"`
	Paused      bool   `json:"paused"`
	Unlimited   bool   `json:"unlimited"`
	ElapsedMs   int64  `json:"elapsedMs"`
	RemainingMs *int64 `json:"remainingMs"`
	Expired     bool   `json:"expired"`
}

func NewClock(now func() time.Time) *Clock {
	if now == nil {
		now = time.Now
	}
	return &Clock{now: now}
}

func (c *Clock) Start(limit *time.Duration) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if limit != nil && *limit < 0 {
		return false
	}
	c.active = true
	c.paused = false
	c.unlimited = limit == nil
	c.limit = 0
	if limit != nil {
		c.limit = *limit
	}
	c.started = c.now()
	c.frozen = time.Time{}
	return true
}
func (c *Clock) elapsed(now time.Time) time.Duration {
	if !c.active {
		return 0
	}
	if c.paused {
		now = c.frozen
	}
	d := now.Sub(c.started)
	if d < 0 {
		return 0
	}
	return d
}
func (c *Clock) Pause() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if !c.active || c.paused || (!c.unlimited && c.elapsed(now) >= c.limit) {
		return false
	}
	c.frozen = now
	c.paused = true
	return true
}
func (c *Clock) Resume() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.active || !c.paused {
		return false
	}
	d := c.now().Sub(c.frozen)
	if d > 0 {
		c.started = c.started.Add(d)
	}
	c.paused = false
	return true
}
func (c *Clock) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.active = false
	c.paused = false
	c.unlimited = false
}
func (c *Clock) Snapshot() ClockState {
	c.mu.Lock()
	defer c.mu.Unlock()
	elapsed := c.elapsed(c.now())
	s := ClockState{Active: c.active, Paused: c.paused, Unlimited: c.unlimited, ElapsedMs: elapsed.Milliseconds()}
	if c.active && !c.unlimited {
		remaining := c.limit - elapsed
		if remaining < 0 {
			remaining = 0
		}
		ms := remaining.Milliseconds()
		if remaining%time.Millisecond != 0 {
			ms++
		}
		s.RemainingMs = &ms
		s.Expired = remaining == 0
	}
	return s
}
