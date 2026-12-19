---
id: T-4318
type: task
nature: feature
title: A session starts on the upgrade's own branch and worktree with the template applied, keeps its state, and can be abandoned
status: backlog
parent: S-1017
owner: alex
created: 2026-12-19T19:42:23Z
updated: 2026-12-19T19:42:23Z
transitions: []
stream: S-1017
tags: [cli, template]
touches: [flai/internal/upgrade/session.go, flai/internal/upgrade/session_test.go, flai/internal/upgrade/upgrade.go]
---
# T-4318 A session starts on the upgrade's own branch and worktree with the template applied, keeps its state, and can be abandoned

## Work

In `flai/internal/upgrade/session.go`, start a session: refuse a dirty main checkout or an open session, make the upgrade's branch from main and its worktree as S-1015's ADR names them, apply the chosen version there as `--replace-all` does through `Compute` and `Apply` (`upgrade.go`, made to write into a given root if it cannot yet), commit that as the branch's first commit, and record the state where the ADR says: the versions from and to, and each changed file with its class and status, pending. Abandon removes the worktree, the branch, and the state. Test start, start refused on a dirty tree and with a session open, and abandon, with real git. It waits for no task: it is the first.

## Done when

A session starts and is abandoned on a test repository, main untouched, its state recorded as the ADR says.

## Notes
