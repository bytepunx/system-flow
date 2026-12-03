---
id: T-3698
type: task
nature: feature
title: A rebase and resolve job's close-out reuses every tier when the story's patch is unchanged and main's new paths overlap nothing it changes
status: done
parent: S-0867
owner: alex
created: 2026-12-03T20:51:13Z
updated: 2026-12-03T21:16:26Z
transitions:
  - to: ready
    at: 2026-12-03T20:52:09Z
    by: agent-S-0867
  - to: in-progress
    at: 2026-12-03T20:52:11Z
    by: agent-S-0867
  - to: done
    at: 2026-12-03T21:16:26Z
    by: agent-S-0867
stream: S-0867
tags: []
touches: [flai/internal/verify/story.go, flai/internal/verify/behindmain.go, flai/internal/verify/asacceptance_reuse_test.go, flai/cmd/verify.go, scripts/close-out.sh, template/root/scripts/close-out.sh, flai/internal/serve/verifyjob_container.go, flai/cmd/verify_test.go, docs/users/flai-reference.md]
usage:
  source: log
  seconds: 1455
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 84
      output: 27401
      cache_read: 5643939
      cache_write: 220910
      cost: 2.9369
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 17145
          cache_write: 514
          cost: 0.0058
---
# T-3698 A rebase and resolve job's close-out reuses every tier when the story's patch is unchanged and main's new paths overlap nothing it changes

## Work

`flai verify S-nnnn --as-acceptance`, without `--sync-only`, which only a rebase and resolve job asks for (`CLOSE_OUT_RESOLVE=1`), judges what main brought in since the last passing report by the acceptance's rule (ADR-0303, `overlappingMainPaths` in `flai/internal/verify/behindmain.go`) in place of every path main brought in: in `storyRun.gate` and `storyRun.sentBack` (`flai/internal/verify/story.go`), with the story's patch id unchanged, only the main paths that overlap the story's change set send a tier back. So a rebase that changed none of the story's own code re-runs no test tier, and the cheap steps (sync, check, narrative) still run and the record holds a passing verdict at the rebased head. `Verify` stops clearing `AsAcceptance`; `flai/cmd/verify.go` takes the flag without `--sync-only`; `scripts/close-out.sh`, `template/root/scripts/close-out.sh`, and the container close-out (`verifyjob_container.go`) pass it to the record run as they pass it to the last check. A close-out that is not a resolve job is unchanged (ADR-0156 §3). It waits for no task: first layer.

## Done when

- A behaviour test shows a resolve run reusing every tier after a rebase whose main paths do not overlap the story's change set, running the tiers an overlapping path selects, and a run without the flag keeping ADR-0156's rule.
- `flai test` on the changed paths passes.

## Notes
