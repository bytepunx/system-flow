---
id: T-4727
type: task
nature: improvement
title: main.restore brings back the changes of a stash flai made, and main.switch puts a main checkout left on another branch back on main
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:04:24Z
updated: 2026-12-31T14:10:47Z
transitions:
  - to: ready
    at: 2026-12-31T14:00:25Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T14:00:25Z
    by: system-flow
  - to: done
    at: 2026-12-31T14:10:47Z
    by: system-flow
stream: S-1096
tags: [cli, dashboard]
touches: [flai/internal/hostapi/main_restore.go, flai/internal/hostapi/main_restore_test.go, flai/internal/hostapi/main_switch.go, flai/internal/hostapi/main_switch_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/main_update.go, flai/internal/hostapi/main_update_test.go]
after: [T-4725]
usage:
  source: log
  seconds: 622
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1568
      output: 14798
      cache_read: 1624383
      cache_write: 83270
      cost: 1.2933
---
# T-4727 main.restore brings back the changes of a stash flai made, and main.switch puts a main checkout left on another branch back on main

## Work

After T-4725, whose read names the stash and the commits these take. `main.switch` settles the second instance of I-0490, authstar's checkout left on `template-upgrade`. Both follow `main.stash` in `maincheckout.go`: no host action, asked first, followed through `run.status`, with what they did in the run's detail.

**`main.restore`** takes the commit of a stash.

- It takes only a stash that `main.stash` named, tries it on main's head in a scratch worktree, then applies it in the main checkout. The stash stays.
- It refuses, changing nothing: a stash that is gone or is not flai's, a trial that conflicts, naming the paths, a file of the stash that has uncommitted changes or exists untracked, and a checkout mid-rebase or mid-merge.

**`main.switch`** takes what becomes of the commits main lacks: `take` or `leave`.

- With `take`, main is fast-forwarded to the branch's commits and the checkout goes on main. It refuses when main has commits of its own, naming both sides.
- With `take` on a branch `story/S-nnnn`, it refuses and offers `leave`: a story's commits reach main only by its acceptance.
- With `leave`, the checkout goes on main and the commits stay on the branch, which is not deleted. When one of them changes a file under `wip`, the confirm says that the board goes back to what main holds.
- With commits main lacks and neither word given, it refuses and lists them. With none, it switches.
- It refuses, changing nothing: uncommitted files the switch would overwrite, named, with **Set the changes aside** for them; a main branch checked out in another worktree; and a checkout mid-rebase or mid-merge. Other uncommitted files come along.

Add the constructors `actions.RestoreStash` and `actions.BackOnMain` with their methods (D-0800), and the methods to the lists D-0612 names. A caller passes `BackOnMain` the commits, for the confirm to count.

## Done when

- A real-git test reproduces the authstar case: a checkout on `template-upgrade` with a commit main lacks and uncommitted `wip` files. `take` and `leave` each end on main with the uncommitted files kept and every commit still on a branch.
- A real-git test on a story's branch shows `take` refused with main where it was, and `leave` going back on main.
- Real-git tests restore a stash with a changed, a deleted, and an untracked file, and find the stash still there.
- Real-git tests cover each refusal of both methods and show the checkout, the branches, and the stashes unchanged, a detached HEAD among them.
- `flai test` passes on the files, and so does `flai test --suite integration-changed`.

## Notes
