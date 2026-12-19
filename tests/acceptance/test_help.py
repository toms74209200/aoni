from pytest_bdd import scenarios

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "help.feature"))
