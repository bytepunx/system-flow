---
id: T-4526
type: task
nature: improvement
title: The CLI and strategic-agents designs say who owns a thread and that any reply wakes it, and I-0515 is closed or bumped
status: done
parent: S-1063
owner: alex
created: 2026-12-24T17:20:16Z
updated: 2026-12-29T11:13:02Z
transitions:
  - to: ready
    at: 2026-12-29T11:07:08Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T11:07:08Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T11:13:02Z
    by: agent-S-1063
stream: S-1063
tags: [cli]
touches: [design/system/flai-cli.md, design/system/strategic-agents.md, design/issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md, design/issues/summary.md, flai/internal/harness/harness.go]
after: [T-4522, T-4523, T-4524, T-4525, T-4556, T-4558]
usage:
  source: log
  seconds: 354
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 190
      output: 30237
      cache_read: 4595652
      cache_write: 323808
      cost: 3.2549
---
# T-4526 The CLI and strategic-agents designs say who owns a thread and that any reply wakes it, and I-0515 is closed or bumped

## Work

Criterion 5. It waits for the four owner tasks, so that it describes what they built.

- `design/system/flai-cli.md` § The events wait_for_events and inbox report: who owns a thread, and that any reply by another wakes the owner, once.
- `design/system/strategic-agents.md`: the planner's start on a reply to its thread, under § The planner › Planning again. The orchestrator's `thread:TH-nnnn` reason goes under its § How it runs.
- Close I-0515 with `flai issue` when T-4522 settles it, or bump it naming what is left. `design/issues/summary.md` follows.

## Done when

- Both designs describe the behaviour in the present tense, with no forward reference to unstarted stories.
- I-0515 is closed or bumped through flai.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0045.
