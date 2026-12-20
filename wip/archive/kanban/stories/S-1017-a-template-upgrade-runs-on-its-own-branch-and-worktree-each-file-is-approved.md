---
id: S-1017
type: story
nature: feature
title: A template upgrade runs on its own branch and worktree, each file is approved one by one or all at once, and the finished upgrade lands on main in one summarising commit
status: done
parent: E-0042
owner: alex
created: 2026-12-19T19:38:26Z
updated: 2026-12-20T00:48:04Z
transitions:
  - to: ready
    at: 2026-12-19T19:53:16Z
    by: alex
  - to: in-progress
    at: 2026-12-19T23:08:45Z
    by: agent-S-1017
  - to: review
    at: 2026-12-20T00:45:00Z
    by: agent-S-1017
  - to: validating
    at: 2026-12-20T00:47:15Z
    by: flai
  - to: done
    at: 2026-12-20T00:48:04Z
    by: orchestrator
tags: [cli, template]
topics: [template, cli, go, git]
touches: [flai/internal/upgrade/session.go, flai/internal/upgrade/session_test.go, flai/internal/upgrade/approve.go, flai/internal/upgrade/approve_test.go, flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, docs/operators/runbooks/migrate.md, design/system/template.md, design/system/flai-cli.md, design/issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md, design/issues/summary.md]
after: [S-1015, S-1016]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5794
  priced_by: harness
  turns:
    - day: 2026-12-19
      work: 39
    - day: 2026-12-20
      ceremony: 1
      work: 29
  subagents:
    - type: general-purpose
      runs: 5
      calls: 119
      cost: 6.4483
      last: 2026-12-20T00:24:16Z
  models:
    - model: claude-opus-5-5
      input: 2409
      output: 200341
      cache_read: 25476280
      cache_write: 946571
      cost: 15.1153
  strategic:
    - kind: orchestrator
      seconds: 96
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 40
          output: 266
          cache_read: 1448830
          cache_write: 193155
          cost: 0.6053
        - model: claude-sonnet-5-5
          input: 6
          output: 45
          cache_read: 28918
          cache_write: 46877
          cost: 0.0641
cost_of_delay:
  value: 54.55
  by: planner-E-0042
  at: 2026-12-19T19:47:43Z
forecast:
  duration: 1h
  delivery: 2026-12-20T00:16:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 2, behind S-1014."
  by: flai
  at: 2026-12-19T23:08:33Z
finalized:
  by: alex
  at: 2026-12-19T19:52:56Z
---
# S-1017 A template upgrade runs on its own branch and worktree, each file is approved one by one or all at once, and the finished upgrade lands on main in one summarising commit

## Goal

An operator upgrades a project's template without touching main until they finish: a session makes the upgrade's own branch and worktree, applies the new template there as `--replace-all` does, and keeps each changed file's status, so that a merge agent and the operator can work file by file before the upgrade lands on main in one commit that summarises it.

## Acceptance criteria

- [x] `flai upgrade start` refuses a dirty main checkout or an open session; otherwise it makes the upgrade's branch from main and its worktree, as S-1015's ADR names them, applies the chosen template version there as `--replace-all` does, and commits that as the branch's first commit
- [x] It records the session's state where the ADR says: the versions from and to, and each file the upgrade changed with its class and its status, pending
- [x] `flai upgrade status` lists the session's files with their status and, from S-1016's classification of the file in the worktree, their count per class; `--json` gives the same
- [x] `flai upgrade approve <path>` approves a file as it is on disk in the worktree, and `--all` approves every pending file; a file changed on disk after its approval goes back to pending
- [x] `flai upgrade finish` refuses while a file is pending; otherwise it commits the worktree on the upgrade branch, writes the manifest's template fields and the lock, lands the branch on main as the ADR says with one commit whose message summarises the upgrade, and removes the worktree and the session's state
- [x] `flai upgrade abandon` removes the worktree, the branch, and the state, and changes nothing on main
- [x] `flai upgrade` with no subcommand runs as it does today
- [x] Tests cover start, start refused on a dirty tree, approve, a change after approval, `--all`, finish refused with a pending file, finish landing on main with its summary, and abandon
- [x] `docs/users/flai.md` gains a subsection, `An upgrade on its own branch`, under `Upgrade to a newer template`; `docs/operators/runbooks/migrate.md` says how to run one under `A project to a newer template`; the reference is regenerated; and `design/system/template.md` gains a subsection, `The upgrade session`, under `An assisted upgrade`

## Tasks
- T-4318 A session starts on the upgrade's own branch and worktree with the template applied, keeps its state, and can be abandoned
- T-4319 A session's status counts each file's classes, and a file is approved as it is on disk, one by one or all at once
- T-4320 Finishing a session commits on the upgrade branch and lands it on main with one summarising commit
- T-4321 flai upgrade start, status, approve, finish, and abandon drive a session from the shell
- T-4322 The user guide, the migrate runbook, and the designs describe an upgrade on its own branch

## Notes

- Story branches and worktrees are keyed by story ID (`flai/internal/storygit/storygit.go`, `open.go`), so the upgrade's branch takes its own name. The local merge `flai accept` makes is in `flai/cmd/branch.go` and `flai/cmd/accept.go`; the session lands its branch with its own summary commit rather than through acceptance, since no story carries it.
- The merge agent and the dashboard drive the same session through these commands and their packages; neither is part of this story.

### Planning

- Touches, all files:
  - `session.go`, `approve.go`, `finish.go`, and their tests under `flai/internal/upgrade/`: layout, one file per concern so T-4319 and T-4320 run together. `flai/internal/upgrade/upgrade.go`: `Apply` writes into the main checkout's root today and is made to write into the worktree.
  - `flai/cmd/upgrade_session.go`, its test, and `flai/cmd/upgrade.go`: layout.
  - `docs/users/flai-reference.md` and `docs/operators/settings.md` (26% co-change): generated from the commands.
  - `docs/users/flai.md`, `docs/operators/runbooks/migrate.md`, and `design/system/template.md`: design (criterion 9). `design/system/flai-cli.md`: co-change (55%).
  - Left out: `flai/internal/storygit/*.go` and `flai/cmd/branch.go`, keyed by story ID; the session runs its own git, and a task that reuses a helper there widens to it. `flai/cmd/accept.go` (4%): no story is accepted.
- `after`: S-1015, whose ADR names the branch, the worktree, where the state is kept, the landing commit, and the commands; and S-1016, whose classification `flai upgrade status` reads for each file's count per class.
- Tasks: layer 1 T-4318 (start and abandon); layer 2 T-4319 (status and approve) and T-4320 (finish), apart in files and run together; layer 3 T-4321 (the subcommands), which calls both; layer 4 T-4322 (the documents).
- Documents: `An upgrade on its own branch` in `docs/users/flai.md` and `The upgrade session` in `design/system/template.md` are this story's own subsections, apart from S-1016's.
- Forecast 1h, over the 50m `flai forecast` gives for size 25: branch, worktree, and landing on main are tested against real git repositories, which run slower and need more setup than the package's other tests. The delivery is the 17:16 `flai forecast` plays out, moved by the 10m added.
- Cost of delay 54.55 USD a week: `flai cod`'s share of E-0042's 500 USD a week by its 1h of 9h10m. Kept as given.
- 2026-12-20T00:47:15Z: moved to validating: approved by orchestrator at 2026-12-20T00:46:35Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 6a3dc6b642937ae14fb13ac546233fc9c2b0afd7
- Lane: S-1017-20261220T004716Z
- Enqueued verified: 6a3dc6b642937ae14fb13ac546233fc9c2b0afd7
- At: 2026-12-20T00:48:04Z

Verdict: meets all criteria (1–9); flai verify S-1017 passed every step at 6a3dc6b.
- 1: flai/internal/upgrade/session.go, flai/internal/upgrade/session_test.go, flai/cmd/upgrade_session.go
- 2: flai/internal/upgrade/session.go, design/system/template.md
- 3: flai/internal/upgrade/approve.go, flai/internal/upgrade/approve_test.go, flai/cmd/upgrade_session.go
- 4: flai/internal/upgrade/approve.go, flai/internal/upgrade/session.go, flai/internal/upgrade/approve_test.go
- 5: flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go
- 6: flai/internal/upgrade/session.go, flai/cmd/upgrade_session.go, flai/internal/upgrade/session_test.go
- 7: flai/cmd/upgrade.go, flai/cmd/upgrade_session.go
- 8: flai/internal/upgrade/session_test.go, flai/internal/upgrade/approve_test.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session_test.go
- 9: docs/users/flai.md, docs/operators/runbooks/migrate.md, docs/users/flai-reference.md, docs/operators/settings.md, design/system/template.md
