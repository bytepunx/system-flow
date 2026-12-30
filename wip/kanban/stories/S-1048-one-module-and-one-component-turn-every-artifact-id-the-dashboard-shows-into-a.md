---
id: S-1048
type: story
nature: improvement
title: One module and one component turn every artifact ID the dashboard shows into a link to the item it names
status: ready
parent: E-0044
owner: alex
created: 2026-12-23T05:52:05Z
updated: 2026-12-30T06:07:21Z
transitions:
  - to: ready
    at: 2026-12-30T06:07:21Z
    by: alex
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts, "flaiover/src/routes/go/[id]/+server.ts", "flaiover/src/routes/go/[id]/go.test.ts", flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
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
      seconds: 173
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 34
          output: 9224
          cache_read: 1042328
          cache_write: 57487
          cost: 0.853
        - model: claude-opus-5-6
          input: 10
          output: 2530
          cache_read: 262626
          cache_write: 60273
          cost: 0.5853
    - kind: orchestrator
      seconds: 214
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 17
          output: 137
          cache_read: 508006
          cache_write: 86939
          cost: 0.2236
        - model: claude-opus-5-6
          input: 29
          output: 258
          cache_read: 1231324
          cache_write: 208637
          cost: 1.8213
        - model: claude-sonnet-5-6
          input: 12
          output: 77
          cache_read: 274997
          cache_write: 93244
          cost: 0.1989
forecast:
  duration: 1h
  delivery: 2026-12-30T15:38:00Z
  basis: "Its own forecast of 1h; 14th in the pull order with an in-progress limit of 4, behind S-1014, S-1081, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006 and S-1007."
  by: flai
  at: 2026-12-30T05:44:02Z
finalized:
  by: alex
  at: 2026-12-30T06:07:16Z
---
# S-1048 One module and one component turn every artifact ID the dashboard shows into a link to the item it names

## Goal

The dashboard has one place that knows where an artifact ID leads. A module, `lib/idlinks.ts`, finds IDs in text and turns each into its href. A component, `IdLink.svelte`, draws one ID as a link. Every later story of E-0044 builds on these two and adds no href of its own.

The targets are the epic's "Link targets" table. An epic, story, or task leads to its item page, a thread to `/threads?thread=<id>`, and a conversation to `/messages#<id>`. An ADR, an issue, or a digest entry leads to its document, which needs its path. Today nothing maps a digest ID to a path, and only the ADR page maps an ADR ID. So this story adds one resolver route, `/go/<id>`, that finds the document on the server and redirects to it. Free text and markdown can then link those kinds without a lookup of their own.

## Acceptance criteria

- [ ] `lib/idlinks.ts` finds every ID of the kinds `E-`, `S-`, `T-`, `TH-`, `MS-`, `ADR-`, `I-`, and `D-` with three or more digits, as a whole word, and gives each its href by the epic's table. It leaves an ID inside a log path or a repository path to that path's own link, as `reasonParts` does today. It splits a text into plain runs and ID runs for the renderers to draw.
- [ ] `/go/<id>` redirects an ADR to its document through `adrs.list`, an issue through `issue.list`, and a digest entry through the documents tree, each to `/docs/<path>`. An unknown or malformed ID answers 404 with a message that names it. It keeps the `?project=` the request carries.
- [ ] `IdLink.svelte` draws one ID as a link to its href. It takes an optional label and an optional class, and it has an examples file.
- [ ] The story checks the epic's inventory against `flaiover/src` at its base. It adds each place where an ID is still drawn as plain text and no table lists it to the epic's Notes, under the table it belongs to, or says on a thread on E-0044 why it stays text.
- [ ] `design/system/flaiover-dashboard.md` gains a section, `### Links to artifact IDs` under `## Internal structure`, that states the rule: every ID is drawn through `IdLink` or the module, and only the ID that names the page or dialog it is on stays text. It lists the kinds, their targets, and the `/go` route, and the API table under `## API (S-0011)` gains a row for `/go/[id]`. `docs/users/flaiover.md` says in one paragraph that IDs are links.
- [ ] Unit tests cover each kind's href, an ID at the start and end of a text, an ID inside a path, three-digit fixture IDs, and words that look like IDs but are not, such as `MS-DOS`. Route tests cover each document kind, an unknown ID, and the project parameter.

## Tasks
- T-4456 idlinks.ts finds each artifact ID in a text and gives it its href
- T-4457 /go/<id> redirects an ADR, an issue, or a digest entry to its document
- T-4458 IdLink draws one artifact ID as a link to its href
- T-4459 The dashboard design and user guide state the link rule, and the epic's inventory is checked against the code

## Notes

The epic's proposed story 1. It replaces no page's helper itself: `itemHref` in `routes/charts/[kind]/+page.svelte` and `routes/design/+page.svelte` goes in the stories that change those pages, and `reasonParts` in the free text story.

The explorer found that the epic's inventory is wrong on one point: no chart or digest table links a digest entry today, and flai's host API has no digest list. The resolver reads the documents tree for `design/digest/D-nnnn-*.md`.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `lib/idlinks.ts` and its test (new) | Criteria 1 and 6. Layout: `lib/` holds the dashboard's pure modules, such as `lib/activity.ts` and `lib/logs.ts`. |
| `routes/go/[id]/+server.ts` and `go.test.ts` (new) | Criteria 2 and 6. Layout: no route maps an ID to a document, and `adrs.list`, `issue.list`, and `docs.tree` are read on the server. |
| `IdLink.svelte`, its test, and its examples file (new) | Criterion 3. Design: `design/components/README.md` gives every component an examples file. |
| `design/system/flaiover-dashboard.md` | Criterion 5, declared by the epic. `lib/server/design-routes.test.ts` reads its API table. |
| `docs/users/flaiover.md` | Criterion 5, declared by the epic. |

Not taken from co-change: `docs/users/flai.md` and `design/system/flai-cli.md` (38% each), `docs/operators/index.md` (26%), and the other flai, workflow, and template files `flai touches suggest` lists, since no flai behaviour or setting changes; `lib/server/repo.ts` (5%) and `lib/server/search.ts`, which the route reads and does not change; `routes/board/+page.svelte`, `routes/items/[id]/+page.svelte` (5% each), and `Review.svelte` (3%), which later stories of E-0044 change. No folder touch.

Revisited by planner-S-1048 on 2026-12-29, against main at `ba366f8ac`: main still has no `lib/idlinks.ts`, no `IdLink.svelte`, and no `/go` route. The files the tasks lean on exist: `lib/logs.ts` (`splitLogPaths`), `lib/filelinks.ts` (`parseFileRefs`), `lib/projectlinks.ts` (`projectHref`), `lib/server/search.ts` (`adrs()`), `lib/issues.ts` (`issueDocPath`), `lib/server/design-routes.test.ts`, and the `/docs/[...path]` route. What the code says about the plan:

- `splitLogPaths` cuts out only paths ending in `.log`, so `splitIds` itself must leave an ID inside a repository path, such as `wip/threads/TH-1595-plan.md`.
- `/go/[id]` is a server route with no page, so a click on an ADR, issue, or digest ID loads the page anew instead of moving within the app, and a 404 there shows SvelteKit's plain error page. `?project=` carries the project across.
- `issue.list` gives every issue on main, closed ones too, but not one recorded only on an open story's branch, so `/go/<id>` answers 404 for that one until the story is accepted.

What E-0043 and the review page's stories added since the inventory is in S-1082, S-1083, and S-1084, so the sweep of criterion 4 checks what is left.

Tasks and layers: T-4456, then T-4457, then T-4458, then T-4459, one per layer. T-4457 and T-4458 each read T-4456's module and share no path, but both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732). T-4459 describes both.

`after`: none. This story reads nothing another story of E-0044 writes. S-1067, S-1071, and S-1073 also touch the two documents, which a trial merge judges.

Figures:

- Forecast 1h, raised from `flai forecast`'s 31m (124 s per unit over size 15). The work holds a regex with edge cases, a server route over three host reads, and a sweep of `flaiover/src`, which size by criteria and touches undercounts. Eleven recent flaiover-only stories with five to seven criteria took 59m of agent time at the median: S-1066 31m, S-1022 46m, S-0955 47m, S-0947 51m, S-1032 52m, S-1020 59m, S-0948 62m, S-0949 70m, S-1037 74m, S-1036 77m, S-1038 80m.
- Delivery 2026-12-30T09:13Z: flai's 08:41Z for 31m, moved by the added 29m at flai's own pace. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
