---
id: T-3904
type: task
nature: improvement
title: Close I-0419 with the reason that names the fix
status: done
parent: S-0916
owner: alex
created: 2026-12-09T05:10:33Z
updated: 2026-12-10T02:02:58Z
transitions:
  - to: ready
    at: 2026-12-10T02:02:50Z
    by: agent-S-0916
  - to: in-progress
    at: 2026-12-10T02:02:50Z
    by: agent-S-0916
  - to: done
    at: 2026-12-10T02:02:58Z
    by: agent-S-0916
stream: S-0916
tags: [issues]
touches: [design/issues/I-0419-flai-check-finds-issues-summary-outside-the-story-at-close-out.md, design/issues/summary.md]
after: [T-3902, T-3903]
usage:
  source: log
  seconds: 8
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 9
      output: 2022
      cache_read: 576705
      cache_write: 23301
      cost: 0.3121
---
# T-3904 Close I-0419 with the reason that names the fix

## Work

Close the issue the story remediates, as its second criterion asks. It waits for T-3902 and T-3903: it closes the issue once the fix and its record are in.

Run `flai issue close I-0419 --reason "<reason>"`. The reason names the ADR, and what `flai accept` now does: it writes the generated files again before it commits. It also names the test that reproduces S-0850's instance. The command writes the issue file and `design/issues/summary.md`.

## Done when

- I-0419 is closed, with that reason.
- `flai check --strict` finds no `issues.summary`.

## Notes
