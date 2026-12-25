---
id: T-4499
type: task
nature: improvement
title: The host API's and flai kluster's refusals for a story with no worktree carry Open the narrative
status: done
parent: S-1043
owner: alex
created: 2026-12-23T21:04:01Z
updated: 2026-12-25T01:13:14Z
transitions:
  - to: ready
    at: 2026-12-25T00:48:34Z
    by: agent-S-1043
  - to: in-progress
    at: 2026-12-25T00:48:35Z
    by: agent-S-1043
  - to: done
    at: 2026-12-25T01:13:14Z
    by: agent-S-1043
stream: S-1043
tags: [cli]
touches: [flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go, flai/internal/hostapi/components.go, flai/internal/hostapi/components_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, flai/internal/hostapi/writes_methods.go]
after: [T-4440]
usage:
  source: log
  seconds: 1479
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 81
      output: 21113
      cache_read: 4487848
      cache_write: 232264
      cost: 2.5702
---
# T-4499 The host API's and flai kluster's refusals for a story with no worktree carry Open the narrative

## Work

Carry **Open the narrative** on the refusals of rows B21, B27, B28, and B31, which TH-1582 group 3 gives this story:

- `newKlusterDeployCmd` and `newKlusterExecCmd` in `flai/cmd/kluster.go` (B21), in the output the host API reads, as S-1035 decided for a command's refusal.
- `worktreeDir` in `flai/internal/hostapi/writes_describe.go` (B27), `ComponentsWorktree`'s refusal in `components.go` (B28), and the deploy refusal in `kluster.go` line 1463 (B31), in the refusal's data, as S-1035 decided for the host API's own refusals.

The words for a shell user keep the command.

## Done when

- [ ] Each refusal above carries the open-the-narrative action for its story, and the tests named in the touches find it.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 3. Beside T-4498; it waits for T-4440's constructor, and it reads how S-1035 carries a refusal's actions.
