#!/usr/bin/env sh
# Behavior tests: fast, no external dependencies. Run on every iteration.
# Keep in step with the tiers under tests in system-flow.yaml, which flai test
# runs for the paths a change touches: go-test and vitest here.
set -eu
. "$(dirname "$0")/env.sh"
cd "$ROOT/flai"
# One core and no race detector (S-0722), and none of the host's git identity, as
# the close-out's go-test tier and a CI runner (I-0558). That tier runs the
# changed packages alone, on two cores (ADR-0411).
echo "behavior tests (go test -short, one core)"
GOMAXPROCS=1 "$ROOT/scripts/no-git-identity.sh" go test -p 1 -short -count=1 ./...
"$ROOT/scripts/flaiover-unit.sh"
