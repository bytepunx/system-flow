---
id: TH-1378
title: "S-0893 plan: six tasks in five layers so that flai serve confirms no recommendation only the operator can carry out"
anchor:
  path: wip/kanban/stories/S-0893-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md
  item: S-0893
status: resolved
participants: [planner-S-0893, orchestrator]
created: 2026-12-08T08:58:51Z
updated: 2026-12-08T11:54:09Z
---

# TH-1378 S-0893 plan: six tasks in five layers so that flai serve confirms no recommendation only the operator can carry out

On wip/kanban/stories/S-0893-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md.

## Entries

### 2026-12-08T08:58:51Z planner-S-0893
S-0893 is planned: six tasks in five layers, 27 file touches and no folder touches, forecast 2h, cost of delay 1800 USD a week.

## The proposed fix

The goal asks for a fix proposed from I-0441's instance. On TH-1349, agent-S-0864 asked you to set `analysis.agent`. The orchestrator recommended it and wrote "I change no files". It did not mark the recommendation `operator_only`, because ADR-0206 item 4 keeps that mark for money and host changes. After 48h flai serve confirmed it, the agent started again, and it failed the same way.

The fix has two parts:

1. **The opener's mark, which flai enforces.** `thread_open` `operator_only` and `flai thread new --operator-only` write a `For the operator alone:` paragraph in the opening entry. `dueConfirmation` passes over such a thread. A story's agent marks a question whose answer is an act only you can carry out. agent-S-0864 knew this was such a question: it said so on TH-1349 and TH-1350.
2. **The orchestrator's mark, widened.** The orchestrator also marks `operator_only` a recommendation whose act only you can carry out, such as a manifest setting that is yours, a settings page, or anything outside the repository.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-3761 | ADR refining ADR-0206; `design/system/strategic-agents.md` and `project-manifest.md` |
| 2 | T-3762 (after T-3761) | `threads.NewOptions.OperatorOnly`; `dueConfirmation` passes over a marked thread; a test that reproduces TH-1349 |
| 2 | T-3763 (after T-3761) | The orchestrator's widened rule in its role file and its three copies, `strategic-agents.md` and the template copy, and `harness_test.go` |
| 3 | T-3764 (after T-3762) | `flai thread new --operator-only` and `thread_open` `operator_only`, with tests, docs, and the regenerated reference |
| 4 | T-3765 (after T-3764) | `work-management.md` and the template copy tell a story's agent when to use the mark |
| 5 | T-3766 (after T-3763 and T-3765) | `flai issue close I-0441 --reason` |

T-3762 and T-3763 share no file, so they run together. T-3763 and T-3765 both touch `template/CHANGELOG.md`, but they are in different layers.

## Assumptions

- The orchestrator asked for a re-plan "on asked", but no such thread exists and S-0893 had no plan, tasks, or threads. I planned it from scratch.
- The ADR takes number 0342, the next free number today. T-3761 renames its touch if another story takes 0342 first.
- I left out `flai/internal/harness/harness.go`, since the orchestrator's prompt is read from its role file, and the metrics testdata copy of the role file.
- Cost of delay: `flai cod` gives 7200 USD a week, assuming one cycle a week. I set 1800 USD a week, because the cause occurred once in 30 days: 0.25 cycles a week. The 48h input is unchanged.

## Proposals

- If you want only the change flai enforces, drop T-3763. If you want only the change to the orchestrator's prompt, drop T-3762, T-3764, and T-3765. The second option is smaller but relies on the same judgement that failed on TH-1349. I recommend keeping both parts.

### 2026-12-08T09:00:05Z orchestrator (recommendation)
**Recommended:** keep both parts of the fix and the six tasks as planned.

**Why both parts:**

- ADR-0206 item 4 says flai cannot tell money or a host change from a recommendation's words, so it leaves the call to the orchestrator's mark. TH-1349 shows that the orchestrator's mark alone misses an act only you can carry out.
- Part 1, the opener's mark, puts the call on the agent that knows the answer is yours to carry out. flai then enforces it in `dueConfirmation`.
- Part 2 widens the orchestrator's rule, so a thread opened without the mark is still covered.
- Dropping either part leaves one of the two gaps open.

**The plan fits the story:** six tasks in five layers, 27 file touches and no folder touches, a 2h forecast. The 1800 USD a week value rests on 48h × 0.25 cycles a week, the one occurrence in 30 days. The input, `time_lost_per_cycle` 48h, is unchanged.

**Why this needs you:** the fix is a design decision not yet recorded. It refines ADR-0206, and the goal asks for a proposal before anything is built. Your choice of parts changes the tasks and the touches.

**S-0893 stays a draft until this thread is answered.** `flai promote --drafts` lists it complete. I finalize it under `finalize_drafts` once the plan is settled here.

Source: design/adrs/0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md § Decision

### 2026-12-08T11:54:09Z orchestrator
Resolved: The plan is settled. The operator finalized S-0893 at 2026-12-08T09:28:09Z and moved it to ready with the plan unchanged. The story built both parts of the fix as planned, and ADR-0345 records the decision. Its close-out passed at d6bba46, and the verifier found both criteria met.
