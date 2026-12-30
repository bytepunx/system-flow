---
id: T-4477
type: task
nature: improvement
title: The dashboard design says a thread's and a conversation's header are permalinks
status: done
parent: S-1053
owner: alex
created: 2026-12-23T05:56:39Z
updated: 2026-12-30T10:07:36Z
transitions:
  - to: ready
    at: 2026-12-30T10:01:25Z
    by: agent-S-1053
  - to: in-progress
    at: 2026-12-30T10:01:28Z
    by: agent-S-1053
  - to: done
    at: 2026-12-30T10:07:36Z
    by: agent-S-1053
stream: S-1053
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4472]
usage:
  source: log
  seconds: 368
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 16
      output: 5307
      cache_read: 948825
      cache_write: 34193
      cost: 0.5199
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 11
          cache_read: 64867
          cache_write: 18469
          cost: 0.1048
---
# T-4477 The dashboard design says a thread's and a conversation's header are permalinks

## Work

Criterion 8. It waits for T-4472, since it describes the permalinks that task builds.

- One paragraph, `Thread and conversation headers`, under `### Links to artifact IDs` in `design/system/flaiover-dashboard.md`. Change no other paragraph of the section.
- The rows for `/threads` and `/messages` in the design's Views table, and the Threads and Messages sections of `docs/users/flaiover.md`, each say that a link opens the one it names, resolved or closed too.

## Done when

- The paragraph is written and `flai test` on the document passes.
- The two rows and the two sections of the user guide say it, and `flai test` on both documents passes.

## Notes

Drafted by planner-E-0044.

Added by planner-S-1053 on 2026-12-29, approved on TH-1735: the second item of Work and of Done when.
