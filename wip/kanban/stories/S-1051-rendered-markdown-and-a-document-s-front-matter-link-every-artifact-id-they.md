---
id: S-1051
type: story
nature: improvement
title: Rendered markdown and a document's front matter link every artifact ID they name, outside links and code
status: backlog
parent: E-0044
owner: alex
created: 2026-12-23T05:52:41Z
updated: 2026-12-24T06:16:25Z
transitions: []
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
      seconds: 188
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 38
          output: 11961
          cache_read: 1307696
          cache_write: 70555
          cost: 1.0654
    - kind: orchestrator
      seconds: 53
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 21
          output: 138
          cache_read: 715877
          cache_write: 84924
          cost: 0.3012
draft: true
forecast:
  duration: 40m
  delivery: 2026-12-25T16:27:00Z
  basis: "Its own forecast of 40m; 34th in the pull order with an in-progress limit of 2, behind S-1014, S-1059, S-1058, S-0241, S-1032, S-1033, S-1034, S-1035, S-1036, S-1037, S-1038, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1039, S-1040, S-1041, S-1042, S-1043, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049 and S-1050."
  by: flai
  at: 2026-12-24T06:16:25Z
---
# S-1051 Rendered markdown and a document's front matter link every artifact ID they name, outside links and code

## Goal

Every markdown flaiover renders links the artifact IDs its prose names: thread entries, conversation entries, documents and ADR, issue, and digest bodies, item bodies and narratives, the assistant's chat, and the editor previews. One markdown-it core rule in `lib/markdown.ts`, beside `log_links`, covers all of them. A document's front matter values, such as an ADR's `supersedes` or an issue's story, link their IDs too.

This is the markdown row of table A, and the front matter row of table C, of E-0044's inventory.

## Acceptance criteria

- [ ] A core rule in `lib/markdown.ts` turns each bare ID in text into a link through S-1048's module. It links no ID inside an existing link or a fenced code block, and no ID inside a log path that `log_links` links. A code span that holds only an ID is linked, as `log_links` links a code span that holds only a log path.
- [ ] An ID in a heading links, and the heading's anchor stays what it was.
- [ ] `routes/docs/[...path]/+page.svelte` draws each front matter value, and each entry of a list value, with its IDs linked, in place of `String(v)`.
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
| `design/tech/markdown.md` | Declared. Criterion 5. Design: it lists the markdown-it rules flaiover adds. |

Revisited by planner-S-1051 on 2026-12-23. `flai touches suggest` adds nothing this story's work changes:

- Not taken from co-change: `docs/users/flaiover.md` (70%), since S-1048 writes the user guide paragraph; `docs/users/flai.md` (34%), `design/system/flai-cli.md` (35%), and `docs/operators/index.md` (24%), since no flai behaviour or setting changes.
- No component changes. The thirteen callers of `lib/markdown.ts` render through `render` or `markdownInto`, so the rule reaches all of them: the items, design, docs, and license pages, `Threads`, `Messages`, `InboxView`, `Review`, `AssistantChat`, `ItemEditor`, `DocEditor`, `NewItemForm`, and `NewAdrForm`.
- No folder touch.

Found on the revisit, asked on the plan thread:

- `markdown-it-anchor`'s `headerLink` permalink wraps a heading's whole text in a link to its anchor, and its core rule runs before `log_links`. An ID in a heading is therefore already inside a link. Linking it would nest one link in another, and a rule that skips links leaves it as text. Criterion 2 cannot hold as written without changing the permalink of every heading.
- An issue's front matter holds no story or other ID; only its nested `usage` names models. The front matter values that hold IDs are an ADR's `supersedes` and `superseded_by` and a digest entry's `sources`. T-4466's Done when names "a linked story on an issue".

Tasks and layers: T-4465 and T-4466 together, with no path in common; T-4468 last, describing both.

`after`: S-1048. This story reads its `lib/idlinks.ts` (`splitIds`, `idHref`) for the rule and its `IdLink.svelte` for the front matter values.

Figures:

- Forecast 40m, raised from `flai forecast`'s 24m (130 s per unit over 56 done improvement stories, size 11). A core rule that rewrites tokens, with five kinds of exclusion and the heading permalink, takes longer than its touch count says. Delivery is `flai forecast`'s, 2026-12-26T00:03Z, from the story's place in the pull order (33rd, in-progress limit 2).
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
