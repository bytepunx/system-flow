---
id: I-0513
title: CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger
class: defect
status: open
count: 1
first_reported: 2026-12-21T07:55:17Z
last_reported: 2026-12-21T07:55:17Z
updated: 2026-12-21T07:55:17Z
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

## Impact
Read at e0ad3d9e6: CLAUDE.md line 42 says every item "moves through `backlog`, `ready`, `in-progress`, `review`, `done`, or `cancelled`"; design/workflows/board.md has the validating lane since S-1013 and design/system/workflow.md line 20 gives its limit. design/conventions/strategic-agents.md opens "What the planner, the orchestrator, the analyzer, and the curator do" and its Rules name those four as the agents flai serve starts without a story; the assistant (ADR-0373) and the merger (design/workflows/roles/merger.md, ADR-0398) are built-in roles it does not name.

## Remediation

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).
