# Timing Engine

Clock uses Go monotonic time when supplied by time.Now. An injected clock supports deterministic tests. Nil duration means unlimited; zero means immediate expiry. Pause excludes suspended time. Snapshot is synchronized and reports remaining milliseconds or null. Stop resets active state. Phase transitions and manual advancement belong to the future session engine, not the clock. No background goroutine is required.
