---
id: D-0681
title: A change to the lanes, transitions, runs, or verify that board.get answers updates flaiover/src/lib/lanes.fixture.ts in the same story, since flaiover's writes.test.ts compares the built flai's board with its baselineFlow
kind: decision
sources: [S-0814]
topics: [flaiover, dashboard, flai, testing]
paths: [flaiover/src/lib/lanes.fixture.ts, flaiover/src/lib/lanes.ts, flaiover/src/lib/server/writes.test.ts, flai/internal/workitem/boardview.go, flai/internal/hostapi/hostapi.go]
date: 2026-11-28
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0681 A change to the lanes, transitions, runs, or verify that board.get answers updates flaiover/src/lib/lanes.fixture.ts in the same story, since flaiover's writes.test.ts compares the built flai's board with its baselineFlow

S-0814 (T-3476) added the suites, a state's runs, and the verify of each move to what `board.get` answers. Its narrative's Decisions (`wip/archive/agents/S-0814.md`) record what else that change needed:

> T-3476 also changed flaiover/src/lib/lanes.ts (the Suites, Runs, Verify, and VerifyAt types) and lanes.fixture.ts (review's runs, and the verify on the move to review and on the acceptance). The flaiover-flai tier compares the baseline fixture with what the built flai answers, so it failed without them.

The test that does so is `flaiover/src/lib/server/writes.test.ts`, which runs `flai hostapi` from the tree and asserts that the board's `{ lanes, transitions }` equal `baselineFlow` from `flaiover/src/lib/lanes.fixture.ts` (S-0753). The fixture's other flows, `testingFlow`, `addedStateFlow`, and `renamedFlow`, are not compared with flai; S-0814 made them follow what `workflow.VerifyOf` and `StateRuns` give for them.

So a story that changes the shape or the baseline values of the board's lanes or transitions, in `flai/internal/workitem/boardview.go` or the host API, updates `lanes.ts` and `lanes.fixture.ts` with it. The `flaiover-flai` tier is selected only by `flai/internal/hostapi` and `flai/cmd/hostapi.go` (D-0521), so a change to `boardview.go` alone does not select it by its paths: run the tier by name, `flai test flaiover-flai`, before the close-out.

Sources: S-0814 (`wip/archive/agents/S-0814.md`, Decisions).
