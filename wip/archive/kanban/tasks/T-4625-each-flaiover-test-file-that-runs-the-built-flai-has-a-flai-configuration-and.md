---
id: T-4625
type: task
nature: remediation
title: Each flaiover test file that runs the built flai has a flai configuration and serve folder of its own
status: done
parent: S-1079
owner: alex
created: 2026-12-29T17:29:51Z
updated: 2026-12-29T18:21:28Z
transitions:
  - to: ready
    at: 2026-12-29T18:05:53Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T18:05:54Z
    by: system-flow
  - to: done
    at: 2026-12-29T18:21:28Z
    by: agent-S-1079
stream: S-1079
tags: [dashboard]
touches: [flaiover/src/lib/server/testing.ts, flaiover/src/lib/server/testing.test.ts, design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 934
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 165
      output: 4750
      cache_read: 1406524
      cache_write: 44141
      cost: 0.7301
---
# T-4625 Each flaiover test file that runs the built flai has a flai configuration and serve folder of its own

## Work

`flaiAsk` and `shell` in `flaiover/src/lib/server/testing.ts` run the built flai with the caller's environment. `FLAI_CONFIG` there names the main checkout's `.flai-cache/config.json`, which `scripts/env.sh` sets, or the operator's `~/.flai/config.json` when flai serve's environment gives that. flai keeps its serve folder beside its configuration, so every write test records its runs in a file that real runs use.

- When `testing.ts` is loaded, make a temporary folder and point `process.env.FLAI_CONFIG` at a `config.json` in it, whatever the caller had set. vitest loads the module once per test file, so each file gets its own. Remove the folder when the file's tests end.
- Setting it on `process.env` keeps the tests that set `FLAI_CONFIG` themselves working: `writes.test.ts`, `lane.test.ts`, and `suites.test.ts` save the value, set their own, and put it back. It also reaches `stats.test.ts`, which starts flai by itself.
- Add `flaiover/src/lib/server/testing.test.ts`. It sets `FLAI_CONFIG` to a stand-in for the shared configuration in a temporary folder, loads `testing.ts` afresh, and makes a write on a copy of the fixture. It must fail on today's code.
- Look for any other flaiover test that starts flai without `testing.ts`, and give it the same.
- In `design/system/flaiover-dashboard.md`, in the **Tests.** item that describes `flaiAsk`, say that each test file has a configuration and serve folder of its own.

Fix it in `testing.ts`, not in `scripts/flaiover-test.sh` or `scripts/flaiover-unit.sh`: a run of vitest by hand must be isolated too, and one folder per run would still be shared by vitest's parallel workers.

It waits for no other task. It shares no file with T-4621, so the two can run together.

## Done when

- The new test finds the run's record in the serve folder `testing.ts` made, and no `serve` folder beside the stand-in configuration. It fails on the code before the change.
- The new test covers a refused write as well as one that is done, since both are recorded.
- A test that sets `FLAI_CONFIG` itself still has its own used.
- No temporary folder of `testing.ts` is left after a run.
- Every test file that imports `testing.ts` passes, and `flai test` passes on the changed paths.

## Notes
