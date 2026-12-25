---
id: T-4498
type: task
nature: improvement
title: "flai serve's other refusals for a story with no worktree carry Open the narrative: the forge push, the lane's rebase, the checks, and the kluster deploys"
status: done
parent: S-1043
owner: alex
created: 2026-12-23T21:03:56Z
updated: 2026-12-25T01:13:06Z
transitions:
  - to: ready
    at: 2026-12-25T00:48:34Z
    by: agent-S-1043
  - to: in-progress
    at: 2026-12-25T00:48:34Z
    by: agent-S-1043
  - to: done
    at: 2026-12-25T01:13:06Z
    by: agent-S-1043
stream: S-1043
tags: [cli]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster_checks.go]
after: [T-4440]
usage:
  source: log
  seconds: 1472
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 154
      output: 40461
      cache_read: 8600381
      cache_write: 445104
      cost: 4.9255
---
# T-4498 flai serve's other refusals for a story with no worktree carry Open the narrative: the forge push, the lane's rebase, the checks, and the kluster deploys

## Work

TH-1582 group 3 gives this story every row whose step is `flai stream open`. Carry **Open the narrative** (the method T-4439 adds, through the constructor T-4440 adds) on flai serve's refusals for a story with no worktree that T-4440 does not cover:

- `push` in `flai/internal/serve/forge.go` line 292 (A23).
- `runRebase` in `flai/internal/serve/statejob.go` line 479 (B60).
- `flai/internal/serve/checks.go` line 163 (B64) and `checks_config.go` lines 121, 127, and 132 (B65).
- `deployOnce` in `flai/internal/serve/kluster.go` line 1582 (B71) and `answerRequest` in `kluster_requests.go` line 205 (B73).

The words a story's agent reads keep the command. Other actions on these refusals (deploy again, move back to in-progress) are S-1033's and S-1034's.

## Done when

- [ ] Each refusal above carries the open-the-narrative action for its story, and the tests named in the touches find it.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 3. Second layer's follower: it waits for T-4440, which writes the constructor. S-1033 and S-1034 change these files first; a trial merge judges them. `checks_config.go` has no test file; `checks_test.go` covers it.
