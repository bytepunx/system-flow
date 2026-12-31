---
id: T-4729
type: task
nature: improvement
title: The forge's refusals and the set-aside words name the buttons that add the remote, delete a story's branch on origin, and restore a stash
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:04:42Z
updated: 2026-12-31T14:31:06Z
transitions:
  - to: ready
    at: 2026-12-31T14:19:36Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T14:19:36Z
    by: system-flow
  - to: done
    at: 2026-12-31T14:31:06Z
    by: system-flow
stream: S-1096
tags: [cli]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/forge.go, flai/cmd/forge_test.go, docs/operators/index.md, flai/internal/hostapi/main_status_test.go, flai/cmd/hostapi_reads_test.go]
after: [T-4726, T-4728]
usage:
  source: log
  seconds: 690
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1571
      output: 14830
      cache_read: 1627913
      cache_write: 83451
      cost: 1.2961
---
# T-4729 The forge's refusals and the set-aside words name the buttons that add the remote, delete a story's branch on origin, and restore a stash

## Work

After T-4728, whose methods the words name, and after T-4726, since both change `flai/cmd` (D-0690). It runs beside T-4730, which changes only the dashboard. **Main checkout** is the page T-4730 builds at Ops › Main checkout.

- **No origin** (rows A25, B6, B87, B160): `adapter` in `serve/forge.go` and `serve/forgemerge.go`, `remotePreflight` in `cmd/accept_remote.go`, and `checkForge` in `cmd/forge.go` say to add the remote on that page. The words the operator alone reads name no command.
- **Origin's branch not flai's** (row A24): `planPush` and `pushBranch` carry **Delete the branch on origin** at the commit they read there, on the refusal and on the push's failure thread. The words keep `git fetch` and the rebase for the story's agent.
- **A branch the forge's merge left** (row B87): `deleteStoryBranch`'s reason names the page, which lists the branch.
- **Restoring a stash** (rows A18, B89, B94, C36): `RestoreWords` in `mergequeue/land.go`, `setAsideWords` in `serve/mergequeue.go`, and `DirtyMainMessage` in `preview/accept.go` no longer say that no button restores a stash. They name the page. `DirtyMainMessage` keeps `git stash apply` for an agent.

The operators guide's shell list still names these commands until T-4732, so the guard on the operator's texts passes before and after.

## Done when

- Tests find the page's name in each text above, and the action with its story and commit on `planPush`'s and `pushBranch`'s refusals and on the failure thread.
- A test shows that a push refused for its credentials carries no **Delete the branch on origin**.
- No text for the operator alone in these files names `git remote add`, `git push origin --delete`, or `git stash apply`.
- `flai test` passes on the files, and so does `flai test --suite integration-changed`.

## Notes
