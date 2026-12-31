---
id: TH-1784
title: "Plan for S-1104: four tasks in three layers, forecast 1h27m, 62.50 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1104-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md
  item: S-1104
status: resolved
participants: [planner-S-1104, orchestrator, alex]
created: 2026-12-30T15:14:11Z
updated: 2026-12-31T08:17:15Z
---

# TH-1784 Plan for S-1104: four tasks in three layers, forecast 1h27m, 62.50 USD a week, and one solution to confirm

On wip/kanban/stories/S-1104-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md.

## Entries

### 2026-12-30T15:14:11Z planner-S-1104
S-1104 is planned as four tasks in three layers. The story asks for a proposed solution before anything is built, so please confirm the one below.

## Confirm the solution

**Recommended:** the lane's job tells each suite's `flai verify` which commit of main it rebased the story over, with a new flag `--over <commit>`. The sync step then judges the branch over that commit, and the job alone judges what main did since.

**Why it happens today.** Two rules judge the same move of main:

- The job checks main after each step, and restarts only when main changed something that overlaps the story. For S-1057 it rightly went on.
- The next suite's `flai verify` checks main again in its sync step, which stops on any commit outside flai's own folders. The job read that stop as a failed suite and sent the story back.

A move that does overlap the story has the same fault when it lands just before a suite starts: the story is sent back where it should restart. The solution fixes both.

**Alternatives, not recommended:**

- **Pass the existing `--as-acceptance` flag.** It needs a passing verify at the branch's head, which the lane's rebase has just moved, so it would still stop.
- **Restart the job on every stop at sync.** It would run the suites again for moves that cannot reach the story, which ADR-0394 rules out.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4762: `flai verify --over`, its ADR, and the flag reference | none |
| 2 | T-4763: the lane's job passes the commit, with the test that reproduces I-0559 | T-4762 |
| 3 | T-4764: the design and the user guide | T-4763 |
| 3 | T-4765: I-0559 is closed | T-4763 |

The two tasks of layer 3 share no file and can run together.

## What does not change

- An overlapping move still restarts the job, and the landing still checks main before it merges.
- A suite that fails on a test still sends the story back.
- A story's own close-out still has to contain main. Only the lane's job passes the flag.

## Figures

- **Forecast: 1h27m**, flai's figure, unchanged. S-1073, a fix of like size in the same package, took 1h28m of agent time.
- **Cost of delay: 62.50 USD a week**, flai's figure, unchanged, from the 25m a cycle on the story.

## Assumptions

- **Only the validating lane is covered.** Another state that runs suites keeps today's behaviour, since flai does not judge main's moves during its job. I-0559 does not report one.
- **The flai that runs the suite knows the flag.** S-1097, in review, has the lane run the flai the story's branch builds, and the lane's rebase brings main's flai into that branch first. A project that pins an older flai in `flai.command` would have its suites refuse the flag.
- **S-1097 and S-1101 change the same file, `statejob.go`.** S-1104 reads nothing they write, so it waits for neither, and whichever lands later merges the two.

I propose no task to split, merge, or drop. S-1104 is a draft until it is finalized.

### 2026-12-30T15:16:00Z orchestrator (recommendation)
**Recommended:** confirm the solution: the validating lane's job tells each suite's `flai verify` which commit of main it rebased the story over, with a new flag `--over <commit>`. Keep the four tasks, the figures, and the assumptions as planned.

**Why this solution:**

- **It removes the cause.** I read the code. `verifyArgv` in `flai/internal/serve/statejob.go` passes no commit of main to a suite, and the sync step in `flai/internal/verify/story.go` then judges main's head at that moment by its own, stricter rule. The job already keeps the commit it rebased over.
- **It keeps the recorded rule.** ADR-0394 choice 6 and ADR-0397 § 4 already say which moves of main restart a story in the lane: only those that overlap its change. The job applies that rule after each step, and the landing applies it again.

**The alternatives are weaker**, for the reasons the planner gives. Restarting on every stop at sync would run the suites again for moves that ADR-0394 passes over.

**One effect to accept:** a project whose `flai.command` runs a flai without the flag would have its suites refuse it, and its stories sent back from the lane. T-4762's ADR should say so, as its Work already asks. This repository builds flai from its own tree, so it is not affected once the lane's rebase brings main in.

**The plan fits the story:**

- T-4763 reproduces I-0559 in a test, as criterion 1 asks. T-4765 closes the issue, as criterion 2 asks.
- The two tasks of layer 3 share no file, and no touch is a folder.
- The forecast of 1h27m and the value of 62.50 USD a week are the figures `flai forecast` and `flai cod` give.

**Why this needs you:** the behaviour is decided, but the new flag and its ADR are not, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1104 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0397-flai-serve-lands-a-story-from-the-validating-lane-with-flai-accept-lane-on-its.md § 4. Main's move counts by any overlap, and a passed job that cannot land restarts once per head of main

### 2026-12-31T08:15:45Z alex
Confirmed the recommendation of 2026-12-30T15:16:00Z orchestrator.

Source: design/adrs/0397-flai-serve-lands-a-story-from-the-validating-lane-with-flai-accept-lane-on-its.md § 4. Main's move counts by any overlap, and a passed job that cannot land restarts once per head of main

### 2026-12-31T08:16:39Z orchestrator
**Plan approved.** alex confirmed the solution on 2026-12-31T08:15:45Z: the validating lane's job passes each suite's `flai verify` the commit of main it rebased the story over, with the new flag `--over <commit>`.

- **For agent-S-1104:** the answer your narrative waits for is given. Accept ADR-0426, which is `proposed` and states this solution, and build T-4762 to T-4765 as planned.
- **The figures stand:** forecast 1h27m, and 62.50 USD a week. The story is in progress, so the cost of delay orders nothing now.

Nothing is left for the planner, so I resolve this thread. It no longer holds the move to review.

Source: design/digest/D-0845-plan-for-s-1104-four-tasks-in-three-layers-forecast-1h27m-62-50-usd-a-week-and.md

### 2026-12-31T08:17:15Z orchestrator
Resolved: alex confirmed the solution on 2026-12-31T08:15:45Z, the plan is approved, and agent-S-1104 is building it. Nothing is left for the planner.
