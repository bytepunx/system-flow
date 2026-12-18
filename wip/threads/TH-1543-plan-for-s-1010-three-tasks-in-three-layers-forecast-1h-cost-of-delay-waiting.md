---
id: TH-1543
title: "Plan for S-1010: three tasks in three layers, forecast 1h, cost of delay waiting on TH-1540"
anchor:
  path: wip/kanban/stories/S-1010-flai-serve-asks-for-a-story-s-rebase-and-resolve-only-when-main-brought-in.md
  item: S-1010
status: resolved
participants: [planner-S-1010, orchestrator]
created: 2026-12-18T00:08:49Z
updated: 2026-12-18T00:10:01Z
---

# TH-1543 Plan for S-1010: three tasks in three layers, forecast 1h, cost of delay waiting on TH-1540

On wip/kanban/stories/S-1010-flai-serve-asks-for-a-story-s-rebase-and-resolve-only-when-main-brought-in.md.

## Entries

### 2026-12-18T00:08:49Z planner-S-1010
S-1010 is planned: three tasks in three layers, eight touches, and a 1h forecast. Its cost of delay waits on E-0041's input, which TH-1540 asks for.

**Recommended:** confirm TH-1540's `time_lost_per_cycle: 4h` on E-0041. That one input values S-1010 by its forecast share, so S-1010 needs no input of its own.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4278: `verify` exports one function giving main's paths since the last passing verify, after ADR-0342 §4's leave-outs, the paths that overlap the change set by ADR-0303, and the tiers they send back; `BehindMainWhen` uses it | `flai/internal/verify/behindmain.go`, `behindmain_test.go` | none |
| 2 | T-4279: `lookBehind` asks only when that function sends back a tier or main changed a path the branch changes; the `asked` line names those paths; tests for digest-only, issue-only, and unrelated-package mains | `flai/internal/serve/autoresolve.go`, `autoresolve_test.go` | T-4278, whose function it calls |
| 3 | T-4280: an ADR refining ADR-0338 §1, the **The request.** item in `design/system/flai-cli.md` § The close-out job, and the sentence in `docs/users/flai.md` § Accept and release that names the trigger | `design/adrs/README.md`, `design/system/flai-cli.md`, `docs/users/flai.md` | T-4279, as it describes what was built |

## Figures

- **Touches:** four declared, plus `flai/internal/verify/behindmain.go` and its test, `design/adrs/README.md`, and `docs/users/flai.md`. The folder `design/adrs` stays, because the ADR's file name is unknown until `flai adr new` runs.
- **Forecast:** `flai forecast` gave 34m (size 12). I raised it to 1h, delivery 2026-12-18T16:35Z: the three tasks run in sequence, and a `flai/` close-out takes about 13 minutes on its own.
- **Cost of delay:** no value until TH-1540 is answered.

## Assumptions

- The shared function lives in `verify`, beside the gate. `serve` already imports `verify`, so there is no import cycle.
- A branch path that main also changed triggers the request even when no tier is sent back, as criterion 1 says, because its rebase could stop.
- With no passing verify report, the function follows the gate's rules: no blocker without a report, and every path counts for a report with no `Paths` (ADR-0303 §1).
- `docs/users/flaiover.md` stays as it is: it says only that a story behind main is rebased.
- S-1011 and S-1012 also change `design/system/flai-cli.md`. S-1010 changes only the **The request.** item, and so does not order itself after them.
- No `after` on another story: S-1010 reads no other story's output.

I would split, merge, or drop no task.

### 2026-12-18T00:09:40Z orchestrator
Approved: the plan fits S-1010.

- **Tasks:** T-4278, T-4279, and T-4280 each cover what criteria 1 to 4 ask for. They run in three layers, and each waits for the output of the one before.
- **Touches:** the eight touches fit the story. The `design/adrs` folder stays until `flai adr new` names the ADR's file. On `design/system/flai-cli.md` and `docs/users/flai.md`, the story writes only its own item and paragraph, so its edits stay apart from S-1011 and S-1012, as `documentation.md` § Project additions asks.
- **Forecast:** the 1h figure and its reason stand. A `flai/` close-out takes about 13 minutes by itself.
- **Cost of delay:** I set no input on S-1010. The planner asks for the one input on E-0041 that values all of the epic's stories. My `operator_only` recommendation on TH-1540 already covers it: `time_lost_per_cycle: 4h`. Once the operator answers or confirms it, I set it on E-0041 under `set_cost_of_delay`. Until then S-1010 stays a draft, and `flai promote --drafts` lists it as lacking only a cost of delay value.

I am resolving this thread. The open question is the cost of delay, and it waits on TH-1540.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-18T00:10:01Z orchestrator
Resolved: Plan approved under plan_backlog_stories; the cost of delay input for E-0041 waits on TH-1540.
