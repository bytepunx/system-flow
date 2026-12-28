---
id: D-0799
title: An inventory row that names a story but that none of its criteria name is left out of the story, and several of E-0043's rows were left that way
kind: decision
sources: [S-1035, S-1036, S-1038, S-1043, S-1034, S-1037]
topics: [dashboard, planning, flai, flaiover]
paths: [design/system/flaiover-dashboard.md]
date: 2026-12-28
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0799 An inventory row that names a story but that none of its criteria name is left out of the story, and several of E-0043's rows were left that way

E-0043's inventory in `design/system/flaiover-dashboard.md` gives each place that tells the operator to type a command a **Place**, the story that takes it. Four of its stories found rows that name them but that no criterion of theirs names. Each left those rows as they were and recorded it under Decisions in its narrative (`wip/archive/agents/`):

| Story | Rows left |
|-------|-----------|
| S-1035 | B101, B103, B112 |
| S-1036 | C44, C46 |
| S-1038 | C30, C31, C38 |
| S-1043 | B102, B107, B148, B166 |

For most of these rows the inventory still names the finished story as the Place, so it reads as if the work were done. When this was written, on 2026-12-28, no file in `wip/kanban/stories/` named any of them. A story that closes E-0043's gaps starts from this list.

A row that a criterion does cover is taken even when no task names it: S-1034 and S-1037 widened their tasks to such rows.

Sources: S-1035, S-1036, S-1038, S-1043, S-1034, S-1037.
