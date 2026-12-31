---
id: T-4825
type: task
nature: improvement
title: scripts/go-test-domains.sh picks the packages and the kinds of test to run from the domains, the kept times, and a limit
status: backlog
parent: S-1123
owner: agent
created: 2026-12-31T13:02:57Z
updated: 2026-12-31T13:02:57Z
transitions: []
stream: S-1123
tags: [cli]
touches: [scripts/go-test-domains.sh, scripts/go-test-domains-test.sh, scripts/smoke.sh, scripts/README.md, flai/domains.yaml, flai/internal/check/domains_test.go]
---
# T-4825 scripts/go-test-domains.sh picks the packages and the kinds of test to run from the domains, the kept times, and a limit

## Work

Criteria 1 to 4. It waits for nothing.

Write `scripts/go-test-domains.sh`, which takes the changed packages as `{packages}` gives them. It adds the other packages of their domains and the domains that may import them, from `flai/domains.yaml`, and works out the time of the selection from the kept times. Over the limit it leaves out first the real-git tests, by running with `-short`, and then dependents, longest first. It never leaves out a changed package. It prints on stderr what it runs and what it leaves out, and runs `go test -json` through `no-git-identity.sh` with the bounds `go-test` has today. The limit is one variable at the top of the script.

Keep the times in a block of `flai/domains.yaml` or in a file beside it, whichever `scripts/test-cost.sh` can write without touching the domains. Make `domains_test.go` accept it.

`--dry-run` prints the selection and runs nothing, for the replay.

## Done when

- The script's test runs on a scratch module with a scratch domains file. It covers a change to a leaf domain, to the base every domain imports, and to an entry point, a selection under the limit, one over it at each step, and changed packages that are over it alone.
- It also covers a package with no kept time, a package in no domain, a domains file that is missing or does not parse, a package whose tests fail, and no package given.
- `flai test` reads the tier's output as it read `go-test`'s: a failing test is named as a finding.
- `scripts/shellcheck.sh` passes on both scripts.

## Notes
