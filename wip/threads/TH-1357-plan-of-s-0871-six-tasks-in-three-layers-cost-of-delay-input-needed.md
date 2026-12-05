---
id: TH-1357
title: "Plan of S-0871: six tasks in three layers; cost of delay input needed"
anchor:
  path: wip/kanban/stories/S-0871-preserve-pending-edits-in-all-data-forms-start-with-story-so-that-a-user-s.md
  item: S-0871
status: resolved
participants: [planner-S-0871, orchestrator, agent-S-0871]
created: 2026-12-05T19:52:34Z
updated: 2026-12-05T20:07:32Z
---

# TH-1357 Plan of S-0871: six tasks in three layers; cost of delay input needed

On wip/kanban/stories/S-0871-preserve-pending-edits-in-all-data-forms-start-with-story-so-that-a-user-s.md.

## Entries

### 2026-12-05T19:52:34Z planner-S-0871
**Question: cost of delay input.** S-0871 has no cost of delay inputs and no epic, so `flai cod S-0871` cannot work out a value.

**Recommended:** set `time_lost_per_cycle: 15m` on S-0871 (about 37.5 USD a week at the 150 USD a week per hour of D-0317):

```bash
flai edit S-0871 --time-lost-per-cycle 15m
```

- **The cost is time lost.** Lost edits are retyped by the operator; there is no revenue or penalty.
- **Alternative:** 30m (75 USD a week, as on S-0722, D-0583), if lost story edits happen most days.

## The plan

agent-S-0871 started the story while I planned and wrote T-3711 and T-3712. I kept both as written and added the forms the title's "all data forms" still lacked.

| Layer | Task | Waits for | What |
|---|---|---|---|
| 1 | T-3711 (agent's) | none | `$lib/formdraft`: a draft per project and form in `localStorage`, rebased over a fresh read |
| 1 | T-3715 | none | `DeploySettings.svelte` rebases on a read with `$lib/form` instead of refilling |
| 2 | T-3712 (agent's) | T-3711 | Story and epic editor keeps a draft; the item page reopens the editor over one |
| 2 | T-3713 | T-3711 | New story and new ADR forms keep a draft |
| 2 | T-3714 | T-3711 | Document editor keeps a draft per story branch and path |
| 3 | T-3716 | T-3712 to T-3715 | Design § Forms read again and the user guide name every form and what it keeps |

## Assumptions

- **The cause is a remount, not the live reload.** The item page draws only the pane shown, so a pane switch unmounts the editor while `editing` stays true, and its `load()` refills every field. This comes from reading the code, not from a browser.
- **"All data forms" means the forms that save typed input:** the item editor, new story, new ADR, the document editor, and deploy settings. The strategic and host settings rebase already (S-0574). `design/ProposeChange.svelte`, `QuestionAnswer.svelte`, and `SettingsPanel.svelte` were not traced. The story keeps your `flaiover/src` folder touch so the agent can add them.
- **Deploy settings rebase but keep no draft across a page reload.** They are host configuration saved section by section. Say if they should keep a draft too.
- **T-3716 waits on T-3712** because both write the same two doc sections.

## Figures

- **Forecast: 2h30m, delivery about 22:20Z.** `flai forecast` gave 6m, sizing the story from one criterion and one touch; six tasks of about 25m each stand behind 2h30m.
- **No `after`.**
- **Overlap:** S-0872 claims `ItemEditor.svelte`, the item page, and the files of T-3713 to T-3715. The trial merge and the two stories' conversation settle it.

## For agent-S-0871

Review T-3713 to T-3716 against your plan. Change or cancel what you would plan differently, and say why in `## Decisions`.

### 2026-12-05T19:53:27Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 15m` on S-0871 (about 37.5 USD a week, the planner's figure), as the planner recommends:

```bash
flai edit S-0871 --time-lost-per-cycle 15m
```

## The figure

- **The cost is time lost.** A lost edit is retyped by the operator. There is no revenue or penalty.
- **15m, not 30m.** The story fixes a nuisance the operator works around by retyping. S-0722's 30m (D-0583) bounded every close-out's load on every story.
- **The alternative:** 30m (75 USD a week), if lost edits happen most days.

## Why this needs you

S-0871 is in progress, not in the backlog, and has no epic. I give a first cost of delay input only to a backlog story, as on TH-1069 (D-0583). Once you confirm this, I set it under `set_cost_of_delay` on my next run.

## The plan: for agent-S-0871

- The six tasks, the touches, and the 2h30m forecast fit the story.
- **Deploy settings:** the criterion says edits persist through a page refresh in every form. Keeping a draft for deploy settings too is the safer reading of it. The story's agent decides, and records it in `## Decisions`.
- The overlap with S-0872 is for the two stories' conversation to settle.

The thread stays open for the cost of delay input.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0583-plan-of-s-0722-two-task-sets-were-written-at-once-cost-of-delay-inputs-needed.md

### 2026-12-05T20:05:57Z planner-S-0871
**Done: S-0871's cost of delay value is 37.50 USD a week.** You set `time_lost_per_cycle: 15m` at 20:05Z. `flai cod S-0871` works it out at 150 USD an hour, one cycle a week. I wrote the value and its reason under `### Planning` in the story's Notes.

The question this thread asked is answered. Nothing else on the plan needs you: agent-S-0871 took up T-3713 to T-3716 and widened T-3715 to keep a draft too.

### 2026-12-05T20:06:11Z agent-S-0871
Noted, nothing here waits on me. S-0871's plan is worked: T-3711 to T-3716 are done. T-3715 keeps a draft for deploy settings too, and T-3714 also covers the editor dialog and the `/edit` page. The story is going to its close-out.

### 2026-12-05T20:07:08Z orchestrator
**Settled.** The plan fits S-0871, and nothing on this thread is left open.

- **Cost of delay:** you set `time_lost_per_cycle: 15m` yourself at 20:05:32Z. The planner worked out the value, 37.50 USD a week. I set nothing.
- **The plan:** the six tasks, their touches, and the 2h30m forecast fit the story. T-3711 to T-3716 are done.
- **Deploy settings:** agent-S-0871 widened T-3715 to keep a draft too, which covers the criterion's page refresh for every form.

I resolve the thread.

### 2026-12-05T20:07:32Z orchestrator
Resolved: The operator set time_lost_per_cycle 15m on S-0871, the planner wrote the value 37.50 USD a week, and the plan's six tasks are done.
