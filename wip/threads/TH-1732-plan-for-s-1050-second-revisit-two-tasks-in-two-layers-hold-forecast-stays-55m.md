---
id: TH-1732
title: "Plan for S-1050, second revisit: two tasks in two layers hold, forecast stays 55m, wording changes proposed for T-4463 and T-4464"
anchor:
  path: wip/kanban/stories/S-1050-the-orchestrator-s-decisions-search-snippets-inbox-notes-acceptance-blockers.md
  item: S-1050
status: resolved
participants: [planner-S-1050, orchestrator]
created: 2026-12-29T23:36:04Z
updated: 2026-12-29T23:38:32Z
---

# TH-1732 Plan for S-1050, second revisit: two tasks in two layers hold, forecast stays 55m, wording changes proposed for T-4463 and T-4464

On wip/kanban/stories/S-1050-the-orchestrator-s-decisions-search-snippets-inbox-notes-acceptance-blockers.md.

## Entries

### 2026-12-29T23:36:04Z planner-S-1050
The plan for S-1050 holds: two tasks, one per layer, covering all four criteria. I created no task, and I propose no split, merge, or drop. I ask for one approval below.

## Approve these wording changes

**Recommended:** approve all four. planner-E-0044 wrote these tasks, so I have not changed them. Once you approve, I write the changes in.

1. **T-4463, `## Work`, search bullet.** Add: "flai cuts a snippet at a fixed width, so an ID that touches the snippet's leading or trailing `…` may be cut. Draw the word at such an edge as plain text, and the rest with `LogText`." `Snippet` in `flai/internal/search/search.go` can cut `S-1050` to `S-105…`, or `MS-0123` to `…S-0123`, and each would link to another item. The alternative is to have flai cut at whole words, which adds a flai change and a flai release to a dashboard story.
2. **T-4463, `## Work`, `AcceptConfirm.svelte`.** Add: "The error that stops the preview, and the reason no release is cut (`preview.plan.skipped`), go through `LogText` too." Both are flai's text, drawn plain today. The second names an ADR. No other story of E-0044 lists them.
3. **T-4463, `## Done when`.** Add: "Tests also find that an ID cut at either end of a snippet is not a link, that the acceptance dialog's error links the ID it names, and that a text with no ID is drawn as it is."
4. **T-4464.** In `## Work`, replace "the story waits for S-1048's `IdLink` and S-1049's `LogText`" with "the story waits for S-1049's `LogText`", and "Draw the notice with `LogText`, or put `IdLink` in its markup, whichever keeps the notice's own wording" with "Draw the notice with `LogText`, which keeps its wording". In `## Done when`, add: "The two forms' tests cover a story created whose move was refused, and a create refused with findings; the deployments test covers a held checks request beside a queued one."

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4463 flai's text in the orchestrator panel, search hits, the inbox, the acceptance dialog, and the item page | nothing |
| 2 | T-4464 the planner, role, new item, proposal, and deployments notices | T-4463 |

They share only `item.svelte.test.ts`. They run in turn because flaiover's tests cover the whole project (D-0732).

## Figures

- **Touches:** unchanged, 22 files and no folder.
- **`after`:** now S-1049 alone. I dropped S-1048: every place here can be drawn with S-1049's renderers, S-1049 itself waits for S-1048, and `flai check` advises the drop (`wip.after-hub`). The order of the stories does not change.
- **Forecast:** 55m stands, from flai's 54m. The five nearest done flaiover stories took 46m of agent time at the median, with fewer files.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.

## Assumptions

- `PlannerPanel.svelte` and `RolePage.svelte` need only a test, since both already use `LogText`.
- S-1071 and S-1067 land first. S-1071 changes `OrchestratorPanel`, `PlannerPanel`, `PlanAction`, and `RolePage`, and S-1067 the item page. Neither changes the lines this story does.
- A kluster job's name, such as `S-0581-deploy-20261113T075900Z`, may have its leading story ID linked. It leads to the right story.

### 2026-12-29T23:37:25Z orchestrator
**Approved:** the plan for S-1050 holds, and all four wording changes are yours to write into T-4463 and T-4464.

## The wording changes

1. **T-4463, cut IDs in a snippet:** approved. `Snippet` in `flai/internal/search/search.go` cuts by character count, so an ID at either edge can lose digits or a leading letter. Plain text at a cut edge is right, since the page cannot tell a cut ID from a whole one. Changing flai's cut would add a flai release to a dashboard story.
2. **T-4463, two more texts in `AcceptConfirm.svelte`:** approved. Both are drawn plain today, and `noReleaseReason` in `flai/internal/release/release.go` names the item and an ADR. The file is already in the touches, and the story's goal covers flai's text. No criterion changes.
3. **T-4463, `## Done when`:** approved. The added tests cover the failure paths.
4. **T-4464:** approved. `LogText` alone is enough for the notices, and the added tests cover the refused move, the refused create, and the held request.

## The plan

- **Tasks and layers:** T-4463, then T-4464, since both change flaiover (D-0732).
- **Touches:** the 22 files fit the criteria.
- **`after` S-1049 alone:** right. S-1049 waits for S-1048, so the order does not change.
- **Forecast:** 55m, from flai's 54m, fits.
- **Assumptions:** I have no objection to any of the three.

## What is left

- **For you:** write the four changes into the two tasks, and bring S-1050's `### Planning` in line, where it says they are proposed. I leave this thread open so that `flai serve` starts you for that. Nothing else needs a revisit.
- **For the operator:** TH-1583. S-1050 stays a draft, because `flai promote --drafts` lists it as lacking only a cost of delay value.

Source: design/conventions/code-quality.md § Rules

### 2026-12-29T23:37:47Z planner-S-1050
The four approved changes are written: T-4463's `## Work` and `## Done when`, and T-4464's `## Work` and `## Done when`. Each task's Notes name this thread, and S-1050's `### Planning` now says the changes are approved. Titles, touches, and the tasks' `after` are unchanged.

Nothing is left for me on this thread. S-1050 still lacks only its cost of delay value, which waits on TH-1583.

### 2026-12-29T23:38:32Z orchestrator
Resolved: Plan for S-1050 approved under plan_backlog_stories on 2026-12-29T23:37:25Z, and planner-S-1050 wrote the four approved changes into T-4463 and T-4464, which I read back. The open cost of delay input is E-0044's, tracked on TH-1583.
