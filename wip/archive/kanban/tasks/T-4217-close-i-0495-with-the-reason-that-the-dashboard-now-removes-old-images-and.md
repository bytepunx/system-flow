---
id: T-4217
type: task
nature: improvement
title: Close I-0495 with the reason that the dashboard now removes old images and cache folders and a held port stays in a shell for root
status: done
parent: S-0983
owner: alex
created: 2026-12-17T08:37:26Z
updated: 2026-12-17T17:32:40Z
transitions:
  - to: ready
    at: 2026-12-17T17:32:35Z
    by: agent-S-0983
  - to: in-progress
    at: 2026-12-17T17:32:35Z
    by: agent-S-0983
  - to: done
    at: 2026-12-17T17:32:40Z
    by: agent-S-0983
stream: S-0983
tags: [dashboard]
touches: [design/issues/I-0495-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md, design/issues/summary.md]
after: [T-4215]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 6
      output: 2211
      cache_read: 339004
      cache_write: 14788
      cost: 0.1976
---
# T-4217 Close I-0495 with the reason that the dashboard now removes old images and cache folders and a held port stays in a shell for root

## Work

Close I-0495 with `flai issue close I-0495 --reason`, for S-0983's second criterion. It waits for T-4215, whose documents the reason points to.

The reason says that `flai host prune` and the Host page's Clean up panel remove old flaiover and agent images and finished stories' cache folders. It also says that the Host page shows a held dashboard port and its holder, and that freeing the port stays in a shell because it needs root, as the shell list in `docs/operators/index.md` now says. Name T-4207's ADR.

## Done when

- I-0495 is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
