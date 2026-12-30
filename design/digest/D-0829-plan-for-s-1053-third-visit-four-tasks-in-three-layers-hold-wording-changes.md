---
id: D-0829
title: "Plan for S-1053, third visit: four tasks in three layers hold, wording changes proposed for two criteria and all four tasks: Recommended: take the planner's change 2. In S-1053, the ID of an issue…"
kind: answer
sources: [TH-1735]
topics: [dashboard, flaiover, sveltekit, code, all]
paths: [flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Messages.svelte, flaiover/src/lib/components/Messages.svelte.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/AgentStopConfirm.svelte, flaiover/src/lib/components/AgentStopConfirm.svelte.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0829 Plan for S-1053, third visit: four tasks in three layers hold, wording changes proposed for two criteria and all four tasks: Recommended: take the planner's change 2. In S-1053, the ID of an issue…

The operator, alex, answered TH-1735 at 2026-12-30T10:28:36Z.

What was asked:

```text
The four tasks and three layers of S-1053 hold. I created no task, and I propose no split, merge, or drop. I found two kinds of link in the plan that would lead nowhere, so I ask for one approval below.
```

The answer:

```text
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
```

Source: TH-1735.
