---
id: ADR-0394
title: "A validating lane, a state of the waiting kind after review with a WIP limit of 1 by default, is the only state a story's acceptance leaves from; flai serve rebases and verifies each story in it once over main, restarts only when main brings in paths that overlap the story's change, and lands it on a pass, and stories waiting in review are never rebased"
status: accepted
date: 2026-12-18
supersedes: []
superseded_by: []
refines: [ADR-0093, ADR-0173, ADR-0225, ADR-0301, ADR-0313, ADR-0331]
topics: [workflow, merge-queue, acceptance, metrics]
---

# ADR-0394 A validating lane, a state of the waiting kind after review with a WIP limit of 1 by default, is the only state a story's acceptance leaves from; flai serve rebases and verifies each story in it once over main, restarts only when main brings in paths that overlap the story's change, and lands it on a pass, and stories waiting in review are never rebased

## Context

E-0041 gathered its evidence on 2026-12-17 from the serve journal (`~/.flai/serve/journal.jsonl`), main's history, and `wip/threads`:

- Between 2026-11-20 and 2026-12-17, 167 stories were accepted. flai serve ran 232 close-out and rebase-and-resolve jobs for 165 of them. 14 stories needed three or more: S-0905 had 8, S-0940 and S-0811 had 7, and S-0950 had 5.
- **Starvation.** On 2026-12-11, from 06:19 to 08:56, S-0940 was rebased and re-verified six times, at 11 to 40 minutes each. It changes `flai/`, so its close-out runs `integration` and `smoke`. Seven faster stories were accepted past it meanwhile: S-0932, S-0937, S-0934, S-0938, S-0933, S-0936, and S-0939. S-0933's close-out took 26 seconds. Each time S-0940's job finished, main had moved again.
- **The trigger is broader than the gate.** flai serve asks for a rebase and resolve of a story in review whenever main gains a commit outside `wip/` (S-0867), digest entries and issue files included. The acceptance's `verify_behind_main` counts only main's paths that overlap the story's change, and leaves out `design/digest/`, `design/analysis/`, and `design/issues/` where the branch does not change them ([ADR-0303](0303-an-acceptance-s-verify-behind-main-sends-back-only-the-tiers-selected-by-the.md), [ADR-0342](0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md) §4). Several of S-0940's rebases were asked for over digest entries alone.
- **Real conflicts are rare now.** Acceptance send-back threads fell from 18 in 2026-W46 to 7, 1, 0, and 2 in W47 to W50, after the section merge and the Go merge (ADR-0287, ADR-0314, ADR-0326). What is left is mostly re-verification and waiting, not agents redoing work.
- **The merge queue serialises the landing already** ([ADR-0173](0173-a-merge-queue-in-flai-serve-with-no-model-runs-behind-the-merge-queue-host.md), [ADR-0176](0176-the-merge-queue-lands-each-story-of-a-passing-batch-through-flai-accept-batch.md)), but it is off here. The operator turned the `merge-queue` host action off on 2026-11-02 and again on 2026-11-16, to see whether it made a difference. It did not: it turned every story into a batch of one, or found it not eligible (TH-1546). While it was on, it landed about 80 stories, and 4 batches sent a story back. The board does not show it.

What flai has today, read from the code:

- **The state the acceptance leaves from.** `Workflow.AcceptFrom` and `AwaitsAcceptance` (`flai/internal/workflow/review.go:11`, `:30`) read "in review" by role: the states the transition with the `accept` effect leaves from (S-0743). The merge queue, kluster, and the forge pass read it so. Six places still compare a story's status with `workitem.Review` by name: `flai/internal/serve/autoresolve.go:99`, `flai/internal/serve/resolvejob.go:53`, `flai/internal/serve/verifyjob.go:330`, `flai/internal/serve/orchestrate_reasons.go:60`, `flai/cmd/accept_resolve.go:83`, and `flai/cmd/image.go:491`. With the acceptance moved to a later state, they would still rebase, resolve, and wake the orchestrator over stories in review.
- **The auto-resolve trigger.** `lookBehind` (`flai/internal/serve/autoresolve.go:84`) looks every 30 seconds at each story in review. `behindMain` asks for its rebase and resolve when any path main brought in lies outside `wip/` (`autoresolve.go:232`), or is a `wip/` path the branch changes too. It skips a story enqueued in the merge queue.
- **The gate.** `verify.MainPathsSince` (`flai/internal/verify/story.go:957`) leaves out main's paths under `storygit.FlaiFolders` (`flai/internal/storygit/committed.go:211`), the `wip` folder and the design folder's `digest`, `analysis`, and `issues`, that the branch does not change. `behindMainOf` (`flai/internal/verify/behindmain.go:82`) keeps only those that overlap the story's change set by ADR-0303's rule.
- **The merge queue.** It lists eligible stories by when they last entered review (`flai/internal/mergequeue/eligible.go:312`). A batch takes the enqueued, eligible stories in the order they were enqueued (`pick`, `flai/internal/mergequeue/batch.go:301`), at most `merge_queue.batch_max`, 4 by default (`flai/internal/manifest/manifest_accept.go:264`), once `merge_queue.coalesce`, 3 minutes by default, has passed. It batches only while the `merge-queue` host action is on, `accept_reviews` is on, and acceptance is local (`mergequeue.Batches`, `eligible.go:175`). A verified batch lands over main's commits only when they change `wip/` paths none of its stories change (`mainMovedBy`, `flai/internal/mergequeue/land.go:218`, [ADR-0282](0282-a-verified-merge-queue-batch-lands-over-main-s-commits-that-change-only-wip.md)); any other move drops it. A rebase that stops only inside `claims.shared` leaves the story `waiting`, still enqueued.
- **The state job.** When a story enters a state whose `runs` names something, flai serve runs one job per entry (`flai/internal/serve/statejob.go`, S-0810, [ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4): the rebase onto main, each suite as `flai verify S-nnnn --all --suite <suite>`, then the cluster's deploy and checks. A rebase that stops or a suite that fails sends the story back along the state's `send-back` transition, with a thread. A cluster failure is sent back by the kluster pass. A pass leaves the story where it is: nothing lands it.
- **The worked example.** `flai/cmd/testdata/e2e-suites-board.md` (S-0815) has a state `integration` of the `waiting` kind between review and done. It runs `integration`, `smoke`, and the cluster's steps, and the acceptance leaves from it. It is the lane's shape. It lacks a limit, a pull into it, and a landing on a pass.
- **This repository's board.** `design/workflows/board.md` is the baseline with `runs: {kluster: [deploy, checks]}` on review and `verify.when` on two moves ([ADR-0359](0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md)). `wip/kanban/board.md` sets in-progress 2 and review 2.

**Why after review, not before it.** A WIP-1 lane stops the rebasing only if it is the last stop before main, the state the acceptance leaves from. Between in-progress and review it would add a column and leave the churn: validated stories would still queue in review, and each acceptance would make the rest stale. It would also hold agents' hand-off to one at a time, behind a close-out of about 13 minutes for a story that changes `flai/`.

### Choices for the operator

Each choice gives its options, the recommendation, and why. A choice marked **settled here** follows from accepted ADRs and conventions. One marked **asked the operator** is a preference or a policy: TH-1546 asked it, and the operator took the recommendation.

1. **The lane's name, kind, and place.** Settled here.
   - (a) `validating`, of the `waiting` kind, after review and before done, for epics and stories. The transition with the `accept` effect leaves from it alone. (b) The same, named `integration`, as in S-0815's example. (c) A state of the `active` kind.
   - Recommended: (a). The waiting kind is what [ADR-0301](0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §2 gives the state the acceptance leaves: the agent's run has ended, its claim holds nothing ([ADR-0096](0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md)), and kluster deploys there. `flai check` reports an acceptance that leaves any other kind as the error `workflow.no-accept` (`flai/internal/workflow/validate.go:89`). An active state would restart the agent and hold ready stories by its claim. `integration` names one suite; `validating` names the step.
   - Tasks do not enter it: a task's move from review to done stays. An epic follows its stories into it, by ADR-0301 §2, and counts in no limit.
   - Its `runs` names what the acceptance needs verified over main: the slow suites and the cluster's steps. The `kluster-verified` rule moves to the acceptance, as in S-0815's example. What the move to review verifies stays as each project's file has it.

2. **Its WIP limit.** Settled here.
   - (a) `limit: true` on the state. Its value is in `wip/kanban/board.md`, set by `flai board limit validating <n>` and the board's lane menu, and the template's `board.md` sets 1. (b) The value in the workflow file, changed only by a story.
   - Recommended: (a), as ADR-0301 §2 chose for every limit.
   - One refinement of ADR-0301 §2: a lane whose limit `wip/kanban/board.md` does not set has the limit 1, not none. A lane with no limit would pull every approved story at once, and they would race as they do today. So 1 is the default in the template and in flai, though flai's embedded baseline gains no lane (choice 10).
   - flai serve never pulls past the limit. The operator's hand move into a full lane warns, as every move over a limit does (ADR-0301 §4).

3. **What approves a story into the lane.** Asked the operator; (b2), as recommended (TH-1546).
   - (a) The move from review to validating itself, refused while the lane is full. Whoever approves comes back when it has room.
   - (b) An approval kept while the story waits in review, as enqueueing is today ([ADR-0225](0225-while-the-merge-queue-batches-and-is-not-held-the-operator-s-acceptance-of-a.md)). flai serve pulls the next approved story whenever the lane has room. It shows as either:
     - (b1) a column of its own, `approved`, between review and validating;
     - (b2) a mark on the review card: who approved, when, and its place in line.
   - Recommended: (b2). With (a), the lane idles from a landing until someone comes back to approve the next story, and the operator watches the lane rather than review. With (b), the operator approves several stories in one sitting, and the lane drains them alone.
   - Against (b1): an `approved` state of the `queue` kind takes the story out of the kinds that keep its kluster namespace, and counts it as not started when its epic follows (ADR-0301 §2). One of the `waiting` kind takes it out of review's limit, so approved stories no longer hold the pull ([ADR-0073](0073-a-full-review-holds-the-pull-and-flai-check-strict-passes-over-review-over-its.md)). (b2) keeps every story waiting for the lane in review, under review's limit, so a slow lane slows the pull, which is the point of a limit.
   - An approval is the merge queue's enqueue: an entry in `.flai-cache/merge-queue/state.json` with who and when, and for the orchestrator the verified commit and the evidence (`mergequeue.Enqueued`). The operator gives it with `flai accept`, `flai move <story> done`, the board's accept, the review page, or `flai queue add`, and withdraws it with `flai queue remove`. A send-back withdraws it, as a send-back dequeues a story today.
   - Its cost: the wait for approval is not a transition, so no timer measures it. S-1009 and S-1014 read it from the queue's event log.

4. **Who may approve.** Settled here, but for the last point, which the operator confirmed as recommended (TH-1546).
   - The operator, always.
   - The orchestrator, while `orchestration.permissions.accept_reviews` is on, under [ADR-0093](0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md)'s conditions: its verifier passed at the branch's head, every criterion is ticked, the diff stays within the touches, no thread is open, and its evidence covers every criterion. They become the approval's conditions, as they are the enqueue's today (ADR-0173).
   - The landing records the approver as who accepted, as the merge queue lands as whoever enqueued (ADR-0176), and writes the orchestrator's evidence into the story's Notes as ADR-0093 §4 says.
   - No story's agent approves, as none accepts.
   - A story whose branch changes `design/workflows/board.md` is approved by the operator alone (ADR-0301 §7), and the lane lands it on that approval, as the operator's acceptance. This refines ADR-0301 §7's "never the merge queue": the operator decides, and the lane only carries the decision out.

5. **The lane and the merge queue.** Asked the operator; (b), as recommended (TH-1546).
   - (a) The lane is the merge queue made visible. The lane's stories are a batch and its limit the batch size; the queue's code builds, verifies, bisects, and lands them. The limit takes the place of `merge_queue.batch_max`.
   - (b) The lane runs on the state job (S-0810), one job per story in it, with a landing step added. It reuses the merge queue's approvals, eligibility, preflight ([ADR-0234](0234-before-it-builds-a-batch-the-merge-queue-runs-the-landing-s-preflight-on-the.md)), and dirty-main handling, and builds no batch. While a project's workflow has the lane, the merge queue builds no batch: the lane is the only way onto main.
   - (c) Both: the lane validates, then the merge queue lands.
   - Recommended: (b). The state job already does what the epic asks of the lane: the rebase, the suites, the cluster, and a send-back with a thread, once per entry. A batch rebases copies of its stories in a worktree of its own and verifies them together, while kluster checks only each story's own head (`klusterHolds`). At limit 1 a batch is one story, and bisection has nothing to do. (c) has two mechanisms landing, which S-1012 rules out.
   - Under (b), the host action and the keys:
     - The lane runs while flai serve serves the project, with no host action of its own. The workflow file is its switch, and taking the lane out is a story the operator accepts (ADR-0301 §7). A lane that did not run would hold every acceptance.
     - The `merge-queue` host action, `merge_queue.batch_max`, and `merge_queue.coalesce` have no effect while the workflow has the lane, and `flai check` advises so. A project without the lane keeps them as today.
     - `flai queue hold` holds the lane's pull, as it holds the queue today. It is the operator's way to move a story into the lane by hand and accept it there.
     - The lane does not need `accept_reviews`: the operator's approvals run it. The orchestrator approves only under it (choice 4).
   - The operator turned the merge queue off twice to see whether it made a difference, and found it made every story a batch of one or found it not eligible (TH-1546). The lane does not batch, so it never builds a batch of one. An approved story that is not eligible at its turn is passed over and keeps its place (choice 9), and the review card says why.

6. **Which moves of main restart a validation.** Settled here.
   - A validation, the lane's job and its landing, goes on over a move of main whose paths, from the commit it was verified over to main's head, are each either:
     - under flai's folders (`storygit.FlaiFolders`: the `wip` folder, and the design folder's `digest`, `analysis`, and `issues`) and not changed by the story's branch (ADR-0282, ADR-0342 §4); or
     - outside the story's change set by ADR-0303's overlap rule: not a path it changes, not in a Go package it changes, not a Go file that imports one, and not in a package one of its Go files imports.
   - Any other move restarts the job at main's new head. The restart is journalled as a revalidation, with why.
   - The commit the job was verified over does not move with each look, as ADR-0282 §3 says of a batch, so a later move that overlaps still restarts it.
   - The rule is the gate's: `verify_behind_main`'s paths, leave-outs, and overlap, through the function the auto-resolve trigger shares with the gate ([ADR-0395](0395-flai-serve-asks-on-its-own-for-a-story-s-rebase-and-resolve-only-when-main.md)). One rule decides what reaches a story, wherever it is asked.
   - At limit 1 no other story lands while one validates, but by hand. At a higher limit, a neighbour's landing is a move of main judged the same way.

7. **Where a story that fails validation goes.** Asked the operator on the conflict inside the shared paths; (a), as recommended (TH-1546).
   - **A rebase that stops outside `claims.shared`**, on paths the sync steps do not settle: sent back to in-progress along the lane's `send-back` transition, with a thread naming the paths, as the state job does today. Cause `conflict`.
   - **A rebase that stops only inside `claims.shared`**, after the section merge, the issue merge, and the ADR index merge: (a) sent back as any conflict; (b) waits in the lane, as the merge queue's `waiting` outcome does; (c) goes back to review with its approval kept, to be pulled again once main moves. Recommended: (a). At limit 1, a story waiting in the lane holds every approved story behind it. Main moving does not settle a conflict with main itself, so (c) retries the same stop. The merge queue's `waiting` covers a stop against a story ahead in the batch, which the lane has no form of. [ADR-0360](0360-a-rebase-settles-a-work-item-file-one-side-changes-only-by-flai-s-move-notes-a.md) §3 still applies: a send-back that repeats over the same conflict awaits the operator.
   - **A suite that fails**: sent back, with a thread naming the suite, its last lines, and the log. Cause `suite`.
   - **A kluster deploy or checks that fail**: the kluster pass sends the story back, once, with its own thread, as today. Cause `kluster`. A step the project cannot run is skipped and never holds the story (ADR-0312 §5).
   - **A landing refused for the story's own reason**, such as a thread opened on it meanwhile or an unticked criterion: back to review with the reason, its approval withdrawn.
   - **A landing held by the main checkout**, as the preflight finds or a dirty file the change would overwrite: the lane holds, with the operator's thread, as the merge queue holds today.
   - Each send-back frees the lane at once, and the next approved story is pulled.

8. **Stories waiting in review.** Settled here.
   - (a) Never rebased or re-verified before their turn. (b) Rebased when main overlaps them, as today.
   - Recommended: (a), the epic's outcome. flai serve's auto-resolve, the orchestrator's `resolve`, and the operator's Rebase and resolve act only on a story in the state the acceptance leaves from. For a story in review, `flai accept --resolve` and the MCP `resolve` refuse, naming the state they need. Its close-out ran when it moved to review; the lane verifies it over main once, at its turn.
   - The `overlapped` notice an acceptance records for each story whose claim covers its change (`overlapsOf`, `flai/cmd/accept_overlap.go:19`) still reaches a story in review, since its state is of the `waiting` kind. It says what main brought that touches the story. Its agent does nothing with it while the story waits, and runs no `flai stream sync`: the lane rebases the story at its turn, and a send-back brings the agent back to settle what the rebase cannot. `work-management.md`'s rule on the notice names a story in progress.

9. **The order the lane takes stories.** Asked the operator; (a), as recommended (TH-1546).
   - (a) The order they were approved, first approved first, as a batch picks enqueued stories today. (b) Oldest entry into review first, as the merge queue lists eligible stories. (c) The project's `orchestration.policy`, `wsjf` here. (d) An order the operator drags, as for ready.
   - Recommended: (a), then entry into review, then ID. An approved story that is not eligible at its turn, such as one a thread now holds, is passed over and keeps its place.
   - Why: first in, first out cannot starve a story, and S-0940's day shows what starvation costs. (c) ranks by value and size, so a large story can wait behind every smaller one approved after it: starvation by policy in place of a race. (b) ignores the operator's sequence of approvals. (d) asks the operator for a step the lane is meant to take alone, and review has no order to drag: ADR-0301 §1 gives `order` only to a `queue` state.

10. **A project with no workflow file, or a file without the lane.** Settled here.
    - It keeps today's behaviour, unchanged: the merge queue, its host action and keys, and the auto-resolve trigger as S-1010 narrows it.
    - flai's embedded baseline (`flai/internal/workflow/baseline/board.md`) stays today's board, as ADR-0301 §7 requires. The template's `design/workflows/board.md` gains the lane, so a new project has it. `flai upgrade` never changes a project's own file (ADR-0307 §4), and says once that the template's board gained the lane.
    - flai reads the lane by role, never by the name `validating`: a state of the `waiting` kind with `limit: true` that the acceptance leaves from and that a transition from review enters.
    - Under `acceptance.mode: pull-request`, the lane's rebase moves the pull request's head, and its landing waits for the forge's checks there, as every acceptance does ([ADR-0169](0169-under-pull-request-acceptance-every-acceptance-the-operator-s-and-the.md)). S-1012 builds local acceptance, which the template and this repository use.

11. **What rework means, for S-1009.** Settled here. `design/system/metrics.md` defines the section under S-1009's own ADR, from these meanings:
    - **A validation** is a verification job of a story waiting for its acceptance: a close-out (journal method `verify.job`), a rebase and resolve (`resolve.job`), a state job (`state.job`), or a merge queue batch's verification that holds the story. The one a story enters the state with is its first: its close-out at the move to review today, the lane's job on entry with the lane.
    - **A revalidation** is each validation after the story's first passing one in the state the acceptance leaves from, or in a waiting state before it. Each is split by who asked (flai on its own, the orchestrator, the operator) and by outcome (passed, stopped, failed, interrupted). They are read from the serve journal, `~/.flai/serve/journal.jsonl`, including the lane's restarts S-1012 journals, and from the merge queue's event log, `.flai-cache/merge-queue/events.jsonl`.
    - **A send-back** is each move along a `send-back` transition out of the state the acceptance leaves from, or out of a waiting state before it, by cause: `conflict` (a rebase stopped), `suite` (a tier failed), `kluster`, `queue` (a red batch bisected to the story), `review` (a pull request's check or reviewer), and `hand` (the operator's or an agent's move). They are read from the items' transitions and their reasons, the send-back threads, the conflict log (`.flai-cache/conflicts.jsonl`), and the merge queue's event log.
    - **Rework time** is, for each send-back, the time from it to the story's next entry into review: the agent's time. It is read from the transitions.
    - **Job time** is the summed duration of the revalidations: the machine's time. It is read from the journal's entries.
    - Each event belongs to one story and to the week it happened in. The same meanings apply to today's board, so the weeks before the lane are the baseline.
    - E-0041's 232 jobs counts every close-out and rebase-and-resolve job, those a story ran in progress included, so it is more than the validations and revalidations above. S-1009's ADR explains the difference, and S-1014 states its hypothesis in the figures S-1009 reports.

## Decision

**A validating lane, a state of the `waiting` kind after review with a WIP limit of 1 by default, is the only state a story's acceptance leaves from. flai serve pulls an approved story into it while it has room, rebases and verifies it once over main, restarts only when main brings in paths that overlap the story's change, and lands it on a pass. Stories waiting in review are never rebased or re-verified before their turn.** This refines [ADR-0093](0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md), [ADR-0173](0173-a-merge-queue-in-flai-serve-with-no-model-runs-behind-the-merge-queue-host.md), [ADR-0225](0225-while-the-merge-queue-batches-and-is-not-held-the-operator-s-acceptance-of-a.md), [ADR-0301](0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md), [ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md), and [ADR-0331](0331-under-accept-reviews-the-orchestrator-asks-flai-serve-for-rebase-and-resolve-of.md) for a project whose workflow has the lane; for any other project each stands as it is.

Each choice above is decided as recommended. The operator took the recommendation on choices 3, 5, 7, and 9, and on the last point of choice 4, on TH-1546 on 2026-12-18.

### 1. The lane in the workflow file

In outline, the template's lane, beside the baseline's states and transitions:

```yaml
states:
  - {name: review, kind: waiting, limit: true}
  - {name: validating, title: Validating, kind: waiting, limit: true, runs: {suites: [integration, smoke], kluster: [deploy, checks]}}
  - {name: done, kind: accepted}
transitions:
  - {from: review, to: validating, types: [story], by: [flai, operator], rules: [children-closed, criteria-ticked]}
  - {from: review, to: validating, types: [epic], rules: [children-closed, criteria-ticked]}
  - {from: validating, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked, kluster-verified]}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validating, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validating, to: review, types: [epic, story], rules: [reason-given]}
  - {from: [review, validating], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
```

Only flai serve and the operator move a story into the lane: no agent does, and the orchestrator approves instead (choice 4). An epic follows its stories by a transition of its own. The move from validating back to review has no effect: it returns a story whose landing was refused for its own reason (choice 7). S-1013 writes each file whole, with the `by`, `verify`, and suites its project needs, and holds it with `flai check --strict`.

### 2. The lane's pass

flai serve's pass for the lane, in order:

1. While the lane is under its limit and its pull is not held, it takes the first approved, eligible story in review, in the order of choice 9, and moves it into the lane as `flai`, recording the approver.
2. The entry starts the state job: the rebase, the suites, the cluster's steps.
3. While the job runs, main's moves restart it or not by choice 6.
4. A pass lands the story through `flai accept`, as its approver, as the merge queue's landing does (ADR-0176). The job verified it over the main it lands on, so it waits on no further close-out.
5. A failure goes where choice 7 says, and the lane's room frees at once.

Every event of the lane is journalled: entered, job started, restarted and why, landed, sent back and its cause.

### 3. Which story builds what

| Part | Story |
|------|-------|
| This ADR; `design/system/workflow.md`'s section on the lane as decided | S-1008 |
| Choice 11: the `rework` section of `metrics.md`, `flai stats`, and the Charts page, with the weeks before the lane as baseline | S-1009 |
| Choice 6's rule as one function, shared by the auto-resolve trigger and the gate | S-1010 |
| Choice 8: every pass that rebases, resolves, sends back, or wakes the orchestrator reads the state the acceptance leaves from by role; `flai accept --resolve` and the MCP `resolve` refuse a story in review | S-1011 |
| §2, choices 3, 5, 6, 7, and 9: the lane's pass, its approvals, its restarts, its landing, its send-backs, its journal, and the merge queue held off | S-1012 |
| §1, choices 1, 2, and 10: the lane in the template's and this repository's workflow files with limit 1, the limit's default, `flai check`'s advice on the merge queue's keys, the board and review page, the runbook, and the notice rule in `work-management.md` | S-1013 |
| Whether the lane did what E-0041 says, by choice 11's figures | S-1014 |

S-1009 lands before S-1013, so that the weeks before the lane are recorded. S-1011 lands before S-1012, so that no pass acts on stories in review once the acceptance leaves from the lane.

## Consequences

- One story at a time goes onto main, by default. A story that changes `flai/` holds the lane for its slow suites, about 13 minutes; one that changes only documents holds it for seconds. At 167 stories in four weeks, about six a day, the lane has room to spare.
- A story waiting in review costs no machine time. It is verified over main once, at its turn, and again only when main overlaps it while it validates. The state job's suite steps run through `flai verify`, which reuses across a clean rebase every tier main's new paths do not select (ADR-0342 §5).
- Review fills while the lane works, and review's limit holds the pull (ADR-0073). The constraint shows on the board, where the operator can see it and raise the limit.
- Every landing goes through the lane. With choice 3 as recommended, an acceptance of a story in review becomes its approval, and a landing by hand needs the lane's pull held.
- Approvals live in the host's cache, as enqueues do. A lost cache loses approvals, not work.
- The six places that read review by name read the role first (S-1011). Until then, the lane must not go into a workflow file.
- For a project with the lane, the merge queue builds no batch, and its host action and keys do nothing. A project without the lane sees no change.
- A send-back out of the lane is visible by its cause, and the rework it costs is measured, so S-1014 can judge the lane by figures, not impressions.
- The change to this repository's `design/workflows/board.md` that adds the lane is accepted by the operator alone (ADR-0301 §7).

## Alternatives considered

- **The lane before review**, between in-progress and review. It leaves the churn: validated stories still queue in review, and each acceptance makes the rest stale. It also holds the agents' hand-off to one at a time, behind a 13-minute close-out. The epic's notes give the reasons.
- **The merge queue as it is, turned on again.** It serialises the landing, and the auto-resolve trigger passes over a story once it is enqueued. But a story in review that is not yet enqueued is still rebased over each acceptance. A batch is dropped by any move of main outside `wip/` (ADR-0282), so the digest entries that restarted S-0940 drop batches too. It runs only under `accept_reviews`, the board does not show it, and the operator turned it off twice after finding that it made every story a batch of one or found it not eligible (TH-1546).
- **No lane, only the narrowed trigger** (S-1010). It stops the rebases over digest entries and paths that do not overlap. But a story that changes `flai/` overlaps most acceptances of other `flai/` stories, so S-0940's starvation by seven faster stories stays: each landing still makes the slow story's job stale before it ends.
- **A lane that batches** its stories, verified together, with bisection. It is choice 5's (a). At limit 1 it is the state job with more machinery; above 1 it trades a story's own cluster check for a shared verification.
- **A review limit of 1.** A full review holds the pull, and a move over a limit only warns (ADR-0073, ADR-0301 §4). So it stops new work, not the race: a second story still enters review and races the first, and while one waits for acceptance no story starts.
