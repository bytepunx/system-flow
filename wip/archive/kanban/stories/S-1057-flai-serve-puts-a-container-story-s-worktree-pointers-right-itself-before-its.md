---
id: S-1057
type: story
nature: improvement
title: flai serve puts a container story's worktree pointers right itself before its close-out starts, in place of telling the operator to run git worktree repair
status: done
parent: E-0043
owner: alex
created: 2026-12-23T20:59:48Z
updated: 2026-12-29T09:03:03Z
transitions:
  - to: ready
    at: 2026-12-24T22:34:05Z
    by: alex
  - to: in-progress
    at: 2026-12-25T23:27:08Z
    by: agent-S-1057
  - to: review
    at: 2026-12-26T00:19:12Z
    by: agent-S-1057
  - to: validate
    at: 2026-12-28T18:56:03Z
    by: flai
  - to: in-progress
    at: 2026-12-28T19:15:29Z
    by: flai
  - to: review
    at: 2026-12-28T19:53:48Z
    by: agent-S-1057
  - to: in-progress
    at: 2026-12-28T23:35:02Z
    by: alex
  - to: review
    at: 2026-12-29T02:14:24Z
    by: agent-S-1057
  - to: validate
    at: 2026-12-29T06:20:10Z
    by: flai
  - to: in-progress
    at: 2026-12-29T06:20:21Z
    by: flai
  - to: review
    at: 2026-12-29T06:45:02Z
    by: agent-S-1057
  - to: in-progress
    at: 2026-12-29T07:41:09Z
    by: flai
  - to: review
    at: 2026-12-29T08:07:31Z
    by: agent-S-1057
  - to: validate
    at: 2026-12-29T08:45:05Z
    by: flai
  - to: done
    at: 2026-12-29T09:03:03Z
    by: alex
tags: [cli]
topics: [dashboard, container, security]
touches: [flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, design/issues/I-0559-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md, design/issues/summary.md, design/issues/I-0574-the-validating-lane-s-state-job-checks-a-story-with-flai-serve-s-own-flai-older.md]
after: [S-1030]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 20674
  priced_by: harness
  turns:
    - day: 2026-12-25
      ceremony: 2
      work: 26
    - day: 2026-12-26
      ceremony: 1
      work: 18
    - day: 2026-12-28
      ceremony: 6
      test_runs: 1
      work: 94
    - day: 2026-12-29
      ceremony: 3
      work: 65
  subagents:
    - type: general-purpose
      runs: 3
      calls: 58
      cost: 2.1919
      last: 2026-12-25T23:51:36Z
  models:
    - model: claude-opus-5-5
      input: 2323
      output: 155212
      cache_read: 44625728
      cache_write: 1717660
      cost: 24.1661
  strategic:
    - kind: planner
      seconds: 494
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 104
          output: 38959
          cache_read: 8835401
          cache_write: 321597
          cost: 5.1195
    - kind: orchestrator
      seconds: 1069
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 50
          output: 202
          cache_read: 1421452
          cache_write: 98658
          cost: 0.1085
        - model: claude-opus-5-5
          input: 56
          output: 383
          cache_read: 1755686
          cache_write: 254007
          cost: 0.7605
        - model: claude-opus-5-6
          input: 126
          output: 706
          cache_read: 5650157
          cache_write: 845220
          cost: 7.6543
        - model: claude-sonnet-5-6
          input: 50
          output: 310
          cache_read: 1612299
          cache_write: 366990
          cost: 1.006
forecast:
  duration: 50m
  delivery: 2026-12-26T00:35:00Z
  basis: "Its own forecast of 50m; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1045, S-1056 and S-0241."
  by: flai
  at: 2026-12-25T23:26:54Z
finalized:
  by: alex
  at: 2026-12-24T16:28:31Z
evidence:
  - criterion: "Before a close-out job, or a Rebase and resolve job, runs its first host step for a container story, and before a request reads the verify record for one, flai serve writes the worktree's `.git` file and the registration's `gitdir` and `commondir` from the main checkout's paths when they name anything else. It writes them itself, from the paths it already knows (`storyGitDir`), and runs no git on what the container wrote."
    commit: 5d09b7c582b4e6694fecc7269d9751de236ae15b
    files: [flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob.go, flai/internal/serve/resolvejob.go]
    test: "TestPutGitPointersRightWritesEachWrongPointerAndSaysWhatItNamed, TestAContainerStorysCloseOutPutsRedirectedGitFilesRight, TestAContainerResolvePutsItsGitPointersRightBeforeItsSync, TestAContainerStateJobPutsItsGitPointersRightBeforeItsRebase; close-out passed at the head"
    by: agent-S-1057
    at: 2026-12-29T08:50:53Z
  - criterion: It puts them right only while no container of the story runs, neither the agent's nor a close-out's. While one runs, the request is refused as today, with words that say a container of the story is running and that it can be asked again once the container has stopped, and no command.
    commit: 5d09b7c582b4e6694fecc7269d9751de236ae15b
    files: [flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob_test.go]
    test: TestACloseOutRefusesToPutGitPointersRightWhileAnyContainerOfTheStoryRuns, TestACloseOutRefusesToPutGitPointersRightWhileTheAgentsContainerRuns, TestAContainerResolveRefusesToPutGitPointersRightWhileTheAgentsContainerRuns
    by: agent-S-1057
    at: 2026-12-29T08:50:54Z
  - criterion: The job's log says what each pointer named and what flai serve wrote, so that the operator can see what the container had changed.
    commit: 5d09b7c582b4e6694fecc7269d9751de236ae15b
    files: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/resolvejob.go]
    test: TestTheGitPointersARequestPutsRightBeginItsJobsLog, TestAContainerCloseOutPutsItsGitPointersRightBeforeItsFirstStep, TestAContainerResolvePutsItsGitPointersRightBeforeItsSync
    by: agent-S-1057
    at: 2026-12-29T08:50:56Z
  - criterion: "`gitPointers` still refuses a pointer that changes after the repair, before each commit and each sync. Its words name no command: they say the container changed the pointer during the job, and that the next request puts it right."
    commit: 5d09b7c582b4e6694fecc7269d9751de236ae15b
    files: [flai/internal/serve/verifyjob_container.go, flai/internal/serve/resolvejob.go]
    test: TestAPointerChangedDuringTheJobIsStillRefused, TestAPointerChangedDuringAResolvesSyncIsStillRefused
    by: agent-S-1057
    at: 2026-12-29T08:50:57Z
  - criterion: "Tests cover a pointer put right before the job, a repair refused while a container runs, and a change during the job still refused. `design/system/flai-cli.md` describes the repair where it describes `gitPointers`, and the operators guide names no `git worktree repair`."
    commit: 5d09b7c582b4e6694fecc7269d9751de236ae15b
    files: [flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, design/system/flai-cli.md, docs/operators/index.md]
    test: "flai test go-test and markdown passed; grep finds no git worktree repair in docs/operators/index.md; close-out passed at the head"
    by: agent-S-1057
    at: 2026-12-29T08:50:58Z
---
# S-1057 flai serve puts a container story's worktree pointers right itself before its close-out starts, in place of telling the operator to run git worktree repair

## Goal

When a container story's worktree `.git` file, or its registration's `commondir`, no longer names the main checkout, the close-out refuses and tells the operator to run `git worktree repair` in the main checkout and ask again (`gitPointers` in `flai/internal/serve/verifyjob_container.go`, inventory row A30). flai serve puts the pointers right itself instead, before the close-out's container starts, so no one is told to do anything. The guard stays: a pointer that changes while the job runs, after flai serve put it right, still refuses, since only the container could have changed it.

This is TH-1582 group 4a, which the operator confirmed over a `worktree.repair` method and button: removing the step beats a button (ADR-0385 § 1).

## Acceptance criteria

- [x] Before a close-out job, or a Rebase and resolve job, runs its first host step for a container story, and before a request reads the verify record for one, flai serve writes the worktree's `.git` file and the registration's `gitdir` and `commondir` from the main checkout's paths when they name anything else. It writes them itself, from the paths it already knows (`storyGitDir`), and runs no git on what the container wrote.
- [x] It puts them right only while no container of the story runs, neither the agent's nor a close-out's. While one runs, the request is refused as today, with words that say a container of the story is running and that it can be asked again once the container has stopped, and no command.
- [x] The job's log says what each pointer named and what flai serve wrote, so that the operator can see what the container had changed.
- [x] `gitPointers` still refuses a pointer that changes after the repair, before each commit and each sync. Its words name no command: they say the container changed the pointer during the job, and that the next request puts it right.
- [x] Tests cover a pointer put right before the job, a repair refused while a container runs, and a change during the job still refused. `design/system/flai-cli.md` describes the repair where it describes `gitPointers`, and the operators guide names no `git worktree repair`.

## Tasks
- T-4489 flai serve writes a container story's worktree pointers from the main checkout before its close-out and its record read, and gitPointers names no command
- T-4490 The Rebase and resolve job puts a container story's worktree pointers right before its sync
- T-4491 The flai design describes the pointer repair, and the operators guide names no git worktree repair

## Notes

Drafted by planner-E-0043 on 2026-12-23 for TH-1582 group 4a.

### Planning

Revisited by planner-S-1057 on 2026-12-24, after the operator finalized the story and S-1030 was accepted, against main's code. The three tasks, their touches, and their two layers stand.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/verifyjob_container.go` | Declared, and design: row A30 names `gitPointers` there (line 344), and the close-out's `commit` and `sync` call it (lines 175, 185). The repair goes beside it. |
| `flai/internal/serve/verifyjob.go`, `verifyjob_test.go` | Declared, and layout: `verifyPass.answer` calls `gitPointers` (line 448) before it reads the record for a container story, and `verifyjob_test.go` holds the `gitPointers` tests. |
| `flai/internal/serve/resolvejob.go`, `resolvejob_test.go` | Declared, and layout: `branchRebase.rebase` checks `gitPointers` before and after its sync (lines 198, 210). S-1043 changes `resolvejob.go` too; a trial merge judges it. |
| `flai/internal/serve/statejob_test.go` | Layout, agreed on TH-1614: the validating lane's state job runs the same `branchRebase.rebase`, and T-4490 tests the repair there. |
| `design/system/flai-cli.md` | Declared, and design: its close-out section (line 476) says that `gitPointers` refuses, naming `git worktree repair`. |
| `docs/operators/index.md` | Declared, and criterion 5: S-1030 added the shell-list row "Repair a story worktree's git pointers, with `git worktree repair`" (line 61), marked a gap until this story, and the close-out paragraph (line 382) names the refusal's fix. |
| `docs/users/flai.md` | Declared, co-change, and layout: its close-out table's row (line 755) says the close-out is refused, naming `git worktree repair`. |

`flai touches suggest` lists nothing more that the story changes. Its top co-change paths, `docs/users/flai-reference.md` (21%) and `docs/operators/settings.md` (17%), are generated from flags and settings, and this story adds neither.

Not taken:

- `flai/internal/serve/statejob.go`. The state job rebases through `branchRebase.rebase` and closes out through `containerCloseOut`, so T-4489's and T-4490's repair reaches it with no change there.
- `flai/internal/serve/autoresolve.go`. Its `behindMain` look (line 233) skips a container story whose pointers are wrong, and it keeps that check, as agreed on TH-1614. It gets the new words through `gitPointers`.
- `design/system/flaiover-dashboard.md`. Inventory row A30's place already reads "flai serve repairs the worktree's pointers itself", which stays true once this story is done.
- `flai/internal/storygit/mounts.go`, `flai/internal/check/gitcompat.go` (row B144), and the other `git worktree repair` mentions in `docs/users/flai.md` (lines 626, 1208, 1213). They are for a missing registration or relative worktree paths, not row A30, and flai serve cannot rebuild a missing registration from known paths.

No folder touch.

Tasks in two layers: T-4489; then T-4490 and T-4491.

`after`: S-1030, now done. S-1030 wrote the row in `docs/operators/index.md`'s shell list that T-4491 removes, inventory row A30 in `design/system/flaiover-dashboard.md`, and the decision, settled on TH-1582, that flai serve repairs the pointers rather than offering a button. This story reads all three on main.

Figures:

- Forecast 50m, kept above `flai forecast`'s 28m (size 14: 5 criteria, 9 touches). The code is small, but it is a guard on the git the host runs. The tests change pointers before and during a job, in two jobs, the state job, and a record read. Delivery 2026-12-25T14:28:00Z is `flai forecast`'s 14:06, at 33rd in the pull order, moved by the 22m the raise adds.
- Cost of delay: none yet. `flai cod` still refuses, since neither this story nor E-0043 has inputs. The input is asked for on TH-1580, on the epic, where the orchestrator's recommendation of `time_lost_per_cycle: 3h` awaits the operator. The value is written on the next planner run once it is set.
- 2026-12-28T18:56:03Z: moved to validate: approved by alex at 2026-12-28T18:53:59Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-28T19:15:29Z: moved to in-progress: state job S-1057-20261228T185611Z on entering validate: suite smoke failed: flai verify S-1057 --all --suite smoke exited 1: verify: S-1057 stopped at sync (failed); its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1057.state.log
- 2026-12-28T23:35:02Z: moved to in-progress: The incorrect criteria must be corrected
- 2026-12-29T06:20:10Z: moved to validate: approved by orchestrator at 2026-12-29T02:35:23Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-29T06:20:21Z: moved to in-progress: state job S-1057-20261229T062011Z on entering validate: suite integration failed: flai verify S-1057 --all --suite integration exited 1: verify: S-1057 stopped at check (failed); its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1057.state.log
- 2026-12-29T07:41:09Z: moved to in-progress: the operator alex replied on TH-1698: "Confirmed the recommendation of 2026-12-29T06:25:33Z orchestrator."
- 2026-12-29T08:45:05Z: moved to validate: approved by alex at 2026-12-29T08:09:39Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
