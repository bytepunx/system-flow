---
id: T-4215
type: task
nature: improvement
title: Document flai host prune, the Host page's Clean up panel and port-held line, and give the held port its reason on the shell list
status: done
parent: S-0983
owner: alex
created: 2026-12-17T08:37:16Z
updated: 2026-12-17T17:32:23Z
transitions:
  - to: ready
    at: 2026-12-17T17:28:29Z
    by: agent-S-0983
  - to: in-progress
    at: 2026-12-17T17:28:30Z
    by: agent-S-0983
  - to: done
    at: 2026-12-17T17:32:23Z
    by: agent-S-0983
stream: S-0983
tags: [cli, dashboard]
touches: [design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, docs/operators/runbooks/delete.md, docs/operators/runbooks/agent-container.md]
after: [T-4213]
usage:
  source: log
  seconds: 233
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 76
      output: 28840
      cache_read: 4421669
      cache_write: 192884
      cost: 2.5767
---
# T-4215 Document flai host prune, the Host page's Clean up panel and port-held line, and give the held port its reason on the shell list

## Work

Say what the story built, in the documents that tell the operator to do it by hand today. It waits for T-4213, the last of the work the documents describe.

- `design/system/flai-cli.md` and `docs/users/flai.md`: `flai host prune`, what it keeps, what it removes, and its flags, under `flai host`.
- `design/system/flaiover-dashboard.md`: the two host methods in the API table, and the Host page's Clean up panel and port-held line. `docs/users/flaiover.md` § Host: the same for the operator.
- `docs/operators/index.md`, in its own row of the shell list, which S-0982, S-0984, and S-0985 change in theirs:
  - Take I-0495's row out. Removing old images and cache folders is the dashboard's now.
  - Add a row for freeing a dashboard port another process holds, whose reason is that it needs root, citing ADR-0267 and T-4207's ADR.
  - In "The dashboard's watch", say that the Host page shows the holder.
- `docs/operators/runbooks/delete.md` step 3 and `agent-container.md` § Clean up: name the Host page's Clean up panel and `flai host prune` in place of `docker image rm` and `rm -rf`.

## Done when

- No document sends the operator to a shell to remove an image or a cache folder that `flai host prune` removes, and the shell list gives the held port its reason.
- `flai test` passes on the changed paths, the markdown lint among them.

## Notes
