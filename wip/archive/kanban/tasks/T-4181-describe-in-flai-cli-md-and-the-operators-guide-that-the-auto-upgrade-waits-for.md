---
id: T-4181
type: task
nature: improvement
title: Describe in flai-cli.md and the operators guide that the auto-upgrade waits for publication and resolves its thread once the release is installed
status: done
parent: S-0990
owner: alex
created: 2026-12-17T08:32:22Z
updated: 2026-12-17T13:34:15Z
transitions:
  - to: ready
    at: 2026-12-17T13:20:46Z
    by: agent-S-0990
  - to: in-progress
    at: 2026-12-17T13:20:47Z
    by: agent-S-0990
  - to: done
    at: 2026-12-17T13:34:15Z
    by: agent-S-0990
stream: S-0990
tags: [flai, serve, docs]
touches: [design/system/flai-cli.md, docs/operators/index.md]
after: [T-4177]
usage:
  source: log
  seconds: 808
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 17
      output: 5211
      cache_read: 1064373
      cache_write: 59726
      cost: 0.6943
---
# T-4181 Describe in flai-cli.md and the operators guide that the auto-upgrade waits for publication and resolves its thread once the release is installed

## Work

Waits for T-4177: the two documents say what its ADR decides, and link it. Runs beside the code tasks, since it changes none of their files.

- `design/system/flai-cli.md`, the bullet "It catches up, or asks": a release not yet published is not asked for, and `flai serve` logs that the upgrade waits for it to be published and looks again on the next minute; a refused published release is asked again no sooner than 15 minutes later. Add that on its first look at each project after it starts, `flai serve` resolves its open upgrade threads for a release at or below the flai it runs.
- `docs/operators/index.md`, "Letting flai serve upgrade it": replace "A release tagged but not yet published is refused; it asks again no sooner than 15 minutes later" with the same, and say that the upgrade thread is resolved once its release is installed.

Name no story in backlog or ready on these lines (`docs.unstarted-story`).

## Done when

- Neither document says that a release not yet published waits 15 minutes, and both say the thread is resolved once its release is installed.
- `flai check --strict` and the markdown lint report nothing on either file.

## Notes
