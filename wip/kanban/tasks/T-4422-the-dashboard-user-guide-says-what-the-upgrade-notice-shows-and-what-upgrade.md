---
id: T-4422
type: task
nature: improvement
title: The dashboard user guide says what the upgrade notice shows and what Upgrade flai does
status: done
parent: S-1038
owner: alex
created: 2026-12-23T03:57:41Z
updated: 2026-12-24T18:45:04Z
transitions:
  - to: ready
    at: 2026-12-24T18:38:43Z
    by: agent-S-1038
  - to: in-progress
    at: 2026-12-24T18:38:46Z
    by: agent-S-1038
  - to: done
    at: 2026-12-24T18:45:04Z
    by: agent-S-1038
stream: S-1038
tags: [docs]
touches: [docs/users/flaiover.md, design/system/flaiover-dashboard.md]
after: [T-4419, T-4420, T-4421]
usage:
  source: log
  seconds: 378
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 336
      output: 36073
      cache_read: 6790678
      cache_write: 172308
      cost: 3.1559
---
# T-4422 The dashboard user guide says what the upgrade notice shows and what Upgrade flai does

## Work

Criterion 5, docs. It waits for T-4419, T-4420, and T-4421, whose pages it describes.

- `docs/users/flaiover.md`: where it tells the operator to upgrade flai on the host from a page, say the page shows **Upgrade flai**, which follows the upgrade and then offers **Reload**. Say that the charts page edits a forecast in place.

## Done when

- The guide says what the pages do.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
