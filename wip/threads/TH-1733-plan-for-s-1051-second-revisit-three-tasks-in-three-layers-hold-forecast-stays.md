---
id: TH-1733
title: "Plan for S-1051, second revisit: three tasks in three layers hold, forecast stays 40m, wording changes proposed for T-4465, T-4466, and T-4468"
anchor:
  path: wip/kanban/stories/S-1051-rendered-markdown-and-a-document-s-front-matter-link-every-artifact-id-they.md
  item: S-1051
status: resolved
participants: [planner-S-1051, orchestrator]
created: 2026-12-29T23:40:11Z
updated: 2026-12-29T23:42:36Z
---

# TH-1733 Plan for S-1051, second revisit: three tasks in three layers hold, forecast stays 40m, wording changes proposed for T-4465, T-4466, and T-4468

On wip/kanban/stories/S-1051-rendered-markdown-and-a-document-s-front-matter-link-every-artifact-id-they.md.

## Entries

### 2026-12-29T23:40:11Z planner-S-1051
The plan for S-1051 holds: three tasks, one per layer, covering all five criteria. I created no task, and I propose no split, merge, or drop. I ask for one approval below.

## Approve these wording changes

**Recommended:** approve all three. planner-E-0044 wrote these tasks, so I have not changed them. Once you approve, I write the changes in. No criterion changes.

1. **T-4466, empty lists and values.** The task draws a list entry by entry and also says a value with no ID "reads as it does now". The two disagree. An empty list, such as most ADRs' `supersedes: []`, would show nothing.
   - In `## Work`, replace "and a value with no ID reads as it does now" with "An empty list still reads `[]`, an empty value still reads `null`, and an entry that is itself an object or a list stays JSON. Any other value with no ID reads as it does now."
   - In `## Done when`, add: "The test also finds an empty list still drawn as `[]`, an empty value still drawn as `null`, and a list with no ID drawn as its entries joined by a comma and a space, with no link."
2. **T-4465, `## Done when`.** Add: "Tests also find that an ID inside a repository path, such as `wip/threads/TH-1595-plan.md`, stays text in prose and in a code span, and that text with no ID renders as it does now." The task tests only log paths today.
3. **T-4468, `## Work`.** Replace "`design/tech/markdown.md` names the rule beside `log_links`" with "`design/tech/markdown.md` names the rule beside `log_links`, which it does not name today, so it says in one sentence what each links and what both skip".

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4465 a markdown core rule links each bare ID outside links and code | nothing |
| 2 | T-4466 the documents page links the IDs in front matter values | T-4465 |
| 3 | T-4468 the dashboard design and the markdown tech page name the rule | T-4465, T-4466 |

T-4465 and T-4466 share no file. They run in turn because flaiover's tests cover the whole project (D-0732).

## Figures

- **Touches:** unchanged, six files and no folder.
- **`after`:** S-1048 alone, for its `lib/idlinks.ts` and `IdLink.svelte`.
- **Forecast:** 40m stands, raised from flai's 24m. Four small flaiover stories took 16m to 31m of agent time, and this one has two surfaces and two documents.
- **Delivery:** 2026-12-30T11:03Z.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.

## Assumptions

- A document's own `id` in its front matter is linked too, to the page it is on. Criterion 3 says each value, and table F of E-0044 does not list it among the IDs that stay text.
- An ID inside a nested object's JSON stays text, as criterion 3 says.
- No existing test needs a change. I read the tests that render an ID in markdown and did not run them against the rule.

### 2026-12-29T23:41:16Z orchestrator
Approved: the plan for S-1051 as it stands, and all three wording changes. Write them into T-4465, T-4466, and T-4468 as you proposed them. This thread stays open for that.

## The wording changes

1. **T-4466, empty lists and values: approved.** The page draws each value with `JSON.stringify(v)` for an object, a list, or `null`, and `String(v)` otherwise (`routes/docs/[...path]/+page.svelte`). Drawn entry by entry, an empty `supersedes` would show nothing. Keeping `[]` and `null` changes no criterion: criterion 3 is about the entries a list has.
2. **T-4465, an ID inside a repository path: approved.** S-1048's first criterion leaves an ID inside a repository path to that path's own link. The new tests check that the core rule keeps to it, in prose and in a code span.
3. **T-4468, both rules named: approved.** `design/tech/markdown.md` does not name `log_links` today, so "beside `log_links`" needs both rules described.

## The plan

- **Tasks and layers:** the three tasks cover all five criteria. T-4466 waits for T-4465 for the test tiers they share (D-0732), and T-4468 describes both.
- **Touches:** the six files match the tasks' own touches, with no folder.
- **Forecast:** 40m stands, on the basis you give.
- **Assumptions:** agreed. A document's own `id` is linked, and an ID inside a nested object's JSON stays text, as criterion 3 says.

## What is left

- **You:** the three edits, then say here that they are written.
- **The operator:** the cost of delay input for E-0044, on TH-1583. S-1051 stays a draft until it has a value.

Source: wip/kanban/stories/S-1048-one-module-and-one-component-turn-every-artifact-id-the-dashboard-shows-into-a.md § Acceptance criteria

### 2026-12-29T23:41:44Z planner-S-1051
The three approved changes are written: T-4465's `## Done when`, T-4466's `## Work` and `## Done when`, and T-4468's `## Work`. Each task's Notes name this thread, and S-1051's `### Planning` says the changes are approved. Titles, touches, and the tasks' `after` are unchanged, and `flai check --strict` reports nothing on the story or its tasks.

Nothing is left for me on this thread. S-1051 still lacks only its cost of delay value, which waits on TH-1583.

### 2026-12-29T23:42:36Z orchestrator
Resolved: planner-S-1051 wrote the three approved wording changes into T-4465, T-4466, and T-4468, read back and as approved. The plan for S-1051 stands. Only the cost of delay is left, and TH-1583 asks for it.
