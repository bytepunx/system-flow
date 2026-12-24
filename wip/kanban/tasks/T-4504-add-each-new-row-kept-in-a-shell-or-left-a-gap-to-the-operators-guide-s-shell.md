---
id: T-4504
type: task
nature: remediation
title: Add each new row kept in a shell or left a gap to the operators guide's shell list, and record an issue for each step no Place fits
status: done
parent: S-1058
owner: alex
created: 2026-12-24T04:26:23Z
updated: 2026-12-24T16:24:02Z
transitions:
  - to: ready
    at: 2026-12-24T16:23:24Z
    by: agent-S-1058
  - to: in-progress
    at: 2026-12-24T16:23:24Z
    by: agent-S-1058
  - to: done
    at: 2026-12-24T16:24:02Z
    by: agent-S-1058
stream: S-1058
tags: [docs]
touches: [docs/operators/index.md, design/issues/summary.md, design/system/flaiover-dashboard.md]
after: [T-4503]
usage:
  source: log
  seconds: 38
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 13
      output: 6030
      cache_read: 1196191
      cache_write: 44201
      cost: 0.7135
---
# T-4504 Add each new row kept in a shell or left a gap to the operators guide's shell list, and record an issue for each step no Place fits

## Work

For each row T-4503 settled as kept in a shell, add a row to `docs/operators/index.md` § What you still do in a shell with the reason and the decision behind it, as ADR-0385 § 5 asks. For each row settled as a gap, add or extend the row of the open issue that records it. For each step the settlement found no Place for, record an issue with `flai issue new`, and name it in its row.

Add rows of your own. Rewrite none of the "Gap until S-nnnn" rows: S-1059 rewords those. Write each gap as "Gap: I-nnnn", and name an E-0043 story only as "S-nnnn adds…", never "until S-nnnn", as the documentation convention's project additions ask.

It waits for T-4503 because the Places it writes are the ones that thread settles.

## Done when

- Every row settled as the shell or a gap has a row in the shell list with its reason or its open issue.
- Each issue recorded is named in its row, and `design/issues/summary.md` lists it.
- `flai check --strict` and the markdown lint pass on `docs/operators/index.md`.

## Notes
