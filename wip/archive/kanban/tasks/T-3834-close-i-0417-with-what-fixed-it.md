---
id: T-3834
type: task
nature: improvement
title: Close I-0417 with what fixed it
status: done
parent: S-0908
owner: alex
created: 2026-12-09T05:05:13Z
updated: 2026-12-09T05:22:43Z
transitions:
  - to: ready
    at: 2026-12-09T05:22:06Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T05:22:07Z
    by: system-flow
  - to: done
    at: 2026-12-09T05:22:43Z
    by: agent-S-0908
stream: S-0908
tags: [issues]
touches: [design/issues/I-0417-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md, design/issues/summary.md]
after: [T-3830]
usage:
  source: log
  seconds: 36
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 8
      output: 1493
      cache_read: 866761
      cache_write: 23555
      cost: 0.3917
---
# T-3834 Close I-0417 with what fixed it

## Work

Run `flai issue close I-0417 --reason "<reason>"`, the reason naming S-0908, that `config.Save` now writes `~/.flai/config.json` mode 0600, what `Load` does with a file found readable by others, and the tests that reproduce it. The command rewrites the issue and `design/issues/summary.md`; edit neither by hand.

Waits for T-3830, whose code the reason describes. It shares no path with T-3832 and can run beside it.

## Done when

- I-0417 is closed, its reason naming what fixed it.
- `flai check --strict` is clean on `design/issues`.

## Notes
