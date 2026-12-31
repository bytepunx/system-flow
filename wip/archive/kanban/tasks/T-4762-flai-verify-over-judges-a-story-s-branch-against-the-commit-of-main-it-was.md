---
id: T-4762
type: task
nature: remediation
title: flai verify --over judges a story's branch against the commit of main it was rebased over, by an ADR
status: done
parent: S-1104
owner: alex
created: 2026-12-30T15:13:15Z
updated: 2026-12-31T08:27:58Z
transitions:
  - to: ready
    at: 2026-12-31T08:02:35Z
    by: agent-S-1104
  - to: in-progress
    at: 2026-12-31T08:02:36Z
    by: agent-S-1104
  - to: done
    at: 2026-12-31T08:27:58Z
    by: agent-S-1104
stream: S-1104
tags: [cli]
touches: [design/adrs/README.md, flai/internal/verify/story.go, flai/internal/verify/over_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 1522
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 606
      output: 21752
      cache_read: 2852657
      cache_write: 203877
      cost: 2.639
    - model: claude-sonnet-5-6
      input: 23
      output: 12251
      cache_read: 951979
      cache_write: 128326
      cost: 0.5386
---
# T-4762 flai verify --over judges a story's branch against the commit of main it was rebased over, by an ADR

## Work

First, since the state job passes the flag this adds. Read the answer on the plan's thread first: it stands over what follows.

The sync step of `flai verify` (`storyRun.behind` in `flai/internal/verify/story.go`) stops on any commit of main outside flai's folders that the branch lacks. The lane's state job runs `flai verify` once per suite, so main's move during the first suite stops the second at sync, whatever the move changed.

1. **The ADR.** Write it with `flai adr new`, refining ADR-0394 and ADR-0397 §4. The decision: a lane's state job has `flai verify` judge the branch against the commit of main its rebase ran over, and the job alone judges main's moves since. Record these with it:
   - Why the sync step stops judging main there: ADR-0397 §4 already gives that judgement to the job, at each step's end and at the landing.
   - The alternative of `--as-acceptance` on the suite runs, and why it lost: it needs a passing report at the head, which the lane's rebase has just moved, and it stops on an overlap, which the job would send back rather than restart.
   - The alternative of the job reading a stop at sync as a restart, and why it lost: it restarts on moves that cannot reach the story, which ADR-0394 choice 6 rules out.
   - An older flai refuses the flag. The branch's own flai has it once the lane's rebase brings in main, and the agent image is kept at the host's release (ADR-0295).
2. **The option.** Add `Over`, a commit, to `StoryOptions`. With it, the run reads that commit in place of main's head: for `baseCommit`, in `behind`, and in `pending`'s trial merge. The report still names the main branch as its `base`. The sync step's note says how many commits of main came after it and that the caller judges them.
3. **The flag.** `flai verify <story> --over <commit>`. Refuse it with `--last`, `--job`, `--sync-only`, and `--as-acceptance`, each with its reason. Refuse a commit git cannot read, or one that is not on the main branch, so that the flag never passes a branch over a commit main does not hold.
4. **The reference.** Run `make flai-reference`, which writes `docs/users/flai-reference.md` and the flag table of `docs/operators/settings.md`.

Without the flag, `flai verify` is unchanged.

## Done when

- A test on a real repository moves main by a path the branch does not change, such as `system-flow.yaml`: `flai verify <story> --all --suite <suite>` stops at sync, and with `--over` the commit the branch was rebased over it passes and runs the suite's tiers.
- Tests cover a main that did not move, and a main that moved by a path the branch changes, which passes too, since the caller judges it.
- Tests cover the failures: a branch that lacks the commit given stops at sync; an unfinished rebase stops at rebase; a commit git cannot read, one that is not on main, and each refused pair of flags exit 2 and run nothing.
- A test shows that pending files of the main checkout that conflict with the branch over the commit given still stop the sync step.
- A test shows that a failing tier still fails the run with `--over`.
- The ADR is accepted, with its index row written.
- `flai test` passes on the changed files, the `settings-index` tier among them.

## Notes
