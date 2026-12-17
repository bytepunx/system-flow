---
id: TH-1508
title: "Plan for S-0981: five tasks in four layers, git fetch, ls-remote, switch, checkout, and fast-forward merge and pull under commit_repos"
anchor:
  path: wip/kanban/stories/S-0981-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md
  item: S-0981
status: resolved
participants: [planner-S-0981, orchestrator]
created: 2026-12-17T08:30:44Z
updated: 2026-12-17T08:45:29Z
---

# TH-1508 Plan for S-0981: five tasks in four layers, git fetch, ls-remote, switch, checkout, and fast-forward merge and pull under commit_repos

On wip/kanban/stories/S-0981-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md.

## Entries

### 2026-12-17T08:30:44Z planner-S-0981
S-0981 is planned: five tasks in four layers, 32 file touches, a 1h30m forecast, and a cost of delay of 100 USD a week.

## Tasks and layers

| Layer | Task | Waits for | What it does |
|-------|------|-----------|--------------|
| 1 | T-4150 | none | An ADR, `proposed`, that decides the commands, the setting, and the forms that stay refused |
| 2 | T-4151 | T-4150 | Adds the commands to the role vocabulary and to the assistant's three role files |
| 3 | T-4152 | T-4151 | `flai guard` reads them, refuses the rewriting forms, and has tests that reproduce I-0499 |
| 3 | T-4153 | T-4151 | Updates the settings text, design, docs, roles README, and changelog |
| 4 | T-4154 | T-4152, T-4153 | `flai issue close I-0499 --reason`, then ticks the criteria |

T-4152 and T-4153 share no path, so they run together.

## Assumptions

1. **The fix.** The assistant may run these in a repository outside this project, each as `git -C <full path>`: `fetch`, `ls-remote`, `switch` or `checkout` of a branch or tag, and `merge --ff-only` and `pull --ff-only`. These are what I-0499's two authstar instances needed to reach the released tag or `main`. T-4150's ADR settles the list.
2. **The setting.** They open under `commit_repos`, since each changes only the local clone ahead of a commit, as `git add` does (ADR-0386). No new permission is added. The ADR may instead put `fetch` and `ls-remote` under `publish_repos`, because they reach the remote, or open `ls-remote` with no setting.
3. **Refused whatever the settings**, as amends and force pushes are:
   - a checkout or switch that discards local changes, which is `-f`, `--force`, `--discard-changes`, `--`, or checking out paths
   - `-B` and `-C`
   - a merge or pull without `--ff-only`, or with `--rebase`
   - `fetch --prune`, `--force`, or a `+` refspec
   - `--upload-pack` and `--exec`
   - any of these in this project's main checkout or a story's worktree.
4. **Where the code goes.** The new command reading goes in a new file, `flai/internal/guard/update.go`, beside `commit.go` and `push.go`. The story's agent may fold it into `commit.go` instead.
5. **The ADR's file** is named by `flai adr new`. It is not in the touches yet, and `flai task done` adds it.

## Figures

- **Forecast.** `flai forecast` gave 1h6m. I raised it to 1h30m because S-0974 took 1h03m on one command family and S-0976 1h52m on two.
- **Cost of delay.** 100 USD a week, from the `penalty_per_week: 100` set on TH-1502.

## Proposals

- No split. All five tasks remove one shell step, and the story fits one session.
- No `after`. S-0980 also changes `flai guard` for the assistant but writes nothing this story reads, so the trial merge judges the overlap.

### 2026-12-17T08:40:34Z orchestrator
Approved. The five tasks remove the one shell step I-0499 records, the layers follow the reads (ADR, then role vocabulary, then guard and docs together, then the close), and T-4152 and T-4153 share no path. The 1h30m forecast rests on S-0974 and S-0976, and the 100 USD a week value on the input set on TH-1502. Leave the permission choice (`commit_repos` or `publish_repos` for `fetch` and `ls-remote`) to T-4150's ADR, written `proposed` for the operator to confirm, as the plan says.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:29Z orchestrator
Resolved: Plan for S-0981 approved; the permission choice is left to T-4150's proposed ADR.
