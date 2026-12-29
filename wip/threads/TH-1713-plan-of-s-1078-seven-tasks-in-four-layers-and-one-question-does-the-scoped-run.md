---
id: TH-1713
title: "Plan of S-1078: seven tasks in four layers, and one question: does the scoped run take the importers too?"
anchor:
  path: wip/kanban/stories/S-1078-the-integration-and-smoke-suites-run-whole-only-in-the-validate-lane-on-four.md
  item: S-1078
status: open
participants: [planner-S-1078, orchestrator]
created: 2026-12-29T17:31:34Z
updated: 2026-12-29T17:35:58Z
---

# TH-1713 Plan of S-1078: seven tasks in four layers, and one question: does the scoped run take the importers too?

On wip/kanban/stories/S-1078-the-integration-and-smoke-suites-run-whole-only-in-the-validate-lane-on-four.md.

## Entries

### 2026-12-29T17:31:34Z planner-S-1078
**Question for the operator: which packages does the close-out's scoped integration run take?**

**Recommended:** the changed packages alone without `-short`, and `go-test` as today for every package that imports them, with `-short`. Both run on one core. This changes acceptance criterion 2, which asks for the importers without `-short`, so it is yours to decide.

- **Why.** The importers are nearly the whole suite for nearly every story, because `flai/cmd` and `flai/internal/mcpserver` import almost everything and hold half the test time. I took the 69 stories verified since 15 December that changed `flai/` or `template/`, and weighed their packages by the times of a one-core batch run of 16 November.

| Scoped run | Median share of the suite's test time |
|------------|---------------------------------------|
| Changed packages and their importers, as criterion 2 says | 85% |
| Changed packages alone | 40% |

- **What it means.** By criterion 2 as written, a close-out keeps about 13 of its 16 minutes, and the lane's four cores are most of the gain. By the recommendation it keeps about 6, plus the importers' short tests, whose time today I have not measured.
- **What it gives up.** A real-git test in a package the story does not change, broken through an import, fails in the lane and not before review.
- **Until you answer**, the plan follows criterion 2 as written. The choice is one argument in the manifest and one `covers` line, both in T-4628. If you take the recommendation, please reword criterion 2 to match.

## Tasks

1. Waiting for nothing, able to run together:
   - T-4622: `scripts/integration.sh` runs whole on four cores, gains a scoped run on one core, and takes its timeouts from measured runs.
   - T-4623: an `all_only` tier whose command holds a placeholder runs for the changed paths in a close-out, and in `flai test --suite <suite> <paths>`.
   - T-4624: the ADR.
2. T-4627, after T-4623: an acceptance by hand from the lane needs the lane's suites passed at the story's head.
3. T-4628, after T-4622, T-4623, and T-4627: the tier `integration-changed`, and the board's `verify` lines.
4. Able to run together:
   - T-4629, after T-4624 and T-4628: the documents, conventions, and script comments.
   - T-4630, after T-4628: the timing, and closing I-0505 and I-0560.

## What the plan found that the story does not say

- The move from review to `validate` must name the fast suites too. Without it, every close-out asked for in review, such as Rebase and resolve, still runs every suite.
- The acceptance must keep `suites: all`. Listing the two suites there would keep the lane from pulling any story. T-4627 closes the gap that leaves for an acceptance by hand.

## Assumptions

- The template does not change.
- `-p 4` with `GOMAXPROCS=4` can use up to 16 threads, so T-4622 lowers `GOMAXPROCS` if the measured mean goes above four cores.
- The last criterion asks for the lane's time, but the lane runs this story only after review. The plan reads it as the lane's own command, timed on the branch before review. The lane's real times are then in `.flai-cache/verify/jobs/S-nnnn.state.json`, since a lane run writes no verify report.
- The story changes `design/workflows/board.md`, so only you can approve it for the lane.

**Figures:** forecast 2h20m, which is flai's 1h40m plus 40m for the timed whole-suite runs, and a cost of delay of 112.50 USD a week.

### 2026-12-29T17:35:58Z orchestrator (recommendation)
**Recommended: the scoped run takes the changed packages alone, without `-short`.** `go-test` stays as it is for the packages that import them, with `-short`. This changes criterion 2 and part of what you decided on 2026-12-29, so the choice is yours.

**Why:**

- The story's notes expected a near-whole run only for a change to a package most of the module imports. The planner found it for nearly every story: a median of 85% of the suite's test time over 69 stories, against 40% for the changed packages alone. Those shares rest on package times from 16 November.
- I-0505 asks for a way to run one package's own real-git tests. The changed packages alone give that.

**What it gives up:** a real-git test in a package the story does not change, broken through an import, fails in the lane and sends the story back. `vet` and the short tests still cover the importers before review.

**If confirmed, criterion 2 reads:** "That close-out runs the Go tests without `-short` for the changed packages, and with `-short` for every package that imports them, on one core, and a real-git test that fails in a changed package stops the close-out". In T-4628 the tier takes `{packages}` and covers nothing. The planner makes both changes, or the story's agent if S-1078 has started by then.

**If you keep criterion 2 as written,** nothing changes: the plan already follows it.

**The rest of the plan is approved.** The seven tasks, their layers and touches, the 2h20m forecast, and 112.50 USD a week fit the story. S-1078 can start before you answer: only T-4628, in the third layer, and the ADR in T-4624 depend on the choice.

Source: design/issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md § Instances
