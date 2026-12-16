---
id: T-4135
type: task
nature: feature
title: Hold the assistant's npm, pnpm, and yarn publish to publish_packages in flai guard, and refuse unpublish, account commands, and version
status: done
parent: S-0976
owner: alex
created: 2026-12-16T15:45:25Z
updated: 2026-12-16T16:54:53Z
transitions:
  - to: ready
    at: 2026-12-16T16:39:28Z
    by: agent-S-0976
  - to: in-progress
    at: 2026-12-16T16:39:29Z
    by: agent-S-0976
  - to: done
    at: 2026-12-16T16:54:52Z
    by: agent-S-0976
stream: S-0976
tags: [cli]
touches: [flai/internal/guard/npm.go, flai/internal/guard/npm_test.go, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_tables.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md, flai/internal/guard/call.go, flai/internal/guard/push.go]
after: [T-4132, T-4134]
usage:
  source: log
  seconds: 923
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1732
      output: 25226
      cache_read: 2098020
      cache_write: 250070
      cost: 2.4446
---
# T-4135 Hold the assistant's npm, pnpm, and yarn publish to publish_packages in flai guard, and refuse unpublish, account commands, and version

## Work

Give `flai guard` a rule for `npm`, `pnpm`, and `yarn`, in `flai/internal/guard/npm.go`, for the role `assist`. Let `npm publish <folder>` (and `--prefix`, `pnpm publish`, `yarn publish` in the forms the guard can read whole) pass where the role file's `outside-project` condition holds, with the folder named by its full path outside this project's main checkout and its story worktrees, while `publish_packages` is on through the manifest's setting or `FLAI_ALLOW`; refuse it while it is off, naming the setting, and refuse a publish from a folder the guard cannot read, or inside the project, whatever the setting. Whatever the permissions, refuse the assistant `unpublish`, `deprecate`, `undeprecate`, `owner`, `token`, `login`, `adduser`, `logout`, `access`, `team`, `profile`, and `dist-tag`, and `version` through each of the three, each naming why; the refusal of `version` names the way around: change the version from the shell under `run_commands`, then commit and tag under `commit_repos`. Read the subcommand past npm's own flags and aliases (`npm pub`, `npm unpub`, `npm add-user`). Say it in the help of `flai guard` in `flai/cmd/guard.go`. Test each case, on, off, allowed for the message, in the project and outside it, in `npm_test.go` and `assist_test.go`.

It waits for T-4132, which changes the same guard files, and T-4134, whose role file entry the guard reads.

## Done when

- With `publish_packages` on or allowed, `npm publish /tmp/pkg`, `pnpm publish /tmp/pkg`, and `yarn publish /tmp/pkg` pass for the assistant; with it off each is refused, naming the setting.
- A publish from this project's main checkout, a story's worktree, or a folder not named by its full path is refused with the permission on.
- `npm unpublish`, `deprecate`, `owner`, `token`, `login`, `adduser`, `version`, and the same through `pnpm` and `yarn`, are refused with every permission on, each saying why.
- `flai test` passes on the changed paths.

## Notes

The refusal of `version` is what the operator decided on TH-1493 question 2, on 2026-12-16.
