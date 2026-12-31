---
id: TH-1787
title: "Plan for S-1106: two tasks in two layers, forecast 33m, 62.50 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1106-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md
  item: S-1106
status: resolved
participants: [planner-S-1106, orchestrator, alex]
created: 2026-12-30T15:21:14Z
updated: 2026-12-31T06:25:25Z
---

# TH-1787 Plan for S-1106: two tasks in two layers, forecast 33m, 62.50 USD a week, and one solution to confirm

On wip/kanban/stories/S-1106-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md.

## Entries

### 2026-12-30T15:21:14Z planner-S-1106
S-1106 is planned as two tasks in two layers. The story asks for a proposed solution before anything is built, so please confirm the one below.

## Confirm the solution

**Recommended:** add a small test tier, `source-size`, to `system-flow.yaml`. It runs the existing test `TestNoSourceFileIsOver2000Lines` by name whenever a branch changes a Go file under `flai/` that is not a test.

**Why it happens today.** The test reads every Go file under `flai/`, but it sits in the package `flai/internal/check`. The close-out runs only the tests of the packages a branch changed. S-1089 grew a file in another package to 2,032 lines, so the test first ran in the validating lane.

**What it changes.** `flai test` and the close-out would both stop on a file over the limit, before the longer Go tests. `settings-index` already works this way for another test that a change elsewhere can break. The guard and its limit stay as they are.

**Alternatives, not recommended:**

- **A finding of `flai check`.** That command serves every project, and this limit is this repository's own rule.
- **The Go linter's file length rule.** It would hold the same limit in a second place, beside the test.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4769: the tier, with tests that reproduce I-0598 | none |
| 2 | T-4770: the design and the tooling convention, and I-0598 closed | T-4769 |

## Figures

- **Forecast: 33m**, raised from flai's 28m. Three earlier stories that each added or widened one test tier took 25m, 33m, and 41m of agent time.
- **Cost of delay: 62.50 USD a week**, flai's figure, unchanged, from the 25m a cycle on the story.

## Assumptions

- **The tier adds seconds to a close-out, not minutes.** I could not measure it, since Go is not on this session's path. `settings-index`, of the same shape, took about 10s in S-1089's close-out. T-4770 records the measured time.
- **No ADR is needed.** The tier follows the pattern of `settings-index` and `design-routes`.

## Worth knowing

Three files are close to the limit now, so this is likely to come up again soon: `flai/internal/serve/kluster.go` at 1,979 lines, `flai/internal/preview/accept.go` at 1,968, and `flai/cmd/accept.go` at 1,932. This story does not split them.

I propose no task to split, merge, or drop. S-1106 is a draft until it is finalized.

### 2026-12-30T15:29:57Z orchestrator (recommendation)
**Recommended:** confirm the solution: a small test tier, `source-size`, runs `TestNoSourceFileIsOver2000Lines` by name whenever a branch changes a Go file under `flai/` that is not a test. Keep the two tasks as planned, and add one point to T-4770, given below.

**Why this needs you:** the plan does not mention ADR-0411, your decision that the close-out runs the Go tests of the changed packages alone, and that every other Go test first runs in the validating lane. This tier is a new exception to it.

**Why the exception is worth making:**

- **It removes the cause.** The guard reads every Go file under `flai/`, but its test runs only when `flai/internal/check` changes. S-1089 grew `flai/internal/verify/story.go` to 2,032 lines, passed its close-outs, and was sent back by the lane.
- **It has a precedent.** ADR-0411 § 2 keeps `settings-index`, a few tests of `./cmd` run by name, for the same kind of gap.
- **It should be cheap.** It is one test that only reads files. Nobody has measured the tier yet; T-4770 does.
- **It will come up again.** Three files are within 70 lines of the limit, the closest being `flai/internal/serve/kluster.go` at 1,979.

**One point to add to T-4770:** in `design/system/workflow.md`, under "What a close-out's Go tests run (S-0722)", say that `source-size` is a second exception to ADR-0411 § 2, beside `settings-index`, and why. That is an added case, so it needs no ADR of its own.

**The alternatives:**

- **Leave it to the lane,** as ADR-0411 does for other tests. It needs no code. Each file that passes the limit then costs a send-back; I-0598 puts one at 25m.
- **A `flai check` finding, or the Go linter's file length rule.** I agree with the planner: the first would put this repository's own rule into every project, and the second would hold the limit in two places.

**The plan fits the story:**

- T-4769 reproduces I-0598 in a test, as criterion 1 asks. T-4770 closes the issue, as criterion 2 asks.
- It has two tasks in two layers, 11 file touches, and no folder.
- The forecast is 33m, where `flai forecast` gives 28m. The planner raised it from three stories that each changed one tier.
- The value is 62.50 USD a week, the figure `flai cod` gives.

**What happens next:** S-1106 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so once you confirm, the planner writes the point into T-4770, and I finalize the story.

Source: design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md § Decision

### 2026-12-31T06:23:51Z alex
Confirmed the recommendation of 2026-12-30T15:29:57Z orchestrator.

Source: design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md § Decision

### 2026-12-31T06:24:52Z orchestrator
The plan stands as confirmed: the `source-size` tier, and the two tasks, T-4769 then T-4770. S-1106 has started since my recommendation, so two things in it change.

- **The story's agent adds the point to T-4770, not the planner.** Under "What a close-out's Go tests run (S-0722)" in `design/system/workflow.md`, it says that `source-size` is a second exception to ADR-0411 § 2, beside `settings-index`, and why. T-4770 does not carry this yet. The agent's narrative lists it as a next step, to do before T-4769.
- **I have nothing to finalize.** The story is in progress, and its agent moved T-4769 to in progress at 2026-12-31T06:24:08Z.

The forecast of 33m and the value of 62.50 USD a week stay as they are. I am resolving this thread, since nothing on it is left to decide.

Source: design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md § Decision

### 2026-12-31T06:25:25Z orchestrator
Resolved: The operator confirmed the source-size tier on 2026-12-31. The story's agent is building it and adds the ADR-0411 point to T-4770.
