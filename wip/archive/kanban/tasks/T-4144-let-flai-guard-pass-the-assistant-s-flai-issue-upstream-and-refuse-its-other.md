---
id: T-4144
type: task
nature: feature
title: Let flai guard pass the assistant's flai issue --upstream and refuse its other flai writes aimed at another project's checkout
status: done
parent: S-0978
owner: alex
created: 2026-12-16T16:15:59Z
updated: 2026-12-16T22:13:08Z
transitions:
  - to: ready
    at: 2026-12-16T21:48:14Z
    by: agent-S-0978
  - to: in-progress
    at: 2026-12-16T21:48:14Z
    by: agent-S-0978
  - to: done
    at: 2026-12-16T22:13:07Z
    by: agent-S-0978
stream: S-0978
tags: [cli]
touches: [flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, docs/users/flai-reference.md, flai/cmd/guard.go, flai/cmd/guard_test.go, flai/internal/guard/elsewhere.go, flai/internal/guard/guard.go, flai/internal/guard/guard_refusals.go]
after: [T-4143]
usage:
  source: log
  seconds: 1493
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1739
      output: 6628
      cache_read: 1053032
      cache_write: 64808
      cost: 0.8682
---
# T-4144 Let flai guard pass the assistant's flai issue --upstream and refuse its other flai writes aimed at another project's checkout

## Work

Criterion 6: filing in system-flow opens no other write to the assistant in a project that is not its own.

- In `flai/internal/guard/roles.go` and `flai/internal/guard/assist.go`, pass the role `assist` `flai issue new`, `flai issue bump`, and `flai issue list` with `--upstream`, from any project, under no permission, as its role file already grants `flai issue new` and `bump`.
- Refuse the assistant every other flai write aimed at a checkout that is not its own project's: one after `cd` or `pushd` into another folder, or with any flag that points flai at another root. Today the guard judges a flai command by its name alone and reads `cd` only for closed folders, so `cd <other project> && flai issue new` or `flai item new` passes. The refusal names `--upstream` as the one way to file in system-flow, and leaves out a write the assistant's own permissions open, such as `git -C` under `publish_repos` and `flai import` under `import_projects`.
- Add tests to `flai/internal/guard/assist_test.go` and `flai/internal/guard/roles_test.go`. They show `flai issue new --upstream` passing from another project, and a `cd` into system-flow followed by `flai issue new`, `flai item new`, `flai edit`, or `flai thread new` refused. The tests stand for both checkouts with two temporary folders.

Waits for T-4143, whose flag this rule names and whose command the tests run against.

## Done when

- [ ] The guard passes the assistant `flai issue new|bump|list --upstream` from a project other than system-flow.
- [ ] The guard refuses the assistant a flai write after `cd` or `pushd` into another project's checkout, and the refusal names `--upstream`.
- [ ] The assistant's writes under `publish_repos` and `import_projects` are judged as before, and their tests still pass.
- [ ] `flai test` passes on the changed paths.

## Notes

If the operator chooses another way to reach system-flow on the plan thread, this task passes that way instead of `--upstream`.
