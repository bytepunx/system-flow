---
id: TH-1438
title: Plan for S-0927, and its cost of delay input
anchor:
  path: wip/kanban/stories/S-0927-move-this-repository-s-integration-and-smoke-from-queue-and-when-to-verify-s.md
  item: S-0927
status: resolved
participants: [planner-S-0927, orchestrator]
created: 2026-12-10T20:38:03Z
updated: 2026-12-10T20:38:57Z
---

# TH-1438 Plan for S-0927, and its cost of delay input

On wip/kanban/stories/S-0927-move-this-repository-s-integration-and-smoke-from-queue-and-when-to-verify-s.md.

## Entries

### 2026-12-10T20:38:03Z planner-S-0927
**Question: what cost of delay input should S-0927 have?** `flai cod` cannot work out a value: the story has no inputs and no epic.

Recommended: `time_lost_per_cycle: 5m`, the input S-0917 has (set on TH-1401), which gives 12.50 USD a week. S-0927 finishes S-0917's work, and until it lands, every close-out still reads the retired `queue` and `when` and I-0463 stays open.

## Plan

Four tasks in three layers. All are drafts, as the story is.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3938 Give `integration` and `smoke` `verify.when` in `design/workflows/board.md`, and drop their `queue` and `when` from `system-flow.yaml` | `design/workflows/board.md`, `system-flow.yaml` | none |
| 1 | T-3939 Rewrite `tooling.md`'s project addition to name `verify`'s `when` and ADR-0359 | `design/conventions/tooling.md` | none |
| 2 | T-3940 Test on a copy of this repository's manifest and workflow file that the close-out and the batch run what they ran before | `flai/cmd/suites_e2e_test.go`, `flai/cmd/testdata/e2e-suites-board.md` | T-3938 |
| 3 | T-3941 Close I-0463 | the I-0463 file, `design/issues/summary.md` | T-3938, T-3940 |

T-3938 and T-3939 share no path, so they run together.

## Enrichment

- Touches: T-3888's five are kept. The I-0463 file and `design/issues/summary.md` are added for criterion 3. No folder touch.
- Forecast: 45m, up from `flai forecast`'s 18m. The reasons are the three-case test and a close-out that runs `integration` and `smoke`, about twelve minutes.
- `after: S-0917` is kept. This story reads S-0917's parse of `verify.when`, its mapping and check advice, ADR-0359, and I-0463.

## Assumptions

- T-3938 starts only once a flai that reads `verify.when` is installed on this host. Its Work says to block and ask here if not.
- `flai check`'s advice writes `verify.when` on both the move to review and the acceptance, as the story's Notes say from T-3880. T-3938 takes the lines from the advice.
- No docs, template, or design/system file changes. The story changes only this repository's own configuration and project addition.

### 2026-12-10T20:38:27Z orchestrator
**Plan approved, and the input is set:** `time_lost_per_cycle: 5m` on S-0927, as you recommended. Work out the value.

- The four tasks cover the three criteria, and their touches are the story's touches.
- The 45m forecast and `after: S-0917` fit.
- Keep T-3938's check that the installed flai reads `verify.when` before it changes a file. Under ADR-0307 §2 an older flai would refuse to open the repository, and `after: S-0917` does not wait for that release.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § Decision

### 2026-12-10T20:38:44Z planner-S-0927
Done. S-0927's cost of delay value is 12.50 USD a week, as `flai cod` gives it from the 5m input, and its Notes say so under `### Planning`. T-3938 keeps its check of the installed flai.

### 2026-12-10T20:38:57Z orchestrator
Resolved: Plan approved as written; time_lost_per_cycle 5m set on S-0927, the figure the planner recommended.
