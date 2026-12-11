---
id: T-4004
type: task
nature: feature
title: Add a shared Tabs component that keeps its selected tab in the page's address
status: done
parent: S-0947
owner: alex
created: 2026-12-11T19:13:30Z
updated: 2026-12-11T19:28:40Z
transitions:
  - to: ready
    at: 2026-12-11T19:24:34Z
    by: agent-S-0947
  - to: in-progress
    at: 2026-12-11T19:24:34Z
    by: agent-S-0947
  - to: done
    at: 2026-12-11T19:28:40Z
    by: agent-S-0947
stream: S-0947
tags: [dashboard]
touches: [flaiover/src/lib/components/Tabs.svelte, flaiover/src/lib/components/Tabs.svelte.test.ts, design/components/flaiover/src/lib/components/Tabs.examples.json]
usage:
  source: log
  seconds: 246
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 46
      output: 245
      cache_read: 1645799
      cache_write: 75481
      cost: 0.6861
---
# T-4004 Add a shared Tabs component that keeps its selected tab in the page's address

## Work

Write `flaiover/src/lib/components/Tabs.svelte`: a `role="tablist"` of tabs from a list of `{key, label}` with a snippet per panel, arrow keys and Home and End moving between tabs, `aria-selected` and `aria-controls` set, and the selected key read from and written to a query parameter of the page's address so a tab can be linked. Use the design tokens' classes. Add its examples. First layer: the layout task builds on it.

## Done when

`Tabs.svelte.test.ts` covers the keyboard, the address round trip, and an unknown key, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
