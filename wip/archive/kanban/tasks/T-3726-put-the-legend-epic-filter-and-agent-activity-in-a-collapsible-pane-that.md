---
id: T-3726
type: task
nature: improvement
title: Put the legend, epic filter, and agent activity in a collapsible pane that remembers its state
status: done
parent: S-0876
owner: alex
created: 2026-12-06T07:40:30Z
updated: 2026-12-06T07:44:56Z
transitions:
  - to: ready
    at: 2026-12-06T07:40:39Z
    by: agent-S-0876
  - to: in-progress
    at: 2026-12-06T07:40:40Z
    by: agent-S-0876
  - to: done
    at: 2026-12-06T07:44:56Z
    by: agent-S-0876
stream: S-0876
tags: []
touches: [flaiover/src/lib/components/BoardControls.svelte, flaiover/src/lib/components/BoardControls.svelte.test.ts, flaiover/src/lib/boardcontrols.svelte.ts, flaiover/src/lib/boardcontrols.svelte.test.ts, flaiover/src/routes/board/+page.svelte, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
usage:
  source: log
  seconds: 256
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 33
      output: 7684
      cache_read: 1860918
      cache_write: 75611
      cost: 1.0698
---
# T-3726 Put the legend, epic filter, and agent activity in a collapsible pane that remembers its state

## Work

Put the board's legend (`BoardLegend`), the epic filter (`EpicFilter`), and the agent activity notice (`HostAgentNotice`) inside one collapsible pane on `flaiover/src/routes/board/+page.svelte`, in place of the row and the notice they sit in now. Make the pane a component, `flaiover/src/lib/components/BoardControls.svelte`, with a heading button beside its arrow toggle (`▾`/`▸`, as `HostAgentNotice` draws it), `aria-expanded` and `aria-controls` on the button, reading "Legend, filters, and agent activity". Keep its open or closed state per browser in `localStorage` under `flaiover-board-controls` in a small module, `flaiover/src/lib/boardcontrols.svelte.ts`, as `boardepic.svelte.ts` keeps the epic: open by default, a refusing storage keeping it for the page only, so it lasts across reloads, redraws, and navigation as the toggles and the epic filter do. Inside, the legend and the epic filter sit in one row, top-aligned, and the agent activity notice below them. Test the module and the component (`boardcontrols.svelte.test.ts`, `BoardControls.svelte.test.ts`): the default, the toggle, the stored choice read back by a new instance, and the pane's contents hidden while closed. Update the board's description in `design/system/flaiover-dashboard.md` (the `/board` row: the legend's stacked framed groups and the pane) and `docs/users/flaiover.md` (the board section) in the same change. Waits for nothing: it shares no file with the legend task.

## Done when

- The legend, the epic filter, and the agent activity notice are inside one pane that collapses and expands from a heading beside its arrow.
- The pane's state is kept in localStorage and read back on reload and navigation.
- The design and user docs describe it.
- `flai test` on the changed files passes.

## Notes
