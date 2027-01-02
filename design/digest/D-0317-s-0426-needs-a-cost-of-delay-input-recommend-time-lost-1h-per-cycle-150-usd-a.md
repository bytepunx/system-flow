---
id: D-0317
title: "S-0426 needs a cost of delay input: recommend time lost 1h per cycle (150 USD a week): Recommendation: set `time_lost_per_cycle: 1h` on S-0426 (150 USD a week), as the planner recommends: `flai edit…"
kind: answer
sources: [TH-0475, S-0962]
topics: [cli, all, planning]
paths: [design/system/agent-memory.md, design/system/agent-context.md, design/system/README.md]
date: 2026-10-16
status: active
absorbed_by: ""
asked_again: []
cited: [TH-0884, TH-1357, TH-1445, TH-1627, TH-1657, TH-1659, TH-1661, TH-1664, TH-1667, TH-1668, TH-1861]
---

# D-0317 S-0426 needs a cost of delay input: recommend time lost 1h per cycle (150 USD a week): Recommendation: set `time_lost_per_cycle: 1h` on S-0426 (150 USD a week), as the planner recommends: `flai edit…

The operator, alex, answered TH-0475 at 2026-10-16T19:31:40Z.

What was asked:

```text
S-0426 has no cost of delay inputs and no epic to take a share from, so `flai cod S-0426` refuses. The inputs are yours.
```

The answer:

```text
**Recommendation:** set `time_lost_per_cycle: 1h` on S-0426 (150 USD a week), as the planner recommends: `flai edit S-0426 --time-lost-per-cycle 1h`. The planner then writes the value on its next run.

**Why you:** S-0426 is in progress. flai lets the orchestrator set cost of delay inputs only on a backlog story, as it refused for S-0427 on TH-0474, so this input is yours.

**The alternative:** take `10m` (25 USD a week) instead if you weigh this research as you weighed S-0413. Both are research stories that recommend without building anything.

Source: design/adrs/0119-with-plan-backlog-stories-on-the-orchestrator-asks-the-planner-for-each-backlog.md § Decision
```

The input this thread set would not be asked for now. S-0426 was in progress, and since S-0962 a story that has left ready needs no cost of delay input: a cost of delay orders only the stories that wait in the backlog and ready (`design/conventions/strategic-agents.md`, I-0475). The rate it gives, 1h lost per cycle as 150 USD a week, still holds for a story in the backlog or ready.

Sources: TH-0475; S-0962.
