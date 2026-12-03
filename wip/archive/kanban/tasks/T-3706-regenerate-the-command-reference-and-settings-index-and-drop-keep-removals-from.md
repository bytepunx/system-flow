---
id: T-3706
type: task
nature: improvement
title: Regenerate the command reference and settings index, and drop keep_removals from this project's manifest
status: done
parent: S-0868
owner: alex
created: 2026-12-03T22:43:06Z
updated: 2026-12-03T23:14:41Z
transitions:
  - to: ready
    at: 2026-12-03T23:14:14Z
    by: agent-S-0868
  - to: in-progress
    at: 2026-12-03T23:14:14Z
    by: agent-S-0868
  - to: done
    at: 2026-12-03T23:14:41Z
    by: agent-S-0868
stream: S-0868
tags: []
touches: [docs/users/flai-reference.md, docs/operators/settings.md, system-flow.yaml]
after: [T-3703, T-3704, T-3705]
usage:
  source: log
  seconds: 27
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 17
      output: 4360
      cache_read: 1236092
      cache_write: 34104
      cost: 0.5246
---
# T-3706 Regenerate the command reference and settings index, and drop keep_removals from this project's manifest

## Work

Run `make flai-reference` so `docs/users/flai-reference.md` and the flag index in `docs/operators/settings.md` lose `flai stream restore`, `--keep-removal`, and `--reason`; take the `keep_removals` row out of the settings index's manifest part; and remove `keep_removals: true` from this repository's `system-flow.yaml` permissions. Waits for the Go tasks, whose flags it reads, and the docs tasks, so the settings index is written once.

## Done when

- `TestReferenceIsCurrent`, `TestFlagIndexIsCurrent`, and `TestSettingsIndex` pass through `flai test` on the two docs.

## Notes
