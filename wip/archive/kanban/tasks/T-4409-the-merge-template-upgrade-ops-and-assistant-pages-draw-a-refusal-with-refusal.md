---
id: T-4409
type: task
nature: improvement
title: "The merge, template upgrade, Ops, and Assistant pages draw a refusal with Refusal.svelte, and Ops › Tests shows a failed run's output"
status: done
parent: S-1036
owner: alex
created: 2026-12-23T03:55:29Z
updated: 2026-12-24T23:01:46Z
transitions:
  - to: ready
    at: 2026-12-24T22:47:09Z
    by: agent-S-1036
  - to: in-progress
    at: 2026-12-24T22:47:12Z
    by: agent-S-1036
  - to: done
    at: 2026-12-24T23:01:45Z
    by: agent-S-1036
stream: S-1036
tags: [dashboard]
touches: ["flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/template-upgrade/+page.svelte, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, flaiover/src/routes/ops/tests/+page.svelte, flaiover/src/routes/ops/tests/tests.svelte.test.ts, flaiover/src/routes/ops/images/+page.svelte, flaiover/src/routes/ops/images/images.svelte.test.ts, flaiover/src/routes/ops/klusters/+page.svelte, flaiover/src/routes/ops/klusters/klusters.svelte.test.ts, flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/page.svelte.test.ts, flaiover/src/routes/api/assistant/prompt/+server.ts, flaiover/src/routes/api/assistant/prompt/prompt.test.ts, flaiover/src/routes/merge/merge.svelte.test.ts]
after: [T-4408]
usage:
  source: log
  seconds: 873
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 563
      output: 61697
      cache_read: 11811791
      cache_write: 286318
      cost: 5.3668
---
# T-4409 The merge, template upgrade, Ops, and Assistant pages draw a refusal with Refusal.svelte, and Ops › Tests shows a failed run's output

## Work

Criteria 2 and 4, the route pages. It waits for T-4408, whose component it draws.

- Replace each page's `enable` text with `Refusal.svelte`: `routes/merge/[id]/+page.svelte` (about line 277), `routes/template-upgrade/+page.svelte` (340), `routes/ops/tests/+page.svelte` (220, 371–373), `routes/ops/images/+page.svelte` (186–188), `routes/ops/klusters/+page.svelte` (432, `status.settings_enable`), and `routes/assistant/+page.svelte` (84), whose text `routes/api/assistant/prompt/+server.ts` (82) builds.
- Ops › Tests: show the standard error S-1035 returns where the page said to run `flai test --json` on the host.
- Leave the "upgrade flai on the host" notices on these pages to S-1038, and the klusters page's install steps as they are.

## Done when

- Each page's test finds the buttons for a refusal with actions and no `flai serve enable` text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
