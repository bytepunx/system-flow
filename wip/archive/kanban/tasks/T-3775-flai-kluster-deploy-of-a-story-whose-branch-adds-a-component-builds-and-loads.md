---
id: T-3775
type: task
nature: remediation
title: flai kluster deploy of a story whose branch adds a component builds and loads it, end to end
status: done
parent: S-0890
owner: alex
created: 2026-12-08T08:58:47Z
updated: 2026-12-08T09:55:50Z
transitions:
  - to: ready
    at: 2026-12-08T09:44:19Z
    by: agent-S-0890
  - to: in-progress
    at: 2026-12-08T09:44:20Z
    by: agent-S-0890
  - to: done
    at: 2026-12-08T09:55:50Z
    by: agent-S-0890
stream: S-0890
tags: [flai, kluster, cli, go]
touches: [flai/cmd/kluster_test.go]
after: [T-3774]
usage:
  source: log
  seconds: 690
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 392
      output: 6660
      cache_read: 1957301
      cache_write: 55651
      cost: 0.8857
---
# T-3775 flai kluster deploy of a story whose branch adds a component builds and loads it, end to end

## Work

This task waits for T-3774, whose change it tests through the command.

In `flai/cmd/kluster_test.go`, `klusterProject` writes main's `system-flow.yaml`, and `TestKlusterDeploy` deploys a story. Add a case in which the story's branch commits a `system-flow.yaml` whose `kluster.components` names a component that main's manifest lacks. Run `flai kluster deploy S-nnnn` and assert that the record lists its `build-<name>` step passed and the images its build listed. This checks that the command passes the story's commit and worktree through to `DeployBy`, so the branch's block is read with no change to `flai/cmd/kluster.go`.

If the test shows that the command must change, add `flai/cmd/kluster.go` to this task's touches with `flai touches` and say why in the narrative's `## Decisions`.

## Done when

- The new case passes, and fails with T-3774's change reverted.
- `flai test flai/cmd/kluster_test.go` passes.

## Notes
