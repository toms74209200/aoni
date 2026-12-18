import json
import re
import subprocess

from pytest_bdd import given, parsers, scenarios, then

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "policies.feature"))

POLICY_SHAPES = {
    "": "text = 'The policy {policy}.'\n",
    " for review": "review = true\ntext = 'The policy {policy}.'\n",
    " not for review": "review = false\ntext = 'The policy {policy}.'\n",
    " with an example": "text = 'The policy {policy}.'\nexample = '''\nfmt.Println(greeting)\n'''\n",
    " for review with an example": "review = true\ntext = 'The policy {policy}.'\nexample = '''\nfmt.Println(greeting)\n'''\n",
    " that is not TOML": "text = 'unclosed\n",
    " without a text": "review = true\n",
    " whose text is empty": "text = ''\n",
    " whose text is not a string": "text = 1\n",
    " whose example is not a string": "text = 'The policy {policy}.'\nexample = 1\n",
    " whose review is a string": "review = \"true\"\ntext = 'The policy {policy}.'\n",
    " with an unknown key": "text = 'The policy {policy}.'\nfoo = 1\n",
}


@given(parsers.re(r'a policy "(?P<policy>[^"]+)"(?P<shape>' + "|".join(POLICY_SHAPES) + r")$"))
def policy(workspace, policy, shape):
    """Writes .shampoo/policies/<policy>.toml in the working tree, in the shape named."""
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(POLICY_SHAPES[shape].format(policy=policy))


@given('no directory ".shampoo/policies/"')
def no_policies_directory(workspace):
    assert not (workspace / ".shampoo" / "policies").exists()


@given('an empty directory ".shampoo/policies/"')
def empty_policies_directory(workspace):
    (workspace / ".shampoo" / "policies").mkdir(parents=True)


@then(parsers.parse('stdout has the line "{line}"'))
def stdout_has_line(result, line):
    assert line in result.stdout.splitlines(), result.stdout


@then(parsers.re(r'stdout has the lines (?P<lines>"[^"]+"(?:, "[^"]+")*(?: and "[^"]+")) in this order'))
def stdout_has_lines_in_order(result, lines):
    expected = re.findall(r'"([^"]+)"', lines)
    printed = result.stdout.splitlines()
    for line in expected:
        assert line in printed, result.stdout
    positions = [printed.index(line) for line in expected]
    assert positions == sorted(positions), result.stdout


@then(parsers.parse('stdout contains "{text}"'))
def stdout_contains(result, text):
    assert text in result.stdout, result.stdout


@then(parsers.parse('stdout contains the JSON key "{key}"'))
def stdout_contains_json_key(result, key):
    assert json.dumps(key) in result.stdout, result.stdout


@then(parsers.parse('stdout does not contain "{text}"'))
def stdout_does_not_contain(result, text):
    assert text not in result.stdout, result.stdout


@then("stderr is empty")
def stderr_is_empty(result):
    assert result.stderr == "", result.stderr


@then(parsers.re(r'stdout is JSON with the keys (?P<keys>"[^"]+"(?:, "[^"]+")*(?: and "[^"]+")) alone'))
def stdout_json_with_keys_alone(result, keys):
    assert sorted(json.loads(result.stdout)) == sorted(re.findall(r'"([^"]+)"', keys)), result.stdout


@then('stdout is JSON whose "hookSpecificOutput" is the SessionStart context of what "aoni policies" prints')
def stdout_json_session_start_context(aoni_binary, workspace, environment, result):
    printed = subprocess.run(
        [str(aoni_binary), "policies"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert printed.returncode == 0, printed.stderr
    assert json.loads(result.stdout)["hookSpecificOutput"] == {
        "hookEventName": "SessionStart",
        "additionalContext": printed.stdout,
    }, result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" is what "aoni policies" prints'))
def stdout_json_field_is_printed_text(aoni_binary, workspace, environment, result, key):
    printed = subprocess.run(
        [str(aoni_binary), "policies"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert printed.returncode == 0, printed.stderr
    assert json.loads(result.stdout)[key] == printed.stdout, result.stdout
