---
id: T-4080
type: task
nature: remediation
title: Describe the paged Runs tab and the runs page size in the design and user docs
status: backlog
parent: S-0966
owner: alex
created: 2026-12-14T20:34:28Z
updated: 2026-12-14T20:34:33Z
transitions: []
stream: S-0966
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4077, T-4078]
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
