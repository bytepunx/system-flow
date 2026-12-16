---
id: T-4123
type: task
nature: feature
title: Hold the assistant's publish and pushes to publish_repos in flai guard, and refuse every force push and ref deletion
status: done
parent: S-0974
owner: alex
created: 2026-12-16T09:40:34Z
updated: 2026-12-16T10:57:07Z
transitions:
  - to: ready
    at: 2026-12-16T10:56:23Z
    by: agent-S-0974
  - to: in-progress
    at: 2026-12-16T10:56:24Z
    by: agent-S-0974
  - to: done
    at: 2026-12-16T10:57:07Z
    by: agent-S-0974
stream: S-0974
tags: [cli]
touches: [flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_rules.go, flai/internal/guard/call.go, flai/cmd/guard.go, flai/internal/guard/push.go, flai/internal/guard/push_test.go, flai/internal/guard/import.go, flai/internal/guard/import_test.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/internal/guard/guard_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/server.go, flai/cmd/mcp_http.go, flai/cmd/mcp_http_test.go, flai/cmd/guard_test.go, docs/users/flai-reference.md]
after: [T-4122]
usage:
  source: log
  seconds: 43
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1785
      output: 11982
      cache_read: 1838304
      cache_write: 89205
      cost: 1.3257
---
# T-4123 Hold the assistant's publish and pushes to publish_repos in flai guard, and refuse every force push and ref deletion

## Work

In `flai guard`, for the role `assist` alone, let `flai release --pending`, `release_publish` (refused today in `flai/internal/guard/guard_rules.go` and `call.go`), and `git push` and `git remote add` where the role file's condition holds, pass while the `publish_repos` entry is on, through the manifest's setting or `FLAI_ALLOW`, in place of the refusals of git's writes in `roles.go` and `guard_refusals.go`; refuse each while it is off, naming the setting. Whatever the permissions, refuse the assistant a force push in every form git takes (`--force`, `-f`, `--force-with-lease`, `--force-if-includes`, `--mirror`, a `+` refspec), a push that deletes a ref (`--delete`, `-d`, `:<ref>`), and `git push` in this project's main checkout or a story's worktree, each naming why and, for the project, that `flai release --pending` is its way to the remote. `flai release` keeps refusing while the `push` host action is off. Say it in the help of `flai guard` in `flai/cmd/guard.go`. Test each case, on, off, allowed for the message, in the project and outside it, in `assist_test.go`.

It waits for T-4122, whose role file entry and condition the guard reads.

## Done when

- With `publish_repos` on or allowed, `flai release --pending` in the project and `git push origin main` in a repository outside it pass for the assistant; with it off they are refused, naming the setting.
- Every force push form, every ref deletion, and `git push` in the main checkout or a story's worktree are refused with the permission on.
- `flai push --pending` and `flai forge push` stay refused.
- `flai test` passes on the changed paths.

## Notes
