---
id: T-4468
type: task
nature: improvement
title: The dashboard design and the markdown tech page name the ID rule
status: done
parent: S-1051
owner: alex
created: 2026-12-23T05:55:57Z
updated: 2026-12-30T09:01:14Z
transitions:
  - to: ready
    at: 2026-12-30T09:00:37Z
    by: agent-S-1051
  - to: in-progress
    at: 2026-12-30T09:00:37Z
    by: agent-S-1051
  - to: done
    at: 2026-12-30T09:01:14Z
    by: agent-S-1051
stream: S-1051
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, design/tech/markdown.md]
after: [T-4465, T-4466]
usage:
  source: log
  seconds: 37
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 2666
      cache_read: 855791
      cache_write: 27366
      cost: 0.4214
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 19
          cache_read: 136449
          cache_write: 24052
          cost: 0.2026
---
# T-4468 The dashboard design and the markdown tech page name the ID rule

## Work

Criterion 5. It waits for T-4465 and T-4466, since it describes what they built.

- One paragraph, `Markdown`, under `### Links to artifact IDs` in `design/system/flaiover-dashboard.md`: the core rule, what it skips, and the front matter values. Change no other paragraph of the section.
- `design/tech/markdown.md` names the rule beside `log_links`, which it does not name today, so it says in one sentence what each links and what both skip.

## Done when

- Both are written and `flai test` on the two documents passes.

## Notes

Drafted by planner-E-0044. planner-S-1051 reworded the second item of Work, as approved on TH-1733.
