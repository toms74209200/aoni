import subprocess
from pathlib import Path

import pytest

REPO_ROOT = Path(__file__).resolve().parents[2]

_AONI_BIN_OPTION = "--aoni-bin"


def pytest_addoption(parser: pytest.Parser) -> None:
    parser.addoption(_AONI_BIN_OPTION, action="store", default=None)


def pytest_bdd_apply_tag(tag, function):
    return True if tag.startswith("sha:") else None


@pytest.fixture(scope="session")
def aoni_binary(request, tmp_path_factory):
    bin_option = request.config.getoption(_AONI_BIN_OPTION)
    if bin_option:
        bin_path = Path(bin_option).resolve()
        assert bin_path.is_file(), f"binary not found: {bin_path}"
        return bin_path
    bin_path = tmp_path_factory.mktemp("bin") / "aoni"
    subprocess.run(["go", "build", "-o", str(bin_path), "."], cwd=REPO_ROOT, check=True)
    return bin_path


@pytest.fixture
def workspace(tmp_path):
    workspace_dir = tmp_path / "workspace"
    workspace_dir.mkdir()
    return workspace_dir
