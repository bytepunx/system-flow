---
id: T-3729
type: task
nature: feature
title: Every same-origin link and the address bar carry the tab's project
status: done
parent: S-0878
owner: alex
created: 2026-12-07T20:03:11Z
updated: 2026-12-07T20:18:25Z
transitions:
  - to: ready
    at: 2026-12-07T20:03:35Z
    by: agent-S-0878
  - to: in-progress
    at: 2026-12-07T20:03:35Z
    by: agent-S-0878
  - to: done
    at: 2026-12-07T20:18:25Z
    by: agent-S-0878
stream: S-0878
tags: []
touches: [flaiover/src/lib/projectlinks.ts, flaiover/src/lib/projectlinks.svelte.test.ts, flaiover/src/routes/+layout.svelte, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts]
usage:
  source: log
  seconds: 874
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 56
      output: 19452
      cache_read: 2488677
      cache_write: 173140
      cost: 2.0439
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 7
          cache_read: 14456
          cache_write: 699
          cost: 0.005
---
# T-3729 Every same-origin link and the address bar carry the tab's project

## Work

Only the nav rail, the top bar's name, `LogLink`, and `ChartExplainer` add `?project=` to a page link today. Every other link (a board card's `/items/S-nnnn`, links inside items, docs, threads) and every `goto()` drops it. In the tab the in-memory `projectState.current` survives, but the address bar loses `?project=`, so a reload, a link opened in a new tab, or a copied link falls back to `localStorage`, the project last picked in any tab: another project.

- New `flaiover/src/lib/projectlinks.ts`: `projectHref(href, project)` adds `?project=` to a same-origin path, keeping its query and hash and leaving one that names a project already; a function that tags every same-origin `<a href>` under a root, kept by a `MutationObserver` as links are drawn and as their `href` changes, leaving hash-only links, other origins, and links that name a project; and a function that puts the current project into the address bar when it lacks it.
- `+layout.svelte` runs the tagger on mount and keeps the address bar after each navigation (`afterNavigate`).
- `sitemenu.ts`'s `withProject` uses `projectHref`, so a path with a query keeps it.
- No project chosen (null), nothing is added, as `api()` adds nothing.

## Done when

- Tests in `projectlinks.test.ts` show a link drawn without `?project=` gains it, one that names another project keeps it, a hash-only and an off-origin link are left, a path with a query and a hash keeps both, and the address bar gains the project after a navigation that dropped it; each fails without the change.
- `flai test` passes on the changed paths.

## Notes
