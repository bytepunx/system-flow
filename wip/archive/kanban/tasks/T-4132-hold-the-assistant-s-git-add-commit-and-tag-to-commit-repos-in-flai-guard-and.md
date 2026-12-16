---
id: T-4132
type: task
nature: feature
title: Hold the assistant's git add, commit, and tag to commit_repos in flai guard, and refuse amends, skipped hooks, moved tags, and commits in the project
status: done
parent: S-0976
owner: alex
created: 2026-12-16T15:30:07Z
updated: 2026-12-16T16:39:15Z
transitions:
  - to: ready
    at: 2026-12-16T16:22:59Z
    by: agent-S-0976
  - to: in-progress
    at: 2026-12-16T16:22:59Z
    by: agent-S-0976
  - to: done
    at: 2026-12-16T16:39:15Z
    by: agent-S-0976
stream: S-0976
tags: [cli]
touches: [flai/internal/guard/commit.go, flai/internal/guard/commit_test.go, flai/internal/guard/push.go, flai/internal/guard/push_test.go, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_tables.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md]
after: [T-4131]
usage:
  source: log
  seconds: 976
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1065
      output: 15513
      cache_read: 1290219
      cache_write: 153786
      cost: 1.5034
---
# T-4132 Hold the assistant's git add, commit, and tag to commit_repos in flai guard, and refuse amends, skipped hooks, moved tags, and commits in the project

## Work

In `flai guard`, for the role `assist` alone, let `git -C <full path> add`, `commit`, and `tag` pass where the role file's `outside-project` condition holds, while `commit_repos` is on through the manifest's setting or `FLAI_ALLOW`, and refuse each while it is off, naming the setting. Extend `gitWrite` in `flai/internal/guard/push.go` and put the reading of the three commands in `flai/internal/guard/commit.go`, as `push.go` reads a push: one command of its own, the repository by its full path with `-C`, no `GIT_*` setting and no `-c` before the subcommand, only the flags the guard knows, read in every abbreviated and clustered form git takes. Whatever the permissions, refuse the assistant a commit or a new tag in this project's main checkout or a story's worktree, `git commit --amend`, a commit that skips the hooks (`--no-verify`, `-n`, or `-c core.hooksPath=<path>`), and a tag moved or deleted (`-f`, `--force`, `-d`, `--delete`), each naming why. Keep `gitPublishes` in `guard_rules.go` refusing `git tag` to every other caller. Say it in the help of `flai guard` in `flai/cmd/guard.go`. Test each case, on, off, allowed for the message, in the project and outside it, in `commit_test.go` and `assist_test.go`.

It waits for T-4131, whose role file entry and condition the guard reads.

## Done when

- With `commit_repos` on or allowed, `git -C /tmp/x add -A`, `git -C /tmp/x commit -m fix`, and `git -C /tmp/x tag v2.0.1` pass for the assistant in a repository outside the project; with it off each is refused, naming the setting.
- `git commit` or `git tag` in the main checkout or a story's worktree, `--amend`, `--no-verify`, `-n`, `-c core.hooksPath=<path>`, and a forced or deleted tag are refused with the permission on, each saying why.
- Every other role is still refused `git commit` and `git tag`.
- `flai test` passes on the changed paths.

## Notes

The `core.hooksPath` refusal is the orchestrator's addition on TH-1494.
