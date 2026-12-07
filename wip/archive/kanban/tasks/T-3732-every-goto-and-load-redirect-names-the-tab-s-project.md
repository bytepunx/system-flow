---
id: T-3732
type: task
nature: remediation
title: Every goto and load redirect names the tab's project
status: done
parent: S-0878
owner: alex
created: 2026-12-07T20:05:15Z
updated: 2026-12-07T20:26:16Z
transitions:
  - to: ready
    at: 2026-12-07T20:18:33Z
    by: agent-S-0878
  - to: in-progress
    at: 2026-12-07T20:18:33Z
    by: agent-S-0878
  - to: done
    at: 2026-12-07T20:26:16Z
    by: agent-S-0878
stream: S-0878
tags: [dashboard]
touches: [flaiover/src/routes/board/+page.svelte, flaiover/src/routes/new/+page.svelte, flaiover/src/routes/adrs/new/+page.svelte, flaiover/src/routes/charts/+page.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts, flaiover/src/routes/board/lanemenu.svelte.test.ts]
after: [T-3729]
usage:
  source: log
  seconds: 463
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 34
      output: 7934
      cache_read: 1076123
      cache_write: 45477
      cost: 0.6593
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 6
          cache_read: 14455
          cache_write: 699
          cost: 0.005
---
# T-3732 Every goto and load redirect names the tab's project

## Work

Waits for T-3729, whose `projectHref` in `$lib/projectlinks.ts` it uses. T-3729 tags drawn links and puts the project back in the address bar after a navigation. A `goto()` or a load's `redirect()` still asks for a URL with no project first, so the address bar and the history entry name no project until `afterNavigate` runs. Name the project in the target itself:

- `routes/board/+page.svelte`: the lane's New (line 401, which has a query already) and a card's open (lines 448 and 449).
- `routes/new/+page.svelte:25` and `routes/adrs/new/+page.svelte:13`: the page an item or an ADR opens on once it is made.
- `routes/charts/+page.ts:5`: the redirect to `/charts/cycle-time` keeps the request's `?project=`, read from the load's `url`.

Wrap each target in `projectHref` with `projectState.current`. With no project chosen, it adds nothing.

## Done when

- `cardmenu.svelte.test.ts` and `lanemenu.svelte.test.ts` show, with a project chosen, that opening a card and New on a lane go to a URL with `?project=<key>`, and New keeps `?status=`. Each test fails without the change.
- The existing cases with no project chosen still pass unchanged.
- `flai test` passes on the changed paths.

## Notes
