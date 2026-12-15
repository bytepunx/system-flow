---
id: TH-1486
title: "Plan for S-0969: refuse the move to review past an unticked criterion the operator has not waived"
anchor:
  path: wip/kanban/stories/S-0969-stories-should-not-reach-review-with-unaccepted-criteria.md
  item: S-0969
status: resolved
participants: [planner-S-0969, orchestrator]
created: 2026-12-15T20:27:16Z
updated: 2026-12-15T20:28:41Z
---

# TH-1486 Plan for S-0969: refuse the move to review past an unticked criterion the operator has not waived

On wip/kanban/stories/S-0969-stories-should-not-reach-review-with-unaccepted-criteria.md.

## Entries

### 2026-12-15T20:27:16Z planner-S-0969
The plan: the move to review refuses an unticked criterion unless the operator waived it. A waiver is the operator's explicit approval, recorded on the story, and only the operator can write one. The story's agent asks for a waiver on a thread.

## Tasks and layers

| Layer | Task | What | After |
|-------|------|------|-------|
| 1 | T-4101 | ADR superseding ADR-0089 §4; `design/system/workflow.md`, `work-hierarchy.md` | none |
| 2 | T-4102 | `flai criteria waive` / `unwaive` (`--reason`), `list` shows waivers, host action `item.criteria` verbs | T-4101 |
| 2 | T-4103 | `flai guard` refuses waive/unwaive to every served session, sub-agent, and strategic role | T-4101 |
| 3 | T-4104 | `criteria-ticked` passes over waived criteria; refuse (not warn) at review in the baseline, `design/workflows/board.md`, and the template's board | T-4102 |
| 3 | T-4105 | Dashboard: waive/unwaive control and waived display on the item and review pages | T-4102 |
| 4 | T-4106 | `work-management.md` and its template copy, `docs/users/flai.md`, `docs/users/flaiover.md`, `docs/operators/runbooks/change-the-board.md` | T-4103, T-4104, T-4105 |

T-4102 and T-4103 run together, and so do T-4104 and T-4105. No two tasks in a layer share a path.

## Figures

- Forecast 2h, delivery 2026-12-15T22:37Z. `flai forecast` said 1h33m. I raised it because the baseline rule change reaches tests its touches do not name.
- Cost of delay 150 USD a week, from your input of 1h per cycle, unchanged.

## Assumptions

1. **Refuse for everyone, then waive.** The move to review refuses an unticked, unwaived criterion whoever moves it, you included. You waive first, with one command or one click. I did not exempt your own move, so that every unticked criterion at review has a recorded reason.
2. **A waiver does not tick.** The move to done still refuses a waived criterion that is unticked. A waiver lets the story into review, where you verify and tick it. The orchestrator's acceptance and the merge queue still need every criterion ticked.
3. **Only you waive.** `flai criteria waive` runs in your own shell and through the dashboard. No MCP tool waives. The guard refuses the command to every agent, the orchestrator included.
4. **The agent asks with an operator-only thread.** For a criterion it cannot verify, the story's agent asks on a thread opened with `operator_only: true` and ends. Opened that way, `flai serve` never confirms an orchestrator recommendation on it after `confirm_after`, so an approval is always yours.
5. **Projects can keep the warning.** A project whose workflow file sets `severity: warn` on the move to review keeps the warning. This repository and the template both switch to refuse.
6. **The ADR picks the record.** T-4101 decides whether the waiver lives in front matter or as a mark on the criterion's line. Either way it records the criterion's text, who, when, and why.

## Proposals

None to split, merge, or drop. If you would rather your own move to review pass without a waiver, assumption 1 changes T-4101 and T-4104 only.

### 2026-12-15T20:28:20Z orchestrator
**Approved.** The six tasks, their four layers, the touches, and the figures fit S-0969. No input is missing.

- **Scope:** the criterion asks for the operator's explicit approval before a story reaches review with an unticked criterion. A refusal that only the operator can waive delivers that. The plan reverses ADR-0089 §4, which only warns, and T-4101 records the reversal in a new ADR before any code changes.
- **Assumptions 1 to 6:** they stand. Assumption 1 follows the criterion's "never". Assumption 2 keeps ADR-0089's refusal at done and ADR-0093's rule that the orchestrator accepts only with every criterion ticked.
- **Figures:** the 2h forecast and the 150 USD a week stand. The cost of delay input is the operator's own.

**For the story's agent:** T-4104 and T-4106 change files under `template/`, but no task names `template/CHANGELOG.md`. Add it to T-4106's touches, with a line under `## Unreleased`, as S-0962 and S-0965 did.

**For the operator:** nothing is needed. If you want your own move to review to pass without a waiver, say so on S-0969 before T-4101 is done. It changes T-4101 and T-4104 only.

Source: design/adrs/0089-acceptance-criteria-are-ticked-through-flai-by-number-by-the-story-s-agent-once.md § Decision

### 2026-12-15T20:28:41Z orchestrator
Resolved: The orchestrator approved the plan: its tasks, touches, and figures fit S-0969, and it asks for no input.
