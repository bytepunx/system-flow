---
id: T-3988
type: task
nature: feature
title: Describe named harnesses in the settings index, the user guide, the command reference, and the CLI design
status: done
parent: S-0943
owner: alex
created: 2026-12-11T19:12:04Z
updated: 2026-12-11T21:25:34Z
transitions:
  - to: ready
    at: 2026-12-11T21:21:21Z
    by: agent-S-0943
  - to: in-progress
    at: 2026-12-11T21:21:21Z
    by: agent-S-0943
  - to: done
    at: 2026-12-11T21:25:34Z
    by: agent-S-0943
stream: S-0943
tags: [cli]
touches: [docs/operators/settings.md, docs/users/flai.md, design/system/flai-cli.md]
after: [T-3986, T-3987]
usage:
  source: log
  seconds: 253
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 68
      output: 30431
      cache_read: 4177752
      cache_write: 193792
      cost: 2.5839
---
# T-3988 Describe named harnesses in the settings index, the user guide, the command reference, and the CLI design

## Work

Add the new host configuration keys (`type`, `enabled`, a harness keyed by name) to `docs/operators/settings.md`; describe the subcommands in `docs/users/flai.md`; regenerate `docs/users/flai-reference.md` with `make flai-reference`; and give `design/system/flai-cli.md` a section on named harnesses, linking the ADR of T-3984. Waits for T-3986 and T-3987, whose commands and methods it describes.

## Done when

`flai test` passes on the changed docs, the `settings-index` tier among them, and each criterion of the story that names a document is met.

## Notes
