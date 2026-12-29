---
id: T-4536
type: task
nature: improvement
title: work-management.md and its template copy have the story's agent check a criterion's failure-path tests before it ticks it
status: done
parent: S-1065
owner: alex
created: 2026-12-24T17:22:22Z
updated: 2026-12-29T02:19:37Z
transitions:
  - to: ready
    at: 2026-12-29T02:05:59Z
    by: agent-S-1065
  - to: in-progress
    at: 2026-12-29T02:05:59Z
    by: agent-S-1065
  - to: done
    at: 2026-12-29T02:19:37Z
    by: agent-S-1065
stream: S-1065
tags: [conventions, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md]
usage:
  source: log
  seconds: 818
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 143
      output: 2673
      cache_read: 1069710
      cache_write: 39374
      cost: 0.583
---
# T-4536 work-management.md and its template copy have the story's agent check a criterion's failure-path tests before it ticks it

## Work

Criterion 3, the story agent's part. It waits for nothing and shares no path with the other convention tasks.

- In `design/conventions/work-management.md` § Rules, add a bullet of its own. Before the story's agent ticks a criterion, it checks that the tests for it cover its failure paths as `code-quality.md` lists them. It adds the missing ones before it ticks.
- Write the same text in `template/root/design/conventions/work-management.md`. Keep it in its own bullet, since S-1062, S-1064, and S-1067 change this file too.

## Done when

- Both copies say the same, and `flai check --strict` and the markdown lint pass on them.

## Notes

Drafted by planner-E-0045.
