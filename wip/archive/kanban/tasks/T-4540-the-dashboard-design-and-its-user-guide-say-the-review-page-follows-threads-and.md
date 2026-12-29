---
id: T-4540
type: task
nature: improvement
title: The dashboard design and its user guide say the review page follows threads and edits as they happen
status: done
parent: S-1066
owner: alex
created: 2026-12-24T17:23:09Z
updated: 2026-12-29T07:53:00Z
transitions:
  - to: ready
    at: 2026-12-29T07:52:01Z
    by: agent-S-1066
  - to: in-progress
    at: 2026-12-29T07:52:02Z
    by: agent-S-1066
  - to: done
    at: 2026-12-29T07:53:00Z
    by: agent-S-1066
stream: S-1066
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4539]
usage:
  source: log
  seconds: 58
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 4720
      cache_read: 2399094
      cache_write: 28427
      cost: 0.7748
---
# T-4540 The dashboard design and its user guide say the review page follows threads and edits as they happen

## Work

Criterion 5. It waits for T-4539, so that it describes what the story built.

- `design/system/flaiover-dashboard.md`: in the review page's section, which events it follows and what it reads again, and Reply and Resolve on a blocking thread.
- `docs/users/flaiover.md`: that the review page shows blockers as they are, with no reload, and that a blocking thread can be resolved there.

## Done when

- Both documents describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass. The `design-routes` test passes.

## Notes

Drafted by planner-E-0045.
