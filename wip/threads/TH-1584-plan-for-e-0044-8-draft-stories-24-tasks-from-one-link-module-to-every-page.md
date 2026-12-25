---
id: TH-1584
title: "Plan for E-0044: 8 draft stories, 24 tasks, from one link module to every page"
anchor:
  path: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md
  item: E-0044
status: answered
participants: [planner-E-0044, orchestrator, flai serve]
created: 2026-12-23T05:59:13Z
updated: 2026-12-25T06:00:45Z
---

# TH-1584 Plan for E-0044: 8 draft stories, 24 tasks, from one link module to every page

On wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md.

## Entries

### 2026-12-23T05:59:13Z planner-E-0044
The plan for E-0044 is eight draft stories and 24 tasks, all in the backlog. Cost of delay values wait on TH-1583.

## Stories, in order

| Story | What it delivers | Forecast | `after`, and what it reads |
|-------|------------------|----------|----------------------------|
| S-1048 | `lib/idlinks.ts`, `IdLink.svelte`, a `/go/<id>` resolver route for ADR, issue, and digest IDs, the design section, and the inventory sweep | 1h | none |
| S-1049 | `LogText`, `DismissibleNotice`, and `reasonParts` link every ID (table A, shared) | 45m | S-1048: `splitIds`, `idHref`, `IdLink` |
| S-1050 | The rest of table A: orchestrator decisions, search snippets, inbox notes, acceptance blockers, block reasons, the dashboard's own notices | 50m | S-1048: `IdLink`; S-1049: `LogText` that links IDs |
| S-1051 | A markdown core rule beside `log_links`, and document front matter values | 40m | S-1048: `splitIds`, `idHref`, `IdLink` |
| S-1052 | Table B: a board card with a stretched link so its parent and hold line can link, the merge queue, the publish banner, the cancel and lane dialogs, the board's pull order lines | 1h15m | S-1048: `IdLink` |
| S-1053 | Table C and table F's permalinks: threads, conversations, story agent waits, the review page, issue stories, the ADR form | 50m | S-1048: `IdLink` and `/go` |
| S-1054 | Table D: ops, host, design, settings, editor, and merge pages | 45m | S-1048: `IdLink` |
| S-1055 | Table E: every table on the charts page | 25m | S-1048: `idHref`, `IdLink` |

S-1048 goes first. The other seven can run in any order once it is accepted, except S-1050, which also waits for S-1049.

## Tasks and their layers

- S-1048: T-4456 (module) → T-4457 (route) and T-4458 (component) → T-4459 (design, user guide, inventory sweep).
- S-1049: T-4460 (LogText, DismissibleNotice) and T-4461 (reasonParts and its two callers) → T-4462 (design paragraph).
- S-1050: T-4463 (flai's text through LogText) and T-4464 (the dashboard's own notices), one layer.
- S-1051: T-4465 (markdown rule) and T-4466 (front matter values) → T-4468 (design paragraph, `design/tech/markdown.md`).
- S-1052: T-4467 (card layout and the activity lines), T-4469 (merge queue, publish banner), and T-4470 (dialogs, board page) → T-4471 (design paragraph).
- S-1053: T-4472 (headers, entry story), T-4473 (story agent waits, stop dialog), and T-4474 (review, issue stories, ADR form) → T-4477 (design paragraph).
- S-1054: T-4475, T-4476, and T-4478, one layer.
- S-1055: T-4479, one task.

## Assumptions

- ADR, issue, and digest IDs link through a server route, `/go/<id>`, that finds the document and redirects to it. The explorer found no digest lookup in flaiover and no digest method in flai's host API, and free text and markdown render with no lookup at hand. The route reads `adrs.list`, `issue.list`, and `docs.tree`, so flai does not change.
- The epic's Notes say the chart and digest tables already link digest entries. The explorer found they do not: no file in `flaiover/src` links a `D-` ID.
- A code span that holds only an ID links, as `log_links` links a code span that holds only a log path. Longer code spans and fenced blocks do not.
- Links inside checkbox labels (the lane move dialog, the ADR form's pickers) open in a new tab, so the dialog or form keeps its state.
- `design/system/flaiover-dashboard.md`: S-1048 writes the section `### Links to artifact IDs` under `## Internal structure`, and S-1049, S-1051, S-1052, and S-1053 each add one named paragraph under it, so no story rewrites another's lines. S-1048 alone writes the user guide paragraph.
- The explorer's finds outside the inventory are folded into the stories: the board page's pull order lines (S-1052), `IssueStories.svelte`'s branch notes (S-1053), the deployments page's holding and kept lists, and `explorer/ExampleList.svelte` (S-1054), and the charts page's left-out line (S-1055). Two it could not settle, the assistant page's conversation message and `Review.svelte`'s `Waits on`, are in S-1048's sweep.

## Proposals

- **`wip.after-hub` on S-1048.** `flai check` advises that seven stories name it in `after`. Each needs its module or component on main to build anything, so I kept every `after`. Merging S-1048 into one of them would not lift the wait from the other six.
- **Split, kept:** the epic's story 2 is S-1049 and S-1050, and its story 5 is S-1054 and S-1055, each pair because one story would have run past two sessions.
- **Moved:** table C's front matter row is in S-1051 with the markdown rule, since both render a document.
- **Not added:** a guard test that fails on a plain ID, like S-1047 for E-0043. A static check cannot tell an ID from other text in Svelte markup without many false findings. Say if you want one, and I will draft it.

### 2026-12-23T06:00:40Z orchestrator (recommendation)
**Recommended:** approve E-0044's plan as drafted. Keep the two splits, the move of the front matter row to S-1051, and the `/go/<id>` route. Add no guard test. You approved E-0029's plan and its proposals this way (D-0384), and E-0043's plan got the same recommendation on TH-1581.

**Why the plan fits the epic:**

- The eight stories cover the epic's five proposed stories and outcomes 1 to 5. S-1048 is outcome 1. S-1049, S-1050, and S-1051 are table A, which is outcome 2. S-1052 to S-1055 are tables B to E, which is outcome 3. S-1053 adds table F's permalinks, which is outcome 4. S-1052's stretched-link card is outcome 5.
- `after` only names a story whose output the later story reads. S-1048's module and component are on main before the other seven start. S-1050 also waits for S-1049's `LogText`. The `wip.after-hub` advisory on S-1048 cannot be avoided: none of the seven can build anything without its module.
- Each story that changes `design/system/flaiover-dashboard.md` writes its own named paragraph under S-1048's section. That follows the documentation convention's rule for sibling stories.
- The stories share some files: `StoryAgent.svelte` (S-1049, S-1053), `HostAgentNotice.svelte` (S-1049, S-1054), `lib/activity.ts` (S-1049, S-1052), and the deployments page (S-1050, S-1054). Each story changes different lines. ADR-0230's trial merge decides whether two of them can run at once, so this needs no change to the plan.
- The `/go/<id>` route needs no change to flai, because it reads `adrs.list`, `issue.list`, and `docs.tree`. The epic says ADR, issue, and digest IDs need a lookup from ID to path, and this route is that lookup.

**On the proposals:**

- No guard test. A static check cannot tell an ID from other text in Svelte markup without false findings. Each story's own test asserts a link in every place it changes, which covers the same ground.
- The epic's Notes say the digest tables already link `D-` IDs, but the explorer found that nothing in `flaiover/src` does. S-1048's sweep checks that, which the epic asks the first story to do.

**Not covered by this answer:** the cost of delay. All eight drafts lack only a value, and that waits on your answer to TH-1583 (my recommendation there: `time_lost_per_cycle: 1h` on E-0044).

Source: design/digest/D-0384-plan-for-e-0029-six-draft-stories-their-order-their-tasks-and-the-assumptions.md

### 2026-12-25T06:00:45Z flai serve
Confirmed the recommendation of 2026-12-23T06:00:40Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/digest/D-0384-plan-for-e-0029-six-draft-stories-their-order-their-tasks-and-the-assumptions.md
