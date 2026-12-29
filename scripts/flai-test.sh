#!/usr/bin/env sh
# Lint plus all three test tiers in order of cost. Needs ShellCheck and
# golangci-lint v2 (scripts/install-tools.sh).
# The full Go run in integration.sh holds every short test, so test.sh's short
# Go run is left out here and only its vitest half, flaiover-unit.sh, is kept.
# integration.sh runs with --race, the race tier's run, on every core: this is
# where the race detector runs, since no close-out runs it (S-0722). Its go
# test runs through no-git-identity.sh, with none of the host's git identity,
# as a CI runner has none (I-0558).
# Keep in step with the tiers under tests in system-flow.yaml, which flai test
# runs for the paths a change touches: shellcheck, gofmt, vet, golangci-lint,
# vitest, race, and smoke here; go-test, integration.sh's Go run on the
# changed packages, is held by race, as integration is, and markdown is
# lint-md.sh's.
set -eu
. "$(dirname "$0")/env.sh"
"$ROOT/scripts/shellcheck.sh"
cd "$ROOT/flai"
echo "gofmt"; test -z "$(gofmt -l .)" || { gofmt -l .; echo "gofmt: files need formatting"; exit 1; }
echo "go vet"; go vet ./...
lint="$(command -v golangci-lint || true)"
[ -n "$lint" ] || { echo "golangci-lint: not found; run scripts/install-tools.sh (make install-tools) in the main checkout"; exit 1; }
version="$("$lint" version 2>&1 | sed -n 's/.*has version v\{0,1\}\([0-9][0-9.]*\).*/\1/p' | head -1)"
echo "golangci-lint $version ($lint)"
case "$version" in
  2.*) ;;
  *) echo "golangci-lint: $lint is version ${version:-unknown}; flai/.golangci.yaml needs v2: run scripts/install-tools.sh (make install-tools) in the main checkout"; exit 1 ;;
esac
"$lint" run ./...
"$ROOT/scripts/flaiover-unit.sh"
"$ROOT/scripts/integration.sh" --race
"$ROOT/scripts/smoke.sh"
