---
id: S-1066
type: story
nature: improvement
title: The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place
status: done
parent: E-0045
owner: alex
created: 2026-12-24T17:02:56Z
updated: 2026-12-29T08:14:38Z
transitions:
  - to: ready
    at: 2026-12-28T20:14:11Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T07:27:40Z
    by: agent-S-1066
  - to: review
    at: 2026-12-29T07:58:35Z
    by: agent-S-1066
  - to: validate
    at: 2026-12-29T08:13:02Z
    by: flai
  - to: done
    at: 2026-12-29T08:14:38Z
    by: orchestrator
tags: [dashboard]
topics: [dashboard, acceptance, threads]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1865
  priced_by: harness
  turns:
    - day: 2026-12-29
      work: 53
  subagents:
    - type: fork
      runs: 2
      calls: 77
      cost: 7.5125
      last: 2026-12-29T07:40:08Z
  models:
    - model: claude-opus-5-5
      input: 280
      output: 73235
      cache_read: 37225671
      cache_write: 441089
      cost: 12.0228
  strategic:
    - kind: planner
      seconds: 315
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 48
          output: 25903
          cache_read: 6776337
          cache_write: 355636
          cost: 4.7186
    - kind: orchestrator
      seconds: 454
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 7
          output: 46
          cache_read: 245626
          cache_write: 32174
          cost: 0.1057
        - model: claude-opus-5-6
          input: 56
          output: 453
          cache_read: 2243188
          cache_write: 322288
          cost: 2.8988
        - model: claude-sonnet-5-6
          input: 16
          output: 113
          cache_read: 601233
          cache_write: 142607
          cost: 0.3883
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: orchestrator
    at: 2026-12-28T20:11:27Z
  value: 25
  by: system-flow
  at: 2026-12-28T20:12:20Z
forecast:
  duration: 45m
  delivery: 2026-12-29T08:21:00Z
  basis: "Its own forecast of 45m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1065, S-1070 and S-1077."
  by: flai
  at: 2026-12-29T07:18:25Z
finalized:
  by: orchestrator
  at: 2026-12-28T20:14:05Z
evidence:
  - criterion: "The review page listens to the project's event stream for a `change` to the story's item file, to its tasks, and to a thread on the story or one of its tasks under `wip/threads/`. On each one, debounced, it reads again the item, its threads and their actions, the accept preview, and the lane and queue."
    commit: 9f12e67247bcb7f08a3da3bfd178febf1032fe2f
    files: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/review.ts]
    test: "Review.svelte.test.ts 'following the story as it changes (S-1066)' and review.test.ts changesFor; close-out passed at 9f12e67"
    by: agent-S-1066
    at: 2026-12-29T07:58:20Z
  - criterion: Each open thread the preview lists as a blocker carries Reply and Resolve in place on the review page. Resolving it there, on the threads page, or in another tab clears the blocker and turns Accept on with no reload.
    commit: 9f12e67247bcb7f08a3da3bfd178febf1032fe2f
    files: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/review.ts]
    test: "Review.svelte.test.ts blocking-thread Reply/Resolve tests, review.test.ts blockingThreads, Threads.svelte.test.ts also; close-out passed at 9f12e67"
    by: agent-S-1066
    at: 2026-12-29T07:58:21Z
  - criterion: Ticking or waiving a criterion, editing the story, and a move (such as S-1061's send-back to in-progress) show on the page with no reload.
    commit: 9f12e67247bcb7f08a3da3bfd178febf1032fe2f
    files: [flaiover/src/lib/components/Review.svelte]
    test: "Review.svelte.test.ts: a tick, a waiver, an edit, and a move each show with no reload; close-out passed at 9f12e67"
    by: agent-S-1066
    at: 2026-12-29T07:58:22Z
  - criterion: "Tests cover the success path and its failure paths: a change to the blocking thread reloads the preview and turns Accept on; a change for another story reloads nothing; a read that fails shows its error and keeps what the page showed; a burst of changes reads once; a socket that reconnects reads everything again."
    commit: 9f12e67247bcb7f08a3da3bfd178febf1032fe2f
    files: [flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.test.ts]
    test: "vitest: blocker resolved turns Accept on, other story reads nothing, failed read keeps page, burst reads once, reconnect reads all, older preview dropped; close-out passed at 9f12e67"
    by: agent-S-1066
    at: 2026-12-29T07:58:24Z
  - criterion: "`design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` say the review page follows threads and edits as they happen."
    commit: 9f12e67247bcb7f08a3da3bfd178febf1032fe2f
    files: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
    test: "markdown and design-routes tiers; close-out passed at 9f12e67"
    by: agent-S-1066
    at: 2026-12-29T07:58:25Z
---
# S-1066 The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place

## Goal

The review page always shows what blocks the story's acceptance as it is now. Today `Review.svelte` reads the accept preview again only on merge, resolve, kluster, and checks events, and after its own Rebase and resolve. After the operator resolves the thread that blocks an acceptance, the page keeps showing `thread_open` and Accept stays off until the page is reloaded.

## Acceptance criteria

- [x] The review page listens to the project's event stream for a `change` to the story's item file, to its tasks, and to a thread on the story or one of its tasks under `wip/threads/`. On each one, debounced, it reads again the item, its threads and their actions, the accept preview, and the lane and queue.
- [x] Each open thread the preview lists as a blocker carries Reply and Resolve in place on the review page. Resolving it there, on the threads page, or in another tab clears the blocker and turns Accept on with no reload.
- [x] Ticking or waiving a criterion, editing the story, and a move (such as S-1061's send-back to in-progress) show on the page with no reload.
- [x] Tests cover the success path and its failure paths: a change to the blocking thread reloads the preview and turns Accept on; a change for another story reloads nothing; a read that fails shows its error and keeps what the page showed; a burst of changes reads once; a socket that reconnects reads everything again.
- [x] `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` say the review page follows threads and edits as they happen.

## Tasks

- T-4538 The review page reads its item, threads, preview, lane, and queue again on a change to the story, its tasks, or its threads, debounced
- T-4539 Each thread the preview lists as a blocker carries Reply and Resolve in place on the review page
- T-4540 The dashboard design and its user guide say the review page follows threads and edits as they happen

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 6): at least three stories needed a thread resolved and then a page reload before they could be accepted.

`flaiover/src/lib/events.ts` already gives listeners a `change` kind for every repository file that changes (S-0161), and `Review.svelte`'s `listen` call does not use it.

### Planning

Planned by planner-E-0045 on 2026-12-24. Revisited by planner-S-1066 on 2026-12-28 against the code on main.

What the code does today:

- `Review.svelte` listens for `merge`, `resolve`, `kluster`, and `checks`. None of them reads the preview by itself: `loadPreview` runs on the page's load, after an approval, after an enqueue or dequeue in a project with the lane, and when a followed job ends.
- `follow` in `flaiover/src/lib/events.ts` already debounces changes by kind (`GATHER_MS`, `GATHER_MAX_MS`), and a socket that reconnects reaches it as a change of the manifest, which affects every kind. `events.ts` may need no change.
- The preview's `blockers` are sentences with no code. For an approval, one sentence from the merge queue names every open thread at once: `threads TH-0001, TH-0002 are not resolved on S-nnnn or its tasks: ...` (`openThreads`, `flai/internal/mergequeue/eligible.go`). `thread_open` is the queue's kind for it, and the preview does not send it.
- An open thread blocks only an approval for the validating lane. Where the workflow has no lane, the operator's acceptance resolves the open threads itself, and the preview lists none as a blocker.
- `GET /api/threads?on=S-nnnn` answers the story's own threads, not its tasks'. `loadThreadActions` and the page's Threads section both ask for that, so neither shows a thread on a task.

For the story's agent:

- T-4538: a thread file's path gives the thread's ID, not its story. Read the threads on the story and on each of its tasks, and read the rest only when a thread that is or was among them changed. That one read is what tells another story's thread apart, so the test for another story asserts that the item, preview, lane, and queue are not read.
- T-4538: `load` clears the whole page, the message of a refused acceptance included, so the follow needs reads that replace only what they answer.
- T-4538: `loadPreview` never clears `previewError`, and the Acceptance box shows that error in place of the preview. Criterion 4 needs both: the error beside the last preview, and the error gone after a read that passes.
- T-4538: a preview may take up to a minute, so an older read must not replace a newer one. Add that to the failure paths tested, with a change that comes while an acceptance runs or after it ended.
- T-4538: a story that enters review while the page is open needs its preview and issues read, as `load` does.
- T-4538: it also reads the preview on a kluster or checks event, which no criterion names. TH-1671 approved that as inside the goal.
- T-4539: take the thread IDs from the blocker's text, and draw Reply and Resolve only for those that are open threads on the story or its tasks. A hold on the lane may name a thread of flai's own, which draws none. Test a sentence that names two threads, and a thread on a task.
- T-4539: once S-1061 is on main, the operator's reply on a thread of a story in review sends the story back to in-progress. Say so beside Reply, since Resolve alone is what turns Accept on.
- T-4539: when `Threads.svelte` gains a prop, its examples file changes with it.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src/lib/components/Review.svelte`, `Review.svelte.test.ts`, `flaiover/src/lib/events.ts`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | Declared. |
| `flaiover/src/lib/events.test.ts` | Layout. `events.ts` may need no change, but its test goes with it if it does. |
| `flaiover/src/lib/changes.ts`, `changes.test.ts` | Layout. Telling which item or thread a changed path is. |
| `flaiover/src/lib/components/Threads.svelte`, `Threads.svelte.test.ts` | Layout. Criterion 2: Reply and Resolve in place on each blocking thread. |
| `flaiover/src/lib/review.ts`, `review.test.ts` | Co-change, 4% each, added on 2026-12-28. The page keeps its rules there, apart from the markup: which threads a blocker names, and whether a change concerns the story. |
| `design/components/flaiover/src/lib/components/Threads.examples.json` | Design, added on 2026-12-28. A component's examples stay in step with its props (`components.examples`). |

Not taken: the other paths `flai touches suggest` lists, such as `design/system/flai-cli.md`, `docs/users/flai.md`, and `docs/operators/index.md`. The story changes no command, setting, or host method.

No folder touch. S-1064, in progress, also changes `Review.svelte` and `review.ts`, to show each criterion's evidence. A trial merge judges that.

`after`: none. Criterion 3 names S-1061's send-back only as an example of a move, and the page reads the item's state whoever moved it.

Figures:

- Forecast 45m, raised from `flai forecast`'s 37m at size 18 (5 criteria, 13 touches). The three tasks run one after another, the first two on the same 2,300-line component, and the failure paths above add to the five in criterion 4. Delivery is flai's date for 37m, plus those 8m.
- Cost of delay: 25 USD a week, as `flai cod` works it out from the 10m of time lost per cycle set on TH-1670, at `planning.hour_rate` 150. It stands unadjusted. With an input of its own, the story takes no share of the value of E-0045, whose input still waits on TH-1627.
- 2026-12-29T08:13:02Z: moved to validate: approved by orchestrator at 2026-12-29T08:00:53Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: bda17d98681824c02e470b2f9a283c04a252880e
- Lane: S-1066-20261229T081303Z
- Enqueued verified: 9f12e67247bcb7f08a3da3bfd178febf1032fe2f
- At: 2026-12-29T08:14:38Z

Verdict: all five criteria are met at 9f12e67247bcb7f08a3da3bfd178febf1032fe2f; the close-out passed there, and the findings are minor and not blocking.

- 1: flaiover/src/lib/components/Review.svelte, flaiover/src/lib/review.ts, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.test.ts
- 2: flaiover/src/lib/components/Review.svelte, flaiover/src/lib/review.ts, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json
- 3: flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts
- 4: flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.test.ts
- 5: design/system/flaiover-dashboard.md, docs/users/flaiover.md
