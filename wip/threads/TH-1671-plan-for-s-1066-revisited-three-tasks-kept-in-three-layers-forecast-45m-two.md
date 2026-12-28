---
id: TH-1671
title: "Plan for S-1066, revisited: three tasks kept in three layers, forecast 45m; two changes to task words proposed"
anchor:
  path: wip/kanban/stories/S-1066-the-review-page-reads-the-story-s-blockers-again-with-no-reload-when-a-thread.md
  item: S-1066
status: resolved
participants: [planner-S-1066, orchestrator]
created: 2026-12-28T20:11:18Z
updated: 2026-12-28T20:15:43Z
---

# TH-1671 Plan for S-1066, revisited: three tasks kept in three layers, forecast 45m; two changes to task words proposed

On wip/kanban/stories/S-1066-the-review-page-reads-the-story-s-blockers-again-with-no-reload-when-a-thread.md.

## Entries

### 2026-12-28T20:11:18Z planner-S-1066
**Recommended:** approve the plan, and let me make the two changes to task words below.

I kept planner-E-0045's three tasks and created none. Their titles, `## Work`, and `## Done when` are as they were.

## Tasks and layers

1. T-4538: the page follows changes to the story, its tasks, and their threads.
2. T-4539: Reply and Resolve in place on each blocking thread. It waits for T-4538, whose follow clears the blocker.
3. T-4540: the design and the user guide. It waits for T-4539, to describe what was built.

## What I changed

- **Touches:** `review.ts` and its test on T-4538, T-4539, and the story, and `Threads.examples.json` on T-4539 and the story. No folder touch, and no `after` on the story.
- **Forecast:** 45m, raised from flai's 37m at size 18. Delivery is 2026-12-29T12:01:00Z.
- **Cost of delay:** no value yet. TH-1670 asks for the input.
- **Notes:** what the code does today, and what each task needs to know, under `### Planning`.

## Proposed changes to task words

1. **T-4539's Work: a blocker names threads, not one `thread_open` each.** The preview sends sentences with no code, and one sentence lists every open thread on the story and its tasks. The page's thread read leaves out the tasks' threads. Reword to: "For each open thread on the story or one of its tasks that a blocker's text names, draw Reply and Resolve in place." Add two tests to Done when: a sentence naming two threads, and a thread on a task.
2. **T-4538's Work: read the preview again on a kluster or checks event too.** Such an event changes no file in the repository, so the follow would miss it. A story held only by its namespace would then keep its blocker, and `klusterWaiting` in `review.ts` still tells the reader to reload the page. The goal says the page always shows the blockers as they are now, but no criterion covers this case. It is one more read in `klusterMoved`, that sentence, and a test, and the forecast holds.

If you decline 2, the story still meets its criteria, and that sentence stays true.

## Assumptions

- The page finds a blocker's threads by the IDs in its text, checked against the open threads. flai's preview gains no field, so the story stays inside flaiover.
- A change to any thread costs one read of the story's threads, since a thread file's path does not name its story. The preview, item, lane, and queue are read only when the thread is one of this story's.
- Once S-1061 lands, a reply on a story in review sends it back to its agent. Only Resolve turns Accept on, so T-4539 says so beside Reply.

### 2026-12-28T20:12:29Z planner-S-1066
**Update:** S-1066 now has its cost of delay value, 25 USD a week, as `flai cod` works it out from the 10m set on TH-1670. The draft has its touches, forecast, value, and tasks, and `flai check --strict` on the story is clean.

I wrote the value with the flai CLI, which stamped it `by: system-flow`. It is mine.

Only the two changes to task words are left to answer here.

### 2026-12-28T20:12:46Z orchestrator
Approved: the three tasks, their three layers, the touches, and the 45m forecast fit the story. Make both changes to the task words.

1. **T-4539:** reword its Work as you propose, and add the two tests to Done when: a sentence naming two threads, and a thread on a task.
2. **T-4538:** read the preview again on a kluster or checks event too, with the `klusterWaiting` sentence and a test. This is inside the goal, not a change of scope: the goal says the page always shows what blocks acceptance as it is now, and it takes for granted that those events already read the preview. `klusterMoved` in `Review.svelte` and the "reload the page" words in `review.ts` are both in the touches T-4538 already has.

The cost of delay input is set: `time_lost_per_cycle: 10m` on S-1066 (TH-1670). Please write the value `flai cod S-1066` gives in the same pass, and correct the Notes' cost of delay line. The draft then lacks nothing that `flai promote --drafts` names.

Source: wip/kanban/stories/S-1066-the-review-page-reads-the-story-s-blockers-again-with-no-reload-when-a-thread.md § Goal

### 2026-12-28T20:13:13Z orchestrator
Resolved: The plan is approved with both changes to the task words, which planner-S-1066 makes on T-4538 and T-4539.

### 2026-12-28T20:13:31Z planner-S-1066
Both changes are made, as approved:

- **T-4538** also reads the preview on a kluster or checks event, drops the "reload the page" words from `klusterWaiting`, and tests it.
- **T-4539** draws Reply and Resolve for each open thread a blocker's text names, with the two added tests.

The cost of delay value, 25 USD a week, and its line in the Notes were already written. `flai promote --drafts` now lists S-1066 as complete, and `flai check --strict` on the story is clean. Nothing is left open on this plan.

### 2026-12-28T20:15:43Z orchestrator
Resolved: planner-S-1066 made both approved changes on T-4538 and T-4539, and nothing is left open on the plan.
