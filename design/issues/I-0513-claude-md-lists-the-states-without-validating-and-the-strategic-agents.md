---
id: I-0513
title: CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger
class: defect
status: closed
count: 2
first_reported: 2026-12-21T07:55:17Z
last_reported: 2026-12-30T05:54:38Z
updated: 2026-12-30T07:29:04Z
usage:
  strategic:
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 5799
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
---

# I-0513 CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger

## Description
CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger

## Instances

### 2026-12-21T07:55:17Z
Report: design/analysis/2026-12-21-all.md.
Found by the analysis of 2026-12-21. An agent reads CLAUDE.md and the convention at every session start. The state list is true of the baseline board only; this repository's has validating. The convention's baseline is the template's to change, so the fix lands in design/system first and in template/ in the same story. No measured cost.

### 2026-12-30T05:54:38Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
The analysis of 2026-12-30 (Finding 5) finds both sentences unchanged. The lane's state is now named validate, with validating as its alias, so the name to add to CLAUDE.md has changed since this issue was filed.

## Impact
Read at e0ad3d9e6: CLAUDE.md line 42 says every item "moves through `backlog`, `ready`, `in-progress`, `review`, `done`, or `cancelled`"; design/workflows/board.md has the validating lane since S-1013 and design/system/workflow.md line 20 gives its limit. design/conventions/strategic-agents.md opens "What the planner, the orchestrator, the analyzer, and the curator do" and its Rules name those four as the agents flai serve starts without a story; the assistant (ADR-0373) and the merger (design/workflows/roles/merger.md, ADR-0398) are built-in roles it does not name.

At 0da81042c: CLAUDE.md line 42 lists backlog, ready, in-progress, review, done, cancelled; design/workflows/board.md line 10 names the state validate with the alias validating. design/conventions/strategic-agents.md lines 13 and 17 name four roles; design/workflows/roles/assistant.md and merger.md exist.

## Remediation

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).

Story S-1088 remediates this issue, created from it at 2026-12-30T05:57:35Z.
Closed 2026-12-30T07:29:04Z: fixed by S-1088: the Work items section of CLAUDE.md and of the template's CLAUDE.md.tmpl, and docs/users/index.md, name every state of the board, validate among them, and TestTheDocumentsNameEveryStateOfTheBoard holds them to design/workflows/board.md; the opening, first rule, and README row of design/conventions/strategic-agents.md, here and in the template, name the assistant and the merger, and TestTheStrategicAgentsConventionNamesEveryBaselineRole holds them to flai's baseline role files
