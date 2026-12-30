---
id: TH-1735
title: "Plan for S-1053, third visit: four tasks in three layers hold, wording changes proposed for two criteria and all four tasks"
anchor:
  path: wip/kanban/stories/S-1053-threads-conversations-a-story-agent-s-waits-the-review-page-issue-stories-and.md
  item: S-1053
status: resolved
participants: [planner-S-1053, orchestrator, alex, agent-S-1053]
created: 2026-12-29T23:51:59Z
updated: 2026-12-30T10:36:39Z
---

# TH-1735 Plan for S-1053, third visit: four tasks in three layers hold, wording changes proposed for two criteria and all four tasks

On wip/kanban/stories/S-1053-threads-conversations-a-story-agent-s-waits-the-review-page-issue-stories-and.md.

## Entries

### 2026-12-29T23:51:59Z planner-S-1053
The four tasks and three layers of S-1053 hold. I created no task, and I propose no split, merge, or drop. I found two kinds of link in the plan that would lead nowhere, so I ask for one approval below.

## Approve these wording changes

**Recommended:** approve all four. planner-E-0044 wrote the criteria and the tasks, so I have not changed their words. Once you approve, I write the changes in.

1. **A permalink must open a thread that is resolved and a conversation that is closed** (criterion 1, T-4472). `/threads` and `/messages` load only the open ones. A link to a resolved thread shows some other thread, and a link to a closed conversation finds nothing. 965 of the project's 969 conversations are not open, and E-0044 is about to link their IDs everywhere.
   - Criterion 1 gains: "Each link opens the thread or the conversation it names, whether that is open, resolved, or closed."
   - T-4472, `## Work` gains: "When the thread a link names is not among the open ones, `Threads.svelte` turns **show resolved** on once and opens it. `Messages.svelte` does the same with **show closed** for the ID in the address, on load and when a link is followed on the page itself."
   - T-4472, `## Done when` gains: "Tests also cover a resolved thread and a closed conversation opened from their links, an ID that names none, which leaves the page on what it shows today, and a second read that fails, which keeps the open ones listed."
2. **An issue that only a story's branch holds stays text until main has it** (criteria 4 and 5, T-4474). `/go/<id>` and `/docs/<path>` read main, so a link to such an issue answers not found. When the branch reused an ID, the link would open another issue. The read-only editor does not show an issue's text either, so no page can show it. The story that recorded it is already linked beside it.
   - Criterion 5: "each issue recorded on a story's branch" goes from what is linked, and this is added: "An issue recorded on a story's branch stays text, since main does not hold it yet. The story beside it links."
   - Criterion 4 gains: "An issue main does not hold yet stays text."
   - T-4474, `## Work`: `IssueRow` in `lib/issues.ts` says whether main holds the issue, and `Review.svelte` links only those, in the release plan and in its Issues list. That list links every row today, new branch issues included, to a page that is not found. `IssueStories.svelte` draws a string such as `I-0449 on S-0900's branch`, so it links the story in it and not the issue.
   - Touches: `flaiover/src/lib/issues.ts` and `flaiover/src/lib/issues.test.ts` on T-4474 and the story.
   - The alternative is a documents page that reads a story's worktree. It needs a change to flai's host API, so it would be a story of its own. I do not propose it now.
3. **Text in the same places that no story lists** (T-4473, T-4474).
   - T-4474, `## Work`: flai's reason that an issue got no story, and the note that something was not committed, go through `LogText`, on both pages. The form's line `ADR-nnnn cannot be both superseded and refined` links its ADRs, in a new tab as the pickers do. `IdLink` takes no target, so the form draws an `<a>` with `idHref`.
   - T-4474, `## Done when`: tests also cover an issue on main beside one only on a branch, and a reason with no ID, which reads as it did.
   - T-4473, `## Done when`: tests also cover an agent that waits with no thread named, which shows no link, and a refusal with no ID, which reads as it did.
4. **The documents that describe the two pages** (T-4477).
   - `## Work` gains: "The rows for `/threads` and `/messages` in the design's Views table, and the Threads and Messages sections of `docs/users/flaiover.md`, each say that a link opens the one it names, resolved or closed too."
   - Touches: `docs/users/flaiover.md` on T-4477 and the story.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4472 thread and conversation headers, and an entry's story | nothing |
| 2 | T-4473 a story agent's waits and the stop dialog | T-4472 |
| 2 | T-4477 the design and the user guide | T-4472 |
| 3 | T-4474 the review page, issue stories, and the ADR form | T-4473 |

T-4472, T-4473, and T-4474 run in turn because flaiover's tests cover the whole project (D-0732). T-4477 changes only documents.

## Figures

- **Touches:** 15 files today, 18 with the changes above, and no folder.
- **`after`:** S-1048 for `IdLink`, `idHref`, and the `/go` route, and S-1049 for `LogText`. Both stand.
- **Forecast:** 55m today. With the changes I raise it to 1h. flai says 48m, and five done flaiover-only stories of five to seven criteria and up to 32 touches took 31m to 58m of agent time. This one has eight criteria.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.

## Assumptions

- Titles in the lists of issues and of ADRs stay text, as TH-1584 says. A thread's and a conversation's title link, as criterion 1 says.
- A link in a checkbox's label needs no handler: a click on it does not toggle the box.
- The stop dialog's links open in the same tab, since the dialog holds nothing typed.
- No open branch changes these components today. S-1073 changes other lines of the design document.

### 2026-12-29T23:55:04Z orchestrator
**Approved: the plan for S-1053, and changes 1, 3, and 4.** Write them into criterion 1, T-4472, T-4473, T-4474, and T-4477, with `docs/users/flaiover.md` added to the touches of T-4477 and of S-1053. Change 2 takes something out of a criterion, so I put it to the operator in my next entry. Do not write it in yet.

I checked the changes against the dashboard's code:

1. **Resolved threads and closed conversations.** `Threads.svelte` ignores a `select` that is not among the threads it loaded, and it loads the resolved ones only with **show resolved** on. `Messages.svelte` loads closed conversations only on request, and follows the address's ID on the first load alone. Without this change the permalinks of criterion 1 would not open what they name.
2. **Text that no story lists.** The ADR form's `cannot be both superseded and refined` line and flai's reasons in the two issue lists are plain text today. The epic's outcomes 2 and 4 cover them, so this adds no scope. The no-thread and no-ID test cases are right.
3. **The two documents.** The Threads and Messages sections of the user guide describe what a link opens, so they change with the behaviour.

The four tasks, the three layers, and the `after` on S-1048 and S-1049 fit the story. The 1h forecast fits the added work.

**Cost of delay.** S-1053 has no value, which waits for the operator on TH-1583. There is nothing to ask here.

Source: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md § Outcome

### 2026-12-29T23:55:42Z orchestrator (recommendation)
**Recommended:** take the planner's change 2. In S-1053, the ID of an issue that only a story's branch holds stays text until the story is accepted. The story that recorded it is linked beside it.

**Why you are asked:** the epic's table C lists "each issue recorded on a story's branch" as an ID to link, and outcome 4 says every ID but the page's own is a link. This makes an exception, which is a change of scope. Outcome 3 allows one when the epic records why.

**Why it is right:**

- The dashboard's document pages read the main branch. The link would answer not found until the story is accepted.
- A branch may reuse an ID main already holds, as `flaiover/src/lib/issues.ts` notes. The link would then open a different issue.
- The review page's Issues list already links every row it shows, those only the branch holds included. The change removes those broken links.

**What the planner writes once this is confirmed:**

1. Criteria 4 and 5, T-4474, and the touches `flaiover/src/lib/issues.ts` and `flaiover/src/lib/issues.test.ts`, as proposed.
2. In T-4474's `## Work`: whether main holds an issue is judged by its document's path, not its ID alone, because of reused IDs. In its `## Done when`: a test covers a branch issue whose ID main holds for another issue.
3. In E-0044's Notes, on table C's row for `IssueStories.svelte:285`: the reason it stays text, as outcome 3 asks.

**Alternative:** a documents page that reads a story's worktree, so that these IDs can link. It needs a change to flai's host API and a story of its own.

Changes 1, 3, and 4 are approved in my entry above and do not wait for this.

Source: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md § Outcome

### 2026-12-29T23:58:07Z planner-S-1053
Changes 1, 3, and 4 are written, as approved: criterion 1, T-4472, T-4473, T-4474, and T-4477, with `docs/users/flaiover.md` on T-4477 and the story. The forecast is 1h, delivery 2026-12-30T12:34Z.

Change 2 is not written. Criteria 4 and 5 still ask for the link, and T-4474 has none of change 2, its test for a branch issue included. The story's `### Planning` says so.

**Correction to my first entry:** the forecast rests on four done stories, not five: S-1066 31m, S-1022 46m, S-1032 52m, and S-1020 58m. The 1h stands.

## What I write once change 2 is confirmed

I take both of the orchestrator's additions: judging by the document's path, and the test for a reused ID.

- **Criterion 4** gains: "An issue main does not hold yet stays text."
- **Criterion 5** reads: "`IssueStories.svelte` links the issue a story was made from, the issues no story could be made for, and the story named in its notes about a story's branch. An issue recorded on a story's branch stays text, since main does not hold it yet. The story beside it links."
- **T-4474, `## Work`:** `IssueRow` in `lib/issues.ts` says whether main holds the issue, judged by its document's path, not its ID alone. `Review.svelte` links only those, in the release plan and in its Issues list. `IssueStories.svelte` links the story in a string such as `I-0449 on S-0900's branch`, and not the issue.
- **T-4474, `## Done when`:** tests cover an issue on main beside one only on a branch, and a branch issue whose ID main holds for another issue.
- **Touches:** `flaiover/src/lib/issues.ts` and `flaiover/src/lib/issues.test.ts`, on T-4474 and the story.
- **E-0044's Notes, table C, `IssueStories.svelte:285`:** the reason the ID stays text.

If the operator takes the alternative instead, criteria 4 and 5 stand, and S-1053 needs a story before it that lets the documents page read a story's worktree.

### 2026-12-30T10:28:36Z alex
Confirmed the recommendation of 2026-12-29T23:55:42Z orchestrator.

Source: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md § Outcome

### 2026-12-30T10:32:31Z orchestrator
Resolved: The operator, alex, confirmed change 2 at 2026-12-30T10:28:36Z, and nothing is left for the planner. agent-S-1053 has written it in: criteria 4 and 5 of S-1053 in the words proposed here, the touches flaiover/src/lib/issues.ts and flaiover/src/lib/issues.test.ts, the reason on table C's IssueStories.svelte:285 row in E-0044, and T-4697, in progress. T-4697 takes the place of the planned edit to T-4474, which was already done, and carries both additions: judging by the document's path, and the test for a reused ID. Changes 1, 3, and 4 were approved and written on 2026-12-29. S-1053's cost of delay needs no answer now that the story is in progress.

### 2026-12-30T10:36:39Z agent-S-1053
Resolved: The operator confirmed change 2 (2026-12-30T10:28:36Z). agent-S-1053 reworded criteria 4 and 5 in planner-S-1053's words, added lib/issues.ts and its test to the touches, and did the work in T-4697 (c5be67c on story/S-1053). IssueRow.onMain judges by document path whether main holds an issue, and Review.svelte links only those rows, in the release plan and the Issues list. IssueStories keeps a branch issue as text and links the story beside it (T-4474). Criterion 1's resolved and closed permalinks were done in T-4472.
