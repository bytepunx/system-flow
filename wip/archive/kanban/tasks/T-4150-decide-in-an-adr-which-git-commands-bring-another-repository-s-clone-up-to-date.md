---
id: T-4150
type: task
nature: improvement
title: Decide in an ADR which git commands bring another repository's clone up to date for the assistant, under which permission, and which forms stay refused
status: done
parent: S-0981
owner: alex
created: 2026-12-17T08:29:03Z
updated: 2026-12-17T10:13:42Z
transitions:
  - to: ready
    at: 2026-12-17T10:12:17Z
    by: agent-S-0981
  - to: in-progress
    at: 2026-12-17T10:12:18Z
    by: agent-S-0981
  - to: done
    at: 2026-12-17T10:13:42Z
    by: agent-S-0981
stream: S-0981
tags: [cli]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 84
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 19
      output: 8386
      cache_read: 1310748
      cache_write: 86742
      cost: 0.9376
---
# T-4150 Decide in an ADR which git commands bring another repository's clone up to date for the assistant, under which permission, and which forms stay refused

## Work

Propose the fix from I-0499's two instances, on authstar. In both, the assistant had to bring a stale clone of an upstream library to its released tag or `main` before it could apply a fix, commit, tag, and push. `flai guard` refused it `git fetch`, `git ls-remote`, and a checkout. Write the decision as an ADR with `flai adr new`, which names the file and regenerates `design/adrs/README.md`. Mark it `proposed` until the operator confirms the choices it makes, as S-0978 did for ADR-0387 on TH-1500.

The ADR decides:

- Which commands pass for the role `assist` in a repository outside this project, each written as `git -C <folder>` with the folder's full path. The planner assumes `fetch`, `ls-remote`, `switch`, `checkout` of a branch or tag, and `merge --ff-only` and `pull --ff-only`. These bring the clone to what its remote holds and rewrite nothing.
- Which setting opens them. The planner assumes `commit_repos`, since each only changes the local clone ahead of a commit, as `git add` does. Alternatives: `publish_repos` for `fetch` and `ls-remote`, which reach the remote, or no setting for `ls-remote`, which only reads.
- Which forms stay refused whatever the settings, as `undoesWork` and `rewrites` refuse them for a commit and a push. The planner assumes:
  - a checkout or switch that discards local changes: `-f`, `--force`, `--discard-changes`, a checkout of paths, or `--`
  - `-B` and `-C`, which reset a branch that exists
  - a merge or pull without `--ff-only`, or with `--rebase`
  - `fetch --prune`, `--force`, or a `+` refspec, which drop or move local refs
  - `--upload-pack` and `--exec`, which run a program the line names
  - any of these commands in this project's main checkout or a story's worktree, whose branches are flai's and its stories' agents' to move.

## Done when

- The ADR is written with `flai adr new`, states each of the decisions above with its reason, and cites I-0499, ADR-0383, and ADR-0386.
- `design/adrs/README.md` lists it.
- `flai check --strict` passes.

## Notes
