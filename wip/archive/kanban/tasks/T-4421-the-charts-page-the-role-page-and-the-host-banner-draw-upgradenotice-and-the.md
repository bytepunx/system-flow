---
id: T-4421
type: task
nature: improvement
title: The charts page, the role page, and the host banner draw UpgradeNotice, and the charts page edits a forecast through item.edit
status: done
parent: S-1038
owner: alex
created: 2026-12-23T03:57:36Z
updated: 2026-12-24T18:38:13Z
transitions:
  - to: ready
    at: 2026-12-24T18:08:18Z
    by: agent-S-1038
  - to: in-progress
    at: 2026-12-24T18:08:22Z
    by: agent-S-1038
  - to: done
    at: 2026-12-24T18:38:13Z
    by: agent-S-1038
stream: S-1038
tags: [dashboard]
touches: ["flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/HostFlaiBanner.svelte, flaiover/src/lib/components/HostFlaiBanner.svelte.test.ts, flaiover/src/routes/workflow/planner/planner.svelte.test.ts, flaiover/src/routes/workflow/analyzer/analyzer.svelte.test.ts, flaiover/src/routes/workflow/orchestrator/orchestrator.svelte.test.ts, "flaiover/src/routes/api/items/[id]/edit/+server.ts", "flaiover/src/routes/api/items/[id]/edit/edit.test.ts", flaiover/src/lib/components/ForecastEdit.svelte, flaiover/src/lib/components/ForecastEdit.svelte.test.ts, design/components/flaiover/src/lib/components/ForecastEdit.examples.json]
after: [T-4417, T-4418]
usage:
  source: log
  seconds: 1791
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 606
      output: 65091
      cache_read: 12253256
      cache_write: 310917
      cost: 5.6946
---
# T-4421 The charts page, the role page, and the host banner draw UpgradeNotice, and the charts page edits a forecast through item.edit

## Work

Criteria 3 and 4. It waits for T-4417, whose data the pages read, and T-4418, whose component they draw.

- `routes/charts/[kind]/+page.svelte` (about lines 334–411, `flai self-upgrade`): `UpgradeNotice.svelte`. Where it says to run `flai edit <story> --forecast-duration` (about line 377), offer an edit of the forecast that writes through `item.edit`, as the item page's editor does. Leave `flai serve agent usage --all --write` (about line 344) to its own story.
- `RolePage.svelte` (about line 304): `UpgradeNotice.svelte`.
- `HostFlaiBanner.svelte` (about lines 28–29): `UpgradeNotice.svelte` for an older flai. Keep `flai dashboard` and `flai serve start` for a flai that is not running, which stay in a shell. Update the tests that pin the old text (about lines 66 and 99).

## Done when

- Tests find **Upgrade flai**, the forecast edit, and the banner's shell steps where flai is not running.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
