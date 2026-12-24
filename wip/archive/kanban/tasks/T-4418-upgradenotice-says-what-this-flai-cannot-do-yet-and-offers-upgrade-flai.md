---
id: T-4418
type: task
nature: improvement
title: UpgradeNotice says what this flai cannot do yet and offers Upgrade flai, followed to its end, then Reload
status: done
parent: S-1038
owner: alex
created: 2026-12-23T03:57:16Z
updated: 2026-12-24T18:07:43Z
transitions:
  - to: ready
    at: 2026-12-24T17:56:46Z
    by: agent-S-1038
  - to: in-progress
    at: 2026-12-24T17:56:48Z
    by: agent-S-1038
  - to: done
    at: 2026-12-24T18:07:43Z
    by: agent-S-1038
stream: S-1038
tags: [dashboard]
touches: [flaiover/src/lib/components/UpgradeNotice.svelte, flaiover/src/lib/components/UpgradeNotice.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeNotice.examples.json, flaiover/src/lib/components/Actions.svelte, flaiover/src/lib/components/Actions.svelte.test.ts]
usage:
  source: log
  seconds: 655
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 173
      output: 18894
      cache_read: 3890084
      cache_write: 103655
      cost: 1.833
---
# T-4418 UpgradeNotice says what this flai cannot do yet and offers Upgrade flai, followed to its end, then Reload

## Work

Criterion 2. It waits for nothing in this story; the story waits for S-1032's `Actions.svelte`.

- The component takes what needs a newer flai (from the helper's data) and draws a sentence and `Actions.svelte` with `host.upgrade`, which follows the upgrade watch (`lib/hostflai.svelte.ts`). Once the upgrade ends, it offers **Reload**.
- With the `host` host action off, `Actions.svelte`'s gate says so.
- An examples file for it.

## Done when

- Component tests cover the notice, the upgrade running, passed then **Reload**, failed, and `host` off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
