---
id: T-4080
type: task
nature: remediation
title: Describe the paged Runs tab and the runs page size in the design and user docs
status: done
parent: S-0966
owner: alex
created: 2026-12-14T20:34:28Z
updated: 2026-12-14T22:56:18Z
transitions:
  - to: ready
    at: 2026-12-14T22:54:54Z
    by: agent-S-0966
  - to: in-progress
    at: 2026-12-14T22:54:54Z
    by: agent-S-0966
  - to: done
    at: 2026-12-14T22:56:18Z
    by: agent-S-0966
stream: S-0966
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4077, T-4078]
usage:
  source: log
  seconds: 84
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 18
      output: 7906
      cache_read: 363583
      cache_write: 65370
      cost: 0.0158
    - model: claude-opus-5-5
      input: 41
      output: 11255
      cache_read: 2497566
      cache_write: 100591
      cost: 1.4125
---
# T-4080 Describe the paged Runs tab and the runs page size in the design and user docs

## Work

In `design/system/flaiover-dashboard.md`, write the paged Runs into the Runs row of the table under The layout (S-0947): 25 runs a page by default, `RunsPager` under them, sizes 10, 25, 50, and 100 kept for the session under a key of their own. In The assistant's page (S-0956), its Activity now pages its runs at the runs' size, 25 by default, rather than the activity log's twenty. In `docs/users/flaiover.md`, say under A role's page that Runs shows 25 runs a page with Previous, Next, and Runs a page, and in The assistant's page change the twenty runs a page and its sizes to 25 and 10, 25, 50, or 100.

It waits for T-4077 and T-4078, since it describes what they built.

## Done when

- Both documents give 25 as the default page size of every list of runs, and the sizes offered.
- No line in either still says the assistant shows twenty runs a page.
- The markdown lint passes on both files.

## Notes
