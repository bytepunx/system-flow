---
id: T-4959
type: task
nature: remediation
title: The delegate's guard test passes where the temporary folder is a symbolic link, as on macOS
status: done
parent: S-1235
owner: alex
created: 2027-01-02T09:16:33Z
updated: 2027-01-02T09:51:44Z
transitions:
  - to: ready
    at: 2027-01-02T09:42:28Z
    by: agent-S-1235
  - to: in-progress
    at: 2027-01-02T09:42:28Z
    by: agent-S-1235
  - to: done
    at: 2027-01-02T09:51:44Z
    by: agent-S-1235
stream: S-1235
tags: [cli, tests]
touches: [flai/cmd/guard_roles_test.go]
usage:
  source: log
  seconds: 556
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2
      output: 637
      cache_read: 273561
      cache_write: 10204
      cost: 0.1491
---
# T-4959 The delegate's guard test passes where the temporary folder is a symbolic link, as on macOS

## Work

`TestGuardHoldsTheDelegateToTheMainCheckoutsFile` in `flai/cmd/guard_roles_test.go` fails on macOS. The likely cause, from reading the code, is the temporary folder: on macOS it is reached through a symbolic link, `/var` for `/private/var`. From the worktree, git gives flai the main checkout's resolved path, while the test's lines say `cd` with the unresolved one. The guard compares the two as text (`flai/internal/guard/elsewhere.go`) and refuses the line.

Confirm the cause first: run the test on Linux with `TMPDIR` set to a symbolic link to a temporary folder. If it fails there, resolve the project's root in the test with `filepath.EvalSymlinks`, as `klusterProject` in `flai/cmd/kluster_test.go` does for the same reason, before the worktree's path is made from it.

If it does not fail there, or the fix needs a change outside the test, stop. Record the failure as an issue of its own with `flai issue new`, naming TH-1857 and what you found, and cancel this task with that reason. The decision on TH-1857 takes this failure into the story only while its cause is small.

Leave the guard as it is. A line that reaches the project through a link is refused, which is the safe side, and the refusal names the path to use.

This task waits for none.

## Done when

- With `TMPDIR` a symbolic link, the test fails before the change and passes after it. With the default `TMPDIR` it passes too.
- The refusals the test holds still hold: `thread_resolve` from either folder, a line that changes to the worktree, and one that changes to another project.
- `flai test flai/cmd/guard_roles_test.go` passes.
- Or the failure is an issue of its own, and this task is cancelled with the reason.

## Notes
