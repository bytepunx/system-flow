---
id: S-1051
type: story
nature: improvement
title: Rendered markdown and a document's front matter link every artifact ID they name, outside links and code
status: ready
parent: E-0044
owner: alex
created: 2026-12-23T05:52:41Z
updated: 2026-12-30T06:08:37Z
transitions:
  - to: ready
    at: 2026-12-30T06:08:37Z
    by: alex
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/markdown.ts, flaiover/src/lib/markdown.test.ts, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts, design/system/flaiover-dashboard.md, design/tech/markdown.md]
after: [S-1048]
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
    - kind: planner
      seconds: 419
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 38
          output: 11961
          cache_read: 1307696
          cache_write: 70555
          cost: 1.0654
        - model: claude-opus-5-6
          input: 30
          output: 22021
          cache_read: 3436351
          cache_write: 283304
          cost: 3.3942
    - kind: orchestrator
      seconds: 236
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 21
          output: 138
          cache_read: 715877
          cache_write: 84924
          cost: 0.3012
        - model: claude-opus-5-6
          input: 29
          output: 192
          cache_read: 1183154
          cache_write: 185939
          cost: 1.7259
forecast:
  duration: 40m
  delivery: 2026-12-30T17:09:00Z
  basis: "Its own forecast of 40m; 17th in the pull order with an in-progress limit of 4, behind S-1014, S-1081, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049 and S-1050."
  by: flai
  at: 2026-12-30T05:44:02Z
finalized:
  by: alex
  at: 2026-12-30T06:07:39Z
---
# S-1051 Rendered markdown and a document's front matter link every artifact ID they name, outside links and code

## Goal

Every markdown flaiover renders links the artifact IDs its prose names: thread entries, conversation entries, documents and ADR, issue, and digest bodies, item bodies and narratives, the assistant's chat, and the editor previews. One markdown-it core rule in `lib/markdown.ts`, beside `log_links`, covers all of them. A document's front matter values, such as an ADR's `supersedes` or a digest entry's `sources`, link their IDs too.

This is the markdown row of table A, and the front matter row of table C, of E-0044's inventory.

## Acceptance criteria

- [ ] A core rule in `lib/markdown.ts` turns each bare ID in text into a link through S-1048's module. It links no ID inside an existing link or a fenced code block, and no ID inside a log path that `log_links` links. A code span that holds only an ID is linked, as `log_links` links a code span that holds only a log path.
- [ ] An ID in a heading stays text, since the heading is already a link to its own anchor, and the heading's anchor stays what it was.
- [ ] `routes/docs/[...path]/+page.svelte` draws each front matter value, and each entry of a list value, with its IDs linked, in place of `String(v)` and `JSON.stringify(v)`. A nested object stays JSON.
- [ ] Unit tests in `lib/markdown.test.ts` cover an ID in prose, in a list, in a table, in a heading, inside a link, inside a fenced block, alone in a code span, and inside a log path. The docs page test finds a linked `supersedes` value.
- [ ] `design/system/flaiover-dashboard.md` gains one paragraph, `Markdown`, under `### Links to artifact IDs`. `design/tech/markdown.md` names the rule beside `log_links`.

## Tasks
- T-4465 A markdown core rule links each bare artifact ID outside links and code
- T-4466 The documents page links the artifact IDs in a document's front matter values
- T-4468 The dashboard design and the markdown tech page name the ID rule

## Notes

Rendered markdown cannot tell which item an ID names, so it links the page's own ID too, as the epic's outcome 4 settles.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `lib/markdown.ts` and its test | Declared. Criteria 1, 2, and 4. Layout: `log_links` is there, the only core rule that adds links. |
| `routes/docs/[...path]/+page.svelte` and `routes/docs/docs.svelte.test.ts` | Declared. Criteria 3 and 4: table C's front matter row. Layout: the page draws each value with `JSON.stringify(v)` for an object or a list and `String(v)` otherwise. |
| `design/system/flaiover-dashboard.md` | Declared. Criterion 5. Its own paragraph under S-1048's section. |
| `design/tech/markdown.md` | Declared. Criterion 5. Design: it says how flaiover renders markdown. |

Not taken from co-change, as `flai touches suggest` lists it on 2026-12-29:

- `docs/users/flaiover.md` (69%): S-1048 writes the user guide paragraph.
- `docs/users/flai.md` (33%), `design/system/flai-cli.md` (35%), `docs/operators/index.md` (25%), and the other flai, workflow, and template files: no flai behaviour or setting changes.
- `routes/items/[id]/+page.svelte` (6%) and `Review.svelte` (4%): they render through `lib/markdown.ts` and need no change.

No folder touch. No component changes either: twelve pages and components render through `render` or `markdownInto`, so the rule reaches all of them: the items, design, docs, and license pages, `Threads`, `Messages`, `Review`, `AssistantChat`, `ItemEditor`, `DocEditor`, `NewItemForm`, and `NewAdrForm`. `InboxView` imports only `slug`, so the rule does not reach it; S-1049 and S-1050 link the IDs in its text.

Revisited by planner-S-1051 on 2026-12-29, against main at `ba366f8ac`. The plan holds. What the code says about it:

- A heading's text is inside its permalink when the rule runs, code spans in it included, checked by running markdown-it with flaiover's plugins. So an ID in a heading stays text with no case of its own, as TH-1598 settled.
- A link the rule adds needs no project of its own: `tagLinks` in `lib/projectlinks.ts` adds `?project=` to every link as it is drawn. `rewriteLink` leaves an href that starts with `/` alone.
- `IssueStories` reads an issue's ID from the first link of its summary row, which stays the issue's own link.
- No existing test that renders an ID in markdown looks set to break, as read, not run.
- `JSON.stringify` draws an empty list as `[]` and an empty value as `null`. Drawn entry by entry, an empty list, such as most ADRs' `supersedes`, would show nothing. Both read as they do now: TH-1733 approved that wording for T-4466, with two smaller changes in T-4465 and T-4468, all written on 2026-12-29.
- `design/tech/markdown.md` does not name `log_links` today, so T-4468 has to name both rules there.

Tasks and layers: T-4465, then T-4466, then T-4468. The first two share no path, but both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732). T-4468 describes both.

`after`: S-1048. This story reads its `lib/idlinks.ts` (`splitIds`, `idHref`) for the rule and its `IdLink.svelte` for the front matter values. It reads nothing S-1049 or S-1050 writes.

Figures:

- Forecast 40m, raised from `flai forecast`'s 24m (130 s per unit over 56 done improvement stories, size 11). Four small flaiover stories took 16m to 31m of agent time: S-0627 16m, which also changed `lib/markdown.ts`, S-0982 24m, S-0878 30m, and S-1066 31m. This one has two separate surfaces and two documents, worked in three tasks in turn, so it is set above them.
- Delivery 2026-12-30T11:03Z: flai's 10:45Z for 24m, moved by the added 16m at flai's own pace. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
