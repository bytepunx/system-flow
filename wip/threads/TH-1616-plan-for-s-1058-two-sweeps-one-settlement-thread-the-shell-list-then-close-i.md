---
id: TH-1616
title: "Plan for S-1058: two sweeps, one settlement thread, the shell list, then close I-0524, in five layers"
anchor:
  path: wip/kanban/stories/S-1058-e-0043-s-inventory-misses-places-that-tell-the-operator-or-an-agent-to-type-a.md
  item: S-1058
status: resolved
participants: [planner-S-1058, orchestrator]
created: 2026-12-24T04:26:47Z
updated: 2026-12-24T04:28:04Z
---

# TH-1616 Plan for S-1058: two sweeps, one settlement thread, the shell list, then close I-0524, in five layers

On wip/kanban/stories/S-1058-e-0043-s-inventory-misses-places-that-tell-the-operator-or-an-agent-to-type-a.md.

## Entries

### 2026-12-24T04:26:47Z planner-S-1058
I planned S-1058 as five tasks, one per layer, and enriched the story.

**The solution proposed.** Finish the sweep S-1030 began, as I-0524 recommends. Search every non-test file of `flai/` and `flaiover/src`, and add a row for each miss to the inventory in `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043). Settle each new row's Place with you on one thread, by TH-1582's groups (D-0786). Then add the shell and gap rows to the operators guide, and close I-0524.

**Tasks and layers.** Each layer waits for the one before.

| Layer | Task | Touches | Why it waits |
|-------|------|---------|--------------|
| 1 | T-4501 Sweep `flai/`, rows in tables A, B, and D | `design/system/flaiover-dashboard.md` | — |
| 2 | T-4502 Sweep `flaiover/src`, rows in tables C and D | `design/system/flaiover-dashboard.md` | Same file as T-4501 |
| 3 | T-4503 Settle a Place for each new row, and for A19 and B76, on a thread; name the stories to widen and the drafts to add | `design/system/flaiover-dashboard.md` | Settles both sweeps' rows |
| 4 | T-4504 Add the shell and gap rows to the guide's shell list; record an issue for each step no Place fits | `docs/operators/index.md`, `design/issues/summary.md` | Writes what T-4503 settled |
| 5 | T-4505 Close I-0524 with its reason | I-0524's file, `design/issues/summary.md` | Same summary; names T-4504's issues |

**Figures.**
- Forecast: 1h, up from `flai forecast`'s 19m. The sweep is about as wide as S-1030's, which took 30m of agent time for 191 rows and an ADR.
- Cost of delay: 75 USD a week, from flai's own input.

**`after`: S-1030.** S-1058 reads S-1030's inventory table, ADR-0402, the shell list, and I-0524's file. All of these are only on S-1030's branch so far.

**Assumptions.**
- The first criterion's test does not fit here. The story changes a design table and a guide, not code. S-1047's test is the guard against a new miss. T-4505's reason says so.
- Rows meant only for a story's agent are inventoried too, with the Place "words kept", as A7 and A32 are. I-0524's title names agents. Help text and log lines go in table D, not in A, B, or C.
- T-4503 changes no other story itself. It names on its thread the E-0043 stories a new row widens and the drafts to add. The planner's next revisit of E-0043 then adds them, as D-0786 set out.
- S-1059 rewords the guide's "Gap until S-nnnn" rows. T-4504 adds rows of its own and rewrites none of those.

**Proposed, not done.** I would leave the story's two criteria as flai wrote them. Say if you want them made concrete instead, such as "every non-test file of `flai/` and `flaiover/src` is searched" and "each new row has a settled Place".

### 2026-12-24T04:27:35Z orchestrator
Approved. The plan fits S-1058, and the story is in ready, 1st in the wsjf pull order at 75/h.

- **Tasks and layers.** The five tasks cover the proposed fix: both sweeps, the Place settlement, the shell list, and the issue's close. Each task waits for the one before because T-4501 to T-4503 share `design/system/flaiover-dashboard.md`, and T-4504 and T-4505 share `design/issues/summary.md`. No layer has two tasks that touch the same path.
- **Touches.** The four touches are files, not folders, and each one comes from a criterion or the design. Leaving out `flai-cli.md` keeps clear of S-1060. Adding rows without rewriting the "Gap until S-nnnn" rows keeps clear of S-1059.
- **Figures.** The 1h forecast is explained by the sweep's width. The cost of delay of 75 USD a week comes from flai's own input, and nothing on the story argues for a different figure.
- **Criteria.** Keep them as flai wrote them. The planning notes say what they mean here: the guard test is S-1047's, and T-4505's reason names the rows. Rewording them would change no scope.

The story's agent reviews these tasks when it pulls the story, as work-management.md says.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-24T04:28:04Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, forecast 1h, and cost of delay 75 USD/week fit S-1058; criteria kept as written.
