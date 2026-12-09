---
id: T-3908
type: task
nature: feature
title: The board card shows a blue pulsing helm dot while its story deploys and a blue pulsing checklist dot while its checks run, with tests
status: done
parent: S-0921
owner: alex
created: 2026-12-09T17:22:05Z
updated: 2026-12-09T18:48:05Z
transitions:
  - to: ready
    at: 2026-12-09T18:33:13Z
    by: agent-S-0921
  - to: in-progress
    at: 2026-12-09T18:33:14Z
    by: agent-S-0921
  - to: done
    at: 2026-12-09T18:48:05Z
    by: agent-S-0921
stream: S-0921
tags: [flaiover, dashboard, roles]
touches: [flaiover/src/lib/indicators.ts, flaiover/src/lib/indicators.test.ts, flaiover/src/lib/components/AgentDot.svelte, flaiover/src/lib/components/AgentDot.svelte.test.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/components/BoardLegend.svelte.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/lib/server/board.ts, flaiover/src/lib/server/repo-channel.test.ts, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/components/flaiover/src/lib/components/BoardCard.examples.json, design/components/flaiover/src/lib/components/AgentDot.examples.json, design/system/flaiover-dashboard.md]
after: [T-3906, T-3907]
usage:
  source: log
  seconds: 891
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 567
      output: 51334
      cache_read: 8836623
      cache_write: 283759
      cost: 4.5135
---
# T-3908 The board card shows a blue pulsing helm dot while its story deploys and a blue pulsing checklist dot while its checks run, with tests

## Work

Draw the two indicators T-3905's ADR names. It waits for T-3906, whose card field it reads, and for T-3907, whose notification makes the board read again when a deploy or checks run starts or ends.

- Add `helm` to `IndicatorIcons` in `flai/internal/roles/roles.go`, with its test in `flai/internal/roles/roles_test.go`, and to the icon list in `design/workflows/roles/README.md` and its twin `template/root/design/workflows/roles/README.md`.
- In `flaiover/src/lib/indicators.ts`, map `helm` to `@lucide/svelte`'s `ShipWheelIcon` in `ICONS`, and add two entries to `BUILT_IN`: `deploying`, blue, `helm`, pulsing, shown while the card's field names a deploy; and `checking`, blue, `checklist`, pulsing, shown while it names a checks run. Each dot's title names the job or run and its step. Feed them from the card in `itemIndicators` and `BoardCard.svelte`, through `AgentDot.svelte`.
- On the board, `flaiover/src/routes/board/+page.svelte`, read the board again on T-3907's notification, as it does on `resolve`.
- The legend lists both from the table; update `flaiover/src/lib/components/BoardLegend.svelte.test.ts` and the exact `BUILT_IN` list in `flaiover/src/lib/indicators.test.ts`. Test both dots on a card in `BoardCard.svelte.test.ts` and `AgentDot.svelte.test.ts`, and the re-read in `board.svelte.test.ts`.
- Add an example of each to `BoardCard.examples.json` and `AgentDot.examples.json` under `design/components/flaiover/src/lib/components/`.
- Add the two rows to the table under `design/system/flaiover-dashboard.md` § Agent indicators (S-0874), naming the card field.

## Done when

- A card whose story deploys shows a blue pulsing ship-wheel dot, and one whose checks run shows a blue pulsing checklist dot, each with a title naming its step; both show in the legend; and the vitest and Go tests pass.

## Notes

The ship wheel is lucide's `ship-wheel`, which `flaiover/src/lib/sitemenu.ts` already imports; it is not the Helm logo with its word.
