
import pytest

from core.clock import GameClock


class FakeTime:
    def __init__(self):
        self.value = 100.0

    def __call__(self):
        return self.value

    def advance(self, seconds):
        self.value += seconds


@pytest.fixture
def fake_time():
    return FakeTime()


@pytest.fixture
def clock(fake_time):
    return GameClock(now=fake_time)


def test_initial_state(clock):
    assert not clock.active
    assert not clock.paused
    assert not clock.expired()
    assert clock.remaining() == 0
    assert clock.elapsed() == 0
    assert clock.deadline is None


def test_start(clock):
    clock.start(20)

    assert clock.active
    assert clock.duration == 20
    assert clock.started_at == 100
    assert clock.deadline == 120
    assert clock.remaining() == 20


def test_elapsed(clock, fake_time):
    clock.start(20)
    fake_time.advance(7)

    assert clock.elapsed() == 7
    assert clock.remaining() == 13


def test_expiration(clock, fake_time):
    clock.start(20)
    fake_time.advance(20)

    assert clock.expired()
    assert clock.remaining() == 0


def test_remaining_never_negative(clock, fake_time):
    clock.start(5)
    fake_time.advance(100)

    assert clock.remaining() == 0


def test_pause(clock, fake_time):
    clock.start(20)
    fake_time.advance(7)

    assert clock.pause()

    fake_time.advance(100)

    assert clock.paused
    assert clock.elapsed() == 7
    assert clock.remaining() == 13


def test_resume(clock, fake_time):
    clock.start(20)
    fake_time.advance(7)

    clock.pause()
    fake_time.advance(10)

    assert clock.resume()
    assert not clock.paused
    assert clock.deadline == 130
    assert clock.remaining() == 13

    fake_time.advance(3)

    assert clock.remaining() == 10


def test_multiple_pauses(clock, fake_time):
    clock.start(20)

    for _ in range(3):
        fake_time.advance(2)
        assert clock.pause()

        fake_time.advance(10)
        assert clock.resume()

    assert clock.elapsed() == 6
    assert clock.remaining() == 14
    assert clock.deadline == 150


def test_duplicate_pause(clock):
    clock.start(20)

    assert clock.pause()
    assert not clock.pause()


def test_resume_without_pause(clock):
    clock.start(20)

    assert not clock.resume()


def test_pause_inactive(clock):
    assert not clock.pause()


def test_pause_expired(clock, fake_time):
    clock.start(5)
    fake_time.advance(5)

    assert not clock.pause()


def test_reset(clock):
    clock.start(20)
    clock.pause()
    clock.reset()

    assert not clock.active
    assert not clock.paused
    assert clock.deadline is None
    assert clock.duration == 0


def test_restart(clock, fake_time):
    clock.start(20)
    clock.pause()

    fake_time.advance(10)
    clock.start(30)

    assert not clock.paused
    assert clock.remaining() == 30
    assert clock.deadline == 140


def test_zero_duration(clock):
    clock.start(0)

    assert clock.active
    assert clock.expired()


@pytest.mark.parametrize(
    "duration",
    [
        -1,
        -100,
        float("inf"),
        float("-inf"),
        float("nan"),
        True,
        False,
    ],
)
def test_invalid_duration(clock, duration):
    with pytest.raises(ValueError):
        clock.start(duration)


def test_snapshot(clock, fake_time):
    clock.start(20)
    fake_time.advance(5)

    assert clock.snapshot() == {
        "active": True,
        "paused": False,
        "duration": 20,
        "elapsed": 5,
        "remaining": 15,
        "expired": False,
    }


def test_default_clock():
    clock = GameClock()
    clock.start(20)

    assert clock.active
    assert 0 < clock.remaining() <= 20
