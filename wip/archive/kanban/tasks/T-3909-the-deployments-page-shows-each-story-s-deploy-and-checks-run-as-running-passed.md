---
id: T-3909
type: task
nature: feature
title: The Deployments page shows each story's deploy and checks run as running, passed, or failed, with a collapsible live output pane, with tests
status: done
parent: S-0921
owner: alex
created: 2026-12-09T17:22:13Z
updated: 2026-12-09T19:06:46Z
transitions:
  - to: ready
    at: 2026-12-09T18:58:37Z
    by: agent-S-0921
  - to: in-progress
    at: 2026-12-09T18:58:37Z
    by: agent-S-0921
  - to: done
    at: 2026-12-09T19:06:46Z
    by: agent-S-0921
stream: S-0921
tags: [flaiover, dashboard, kluster]
touches: [flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/DeploymentRow.svelte, flaiover/src/lib/components/DeploymentRow.svelte.test.ts, design/components/flaiover/src/lib/components/DeploymentRow.examples.json, design/system/kluster.md]
after: [T-3907]
usage:
  source: log
  seconds: 489
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 337
      output: 30450
      cache_read: 5241687
      cache_write: 168319
      cost: 2.6773
---
# T-3909 The Deployments page shows each story's deploy and checks run as running, passed, or failed, with a collapsible live output pane, with tests

## Work

Show what T-3905's ADR names on the Deployments page. It waits for T-3907, whose notification makes the page read again when a deploy or checks run starts or ends.

- In `flaiover/src/routes/ops/deployments/+page.svelte`, read the deployments again on T-3907's notification, so a deploy or checks run that starts while the page is open shows without a reload. Today the page polls only while a job holds kluster's lock or a record reads `running`, so a checks run alone is missed.
- In `flaiover/src/lib/components/DeploymentRow.svelte`, give the row's Last deploy and Last checks a state each, `running`, `passed`, or `failed`, in words and colour, with the blue pulsing dot of the card's `deploying` or `checking` while it runs. Replace the Last checks fold's static `checks_log_tail` with a `LogFeed` over the checks run's log through `/api/log`, open while it runs and folded once it ended; read the running run's log path from the story's checks status, `/api/items/:id/checks`.
- Test in `DeploymentRow.svelte.test.ts` a row with a running, a passed, and a failed checks run and deploy, and the live feed's reads; and in `deployments.svelte.test.ts` the re-read on the notification. Keep `DeploymentRow.examples.json` in step with the row's props.
- Write the new behaviour under `design/system/kluster.md` § The Deployments page, in the story row's table (Last deploy, Last checks) and **The live feed.** paragraph.

## Done when

- The Deployments page shows a story's deploy and checks run as running, passed, or failed as they change, without a reload, and the checks run's output follows live in a pane that folds; the vitest tests show it.

## Notes

`LogFeed` already streams a step's log on this page through `kluster.log`; a checks run's log is under `.flai-cache/checks`, which `log.read` serves (ADR-0300).
