---
id: S-1051
type: story
nature: improvement
title: Rendered markdown and a document's front matter link every artifact ID they name, outside links and code
status: done
parent: E-0044
owner: alex
created: 2026-12-23T05:52:41Z
updated: 2026-12-30T09:18:21Z
transitions:
  - to: ready
    at: 2026-12-30T06:08:37Z
    by: alex
  - to: in-progress
    at: 2026-12-30T08:43:44Z
    by: agent-S-1051
  - to: review
    at: 2026-12-30T09:14:00Z
    by: agent-S-1051
  - to: validate
    at: 2026-12-30T09:17:07Z
    by: flai
  - to: done
    at: 2026-12-30T09:18:21Z
    by: orchestrator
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
  source: log
  seconds: 1831
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 2
      work: 44
  subagents:
    - type: general-purpose
      runs: 2
      calls: 25
      cost: 0.6097
      last: 2026-12-30T08:55:11Z
    - type: verifier
      runs: 2
      calls: 10
      cost: 0.5027
      last: 2026-12-30T09:13:20Z
  models:
    - model: claude-opus-5-5
      input: 158
      output: 41317
      cache_read: 13264108
      cache_write: 424147
      cost: 6.5318
    - model: claude-sonnet-5-6
      input: 26
      output: 11233
      cache_read: 494819
      cache_write: 136320
      cost: 0.5027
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
      seconds: 305
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 21
          output: 138
          cache_read: 715877
          cache_write: 84924
          cost: 0.3012
        - model: claude-opus-5-6
          input: 37
          output: 258
          cache_read: 1408940
          cache_write: 273929
          cost: 2.1175
        - model: claude-sonnet-5-6
          input: 8
          output: 57
          cache_read: 120376
          cache_write: 64029
          cost: 0.0974
forecast:
  duration: 40m
  delivery: 2026-12-30T10:11:00Z
  basis: "Its own forecast of 40m; 5th in the pull order with an in-progress limit of 4, behind S-1014, S-1049, S-1086, S-1089, S-1090, S-0241 and S-1050."
  by: flai
  at: 2026-12-30T08:09:40Z
finalized:
  by: alex
  at: 2026-12-30T06:07:39Z
evidence:
  - criterion: "A core rule in `lib/markdown.ts` turns each bare ID in text into a link through S-1048's module. It links no ID inside an existing link or a fenced code block, and no ID inside a log path that `log_links` links. A code span that holds only an ID is linked, as `log_links` links a code span that holds only a log path."
    commit: a623c169d730da054a4366ed894924a8e0898559
    files: [flaiover/src/lib/markdown.ts, flaiover/src/lib/markdown.test.ts]
    test: "markdown.test.ts 'artifact IDs (S-1051)'; flai verify S-1051 passed at a2a720075"
    by: agent-S-1051
    at: 2026-12-30T09:13:56Z
  - criterion: An ID in a heading stays text, since the heading is already a link to its own anchor, and the heading's anchor stays what it was.
    commit: a623c169d730da054a4366ed894924a8e0898559
    files: [flaiover/src/lib/markdown.ts, flaiover/src/lib/markdown.test.ts]
    test: "markdown.test.ts 'leaves an ID in a heading text, with the id the heading had'; flai verify passed at a2a720075"
    by: agent-S-1051
    at: 2026-12-30T09:13:56Z
  - criterion: "`routes/docs/[...path]/+page.svelte` draws each front matter value, and each entry of a list value, with its IDs linked, in place of `String(v)` and `JSON.stringify(v)`. A nested object stays JSON."
    commit: 1d5ab4d02f930c594a51b4af8f7b8be49a860d5a
    files: ["flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts]
    test: "docs.svelte.test.ts 'the front matter's artifact IDs (S-1051)'; flai verify passed at a2a720075"
    by: agent-S-1051
    at: 2026-12-30T09:13:56Z
  - criterion: "Unit tests in `lib/markdown.test.ts` cover an ID in prose, in a list, in a table, in a heading, inside a link, inside a fenced block, alone in a code span, and inside a log path. The docs page test finds a linked `supersedes` value."
    commit: 1d5ab4d02f930c594a51b4af8f7b8be49a860d5a
    files: [flaiover/src/lib/markdown.test.ts, flaiover/src/routes/docs/docs.svelte.test.ts]
    test: "vitest in flai verify S-1051 at a2a720075: markdown.test.ts eight cases, docs page linked supersedes"
    by: agent-S-1051
    at: 2026-12-30T09:13:56Z
  - criterion: "`design/system/flaiover-dashboard.md` gains one paragraph, `Markdown`, under `### Links to artifact IDs`. `design/tech/markdown.md` names the rule beside `log_links`."
    commit: a2a720075f6fb486e04c0c35611f2a7147af93bf
    files: [design/system/flaiover-dashboard.md, design/tech/markdown.md]
    test: markdown and design-routes tiers in flai verify S-1051 at a2a720075
    by: agent-S-1051
    at: 2026-12-30T09:13:56Z
---
# S-1051 Rendered markdown and a document's front matter link every artifact ID they name, outside links and code

## Goal

Every markdown flaiover renders links the artifact IDs its prose names: thread entries, conversation entries, documents and ADR, issue, and digest bodies, item bodies and narratives, the assistant's chat, and the editor previews. One markdown-it core rule in `lib/markdown.ts`, beside `log_links`, covers all of them. A document's front matter values, such as an ADR's `supersedes` or a digest entry's `sources`, link their IDs too.

This is the markdown row of table A, and the front matter row of table C, of E-0044's inventory.

## Acceptance criteria

- [x] A core rule in `lib/markdown.ts` turns each bare ID in text into a link through S-1048's module. It links no ID inside an existing link or a fenced code block, and no ID inside a log path that `log_links` links. A code span that holds only an ID is linked, as `log_links` links a code span that holds only a log path.
- [x] An ID in a heading stays text, since the heading is already a link to its own anchor, and the heading's anchor stays what it was.
- [x] `routes/docs/[...path]/+page.svelte` draws each front matter value, and each entry of a list value, with its IDs linked, in place of `String(v)` and `JSON.stringify(v)`. A nested object stays JSON.
- [x] Unit tests in `lib/markdown.test.ts` cover an ID in prose, in a list, in a table, in a heading, inside a link, inside a fenced block, alone in a code span, and inside a log path. The docs page test finds a linked `supersedes` value.
- [x] `design/system/flaiover-dashboard.md` gains one paragraph, `Markdown`, under `### Links to artifact IDs`. `design/tech/markdown.md` names the rule beside `log_links`.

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
- 2026-12-30T09:17:07Z: moved to validate: approved by orchestrator at 2026-12-30T09:15:42Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: a2a720075f6fb486e04c0c35611f2a7147af93bf
- Lane: S-1051-20261230T091708Z
- Enqueued verified: a2a720075f6fb486e04c0c35611f2a7147af93bf
- At: 2026-12-30T09:18:21Z

Verdict: pass. All five criteria are met at a2a720075f6fb486e04c0c35611f2a7147af93bf, and no convention breach blocks acceptance.

- 1: flaiover/src/lib/markdown.ts, flaiover/src/lib/markdown.test.ts
- 2: flaiover/src/lib/markdown.ts, flaiover/src/lib/markdown.test.ts
- 3: flaiover/src/routes/docs/[...path]/+page.svelte, flaiover/src/routes/docs/docs.svelte.test.ts
- 4: flaiover/src/lib/markdown.test.ts, flaiover/src/routes/docs/docs.svelte.test.ts
- 5: design/system/flaiover-dashboard.md, design/tech/markdown.md
