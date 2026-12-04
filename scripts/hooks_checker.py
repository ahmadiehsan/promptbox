#!/usr/bin/env python3
import re
import sys
from pathlib import Path

import yaml

_CONFIG_PATH = ".pre-commit-config.yaml"
_SCRIPT_PATH = "scripts/run_checks.sh"
_WORKFLOW_PATH = ".github/workflows/checks.yaml"

_BARE_RUN_STAGE = "pre-commit"
_STAGES = {
    "commit-msg",
    "manual",
    "post-checkout",
    "post-commit",
    "post-merge",
    "post-rewrite",
    "pre-commit",
    "pre-merge-commit",
    "pre-push",
    "pre-rebase",
    "prepare-commit-msg",
}
_SUCCESS = "Every hook runs in a stage the checks run."


class _InputError(Exception):
    pass


def check(project_root: Path) -> list[str]:
    try:
        config = _load_yaml(project_root, _CONFIG_PATH)
        script_text = _read_text(project_root, _SCRIPT_PATH)
        workflow = _load_yaml(project_root, _WORKFLOW_PATH)
    except _InputError as error:
        return [str(error)]

    stages_run = _stages_run(script_text)

    errors = []
    errors += _config_errors(config, stages_run)
    errors += _script_errors(script_text)
    errors += _workflow_errors(workflow)

    return errors


def _read_text(project_root: Path, relative_path: str) -> str:
    try:
        return (project_root / relative_path).read_text()
    except OSError:
        raise _InputError(
            f"`{relative_path}`: cannot be read; keep the file in the repository"
        )


def _load_yaml(project_root: Path, relative_path: str) -> dict:
    text = _read_text(project_root, relative_path)

    try:
        data = yaml.safe_load(text)
    except yaml.YAMLError:
        raise _InputError(f"`{relative_path}`: not valid YAML; fix its syntax")

    if not isinstance(data, dict):
        raise _InputError(
            f"`{relative_path}`: the document is not a mapping; fix its top level"
        )

    return data


def _code_lines(text: str) -> list[str]:
    uncommented = "\n".join(line.split("#", 1)[0] for line in text.splitlines())

    return re.sub(r"\\\s*\n", " ", uncommented).splitlines()


def _hook_stages(config: dict, hook: dict) -> list[str]:
    hook_stages = hook.get("stages")

    if hook_stages:
        return list(hook_stages)

    if "default_stages" in config:
        return list(config.get("default_stages") or [])

    return sorted(_STAGES)


def _stages_run(script_text: str) -> set[str]:
    stages = set()

    for line in _code_lines(script_text):
        if "pre-commit run" not in line:
            continue

        named_stages = re.findall(r"--hook-stage[ =](\S+)", line)

        if named_stages:
            stages.update(named_stages)
        else:
            stages.add(_BARE_RUN_STAGE)

    return stages


def _config_errors(config: dict, stages_run: set[str]) -> list[str]:
    hooks = []

    for repo in config.get("repos") or []:
        hooks += repo.get("hooks") or []

    if not hooks:
        return [
            f"`{_CONFIG_PATH}`: no hook is configured; add one under `repos` "
            f"or the checks run nothing"
        ]

    errors = []

    for hook in hooks:
        hook_id = hook.get("id", "<unnamed>")
        stages = _hook_stages(config, hook)

        if not stages:
            errors.append(
                f"`{_CONFIG_PATH}`: hook '{hook_id}' has no stage, so it never runs; "
                f"give it a stage or a `default_stages` list"
            )
            continue

        for stage in stages:
            if stage in stages_run:
                continue

            errors.append(
                f"`{_CONFIG_PATH}`: hook '{hook_id}' runs in stage '{stage}', "
                f"which `{_SCRIPT_PATH}` never runs; run that stage there or move the hook"
            )

    return errors


def _script_errors(script_text: str) -> list[str]:
    errors = []

    for line in _code_lines(script_text):
        for name in re.findall(r"--hook-stage[ =](\S+)", line):
            if name in _STAGES:
                continue

            errors.append(
                f"`{_SCRIPT_PATH}`: '--hook-stage {name}' is not a pre-commit stage"
            )

    return errors


def _workflow_runs(workflow: dict) -> list[tuple[str, str]]:
    runs = []

    for job in (workflow.get("jobs") or {}).values():
        for step in job.get("steps") or []:
            if "run" not in step:
                continue

            runs.append((step.get("name", "<unnamed>"), str(step["run"])))

    return runs


def _workflow_errors(workflow: dict) -> list[str]:
    errors = []
    runs = _workflow_runs(workflow)

    if not any(_SCRIPT_PATH in line for _, run in runs for line in _code_lines(run)):
        errors.append(
            f"`{_WORKFLOW_PATH}`: no step runs `{_SCRIPT_PATH}`; the hooks would stop running"
        )

    for name, run in runs:
        for line in _code_lines(run):
            if "pre-commit run" not in line:
                continue

            command = line[line.index("pre-commit run"):].strip()
            errors.append(
                f"`{_WORKFLOW_PATH}`: step '{name}' runs '{command}'; "
                f"the hooks belong in `{_SCRIPT_PATH}`"
            )

    return errors


def main() -> int:
    errors = check(Path(__file__).resolve().parents[1])

    for error in errors:
        print(error, file=sys.stderr)

    if errors:
        return 1

    print(_SUCCESS)

    return 0


if __name__ == "__main__":
    sys.exit(main())
