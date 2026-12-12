
import pytest


pytestmark = pytest.mark.integration


def test_player_page(local_client):
    response = local_client.get("/")

    assert response.status_code == 200
    assert "text/html" in response.headers["content-type"]


def test_remote_player_page(remote_client):
    assert remote_client.get("/").status_code == 200


def test_local_host_page(local_client):
    response = local_client.get("/host")

    assert response.status_code == 200
    assert "text/html" in response.headers["content-type"]


def test_remote_host_page_denied(remote_client):
    response = remote_client.get("/host")

    assert response.status_code == 403


def test_remote_static_host_denied(remote_client):
    response = remote_client.get("/static/host.html")

    assert response.status_code == 403


def test_proxy_host_denied(local_client):
    response = local_client.get(
        "/host",
        headers={"X-Forwarded-For": "192.168.1.100"},
    )

    assert response.status_code == 403


def test_qr_code(local_client):
    response = local_client.get("/qr.svg")

    assert response.status_code == 200
    assert "image/svg+xml" in response.headers["content-type"]
    assert b"<svg" in response.content


def test_missing_results(local_client):
    assert local_client.get("/results.csv").status_code == 404


def test_remote_results_denied(remote_client):
    assert remote_client.get("/results.csv").status_code == 403


@pytest.mark.parametrize(
    "path",
    [
        "/static/host.js",
        "/static/player.js",
        "/static/player.css",
        "/static/theme.css",
    ],
)
def test_static_resources(local_client, path):
    assert local_client.get(path).status_code == 200


def test_unknown_route(local_client):
    assert local_client.get("/unknown").status_code == 404
