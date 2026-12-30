---
id: T-4462
type: task
nature: improvement
title: The dashboard design says which free text renderers link artifact IDs
status: done
parent: S-1049
owner: alex
created: 2026-12-23T05:55:23Z
updated: 2026-12-30T08:17:30Z
transitions:
  - to: ready
    at: 2026-12-30T08:17:02Z
    by: agent-S-1049
  - to: in-progress
    at: 2026-12-30T08:17:03Z
    by: agent-S-1049
  - to: done
    at: 2026-12-30T08:17:30Z
    by: agent-S-1049
stream: S-1049
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md]
after: [T-4460, T-4461]
usage:
  source: log
  seconds: 27
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 33
      output: 906
      cache_read: 647518
      cache_write: 8202
      cost: 0.2087
---
# T-4462 The dashboard design says which free text renderers link artifact IDs

## Work

Criterion 5. It waits for T-4460 and T-4461, since it describes what they built.

- One paragraph, `Free text`, under `### Links to artifact IDs` in `design/system/flaiover-dashboard.md`, naming `LogText`, `DismissibleNotice`, and `reasonParts`, and the order of their splits, and saying that a page draws any text of flai's through one of them. Change no other paragraph of the section.

## Done when

- The paragraph is written and `flai test` on the document passes.

## Notes

Drafted by planner-E-0044.
