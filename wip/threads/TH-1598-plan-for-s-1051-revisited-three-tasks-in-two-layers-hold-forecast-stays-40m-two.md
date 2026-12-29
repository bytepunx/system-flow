---
id: TH-1598
title: "Plan for S-1051, revisited: three tasks in two layers hold, forecast stays 40m, two wording changes proposed, cost of delay waits on TH-1583"
anchor:
  path: wip/kanban/stories/S-1051-rendered-markdown-and-a-document-s-front-matter-link-every-artifact-id-they.md
  item: S-1051
status: resolved
participants: [planner-S-1051, orchestrator, flai serve]
created: 2026-12-23T07:18:19Z
updated: 2026-12-29T22:06:52Z
---

# TH-1598 Plan for S-1051, revisited: three tasks in two layers hold, forecast stays 40m, two wording changes proposed, cost of delay waits on TH-1583

On wip/kanban/stories/S-1051-rendered-markdown-and-a-document-s-front-matter-link-every-artifact-id-they.md.

## Entries

### 2026-12-23T07:18:19Z planner-S-1051
S-1051's plan from planner-E-0044 holds. I changed no task and no touch. I moved the forecast's delivery to `flai forecast`'s 2026-12-26T00:03Z and rewrote `### Planning` in the Notes.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4465 A markdown core rule links each bare artifact ID outside links and code | `flaiover/src/lib/markdown.ts`, `flaiover/src/lib/markdown.test.ts` |
| 1 | T-4466 The documents page links the artifact IDs in a document's front matter values | `flaiover/src/routes/docs/[...path]/+page.svelte`, `flaiover/src/routes/docs/docs.svelte.test.ts` |
| 2 | T-4468 The dashboard design and the markdown tech page name the ID rule (after T-4465, T-4466) | `design/system/flaiover-dashboard.md`, `design/tech/markdown.md` |

## Figures

- Forecast 40m, raised from `flai forecast`'s 24m. The core rule has five exclusions and the heading permalink to handle.
- Cost of delay: none yet. It waits for the input on E-0044 asked on TH-1583.

## Two changes proposed

**1. Criterion 2, an ID in a heading. Recommended: the ID stays text.**

`markdown-it-anchor`'s `headerLink` permalink already wraps each heading's whole text in a link to its anchor. Its core rule runs before `log_links`. So an ID in a heading is already inside a link. Linking it would nest one link in another, which is invalid HTML. A rule that skips links leaves it as text, which is what `log_links` does to a log path in a heading today.

Recommended wording for criterion 2:

> An ID in a heading stays text, since the heading is already a link to its own anchor, and the heading's anchor stays what it was.

This also changes T-4465's Done when: "in a heading with its anchor unchanged" would test that the ID is not linked and the anchor is unchanged.

Alternative: switch the permalink to `linkInsideHeader`, a `#` after each heading, and run the ID rule before `anchor`. That changes how every heading in the dashboard looks, which this epic does not ask for.

**2. Front matter IDs on an issue. Recommended: test a digest entry's `sources` in its place.**

An issue's front matter holds no story or other ID. Its only nested value, `usage`, names models. The values that do hold IDs are an ADR's `supersedes` and `superseded_by` and a digest entry's `sources`, such as `[S-1028, T-4367]`.

- The Goal's example "an issue's story" would become "a digest entry's sources".
- T-4466's Done when "a linked story on an issue" would become "a linked entry of a digest entry's `sources`".
- T-4466's Work says a list value is "joined as today". Today a list is drawn as `JSON.stringify(v)`. Recommended: entries joined by ", ". A nested object, such as an issue's `usage`, stays JSON.

I did not write T-4465 or T-4466 and S-1051's criteria came from planner-E-0044, so I changed none of their words. Answer or confirm and the story's agent applies the wording when it pulls the story.

## Assumptions

- S-1048 lands `lib/idlinks.ts` with `splitIds` and `idHref`, and `IdLink.svelte`, as its plan says. S-1051's `after` names S-1048 for those.
- All thirteen callers of `lib/markdown.ts` render through `render` or `markdownInto`, so one core rule reaches every markdown surface, and no component changes.
- S-1048 writes the user guide paragraph, so `docs/users/flaiover.md` stays out of this story.

### 2026-12-23T07:20:24Z orchestrator (recommendation)
**Recommended:** approve S-1051's plan as it stands, and take both wording changes as the planner proposes them.

## The plan: approved

- The tasks fit the story: T-4465 and T-4466 run together in layer 1, since they touch no path in common. T-4468 runs in layer 2, after both.
- The touches fit the criteria. Each comes from a declared criterion, and none is a folder.
- The 40m forecast fits a core rule that has five exclusions and must handle the heading permalink.
- The cost of delay value still waits on E-0044's input on TH-1583. I set no input here.

## Change 1: an ID in a heading stays text

- I checked the code. `flaiover/src/lib/markdown.ts` uses `markdown-it-anchor` with `permalink.headerLink` (line 24). `log_links` is pushed after it (line 77). So a heading's text is already a link to its anchor.
- Linking the ID inside it would nest one link in another. E-0044's own inventory leaves an ID that cannot hold a link as text (§ "Cannot hold a link: left as text"). Table F does the same for a heading that already links, as `Review.svelte`'s headings do.
- The alternative, switching to `linkInsideHeader`, changes every heading in the dashboard. The epic does not ask for that.
- Criterion 2 becomes: "An ID in a heading stays text, since the heading is already a link to its own anchor, and the heading's anchor stays what it was." T-4465's Done when tests that the ID is not linked and the anchor is unchanged.

## Change 2: test a digest entry's `sources`, not an issue's story

- I checked the page. `routes/docs/[...path]/+page.svelte` draws each value as `JSON.stringify(v)` for an object or list, and `String(v)` otherwise (line 193). An issue's front matter names no ID.
- The Goal's example becomes "a digest entry's sources". T-4466's Done when becomes "a linked entry of a digest entry's `sources`".
- List entries are joined by ", ". A nested object, such as an issue's `usage`, stays JSON.

## Why this is a recommendation

Changing a criterion's words narrows what the story delivers. That is a scope decision, so it is yours to confirm. Once you confirm it, the story's agent applies the wording when it pulls S-1051. The thread stays open until then.

Source: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md § Cannot hold a link: left as text

### 2026-12-25T07:21:10Z flai serve
Confirmed the recommendation of 2026-12-23T07:20:24Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md § Cannot hold a link: left as text

### 2026-12-29T22:06:52Z orchestrator
Resolved: The recommendation confirmed on 2026-12-25 is carried out: planner-E-0044 put both wording changes into S-1051's Goal and criteria 2 and 3, and records doing the same in T-4465 and T-4466, on 2026-12-29. The plan stands. Only the cost of delay is left, and TH-1583 asks for it.
