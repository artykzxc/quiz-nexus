
import importlib.util
import shutil
import uuid
from pathlib import Path

import pytest
from fastapi.testclient import TestClient


ROOT = Path(__file__).resolve().parents[2]


@pytest.fixture
def server_module(tmp_path, monkeypatch):
    sandbox = tmp_path / "quiz_server"
    sandbox.mkdir()

    shutil.copy2(
        ROOT / "server.py",
        sandbox / "server.py",
    )

    shutil.copy2(
        ROOT / "tests/fixtures/sample_quiz.json",
        sandbox / "questions.json",
    )

    shutil.copytree(
        ROOT / "static",
        sandbox / "static",
    )

    monkeypatch.setenv(
        "PUBLIC_URL",
        "http://quiz.test:8000",
    )

    module_name = f"quiz_test_{uuid.uuid4().hex}"

    spec = importlib.util.spec_from_file_location(
        module_name,
        sandbox / "server.py",
    )

    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)

    return module


@pytest.fixture
def local_client(server_module):
    with TestClient(
        server_module.app,
        client=("127.0.0.1", 50000),
    ) as client:
        yield client


@pytest.fixture
def remote_client(server_module):
    with TestClient(
        server_module.app,
        client=("192.168.1.100", 50001),
    ) as client:
        yield client
