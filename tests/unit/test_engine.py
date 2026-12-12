
import json
import time

import pytest

from game import (
    Game,
    PHASE_LOBBY,
    PHASE_QUESTION,
    PHASE_ANSWERING,
    PHASE_FINISHED,
)


pytestmark = pytest.mark.unit


def open_answer_phase(game, index=0):
    game.phase = PHASE_ANSWERING
    game.q_index = index
    game.answer_started = time.monotonic()
    game.answer_deadline = (
        game.answer_started + game.answer_time + 0.3
    )


# ==========================================
# CONFIGURATION
# ==========================================

def test_game_initialization(game):
    assert game.title == "Nexus Test Quiz"
    assert game.phase == PHASE_LOBBY
    assert game.q_index == -1
    assert len(game.questions) == 3
    assert game.players == {}


def test_game_settings(game):
    assert game.show_time == 0.1
    assert game.answer_time == 0.2
    assert game.points_correct == 1000
    assert game.speed_bonus is True
    assert game.shuffle is False
    assert game.max_players == 10


def test_question_structure(game):
    question = game.questions[0]

    assert question["text"] == "2 + 2 = ?"
    assert question["options"] == ["3", "4", "5", "6"]
    assert question["correct"] == 1


@pytest.mark.parametrize(
    "data",
    [
        [],
        {},
        {"questions": []},
        {"questions": "invalid"},
        {"questions": [{"question": "Test"}]},
        {
            "questions": [
                {
                    "question": "Test",
                    "options": ["A"],
                    "correct": 0,
                }
            ]
        },
        {
            "questions": [
                {
                    "question": "Test",
                    "options": ["A", "B"],
                    "correct": 5,
                }
            ]
        },
    ],
)
def test_invalid_quiz(tmp_path, data):
    path = tmp_path / "invalid.json"

    path.write_text(
        json.dumps(data),
        encoding="utf-8",
    )

    with pytest.raises(ValueError):
        Game(str(path))


# ==========================================
# PLAYER MANAGEMENT
# ==========================================

def test_player_join(game):
    token, error = game.join("Alice")

    assert error is None
    assert token is not None
    assert token in game.players
    assert game.players[token].name == "Alice"


def test_empty_name_rejected(game):
    token, error = game.join("   ")

    assert token is None
    assert error is not None


def test_duplicate_name_rejected(game):
    game.join("Alice")

    token, error = game.join("alice")

    assert token is None
    assert error is not None
    assert len(game.players) == 1


def test_name_normalization(game):
    token, error = game.join("  Test    Player  ")

    assert error is None
    assert game.players[token].name == "Test Player"


def test_name_length_limit(game):
    token, error = game.join("A" * 100)

    assert error is None
    assert len(game.players[token].name) == 20


def test_player_limit(game):
    game.max_players = 2

    game.join("Alice")
    game.join("Bob")

    token, error = game.join("Charlie")

    assert token is None
    assert error is not None
    assert len(game.players) == 2


def test_join_after_game_started(game):
    game.phase = PHASE_QUESTION

    token, error = game.join("Alice")

    assert token is None
    assert error is not None


# ==========================================
# SCORING
# ==========================================

@pytest.mark.parametrize(
    "fraction, expected",
    [
        (0.0, 1000),
        (0.25, 875),
        (0.5, 750),
        (0.75, 625),
        (1.0, 500),
    ],
)
def test_speed_scoring(game, fraction, expected):
    elapsed = game.answer_time * fraction

    assert game._points_for(elapsed) == expected


def test_scoring_without_speed_bonus(game):
    game.speed_bonus = False

    assert game._points_for(0) == 1000
    assert game._points_for(game.answer_time) == 1000


def test_score_never_negative(game):
    assert game._points_for(1000) == 0


# ==========================================
# ANSWER VALIDATION
# ==========================================

def test_correct_answer(game, player):
    open_answer_phase(game)

    assert game.submit(player.token, 1) is True
    assert player.score > 0
    assert player.right == 1
    assert player.answers[0]["correct"] is True


def test_wrong_answer(game, player):
    open_answer_phase(game)

    assert game.submit(player.token, 0) is True
    assert player.score == 0
    assert player.right == 0


def test_duplicate_answer_rejected(game, player):
    open_answer_phase(game)

    assert game.submit(player.token, 1) is True

    score = player.score

    assert game.submit(player.token, 1) is False
    assert player.score == score


@pytest.mark.parametrize(
    "choice",
    [-1, 4, 100, True, False, "1", 1.5, None],
)
def test_invalid_answer(game, player, choice):
    open_answer_phase(game)

    assert game.submit(player.token, choice) is False
    assert player.answers == {}


def test_unknown_player(game):
    open_answer_phase(game)

    assert game.submit("unknown-token", 1) is False


def test_answer_in_lobby(game, player):
    assert game.submit(player.token, 1) is False


def test_answer_after_deadline(game, player):
    open_answer_phase(game)
    game.answer_deadline = time.monotonic() - 1

    assert game.submit(player.token, 1) is False


def test_answer_while_paused(game, player):
    open_answer_phase(game)
    game.paused = True

    assert game.submit(player.token, 1) is False


# ==========================================
# ANALYTICS
# ==========================================

def test_answer_statistics(game):
    first, _ = game.join("Alice")
    second, _ = game.join("Bob")

    open_answer_phase(game)

    game.submit(first, 1)
    game.submit(second, 2)

    assert game.stats(0) == [0, 1, 1, 0]


def test_leaderboard_order(game):
    first, _ = game.join("Alice")
    second, _ = game.join("Bob")

    game.players[first].score = 100
    game.players[second].score = 900

    leaderboard = game.leaderboard()

    assert leaderboard[0]["name"] == "Bob"
    assert leaderboard[0]["place"] == 1
    assert leaderboard[1]["name"] == "Alice"


def test_summary_accuracy(game):
    first, _ = game.join("Alice")
    second, _ = game.join("Bob")

    open_answer_phase(game)

    game.submit(first, 1)
    game.submit(second, 0)

    summary = game.summary()

    assert summary["players"] == 2
    assert summary["accuracy"] == 50


def test_empty_summary(game):
    summary = game.summary()

    assert summary["players"] == 0
    assert summary["accuracy"] is None
    assert summary["fastest"] is None


# ==========================================
# ASYNC GAME LIFECYCLE
# ==========================================

@pytest.mark.asyncio
async def test_pause_resume(game):
    game.phase = PHASE_QUESTION
    game.question_started = time.monotonic()

    assert await game.pause() is True
    assert game.paused is True

    assert await game.resume() is True
    assert game.paused is False


@pytest.mark.asyncio
async def test_pause_in_lobby_rejected(game):
    assert await game.pause() is False


@pytest.mark.asyncio
async def test_skip_in_lobby_rejected(game):
    assert await game.skip() is False


@pytest.mark.asyncio
async def test_full_game_lifecycle(game, event_log):
    events, emit = event_log

    game.emit = emit
    game.join("Alice")

    await game.run()

    names = [event for event, _ in events]

    assert game.phase == PHASE_FINISHED

    assert names == [
        "question",
        "answering",
        "results",
        "question",
        "answering",
        "results",
        "question",
        "answering",
        "results",
        "finished",
    ]

    assert game.q_index == 2
