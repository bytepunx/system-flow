---
id: T-4459
type: task
nature: improvement
title: The dashboard design and user guide state the link rule, and the epic's inventory is checked against the code
status: done
parent: S-1048
owner: alex
created: 2026-12-23T05:55:05Z
updated: 2026-12-30T06:36:16Z
transitions:
  - to: ready
    at: 2026-12-30T06:33:51Z
    by: agent-S-1048
  - to: in-progress
    at: 2026-12-30T06:33:51Z
    by: agent-S-1048
  - to: done
    at: 2026-12-30T06:36:16Z
    by: agent-S-1048
stream: S-1048
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4457, T-4458]
usage:
  source: log
  seconds: 145
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 22
      output: 21966
      cache_read: 894078
      cache_write: 144570
      cost: 0.1421
    - model: claude-opus-5-5
      input: 236
      output: 12093
      cache_read: 3262808
      cache_write: 81717
      cost: 1.4572
---
# T-4459 The dashboard design and user guide state the link rule, and the epic's inventory is checked against the code

## Work

Criteria 4 and 5. It waits for T-4457 and T-4458, since the design names the route and the component they make.

- `design/system/flaiover-dashboard.md`: a section `### Links to artifact IDs` under `## Internal structure`, with the rule, the kinds and their targets, `IdLink`, and the `/go` route; and a row for `/go/[id]` in the API table under `## API (S-0011)`, which `lib/server/design-routes.test.ts` reads. Later stories of E-0044 add their own paragraphs under the new section, so write none for them.
- `docs/users/flaiover.md`: one paragraph saying that IDs are links, and which stay text.
- Sweep `flaiover/src` for IDs still drawn as plain text that no table of E-0044's inventory lists. S-1082, S-1083, and S-1084 already hold what the planner's explorer found on 2026-12-29, the assistant's chat and the review page's `Waits on` among them, so leave those out. An item's title in a list or a heading stays text. Add each find to the epic's Notes with `flai edit`, under the table it belongs to, or say on a thread on E-0044 why it stays text.

## Done when

- The design section, the API row, and the user guide paragraph are written, and `flai test` on the two documents passes, `design-routes` included.
- The epic's Notes, or a thread on it, record every find of the sweep.

## Notes

Drafted by planner-E-0044.
