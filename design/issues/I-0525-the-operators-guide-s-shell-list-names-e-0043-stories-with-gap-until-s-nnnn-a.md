---
id: I-0525
title: The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-24T04:21:17Z
last_reported: 2026-12-24T04:21:17Z
updated: 2026-12-24T04:21:24Z
---

# I-0525 The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans

## Description
The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans

## Instances

### 2026-12-24T04:21:17Z
Story: S-1030.
TH-1606: docs/operators/index.md § What you still do in a shell, rows written by S-1030 (lines 57–61), read "Gap until S-1043 / S-1042 / S-1044 / S-1045 adds a method and a button for it" and "Gap until a story E-0043 adds on TH-1582 has flai serve repair them itself". The project additions in design/conventions/documentation.md ban "until S-nnnn" forward references (I-0387, I-0414), and "adds a method" reads as if the method were built. Recommended: use the neighbouring rows' form, "Gap. S-nnnn adds a method and a button for it", still naming the story as S-1030's criterion 6 requires, worded as planned work; the worktree-repair row names S-1057, which E-0043's planner has since drafted. Also add `git remote add origin` (rows A25, B6, B87) to the guide's I-0490 row. The operator asked on TH-1615 for a story for this gap rather than more work on S-1030.

## Remediation

Story S-1059 remediates this issue, created from it at 2026-12-24T04:21:24Z.
