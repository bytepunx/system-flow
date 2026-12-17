---
id: T-4216
type: task
nature: improvement
title: The host API runs a manual tier by name and lists the manual tiers with their schedule and last run
status: backlog
parent: S-0985
owner: alex
created: 2026-12-17T08:37:21Z
updated: 2026-12-17T12:48:36Z
transitions: []
stream: S-0985
tags: [flai, dashboard]
touches: [flai/cmd/test.go, flai/cmd/test_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/tests.go, flai/internal/hostapi/tests_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/guard.go, flaiover/src/lib/server/agent.ts, docs/users/flai-reference.md]
after: [T-4214]
---
# T-4216 The host API runs a manual tier by name and lists the manual tiers with their schedule and last run

## Work

Build ADR-0391 § 6. Add `flai test --manual --json` in `flai/cmd/test.go`: each manual tier with its name, suite, schedule (from T-4211's reader, empty when none), next time, whether a run is under way (`tierrun.Running`), and its last run's verdict, start, end, first findings, and log path (`tierrun.Last`); refused with paths, a tier, `--all`, or `--suite`. Regenerate `docs/users/flai-reference.md` with `make flai-reference`.

Give `test.run` a `tier` field: `testArgs` in `flai/internal/hostapi/writes_describe.go` then builds `flai test <tier>`, refused with `paths` or `all`. Gate it with `manual-tests` (`ActionManualTests`, T-4214) for a manual tier and `checks` for any other; the host spec's fixed `action` may need a per-call check, read from the manifest of the directory the run is in.

Add the read `tests.manual`, under no host action, in a new `flai/internal/hostapi/tests.go`, registered in `writes_host.go` beside `checks.status`: it answers `flai test --manual --json`. Add it to `guard.HostAPIReads` in `flai/internal/guard/guard.go` so `guardreads_test.go`'s `TestTheGuardsHostAPIReadsClassEveryMethod` passes, and to `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts` with an entry in `METHOD_RELEASES` naming the next flai release, as D-0612 says.

It waits for T-4214, whose host action gates a manual tier's run.

## Done when

- A test shows `flai test --manual --json` list each manual tier with its schedule, next time, and last run.
- A test shows `test.run` with a tier run `flai test <tier>`, refuse a tier with paths or `all`, and refuse a manual tier while `manual-tests` is off.
- A test shows `tests.manual` answer the listing.
- `TestTheGuardsHostAPIReadsClassEveryMethod` and the contract test against `agent.ts` pass.
- `flai test` passes on the paths changed, the `flaiover-flai` tier with them.

## Notes
