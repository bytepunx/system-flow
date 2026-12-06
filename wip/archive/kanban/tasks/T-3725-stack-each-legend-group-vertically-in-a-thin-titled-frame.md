---
id: T-3725
type: task
nature: improvement
title: Stack each legend group vertically in a thin titled frame
status: done
parent: S-0876
owner: alex
created: 2026-12-06T07:40:28Z
updated: 2026-12-06T07:44:43Z
transitions:
  - to: ready
    at: 2026-12-06T07:40:37Z
    by: agent-S-0876
  - to: in-progress
    at: 2026-12-06T07:40:38Z
    by: agent-S-0876
  - to: done
    at: 2026-12-06T07:44:43Z
    by: agent-S-0876
stream: S-0876
tags: []
touches: [flaiover/src/lib/components/BoardLegend.svelte, flaiover/src/lib/components/BoardLegend.svelte.test.ts]
usage:
  source: log
  seconds: 245
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 20
      output: 4578
      cache_read: 1108831
      cache_write: 45053
      cost: 0.6374
---
# T-3725 Stack each legend group vertically in a thin titled frame

## Work

In `flaiover/src/lib/components/BoardLegend.svelte`, turn each of the three legend groups (nature, type, agents) from a horizontal wrapping list into its own container: a thin `border-line` frame with the group title at the top and its entries stacked one per line below it. The three containers sit side by side, top-aligned, so they align with one another horizontally, and wrap below `sm` when the width runs out. Keep every toggle, `aria-pressed`, title, data attribute, and the `data-testid="legend"` the tests and the board read. Build only from the existing token utilities. Update `BoardLegend.svelte.test.ts` for the new structure (each group a titled container whose entries stack vertically). Waits for nothing: it changes no file the pane task changes.

## Done when

- Each of the nature, type, and agents groups is a framed container with its title at the top and its entries stacked vertically.
- The three containers are laid out in one row, top-aligned.
- `flai test` on the two files passes.

## Notes
