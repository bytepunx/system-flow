---
id: T-4003
type: task
nature: feature
title: Describe the harness test in the user guide, the command reference, and the named harness section of the CLI design
status: done
parent: S-0946
owner: alex
created: 2026-12-11T19:13:27Z
updated: 2026-12-12T08:13:53Z
transitions:
  - to: ready
    at: 2026-12-12T08:12:59Z
    by: agent-S-0946
  - to: in-progress
    at: 2026-12-12T08:12:59Z
    by: agent-S-0946
  - to: done
    at: 2026-12-12T08:13:53Z
    by: agent-S-0946
stream: S-0946
tags: [cli]
touches: [docs/users/flai.md, design/system/flai-cli.md]
after: [T-4001, T-4002]
usage:
  source: log
  seconds: 54
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 24
      output: 9012
      cache_read: 1615557
      cache_write: 82076
      cost: 1.005
---
# T-4003 Describe the harness test in the user guide, the command reference, and the named harness section of the CLI design

## Work

Describe `flai serve agent harness test` and its checks in `docs/users/flai.md`, regenerate `docs/users/flai-reference.md` with `make flai-reference`, and list the checks and `settings.harness_test` in the named harness section of `design/system/flai-cli.md`. Waits for T-4001 and T-4002, whose command and method it describes.

## Done when

The reference and markdown tiers pass under `flai test` on the changed docs, and the story's last criterion is met.

## Notes
