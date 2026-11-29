---
id: T-3678
type: task
nature: improvement
title: Add flai's built-in shared set to Repo.SharedClaims, so a project with no claims.shared gets no hold, wip.overlap, or grown-claim message on the issues folder or the ADR index
status: done
parent: S-0863
owner: alex
created: 2026-11-29T08:52:22Z
updated: 2026-11-29T09:28:46Z
transitions:
  - to: ready
    at: 2026-11-29T08:54:43Z
    by: agent-S-0863
  - to: in-progress
    at: 2026-11-29T08:59:36Z
    by: agent-S-0863
  - to: done
    at: 2026-11-29T09:28:46Z
    by: agent-S-0863
stream: S-0863
tags: [flai, go]
touches: [flai/internal/manifest/shared.go, flai/internal/manifest/shared_test.go, flai/internal/workitem/hold.go, flai/internal/workitem/hold_test.go, flai/internal/itemedit/claim_test.go, flai/internal/check/items_test.go, flai/cmd/shared.go, docs/users/flai.md, docs/users/flai-reference.md, flai/internal/mcpserver/shared.go]
after: [T-3677]
usage:
  source: log
  seconds: 1750
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 71
      output: 378
      cache_read: 2753488
      cache_write: 388701
      cost: 1.2215
---
# T-3678 Add flai's built-in shared set to Repo.SharedClaims, so a project with no claims.shared gets no hold, wip.overlap, or grown-claim message on the issues folder or the ADR index

## Work

Reproduce I-0432 first. Write tests with a manifest that has no `claims.shared` and two open stories whose claims both name `design/issues/summary.md`, and two whose claims both name one issue file under `design/issues/`:

- `flai/internal/workitem/hold_test.go`: the ready story is held on overlap today.
- `flai/internal/check/items_test.go`: `wip.overlap` reports the pair today.
- `flai/internal/itemedit/claim_test.go`: `ClaimWatch.Grown` tells the other story today.

Then add the built-in set in `flai/internal/manifest/shared.go`: the design folder's `issues` folder and `<design>/adrs/README.md`, worked from the manifest's `layout.design`. `workitem` cannot import `issues`, so derive the paths from the layout. Have `Repo.SharedClaims` in `flai/internal/workitem/hold.go` return the manifest's patterns with the built-in set added, in both of its branches. Keep `Claims.Errors` and the lists `flai shared list` and the MCP tool `shared_paths` print to the manifest's own patterns. Cover the set in `flai/internal/manifest/shared_test.go`, with a renamed design folder. The pull hold, `wip.overlap`, the grown claim, the ask about a held story, and the acceptance notice then pass over the set through `Holds.covers` and `Claims.Match`, and the tests above pass.

It waits for T-3677, whose ADR it names in its doc comments.

## Done when

- The three reproducing tests failed before the change and pass after it.
- An overlap outside the built-in set still holds, is still a `wip.overlap`, and is still told.
- `flai test` passes on the changed paths.

## Notes
