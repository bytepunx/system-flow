---
id: T-4039
type: task
nature: feature
title: List the assistant's host methods, its notice, and its host action in the dashboard design and the settings index
status: done
parent: S-0954
owner: alex
created: 2026-12-11T19:16:31Z
updated: 2026-12-13T02:29:53Z
transitions:
  - to: ready
    at: 2026-12-13T01:20:54Z
    by: agent-S-0954
  - to: in-progress
    at: 2026-12-13T02:28:01Z
    by: agent-S-0954
  - to: done
    at: 2026-12-13T02:29:53Z
    by: agent-S-0954
stream: S-0954
tags: [cli]
touches: [design/system/flaiover-dashboard.md, docs/operators/settings.md, design/system/strategic-agents.md]
after: [T-4038, T-4061]
usage:
  source: log
  seconds: 112
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 425
      output: 6687
      cache_read: 993614
      cache_write: 68617
      cost: 0.7296
---
# T-4039 List the assistant's host methods, its notice, and its host action in the dashboard design and the settings index

## Work

List `assistant.list`, `get`, `send`, `read`, and `delete` and the `assistant` notice in the host API section of `design/system/flaiover-dashboard.md`, linking ADR-0374; make sure the `assistant` host action and what it allows are in `docs/operators/settings.md`; and say in `design/system/strategic-agents.md` § The assistant that the dashboard reaches it through these methods and notice. Waits for T-4038 and T-4061, whose methods and notice it describes as built.

## Done when

The `settings-index`, `design-routes`, and markdown tiers pass under `flai test` on the documents, and the story's last criterion is met.

## Notes
