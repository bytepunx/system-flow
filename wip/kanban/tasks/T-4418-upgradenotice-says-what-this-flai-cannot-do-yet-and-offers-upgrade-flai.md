---
id: T-4418
type: task
nature: improvement
title: UpgradeNotice says what this flai cannot do yet and offers Upgrade flai, followed to its end, then Reload
status: backlog
parent: S-1038
owner: alex
created: 2026-12-23T03:57:16Z
updated: 2026-12-23T03:57:16Z
transitions: []
stream: S-1038
tags: [dashboard]
touches: [flaiover/src/lib/components/UpgradeNotice.svelte, flaiover/src/lib/components/UpgradeNotice.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeNotice.examples.json]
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
