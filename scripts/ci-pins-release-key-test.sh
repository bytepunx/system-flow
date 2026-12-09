#!/usr/bin/env sh
# Checks scripts/ci-pins.sh's release key rules (I-0418) against copies of this
# repository's workflows and GoReleaser configuration: the copy as it is passes,
# a copy whose .goreleaser.yaml has the before hooks I-0418 found fails on them,
# and a copy whose release job runs the Go tests or go mod tidy fails on that
# job, while a job with no environment may run them. smoke.sh runs it.
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failed=0

fail() {
  echo "ci-pins-release-key-test: $1" >&2
  failed=1
}

# fixture copies the files the release key rules read into a new root, $1.
fixture() {
  mkdir -p "$1/.github" "$1/flai"
  cp -R "$ROOT/.github/workflows" "$1/.github/workflows"
  cp "$ROOT/flai/.goreleaser.yaml" "$1/flai/.goreleaser.yaml"
}

# run_pins runs ci-pins.sh on root $1 and keeps its exit in $status and its
# findings in $1.out.
run_pins() {
  status=0
  "$ROOT/scripts/ci-pins.sh" "$1" >"$1.out" 2>/dev/null || status=$?
}

# The repository as it is.
fixture "$tmp/clean"
run_pins "$tmp/clean"
if [ "$status" -ne 0 ]; then
  fail "the repository's own workflows and GoReleaser configuration fail ci-pins.sh:"
  cat "$tmp/clean.out" >&2
fi

# I-0418's shape: GoReleaser's before hooks run go mod tidy and the tests.
fixture "$tmp/hooks"
cat >>"$tmp/hooks/flai/.goreleaser.yaml" <<'EOF'
before:
  hooks:
    - go mod tidy
    - go test ./...
EOF
run_pins "$tmp/hooks"
if [ "$status" -ne 1 ] || ! grep -q '^flai/\.goreleaser\.yaml:[0-9]*: GoReleaser before hooks' "$tmp/hooks.out"; then
  fail "a before: in flai/.goreleaser.yaml passed ci-pins.sh (exit $status)"
fi

# The release job, in the environment release, runs go mod tidy and the tests.
fixture "$tmp/env"
awk '
  { print }
  /^  goreleaser:/ { inj = 1 }
  inj && /^    steps:/ {
    print "      - run: go mod tidy"
    print "      - name: Tests"
    print "        run: |"
    print "          GOFLAGS=-count=1 go test ./... && echo done"
    inj = 0
  }
' "$ROOT/.github/workflows/release-flai.yml" >"$tmp/env/.github/workflows/release-flai.yml"
run_pins "$tmp/env"
for cmd in "go mod" "go test"; do
  if ! grep -q "^\.github/workflows/release-flai\.yml:[0-9]*: job goreleaser names the environment release and runs $cmd," "$tmp/env.out"; then
    fail "the goreleaser job's $cmd in the environment release passed ci-pins.sh (exit $status)"
  fi
done
if [ "$status" -ne 1 ]; then
  fail "ci-pins.sh exited $status, not 1, on a release job that runs the tests"
fi

# The same commands in a job with no environment pass: the verify job runs them.
if grep -q 'job verify ' "$tmp/clean.out" "$tmp/env.out"; then
  fail "ci-pins.sh flagged the verify job, which names no environment"
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "ci-pins-release-key-test: ci-pins.sh fails GoReleaser before hooks and a release job that runs the tests or go mod (I-0418)"
