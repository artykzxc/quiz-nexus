
import asyncio
import json
import time

import pytest

from game import (
    Game,
    _num,
    PHASE_QUESTION,
    PHASE_ANSWERING,
    PHASE_RESULTS,
)


pytestmark = pytest.mark.unit


def create_game(tmp_path, questions, settings=None):
    path = tmp_path / "extended_quiz.json"

    path.write_text(
        json.dumps({
            "title": "Extended Test",
            "settings": settings or {},
            "questions": questions,
        }),
        encoding="utf-8",
    )

    return Game(str(path))


def open_phase(game, index=0):
    game.phase = PHASE_ANSWERING
    game.q_index = index
    game.answer_started = time.monotonic()
    game.answer_deadline = (
        game.answer_started + game.answer_time + 0.3
    )


# ==========================================
# NUMERIC VALIDATION
# ==========================================

@pytest.mark.parametrize(
    "value",
    [
        None,
        "invalid",
        0,
        -1,
        float("nan"),
        float("inf"),
        float("-inf"),
    ],
)
def test_numeric_fallback(value):
    assert _num(value, 20) == 20.0


def test_numeric_conversion():
    assert _num("15", 20) == 15.0


# ==========================================
# QUESTION PARSING
# ==========================================

def test_alternative_question_text(tmp_path):
    game = create_game(
        tmp_path,
        [{
            "text": "Alternative text",
            "options": ["A", "B"],
            "correct": 0,
        }],
    )

    assert game.questions[0]["text"] == "Alternative text"


def test_numeric_options(tmp_path):
    game = create_game(
        tmp_path,
        [{
            "question": "Choose number",
            "options": [1, 2.0, 3.5],
            "correct": 1,
            "shuffle": False,
        }],
    )

    assert game.questions[0]["options"] == [
        "1", "2", "3.5"
    ]


@pytest.mark.parametrize(
    "invalid",
    [None, True, False, "", "  ", [], {}],
)
def test_invalid_option(tmp_path, invalid):
    with pytest.raises(ValueError):
        create_game(
            tmp_path,
            [{
                "question": "Invalid option",
                "options": ["A", invalid],
                "correct": 0,
            }],
        )


@pytest.mark.parametrize(
    "invalid",
    [True, False, "1", 0.5, -1, None],
)
def test_invalid_correct_index(tmp_path, invalid):
    with pytest.raises(ValueError):
        create_game(
            tmp_path,
            [{
                "question": "Invalid index",
                "options": ["A", "B"],
                "correct": invalid,
            }],
        )


def test_shuffle_preserves_correct_answer(tmp_path):
    game = create_game(
        tmp_path,
        [{
            "question": "Choose correct",
            "options": ["Wrong", "Correct", "Other"],
            "correct": 1,
        }],
        {"shuffle_options": True},
    )

    question = game.questions[0]

    assert question["options"][question["correct"]] == "Correct"


def test_binary_options_not_shuffled(tmp_path):
    game = create_game(
        tmp_path,
        [{
            "question": "True or false?",
            "options": ["True", "False"],
            "correct": 0,
        }],
        {"shuffle_options": True},
    )

    assert game.questions[0]["options"] == [
        "True", "False"
    ]


# ==========================================
# TIMER AND PAUSE
# ==========================================

def test_question_timer(game):
    game.phase = PHASE_QUESTION
    game.question_started = time.monotonic()

    assert 0 <= game.question_left() <= game.show_time
    assert game.phase_total() == game.show_time


def test_answer_timer(game):
    open_phase(game)

    assert 0 <= game.answer_left() <= game.answer_time
    assert game.phase_total() == game.answer_time


def test_lobby_timer(game):
    assert game.phase_left() == 0
    assert game.phase_total() == 0


async def test_pause_freezes_timer(game):
    open_phase(game)

    await game.pause()

    before = game.answer_left()

    await asyncio.sleep(0.05)

    after = game.answer_left()

    assert before == after

    await game.resume()


async def test_duplicate_pause_rejected(game):
    open_phase(game)

    assert await game.pause() is True
    assert await game.pause() is False

    await game.resume()


async def test_resume_without_pause(game):
    assert await game.resume() is False


async def test_pause_extends_deadline(game):
    open_phase(game)

    original = game.answer_deadline

    await game.pause()
    await asyncio.sleep(0.05)
    await game.resume()

    assert game.answer_deadline > original


async def test_skip_active_phase(game):
    game.phase = PHASE_QUESTION

    task = asyncio.create_task(game._wait(10))

    try:
        await asyncio.sleep(0.02)

        assert await game.skip() is True

        await asyncio.wait_for(task, timeout=1)
    finally:
        if not task.done():
            task.cancel()
            await asyncio.gather(
                task,
                return_exceptions=True,
            )


async def test_skip_while_paused(game):
    open_phase(game)

    await game.pause()

    assert await game.skip() is True
    assert game.paused is False


# ==========================================
# ANALYTICS EDGE CASES
# ==========================================

def test_invalid_statistics_index(game):
    assert game.stats(-1) == []
    assert game.stats(999) == []


def test_fastest_without_answers(game):
    assert game.fastest(0) is None


def test_fastest_correct_player(game):
    first, _ = game.join("Alice")
    second, _ = game.join("Bob")

    game.players[first].answers[0] = {
        "choice": 1,
        "correct": True,
        "time": 0.15,
        "points": 625,
    }

    game.players[second].answers[0] = {
        "choice": 1,
        "correct": True,
        "time": 0.05,
        "points": 875,
    }

    fastest = game.fastest(0)

    assert fastest["name"] == "Bob"
    assert fastest["time"] == 0.05


def test_leaderboard_tie_break(game):
    first, _ = game.join("Alice")
    second, _ = game.join("Bob")

    for token, elapsed in [
        (first, 0.15),
        (second, 0.05),
    ]:
        player = game.players[token]
        player.score = 1000
        player.answers[0] = {
            "choice": 1,
            "correct": True,
            "time": elapsed,
            "points": 1000,
        }

    assert game.ranked()[0].name == "Bob"


def test_results_phase_rejects_answer(game, player):
    game.phase = PHASE_RESULTS
    game.q_index = 0

    assert game.submit(player.token, 1) is False


def test_infinite_deadline_behavior(game, player):
    open_phase(game)

    game.answer_deadline = float("inf")

    assert game.submit(player.token, 1) is True
    assert player.answers[0]["time"] == 0
    assert player.score == game.points_correct
