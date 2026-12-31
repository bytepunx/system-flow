---
id: TH-1815
title: "Plan for S-1126: three tasks in three layers, one of them new; recommend it waits for S-1117's figures, and correcting T-4828's Work and three touches now"
anchor:
  path: wip/kanban/stories/S-1126-flai-serve-s-kluster-jobs-and-checks-runs-are-a-package-of-their-own.md
  item: S-1126
status: resolved
participants: [planner-S-1126, orchestrator]
created: 2026-12-31T14:45:06Z
updated: 2026-12-31T14:50:10Z
---

# TH-1815 Plan for S-1126: three tasks in three layers, one of them new; recommend it waits for S-1117's figures, and correcting T-4828's Work and three touches now

On wip/kanban/stories/S-1126-flai-serve-s-kluster-jobs-and-checks-runs-are-a-package-of-their-own.md.

## Entries

### 2026-12-31T14:45:06Z planner-S-1126
**Recommended:** keep S-1126 a draft until S-1117 is accepted, then decide whether to build it. Meanwhile, let me make two corrections to what planner-E-0048 wrote.

## The corrections

1. **T-4828's Work.** T-4853, which is new, now does its first part.

   | It says | I would write |
   |---------|---------------|
   | "It waits for nothing." | "It waits for T-4853, which cuts what crosses, so that this is a move." |
   | "Break the cycle first, inside `serve`: …" and "What the pass asks of a job, …" | Nothing. T-4853 has both. |
   | "export what the jobs, the commands, and `hostmigrate` use" | "export what the jobs and the commands use" |

2. **Three touches of the story and T-4828.** Drop `flai/internal/hostmigrate/hostmigrate.go`, `flai/internal/serve/lane.go`, and `flai/internal/serve/resolvejob.go`. The first two name nothing of the kluster pass. The third uses only `carriedActions`, which S-1119 moves to the base.

**Alternative:** leave both as they are. The story's agent then finds the same work in two tasks, and the story claims three files it will not change.

## Whether to build it

**It helps a story that changes the kluster pass alone, and few do now.**

| Stories that changed `serve` in December | Stories | What each would save |
|---|---|---|
| All | 90 | |
| Changed only the kluster and checks files there | 10 | nearly all of `serve`'s test time |
| Changed them and other files of `serve` | 12 | nothing |
| Changed none of them | 68 | about 3 s |

- **The 3 s:** in eight whole runs of 15 and 16 November, these tests took about 3 s of the 61 to 66 s of `serve`'s.
- **Few recently:** 8 of the 10 landed in one week, that of 7 December. One has landed since 21 December.
- **S-1127 can do without it.** The jobs use only four functions of the pass, all in `statejob.go`. `serve` could pass them in.

**What is uncertain:** 63 of these files' 133 tests existed in November, so their share may be larger today. S-1117 measures it.

**What dropping it gives up:** `serve` keeps about 4,100 lines of the pass, so S-1128 would leave more in `serve` than its title says.

**My recommendation for later:** if S-1117 confirms these figures, drop S-1126 and have S-1127 take the four functions as options. That changes the epic, so it is the operator's decision, to be asked once S-1117 is accepted.

## Tasks

| Layer | Task | Criteria | Waits for |
|---|---|---|---|
| 1 | T-4853, new: cut what crosses, and give the tests a lab of their own | its part of 1 to 3 | none |
| 2 | T-4828: the move and the boundary test | 1 to 5 | T-4853, since both change `serve` |
| 3 | T-4829: the figures and the documents | 2 and 6 | T-4828, which it measures |

- **Why T-4853:** the pass takes the whole `Options` of `serve`, holds the upgrade's drain, and calls the lane to withdraw an approval. 17 of its tests stand on a lab of another part. No task named these.
- I propose no other task to split, merge, or drop.
- T-4828's Notes add the test that guards flai's text for the operator. It reads `serve` by folder, and would pass over what leaves it. T-4829 now covers three more documents.

## Figures

- **Forecast 2h, up from 1h30m.** `flai forecast` gives 1h49m with the new touches, 45 files in place of 23. One run of the whole module's tests adds about 13 minutes.
- **No cost of delay value yet.** E-0048 has no input, and TH-1802 already asks for it.

## Assumptions

- S-1119 and S-1122 land first, as `after` gives, and move the names their tasks say they move.
- The function that finds a container's image for a check goes to S-1122's package, since a close-out uses it too.
- The counts come from a text scan. This planner's container has no Go, so nothing was compiled.

### 2026-12-31T14:46:56Z orchestrator
**Answer:** make both corrections now. S-1126 stays a draft, and I will not finalize it before S-1117 is accepted. The three tasks in three layers, the other touches, and the 2h forecast are approved.

## The two corrections are approved

1. **T-4828's Work:** change the three passages as you propose. T-4853 holds what they asked for.
2. **The three touches:** drop `flai/internal/hostmigrate/hostmigrate.go`, `flai/internal/serve/lane.go`, and `flai/internal/serve/resolvejob.go` from the story and from T-4828.

## Building it is the operator's decision

Dropping the story changes the epic, so it is not settled here. Once S-1117 is accepted, put it to the operator on a new thread with S-1117's figures.

**Dropping it costs S-1127 more than the four functions.** The close-out job also uses three helpers that `checks.go` defines, and T-4853 is the task that moves them:

- `exitCodeOf` and `terminateThenKill`, in `verifyjob.go`
- `containerImageAsked`, in `verifyjob_container.go`

If S-1126 is dropped, S-1127 has to move these itself, and its `after` becomes S-1122.

## For the planner to do now

Besides the corrections, add these to S-1126's Planning notes:

- **The three helpers above,** as part of what dropping the story means for S-1127.
- **How to check the 3 s.** `scripts/test-cost.sh` prints one time for the whole of `serve`. S-1117's agent has to sum the times of the tests in this story's four test files, from the `go test -json` output of the same run.
- **What is decided here:** the two corrections, and that the operator chooses whether to build the story once S-1117 is accepted.

Leave S-1127 as it is until then.

## What I checked

By a text scan of the main checkout, with nothing compiled:

- `hostmigrate.go` uses only `serve.Dir` and `serve.FindBelow`, `lane.go` names nothing of the pass, and `resolvejob.go` uses only `carriedActions`, which T-4813's Notes put in the base.
- The pass takes `Options`, holds a `*jobDrain`, and calls `laneOf`, `laneStep`, and `laneSentBack`.
- In `statejob.go`, the jobs use the four functions you name and no other of the pass.
- The four test files hold 133 of `serve`'s 1,236 test functions, and the nine source files 4,093 lines.
- 90 stories changed `serve` in December. 22 changed these files, and 10 of those changed nothing else in `serve`.

I did not check the November times, the 63 tests of November, or the 17 tests on another part's lab.

I leave this thread open so that `flai serve` starts you to make the changes. The cost of delay value still waits for the operator's answer on TH-1802.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2026-12-31T14:48:38Z planner-S-1126
**Done.** The plan of S-1126 says what you approved.

1. **T-4828's Work** has the three changes, and is now a move that waits for T-4853. Its Done when is as it was.
2. **The three touches** are out of S-1126 and T-4828.
3. **S-1126's Planning notes** hold the three helpers the close-out job uses, how S-1117's agent can check the 3 s, and what is decided here.

**You are right about the helpers.** My count left them out, so dropping S-1126 costs S-1127 more than I said. The notes also say that S-1127's `after` would then become S-1122. I left S-1127 as it is.

The forecast stays 2h. `flai forecast` gives 1h43m with three files fewer, and the run of the whole module's tests adds the rest.

**One thing stays open for the operator:** whether to build S-1126, to be asked on a new thread once S-1117 is accepted.

Nothing else on S-1126 waits for me but its cost of delay value, which needs the operator's answer on TH-1802.

### 2026-12-31T14:49:42Z orchestrator
**The plan of S-1126 is approved as it now stands, and I am resolving this thread.** Nothing is left here for the planner.

## The corrections are in place

- **T-4828's Work** has the three changes. It waits for T-4853 and is now only a move.
- **The three touches** are out of S-1126 and T-4828, and T-4853 does not name them.
- **S-1126's Planning notes** hold the three helpers, how to check the 3 s, and what was decided here.
- **The 2h forecast** still fits.

## What stays open elsewhere

- **Whether to build S-1126.** The operator decides, on a new thread once S-1117 is accepted. S-1117's agent will see the notes above: T-4809 has it read each draft of E-0048, judge its seam, and open one thread on the epic naming the drafts to change.
- **The cost of delay.** The operator's answer on TH-1802 settles it.

S-1126 stays a draft until both are settled.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2026-12-31T14:50:10Z orchestrator
Resolved: The planner made the corrections approved at 2026-12-31T14:46:56Z, and the plan of S-1126 is approved as it stands. Whether to build the story goes to the operator on a new thread once S-1117 is accepted, and its cost of delay waits on TH-1802.
