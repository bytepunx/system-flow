---
id: T-4420
type: task
nature: improvement
title: The formulas, design, merge, template upgrade, and Ops pages draw UpgradeNotice in place of upgrade flai on the host
status: done
parent: S-1038
owner: alex
created: 2026-12-23T03:57:30Z
updated: 2026-12-24T18:28:48Z
transitions:
  - to: ready
    at: 2026-12-24T18:08:17Z
    by: agent-S-1038
  - to: in-progress
    at: 2026-12-24T18:08:21Z
    by: agent-S-1038
  - to: done
    at: 2026-12-24T18:28:48Z
    by: agent-S-1038
stream: S-1038
tags: [dashboard]
touches: [flaiover/src/routes/formulas/+page.svelte, flaiover/src/routes/formulas/formulas.svelte.test.ts, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/routes/design/components/+page.svelte, flaiover/src/routes/design/components/components.svelte.test.ts, "flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/template-upgrade/+page.svelte, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, flaiover/src/routes/ops/tests/+page.svelte, flaiover/src/routes/ops/tests/tests.svelte.test.ts, flaiover/src/routes/ops/klusters/+page.svelte, flaiover/src/routes/ops/klusters/klusters.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/routes/ops/images/+page.svelte, flaiover/src/routes/ops/images/images.svelte.test.ts]
after: [T-4417, T-4418]
usage:
  source: log
  seconds: 1227
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 186
      output: 20353
      cache_read: 4190432
      cache_write: 111659
      cost: 1.9746
---
# T-4420 The formulas, design, merge, template upgrade, and Ops pages draw UpgradeNotice in place of upgrade flai on the host

## Work

Criterion 3, the pages. It waits for T-4417, whose data the pages read, and T-4418, whose component they draw.

- `routes/formulas/+page.svelte` (about line 153), `routes/design/+page.svelte` (60–61, `CANNOT_SAVE` and `CANNOT_LIST`), `routes/design/components/+page.svelte` (523), `routes/merge/[id]/+page.svelte` (236), `routes/template-upgrade/+page.svelte` (308), `routes/ops/tests/+page.svelte` (199), `routes/ops/klusters/+page.svelte` (409), `routes/ops/deployments/+page.svelte` (920), and `routes/ops/images/+page.svelte` (171): `UpgradeNotice.svelte` in place of the words.
- `routes/design/+page.svelte`'s `flai design init` (about line 456) is left to its own story.

## Done when

- Each page's test finds **Upgrade flai** and no "upgrade flai on the host" text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
