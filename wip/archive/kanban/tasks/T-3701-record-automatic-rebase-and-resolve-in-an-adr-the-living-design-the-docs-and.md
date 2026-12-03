---
id: T-3701
type: task
nature: feature
title: Record automatic rebase and resolve in an ADR, the living design, the docs, and the changelogs
status: done
parent: S-0867
owner: alex
created: 2026-12-03T20:51:26Z
updated: 2026-12-03T21:34:20Z
transitions:
  - to: ready
    at: 2026-12-03T20:52:10Z
    by: agent-S-0867
  - to: in-progress
    at: 2026-12-03T21:30:35Z
    by: agent-S-0867
  - to: done
    at: 2026-12-03T21:34:20Z
    by: agent-S-0867
stream: S-0867
tags: []
touches: [design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, design/adrs/README.md, template/CHANGELOG.md, design/adrs/0338-flai-serve-asks-for-rebase-and-resolve-on-its-own-for-each-story-in-review.md]
after: [T-3697, T-3698, T-3699, T-3700]
usage:
  source: log
  seconds: 225
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 71
      output: 23343
      cache_read: 4808060
      cache_write: 188193
      cost: 2.5019
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 17145
          cache_write: 513
          cost: 0.0058
---
# T-3701 Record automatic rebase and resolve in an ADR, the living design, the docs, and the changelogs

## Work

An ADR, through `flai adr new --commit`, records that flai serve asks for rebase and resolve on its own for a review story behind main, that a resolve job's close-out judges main's new paths by the acceptance's overlap rule, and that the card shows the step; it refines ADR-0313 and ADR-0330. `design/system/flai-cli.md` (the close-out job) and `design/system/flaiover-dashboard.md` (the `/board` and `/review/:id` rows) say so; `docs/users/flai.md` says the button is no longer needed for a story behind main; the changelogs gain lines under `## Unreleased`. It waits for every other task, whose behaviour it records: last layer.

## Done when

- The ADR is committed and the documents name it; `flai check --strict` on the story is clean.

## Notes
