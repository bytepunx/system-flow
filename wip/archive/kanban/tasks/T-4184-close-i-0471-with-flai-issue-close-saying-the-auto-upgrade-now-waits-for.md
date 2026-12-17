---
id: T-4184
type: task
nature: improvement
title: Close I-0471 with flai issue close, saying the auto-upgrade now waits for publication and resolves its thread once installed
status: done
parent: S-0990
owner: alex
created: 2026-12-17T08:32:40Z
updated: 2026-12-17T13:44:38Z
transitions:
  - to: ready
    at: 2026-12-17T13:44:34Z
    by: agent-S-0990
  - to: in-progress
    at: 2026-12-17T13:44:34Z
    by: agent-S-0990
  - to: done
    at: 2026-12-17T13:44:38Z
    by: agent-S-0990
stream: S-0990
tags: [flai, docs]
touches: [design/issues/I-0471-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md, design/issues/summary.md]
after: [T-4179, T-4183, T-4181]
usage:
  source: log
  seconds: 4
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 1387
      cache_read: 283206
      cache_write: 15892
      cost: 0.1847
---
# T-4184 Close I-0471 with flai issue close, saying the auto-upgrade now waits for publication and resolves its thread once installed

## Work

Waits for T-4179, T-4183, and T-4181, the fix, its thread resolution, and the documents: the reason names what they changed.

Run `flai issue close I-0471 --reason "<reason>"`, which writes the issue and regenerates `design/issues/summary.md`. The reason says that `flai serve` asks `flai host` only for a published release, so the host catches up on the first look after publication rather than 15 minutes after a refusal, that it resolves its upgrade threads once their release is installed, and names the new ADR and the tests that reproduce the cause.

## Done when

- I-0471 is closed with that reason, and `design/issues/summary.md` no longer lists it.
- Criterion 2 of S-0990 is met.

## Notes
