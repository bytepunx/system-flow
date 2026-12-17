---
id: T-4216
type: task
nature: improvement
title: The host API runs a manual tier by name and lists the manual tiers with their schedule and last run
status: backlog
parent: S-0985
owner: alex
created: 2026-12-17T08:37:21Z
updated: 2026-12-17T08:37:21Z
transitions: []
stream: S-0985
tags: [flai, dashboard]
touches: [flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/tests.go, flai/internal/hostapi/tests_test.go, flai/internal/hostapi/guardreads_test.go, flaiover/src/lib/server/agent.ts]
after: [T-4214]
---
# T-4216 The host API runs a manual tier by name and lists the manual tiers with their schedule and last run

## Work

Give `test.run` a `tier` field: `testArgs` in `flai/internal/hostapi/writes_describe.go` then builds `flai test <tier>`, refused with `paths` or `all`, as `namedTier` in `flai/cmd/test.go` refuses them. A manual tier run this way keeps its record where a scheduled run does, through what T-4214 exports, so that the page shows the last run whoever started it. Gate it as the ADR says: the scheduled tier's host action for a manual tier, `checks` for the rest.

Add a read in a new `flai/internal/hostapi/tests.go`, registered in `writes_host.go` beside `checks.status`: each manual tier with its schedule, its next time, and its last run's verdict, time, first findings, and log path. Add it to `guardreads_test.go` as a read and to `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts`, with an entry in `METHOD_RELEASES`, as D-0612 says.

It waits for T-4214, whose record of a run this read answers.

## Done when

- A test shows `test.run` with a tier run `flai test <tier>`, and refuse a tier with paths or `all`.
- A test shows the read answer each manual tier with its schedule, next time, and last run.
- `TestTheGuardsHostAPIReadsClassEveryMethod` and the contract test against `agent.ts` pass.
- `flai test` passes on the paths changed, the `flaiover-flai` tier with them.

## Notes
