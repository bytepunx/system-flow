---
id: T-4691
type: task
nature: improvement
title: A covered tier the new commits select runs itself while its cover is reused, held by a test on this repository's manifest
status: done
parent: S-1089
owner: agent
created: 2026-12-30T07:51:36Z
updated: 2026-12-30T08:26:28Z
transitions:
  - to: ready
    at: 2026-12-30T08:22:35Z
    by: agent-S-1089
  - to: in-progress
    at: 2026-12-30T08:22:35Z
    by: agent-S-1089
  - to: done
    at: 2026-12-30T08:26:28Z
    by: agent-S-1089
stream: S-1089
tags: [cli]
touches: [flai/internal/verify/story.go, flai/internal/verify/newcommits.go, flai/internal/verify/newcommits_test.go]
after: [T-4690]
usage:
  source: log
  seconds: 233
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 360
      output: 5813
      cache_read: 1149440
      cache_write: 37379
      cost: 0.6466
---
# T-4691 A covered tier the new commits select runs itself while its cover is reused, held by a test on this repository's manifest

## Work

It waits for the rule, which it extends, in the same files.

In this repository the `flaiover` tier covers `design-routes`, whose paths include `design/system/flaiover-dashboard.md`. Two of the three commits of S-1048 that changed documents alone changed that file. With the rule alone, each would still run the whole `flaiover` tier.

This follows the plan thread's recommended answer. If the operator chooses the other one, drop the first item and say so in the narrative's Decisions.

- When the branch's new commits select a tier that another covers, and do not select the cover, run the covered tier itself and reuse the cover. The covered tier's step is then `passed` or `failed`, not `skipped`.
- When they select the cover too, the cover runs and the covered tier stays `skipped`, as today.
- Test the rule against this repository's own `system-flow.yaml`, read with `CheckoutTiers`, for the suites the move to review names. Give the test a fake git and run no command of a tier.

## Done when

- Tests show the covered tier run alone with its cover reused, a covered tier that fails stopping the run there, and the cover running when its own paths changed
- A cover that failed or was not reached in the last report runs, and the tiers it covers stay `skipped`
- A third run, after a commit that selects neither, reuses both
- On this repository's manifest, a branch that changes `flaiover/**`:
  - after a commit of `docs/**` or `design/**` Markdown, runs `markdown` and reuses `flaiover`
  - after a commit of `design/system/flaiover-dashboard.md`, also runs `design-routes`
- On this repository's manifest, a branch that changes `flai/**` reuses `go-test` after such a commit
- Those tests run under `-short`, so the close-out runs them

## Notes
