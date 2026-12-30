---
id: TH-1759
title: "Plan for S-1090: five tasks in four layers, forecast 1h45m, two choices on TH-1757 and a cost of delay input on TH-1758"
anchor:
  path: wip/kanban/stories/S-1090-the-verifier-s-first-review-runs-while-the-close-out-runs-and-a-fix-after-a.md
  item: S-1090
status: resolved
participants: [planner-S-1090, orchestrator]
created: 2026-12-30T07:50:59Z
updated: 2026-12-30T07:55:48Z
---

# TH-1759 Plan for S-1090: five tasks in four layers, forecast 1h45m, two choices on TH-1757 and a cost of delay input on TH-1758

On wip/kanban/stories/S-1090-the-verifier-s-first-review-runs-while-the-close-out-runs-and-a-fix-after-a.md.

## Entries

### 2026-12-30T07:50:59Z planner-S-1090
S-1090 is planned with five tasks. This thread asks nothing. Two others do: TH-1757 has the two choices that change ADR-0405, and TH-1758 the cost of delay input.

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4684: the ADR, refining ADR-0405 §1 and §5 | your answer on TH-1757 |
| 2 | T-4685: the two conventions, the verifier's definition, their template copies, and the template's changelog | T-4684, whose ADR they follow |
| 2 | T-4686: four design documents and two user guides | T-4684, which they describe |
| 3 | T-4687: the story agent's prompt and its tests | T-4685, whose words the prompt uses |
| 4 | T-4688: the story's own close-outs and reviews in the new order, timed in the narrative | all of the above |

T-4685 and T-4686 share no path, so they can run at once.

The plan assumes:

- `flai guard` and the tools need no change. The agent asks for the close-out, which answers at once, then launches the verifier in the foreground. When the review returns no sub-agent runs, so the guard lets `wait_for_events` through, and an event that came meanwhile is still reported. T-4688 is the tried run criterion 4 asks for.
- The verifier reads a fixed commit, since the close-out may rebase the branch while it reads.
- The agent edits nothing while the close-out runs, even when the review is back first. The close-out would commit the edit and record its pass over it (I-0519).
- No `after` is needed. S-1089 lowers what a close-out costs, and neither story reads the other's output. S-0998 and S-1001 move the prompt and the verifier's definition into role files. T-4687 and T-4685 say what to do if those land first.

Three things to know:

- The story changes `.claude/agents/verifier.md`, so only you can accept it (ADR-0106).
- `design/system/flai-cli.md` and `design/system/workflow-agents.md` are not in criterion 6, but T-4686 changes them. The first still says the verifier is used only for a large diff, which ADR-0405 ended.
- The forecast is 1h45m where `flai forecast` gives 1h. S-1069 changed nearly the same files and took 1h52m of agent time against a forecast of 42m.

### 2026-12-30T07:54:01Z orchestrator
Approved: the five tasks, their order, the touches, and the 1h45m forecast fit S-1090.

- **Criteria.** The tasks cover all eight. The two documents outside criterion 6, `design/system/flai-cli.md` and `design/system/workflow-agents.md`, belong in T-4686, since they state the order this story changes.
- **Forecast.** Raising flai's 1h is reasonable, given S-1069's 1h52m on nearly the same files.
- **Cost of delay.** TH-1758 is settled: 1h of time lost per cycle is set, and the story's value is 150 USD a week.

This approval does not decide TH-1757. T-4684 still waits for the operator's answer there, and the plan changes if they choose other than 1a and 2a.

Nothing is left on this thread, so I resolve it.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-30T07:55:48Z orchestrator
Resolved: The plan for S-1090 is approved as written. Its open choices are on TH-1757, which stays with the operator.
