---
id: T-4169
type: task
nature: improvement
title: Close I-0497 with what fixed it
status: done
parent: S-0989
owner: alex
created: 2026-12-17T08:31:22Z
updated: 2026-12-17T08:52:17Z
transitions:
  - to: ready
    at: 2026-12-17T08:51:49Z
    by: agent-S-0989
  - to: in-progress
    at: 2026-12-17T08:51:49Z
    by: agent-S-0989
  - to: done
    at: 2026-12-17T08:52:17Z
    by: agent-S-0989
stream: S-0989
tags: [flai, issues]
touches: [design/issues/I-0497-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md, design/issues/summary.md]
after: [T-4161]
usage:
  source: log
  seconds: 28
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 2354
      cache_read: 1556794
      cache_write: 39378
      cost: 0.6735
---
# T-4169 Close I-0497 with what fixed it

## Work

Close I-0497 with `flai issue close I-0497 --reason "<reason>"`, the reason saying that `go-test-json` now gives each failure a failing Go test prints as a finding of its own, within `--max`, with the rest counted in the answer's last line, and naming S-0989 and the test T-4161 added. flai regenerates `design/issues/summary.md`.

It waits for T-4161, the fix its reason names. It shares no path with T-4167, so the two run together.

## Done when

- `flai issue show I-0497` gives status closed with that reason.
- `flai check --strict` reports nothing on the issue or the summary.

## Notes
