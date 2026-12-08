---
id: T-3779
type: task
nature: improvement
title: A round across a clean rebase reuses every tier main's new paths do not select, not only the tiers before the first they do
status: done
parent: S-0888
owner: alex
created: 2026-12-08T08:59:12Z
updated: 2026-12-08T09:58:22Z
transitions:
  - to: ready
    at: 2026-12-08T09:37:25Z
    by: agent-S-0888
  - to: in-progress
    at: 2026-12-08T09:37:25Z
    by: agent-S-0888
  - to: done
    at: 2026-12-08T09:58:22Z
    by: agent-S-0888
stream: S-0888
tags: [verify, cli]
touches: [flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/asacceptance_reuse_test.go]
after: [T-3776, T-3778]
usage:
  source: log
  seconds: 1257
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 991
      output: 33895
      cache_read: 7113289
      cache_write: 246063
      cost: 3.5959
---
# T-3779 A round across a clean rebase reuses every tier main's new paths do not select, not only the tiers before the first they do

## Work

It waits for T-3776, whose ADR decides whether part 2 is built, and for T-3778, which changes the same two files. When the ADR leaves part 2 out, cancel this task with that reason.

Today `reusable` in `flai/internal/verify/story.go` walks the selected tiers in order, reuses the prefix, and stops at the first tier main's new paths send back (`sentBack`). That tier and every tier after it run again. In I-0444's S-0872 round 2, `markdown` was sent back, and `flaiover` (4m0.9s), `integration` (12m26.7s), and `smoke` (38.6s) ran again with it, though none of their `paths` matched.

Make a round reuse every tier that passed in the report and that main's new paths do not select, wherever it stands in the order, and run again only the tiers they select. Keep what stops reuse for other reasons: a different patch id, fingerprint, or list of tiers, `--fresh`, and the first `queued` tier (ADR-0221). Keep the steps that always run: `rebase`, `sync`, `narrative`, and `check`. A tier that runs again and fails still stops the run there, as any failing tier does.

Update the notes: `sentBackNote`, "run again from here", goes under each tier run again and names the paths that select it. `reusedNote` goes under the reused tiers. Rename and rewrite `TestVerifyRunsAgainTheTiersMainsNewPathsSelectAndThoseAfterThem` so that a later tier main's paths do not select is reused. Add a test where main's paths select only `markdown` in a tier list where `markdown` stands before a slower tier, and that slower tier is reused.

## Done when

- A round reuses every tier main's new paths do not select and runs again only those they select.
- The notes under the tiers say which were reused and which ran again, and why.
- `flai test` passes on the changed paths.

## Notes
