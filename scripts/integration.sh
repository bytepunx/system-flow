#!/usr/bin/env sh
# Integration tests: real git and the monorepo itself. Run after behavior tests pass.
# Arguments go to go test: flai test's integration tier passes -json.
# The gateway checks are left to the manual gateway tier, which runs
# gateway-smoke.sh only when named (flai test gateway, S-0548), so that no
# close-out or batch spends on them.
# In a worktree it first installs flaiover's dependencies when they are missing
# or stale, so that the components tests run on this tree's lockfile rather
# than on the main checkout's install (I-0178).
#
# Three runs (S-1078):
# - With no first flag, the whole suite on four cores: the validating lane runs
#   it for a story that enters validate, one story at a time, and make
#   integration does. -p 4 builds and tests four packages at a time, and
#   GOMAXPROCS=2 holds the go command, the compiler, and each test binary, with
#   the go processes the tests start, to two threads of Go code each. The two
#   multiply: at GOMAXPROCS=4 three runs used 4.2 to 4.6 cores on average, and
#   at 2 three used 3.5 to 3.7 and took about as long.
# - With --packages first, the packages given as arguments, and no other, on one
#   core (-p 1, GOMAXPROCS=1), so that several runs at once do not saturate the
#   host (S-0722): the integration-changed tier, which runs only by its suite,
#   flai test --suite integration-changed <paths>, and in no close-out
#   (ADR-0411). A close-out runs the go-test tier: the changed packages alone,
#   with -short, on two cores.
# - With --race first, the whole suite under the race detector on every core, as
#   the manual race tier (flai test race) and make flai-test do. The other two
#   run without it.
#
# Every run goes through no-git-identity.sh, with none of the host's git
# identity, as a CI runner has none, so that a test that commits in a
# repository with no identity of its own fails here, before main, and not first
# in CI (I-0558).
set -eu
. "$(dirname "$0")/env.sh"
run=whole
case "${1:-}" in
  --race) run=race; shift ;;
  --packages) run=packages; shift ;;
esac
if [ "$run" = packages ]; then
  named=""
  for arg in "$@"; do
    case "$arg" in
      -*) ;;
      *) named=1 ;;
    esac
  done
  if [ -z "$named" ]; then
    echo "integration.sh: --packages needs at least one Go package, such as ./internal/verify, relative to flai/" >&2
    exit 2
  fi
fi
if [ "$CACHE_ROOT" != "$ROOT" ]; then
  "$ROOT/scripts/flaiover-install.sh" --if-needed
fi
cd "$ROOT/flai"
case "$run" in
  race)
    # 20 minutes a package under -race: flai/internal/mcpserver's suite took 8 to 10
    # minutes before S-0548 ran it in parallel, and crossed 10 in merge queue batch
    # 20261028-231632 (S-0507, I-0225); the slowest package took 252 s on every core
    # with the host at a load of 69 (S-0722).
    echo "integration tests (go test -race, full, every core)"
    "$ROOT/scripts/no-git-identity.sh" go test -race -count=1 -timeout 20m -skip '^TestGateway' "$@" ./...
    ;;
  packages)
    # 20 minutes a package at one core: the slowest, ./cmd, took 356 s in a whole
    # run with the host at a load of 21 to 29 (S-1078), so 10 minutes would leave
    # less than twice that on a loaded host.
    echo "integration tests (go test, the packages given, one core)"
    GOMAXPROCS=1 "$ROOT/scripts/no-git-identity.sh" go test -p 1 -count=1 -timeout 20m -skip '^TestGateway' "$@"
    ;;
  whole)
    # 10 minutes a package on four cores: the slowest, ./cmd, took 209 s with the
    # host at a load of 26 to 45 (S-1078), so a host loaded nearly three times over
    # still leaves it inside, and a hung test is named soon.
    echo "integration tests (go test, full, four cores)"
    GOMAXPROCS=2 "$ROOT/scripts/no-git-identity.sh" go test -p 4 -count=1 -timeout 10m -skip '^TestGateway' "$@" ./...
    ;;
esac
