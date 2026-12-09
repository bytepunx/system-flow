---
id: T-3832
type: task
nature: improvement
title: Say in the operator and user guides and in flai-cli.md that the host configuration is written 0600
status: done
parent: S-0908
owner: alex
created: 2026-12-09T05:05:08Z
updated: 2026-12-09T05:22:33Z
transitions:
  - to: ready
    at: 2026-12-09T05:22:06Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T05:22:06Z
    by: system-flow
  - to: done
    at: 2026-12-09T05:22:33Z
    by: agent-S-0908
stream: S-0908
tags: [docs, design]
touches: [docs/operators/settings.md, docs/users/flai.md, design/system/flai-cli.md]
after: [T-3830]
usage:
  source: log
  seconds: 27
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 628
      cache_read: 364860
      cache_write: 9916
      cost: 0.1649
---
# T-3832 Say in the operator and user guides and in flai-cli.md that the host configuration is written 0600

## Work

State the configuration file's mode where the file is described, in the words T-3830's code settles:

- `docs/operators/settings.md`, `## flai configuration`: `~/.flai/config.json` is written mode 0600, since `notify.url` may carry a webhook's secret, and a file found group- or other-readable is narrowed to 0600 when flai reads it.
- `docs/users/flai.md`, `## Configuration`: the same, in one sentence.
- `design/system/flai-cli.md`, the paragraph on `~/.flai/config.json` near its top: the same, naming I-0417.

Waits for T-3830, so the documents describe what `Save` and `Load` do once it is done, including whether the operator kept `Load`'s narrowing.

## Done when

- The three documents say the configuration is written 0600, and what flai does with a file found readable by others, as the code does it.
- `flai check --strict` and the markdown lint are clean on the three files.

## Notes
