---
id: T-4152
type: task
nature: improvement
title: Hold the assistant's git fetch, ls-remote, switch, checkout, and fast-forward merge and pull to the ADR's setting in flai guard, refusing every form that discards or rewrites
status: done
parent: S-0981
owner: alex
created: 2026-12-17T08:29:24Z
updated: 2026-12-17T11:10:57Z
transitions:
  - to: ready
    at: 2026-12-17T10:28:00Z
    by: agent-S-0981
  - to: in-progress
    at: 2026-12-17T10:28:00Z
    by: agent-S-0981
  - to: done
    at: 2026-12-17T11:10:57Z
    by: agent-S-0981
stream: S-0981
tags: [cli]
touches: [flai/internal/guard/update.go, flai/internal/guard/update_test.go, flai/internal/guard/push.go, flai/internal/guard/commit.go, flai/internal/guard/guard.go, flai/cmd/guard.go, docs/users/flai-reference.md, flai/internal/guard/commit_test.go]
after: [T-4151]
usage:
  source: log
  seconds: 2577
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 94
      output: 41918
      cache_read: 6551846
      cache_write: 433586
      cost: 4.6865
---
# T-4152 Hold the assistant's git fetch, ls-remote, switch, checkout, and fast-forward merge and pull to the ADR's setting in flai guard, refusing every form that discards or rewrites

## Work

In `flai guard`, for the role `assist` alone, let the commands T-4151 grants pass where the role file's `outside-project` condition holds, while the ADR's setting is on through the manifest or `FLAI_ALLOW`. Refuse each while the setting is off, naming the setting.

- Read the commands in a new `flai/internal/guard/update.go`, as `commit.go` reads a commit and `push.go` a push: one command of its own, the repository by its full path with `-C`, no `GIT_*` setting and no `-c` before the subcommand, and only the flags the guard lists, read in every abbreviated and clustered form git takes.
- Dispatch them from `gitWrite` in `push.go`, and judge their place with the helper `commits` uses, so that a command in this project's main checkout or a story's worktree is refused whatever the settings, naming whose branches those are.
- Refuse, whatever the settings, each form the ADR keeps refused, saying why: a checkout or switch that discards local changes, `-B` or `-C`, a merge or pull without `--ff-only` or with `--rebase`, `fetch --prune`, `--force`, or a `+` refspec, and `--upload-pack` or `--exec`.
- Keep every other role refused these commands.
- Say it in the help of `flai guard` in `flai/cmd/guard.go`, and regenerate `docs/users/flai-reference.md` with `make flai-reference`.

Reproduce I-0499 in `update_test.go` and `assist_test.go`. With the setting off, `git -C <clone> fetch origin`, `git -C <clone> ls-remote origin`, `git -C <clone> switch main`, `git -C <clone> checkout v1.2.3`, and `git -C <clone> pull --ff-only` are refused, naming the setting. With it on, or allowed for the message, they pass. Test the forms refused in the project and outside it.

It waits for T-4151, whose role file entries and condition the guard reads.

## Done when

- With the setting on or allowed, the five commands above pass for the assistant in a repository outside the project. With it off, each is refused, naming the setting.
- Each form the ADR keeps refused is refused with the setting on, each saying why. So is each command in the main checkout or a story's worktree.
- Every other role is still refused the commands.
- `flai test` passes on the changed paths.

## Notes
