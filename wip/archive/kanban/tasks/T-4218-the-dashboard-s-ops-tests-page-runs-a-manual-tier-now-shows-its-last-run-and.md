---
id: T-4218
type: task
nature: improvement
title: "The dashboard's Ops › Tests page runs a manual tier now, shows its last run, and sets its schedule"
status: done
parent: S-0985
owner: alex
created: 2026-12-17T08:37:31Z
updated: 2026-12-17T14:44:51Z
transitions:
  - to: ready
    at: 2026-12-17T14:25:57Z
    by: agent-S-0985
  - to: in-progress
    at: 2026-12-17T14:25:57Z
    by: agent-S-0985
  - to: done
    at: 2026-12-17T14:44:51Z
    by: agent-S-0985
stream: S-0985
tags: [flaiover, dashboard]
touches: [flaiover/src/routes/api/tests/+server.ts, flaiover/src/routes/api/tests/tests.test.ts, flaiover/src/routes/api/tests/run/+server.ts, flaiover/src/routes/ops/tests/+page.svelte, flaiover/src/routes/ops/tests/tests.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/settings.ts]
after: [T-4216]
usage:
  source: log
  seconds: 1134
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 369
      output: 32577
      cache_read: 5835828
      cache_write: 236414
      cost: 3.1609
---
# T-4218 The dashboard's Ops › Tests page runs a manual tier now, shows its last run, and sets its schedule

## Work

Add `flaiover/src/routes/api/tests/+server.ts`, whose GET calls T-4216's read, and `api/tests/run/+server.ts`, whose POST calls `test.run` with the tier, as `routes/api/images` and `images/retry` call theirs. Add the page `flaiover/src/routes/ops/tests/+page.svelte` under Ops in `flaiover/src/lib/sitemenu.ts`, beside Images. It lists each manual tier with its schedule, next time, and last run's verdict, time, and first findings. It runs one now and follows the run's progress, as the review page follows `test.run`. It sets a tier's schedule through the `settings.manifest` write `/api/settings` already makes, with the key T-4211 adds, extending `flaiover/src/lib/settings.ts` where the schedule editor needs it. It says which host action gates the runs when that action is off, and what a run spends, from the tier's name alone if the read gives no figure.

It waits for T-4216, whose methods the routes call.

## Done when

- Route tests show the GET answer the read and the POST start `test.run` with the tier.
- A page test shows a manual tier's last run, its Run now, and its schedule set through the settings write.
- The site menu test lists the page under Ops.
- `flai test` passes on the paths changed, `svelte-check` and `vitest` with them.

## Notes
