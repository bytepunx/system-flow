---
id: T-3888
type: task
nature: improvement
title: Move this repository's integration and smoke from queue and when to verify's when in design/workflows/board.md, with no change to what any step runs
status: cancelled
parent: S-0917
owner: alex
created: 2026-12-09T05:08:06Z
updated: 2026-12-10T20:35:58Z
transitions:
  - to: cancelled
    at: 2026-12-10T20:35:58Z
    by: agent-S-0917
stream: S-0917
tags: [flai]
touches: [design/workflows/board.md, system-flow.yaml, flai/cmd/suites_e2e_test.go, flai/cmd/testdata/e2e-suites-board.md, design/conventions/tooling.md]
after: [T-3874, T-3878, T-3880]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 1
          cache_read: 41675
          cache_write: 1671
          cost: 0.0148
---
# T-3888 Move this repository's integration and smoke from queue and when to verify's when in design/workflows/board.md, with no change to what any step runs

## Work

It waits for T-3874, T-3878, and T-3880: the readers and the mapping must read `verify.when` before this repository's file gives it, or its close-out would run what it did not run before.

Before you start it, check that the flai `flai serve` and the MCP server run on this host reads `verify.when`. The workflow file's parse is strict, and a flai that cannot run the file refuses to open the repository (ADR-0301, ADR-0307). A `design/workflows/board.md` that gives `when` would then stop every agent once the story is accepted, until a release that reads it is installed. If the installed flai is older, ask on the plan's thread before you go on: the plan proposes moving this task to a story of its own that waits for that release.

- In `design/workflows/board.md`, give the move from in-progress to review the lines `flai check` advises: `verify: {suites: all, severity: warn, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}`.
- In `system-flow.yaml`, remove `queue` and `when` from the `integration` and `smoke` tiers. Change nothing else of the tiers.
- In `design/conventions/tooling.md`, below the marker only, rewrite the project addition's clause "they keep `queue` and `when`, ADR-0323" to name `verify`'s `when` in `design/workflows/board.md` and the new ADR.
- Show in `suites_e2e_test.go`, on a copy of this repository's manifest and workflow file, that every step runs what it ran before: a story that changes `flai/x.go` runs `integration` and `smoke` at its close-out; a story that changes only `scripts/integration.sh` runs them only in the batch; the batch runs both for every story.

## Done when

- `flai check --strict` gives no `manifest.tests-retired` and no workflow finding on this repository.
- The test above passes.
- `flai test` passes on the changed paths.

## Notes
- 2026-12-10T20:35:58Z: moved to cancelled: moved to a story of its own, S-0927, after S-0917, as the operator confirmed on TH-1419 and TH-1433: the installed flai cannot read verify.when, so it cannot land here (ADR-0307 §2)
