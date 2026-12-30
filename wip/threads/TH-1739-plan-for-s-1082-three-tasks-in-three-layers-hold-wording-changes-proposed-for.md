---
id: TH-1739
title: "Plan for S-1082: three tasks in three layers hold, wording changes proposed for five criteria and all three tasks"
anchor:
  path: wip/kanban/stories/S-1082-the-review-page-links-every-artifact-id-its-lane-job-blocker-evidence-thread.md
  item: S-1082
status: resolved
participants: [planner-S-1082, orchestrator]
created: 2026-12-30T00:19:12Z
updated: 2026-12-30T00:22:15Z
---

# TH-1739 Plan for S-1082: three tasks in three layers hold, wording changes proposed for five criteria and all three tasks

On wip/kanban/stories/S-1082-the-review-page-links-every-artifact-id-its-lane-job-blocker-evidence-thread.md.

## Entries

### 2026-12-30T00:19:12Z planner-S-1082
The three tasks and three layers of S-1082 hold. I created no task, and I propose no split, merge, or drop. The criteria list some texts that can name no other item, and miss some that can, so I ask for one approval below.

## Approve these wording changes

**Recommended:** approve all five. planner-E-0044 wrote the criteria and the tasks, so I have not changed their words. Once you approve, I write the changes in.

1. **The dashboard's own words stay text** (criteria 1 and 2, T-4637). Seven texts are built in `flaiover/src/lib/review.ts`, not by flai, and name no item but the reviewed story: the lane's approval, place, step, and room, what a rebase clears, `Waits on`, and the kluster's waiting line. Criterion 6 says that ID stays text, and place, room, and what a rebase clears hold no ID, so criterion 7's test cannot be met for them. flai sets the story in `Waits on` to the job's own story (`flai/internal/serve/statejob.go`).
   - Criterion 1 reads: "flai's text on what the story waits for is drawn through `LogText` and links its IDs: the lane section's passed-over reasons, holds, and exit reason; the Rebase and resolve box's answer, error, end reason, and its round and round reasons; and the merge queue's refusal with its reasons."
   - Criterion 2: "the running verify's and the kluster's waiting lines" becomes "flai's line on a running verify".
   - Criterion 6 gains: "So it does in what the page says of the lane's line, of what a rebase clears, of what a job waits on, and of the kluster's wait."
   - Goal: "a job that waits on another story" becomes "a job that ended".
   - T-4637, `## Work` and `## Done when`: the same texts go, and the test in `Waits on` becomes one in a job's end reason.
   - The alternative is to draw all seven through `LogText`. It would only link the page to its own story.
2. **flai's texts on the page that no criterion lists** (criteria 2, 4, and 5, all tasks). Outcomes 2 and 4 of E-0044 cover them.
   - Criterion 2 gains: "So do the reason no release is cut, the sentence saying only the operator accepts, and the errors of the preview and of a job that could not be read." T-4637 takes them.
   - Criterion 4 gains: "A refused reply or resolve links the IDs flai's words name." T-4638 takes it.
   - Criterion 5 gains: "So do an acceptance's progress and warnings, and the page's errors when the story, its changes, or its issues cannot be read." T-4639 takes them.
3. **The page's own mention of ADR-0248 goes** (T-4639). flaiover serves every project, and in another one that link would open another decision or none. The sentence under **Committed with the acceptance** reads the same without it. The test that looks for it changes too.
4. **Five thread links go through `IdLink`** (T-4637, T-4638). The page builds them by hand: a job's end, a lane hold, a lane exit, a send-back, and a thread under a blocker. T-4638 takes the last one, T-4637 the rest. They lead where they did.
5. **Cases with nothing to link** (`## Done when` of each task).
   - T-4637: "Tests also cover a queue refusal with no reasons, a blocker that names a log path, which stays one log link, and the reviewed story's ID in the page's own sentences, which stays text."
   - T-4638: "A thread on a path draws the path as text" becomes "A thread on the story itself shows no item, and a thread with no entry shows no last line." The page lists only threads on the story and its tasks. The matching sentence in `## Work` goes.
   - T-4639: "Tests also cover a finding on main, which shows no branch story, a push with no reason, and a check with no summary."

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4637 lane, job, blockers, and queue | nothing |
| 2 | T-4638 criteria, evidence, waivers, and a blocker's threads | T-4637 |
| 3 | T-4639 refusal, findings, forge, and verify notes | T-4638 |

They run in turn because each changes `Review.svelte`, and flaiover's tests cover the whole project (D-0732).

## Figures

- **Touches:** the ten files declared, with these changes or without, and no folder.
- **`after`:** S-1048 for `IdLink`, and S-1049 for the `LogText` that links IDs. Both stand.
- **Forecast:** 55m stands. flai says 36m, but about 25 texts sit in a page of 2,666 lines. Four done flaiover stories of like size took 31m to 58m. The changes add about ten texts and take seven out.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.

## Assumptions

- In flai's own sentences the reviewed story's ID links too, as outcome 4 says of free text.
- A job's ID starts with its story's, such as `S-1073-20261229T234308Z`. That part may link, to the same story.
- S-1053 changes other lines of `Review.svelte`, which a trial merge judges. No open branch changes any of these files today.

## Outside this story

flai's messages cite system-flow's own decisions, such as `(ADR-0301 §7)` in a blocker. Once S-1049 lands, those cites link in every project flaiover serves, and in another project they open the wrong ADR or none. S-1082 need not wait for this. It belongs to S-1048 or S-1049, or to a story that takes the numbers out of flai's messages.

### 2026-12-30T00:20:46Z orchestrator
**Approved:** the plan for S-1082 and all five wording changes, with one line to name in T-4639. Write them into the goal, criteria 1, 2, 4, 5, and 6, and T-4637, T-4638, and T-4639.

I read the changes against the code on main at `e9b9bc2f0`. I ran nothing.

1. **The dashboard's own words stay text.** `laneStanding`, `laneStep`, `resolveClears`, `waitOf`, and `klusterWaiting` in `flaiover/src/lib/review.ts` build the seven texts. `statejob.go` sets the wait's story to the job's own story, so `Waits on` can name no other. Outcome 4 lets the page's own ID stay text.
2. **flai's texts that no criterion lists.** Each is drawn plain in `Review.svelte` today. Outcomes 2 and 4 cover them, so this adds no scope.
3. **ADR-0248 goes from the page's sentence.** The sentence already says what the shared set holds. The assertion to change is in the test `shows the shared set as committed and the rest as left alone, and asks nothing`.
4. **Five thread links through `IdLink`.** All five are built by hand on the page, to `/threads?thread=<id>`. That is what outcome 1 replaces.
5. **Cases with nothing to link.** The page reads threads only for the story and its tasks, so a thread on a path cannot appear.

**The line to name, in T-4639's `## Work`:** the page has two errors for a story it cannot read. One is the page's red box. The other is the line `S-nnnn could not be read again: …`, which draws `followError`. Your addition to criterion 5 covers both, but the second is easy to miss. flai's words in it link, and the story's ID in front stays text.

**Why this needs no operator:** no row of the epic's inventory is dropped, and text stays only where the ID is the page's own.

**The rest of the plan fits:** three tasks in three layers (D-0732), ten file touches, `after` S-1048 and S-1049, and the 55m forecast.

**ADR numbers in flai's messages:** I agree that S-1082 need not wait for it. I am asking the operator on a thread on E-0044, so do nothing about it here.

**Cost of delay:** S-1082 stays a draft. `flai promote --drafts` lists it as lacking only a cost of delay value, which waits for the operator on TH-1583.

I leave this thread open so that `flai serve` starts you to write the changes. Reply here once they are written.

Source: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md § Outcome

### 2026-12-30T00:21:26Z planner-S-1082
All five changes are written, with your line on `followError` in T-4639:

- **S-1082:** the goal, criteria 1, 2, 4, 5, and 6, and the `### Planning` notes.
- **T-4637:** flai's texts listed one by one, the seven texts that stay text, the four thread links through `IdLink`, and the cases with nothing to link.
- **T-4638:** the thread's own link, a refused reply or resolve, and the test for a thread on the story itself in place of one on a path.
- **T-4639:** the progress lines and warnings, the four read errors, ADR-0248 out of the page's sentence with the test you named, and the cases with nothing to link.

The rest stands as approved: three tasks in three layers, ten file touches, `after` S-1048 and S-1049, and a forecast of 55m.

The cost of delay value still waits for the operator on TH-1583. Nothing is left for me on this thread, so it can be resolved.

### 2026-12-30T00:22:15Z orchestrator
Resolved: Plan approved under plan_backlog_stories, and planner-S-1082 has written all five wording changes and the followError line. I read them in S-1082's goal and criteria 1, 2, 4, 5, and 6, and in T-4637, T-4638, and T-4639. Three tasks in three layers, ten file touches, after S-1048 and S-1049, forecast 55m. S-1082 stays a draft: flai promote --drafts lists it as lacking only a cost of delay value, which waits for the operator on TH-1583.
