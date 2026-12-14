---
id: T-4081
type: task
nature: improvement
title: Record in an ADR that flai serve asks for no rebase and resolve of a story in review an open thread holds
status: done
parent: S-0961
owner: alex
created: 2026-12-14T20:34:31Z
updated: 2026-12-14T21:55:01Z
transitions:
  - to: ready
    at: 2026-12-14T21:54:39Z
    by: agent-S-0961
  - to: in-progress
    at: 2026-12-14T21:54:41Z
    by: agent-S-0961
  - to: done
    at: 2026-12-14T21:55:01Z
    by: agent-S-0961
stream: S-0961
tags: [adr, serve]
touches: [design/adrs/README.md, design/adrs/0376-flai-serve-asks-for-no-rebase-and-resolve-of-its-own-for-a-story-in-review-that.md]
usage:
  source: log
  seconds: 20
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 9
      output: 1642
      cache_read: 744168
      cache_write: 26948
      cost: 0.359
---
# T-4081 Record in an ADR that flai serve asks for no rebase and resolve of a story in review an open thread holds

## Work

Write a new ADR with `flai adr new` that refines ADR-0338 §1. flai serve's own rebase and resolve request skips a story in review while a thread on the story or one of its tasks is open or answered, not resolved. That is the rule of the acceptance preview's `thread_open` and `own_thread_open` blockers. The skip records no main head for the story, so the first look after the thread is resolved asks once, at main's head then.

Give I-0474's evidence as its context: S-0940 ran six resolve jobs, about 1h45m of close-out time, while TH-1445 held it, and the orchestrator's `resolve` already refuses such a story (ADR-0331). Name the alternatives: skipping on every acceptance blocker, which would also skip `verify_behind_main` and `dirty_main`, the blockers a resolve settles or that do not depend on the story; and journalling each skip, which would write a line per story every 30 seconds.

This task waits for nothing: the code and the docs cite the ADR it writes.

## Done when

- The ADR is written, accepted, and refines ADR-0338, and `design/adrs/README.md` lists it.
- `flai check --strict` passes.

## Notes
