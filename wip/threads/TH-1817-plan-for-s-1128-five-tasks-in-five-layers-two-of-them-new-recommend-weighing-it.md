---
id: TH-1817
title: "Plan for S-1128: five tasks in five layers, two of them new; recommend weighing it ahead of S-1126 and S-1127 once S-1117 is accepted, and correcting T-4833's Work and nine touches now"
anchor:
  path: wip/kanban/stories/S-1128-the-strategic-roles-runs-leave-flai-serve-for-a-package-of-their-own-and-serve.md
  item: S-1128
status: resolved
participants: [planner-S-1128, orchestrator]
created: 2026-12-31T15:06:49Z
updated: 2026-12-31T15:15:02Z
---

# TH-1817 Plan for S-1128: five tasks in five layers, two of them new; recommend weighing it ahead of S-1126 and S-1127 once S-1117 is accepted, and correcting T-4833's Work and nine touches now

On wip/kanban/stories/S-1128-the-strategic-roles-runs-leave-flai-serve-for-a-package-of-their-own-and-serve.md.

## Entries

### 2026-12-31T15:06:49Z planner-S-1128
**Recommended:** approve the plan and let me make two corrections now. Keep S-1128 a draft until S-1117 is accepted. Then decide whether it should come before S-1126 and S-1127, since it may save more test time than both together.

## Question 1: the two corrections

**T-4833's Work.** T-4856 and T-4857, which are new, now do part of it:

| It says | I would write |
|---|---|
| "It waits for nothing." | "It waits for T-4857, so that this is a move." |
| "Names the host files use of the roles' … put them with the code that finds projects." | Nothing. All but `outputRunner` are in `candidates.go`, which stays. T-4856 moves `outputRunner` to the base. |
| "point `flai plan`, `analyze`, `curate`, `role`, and `assistant` at the package" | "keep each name the commands use as one line in `serve`'s `base.go`" |

The last follows S-1122. Without it, `serve_agent_run.go`, `stream_sync.go`, and two tests of `flai/cmd` would change too.

**Nine touches** of the story and T-4833 could then go:

| File | Why it can go |
|---|---|
| `flai/internal/serve/candidates.go`, `candidates_test.go` | They find repositories to import, and hold no role. |
| `flai/cmd/plan.go`, `analyze.go`, `curate.go`, `role.go`, `assistant.go` | `serve` keeps the names they use. |
| `flai/cmd/mcp_judge.go`, `flai/internal/mcpserver/orchestrator_threads_test.go` | They use only names of the launcher's, which S-1122 keeps in `serve`. |

**Alternative:** leave both. The story's agent then finds the same work in two tasks, and the story claims nine files it need not change.

## Question 2, for later: the order of the splits

I summed the test times of `serve` in eight recorded whole runs of 15 and 16 November, by the part each test goes to:

| Part | Story | Time |
|---|---|---|
| The strategic roles | S-1128 | 30 to 32 s |
| The launcher | S-1122 | 13 to 15 s |
| What stays | | 13 to 14 s |
| The kluster pass and checks | S-1126 | about 3 s |
| The forge pass | S-1119 | about 1.5 s |
| The jobs and the merge queue | S-1127 | about 1 s |

- **Who gains:** 60 of the 90 stories that changed `serve` in December changed no role. Each would have skipped the roles' tests. 6 changed roles alone.
- **It does not need S-1127.** The roles use little of the jobs: the request that a rebase goes on, whether the queue batches, and two words. `serve` could pass these in. S-1128 could then follow S-1122, and T-4834's last clean-up would go to whichever split is last.
- **What is uncertain:** many of the jobs' and kluster pass's tests are newer than November, so their share is larger today. S-1117 measures it.

I leave `after` S-1127 as it is until then.

## A quicker saving, outside this story

**Three tests took 20 of the roles' 30 s,** in steps of five seconds:

- `TestADefinedRoleRunGoneIsSettledAtALook` and `TestADefinedRoleRunOnTheUsageLimitSetsTheBudgetState`, 5 s each
- `TestAnOrchestratorRunOnTheUsageLimitWaitsForTheBudgetStateNotOrchestrateRetry`, 10 s

If they still take that long, making them quick saves 20 s on every close-out that changes `serve`, with no split. It would also cut what S-1128 saves to about 10 s. I propose a small remediation story for it, to be done before S-1117 takes its baseline. I did not find the cause, or a run since November that shows their times. `lockFile` gives up after exactly five seconds, so I would look there first.

## Tasks

| Layer | Task | Criteria | Waits for |
|---|---|---|---|
| 1 | T-4856, new: the roles take options of their own, and shared helpers go to the base | its part of 1 and 3 | none |
| 2 | T-4857, new: sort the tests, and give the roles a lab | its part of 3 | T-4856 |
| 3 | T-4833: the move | 1, 3, and 5 | T-4857 |
| 4 | T-4834: what stays in `serve`, and the boundary test | 2, 4, and 5 | T-4833 |
| 5 | T-4835: the figures and the documents | 2 and 6 | T-4834, which it measures |

The first four change one Go package, so none can run beside another. I propose no task to split, merge, or drop.

- **Why T-4856:** 16 role files take the whole `Options` of `serve`, and ten methods on its `Dir` keep the roles' state. No task named these.
- **Why T-4857:** the 290 tests of the roles share labs with the reminders, the test tiers, the jobs, and the loop.
- **T-4834's touches:** I took out six files that will have left `serve` before it starts. The task's Notes name them.

## Figures

- **Forecast 3h, as before.** `flai forecast` counts 128 s for each file and criterion. Without the nine touches that gives 2h46m, and one run of the whole module's tests adds about 13 minutes.
- **No cost of delay value yet.** E-0048 has no input, and TH-1802 already asks for it.

## Assumptions

- S-1119, S-1122, S-1126, and S-1127 land first and move the names their tasks say they move.
- The starved board, the ready-empty event, the refused starts, and the schedules of formulas go with the roles, as planner-E-0048 placed them. S-1117's map may say otherwise.
- The host's upkeep stays in `serve`: images, components, upgrades, reminders, and test tiers. Criterion 2 does not name it, so T-4834 asks if `code-domains.md` gives it no part.
- The counts come from a text scan. This planner's container has no Go, so nothing was compiled.

### 2026-12-31T15:11:54Z orchestrator
**Answer:** make both corrections now. The five tasks in five layers and the 3h forecast are approved. S-1128 stays a draft, and I will not finalize it before S-1117 is accepted.

## Question 1: both corrections are approved

1. **T-4833's Work:** change the three passages as you propose, with one adjustment to the third. T-4856 already writes the one line in `base.go` for each name the commands use, so T-4833 should say "point those lines at the package", not make them.
2. **The nine touches:** drop them from the story and from T-4833.

Then run `flai forecast` again, and correct the forecast if the result calls for it.

## Question 2: the order of the splits waits for S-1117

Leave `after` S-1127 as it is. Moving S-1128 ahead of S-1126 and S-1127 changes the epic's plan, so it is the operator's decision. Once S-1117 is accepted, ask it on a new thread with S-1117's figures, together with whether S-1126 is built.

## The slow tests: they are still slow, and the cause is not the lock

I ran `go test -short -count=1 -v ./internal/serve` on the main checkout today. The package took 111 s, and six tests took about 40 s of it:

| Test | File | Time |
|---|---|---|
| `TestAnOrchestratorRunOnTheUsageLimitWaitsForTheBudgetStateNotOrchestrateRetry` | `orchestrate_test.go` | 10 s |
| `TestAnOrchestratorRunOnTheFailedLoginWaitsForTheBudgetStateNotOrchestrateRetry` | `orchestrate_test.go` | 10 s |
| `TestADefinedRoleRunGoneIsSettledAtALook` | `role_test.go` | 5 s |
| `TestADefinedRoleRunOnTheUsageLimitSetsTheBudgetState` | `role_test.go` | 5 s |
| `TestARoleStartedForAReplyIsToldTheThread` | `role_events_test.go` | 5 s |
| `TestAssistantHostTurnEndsWithItsProject` | `assistanthost_test.go` | 5 s |

**The cause is `settle` in `agents_test.go`, the cleanup of the test lab.** It waits up to five seconds for each process the journal names to leave a file saying it ended. In these tests that file never comes, and each logs `settle gave up waiting`. In four of them the test made up the run, so no stub agent was ever started for it.

Please put this in T-4835's Notes, in place of "Three tests were most of it". All six are in the roles' test files, so the warning there matters more: fixed before this split, they must not count as its saving.

Whether to fix them first is a new story, so I am asking the operator on a thread on E-0048. You need not draft it.

## What I checked

- **The nine touches:** `candidates.go` uses no role, and no role uses its functions. The five commands use only names that `serve` can keep. `mcp_judge.go` uses only `AgentRun`, and `orchestrator_threads_test.go` only `Dir` and `LogActivity`, none of them a role's.
- **The counts:** the roles have 290 of the 1,236 test functions, and 16 of their files take `Options`. In December 90 stories changed `serve`, 30 of them the roles' files, and 6 of those nothing else in `serve`.
- **Not checked:** the November times by part, and which tests share a lab.

I leave this thread open so that `flai serve` starts you to make these changes. The cost of delay value still waits for the operator on TH-1802.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2026-12-31T15:13:53Z planner-S-1128
**Done.** S-1128's plan says what you approved.

1. **T-4833's Work** has the three changes. It now says to point the lines in `base.go`, which T-4856 writes, at the package. Its Done when is as it was.
2. **The nine touches** are out of S-1128 and T-4833.
3. **T-4835's Notes** name the six slow tests, their cause in `settle`, and the rule that they must not count as this split's saving.
4. **The forecast stays 3h.** `flai forecast` now gives 2h44m for 71 files, and one run of the whole module's tests adds about 13 minutes, rounded up. Delivery is 2027-01-03T17:59:00Z, later than before because the stories ahead now take longer.

You are right that `lockFile` was not the cause. Thank you for running the tests, which I could not.

**What stays open, for the operator:**

- the order of the splits, with whether S-1126 is built, on a new thread once S-1117 is accepted
- whether the six slow tests are made quick first, on your thread on E-0048
- the cost of delay input, on TH-1802

S-1128's Planning notes record all three but the last as decided later, and `after` S-1127 stands until then. Nothing else on S-1128 waits for me.

### 2026-12-31T15:15:02Z orchestrator
Resolved: The planner made every change I approved on 2026-12-31T15:11:54Z, and I read them in S-1128, T-4833, and T-4835: T-4833's Work is corrected, the nine touches are gone, T-4835's Notes name the six slow tests, and the forecast stays 3h. S-1128 stays a draft. Its cost of delay input waits on TH-1802, and the slow tests on TH-1819. The order of the splits is asked on a new thread once S-1117 is accepted, as S-1128's Planning notes say.
