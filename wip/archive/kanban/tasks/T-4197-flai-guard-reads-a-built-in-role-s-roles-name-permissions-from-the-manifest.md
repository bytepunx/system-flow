---
id: T-4197
type: task
nature: remediation
title: "flai guard reads a built-in role's roles.<name>.permissions from the manifest when the role is held to flai's baseline file"
status: done
parent: S-0980
owner: alex
created: 2026-12-17T08:35:22Z
updated: 2026-12-17T09:22:20Z
transitions:
  - to: ready
    at: 2026-12-17T09:08:40Z
    by: agent-S-0980
  - to: in-progress
    at: 2026-12-17T09:08:41Z
    by: agent-S-0980
  - to: done
    at: 2026-12-17T09:22:20Z
    by: agent-S-0980
stream: S-0980
tags: [cli]
touches: [flai/cmd/guard.go, flai/cmd/guard_test.go]
usage:
  source: log
  seconds: 819
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 1888
      cache_read: 1001077
      cache_write: 28107
      cost: 0.437
---
# T-4197 flai guard reads a built-in role's roles.<name>.permissions from the manifest when the role is held to flai's baseline file

## Work

This is the cause of I-0500. In `flai/cmd/guard.go`, `guardRole` sets `g.RolePermissions` from `repo.Manifest.Roles[r.Name].Permissions` only inside the loop over the project's own role files. When the project has no `design/workflows/roles/assistant.md`, the `builtIn` case returns with `RolePermissions` left at its zero value. `guard.setting` then reads every assistant permission as off. The turn's note reads the same manifest through `Manifest.AssistantPermitted` in `flai/internal/serve/assistant.go`, so it lists them as on. Both instances of I-0500 fit this: `run_commands` and `commit_repos` were refused while the note listed them on.

- On the built-in path, where the role is held to flai's baseline file, set `g.RolePermissions` from the manifest's `roles.<name>.permissions` too, by the baseline's role name. This is the same as the project-file path, so every built-in role whose file is the baseline gets its settings.
- Where the assistant's project cannot be read, raise the log in `guardRole` from Debug to Warn. That case still fails closed, but the operator can now see why a permission reads off.
- Add a test to `flai/cmd/guard_test.go`, beside `TestGuardHoldsTheAssistantToItsPermissions`, that reproduces I-0500 through `flai guard`. Use a project with no assistant role file, as `tempProject` gives, and set `roles.assistant.permissions.run_commands` and `commit_repos` on in its manifest, with no `FLAI_ALLOW`. Then a shell write outside `/tmp`, such as `patch -p1 -d <dir>` or `mkdir -p <dir>`, and `git -C <outside repo> add <path>` pass. The same calls are refused once those settings are off. The existing rows pass only through `FLAI_ALLOW` and never through the manifest, which is why the defect went unseen.

It waits for no other task.

## Done when

- The new test fails on main as it stands and passes with the change.
- With the project's own assistant role file, the guard still reads the manifest's permissions as before, and the existing tests in `flai/cmd/guard_test.go` pass.
- `flai test flai/cmd/guard.go flai/cmd/guard_test.go` passes.

## Notes

Drafted by planner-S-0980 from a reading of `flai/cmd/guard.go` (`guardRole`, `assistantsProject`) and `flai/internal/guard/roles.go` (`setting`). Nothing was run.
