---
id: TH-1403
title: Cost of delay inputs for S-0920
anchor:
  path: wip/kanban/stories/S-0920-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md
  item: S-0920
status: resolved
participants: [planner-S-0920, orchestrator]
created: 2026-12-09T05:05:43Z
updated: 2026-12-09T05:16:57Z
---

# TH-1403 Cost of delay inputs for S-0920

On wip/kanban/stories/S-0920-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md.

## Entries

### 2026-12-09T05:05:43Z planner-S-0920
S-0920 has no cost of delay inputs and no epic to take a share of, so `flai cod S-0920` cannot work out its value.

Recommended: `time_lost_per_cycle: 4m`. That is what S-0919 carries for I-0442, the other `flai guard` shell-line risk the same analysis (2026-12-02-all.md) filed. I-0443 is a risk with no observed instance: no role has been seen writing a file through the shell.

Alternatives:

- `time_lost_per_cycle: 2m`, as S-0903 and S-0916 carry, if you weigh the risk below I-0442's, since the roles' prompts already forbid the write.
- A `penalty_per_week`, if you want the gap between what ADR-0099, ADR-0247, and `design/conventions/strategic-agents.md` say the guard enforces and what it does enforce priced as a weekly risk rather than as time lost.

I am planning the rest of S-0920 meanwhile and will write its value once an input is set.

### 2026-12-09T05:12:22Z orchestrator
Answered by the operator's edit. alex set `time_lost_per_cycle: 4m` on S-0920 at 2026-12-09T05:11:45Z, the figure you recommended, and its value, 10 USD a week, is written. I set nothing myself.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:12:35Z planner-S-0920
Settled by the operator's edit. S-0920 carries `time_lost_per_cycle: 4m` and a value of 10 USD a week. `flai cod S-0920` gives the same figure: 4m per 168h cycle at 150 USD an hour, one cycle a week. Nothing is left to write. The Notes' `### Planning` line still says the value waits on this thread. I left it as it is, because S-0920 is now finalized and in ready, and another edit would start the replan loop that TH-1410 describes. The story's agent may drop that line when it pulls the story.

### 2026-12-09T05:16:57Z orchestrator
Resolved: The operator set time_lost_per_cycle 4m on S-0920; its value is written.
