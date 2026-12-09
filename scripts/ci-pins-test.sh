#!/usr/bin/env sh
# Tests ci-pins.sh's rules for I-0394, as S-0905 fixed it: CI ran no
# vulnerability scan, and install-tools.sh installed pnpm and markdownlint-cli2
# with npm install, and lint-md.sh ran markdownlint-cli2 with npx, from no
# lockfile. ci-pins.sh must pass this repository, and fail a copy of it whose
# workflows run no govulncheck, no pnpm audit, or no npm audit, or whose
# install-tools.sh or lint-md.sh installs a package as I-0394 found them, naming
# the file and the line.
# The copy holds the files git tracks that ci-pins.sh reads, the workflows, the
# scripts, the Dockerfiles, the compose file, and the lockfiles, in a temporary
# folder outside git, where ci-pins.sh takes a lockfile on disk as tracked.
# Each case prints PASS or FAIL; the script exits 1 when any fails.
set -eu
. "$(dirname "$0")/env.sh"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
base="$tmp/base"
tree="$tmp/tree"
failed=0

pass() { echo "ci-pins-test: PASS: $1"; }
fail() {
  echo "ci-pins-test: FAIL: $1"
  failed=1
}

# The copy of the repository every case starts from.
git -C "$ROOT" ls-files -- .github/workflows scripts flaiover/Dockerfile flaiover/compose.yaml \
  'flai/images/*/Dockerfile' flaiover/pnpm-lock.yaml flaiover/package-lock.json flaiover/yarn.lock \
  package-lock.json >"$tmp/files"
while IFS= read -r f; do
  mkdir -p "$base/$(dirname "$f")"
  cp "$ROOT/$f" "$base/$f"
done <"$tmp/files"

# fresh starts the case's tree as a copy of the base.
fresh() {
  rm -rf "$tree"
  cp -R "$base" "$tree"
}

# run runs ci-pins.sh on the root $1, its output in $tmp/out and its exit
# status in status.
run() {
  status=0
  "$ROOT/scripts/ci-pins.sh" "$1" >"$tmp/out" 2>&1 || status=$?
}

# expect_fail checks that ci-pins.sh fails the case's tree with output holding
# every fixed string given after the case's name $1.
expect_fail() {
  name="$1"
  shift
  run "$tree"
  if [ "$status" -ne 1 ]; then
    fail "$name: ci-pins.sh exited $status, want 1"
    sed 's/^/  /' "$tmp/out"
    return
  fi
  for want in "$@"; do
    if ! grep -qF -- "$want" "$tmp/out"; then
      fail "$name: the output does not name $want"
      sed 's/^/  /' "$tmp/out"
      return
    fi
  done
  pass "$name"
}

# The repository passes, so the echo lines that name npm install
# --package-lock-only and agent-image.sh's CHECK_TOOLS list, which names npx,
# are not taken for commands.
run "$ROOT"
if [ "$status" -eq 0 ]; then
  pass "this repository passes"
else
  fail "this repository fails, exit $status"
  sed 's/^/  /' "$tmp/out"
fi
run "$base"
if [ "$status" -eq 0 ]; then
  pass "the copy of this repository passes"
else
  fail "the copy of this repository fails, exit $status, so the cases below prove nothing"
  sed 's/^/  /' "$tmp/out"
fi

fresh
rm "$tree/.github/workflows/vulnerability-scan.yml"
expect_fail "no vulnerability-scan workflow" \
  ".github/workflows:1: no workflow runs govulncheck" \
  ".github/workflows:1: no workflow runs pnpm audit" \
  ".github/workflows:1: no workflow runs npm audit" \
  ".github/workflows/vulnerability-scan.yml"

fresh
sed 's/run: pnpm audit --audit-level=high/run: pnpm --version/' "$base/.github/workflows/vulnerability-scan.yml" \
  >"$tree/.github/workflows/vulnerability-scan.yml"
expect_fail "a workflow that drops pnpm audit" ".github/workflows:1: no workflow runs pnpm audit"
if grep -qE 'govulncheck|runs npm audit' "$tmp/out"; then
  fail "a workflow that drops pnpm audit: a scan it still runs is reported missing"
  sed 's/^/  /' "$tmp/out"
fi

fresh
sed 's/run: npm audit --audit-level=high/run: npm --version/' "$base/.github/workflows/vulnerability-scan.yml" \
  >"$tree/.github/workflows/vulnerability-scan.yml"
expect_fail "a workflow that drops npm audit" ".github/workflows:1: no workflow runs npm audit"
if grep -qE 'govulncheck|runs pnpm audit' "$tmp/out"; then
  fail "a workflow that drops npm audit: a scan it still runs is reported missing"
  sed 's/^/  /' "$tmp/out"
fi

# The line I-0394 cites from install-tools.sh, the only finding there: its
# echo of npm install --package-lock-only is not one.
fresh
# shellcheck disable=SC2016 # the line is written to the script as I-0394 cites it, unexpanded
printf '%s\n' 'npm install --prefix "$CACHE_ROOT/.flai-cache/pnpm" --no-audit --no-fund --loglevel=error "pnpm@$PNPM_VERSION"' \
  >>"$tree/scripts/install-tools.sh"
line="$(wc -l <"$tree/scripts/install-tools.sh" | tr -d ' ')"
expect_fail "install-tools.sh installs pnpm with npm install" "scripts/install-tools.sh:$line: npm install installs a package from no lockfile"
if [ "$(grep -c '^scripts/install-tools.sh:' "$tmp/out")" -ne 1 ]; then
  fail "install-tools.sh installs pnpm with npm install: it reports a line of install-tools.sh other than the one, or none"
  sed 's/^/  /' "$tmp/out"
fi

fresh
# shellcheck disable=SC2016 # the line is written to the script as it ran, unexpanded
printf '%s\n' 'npx --yes "markdownlint-cli2@$MDLINT_VERSION" "$@"' >>"$tree/scripts/lint-md.sh"
line="$(wc -l <"$tree/scripts/lint-md.sh" | tr -d ' ')"
expect_fail "lint-md.sh runs markdownlint-cli2 with npx" "scripts/lint-md.sh:$line: npx runs a package from no lockfile"

if [ "$failed" -ne 0 ]; then
  echo "ci-pins-test: failed"
  exit 1
fi
echo "ci-pins-test: every case passed"
