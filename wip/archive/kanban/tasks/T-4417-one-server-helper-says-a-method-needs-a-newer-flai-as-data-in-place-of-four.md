---
id: T-4417
type: task
nature: improvement
title: One server helper says a method needs a newer flai as data, in place of four copies of the upgrade text
status: done
parent: S-1038
owner: alex
created: 2026-12-23T03:57:12Z
updated: 2026-12-24T18:05:55Z
transitions:
  - to: ready
    at: 2026-12-24T17:56:45Z
    by: agent-S-1038
  - to: in-progress
    at: 2026-12-24T17:56:48Z
    by: agent-S-1038
  - to: done
    at: 2026-12-24T18:05:55Z
    by: agent-S-1038
stream: S-1038
tags: [dashboard]
touches: [flaiover/src/lib/flaineed.ts, flaiover/src/lib/flaineed.test.ts, flaiover/src/lib/server/upgrade.ts, flaiover/src/lib/server/upgrade.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/repo.test.ts, flaiover/src/lib/server/images.ts, flaiover/src/lib/server/tests.ts, flaiover/src/lib/server/logs.ts, flaiover/src/routes/api/components/components.test.ts, flaiover/src/routes/api/images/images.test.ts, flaiover/src/routes/api/kluster/kluster.test.ts, flaiover/src/routes/api/kluster/deployments.test.ts, flaiover/src/routes/api/kluster/log/log.test.ts, flaiover/src/routes/api/kluster/checks/checks.test.ts, flaiover/src/routes/api/kluster/forward/forward.test.ts, flaiover/src/routes/api/log/log.test.ts, flaiover/src/routes/api/merge/merge.test.ts, flaiover/src/routes/api/tests/tests.test.ts, flaiover/src/routes/api/upgrade/upgrade.test.ts]
usage:
  source: log
  seconds: 547
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 213
      output: 23246
      cache_read: 4785979
      cache_write: 127528
      cost: 2.2552
    - model: claude-sonnet-5-6
      input: 34
      output: 13265
      cache_read: 1855614
      cache_write: 169293
      cost: 0.7415
---
# T-4417 One server helper says a method needs a newer flai as data, in place of four copies of the upgrade text

## Work

Criterion 1, the helper. It waits for nothing in this story.

- Write `lib/server/upgrade.ts`: given what the page asked for and the method missing, return a refusal whose data says it needs a newer flai, with what and the version where known, and an **Upgrade flai** action in S-1030's shape.
- Use it in `upgraded()` (`lib/server/repo.ts`, about lines 1835–1846), `lib/server/images.ts` (12–23), `lib/server/tests.ts` (13–23), and `lib/server/logs.ts` (21), and remove their copies.

## Done when

- Tests in `upgrade.test.ts` and `repo.test.ts` cover the refusal's data.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
