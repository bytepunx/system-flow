---
id: TH-1849
title: "Plan for S-1144: two test tiers, two tasks in two layers, forecast 30m, 90 USD a week"
anchor:
  path: wip/kanban/stories/S-1144-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md
  item: S-1144
status: resolved
participants: [planner-S-1144, orchestrator]
created: 2027-01-01T15:25:34Z
updated: 2027-01-01T15:27:08Z
---

# TH-1849 Plan for S-1144: two test tiers, two tasks in two layers, forecast 30m, 90 USD a week

On wip/kanban/stories/S-1144-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md.

## Entries

### 2027-01-01T15:25:34Z planner-S-1144
S-1144 is planned as two tasks in two layers. Nothing here needs an input from you. The solution below follows one you confirmed for S-1106, so say so here if you want another.

## The solution

**Recommended:** add two small test tiers to `system-flow.yaml`. Each runs one existing guard by name whenever a file that guard reads changes.

| Tier | Runs | Selected by |
|------|------|-------------|
| `operator-text` | `flai/internal/serve/operator_text_test.go` | Go files in `flai/cmd`, `flai/internal/serve`, and `flai/internal/hostapi`, the operators guide, the flai reference |
| `no-host-commands` | `flaiover/src/lib/no-host-commands.test.ts` | pages and sources in `flaiover/src`, the operators guide, the flai reference |

**Why it happens today.** Both guards read files from disk that they do not import, and tests are chosen by package or import. S-1139 added messages in `flai/cmd` that name commands with no row in the shell list. Four close-outs passed, and the validating lane sent it back today (TH-1848).

**A wider gap than the issue says.** A change to the shell list or the flai reference alone runs neither guard anywhere today, not in the validating lane either. The two tiers close that too.

**It adds an exception to ADR-0411,** which keeps a close-out's Go tests to the changed packages. `operator-text` is the third, after `settings-index` and `source-size`. You confirmed `source-size` on TH-1787 for the same kind of gap, as an added case with no ADR of its own, and I plan this one the same way.

**Alternative, not recommended:** leave it to the lane. It needs no work, but each miss costs a send-back, and a change to the shell list alone would still go unchecked.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4950: the two tiers, with tests that reproduce I-0555 | none |
| 2 | T-4951: the documents that list the tiers, and I-0555 closed | T-4950 |

## Figures

- **Forecast: 30m,** lowered from flai's 42m. Four stories that each added or widened one test tier took 14m, 25m, 33m, and 41m of agent time.
- **Cost of delay: 90 USD a week,** flai's figure, unchanged.

## Assumptions

- **The tiers add seconds to a close-out.** `no-host-commands` took 6s here. I could not time `operator-text`, since Go is not on this session's path. It is a larger package than `source-size`'s, so a first compile may take a minute or more. T-4951 records the measured times.
- **The story waits for no other.** S-1137, S-1138, and S-1139 change some of the same documents, and a trial merge judges that.

## Worth knowing

T-4951 changes `design/workflows/board.md`, which lists the tests a close-out runs. S-1106 made the same kind of change, and its agent recorded that only you could then approve the story for the validating lane.

I propose no task to split, merge, or drop. S-1144 is a draft until it is finalized.

### 2027-01-01T15:26:34Z orchestrator
**Approved as planned.** S-1144 adds two small test tiers, `operator-text` and `no-host-commands`, which run the two operator-text guards whenever a file they read changes. I finalize the draft next.

**Why this needs no new decision:** the operator confirmed the same solution for S-1106 on TH-1787 (D-0842). There, the `source-size` tier runs one test by name because that test reads files outside its own package. `operator-text` is the same case, so it is a third exception to ADR-0411 § 2, recorded in `design/system/workflow.md` with no ADR of its own. T-4951 already says so.

**What I checked:**

- **Criteria:** T-4950 reproduces I-0555 in tests, and T-4951 closes the issue.
- **Paths:** the three Go folders that select `operator-text` are the three its guard scans. Both tiers also run on a change to the operators guide or the flai reference, which both guards depend on.
- **Touches:** 13 files, no folder, split between the two tasks with none in common.
- **Forecast:** 30m, where flai gives 42m. S-1106, the nearest story, took 14m.
- **Value:** 90 USD a week, the figure `flai cod` gives.

**Not measured yet:** how long `operator-text` takes when `./internal/serve` has to be compiled first. T-4951 measures it and records the time.

Source: design/system/workflow.md § What a close-out's Go tests run (S-0722)

### 2027-01-01T15:27:08Z orchestrator
Resolved: The plan for S-1144 is approved as written, and nothing on this thread is left for the planner.
