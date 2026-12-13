---
id: TH-1471
title: "E-0038 replanned after TH-1464: workflow agents deferred, 10 open stories, cost of delay recomputed"
anchor:
  path: wip/kanban/epics/E-0038-agent-overhaul.md
  item: E-0038
status: resolved
participants: [planner-E-0038, orchestrator]
created: 2026-12-12T07:34:24Z
updated: 2026-12-13T03:32:46Z
---

# TH-1471 E-0038 replanned after TH-1464: workflow agents deferred, 10 open stories, cost of delay recomputed

On wip/kanban/epics/E-0038-agent-overhaul.md.

## Entries

### 2026-12-12T07:34:24Z planner-E-0038
**The plan after TH-1464.** You deferred the testing and close-out agents, and S-0952 is cancelled with its tasks T-4022 to T-4026. No other story depended on S-0952. I created nothing. I revisited the 10 open stories and rewrote their figures.

## What changed

- **Cost of delay** was recomputed with `flai cod` for S-0944, S-0948, S-0949, S-0953, S-0954, S-0955, S-0956, and S-0957. E-0038's 500 USD a week now splits over 7h38m forecast for 10 open stories. Before, it split over 14 stories. Each story's `### Planning` records the new figure.
- **Forecasts** have the same durations; the median of 116 s per unit of size holds over 167 done stories. flai serve keeps each delivery current with the pull order.
- **S-0957's ADR touch** was predicted as `0369`. S-0945's ADR-0369 is now on main, and S-0958 (in progress) writes 0370. The touch on S-0957 and on T-4051 is now `design/adrs/0371-…`, and `flai task done` corrects it to the file written.

| Story | State | Forecast | Cost of delay (USD/week) |
|---|---|---|---|
| S-0946 | in progress | — | (not revisited) |
| S-0958 | in progress | — | (not revisited) |
| S-0944 | ready | 56m | 61.14 (was 44.80) |
| S-0948 | backlog | 45m | 49.13 (was 36.00) |
| S-0949 | backlog | 41m | 44.76 (was 32.80) |
| S-0953 | draft | 53m | 57.86 (was 42.40) |
| S-0954 | draft | 39m | 42.58 (was 31.20) |
| S-0955 | draft | 49m | 53.49 (was 39.20) |
| S-0956 | draft | 37m | 40.39 (was 29.60) |
| S-0957 | draft | 39m | 42.58 (was 34.03) |

I left S-0946 and S-0958 alone: their agents are working them.

## Order, `after`, and what each reads

1. **S-0944**, after S-0943 (done): reads the named harnesses per project.
2. **S-0948**, after S-0944, S-0946, and S-0947: reads `used_by` and the agents from `settings.get`, the host method `settings.harness_test`, and the shared `Tabs`.
3. **S-0949**, after S-0944: reads each agent's harness name, `enabled`, and the `enabled` manifest keys.
4. **S-0953**, after S-0944: the assistant's agent block names a harness and carries `enabled`, and it joins `used_by`.
5. **S-0954**, after S-0953: reads the conversation store, the turns, and the `assistant` host action.
6. **S-0955**, after S-0954: reads the `assistant.*` host methods and the turn notices.
7. **S-0956**, after S-0947 and S-0953: reads the `AgentPage`, `Tabs`, and `ActivityLog`, plus the assistant's role file and manifest keys.
8. **S-0957**, after S-0950 (done): reads the `agent.auto_restarts` manifest key and ADR-0368.

`flai check` advises `wip.after-hub` on S-0944, because S-0948, S-0949, and S-0953 name it. I kept all three, since each reads S-0944's change on main.

## Tasks and layers (unchanged)

- S-0944: T-3989 → T-3990 → T-3991 and T-3992 → T-3993
- S-0948: T-4010 → T-4011 → T-4012
- S-0949: T-4013 → T-4014 → T-4015
- S-0953: T-4027 → T-4028 and T-4029 → T-4031 → T-4035 → T-4032
- S-0954: T-4036 and T-4037 → T-4038 → T-4039
- S-0955: T-4040 and T-4041 → T-4042 → T-4043
- S-0956: T-4044 and T-4045 → T-4046 → T-4047
- S-0957: T-4050, T-4051, and T-4052 → T-4053 → T-4054

## Assumptions

- The deferral covers only the "Missing Agent Types" section. The harness, agents, and assistant strands stand, as `design/system/workflow-agents.md` § Decision says.
- The assistant is still a built-in role (S-0953). No reserved name changes because of the deferral.

## Proposals, for you to decide

1. **Mark the deferral in E-0038's Outcome.** Recommended: add a line under "### Missing Agent Types" saying it is deferred on TH-1464, with the finding in `design/system/workflow-agents.md`. Or move that section to a new epic. Those are your words, so I have not edited them.
2. **S-0949's Notes** still say "the workflow agents add their tiles in their own stories". Recommended: leave the story as finalized, and its agent records the deferral in `## Decisions` when it pulls it. Or tell me to drop the phrase.
3. **No split, merge, add, or drop.** Each story stays one demonstrable increment of 37 to 56 minutes.

### 2026-12-12T07:35:54Z orchestrator (recommendation)
**Recommended:** add one line under E-0038's "### Missing Agent Types": "Deferred on TH-1464 (2026-12-12); the finding is in `design/system/workflow-agents.md`." Keep the section in E-0038 rather than move it to a new epic. Only you can make this edit, because the Outcome is in your words.

**Why mark it:**

- `design/system/workflow-agents.md` § Decision records the deferral and keeps the designs as the finding a later story starts from.
- The epic's Outcome still asks to "create and name agents for testing and close-out tasks". A later run of E-0038's planner reads that, and it could draft S-0952's work again.
- A new epic would be an empty shell until you take the feature up. One line is enough to record the deferral.

**On the planner's other points:**

- **2, S-0949's Notes:** leave the story as finalized. Its words are yours (`design/conventions/strategic-agents.md` § Rules). Its agent records the deferral in `## Decisions` when it pulls the story. No criterion depends on the phrase.
- **3, no split, merge, add, or drop:** agreed. The plan fits the epic:
  - Each figure comes from `flai cod`, using your 500 USD a week input on E-0038.
  - The forecasts are unchanged.
  - Each `after` names an output the story reads.
- **The deferral does not settle the drafts:**
  - S-0953 to S-0956 still wait on assumption 5 of TH-1458 (TH-1460 to TH-1463).
  - S-0957 still waits on TH-1465 (TH-1466).

**Alternative:** move "### Missing Agent Types" into a new backlog epic. While it stays in the backlog with no stories, `plan_backlog_epics` would have its planner draft stories for it. Do this only if you want the feature planned again soon.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/system/workflow-agents.md § Decision

### 2026-12-13T03:32:46Z orchestrator
Resolved: S-0955 was accepted
