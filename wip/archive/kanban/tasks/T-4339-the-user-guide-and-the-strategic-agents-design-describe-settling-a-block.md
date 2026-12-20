---
id: T-4339
type: task
nature: feature
title: The user guide and the strategic agents design describe settling a block
status: done
parent: S-1021
owner: alex
created: 2026-12-19T19:44:21Z
updated: 2026-12-20T07:01:16Z
transitions:
  - to: ready
    at: 2026-12-20T06:57:41Z
    by: agent-S-1021
  - to: in-progress
    at: 2026-12-20T06:57:41Z
    by: agent-S-1021
  - to: done
    at: 2026-12-20T07:01:16Z
    by: agent-S-1021
stream: S-1021
tags: [cli, template]
touches: [docs/users/flai.md, design/system/strategic-agents.md, design/system/template.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/flaiover-dashboard.md]
after: [T-4338]
usage:
  source: log
  seconds: 215
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 48
      output: 17323
      cache_read: 3115518
      cache_write: 154365
      cost: 1.8351
---
# T-4339 The user guide and the strategic agents design describe settling a block

## Work

Add `Settling a block` under `Upgrade to a newer template` in `docs/users/flai.md`, with `flai upgrade block`'s three actions; and say in the merger's section of `design/system/strategic-agents.md` how it answers a block's conversation and when `flai serve` resumes it. Write each in its own subsection, apart from the other stories of E-0042. It waits for T-4336, T-4337, and T-4338: it describes them as built.

## Done when

Both documents describe the block actions and the merger's replies as built, each in its own subsection.

## Notes
