# Timing Engine

Clock uses Go monotonic time when supplied by time.Now. An injected clock supports deterministic tests. Nil duration means unlimited; zero means immediate expiry. Pause excludes suspended time. Snapshot is synchronized and reports remaining milliseconds or null. Stop resets active state. Session handles phase transitions and manual advancement. No background goroutine is required.
