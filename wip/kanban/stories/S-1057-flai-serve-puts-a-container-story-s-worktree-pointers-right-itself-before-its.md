---
id: S-1057
type: story
nature: improvement
title: flai serve puts a container story's worktree pointers right itself before its close-out starts, in place of telling the operator to run git worktree repair
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T20:59:48Z
updated: 2026-12-24T16:28:31Z
transitions: []
tags: [cli]
topics: [dashboard, container, security]
touches: [flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md]
after: [S-1030]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 341
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 72
          output: 28051
          cache_read: 7837430
          cache_write: 258882
          cost: 4.1999
    - kind: orchestrator
      seconds: 127
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 46
          output: 316
          cache_read: 1502219
          cache_write: 210295
          cost: 0.6476
forecast:
  duration: 50m
  delivery: 2026-12-25T15:05:00Z
  basis: "Its own forecast of 50m; 36th in the pull order with an in-progress limit of 4, behind S-1014, S-0241, S-1034, S-1035, S-1036, S-1037, S-1038, S-1039, S-1040, S-1041, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055 and S-1056."
  by: flai
  at: 2026-12-24T16:28:25Z
finalized:
  by: alex
  at: 2026-12-24T16:28:31Z
---
# S-1057 flai serve puts a container story's worktree pointers right itself before its close-out starts, in place of telling the operator to run git worktree repair

## Goal

When a container story's worktree `.git` file, or its registration's `commondir`, no longer names the main checkout, the close-out refuses and tells the operator to run `git worktree repair` in the main checkout and ask again (`gitPointers` in `flai/internal/serve/verifyjob_container.go`, inventory row A30). flai serve puts the pointers right itself instead, before the close-out's container starts, so no one is told to do anything. The guard stays: a pointer that changes while the job runs, after flai serve put it right, still refuses, since only the container could have changed it.

This is TH-1582 group 4a, which the operator confirmed over a `worktree.repair` method and button: removing the step beats a button (ADR-0385 § 1).

## Acceptance criteria

- [ ] Before a close-out job, or a Rebase and resolve job, runs its first host step for a container story, and before a request reads the verify record for one, flai serve writes the worktree's `.git` file and the registration's `gitdir` and `commondir` from the main checkout's paths when they name anything else. It writes them itself, from the paths it already knows (`storyGitDir`), and runs no git on what the container wrote.
- [ ] It puts them right only while no container of the story runs, neither the agent's nor a close-out's. While one runs, the request is refused as today, with words that say a container of the story is running and that it can be asked again once the container has stopped, and no command.
- [ ] The job's log says what each pointer named and what flai serve wrote, so that the operator can see what the container had changed.
- [ ] `gitPointers` still refuses a pointer that changes after the repair, before each commit and each sync. Its words name no command: they say the container changed the pointer during the job, and that the next request puts it right.
- [ ] Tests cover a pointer put right before the job, a repair refused while a container runs, and a change during the job still refused. `design/system/flai-cli.md` describes the repair where it describes `gitPointers`, and the operators guide names no `git worktree repair`.

## Tasks
- T-4489 flai serve writes a container story's worktree pointers from the main checkout before its close-out and its record read, and gitPointers names no command
- T-4490 The Rebase and resolve job puts a container story's worktree pointers right before its sync
- T-4491 The flai design describes the pointer repair, and the operators guide names no git worktree repair

## Notes

Drafted by planner-E-0043 on 2026-12-23 for TH-1582 group 4a.

### Planning

Revisited by planner-S-1057 on 2026-12-23 against main's code. The three tasks and their layers stand. On TH-1614, T-4490 gained a state job test and its touch.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/verifyjob_container.go` | Declared, and design: row A30 names `gitPointers` there, and the close-out's `commit` and `sync` call it. The repair goes beside it. |
| `flai/internal/serve/verifyjob.go`, `verifyjob_test.go` | Declared, and layout: `verifyPass.answer` calls `gitPointers` before it reads the record for a container story, and `verifyjob_test.go` holds the `gitPointers` tests. |
| `flai/internal/serve/resolvejob.go`, `resolvejob_test.go` | Declared, and layout: `branchRebase.rebase` checks `gitPointers` before and after its sync. S-1031, S-1034, and S-1043 change `resolvejob.go` too; a trial merge judges it. |
| `flai/internal/serve/statejob_test.go` | Layout, agreed on TH-1614: the validating lane's state job runs the same `branchRebase.rebase`, and T-4490 tests the repair there. |
| `design/system/flai-cli.md` | Declared, and design: its close-out section says that `gitPointers` refuses, naming `git worktree repair`. |
| `docs/operators/index.md` | Declared, and criterion 5: its close-out paragraph names the refusal's fix, and S-1030 adds a shell-list row for this gap. |
| `docs/users/flai.md` | Declared, co-change, and layout: its close-out table has a row for this refusal, naming `git worktree repair`. |

`flai touches suggest` lists nothing more that the story changes. Its top co-change paths, `docs/users/flai-reference.md` (22%) and `docs/operators/settings.md` (17%), are generated from flags and settings, and this story adds neither.

Not taken:

- `flai/internal/serve/statejob.go`. The state job rebases through `branchRebase.rebase` and closes out through `containerCloseOut`, so T-4489's and T-4490's repair reaches it with no change there.
- `flai/internal/serve/autoresolve.go`. Its `behindMain` look skips a container story whose pointers are wrong, and it keeps that check, as agreed on TH-1614. It gets the new words through `gitPointers`.
- `flai/internal/storygit/mounts.go`, whose refusals name `git worktree repair` for a registration that is missing or a repository that moved. Those are not row A30, and a missing registration is not something flai serve can rebuild from known paths.

No folder touch.

Tasks in two layers: T-4489; then T-4490 and T-4491.

`after`: S-1030. S-1030 adds to `docs/operators/index.md`'s shell list the row "Repair a story worktree's git pointers, with `git worktree repair`", marked a gap until this story. T-4491 removes that row, so it needs S-1030's change on main. This story also builds on S-1030's inventory row A30 and on the decision, in TH-1582, that flai serve repairs the pointers rather than offering a button.

Figures:

- Forecast 50m, kept above `flai forecast`'s 26m (size 13: 5 criteria, 8 touches). The code is small, but it is a guard on the git the host runs. The tests change pointers before and during a job, in two jobs, the state job, and a record read. Delivery 2026-12-25T12:26:00Z is `flai forecast`'s 12:02, moved by the 24m the raise adds.
- Cost of delay: none yet. `flai cod` refuses, since neither this story nor E-0043 has inputs. The input is asked for on TH-1580, on the epic, where the orchestrator's recommendation of `time_lost_per_cycle: 3h` awaits the operator. The value is written on the next planner run once it is set.
