---
id: T-4471
type: task
nature: improvement
title: The dashboard design says how a board card holds a second link
status: done
parent: S-1052
owner: alex
created: 2026-12-23T05:56:11Z
updated: 2026-12-30T10:53:05Z
transitions:
  - to: ready
    at: 2026-12-30T10:41:18Z
    by: agent-S-1052
  - to: in-progress
    at: 2026-12-30T10:41:18Z
    by: agent-S-1052
  - to: done
    at: 2026-12-30T10:53:05Z
    by: agent-S-1052
stream: S-1052
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4467]
usage:
  source: log
  seconds: 707
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 71
      output: 7619
      cache_read: 1348473
      cache_write: 30396
      cost: 0.6135
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 20
          cache_read: 159168
          cache_write: 18702
          cost: 0.2243
---
# T-4471 The dashboard design says how a board card holds a second link

## Work

Criterion 8. It waits for T-4467, since it describes the card's layout that task builds.

- One paragraph, `Board cards`, under `### Links to artifact IDs` in `design/system/flaiover-dashboard.md`: the stretched card link, the inner links above it, and the keyboard order. Change no other paragraph of the section.
- Correct "The card is one link, so the IDs on it are not" in the same document's paragraph on a held story, and "The whole card is one link to the item, so the parent ID is not a link of its own" in the Board section of `docs/users/flaiover.md`.

## Done when

- The paragraph is written, neither document says the card is one link, and `flai test` on both documents passes.

## Notes

Drafted by planner-E-0044.

Changed by planner-S-1052 on 2026-12-29, as approved on TH-1734: the two sentences to correct.
