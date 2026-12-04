import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from hooks_checker import check

_CONFIG = """default_stages: [ pre-commit ]
repos:
  - repo: local
    hooks:
      - id: check-yaml
"""

_SCRIPT = """#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

uvx pre-commit run --all-files
uvx pre-commit run --hook-stage manual --all-files
"""

_WORKFLOW = """jobs:
  checks:
    steps:
      - name: Run the checks
        run: scripts/run_checks.sh
"""


def _build_project(tmp_path, config=_CONFIG, script=_SCRIPT, workflow=_WORKFLOW):
    (tmp_path / ".pre-commit-config.yaml").write_text(config)
    (tmp_path / "scripts").mkdir()
    (tmp_path / "scripts" / "run_checks.sh").write_text(script)
    (tmp_path / ".github" / "workflows").mkdir(parents=True)
    (tmp_path / ".github" / "workflows" / "checks.yaml").write_text(workflow)
    return tmp_path


def test_a_clean_project_reports_nothing(tmp_path):
    project = _build_project(tmp_path)

    assert check(project) == []


def test_a_hook_without_default_stages_runs_in_every_stage(tmp_path):
    config = """repos:
  - repo: local
    hooks:
      - id: check-yaml
"""
    project = _build_project(tmp_path, config=config)

    errors = check(project)

    assert any(".pre-commit-config.yaml" in error for error in errors)
    assert any("'pre-push'" in error for error in errors)


def test_a_hook_inherits_the_default_stages_when_it_names_none(tmp_path):
    config = """default_stages: [ manual ]
repos:
  - repo: local
    hooks:
      - id: hive
"""
    script = """#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

uvx pre-commit run --all-files
"""
    project = _build_project(tmp_path, config=config, script=script)

    errors = check(project)

    assert len(errors) == 1
    assert ".pre-commit-config.yaml" in errors[0]
    assert "'hive'" in errors[0]
    assert "'manual'" in errors[0]
    assert "scripts/run_checks.sh" in errors[0]


def test_default_stages_outside_the_script_are_reported(tmp_path):
    config = """default_stages: [ pre-push ]
repos:
  - repo: local
    hooks:
      - id: hive
"""
    project = _build_project(tmp_path, config=config)

    errors = check(project)

    assert len(errors) == 1
    assert "'hive'" in errors[0]
    assert "'pre-push'" in errors[0]


def test_a_hook_own_stages_override_the_default_stages(tmp_path):
    config = """default_stages: [ pre-push ]
repos:
  - repo: local
    hooks:
      - id: hive
        stages: [ manual ]
"""
    project = _build_project(tmp_path, config=config)

    assert check(project) == []


def test_an_unknown_hook_stage_is_reported(tmp_path):
    script = _SCRIPT.replace("--hook-stage manual", "--hook-stage precommit")
    project = _build_project(tmp_path, script=script)

    errors = check(project)

    assert len(errors) == 1
    assert "scripts/run_checks.sh" in errors[0]
    assert "precommit" in errors[0]
    assert "not a pre-commit stage" in errors[0]


def test_an_empty_default_stages_leaves_every_hook_dead(tmp_path):
    config = """default_stages: []
repos:
  - repo: local
    hooks:
      - id: hive
"""
    project = _build_project(tmp_path, config=config)

    errors = check(project)

    assert len(errors) == 1
    assert ".pre-commit-config.yaml" in errors[0]
    assert "'hive'" in errors[0]
    assert "never runs" in errors[0]
    assert "default_stages" in errors[0]


def test_a_config_without_hooks_is_reported(tmp_path):
    project = _build_project(tmp_path, config="repos: []\n")

    errors = check(project)

    assert len(errors) == 1
    assert ".pre-commit-config.yaml" in errors[0]
    assert "no hook" in errors[0]
    assert "repos" in errors[0]


def test_a_commented_out_manual_line_does_not_run_the_stage(tmp_path):
    config = """default_stages: [ manual ]
repos:
  - repo: local
    hooks:
      - id: hive
"""
    script = """#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

uvx pre-commit run --all-files
# uvx pre-commit run --hook-stage manual --all-files
"""
    project = _build_project(tmp_path, config=config, script=script)

    errors = check(project)

    assert len(errors) == 1
    assert "'hive'" in errors[0]
    assert "'manual'" in errors[0]


def test_a_workflow_without_the_script_is_reported(tmp_path):
    workflow = """jobs:
  checks:
    steps:
      - name: Run the tests
        run: go test ./...
"""
    project = _build_project(tmp_path, workflow=workflow)

    errors = check(project)

    assert len(errors) == 1
    assert ".github/workflows/checks.yaml" in errors[0]
    assert "scripts/run_checks.sh" in errors[0]


def test_a_wrapped_hook_stage_line_counts_as_that_stage(tmp_path):
    config = """default_stages: [ manual ]
repos:
  - repo: local
    hooks:
      - id: hive
"""
    script = """#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

uvx pre-commit run --all-files
uvx pre-commit run \\
    --hook-stage manual --all-files
"""
    project = _build_project(tmp_path, config=config, script=script)

    assert check(project) == []


def test_a_commented_out_script_line_does_not_count(tmp_path):
    workflow = """jobs:
  checks:
    steps:
      - name: Run the checks
        run: |
          # scripts/run_checks.sh
"""
    project = _build_project(tmp_path, workflow=workflow)

    errors = check(project)

    assert len(errors) == 1
    assert ".github/workflows/checks.yaml" in errors[0]
    assert "scripts/run_checks.sh" in errors[0]


def test_a_workflow_that_names_a_hook_is_reported(tmp_path):
    workflow = """jobs:
  checks:
    steps:
      - name: Run the checks
        run: scripts/run_checks.sh
      - name: Run gitleaks
        run: uvx pre-commit run gitleaks --all-files
"""
    project = _build_project(tmp_path, workflow=workflow)

    errors = check(project)

    assert len(errors) == 1
    assert ".github/workflows/checks.yaml" in errors[0]
    assert "'Run gitleaks'" in errors[0]
    assert "'pre-commit run gitleaks --all-files'" in errors[0]


def test_a_workflow_that_is_not_a_mapping_is_reported(tmp_path):
    project = _build_project(tmp_path, workflow="- one\n- two\n")

    errors = check(project)

    assert len(errors) == 1
    assert ".github/workflows/checks.yaml" in errors[0]
    assert "mapping" in errors[0]


def test_a_missing_run_checks_script_is_reported(tmp_path):
    project = _build_project(tmp_path)

    (project / "scripts" / "run_checks.sh").unlink()

    errors = check(project)

    assert len(errors) == 1
    assert "scripts/run_checks.sh" in errors[0]
    assert "cannot be read" in errors[0]
