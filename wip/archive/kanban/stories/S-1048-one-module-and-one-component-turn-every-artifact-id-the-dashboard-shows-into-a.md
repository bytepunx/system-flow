---
id: S-1048
type: story
nature: improvement
title: One module and one component turn every artifact ID the dashboard shows into a link to the item it names
status: done
parent: E-0044
owner: alex
created: 2026-12-23T05:52:05Z
updated: 2026-12-30T07:29:47Z
transitions:
  - to: ready
    at: 2026-12-30T06:07:21Z
    by: alex
  - to: in-progress
    at: 2026-12-30T06:12:04Z
    by: agent-S-1048
  - to: review
    at: 2026-12-30T07:24:23Z
    by: agent-S-1048
  - to: validate
    at: 2026-12-30T07:28:16Z
    by: flai
  - to: done
    at: 2026-12-30T07:29:47Z
    by: orchestrator
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts, "flaiover/src/routes/go/[id]/+server.ts", "flaiover/src/routes/go/[id]/go.test.ts", flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0557-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4377
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 6
      work: 133
  subagents:
    - type: explorer
      runs: 1
      calls: 10
      cost: 0.1421
      last: 2026-12-30T06:14:24Z
    - type: general-purpose
      runs: 4
      calls: 75
      cost: 1.9772
      last: 2026-12-30T06:34:48Z
    - type: verifier
      runs: 4
      calls: 43
      cost: 2.0592
      last: 2026-12-30T07:14:01Z
  models:
    - model: claude-haiku-5-5
      input: 22
      output: 21966
      cache_read: 894078
      cache_write: 144570
      cost: 0.1421
    - model: claude-opus-5-5
      input: 2195
      output: 112332
      cache_read: 30308265
      cache_write: 759074
      cost: 13.5361
    - model: claude-sonnet-5-6
      input: 94
      output: 50449
      cache_read: 3774490
      cache_write: 470847
      cost: 2.0592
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
      seconds: 365
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 17
          output: 137
          cache_read: 508006
          cache_write: 86939
          cost: 0.2236
        - model: claude-opus-5-6
          input: 49
          output: 428
          cache_read: 1986316
          cache_write: 371797
          cost: 2.9654
        - model: claude-sonnet-5-6
          input: 26
          output: 142
          cache_read: 705552
          cache_write: 188445
          cost: 0.4736
forecast:
  duration: 1h
  delivery: 2026-12-30T07:35:00Z
  basis: "Its own forecast of 1h; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-0241 and S-1086."
  by: flai
  at: 2026-12-30T06:11:44Z
finalized:
  by: alex
  at: 2026-12-30T06:07:16Z
evidence:
  - criterion: "`lib/idlinks.ts` finds every ID of the kinds `E-`, `S-`, `T-`, `TH-`, `MS-`, `ADR-`, `I-`, and `D-` with three or more digits, as a whole word, and gives each its href by the epic's table. It leaves an ID inside a log path or a repository path to that path's own link, as `reasonParts` does today. It splits a text into plain runs and ID runs for the renderers to draw."
    commit: 294cb67022cbc05297b1aba4e9d3d63bd686cc18
    files: [flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts]
    test: idlinks.test.ts in the close-out S-1048-20261230T071351Z, passed at 294cb6702
    by: agent-S-1048
    at: 2026-12-30T07:24:13Z
  - criterion: "`/go/<id>` redirects an ADR to its document through `adrs.list`, an issue through `issue.list`, and a digest entry through the documents tree, each to `/docs/<path>`. An unknown or malformed ID answers 404 with a message that names it. It keeps the `?project=` the request carries."
    commit: 294cb67022cbc05297b1aba4e9d3d63bd686cc18
    files: ["flaiover/src/routes/go/[id]/+server.ts", "flaiover/src/routes/go/[id]/go.test.ts", flaiover/src/lib/idlinks.ts]
    test: go.test.ts in the close-out S-1048-20261230T071351Z, passed at 294cb6702
    by: agent-S-1048
    at: 2026-12-30T07:24:13Z
  - criterion: "`IdLink.svelte` draws one ID as a link to its href. It takes an optional label and an optional class, and it has an examples file."
    commit: 294cb67022cbc05297b1aba4e9d3d63bd686cc18
    files: [flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json]
    test: IdLink.svelte.test.ts and flai check components.examples in the close-out S-1048-20261230T071351Z, passed at 294cb6702
    by: agent-S-1048
    at: 2026-12-30T07:24:13Z
  - criterion: "The story checks the epic's inventory against `flaiover/src` at its base. It adds each place where an ID is still drawn as plain text and no table lists it to the epic's Notes, under the table it belongs to, or says on a thread on E-0044 why it stays text."
    commit: 294cb67022cbc05297b1aba4e9d3d63bd686cc18
    files: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
    test: "E-0044's Notes, in wip/ and committed by flai, have the rows marked Found by S-1048 in tables A to E and the Cannot hold a link list; three verifier reviews checked them against flaiover/src at 4ec0ad1f5 and a000904ec"
    by: agent-S-1048
    at: 2026-12-30T07:24:13Z
  - criterion: "`design/system/flaiover-dashboard.md` gains a section, `### Links to artifact IDs` under `## Internal structure`, that states the rule: every ID is drawn through `IdLink` or the module, and only the ID that names the page or dialog it is on stays text. It lists the kinds, their targets, and the `/go` route, and the API table under `## API (S-0011)` gains a row for `/go/[id]`. `docs/users/flaiover.md` says in one paragraph that IDs are links."
    commit: 294cb67022cbc05297b1aba4e9d3d63bd686cc18
    files: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
    test: design-routes and markdown tiers in the close-out S-1048-20261230T071351Z, passed at 294cb6702
    by: agent-S-1048
    at: 2026-12-30T07:24:13Z
  - criterion: "Unit tests cover each kind's href, an ID at the start and end of a text, an ID inside a path, three-digit fixture IDs, and words that look like IDs but are not, such as `MS-DOS`. Route tests cover each document kind, an unknown ID, and the project parameter."
    commit: 294cb67022cbc05297b1aba4e9d3d63bd686cc18
    files: [flaiover/src/lib/idlinks.test.ts, "flaiover/src/routes/go/[id]/go.test.ts", flaiover/src/lib/components/IdLink.svelte.test.ts]
    test: flaiover tier (vitest, svelte-check, lint) in the close-out S-1048-20261230T071351Z, passed at 294cb6702
    by: agent-S-1048
    at: 2026-12-30T07:24:13Z
---
# S-1048 One module and one component turn every artifact ID the dashboard shows into a link to the item it names

## Goal

The dashboard has one place that knows where an artifact ID leads. A module, `lib/idlinks.ts`, finds IDs in text and turns each into its href. A component, `IdLink.svelte`, draws one ID as a link. Every later story of E-0044 builds on these two and adds no href of its own.

The targets are the epic's "Link targets" table. An epic, story, or task leads to its item page, a thread to `/threads?thread=<id>`, and a conversation to `/messages#<id>`. An ADR, an issue, or a digest entry leads to its document, which needs its path. Today nothing maps a digest ID to a path, and only the ADR page maps an ADR ID. So this story adds one resolver route, `/go/<id>`, that finds the document on the server and redirects to it. Free text and markdown can then link those kinds without a lookup of their own.

## Acceptance criteria

- [x] `lib/idlinks.ts` finds every ID of the kinds `E-`, `S-`, `T-`, `TH-`, `MS-`, `ADR-`, `I-`, and `D-` with three or more digits, as a whole word, and gives each its href by the epic's table. It leaves an ID inside a log path or a repository path to that path's own link, as `reasonParts` does today. It splits a text into plain runs and ID runs for the renderers to draw.
- [x] `/go/<id>` redirects an ADR to its document through `adrs.list`, an issue through `issue.list`, and a digest entry through the documents tree, each to `/docs/<path>`. An unknown or malformed ID answers 404 with a message that names it. It keeps the `?project=` the request carries.
- [x] `IdLink.svelte` draws one ID as a link to its href. It takes an optional label and an optional class, and it has an examples file.
- [x] The story checks the epic's inventory against `flaiover/src` at its base. It adds each place where an ID is still drawn as plain text and no table lists it to the epic's Notes, under the table it belongs to, or says on a thread on E-0044 why it stays text.
- [x] `design/system/flaiover-dashboard.md` gains a section, `### Links to artifact IDs` under `## Internal structure`, that states the rule: every ID is drawn through `IdLink` or the module, and only the ID that names the page or dialog it is on stays text. It lists the kinds, their targets, and the `/go` route, and the API table under `## API (S-0011)` gains a row for `/go/[id]`. `docs/users/flaiover.md` says in one paragraph that IDs are links.
- [x] Unit tests cover each kind's href, an ID at the start and end of a text, an ID inside a path, three-digit fixture IDs, and words that look like IDs but are not, such as `MS-DOS`. Route tests cover each document kind, an unknown ID, and the project parameter.

## Tasks
- T-4456 idlinks.ts finds each artifact ID in a text and gives it its href
- T-4457 /go/<id> redirects an ADR, an issue, or a digest entry to its document
- T-4458 IdLink draws one artifact ID as a link to its href
- T-4459 The dashboard design and user guide state the link rule, and the epic's inventory is checked against the code
- T-4680 IDs joined by slashes link each, the epic lists every plain ID found, and the docs claim only what links now
- T-4681 The design and the user guide state the link rule without saying which places it does not cover yet
- T-4682 The user guide and the design say only what today's dashboard does with an ID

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
- 2026-12-30T07:28:16Z: moved to validate: approved by orchestrator at 2026-12-30T07:27:04Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 294cb67022cbc05297b1aba4e9d3d63bd686cc18
- Lane: S-1048-20261230T072817Z
- Enqueued verified: 294cb67022cbc05297b1aba4e9d3d63bd686cc18
- At: 2026-12-30T07:29:47Z

Verdict: accept. All six criteria are met at 294cb67022cbc05297b1aba4e9d3d63bd686cc18, where the close-out passed. Criterion 4 is met by E-0044's Notes, which flai commits from the main checkout and no file in the branch's diff holds; the files its item names state the rule the inventory was checked against, not the inventory.

- 1: flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts
- 2: flaiover/src/routes/go/[id]/+server.ts, flaiover/src/routes/go/[id]/go.test.ts, flaiover/src/lib/idlinks.ts
- 3: flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json
- 4: design/system/flaiover-dashboard.md, docs/users/flaiover.md
- 5: design/system/flaiover-dashboard.md, docs/users/flaiover.md
- 6: flaiover/src/lib/idlinks.test.ts, flaiover/src/routes/go/[id]/go.test.ts, flaiover/src/lib/components/IdLink.svelte.test.ts
