---
id: T-4325
type: task
nature: feature
title: flai guard holds the merger to the upgrade's worktree and the calls its role file allows
status: done
parent: S-1018
owner: alex
created: 2026-12-19T19:43:07Z
updated: 2026-12-20T02:15:33Z
transitions:
  - to: ready
    at: 2026-12-20T01:49:21Z
    by: agent-S-1018
  - to: in-progress
    at: 2026-12-20T01:49:21Z
    by: agent-S-1018
  - to: done
    at: 2026-12-20T02:15:33Z
    by: agent-S-1018
stream: S-1018
tags: [cli, agents]
touches: [flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/cmd/guard.go]
after: [T-4324]
usage:
  source: log
  seconds: 1572
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 306
      output: 14446
      cache_read: 3469150
      cache_write: 109174
      cost: 1.6238
---
# T-4325 flai guard holds the merger to the upgrade's worktree and the calls its role file allows

## Work

In `flai/internal/guard/roles.go` and `flai/cmd/guard.go`, hold a session whose role is the merger to writes inside the open session's worktree and to the calls its role file allows, as the assistant's and the analyzer's rules hold theirs, and refuse it every other write, including the main checkout and the session's state file but through `flai upgrade resolve`. Test a write inside the worktree passing, a write in the main checkout refused, and a `flai upgrade finish` refused, since finishing is the operator's. It waits for T-4324, whose role name and calls it reads.

## Done when

The guard passes the merger's writes inside the worktree and its allowed calls, and refuses the rest, under tests.

## Notes

- `RoleMerge` is in `explains`, held to its role file, or flai's baseline `merger.md` when the project has none; files, commands, and tools are read from the file.
- Its refusals end with `leaveOpen`, citing ADR-0398: edit only in the worktree, record blocks with `flai upgrade resolve`, and leave committing, approving, finishing, and abandoning to the operator.
- `held.edit` refuses `.git`, `.claude`, and `.mcp.json` below any granted folder, shell writes included, with links resolved. This applies to every role; no other role file grants a folder that could hold them.
- `cmd/guard.go`'s `mergersProject` roots the guard at the main checkout even from inside the upgrade worktree, so the merger cannot widen itself by editing the worktree's copy of its role file.
- `TestTheMergerIsHeldToTheUpgradeWorktreeAndItsRoleFile` passes under the baseline and the project file.
