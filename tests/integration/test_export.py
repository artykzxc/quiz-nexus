
import csv

import pytest


pytestmark = pytest.mark.integration


@pytest.mark.parametrize(
    "value, expected",
    [
        ("Alice", "Alice"),
        ("=1+1", "'=1+1"),
        ("+123", "'+123"),
        ("-123", "'-123"),
        ("@test", "'@test"),
        ("A\nB", "A B"),
        ("A\rB", "A B"),
        ("A\tB", "A B"),
    ],
)
def test_csv_safe(server_module, value, expected):
    assert server_module.safe(value) == expected


def test_csv_export(server_module, local_client):
    game = server_module.game

    token, _ = game.join("Alice")
    game.players[token].score = 1000

    server_module.save_csv()

    path = server_module.last_csv

    assert path.exists()
    assert path.suffix == ".csv"

    with path.open(
        encoding="utf-8-sig",
        newline="",
    ) as file:
        rows = list(csv.DictReader(file))

    assert len(rows) == 1
    assert rows[0]["name"] == "Alice"
    assert rows[0]["score"] == "1000"

    response = local_client.get("/results.csv")

    assert response.status_code == 200


def test_csv_formula_protection(server_module):
    game = server_module.game

    game.join("=1+1")

    server_module.save_csv()

    with server_module.last_csv.open(
        encoding="utf-8-sig",
        newline="",
    ) as file:
        rows = list(csv.DictReader(file))

    assert rows[0]["name"] == "'=1+1"


def test_csv_unique_files(server_module):
    server_module.save_csv()
    first = server_module.last_csv

    server_module.save_csv()
    second = server_module.last_csv

    assert first != second
    assert first.exists()
    assert second.exists()
