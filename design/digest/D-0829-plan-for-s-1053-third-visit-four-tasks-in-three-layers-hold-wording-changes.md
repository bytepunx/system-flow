---
id: D-0829
title: "Plan for S-1053, third visit: four tasks in three layers hold, wording changes proposed for two criteria and all four tasks: Recommended: take the planner's change 2. In S-1053, the ID of an issue…"
kind: answer
sources: [TH-1735, S-1053]
topics: [dashboard, flaiover, sveltekit, code]
paths: [flaiover/src/lib/issues.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/idlinks.ts, design/system/flaiover-dashboard.md]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0829 Plan for S-1053, third visit: four tasks in three layers hold, wording changes proposed for two criteria and all four tasks: Recommended: take the planner's change 2. In S-1053, the ID of an issue…

On the dashboard, the ID of an issue that only a story's branch holds stays text until the story is accepted. The story that recorded it is linked beside it. This is the exception to E-0044's rule that every artifact ID but the page's own is a link.

TH-1735 asked it for S-1053, whose criteria listed such an issue among the IDs to link. The operator, alex, confirmed the orchestrator's recommendation on 2026-12-30:

> take the planner's change 2. In S-1053, the ID of an issue that only a story's branch holds stays text until the story is accepted. The story that recorded it is linked beside it.

The reasons it gave:

> - The dashboard's document pages read the main branch. The link would answer not found until the story is accepted.
> - A branch may reuse an ID main already holds, as `flaiover/src/lib/issues.ts` notes. The link would then open a different issue.

Two rules come with it:

- Whether main holds an issue is judged by its document's path, not by its ID alone, because of reused IDs.
- A test covers a branch issue whose ID main holds for another issue.

The alternative, not taken, is a documents page that reads a story's worktree, so that these IDs can link. It needs a change to flai's host API and a story of its own.

The same thread holds one more finding, which the orchestrator approved. `/threads` and `/messages` load only what is open, so a link to a resolved thread or a closed conversation must make the page load those too, or it does not open what it names. S-1053's criterion 1 says so.

S-1053 built it in T-4697. From its Decisions (`wip/archive/agents/S-1053.md`):

> an issue only a story's branch holds stays text on the review page and the Issues page, flai's wording included. Whether main holds an issue is judged by its document's path, through IssueRow.onMain (T-4697).

So such an ID inside a message of flai's on those pages stays text too. `design/system/flaiover-dashboard.md` § Views states the rule for the review page's rows and its release plan, but not for the Issues page.

Sources: TH-1735; S-1053; `wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md` § Outcome.
