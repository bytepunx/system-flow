---
id: S-1066
type: story
nature: improvement
title: The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place
status: backlog
parent: E-0045
owner: alex
created: 2026-12-24T17:02:56Z
updated: 2026-12-24T17:52:37Z
transitions: []
tags: [dashboard]
topics: [dashboard, acceptance, threads]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/events.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/events.test.ts, flaiover/src/lib/changes.ts, flaiover/src/lib/changes.test.ts, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 22
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 7
          output: 46
          cache_read: 245626
          cache_write: 32174
          cost: 0.1057
draft: true
forecast:
  duration: 45m
  delivery: 2026-12-25T16:54:00Z
  basis: "Its own forecast of 45m; 40th in the pull order with an in-progress limit of 4, behind S-1014, S-1034, S-1035, S-0241, S-1036, S-1038, S-1039, S-1040, S-1041, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1056, S-1057, S-1060, S-1061, S-1062, S-1063, S-1064 and S-1065."
  by: flai
  at: 2026-12-24T17:52:37Z
---
# S-1066 The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place

## Goal

The review page always shows what blocks the story's acceptance as it is now. Today `Review.svelte` reads the accept preview again only on merge, resolve, kluster, and checks events, and after its own Rebase and resolve. After the operator resolves the thread that blocks an acceptance, the page keeps showing `thread_open` and Accept stays off until the page is reloaded.

## Acceptance criteria

- [ ] The review page listens to the project's event stream for a `change` to the story's item file, to its tasks, and to a thread on the story or one of its tasks under `wip/threads/`. On each one, debounced, it reads again the item, its threads and their actions, the accept preview, and the lane and queue.
- [ ] Each open thread the preview lists as a blocker carries Reply and Resolve in place on the review page. Resolving it there, on the threads page, or in another tab clears the blocker and turns Accept on with no reload.
- [ ] Ticking or waiving a criterion, editing the story, and a move (such as S-1061's send-back to in-progress) show on the page with no reload.
- [ ] Tests cover the success path and its failure paths: a change to the blocking thread reloads the preview and turns Accept on; a change for another story reloads nothing; a read that fails shows its error and keeps what the page showed; a burst of changes reads once; a socket that reconnects reads everything again.
- [ ] `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` say the review page follows threads and edits as they happen.

## Tasks
- T-4538 The review page reads its item, threads, preview, lane, and queue again on a change to the story, its tasks, or its threads, debounced
- T-4539 Each thread the preview lists as a blocker carries Reply and Resolve in place on the review page
- T-4540 The dashboard design and its user guide say the review page follows threads and edits as they happen

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 6): at least three stories needed a thread resolved and then a page reload before they could be accepted.

`flaiover/src/lib/events.ts` already gives listeners a `change` kind for every repository file that changes (S-0161), and `Review.svelte`'s `listen` call does not use it.

### Planning

Planned by planner-E-0045 on 2026-12-24, from the code as an explorer read it.

What the code does today:

- `Review.svelte` listens for `merge`, `resolve`, `kluster`, and `checks`. It reads the preview (`loadPreview`) only on its own load, on lane and queue reads, and when a job ends.
- `flaiover/src/lib/changes.ts` already sorts a changed path into kinds, `thread` and `item` among them (`kindOf`).
- `Threads.svelte`, which the review page embeds, already follows `thread` and `item` changes, but only to reload its own list. It is where Reply and Resolve live, so criterion 2 reuses it for the blocking threads.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src/lib/components/Review.svelte`, `Review.svelte.test.ts`, `flaiover/src/lib/events.ts`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | Declared. |
| `flaiover/src/lib/events.test.ts` | Layout. `events.ts` may need no change, but its test goes with it if it does. |
| `flaiover/src/lib/changes.ts`, `changes.test.ts` | Layout. Telling which story a thread change is about, when the path alone does not say. |
| `flaiover/src/lib/components/Threads.svelte`, `Threads.svelte.test.ts` | Layout. Criterion 2: Reply and Resolve in place on each blocking thread. |

No folder touch. S-1064 also changes `Review.svelte`, to show each criterion's evidence. A trial merge judges that.

`after`: none. Criterion 3 names S-1061's send-back only as an example of a move.

Figures:

- Forecast 45m, raised from `flai forecast`'s 22m at size 10 (5 criteria, 5 touches). The follow is debounced and has five failure paths to test, and Reply and Resolve go in place. S-1020, a page with its route, took about 1h of agent time.
- Cost of delay: none yet. Neither this story nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, on the epic.
