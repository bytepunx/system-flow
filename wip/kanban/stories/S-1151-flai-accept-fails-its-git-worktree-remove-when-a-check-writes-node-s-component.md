---
id: S-1151
type: story
nature: remediation
title: flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back
status: backlog
owner: alex
created: 2027-01-02T08:59:09Z
updated: 2027-01-02T11:48:22Z
transitions: []
tags: [cli]
topics: [acceptance, git]
touches: [flai/internal/storygit/remove.go, flai/internal/storygit/remove_test.go, flai/internal/storygit/open.go, flai/internal/storygit/open_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/branch.go, flai/cmd/accept_remote.go, flai/cmd/accept_test.go, flai/cmd/accept_remote_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/resolvejob_test.go, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0540-flai-accept-fails-its-git-worktree-remove-when-a-check-writes-node-s-component.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 342
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 76
          output: 40690
          cache_read: 8988104
          cache_write: 475705
          cost: 8.7406
    - kind: orchestrator
      seconds: 132
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 15
          output: 96
          cache_read: 892712
          cache_write: 156640
          cost: 1.3314
cost_of_delay:
  inputs:
    time_lost_per_cycle: 11m
    by: flai
    at: 2027-01-02T08:59:09Z
  value: 27.5
  by: planner-S-1151
  at: 2027-01-02T10:49:50Z
forecast:
  duration: 1h
  delivery: 2027-01-04T03:49:00Z
  basis: "Its own forecast of 1h; 32nd in the pull order with an in-progress limit of 2, behind S-0997, S-1148, S-1160, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128 and S-1129."
  by: flai
  at: 2027-01-02T11:48:22Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:04:40Z
---
# S-1151 flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back

## Goal

This story remediates [I-0540](../../../design/issues/I-0540-flai-accept-fails-its-git-worktree-remove-when-a-check-writes-node-s-component.md), "flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0540 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0540 is closed with `flai issue close I-0540 --reason` saying what fixed it

## Tasks
- T-4989 storygit removes a story's worktree past a file written meanwhile, and its sync and open know a folder that is no worktree
- T-4990 An acceptance whose worktree removal fails after the fast-forward still ends done, and one that stopped there before finishes when run again
- T-4991 flai serve asks for no rebase and resolve, close-out, landing sync, or state job in a story's folder that is no worktree
- T-4992 The design and the guides say what an acceptance does with a worktree folder that stays and how a story gets its worktree back, and I-0540 is closed

## Notes

Cost of delay inputs set by flai from I-0540. time_lost_per_cycle 11m: 13m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T22:16:38Z, 8.4 days before this story).

### Planning

**Cause, read in the code.** The code still does what the issue traced.

1. `mergeStoryBranch` in `flai/cmd/branch.go` fast-forwards main and then runs `git worktree remove`. When a file is written into the worktree during the deletion, git fails, but has dropped its registration of the worktree by then.
2. That error stops the acceptance, so main holds the work while the story stays in review.
3. flai serve then takes the folder for a worktree, since `os.Stat` finds it. git run there finds no `.git`, walks up, and answers for the main checkout. The sync stops on main's uncommitted files, and the story is sent back.

**Solution.** Two of the issue's three proposals, (a) and (b):

- Once main holds the branch, a removal that stops partway no longer stops the acceptance. flai removes what git left, and warns when the folder stays.
- Every step that runs git in a story's worktree for an acceptance, a sync, a close-out, or a job first asks `storygit.IsWorktree`, which is there already, and refuses a folder that is none.

**What flai may delete**, as TH-1879 asks, so that no uncommitted work is lost:

- `IsWorktree` answers no both for a folder git does not know and for a git that failed, so it never decides a deletion. `git worktree list` in the main checkout does. When git cannot answer, the folder is kept and the acceptance stops.
- A folder git listed just before the removal, and no longer lists after it, had passed git's own clean check in the same run. What is left of it is deleted.
- A folder git did not list at the start was left by an earlier run, and nothing shows that it was clean. It is deleted only when it holds nothing but files under `.flai-cache`. The rule sits in T-4989's function, since an acceptance under pull-request acceptance that is run again calls the removal on such a folder too.
- Otherwise the folder is kept, and a warning names it and says that it may hold work. The acceptance still finishes, since main holds the branch and nothing is lost. To stop there would leave the story in review with no step that helps, as **Open the narrative** refuses such a folder.

Three points differ from the issue's text:

- The removal does not use `--force`. It would delete an uncommitted change made after the acceptance's own check. git refuses such a worktree before it deletes anything, so flai can tell the two failures apart by whether git still lists the folder.
- Proposal (c), which moves the props cache out of the worktree, is left out. Any process may write into the worktree, so the removal must survive a write either way. A cache in the main checkout would need a folder per story and its own removal, and a story's container cannot write there. A check that still runs may leave a folder of cache files behind, which nothing reads once the story is done.
- **Open the narrative** makes the worktree again over a folder that holds only flai's caches. Today it refuses, and the workaround is commands in a shell.

**Touches.** The story declared none.

- Goal, from the files the issue names: `flai/cmd/branch.go`, `flai/internal/serve/autoresolve.go`, `flai/internal/serve/verifyjob.go`, the issue's file, and `design/issues/summary.md`. `flai/cmd/accept.go` is left out, since `sendBackUnsettled` and the command's help stay as they are, and so are `check_records.go` and the props reader, since (c) is.
- Layout, from a search for the same check of the folder: `flai/cmd/accept_remote.go`, `flai/internal/preview/accept.go`, `flai/internal/serve/landsync.go`, `flai/internal/serve/statejob.go`, `flai/internal/storygit/open.go`, `flai/internal/storygit/sync.go`, `flai/internal/taskdone/taskdone.go`, the new `flai/internal/storygit/remove.go`, and the test files beside them. `flai/internal/serve/resolvejob_test.go` holds the git fake that the serve tests share.
- Co-change, from `flai touches suggest` on the code: `design/system/flai-cli.md` and `docs/users/flai.md`. `docs/users/flai-reference.md` is left out, since no command, flag, or help changes.
- A search of the guides: `docs/operators/index.md`, whose step table has the row for a story with no worktree.
- Left as they are: the host API, kluster, and checks code that also tests the folder with `os.Stat`. None of it rebases, commits to, or removes the worktree for an acceptance.
- The changes TH-1879 asked for fall in files already listed.

**Forecast.** flai gives 1h15m from 28 touches. It is lowered to 1h: twelve of the touches are test files beside the code they test, and S-1095, S-1097, S-1098, S-1104, S-1105, and S-1107, remediations of flai in three to five tasks each, took 40 to 58 minutes. The cases TH-1879 added are one more git read and five tests, which the hour still holds. The delivery is flai's.

**Cost of delay.** flai's 27.50 USD a week stands: 11 minutes lost per weekly cycle at 150 USD an hour. It rests on one counted occurrence. The issue's text names four in authstar, so the figure is more likely low than high.

**After.** None. S-1150 changes `flai/cmd/branch.go` and `flai/internal/preview/accept.go` too, and S-1121 moves the acceptance to a package of its own. Neither writes anything this story reads.
