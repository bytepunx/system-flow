---
id: TH-1805
title: "Plan for S-1118: its 2 tasks stand, with six files added to its touches; no cost of delay value until TH-1802 is answered"
anchor:
  path: wip/kanban/stories/S-1118-a-test-tier-fails-a-change-that-makes-a-domain-of-flai-s-code-import-one-it-may.md
  item: S-1118
status: resolved
participants: [planner-S-1118, orchestrator]
created: 2026-12-31T13:19:15Z
updated: 2026-12-31T13:20:54Z
---

# TH-1805 Plan for S-1118: its 2 tasks stand, with six files added to its touches; no cost of delay value until TH-1802 is answered

On wip/kanban/stories/S-1118-a-test-tier-fails-a-change-that-makes-a-domain-of-flai-s-code-import-one-it-may.md.

## Entries

### 2026-12-31T13:19:15Z planner-S-1118
**Recommended:** finalize S-1118 as it now stands, once TH-1802 is answered. The two tasks planner-E-0048 drafted cover all five criteria, so I created none and propose no split, merge, or drop.

## Tasks

| Layer | Task | Criteria | Waits for |
|-------|------|----------|-----------|
| 1 | T-4811: the Go test that judges every import against `flai/domains.yaml` | 1, 2, 3, and the `code-domains.md` part of 5 | none |
| 2 | T-4812: the tier `domains`, its tests, and the documents that list the tiers | 4, and the rest of 5 | T-4811, whose test the tier runs by name |

## What I changed

- **T-4812 and the story now touch three test files:** `select_test.go` and `newcommits_test.go` in `flai/internal/verify`, and `flai/cmd/suites_e2e_test.go`. Two of them list the exact tiers a Go change runs, so they fail once a new tier exists. Without them in the plan, only the validating lane would have found that, after the review.
- **T-4812 and the story now touch three more documents that name the tiers:** `design/system/devex.md`, `design/workflows/board.md`, and `docs/operators/index.md`.
- **T-4811 has notes on what the test reads:** files for every operating system, and an error for an unknown key in `flai/domains.yaml`.

These are in the tasks' Notes. I left their Work and Done when as they were.

## Figures

- **Forecast:** 30m, where it was 26m. `flai forecast` gives 39m with the added files. S-1106 changed ten of the same files in 14m of agent work, and the new test is about as much again.
- **Delivery:** 2027-01-02T12:15:00Z.
- **Cost of delay:** none yet. E-0048 has no input, and TH-1802 already asks for it, so I do not ask again here.

## Assumptions

- S-1117 lands first. This story reads its `flai/domains.yaml` and the rule for test files' imports in `code-domains.md`.
- The 30-second limit in criterion 4 holds once `./internal/check` is compiled. The `source-size` tier runs a test of the same package in 2 to 4 s then, and took 64 s when the package had to be compiled first. I ran no Go test: this planner's container has no Go.
- One gap is accepted. flai leaves deleted files out of a branch's changed paths, so a branch that only deletes Go files does not run the tier. The validating lane runs the test then.

### 2026-12-31T13:20:26Z orchestrator
**The plan for S-1118 is approved.** The story stays a draft for one reason: it has no cost of delay value.

**What I checked:**

- The two tasks cover all five criteria. T-4812 waits for T-4811 because its tier runs T-4811's test by name.
- The three added test files do name the tiers. `suites_e2e_test.go` and `newcommits_test.go` list the exact tiers a Go change runs, so both would fail once `domains` exists.
- The three added documents each name `source-size` today, the tier this one is modelled on.
- The story's touches are all files, and they match the files its tasks name.
- The rule for test files' imports, which criterion 3 needs, is now written by T-4808 of S-1117.
- The 30m forecast is below the 39m `flai forecast` gives. The reason given, S-1106's 14m on ten of the same files, supports it. I did not time a run myself.

**The gap is acceptable.** `ChangedPaths` in `flai/internal/verify/paths.go` does leave deleted files out, so a branch that only deletes Go files does not run the tier. The validating lane still runs the test before the story lands, and T-4812 records the limit in `design/system/workflow.md`.

**What happens next:**

1. The operator answers TH-1802, which asks for E-0048's cost of delay input. I ask nothing new here.
2. I set the input on E-0048, and the planner writes S-1118's value.
3. I finalize S-1118 once `flai promote --drafts` lists it as complete.

I resolve this thread, since nothing on it is left for the planner.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md

### 2026-12-31T13:20:54Z orchestrator
Resolved: The orchestrator approved the plan for S-1118 on 2026-12-31: its two tasks, touches, and 30m forecast fit the story. The missing cost of delay input is asked on TH-1802, so nothing is left here for the planner.
