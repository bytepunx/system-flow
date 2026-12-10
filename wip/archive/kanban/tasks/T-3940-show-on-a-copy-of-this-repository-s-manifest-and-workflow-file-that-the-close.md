---
id: T-3940
type: task
nature: improvement
title: Show on a copy of this repository's manifest and workflow file that the close-out and the merge queue's batch run what they ran before
status: done
parent: S-0927
owner: alex
created: 2026-12-10T20:37:49Z
updated: 2026-12-10T21:55:37Z
transitions:
  - to: ready
    at: 2026-12-10T21:55:34Z
    by: agent-S-0927
  - to: in-progress
    at: 2026-12-10T21:55:34Z
    by: agent-S-0927
  - to: done
    at: 2026-12-10T21:55:37Z
    by: agent-S-0927
stream: S-0927
tags: [flai]
touches: [flai/cmd/suites_e2e_test.go]
after: [T-3938]
usage:
  source: log
  seconds: 3
  estimated: true
  priced_by: harness
  models: []
---
# T-3940 Show on a copy of this repository's manifest and workflow file that the close-out and the merge queue's batch run what they ran before

## Work

It waits for T-3938: the test runs on a copy of the manifest and the workflow file that T-3938 writes.

- In `flai/cmd/suites_e2e_test.go`, add a test that copies this repository's `system-flow.yaml` and `design/workflows/board.md` into a test project. Update `flai/cmd/testdata/e2e-suites-board.md` only where the test needs the board as this repository now gives it.
- Show three cases:
  - a story that changes `flai/x.go` runs `integration` and `smoke` at its close-out;
  - a story that changes only `scripts/integration.sh` leaves them to the merge queue's batch;
  - the batch runs both for every story.
- Reuse the file's helpers, such as `suitesE2ERan` and `suitesE2EStepNames`, rather than writing new ones.

## Done when

- The test passes, and fails when `verify.when` is taken out of the copied workflow file.
- `flai test` passes on `flai/cmd/suites_e2e_test.go` and `flai/cmd/testdata/e2e-suites-board.md`.

## Notes
