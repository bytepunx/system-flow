#!/usr/bin/env sh
# Smoke tests: end-to-end. Render the template and check it; check this repository
# and its CI pins (scripts/ci-pins.sh, S-0630), with ci-pins-test.sh, which
# checks the rules for I-0394 on a copy; check without Docker that
# agent-container.sh runs the manifest's layer image (I-0279) and that
# agent-image.sh builds with no login when the credential helper fails (I-0339);
# and check that flai-build.sh stamps a story worktree's bin/flai with the
# worktree's own commit, not the main checkout's (I-0348); and check that
# ci-pins.sh fails a release job that runs the tests with the key (I-0418); and
# check that no-git-identity.sh, which the Go test runs go through, leaves git
# none of the host's identity (I-0558); and check that test-cost.sh counts a
# package's importers and a landed story's packages (S-1117).
# In this repository a story runs this once it enters the validating lane, and no
# close-out does (ADR-0409): before the lane, the repository check is flai
# verify's check step and the markdown lint the markdown tier. Under flai verify,
# in the lane or a merge queue batch, the two run here for the whole repository:
# TestMonorepoIsClean, in the integration tier, skips there, and so does
# TestRepositoryLintsClean unless the stories change mdlint or the markdownlint
# configuration (S-0548). The gateway checks are not here:
# scripts/gateway-smoke.sh is the gateway tier, which runs only by name, flai
# test gateway, or on the host's schedule, as it spends gateway money.
#
# Under flai verify a step is skipped when the same run already passed it, as
# FLAI_VERIFY_PASSED says: space-separated words, <tier> for a tier that passed
# for the paths, <tier>:all for one that ran its whole command, and step:check
# for the close-out's check step (S-0610, ADR-0266). Unset or empty, as under
# make smoke and flai test smoke, every step runs.
#   - The template test is skipped when the template tier passed.
#   - The repository check is skipped when the close-out's check step passed and
#     the branch changes nothing under flai/. That step runs the running flai's
#     check in process, while check.sh runs the tree's flai (scripts/flai.sh),
#     which, when the branch changes flai/, may check what the running one does
#     not; check.sh is then the only check by the tree's rules under flai verify
#     (ADR-0232).
#   - The markdown lint is skipped when the markdown tier passed whole, or passed
#     for the paths and the branch changes neither a markdownlint configuration
#     file nor lint-md.sh: the markdown it did not lint is the main branch's,
#     unchanged, linted when it last changed. TestRepositoryLintsClean follows
#     the same rule.
set -eu
. "$(dirname "$0")/env.sh"
cd "$ROOT"
passed=" ${FLAI_VERIFY_PASSED:-} "

# has says whether FLAI_VERIFY_PASSED holds the word $1.
has() {
  case "$passed" in
    *" $1 "*) return 0 ;;
  esac
  return 1
}

# changes says whether the branch changes, against the main branch, a path that
# one of the case patterns it is given matches, committed or not; yes when it
# cannot tell.
changes() {
  if [ -z "${changed_read:-}" ]; then
    changed_read=1
    changed_ok=
    if main="$(git -C "$CACHE_ROOT" rev-parse --abbrev-ref HEAD 2>/dev/null)" &&
      base="$(git merge-base "$main" HEAD 2>/dev/null)" &&
      diff="$(git diff --name-only "$base")" &&
      untracked="$(git ls-files --others --exclude-standard)"; then
      changed="$diff
$untracked"
      changed_ok=1
    fi
  fi
  [ -n "$changed_ok" ] || return 0
  while IFS= read -r f; do
    for pattern in "$@"; do
      # shellcheck disable=SC2254 # each is a case pattern on purpose
      case "$f" in
        $pattern) return 0 ;;
      esac
    done
  done <<EOF
$changed
EOF
  return 1
}

if has template || has template:all; then
  echo "smoke: template render and check: skipped, the template tier passed in this run"
else
  echo "smoke: template render and check"
  "$ROOT/scripts/template-test.sh"
fi

if has step:check && ! changes 'flai/*'; then
  echo "smoke: repository check: skipped, the close-out's check step passed in this run and the branch changes nothing under flai/"
else
  echo "smoke: repository check"
  "$ROOT/scripts/check.sh"
fi

echo "smoke: CI pins: actions by commit SHA, read-only top-level permissions, exact images, one lockfile, the vulnerability scans, npm tools from lockfiles"
"$ROOT/scripts/ci-pins.sh"

# ci-pins.sh's own test: it fails a copy that drops a scan or installs an npm package as I-0394 found
echo "smoke: ci-pins.sh fails a missing vulnerability scan and an npm install outside a lockfile (I-0394)"
"$ROOT/scripts/ci-pins-test.sh"

echo "smoke: agent-container.sh runs the manifest's layer image (I-0279)"
"$ROOT/scripts/agent-container-test.sh"

echo "smoke: agent-image.sh builds with no login when the credential helper fails (I-0339)"
"$ROOT/scripts/agent-image-test.sh"

echo "smoke: agent-image-digests.sh writes the agent images' digest lists in the release format (ADR-0295)"
"$ROOT/scripts/agent-image-digests-test.sh"

echo "smoke: go build stamps a story's worktree in the agent image with the harness's safe.directory (I-0255)"
"$ROOT/scripts/agent-vcs-test.sh"

echo "smoke: flai-build.sh stamps a story worktree's bin/flai with the worktree's own commit (I-0348)"
"$ROOT/scripts/flai-build-stamp-test.sh"

echo "smoke: ci-pins.sh fails GoReleaser before hooks and a release-environment job that runs the tests or go mod (I-0418)"
"$ROOT/scripts/ci-pins-release-key-test.sh"

echo "smoke: no-git-identity.sh runs a command with none of the host's git identity (I-0558)"
"$ROOT/scripts/no-git-identity-test.sh"

echo "smoke: test-cost.sh prints each package's test time, its importers, and what each landed story selects (S-1117)"
"$ROOT/scripts/test-cost-test.sh"

if has markdown:all; then
  echo "smoke: markdown lint: skipped, the markdown tier linted every file in this run"
elif has markdown && ! changes .markdownlint-cli2.jsonc .markdownlint-cli2.yaml .markdownlint.jsonc .markdownlint.json .markdownlint.yaml .markdownlint.yml scripts/lint-md.sh; then
  echo "smoke: markdown lint: skipped, the markdown tier passed in this run and the branch changes neither the markdownlint configuration nor lint-md.sh"
else
  echo "smoke: markdown lint"
  "$ROOT/scripts/lint-md.sh"
fi

echo "smoke: installer and self-upgrade, from a release built from the tree and served on 127.0.0.1"
"$ROOT/scripts/install-test.sh"
