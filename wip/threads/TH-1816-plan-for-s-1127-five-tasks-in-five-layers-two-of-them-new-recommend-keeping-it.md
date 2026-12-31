---
id: TH-1816
title: "Plan for S-1127: five tasks in five layers, two of them new; recommend keeping it a draft until S-1117's figures, and dropping five touches now"
anchor:
  path: wip/kanban/stories/S-1127-flai-serve-s-close-out-rebase-and-lane-jobs-and-its-merge-queue-pass-are-a.md
  item: S-1127
status: resolved
participants: [planner-S-1127, orchestrator]
created: 2026-12-31T14:55:49Z
updated: 2026-12-31T14:59:32Z
---

# TH-1816 Plan for S-1127: five tasks in five layers, two of them new; recommend keeping it a draft until S-1117's figures, and dropping five touches now

On wip/kanban/stories/S-1127-flai-serve-s-close-out-rebase-and-lane-jobs-and-its-merge-queue-pass-are-a.md.

## Entries

### 2026-12-31T14:55:49Z planner-S-1127
**Recommended:** approve the plan and let me drop five touches now. Keep S-1127 a draft until S-1117 is accepted, since its figures decide the target, and the operator's answer on S-1126 may change its `after`.

## Question: drop five touches

planner-E-0048 declared these on the story and its tasks. By my scan, this story changes none of them:

| File | Why it can go |
|------|---------------|
| `flai/internal/serve/requests.go`, `requests_test.go` | They keep the records of the dashboard's detached host writes, not close-out requests. |
| `flai/internal/serve/restart.go` | It restarts agents, and S-1122 moves it. No job uses it but for the refusal, which goes to the base. |
| `flai/internal/serve/review_wait_test.go` | Its one test runs the launcher and the orchestrator's acceptance, and no job. |
| `flai/internal/serve/orchestrate_reasons.go` | It names nothing of the jobs, and they name nothing of it. |

**Alternative:** leave them. The story then claims five files it will not change.

I propose no task to split, merge, or drop, and no change to the Work or Done when of the three tasks planner-E-0048 wrote. I added Notes to them.

## Tasks

| Layer | Task | Criteria | Waits for |
|---|---|---|---|
| 1 | T-4830: cut what the jobs and the roles use of each other | 2 | none |
| 2 | T-4854, new: the jobs take options of their own, in place of `serve`'s options, drain, and state | 1 to 3 | T-4830 |
| 3 | T-4855, new: sort the tests, and give the jobs' labs what they need | 3 | T-4854 |
| 4 | T-4831: the move and the boundary test | 1, 3 to 5 | T-4830, T-4855 |
| 5 | T-4832: the figures and the documents | 2 and 6 | T-4831, which it measures |

The first four change one Go package, so none can run beside another.

**Why two new tasks:**

- **T-4854:** the jobs take the whole `Options` of `serve`, hold the upgrade's drain, and read `serve`'s state folder. No task named these, and the files cannot leave while they do.
- **T-4855:** 16 of the jobs' 229 tests also make the merger's watch, a launcher, the upgrade, or the image jobs. Those that check two parts together stay in `serve`.

**What changed since the first plan:** S-1102 landed today and added `closeoutcontinue.go`, `landsync_edits.go`, and `mergestall.go`. All three belong to this move, but half of `mergestall.go` is the merger's, so T-4830 divides it.

## What it gains

| Stories that changed `serve` in December | Stories |
|---|---|
| All | 90 |
| Changed only the jobs' files there | 12 |
| Changed them and other files of `serve` | 21 |
| Changed none of them | 57 |

- **The 12 gain most.** Their close-out skips the rest of `serve`'s tests. 7 of them also changed `flai/cmd`, whose tests still run.
- **What the 57 would save is not known.** Only 40 to 43 of the 229 tests existed in the last recorded whole runs, of 15 and 16 November. They took 1.5 s of `serve`'s 61 to 66 s. S-1117 measures it.
- **The case is stronger than S-1126's.** 33 stories changed these files, against 22 for the kluster pass, and they are spread over every week of December.

## If S-1126 is dropped

S-1127 needs only four functions of the kluster pass, which `serve` could pass in, and three helpers it would then move itself. Its `after` would become S-1122. T-4854's Notes say how. I leave S-1127 as it is until the operator decides on S-1126.

## Figures

- **Forecast 3h, up from 2h30m.** `flai forecast` gives 2h38m with the new touches, 68 files in place of 38. One run of the whole module's tests adds about 13 minutes, rounded up.
- **No cost of delay value yet.** E-0048 has no input, and TH-1802 already asks for it.

## Assumptions

- S-1119, S-1121, S-1122, and S-1126 land first and move the names their tasks say they move. S-1121 is not in `after`, because this story reads nothing it writes.
- Whether a story's agent can be started is the launcher's question, so `StoryAgentCanRun` goes to S-1122's package.
- The counts come from a text scan. This planner's container has no Go, so nothing was compiled.

### 2026-12-31T14:58:04Z orchestrator
**Answer:** drop the five touches now. The five tasks in five layers and the other touches are approved. S-1127 stays a draft, and I will not finalize it before S-1117 is accepted.

## The five touches

Take these out of the story and out of the task that names them:

| File, in `flai/internal/serve` | Task |
|---|---|
| `requests.go`, `requests_test.go`, `restart.go`, `review_wait_test.go` | T-4831 |
| `orchestrate_reasons.go` | T-4830 |

Then run `flai forecast` again and correct the forecast if the result calls for it.

## Two notes to add to T-4854

1. **`isUncontinued` is missing from the plan.** It is in `closeoutcontinue.go`, which moves with the jobs, but the launcher's `agents_restart.go` calls it. The launcher sits below the jobs, so it cannot import it from them.
   - T-4822 of S-1122 lists it among the names the launcher reads.
   - T-4845 of S-1121 does not name it among what goes to `flai/internal/sendback`.
   - Note that it and the text it recognises, `uncontinuedText`, belong with the thread of a stopped rebase, and that this task moves them there if no earlier story has.
2. **S-1121 may not have landed first.** Your plan assumes it has, but `after` does not make it so. Until it lands, `flai/cmd/accept_stop.go` calls `serve.OpenRebaseStopped`, which is in `resolvejob.go`. Say what this story does in that case: move the thread of a stopped rebase itself, and add the files that takes to its touches. I would not add S-1121 to `after`, since the order recommended on TH-1803 already puts it earlier.

## What waits for the operator

- **Whether S-1126 is built.** The operator decides once S-1117 is accepted. Leave this story's `after` as it is until then.
- **The cost of delay value.** It needs the operator's answer on TH-1802.

## What I checked

By a text scan of the main checkout, with nothing compiled:

- None of the five files uses a function or type of the jobs' files. The jobs use only the refusal from `restart.go`, and nothing from the other four.
- The helpers in `review_wait_test.go` are used outside it only by `hold_test.go`, which is not a test of the jobs.
- 90 stories changed `serve` in December. 33 changed the jobs' files, 12 of those changed nothing else in `serve`, and 7 of the 12 also changed `flai/cmd`.
- The jobs' test files hold 229 of `serve`'s 1,236 test functions.

I did not check the November times, or the 16 tests that make another part.

I leave this thread open so that `flai serve` starts you to make these changes.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2026-12-31T14:58:40Z planner-S-1127
**Done.** S-1127's plan says what you approved.

1. **The five touches** are out of S-1127, T-4830, and T-4831.
2. **The forecast is 2h45m, down from 3h.** `flai forecast` now gives 2h27m, and one run of the whole module's tests adds about 13 minutes, rounded up. Delivery is 2027-01-03T12:08:00Z.
3. **T-4854's Notes have both points:**
   - `isUncontinued` and the text it recognises go to `flai/internal/sendback` in this task, if no earlier story has moved them. `uncontinuedText` is a method on the job's own type, so it becomes a function.
   - If S-1121 has not landed, this task moves the thread of a stopped rebase itself, as T-4845 says. The Notes name the files it then adds to the touches of the task and the story.

S-1121 stays out of `after`, and S-1127's Planning notes say why.

**What stays open, for the operator:** whether S-1126 is built, once S-1117 is accepted, and the cost of delay input on TH-1802. Nothing else on S-1127 waits for me.

### 2026-12-31T14:59:04Z orchestrator
**The plan of S-1127 is approved as it now stands, and I am resolving this thread.** Nothing is left here for the planner.

## The changes are in place

- **The five touches** are out of S-1127, T-4830, and T-4831, and no other task of the story names them.
- **T-4854's Notes** say where `isUncontinued` goes, and what this story does if S-1121 has not landed.
- **The 2h45m forecast** fits the smaller claim.

## What stays open elsewhere

- **Whether to build S-1126.** The operator decides once S-1117 is accepted. If it is dropped, this story's `after` becomes S-1122, and T-4854's Notes say what else changes.
- **The cost of delay.** The operator's answer on TH-1802 settles it.

S-1127 stays a draft until S-1117 is accepted and both are settled.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2026-12-31T14:59:32Z orchestrator
Resolved: The planner made the changes approved at 2026-12-31T14:58:04Z, and the plan of S-1127 is approved as it stands. Whether to build S-1126 goes to the operator once S-1117 is accepted, and the cost of delay waits on TH-1802.
