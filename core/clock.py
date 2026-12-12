
"""Monotonic game clock for Quiz Nexus."""

from __future__ import annotations

import math
import time
from collections.abc import Callable


class GameClock:
    """Independent, pause-aware phase timer."""

    def __init__(
        self,
        now: Callable[[], float] | None = None,
    ) -> None:
        self._now = now if now is not None else time.monotonic

        self._started_at: float | None = None
        self._paused_at: float | None = None
        self._duration = 0.0

    @property
    def active(self) -> bool:
        return self._started_at is not None

    @property
    def paused(self) -> bool:
        return self._paused_at is not None

    @property
    def duration(self) -> float:
        return self._duration

    @property
    def started_at(self) -> float | None:
        return self._started_at

    @property
    def deadline(self) -> float | None:
        if self._started_at is None:
            return None

        return self._started_at + self._duration

    def start(self, duration: float) -> None:
        if isinstance(duration, bool):
            raise ValueError("Invalid clock duration")

        duration = float(duration)

        if not math.isfinite(duration) or duration < 0:
            raise ValueError(
                "Duration must be finite and non-negative"
            )

        self._started_at = self._now()
        self._paused_at = None
        self._duration = duration

    def reset(self) -> None:
        self._started_at = None
        self._paused_at = None
        self._duration = 0.0

    def elapsed(self) -> float:
        if self._started_at is None:
            return 0.0

        current = (
            self._paused_at
            if self._paused_at is not None
            else self._now()
        )

        return max(0.0, current - self._started_at)

    def remaining(self) -> float:
        if not self.active:
            return 0.0

        return max(
            0.0,
            self._duration - self.elapsed(),
        )

    def expired(self) -> bool:
        return self.active and self.remaining() <= 0.0

    def pause(self) -> bool:
        if not self.active or self.paused:
            return False

        if self.expired():
            return False

        self._paused_at = self._now()
        return True

    def resume(self) -> bool:
        if self._paused_at is None:
            return False

        gap = self._now() - self._paused_at

        assert self._started_at is not None

        self._started_at += max(0.0, gap)
        self._paused_at = None

        return True

    def snapshot(self) -> dict:
        return {
            "active": self.active,
            "paused": self.paused,
            "duration": self.duration,
            "elapsed": self.elapsed(),
            "remaining": self.remaining(),
            "expired": self.expired(),
        }
