---
id: T-3774
type: task
nature: remediation
title: A story's deploy builds and loads the kluster.build or kluster.components of the manifest at its branch's head, with a test that reproduces I-0447
status: done
parent: S-0890
owner: alex
created: 2026-12-08T08:58:42Z
updated: 2026-12-08T09:43:58Z
transitions:
  - to: ready
    at: 2026-12-08T09:16:18Z
    by: agent-S-0890
  - to: in-progress
    at: 2026-12-08T09:16:18Z
    by: agent-S-0890
  - to: done
    at: 2026-12-08T09:43:58Z
    by: agent-S-0890
stream: S-0890
tags: [flai, kluster, go]
touches: [flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/manifest/manifest_kluster.go, flai/internal/manifest/manifest_test.go, flai/internal/hostapi/kluster.go]
after: [T-3772]
usage:
  source: log
  seconds: 1660
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 727
      output: 12351
      cache_read: 3629999
      cache_write: 103210
      cost: 1.6426
---
# T-3774 A story's deploy builds and loads the kluster.build or kluster.components of the manifest at its branch's head, with a test that reproduces I-0447

## Work

This task waits for T-3772, whose parser it calls, and through it for T-3770's decided fix.

In `flai/internal/kluster/deploy.go`, `DeployBy` deploys a story. Before `deploy` plans the steps, read `system-flow.yaml` at `t.Commit` with `git show` in `t.Dir`, parse its `kluster:` block with T-3772's function, and give `plan`, `builds`, and `steps` a block whose builds are the branch's and whose other keys are main's, as T-3770 decided. Leave `Promote` and the default namespace on main's block.

- An invalid branch block fails the deploy before its first build, with the sentences T-3772 returns, naming the branch's manifest.
- A branch manifest with no block, or one that cannot be read at the commit, keeps main's builds.
- Keep the change inside `DeployBy` or a helper it calls, so that the CLI, the dashboard, and flai serve's job get it without a change of their own.

Reproduce I-0447 in `flai/internal/kluster/deploy_test.go`. `deploySetup` holds the manifest in memory and writes the scripts into the worktree. Give the test a worktree that is a git repository whose committed `system-flow.yaml` adds a component that main's manifest lacks. Assert that the deploy records a `build-<name>` step for it, runs its build, and loads the images it lists. Add a test that `Promote` still builds main's components, and one for an invalid branch block.

## Done when

- The I-0447 test fails before the change and passes after it.
- `Promote` builds main's block, and an invalid branch block fails the deploy before any build, naming the key.
- `flai test flai/internal/kluster` passes.

## Notes
