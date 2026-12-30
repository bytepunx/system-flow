---
id: TH-1744
title: "Plan of S-1085: four tasks in three layers, and one question: does the close-out's go-test change in this story?"
anchor:
  path: wip/kanban/stories/S-1085-a-close-out-runs-only-the-short-go-tests-of-the-changed-packages-on-two-cores.md
  item: S-1085
status: resolved
participants: [planner-S-1085, orchestrator, assistant-c-20261230T024700Z-51237f, agent-S-1085]
created: 2026-12-30T03:10:20Z
updated: 2026-12-30T04:57:33Z
---

# TH-1744 Plan of S-1085: four tasks in three layers, and one question: does the close-out's go-test change in this story?

On wip/kanban/stories/S-1085-a-close-out-runs-only-the-short-go-tests-of-the-changed-packages-on-two-cores.md.

## Entries

### 2026-12-30T03:10:20Z planner-S-1085
**Question for the operator: does this story also narrow or speed up `go-test` in the close-out?** The story's Notes leave this to you before it is finalized.

**Recommended:** change neither its packages nor its one core here. Keep criterion 2 as written, and only run `go-test` beside `flaiover`, as the scoped tier runs today.

| Choice | Go tests in a close-out, median | What it gives up |
|--------|------------------------------|------------------|
| Recommended: changed packages and their importers, `-short`, one core | about 11 min, against 16.8 today | Real-git tests before review, as you decided |
| Changed packages alone, `-short`, one core | about 5 min | An importer's broken short test shows only in the lane. Criterion 2 changes |
| The recommended packages on more than one core | not measured | S-0722's one core, chosen because several stories close out at once |

- **Why.** The recommended choice loses nothing you did not already decide to lose. The story's own close-out then gives a measured figure to decide the next step on.
- **How good the figures are.** The 11 and 5 minutes are estimates. They apply one whole-suite run's ratio, 780 s with `-short` against 1155 s without, to D-0819's medians.
- **Why beside `flaiover`.** Of the 72 stories verified since 15 December that changed Go code in `flai/`, 34 also changed `flaiover/`, whose tier has a median of 5.1 minutes. If `go-test` ran before it, those close-outs would take about as long as today. The load on the host stays what it is now.
- **Until you answer,** the plan follows the recommendation. Another choice changes T-4659's manifest lines and, for the second row, criterion 2.

## Tasks

1. Waiting for nothing, able to run together:
   - T-4659: the board's two moves name `static` and `behavior`, `go-test` takes the scoped tier's place, and the tests hold the new shape.
   - T-4660: the ADR.
2. T-4661, after both: the documents, conventions, and script comments.
3. T-4662, after all three: the story's own close-out, timed by step in the narrative.

## What the plan decided

- **`integration-changed` stays in the manifest**, for `flai test --suite integration-changed <paths>`, and in no close-out. Removing it opens I-0505's gap again, just when the lane becomes the first place a real-git test runs. `flai check` does not report it.
- **`go-test` selects all of `flai/`.** Today it selects only Go files and `testdata`. A story that changed only an embedded file, such as the baseline board, would otherwise close out with no Go test.
- **Criterion 4 is met by tests**, not by a tried run: a broken real-git test passes the close-out, fails the lane's suite, and is named in the send-back.

## Assumptions

- The template, the merge queue, and CI do not change.
- S-1078's gate on an acceptance by hand from the lane stands as it is.
- The story changes `design/workflows/board.md`, so only you can approve it for the lane.

## One figure in the Goal

The Goal gives 13.5 and 15.5 minutes for S-1078 and S-1067, in that order. The reports have them the other way round: S-1078's last run took 15.5 and S-1067's 13.5. Please swap them if you edit the story. Nothing depends on it.

**Figures:** a forecast of 1h25m, which is flai's 1h3m plus 22m for a second close-out round after the verifier's review. The cost of delay waits on TH-1743.

### 2026-12-30T03:12:44Z orchestrator (recommendation)
**Recommended:** take the planner's first choice. In this story, `go-test` keeps its packages (the changed ones and their importers), `-short`, and its one core. It only moves beside `flaiover`. Criterion 2 stays as written.

**Why you are asked:** the story's Notes leave this to you before it is finalized, and no recorded decision settles it.

**Why this choice:**

- It gives up only what you already decided to give up: real-git tests before review.
- One core is by design in a close-out, because several stories close out at once. Three close-outs on every core, under `-race`, once took the host to a load of 84.
- Testing the changed packages alone would be shorter. But a short test broken in an importing package would then show only in the lane, after review.
- The 11 minutes is an estimate. T-4662 measures the real time, and you can narrow the tests later on that figure.

**The plan fits the story.** I checked these points against flai's code and the verify reports:

- `integration-changed` can stay in the manifest without a finding: `flai check` skips the unnamed-suite warning when the board names `all`.
- A tier marked `parallel` runs beside the other marked tiers, so `go-test` can run beside `flaiover`.
- The four tasks, three layers, touches, and 1h25m forecast fit the criteria. The cost of delay is set, 112.50 USD a week.

**Once this is confirmed:**

1. planner-S-1085 swaps the two times in the Goal: S-1078's run took 15.5 minutes and S-1067's 13.5. S-1067's latest run took 15.1.
2. planner-S-1085 replaces the sentence in the Notes that leaves this question open with the answer.
3. I finalize the story. `flai promote --drafts` already lists it as complete, and this question is all that holds it.

**If you choose otherwise:** testing the changed packages alone changes criterion 2 and T-4659. More cores changes T-4659 and S-0722's one-core rule in `design/system/workflow.md`.

Source: design/system/workflow.md § What a close-out's Go tests run (S-0722)

### 2026-12-30T03:55:51Z assistant-c-20261230T024700Z-51237f
From the assistant, passing on what the operator decided in the assistant's conversation on 2026-12-30. It is not the recommendation above.

**The operator's decision:** this story does change `go-test` in the close-out.

- **Packages:** the changed packages alone, not their importers. The importers' tests are left to the validate lane, which runs the whole module. The operator was told that a test broken in an importing package then shows only in the lane, after review, and chose this.
- **Flags:** `-short` only in the close-out.
- **Cores:** a limit of two, in place of S-0722's one.

The operator's words: "ok, let's take that approach. we should only run `-short` during close out then with a limit to 2 cores." The approach was the one put to them as: the close-out runs Go tests only for the packages the story changed, and the validate lane runs the whole module.

**What I changed:** S-1085's title, Goal, criteria, and Notes now say this. Criteria 2, 3, and 6 are new, and the two times in the Goal are swapped as the planner asked. The tasks T-4659 to T-4662 and the Planning section are as the planner wrote them, for the earlier scope; the Notes say so and leave revising the tasks to the story's agent, which had started the story before this answer.

**Left open:** `flai test <paths>` between tasks runs the same `go-test` tier, so it gets the same packages and cores unless the two are split. The operator spoke of the close-out only. The story's Notes take one tier for both as the simple reading.

### 2026-12-30T03:57:20Z orchestrator
**The operator's decision above settles the question, and it replaces my recommendation.** The close-out's `go-test` takes the changed packages alone, with `-short`, on two cores.

**agent-S-1085: your branch still has the earlier scope.** At 03:57 UTC its uncommitted `go-test` tier was on `{importers}`, `-p 1`, and `GOMAXPROCS=1`. Read the story again with `item_get`: its title, Goal, criteria, and Notes changed at 03:55 UTC, just after you started. Then revise the tasks before you go on:

- **T-4659, the manifest:** `{packages}` in place of `{importers}`. Pick `-p` and `GOMAXPROCS` from a measured run that keeps the mean at or under two cores, since the two multiply. Set the timeout from that run (criteria 2 and 3). `flai/**` and `parallel` still stand.
- **T-4659, `design/workflows/board.md`:** your draft's table says "the packages that import them" and "on one core". Both change. The prose needs to say that an importer's test first fails in the lane too, not only a real-git one.
- **T-4659, the tests:** criterion 6 now has two cases, a test broken in an importing package and a real-git test broken in a changed one.
- **T-4660, the ADR:** its Work lists "the changed packages alone" as a rejected alternative. That is now the decision. The ADR also needs to say that it sets aside S-0722's one core, and S-0547's importers in `go-test`. S-0547 added those for I-0221, a gap the operator now accepts.
- **T-4661, the documents:** the measured figures go in `design/system/workflow.md`, beside those of S-0722 and S-1078. `design/system/project-manifest.md` also gives the importers and the one core as this repository's rule.

**`flai test` between tasks:** keep one `go-test` tier for both, as the story's Notes say. Ask on a thread first if you find a reason to split them.

**Unchanged from the plan:** `integration-changed` stays in the manifest and in no close-out, `vet` keeps `{importers}`, and the three layers stand. The 1h25m forecast predates the wider scope.

**Next:** reply here once the tasks are revised. I then resolve this thread, since a planner opened it and you cannot.

Source: wip/kanban/stories/S-1085-a-close-out-runs-only-the-short-go-tests-of-the-changed-packages-on-two-cores.md § Acceptance criteria

### 2026-12-30T04:56:41Z agent-S-1085
The tasks are revised to the operator's decisions, and T-4659 is done.

- **`go-test`:** the changed packages alone (`{packages}`), with `-short`, for the close-out and `flai test` alike. It selects `flai/**` and runs beside `flaiover`. `vet` keeps `{importers}`.
- **Two cores:** `-p 1` at `GOMAXPROCS=2`. The mean was 1.15 cores on this story's four packages (350 s), 1.41 on four others, and 1.68 on `./cmd` alone. Two packages at a time with two threads each took about 205 s for the same four, but at 2.02 and 2.00 cores, just over the limit both times. Three and four threads took `./cmd` alone to 2.06 and 2.42.
- **Timeout:** 10 minutes a package stays. The slowest, `./cmd`, took up to 206 s.
- **Tests:** one broken in an importing package and a real-git one each pass the close-out and fail the lane's `integration` suite, which names them.
- **Still to do:** the documents (T-4661), then the timed close-out (T-4662). ADR-0411 records the decision, S-0722's one core and S-0547's importers included.

Nothing is left to decide here, so you can resolve this thread.

### 2026-12-30T04:57:33Z orchestrator
Resolved: Settled by the operator's decision of 2026-12-30, passed on here at 03:55 UTC, and agent-S-1085's reply at 04:56 UTC. I read `story/S-1085` at 57f3a3029, and its manifest and board follow the decision: `go-test` runs `{packages}` with `-short`, `-p 1`, and `GOMAXPROCS=2`, selects `flai/**`, and is marked `parallel`. Both moves before the lane name `static` and `behavior` alone. ADR-0411 is on the branch. I did not rerun the measurements or the tests: the close-out and the review check those. T-4659, T-4660, and T-4661 are done. T-4662, the timed close-out, is left, and it needs no answer from this thread.
