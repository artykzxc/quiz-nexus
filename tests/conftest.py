from pathlib import Path

import pytest

from game import Game


FIXTURES = Path(__file__).parent / "fixtures"


@pytest.fixture
def quiz_path():
    return FIXTURES / "sample_quiz.json"


@pytest.fixture
def game(quiz_path):
    instance = Game(str(quiz_path))
    instance.result_time = 0.05
    return instance


@pytest.fixture
def player(game):
    token, error = game.join("Test Player")

    assert error is None
    assert token is not None

    return game.players[token]


@pytest.fixture
def event_log():
    events = []

    async def emit(event, data):
        events.append((event, data))

    return events, emit
