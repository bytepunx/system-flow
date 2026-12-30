---
id: T-4696
type: task
nature: improvement
title: The dashboard design says a search snippet's word at a cut end stays text
status: done
parent: S-1050
owner: alex
created: 2026-12-30T09:36:53Z
updated: 2026-12-30T09:37:16Z
transitions:
  - to: ready
    at: 2026-12-30T09:36:56Z
    by: agent-S-1050
  - to: in-progress
    at: 2026-12-30T09:37:09Z
    by: agent-S-1050
  - to: done
    at: 2026-12-30T09:37:16Z
    by: agent-S-1050
stream: S-1050
tags: []
touches: [design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 725
      cache_read: 289775
      cache_write: 6298
      cost: 0.1162
---
# T-4696 The dashboard design says a search snippet's word at a cut end stays text

## Work

The verifier found that T-4463's rule for the search snippet, which keeps the word at a cut end (`…`) as text, is not in the design. Add a paragraph saying so under Links to artifact IDs in `design/system/flaiover-dashboard.md`, written as its own paragraph so sibling stories' edits merge. It waits for T-4463, whose behaviour it describes.

## Done when

- `design/system/flaiover-dashboard.md` § Links to artifact IDs says a snippet's word at a cut end stays text, and why.
- `flai test` on the file passes.

## Notes

Found by the verifier's review at c1b5b21.
