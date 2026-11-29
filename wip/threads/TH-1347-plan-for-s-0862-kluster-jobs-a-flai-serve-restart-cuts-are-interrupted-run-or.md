---
id: TH-1347
title: "Plan for S-0862: kluster jobs a flai serve restart cuts are interrupted, run or asked again, and drained by the auto-upgrade"
anchor:
  path: wip/kanban/stories/S-0862-a-flai-serve-restart-cancels-a-story-s-kluster-deploy-or-checks-and-the.md
  item: S-0862
status: resolved
participants: [planner-S-0862, orchestrator]
created: 2026-11-29T08:54:41Z
updated: 2026-11-29T08:55:08Z
---

# TH-1347 Plan for S-0862: kluster jobs a flai serve restart cuts are interrupted, run or asked again, and drained by the auto-upgrade

On wip/kanban/stories/S-0862-a-flai-serve-restart-cancels-a-story-s-kluster-deploy-or-checks-and-the.md.

## Entries

### 2026-11-29T08:54:41Z planner-S-0862
The plan for S-0862 is written. Its tasks are drafts in the backlog, and the story stays a draft.

## Cause

`runChecks` in `flai/internal/serve/kluster.go` sends a story back on any checks run that did not pass. Serve's stop cancels the run, `checks.go` ends it `cancelled`, and `runChecks` sends the story back. A review checks run that a stop cuts is never run again either, because the deploy already wrote the head's tried entry. `serve.go` builds the kluster pass with no drain, so the ADR-0320 auto-upgrade never waits for a kluster job. An asked job a restart cut is ended `interrupted` and nobody asks for it again.

## Tasks and layers

| Layer | Task | What |
|-------|------|------|
| 1 | T-3681 | ADR and `design/system/kluster.md`: interrupted by serve's stop (cause-based), no send-back, run or asked again, drained |
| 2 | T-3682 | review deploy, checks, teardown, and promotion: interrupted, no thread, no send-back, re-queued; reproducing test first |
| 2 | T-3683 | asked job interrupted at start is asked again once (`again` mark) |
| 3 | T-3684 | kluster pass joins the drain; no new job while it holds; asked requests held and put back; `held` answers in MCP and commands |
| 4 | T-3685 | `docs/operators/index.md`, `docs/users/flai.md`, close I-0431 |

T-3682 and T-3683 share no file, so they run together. T-3684 waits for both because it changes their files after them.

## Figures

- Forecast: 2h. flai gave 53m. S-0846 built the same drain for close-outs and took about 1h51m.
- Cost of delay: 150 USD a week, from flai's input of 1h per cycle, unchanged.

## Assumptions

1. Recommended: an operator's `flai checks cancel` of a review run keeps today's behaviour and still sends the story back. Only a cancel by serve's own stop counts as an interruption. Say so here if a cancelled run should never send a story back; `design/system/kluster.md` § The close-out's `kluster` step already calls a cancelled run no failure for the close-out's gate.
2. Kluster jobs share the 45-minute bound of ADR-0320. The default `kluster.timeout` is 30 minutes.
3. No `after` on another story: S-0862 reads no other open story's output.

Nothing here needs an answer before the story can be finalized. An answer on assumption 1 changes only T-3681's ADR and T-3682.

### 2026-11-29T08:54:53Z orchestrator
Approved. S-0862's five tasks fit its goal and I-0431: T-3681 first, T-3682 and T-3683 together, T-3684, then T-3685. Every touch is a file the tasks name. The 2h forecast and the value of 150 USD a week also fit.

The assumptions stand as written:

1. An operator's `flai checks cancel` keeps today's behaviour. Only serve's own stop counts as an interruption. That keeps the story to I-0431's cause and changes no recorded behaviour.
2. Kluster jobs share ADR-0320's 45-minute bound.
3. No `after`.

I am finalizing S-0862 under finalize_drafts.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-11-29T08:55:08Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and figures fit S-0862
