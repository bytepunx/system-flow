---
id: T-4363
type: task
nature: improvement
title: Share the Upgrade page's block, file, and rail views with a story's rebase merge
status: done
parent: S-1028
owner: alex
created: 2026-12-22T14:02:01Z
updated: 2026-12-23T01:05:08Z
transitions:
  - to: ready
    at: 2026-12-23T00:45:07Z
    by: agent-S-1028
  - to: in-progress
    at: 2026-12-23T00:45:07Z
    by: agent-S-1028
  - to: done
    at: 2026-12-23T01:05:08Z
    by: agent-S-1028
stream: S-1028
tags: [dashboard]
touches: [flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/lib/components/UpgradeBlock.svelte.test.ts, flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, flaiover/src/lib/components/UpgradeRail.svelte, flaiover/src/lib/components/UpgradeRail.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeBlock.examples.json, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, design/components/flaiover/src/lib/components/UpgradeRail.examples.json]
usage:
  source: log
  seconds: 1201
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 30
      output: 18081
      cache_read: 1227493
      cache_write: 150828
      cost: 0.129
    - model: claude-opus-5-5
      input: 286
      output: 25474
      cache_read: 3989717
      cache_write: 136419
      cost: 2.1289
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 5
          cache_read: 15728
          cache_write: 413
          cost: 0.006
---
# T-4363 Share the Upgrade page's block, file, and rail views with a story's rebase merge

## Work

S-1028 criterion 4: the merge page shows a story's blocks with the Upgrade page's views, not with copies of them.

- The views name the two sides of a merge in words that belong to a template upgrade: the new template and the project. These words sit in `CLASS_LOOK` and the block's three version labels in `flaiover/src/lib/upgrade.ts`, and in `UpgradeBlock.svelte`, `UpgradeFile.svelte`, and `UpgradeRail.svelte`. Let a caller name the sides instead. For a story's rebase merge the sides are main's and the story's, with the class labels to match, such as From main, unchanged by the story. Follow the mapping of sides to classes that S-1027's ADR records. Use a prop or a labels object passed down from the page.
- The defaults are the template upgrade's words, so the Upgrade page shows and does exactly what it does today, with no change to `routes/template-upgrade/+page.svelte`.
- Keep the colours, icons, and accessible names as ADR-0398 §3 gives them. Only the words change.
- Add an example with a story's side names to each component's examples file, and keep the existing examples valid.
- This task waits for no other: it changes only the shared views, which the page task then uses.

## Done when

- Each component's test shows its default labels unchanged and a story's labels when given.
- `upgrade.test.ts` covers the labels by side.
- `template-upgrade.svelte.test.ts` passes unchanged.
- `flai check` reports no `components.examples` finding, and `flai test` on the changed paths passes.

## Notes
