---
id: T-3812
type: task
nature: remediation
title: Show the namespaces kept from review apart on the flaiover Deployments page
status: done
parent: S-0896
owner: alex
created: 2026-12-09T00:34:39Z
updated: 2026-12-09T05:43:58Z
transitions:
  - to: ready
    at: 2026-12-09T05:41:33Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T05:41:33Z
    by: system-flow
  - to: done
    at: 2026-12-09T05:43:58Z
    by: agent-S-0896
stream: S-0896
tags: [kluster, flaiover, sveltekit]
touches: [flaiover/src/lib/server/repo.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, design/system/flaiover-dashboard.md]
after: [T-3810]
usage:
  source: log
  seconds: 145
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 178
      output: 6577
      cache_read: 1436191
      cache_write: 74961
      cost: 0.8659
---
# T-3812 Show the namespaces kept from review apart on the flaiover Deployments page

## Work

The Deployments page's Overview line and its badge read `live` and `holding` from `kluster.deployments`: "N of L story namespaces live for stories in progress: S-…". Once T-3810 counts a namespace kept from review out of `live` and gives it in its own field, the page would show a count that disagrees with the stories it lists, or drop the kept ones unseen. `docs/users/flaiover.md`, which T-3808 rewrites, will describe them on this page.

- Add the kept field to the `KlusterDeployments` type in `flaiover/src/lib/server/repo.ts`, optional, since an older flai on the host sends none.
- In `flaiover/src/routes/ops/deployments/+page.svelte`, keep the badge and the line's count to `live`. Name the kept stories after the line, in the wording T-3803's ADR gives, saying they do not count against the limit.
- Extend `flaiover/src/routes/ops/deployments/deployments.svelte.test.ts` with an answer that holds one counted and one kept namespace.
- Say it in the `/ops/deployments` row of `design/system/flaiover-dashboard.md`.

Waits for T-3810, whose `kluster.deployments` answer gives the kept field this page reads.

## Done when

- The page's test shows a kept namespace named apart and out of the `N of L` count, and an answer without the field shows the page as before.
- `flai test` on the changed paths passes, `flaiover-lint`, `vitest`, `svelte-check`, and `design-routes` included.

## Notes
