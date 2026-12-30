---
id: I-0514
title: A story whose branch changes a role file or a formula is not held for the operator at acceptance, as one that changes the workflow file is
class: impression
status: open
count: 2
first_reported: 2026-12-21T07:55:23Z
last_reported: 2026-12-30T05:54:48Z
updated: 2026-12-30T05:54:48Z
usage:
  strategic:
    - kind: analyzer
      seconds: 62
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 5799
          cache_read: 662490
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
---

# I-0514 A story whose branch changes a role file or a formula is not held for the operator at acceptance, as one that changes the workflow file is

## Description
A story whose branch changes a role file or a formula is not held for the operator at acceptance, as one that changes the workflow file is

## Instances

### 2026-12-21T07:55:23Z
Report: design/analysis/2026-12-21-all.md.
Found by the analysis of 2026-12-21. A role file is the prompt, the tools, the trigger, and the permissions of an agent that runs as the operator's user; flai generates the harness definition from it at each start. .claude/agents/ is protected, but its source under design/workflows/roles/ is not. By this reading, with accept_reviews on, the orchestrator may approve a story that changes its own role file, or the assistant's or the merger's, or a formula's run lines, and the validating lane lands it with no operator. No instance is known. One dry-run acceptance of a branch that changes a role file confirms or refutes it.

### 2026-12-30T05:54:48Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
The analysis of 2026-12-30 (Finding 7) reads the acceptance's blockers as they stood on 2026-12-21. The planned fix, S-1000, has waited 12 days on E-0040's cost of delay input and covers story.md, explore.md, and verify.md only.

## Impact
Read at e0ad3d9e6, not run. design/system/strategic-agents.md line 72: "A formula file is code the operator runs, as a role file is: it changes only through a story the operator accepts". flai/internal/preview/accept.go lines 480 to 489 set two operator-only facts from a story's changed paths: protected.Changed, and the workflow file; flai/internal/preview/orchestrator.go lines 351 to 357 make them the blockers protected_paths (ADR-0106) and workflow_file (ADR-0301 §7). A search finds no mention of workflows/roles or formulas in flai/internal/preview, flai/internal/protected, flai/internal/mergequeue, or flai/internal/serve/lane*.go outside tests; the explorer read flai/internal/protected/protected.go lines 53 to 79 as .claude/, .mcp.json, .claude.json, .git, and flai/images/. S-1000, a draft in the backlog, plans the blocker for design/workflows/roles/story.md, explore.md, and verify.md only.

Read at 0da81042c by the explorer, not run. flai/internal/preview/accept.go lines 516 to 520 set only res.Protected and res.WorkflowFile; flai/internal/preview/orchestrator.go lines 351 to 359 block only on those; flai/internal/protected/protected.go lines 53 to 79 list .claude, .mcp.json, .claude.json, .git, flai/images, and two scripts; no reference to workflows/roles or formulas in preview, protected, mergequeue, or serve/lane*.go outside tests. S-1000, which covers three role files, is still a draft in the backlog behind TH-1527.

## Remediation

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).
