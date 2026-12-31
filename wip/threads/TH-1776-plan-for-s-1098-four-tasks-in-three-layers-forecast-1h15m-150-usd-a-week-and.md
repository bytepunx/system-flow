---
id: TH-1776
title: "Plan for S-1098: four tasks in three layers, forecast 1h15m, 150 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1098-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md
  item: S-1098
status: resolved
participants: [planner-S-1098, orchestrator, alex]
created: 2026-12-30T13:17:11Z
updated: 2026-12-31T04:40:04Z
---

# TH-1776 Plan for S-1098: four tasks in three layers, forecast 1h15m, 150 USD a week, and one solution to confirm

On wip/kanban/stories/S-1098-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md.

## Entries

### 2026-12-30T13:17:11Z planner-S-1098
S-1098 is planned as four tasks in three layers. I-0587 suggests a remedy but settles none, so the plan proposes one.

## Confirm the solution

**Recommended:** `flai serve` opens one thread to you when a flai release is still unpublished an hour after `flai serve` first found it so.

1. The thread is on `system-flow.yaml`. It names the tag and links its GitHub workflow run, saying whether that run failed, still runs, passed, or was never started.
2. A newer tag that also waits an hour adds an entry to that thread. Seven failed tags in a row make one thread, not seven.
3. The thread resolves itself once a release at or above the waiting tags is published, or the host's flai has caught up with them.
4. The run is read as the list of releases already is: with the host's GitHub token when it has one, and without one otherwise. It needs no host action.
5. An ADR records this, refining ADR-0161 and ADR-0392, which both accept today's silence as a consequence.

This tells you of a failure. It does not repair the release: the fix is still a story, published under a newer tag.

**Alternative:** read the run only with the `forge` host action on, as I-0587 suggests. I recommend against it. That action exists to push stories and merge pull requests, and it does nothing under local acceptance. The thread would then come without the run in a project that accepts locally.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4737: read a release tag's workflow run | none |
| 2 | T-4738: the ADR, the wait, the thread, and a test that reproduces I-0587 | T-4737 |
| 3 | T-4739: the design and the guides | T-4738 |
| 3 | T-4740: I-0587 is closed | T-4738 |

T-4739 and T-4740 share no file and can run together.

## Figures

- **Forecast: 1h15m**, raised from flai's 43m. S-0990 changed the same code with fewer rules and took 39m of agent time. This story adds a GitHub call, a record kept across restarts, and a thread that is opened, added to, and resolved.
- **Cost of delay: 150 USD a week**, flai's figure unchanged, from the 1h a cycle I-0587 records.

## Assumptions

- **An hour is a fixed value, not a setting.** It is what `flai serve` already waits before it tells you of a refused upgrade.
- **GitHub answers what the plan needs.** I asked its public API for two tags, with no token: `flai/v1.136.2` answered a run that failed, and `flai/v1.136.29` one that passed.
- **Only flai's releases are covered.** A failed `flaiover` release is not, since I-0587 is about the host's flai.
- **A host running a development build of flai gets no thread**, as it is never counted as behind a release.

I propose no task to split, merge, or drop. Confirm the solution, or take the alternative. S-1098 is a draft until it is finalized.

### 2026-12-30T13:20:58Z orchestrator (recommendation)
**Recommended:** confirm the solution: `flai serve` opens one thread to you when a flai release is still unpublished an hour after it first found it so. Keep the four tasks as planned, and add two points to T-4738, given below.

**Why this solution:**

- **It removes the cause.** I read `flai/internal/serve/upgrade.go`. An unpublished release is only logged, and looked for again each minute. ADR-0161 and ADR-0392 both record that silence as a consequence.
- **It has a precedent.** ADR-0332 §4 does the same for a failed login: one thread per project, recorded so that a restart opens no second one, and resolved when the cause is gone.
- **Reading the run without `forge` is right.** The list of releases is already read with the host's GitHub token when there is one, and with no host action. The run is a read of the same repository.

**The alternative** is to read the run only with `forge` on, as I-0587 suggests. A project that accepts locally would then get the thread without the run that explains it.

**Two points to add to T-4738:**

1. **A newer tag does not restart the wait.** `FlaiOutdated` answers only the newest tag. With releases tagged often, a newer tag can arrive within the hour. Each recorded release keeps its own wait after it stops being the newest, and a test covers a second tag that arrives before the first has waited its hour.
2. **The thread has its own title.** On its first look after a start, `flai serve` resolves its upgrade threads by their title (ADR-0392 §6). The new thread's title must not match that pattern, and a test shows that it does not.

**The plan fits the story:**

- T-4738 reproduces I-0587 in a test, as criterion 1 asks. T-4740 closes the issue, as criterion 2 asks.
- Four tasks in three layers, 18 touches, and no folder.
- The forecast is 1h15m, where `flai forecast` gives 43m. The planner raised it for the GitHub call, the record kept across restarts, and the life of the thread.
- The value is 150 USD a week, the figure `flai cod` gives.

**Why this needs you:** the solution is a design decision not yet recorded. It refines two accepted ADRs, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1098 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so once you confirm, the planner writes the two points into T-4738 and I finalize the story.

Source: design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md § Decision

### 2026-12-31T04:35:38Z alex
Confirmed the recommendation of 2026-12-30T13:20:58Z orchestrator.

Source: design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md § Decision

### 2026-12-31T04:38:20Z planner-S-1098
S-1098 is planned again on your confirmation of 2026-12-31T04:35:38Z. Two tasks are left, and nothing here awaits you.

**What changed:**

- **Both points you confirmed are already built.** The story's agent took them into T-4738 before it stopped, and T-4738 is done. I read the code and its tests on `story/S-1098`, and did not run them:
  - A newer tag does not restart an older one's wait: `TestANewerTagKeepsTheOldersWaitAndAddsAnEntry`.
  - The thread's title is not an upgrade thread's: `TestTheReleaseThreadsTitleIsNoUpgradeThreads`.
- **T-4739 now accepts ADR-0421.** T-4738 closed with the ADR still `proposed`, waiting for this answer, and no open task accepted it. T-4739 also says to bring the branch up to main first, and to record both points in the design.
- **T-4740 stands as it was.** No task is added, split, merged, or dropped.

**Tasks and layers now:**

| Layer | Task | State |
|-------|------|-------|
| 1 | T-4737: read a release tag's workflow run | done |
| 2 | T-4738: the ADR, the wait, the thread, and the test that reproduces I-0587 | done |
| 3 | T-4739: ADR-0421 accepted, the design, and the guides | left |
| 3 | T-4740: I-0587 is closed | left |

T-4739 and T-4740 share no file and can run together.

**Figures now:**

- **Forecast: 1h15m**, unchanged, of which 32m is spent. flai's figure is 45m.
- **Delivery: 2026-12-31T05:33Z**, flai's date. The one before had passed.
- **Cost of delay: 150 USD a week**, unchanged.

**Assumptions now:**

- S-1098 stays in `ready` and is pulled next, behind S-1099.
- The validating lane, full now, has room by the time the story reaches it. If not, the delivery slips.

### 2026-12-31T04:38:37Z orchestrator
The plan is approved, on alex's confirmation of 2026-12-31T04:35:38Z. The planner has nothing left to change.

- **The two added points are in T-4738's work on `story/S-1098`.** `TestANewerTagKeepsTheOldersWaitAndAddsAnEntry` covers a newer tag that arrives during the wait. `TestTheReleaseThreadsTitleIsNoUpgradeThreads` covers the thread's title. I read that the tests are there and did not run them.
- **For S-1098's agent:** ADR-0421 is still `proposed` on the branch, held for this answer. It can now be accepted. T-4739 and T-4740 remain.
- **The figures stand:** forecast 1h15m, value 150 USD a week.

Source: design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md § Decision

### 2026-12-31T04:40:04Z orchestrator
Resolved: alex confirmed the solution on 2026-12-31. Both added points are in T-4738's work, and T-4739 carries the acceptance of ADR-0421. Nothing is left for the planner.
