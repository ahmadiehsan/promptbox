# Release Guide

Rules for publishing a version. `.github/workflows/release.yaml` builds and publishes, and calls the checks in `.github/workflows/checks.yaml`; the only manual step is pushing a tag.

## A pushed tag is a release

- Push a tag such as `v2.4.5`: the tag is the version with a leading `v`. That push starts the workflow, which builds both architectures, writes the notes, and publishes the release.
- Choose the version when you tag: `v1.4.2` for a patch, `v1.5.0` for a minor, `v2.0.0` for a major.
- Nothing else publishes. A push to a branch starts no release, and neither the workflow nor a script creates a tag.
- `scripts/print_version.sh` receives the tag that started the run and fails unless that tag names the checked-out commit.
- Write each commit subject as the line a user should read; the notes are the subjects of the commits since the previous tag, newest first.

## The checks

- The checks run on every push to `main` and on every push to a pull request. `.github/workflows/checks.yaml` holds them and those two triggers; the release workflow calls the same file, so the checks are defined once, wherever they run.
- A newer push on the same branch cancels the run still going, so only the newest commit is checked.
- The `checks` job runs the hooks `.pre-commit-config.yaml` declares, through `scripts/run_checks.sh`. The workflow names none of them, so a new hook joins the list and runs with no workflow change.
- `scripts/run_checks.sh` runs the default stage and then the manual stage, where the slow checks sit. `golangci-lint` alone lints only the diff against `HEAD`, which is empty in a fresh checkout.
- `scripts/fail_on_rewrite.sh` fails the job when a hook leaves a file changed, and names the command that takes the change into the tree.

## The build

- The `build` job runs after the checks and builds natively on both architectures: `ubuntu-24.04` for x86_64 and `ubuntu-24.04-arm` for arm64. No cross toolchain is involved.
- `scripts/install_build_deps.sh` installs the CGO dependencies.
- `scripts/build_release.sh` writes `promptbox_<version>_Linux_<arch>.tar.gz` into `dist/`, holding the binary and the README. `<version>` is the tag without its `v`, so `v2.4.5` gives `promptbox_2.4.5_Linux_x86_64.tar.gz`.

## The release

- The `release` job waits for both builds, then `scripts/publish_release.sh` writes the checksums, builds the notes with `scripts/print_release_notes.sh`, and publishes the release.
- Assets: `promptbox_<version>_Linux_x86_64.tar.gz`, `promptbox_<version>_Linux_arm64.tar.gz`, and `promptbox_<version>_checksums.txt`.
- A re-run of the workflow on a tag replaces that release's assets.
- A tag whose commit fails the checks publishes nothing. Fix it by deleting the tag, fixing the commit on `main`, and tagging the fixed commit with the same version: nothing was published, so nothing is rewritten.

## Boundaries

- Tags and releases belong to the repository the workflow runs in. The mirror copies refs only, and a tag pushed by a person reaches it like any other ref.
- The arm64 job needs GitHub's hosted `ubuntu-24.04-arm` runner; it is not self-hosted.
