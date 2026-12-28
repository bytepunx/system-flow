---
id: T-4554
type: task
nature: improvement
title: An ADR records that the move to review resolves the answered threads the story's agent opened, all or none with the move
status: done
parent: S-1062
owner: alex
created: 2026-12-28T19:41:38Z
updated: 2026-12-28T20:23:52Z
transitions:
  - to: ready
    at: 2026-12-28T19:50:49Z
    by: agent-S-1062
  - to: in-progress
    at: 2026-12-28T19:50:49Z
    by: agent-S-1062
  - to: done
    at: 2026-12-28T20:23:52Z
    by: agent-S-1062
stream: S-1062
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0403-a-story-s-move-to-review-resolves-each-answered-thread-its-agent-opened-on-it.md]
usage:
  source: log
  seconds: 1983
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 118
      output: 9315
      cache_read: 1744984
      cache_write: 101215
      cost: 1.1186
---
# T-4554 An ADR records that the move to review resolves the answered threads the story's agent opened, all or none with the move

## Work

The decision under criteria 2, 3, and 5. It waits for nothing, and shares no path with the other tasks of its layer. flai's other resolves each have an ADR: ADR-0109 for an archive, ADR-0365 for a cancellation, ADR-0377 for a finished item. This one is on an item still being worked, so it needs its own.

- Write one ADR with `flai adr new`, with `--refines` on ADR-0365. It records:
  - which thread counts as answered: the story's agent opened it on the story, a task of it, or its narrative, and its last entry is someone else's answer or a confirmation
  - what is left open: a further question by the agent, a pending recommendation, another opener's thread, and a thread whose last entry is a notice of flai's own
  - that the move from in-progress to review resolves the answered ones, all or none with the move, and is refused naming the thread when a resolve fails
- Give the alternatives and why each was not taken: refusing the move until the agent resolves them, and leaving the threads to the acceptance, which D-0756 says an open thread holds.
- Accept it with `flai adr accept`. Its own file widens this task's touches when it is committed. Its number is not known yet.

## Done when

- The ADR is accepted through flai, and the generated index `design/adrs/README.md` lists it.
- `flai check --strict` and the markdown lint pass on it.

## Notes

Drafted by planner-S-1062.
