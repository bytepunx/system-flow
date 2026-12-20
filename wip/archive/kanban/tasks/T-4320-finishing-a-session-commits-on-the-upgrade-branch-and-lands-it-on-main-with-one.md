---
id: T-4320
type: task
nature: feature
title: Finishing a session commits on the upgrade branch and lands it on main with one summarising commit
status: done
parent: S-1017
owner: alex
created: 2026-12-19T19:42:33Z
updated: 2026-12-20T00:01:46Z
transitions:
  - to: ready
    at: 2026-12-19T23:24:01Z
    by: agent-S-1017
  - to: in-progress
    at: 2026-12-19T23:24:01Z
    by: agent-S-1017
  - to: done
    at: 2026-12-20T00:01:46Z
    by: agent-S-1017
stream: S-1017
tags: [cli, template]
touches: [flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go]
after: [T-4318]
usage:
  source: log
  seconds: 2265
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 414
      output: 34441
      cache_read: 4379706
      cache_write: 162728
      cost: 2.5985
---
# T-4320 Finishing a session commits on the upgrade branch and lands it on main with one summarising commit

## Work

In `flai/internal/upgrade/finish.go`, finish a session: refuse while a file is pending (reading each file's status from the state, not through `approve.go`, so this task and T-4319 run together), commit the worktree on the upgrade branch, write the manifest's template fields and the lock as `flai upgrade` writes them, land the branch on main as S-1015's ADR says with one commit whose message summarises the upgrade (the versions from and to, and the files added, merged, replaced, removed, and settled by hand), then remove the worktree and the state. Refuse when main moved in a way the landing cannot take, naming what to do. Test a refusal with a pending file and a landing with its summary, with real git. It waits for T-4318, whose session state and branch it lands.

## Done when

A finished session lands on main in one commit with its summary and leaves no worktree or state behind, and a pending file refuses it, under tests.

## Notes
