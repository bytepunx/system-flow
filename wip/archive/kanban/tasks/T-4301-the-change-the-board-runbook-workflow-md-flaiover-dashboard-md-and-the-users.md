---
id: T-4301
type: task
nature: feature
title: The change-the-board runbook, workflow.md, flaiover-dashboard.md, and the users' guides describe the validating lane as built
status: done
parent: S-1013
owner: alex
created: 2026-12-18T00:39:20Z
updated: 2026-12-19T03:16:59Z
transitions:
  - to: ready
    at: 2026-12-19T03:09:37Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T03:09:37Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T03:16:59Z
    by: agent-S-1013
stream: S-1013
tags: [template, dashboard, cli]
touches: [docs/operators/runbooks/change-the-board.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/flai.md]
after: [T-4294, T-4295, T-4296, T-4299, T-4300, T-4308, T-4309]
usage:
  source: log
  seconds: 442
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 974
      output: 50108
      cache_read: 8723740
      cache_write: 371727
      cost: 4.8532
---
# T-4301 The change-the-board runbook, workflow.md, flaiover-dashboard.md, and the users' guides describe the validating lane as built

## Work

- In `docs/operators/runbooks/change-the-board.md`, add `## Run stories onto main through the validating lane` after `## Run suites and the cluster in a state`. Say:
  - what the lane does;
  - how to set its limit with `flai board limit validating <n>` or the lane menu;
  - what a limit above 1 trades away: stories in the lane can overtake and stale each other again, as in review today;
  - how to take it out again: move the `accept` transition back to `review`, put `validating` in `review`'s `aliases` (ADR-0301 §6), and drop its limit.
- In the same runbook's `## When the template's baseline changes`, say that upgrade names the states the template's board gained (T-4296).
- In `design/system/workflow.md`, under S-1008's `### The validating lane (E-0041)`, write one subsection of this story's own, `#### The lane in the template, on this board, and on the dashboard`. Say what the two files and the template's limits hold, what upgrade says, and what the board and the review page show. Name no story of E-0041. S-1012 writes `#### How flai serve runs the lane` there, and nothing else.
- In `design/system/flaiover-dashboard.md`, extend the review page's bullet under `## Views` and `### A state's kind (S-0758)` with the lane's card step and the review page's line, holds, and send-back.
- In `docs/users/flaiover.md`, under `## Board` and `### Reviewing a story`, say what the operator sees.
- In `docs/users/flai.md`, the `flai board limit` paragraph lists the baseline's limited states. Name `validating` as the template gives it, as S-1008's ADR decides for the baseline.
- Name no story in backlog or ready on a design or docs line (`docs.unstarted-story`).

This task waits for T-4294, T-4295, and T-4296, whose files and notice it describes, and for T-4299 and T-4300, whose pages it describes.

## Done when

- `flai test` passes on the task's paths: `markdown` and `design-routes`.
- `flai check --strict` in the worktree reports no `docs.unstarted-story` on these files.
- The runbook section covers the four points criterion 5 names.

## Notes
