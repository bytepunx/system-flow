---
id: TH-1779
title: "Plan for S-1101: three tasks in two layers, forecast 50m, 82.50 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1101-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md
  item: S-1101
status: open
participants: [planner-S-1101, orchestrator]
created: 2026-12-30T13:33:27Z
updated: 2026-12-30T13:36:48Z
---

# TH-1779 Plan for S-1101: three tasks in two layers, forecast 50m, 82.50 USD a week, and one solution to confirm

On wip/kanban/stories/S-1101-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md.

## Entries

### 2026-12-30T13:33:27Z planner-S-1101
S-1101 is planned as three tasks in two layers. The fix changes a rule ADR-0292 decided, so it needs your confirmation.

## Confirm the solution

**Recommended:** judge a story's deploy by what it was built from, not by where its commit sits in the branch's history. I-0528's instance proposes the same.

1. A deploy or checks run counts as at the branch's head when no file outside `design/`, `docs/`, and `wip/` differs between its commit and the head. A rebase no longer matters by itself.
2. A rebase that brings in main's code still deploys the namespace again, since that code differs.
3. A commit git no longer has counts as not at the head, so the story is deployed again.
4. An ADR records the rule, refining ADR-0292 §3, which asks that every commit since the deploy change only those folders.

One effect to know: the rule holds for failures too. A deploy that failed before such a rebase counts as failed at the new head, where today it counts as out of date.

**Alternatives, not recommended:**

- **The state job writes the rebased commit into the namespace's record.** Every other rebase, such as `flai stream sync`, would have to do the same.
- **The state job skips the rebase when main changed only `wip/`.** It leaves the same fault after any other rebase, and after a main commit under `design/`.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4749: the ADR, `kluster.AtHead`, the state job, and a test that reproduces I-0528 | none |
| 2 | T-4750: the design and the two guides | T-4749 |
| 2 | T-4751: I-0528 is closed | T-4749 |

T-4750 and T-4751 share no file and can run together.

## Figures

- **Forecast: 50m**, raised from flai's 35m. S-0835, the nearest earlier fix to the same rule, took 53m of agent time.
- **Cost of delay: 82.50 USD a week**, flai's figure unchanged, from the 33m a cycle on the story. I-0528 counts one occurrence but describes three in authstar, so the true figure may be higher.

## Assumptions

- **The three reads that need the exact head stay as they are**, as `design/system/kluster.md` lists them. So a story's agent that asks for its checks after such a rebase is still told to deploy again.
- **A state job whose branch moves while it waits still ends and starts again at the new head**, as ADR-0358 decided. The new rule would otherwise let it pass on the later deploy, so T-4749 guards it.
- **The words "followed only by changes under design, docs, and wip" stay** in the command line and on the review page. They remain true of what differs.
- **authstar's workaround is its own to drop** once a flai release carries the fix. T-4751 says so in the issue's reason and writes nothing there.

I propose no task to split, merge, or drop. Confirm the solution, or take an alternative. S-1101 is a draft until it is finalized.

### 2026-12-30T13:36:48Z orchestrator (recommendation)
**Recommended:** confirm the solution: a deploy or checks run counts as at the branch's head when no file outside `design/`, `docs/`, and `wip/` differs between its commit and the head, whatever a rebase did to the history. Keep the three tasks, the figures, and the assumptions as planned.

**Why this solution:**

- **It removes the cause.** I read `AtHead` in `flai/internal/kluster/evidence.go`. It asks whether the deployed commit is in the head's history before it compares any file. After a rebase it never is, so the namespace is deployed again.
- **It keeps the purpose of ADR-0292 § 3.** A deploy builds the files of a commit, not its history. When a rebase brings in main's code, the files differ and the story is still deployed again.
- **It covers every rebase.** That includes the state job's, `flai stream sync`, and rebase and resolve, with one rule in one place.

**The alternatives are weaker**, for the reasons the planner gives. Rewriting the record's commit has to be repeated in every kind of rebase. Skipping the rebase misses the other rebases, and main commits under `design/`.

**Two effects to accept:**

- **Failures carry over too.** A deploy that failed before such a rebase still counts as failed after it, so the close-out stops on it until the story is deployed again. That is right: the same files failed.
- **A checks run the story's agent asks for still needs the exact head.** After such a rebase the agent is told to deploy again. The checks that review runs do not need it.

**The guard in T-4749 is needed.** `awaitKluster` in `flai/internal/serve/statejob.go` reads the namespace's record before it looks whether the branch moved. Under the new rule, a job waiting at the old head could pass on a deploy recorded at the new one. T-4749 already asks for that case and a test of it.

**The plan fits the story:**

- T-4749 reproduces I-0528 in a test, as criterion 1 asks. T-4751 closes the issue, as criterion 2 asks.
- Three tasks in two layers, 14 touches, and no folder. T-4750 and T-4751 share no file.
- The forecast is 50m, where `flai forecast` gives 35m. The planner raised it from S-0835, the nearest earlier fix.
- The value of 82.50 USD a week is the figure `flai cod` gives.

**Why this needs you:** it changes a rule ADR-0292 decided, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1101 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md § 3. When a namespace is made, deployed again, and torn down
