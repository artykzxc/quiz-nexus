
import pytest
from starlette.websockets import WebSocketDisconnect


pytestmark = pytest.mark.integration


def join_player(ws, name="Alice"):
    ws.send_json({
        "type": "join",
        "name": name,
    })

    message = ws.receive_json()

    assert message["event"] == "joined"

    return message["data"]


def test_host_initial_state(local_client):
    with local_client.websocket_connect("/ws/host") as ws:
        message = ws.receive_json()

        assert message["event"] == "lobby"
        assert message["data"]["names"] == []


def test_remote_host_denied(remote_client):
    with pytest.raises(WebSocketDisconnect) as exc:
        with remote_client.websocket_connect("/ws/host"):
            pass

    assert exc.value.code == 1008


def test_player_join(remote_client):
    with remote_client.websocket_connect("/ws/player") as ws:
        data = join_player(ws)

        assert data["name"] == "Alice"
        assert data["token"]
        assert data["title"] == "Nexus Test Quiz"


def test_empty_player_name(remote_client):
    with remote_client.websocket_connect("/ws/player") as ws:
        ws.send_json({
            "type": "join",
            "name": "   ",
        })

        message = ws.receive_json()

        assert message["event"] == "join_error"


def test_duplicate_player_name(remote_client):
    with remote_client.websocket_connect("/ws/player") as first:
        join_player(first, "Alice")

        with remote_client.websocket_connect("/ws/player") as second:
            second.send_json({
                "type": "join",
                "name": "alice",
            })

            message = second.receive_json()

            assert message["event"] == "join_error"


def test_invalid_rejoin(remote_client):
    with remote_client.websocket_connect("/ws/player") as ws:
        ws.send_json({
            "type": "rejoin",
            "token": "invalid-token",
        })

        message = ws.receive_json()

        assert message["event"] == "join_error"


def test_player_reconnect(remote_client):
    with remote_client.websocket_connect("/ws/player") as ws:
        data = join_player(ws)

    with remote_client.websocket_connect("/ws/player") as ws:
        ws.send_json({
            "type": "rejoin",
            "token": data["token"],
        })

        joined = ws.receive_json()
        state = ws.receive_json()

        assert joined["event"] == "joined"
        assert joined["data"]["token"] == data["token"]
        assert state["event"] == "lobby"


def test_answer_in_lobby(remote_client):
    with remote_client.websocket_connect("/ws/player") as ws:
        join_player(ws)

        ws.send_json({
            "type": "answer",
            "choice": 1,
        })

        message = ws.receive_json()

        assert message["event"] == "answer_ack"
        assert message["data"]["ok"] is False


def test_invalid_answer_type(remote_client):
    with remote_client.websocket_connect("/ws/player") as ws:
        join_player(ws)

        ws.send_json({
            "type": "answer",
            "choice": "1",
        })

        message = ws.receive_json()

        assert message["event"] == "answer_ack"
        assert message["data"]["ok"] is False


def test_host_receives_player_join(local_client):
    with local_client.websocket_connect("/ws/host") as host:
        host.receive_json()

        with local_client.websocket_connect("/ws/player") as player:
            join_player(player)

            message = host.receive_json()

            assert message["event"] == "lobby"
            assert "Alice" in message["data"]["names"]


def test_host_kick_player(local_client):
    with local_client.websocket_connect("/ws/host") as host:
        host.receive_json()

        with local_client.websocket_connect("/ws/player") as player:
            join_player(player)
            host.receive_json()

            host.send_json({
                "type": "kick",
                "name": "Alice",
            })

            reset = player.receive_json()
            lobby = host.receive_json()

            assert reset["event"] == "reset"
            assert lobby["event"] == "lobby"
            assert lobby["data"]["names"] == []
