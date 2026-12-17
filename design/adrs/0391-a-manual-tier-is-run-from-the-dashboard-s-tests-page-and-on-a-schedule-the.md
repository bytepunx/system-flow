---
id: ADR-0391
title: "A manual tier is run from the dashboard's Tests page and on a schedule the manifest's test_schedules holds and flai serve keeps, behind the manual-tests host action, and each run by name keeps its record under .flai-cache/tests"
status: accepted
date: 2026-12-17
supersedes: []
superseded_by: []
refines: [ADR-0385]
topics: [testing, dashboard]
---

# ADR-0391 A manual tier is run from the dashboard's Tests page and on a schedule the manifest's test_schedules holds and flai serve keeps, behind the manual-tests host action, and each run by name keeps its record under .flai-cache/tests

## Context

The `gateway` tier, `scripts/gateway-smoke.sh`, is the only check that `flai guard` and `permission_prompt` hold through a gateway. It spends on a provider's key, so it is a manual tier: it runs only by name, `flai test gateway`, never in a close-out, under `--all`, or in the merge queue's batch (S-0548). The `race` tier is manual too.

Today a manual tier runs only in a shell. [docs/operators/index.md](../../docs/operators/index.md) gives a cron line and a systemd user timer to write by hand, since flai keeps no schedule for it, and no page runs one. [I-0493](../issues/I-0493-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md) records that as a gap under [ADR-0385](0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md). The dashboard already schedules the planner, the analyzer, the curator, and formulas, which spend too.

What flai has to build on:

- `tests:` in `system-flow.yaml` is a list of tiers, and `flai manifest set tests=` writes it whole. `roles:` is a map keyed by name, and `roles.<name>.schedule` is a setting `flai manifest set` and the dashboard's `settings.manifest` write reach one key at a time.
- `cron.Parse` reads a five-field cron expression in UTC or `daily`, as `analysis.schedule` and a formula's `schedule` take, and `Schedule.Next` gives the next time after a given one.
- `flai serve`'s formula scheduler runs a command each time a schedule comes round, behind the `formula` host action. Its cadence is kept in memory, so a time missed while `flai serve` was down is not made up.
- The `checks` host action gates the host API's `test.run` and `checks.run`, the merge queue's checks, and the kluster checks. Its text says it runs the test tiers the manifest declares.
- `test.run` takes paths or `all`, never a tier's name. `flai test <tier> --json` prints the run's result and keeps nothing.
- `flai serve` opens one thread to the operator on `system-flow.yaml` for a failure that recurs, such as a story's checks run, and resolves it when the failure clears.

## Decision

**A manual tier is run from the dashboard's Ops › Tests page and on a schedule the manifest's `test_schedules` map holds and `flai serve` keeps, behind a host action of its own, `manual-tests`, and every run of a manual tier by name keeps its record under `.flai-cache/tests/<tier>/`.**

1. **The key.** `test_schedules` is a top-level map in `system-flow.yaml` from a manual tier's name to its schedule, a five-field cron expression in UTC or `daily`, read by `cron.Parse`. `flai manifest set test_schedules.<tier>=<schedule>` writes one entry, and the dashboard's `settings.manifest` write takes the same key, as `roles.<name>.schedule` is written. An empty value removes the entry. `flai check` reports `manifest.tests` for an entry whose tier is not in `tests:`, whose tier is not `manual`, or whose schedule does not parse. A tier with no entry runs only when it is asked for.
2. **The record.** `flai test <tier>`, given a manual tier by name, keeps its run under `.flai-cache/tests/<tier>/` in the checkout it runs in: `last.json`, the `flai test --json` result with the run's start and end, and `last.log`, the whole output of the tier's command. Each run replaces both. A run takes `.flai-cache/tests/<tier>/lock` for its length, and a second run of the tier while one holds it is refused, naming the run under way. A run from a shell, from `flai serve`'s schedule, or from the dashboard keeps the same record, so the page shows the last run whoever started it.
3. **The scheduler.** At each look, while `manual-tests` is on for the project, `flai serve` reads `test_schedules` from the main checkout's manifest. A tier is due when the schedule's next time after its last run's start is past, or, with no record, its next time after `flai serve` first read the entry. Then `flai serve` runs `flai test <tier> --json` in the main checkout, in its own environment, one run of a tier at a time, and journals it as it journals a formula's run. Because the record is on disk, a time missed while `flai serve` was down comes round once when it starts again, and never more than once.
4. **The notice.** When a scheduled run fails, `flai serve` opens one thread to the operator on `system-flow.yaml` naming the tier, its first findings, and the log. It adds no second thread while that one is open, and resolves it when a later run of the tier passes, whoever started that run.
5. **The gate.** `manual-tests` is a host action of its own, off by default: it lets `flai serve` run a manual tier on its schedule and the host API run one when the dashboard asks. A tier that is not manual stays under `checks`. The Features page turns it on and off with the other host actions.
6. **The host API.** `test.run` takes `tier`, a tier's name, and runs `flai test <tier>`; it is refused with `paths` or `all`, as `flai test <tier>` refuses them. It is gated by `manual-tests` for a manual tier and by `checks` for any other. A new read, `tests.manual`, under no host action, answers `flai test --manual --json`: each manual tier with its suite, its schedule, its next time, whether a run is under way, and its last run's verdict, start, end, first findings, and log path.
7. **The page.** The dashboard's Ops › Tests page lists the manual tiers with that read. It runs one now through `test.run` and shows the run when it ends, shows each tier's last run, and sets or clears a tier's schedule through the `settings.manifest` write. While `manual-tests` is off it says so, and names what a run of the `gateway` tier spends.
8. **The keys.** A provider's key stays in the environment `flai serve` runs in, as [docs/operators/index.md](../../docs/operators/index.md) § What you still do in a shell already keeps it with its reason ([ADR-0369](0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)). A scheduled run and a run from the page get that environment. A gateway whose variables are unset is skipped, as `scripts/gateway-smoke.sh` skips it today, so a run with no key spends nothing.

## Consequences

- Scheduling the gateway checks, and running them or the `race` tier, leaves the shell. The cron line and the systemd timer go from the operators guide, and the step's row goes from its list of what stays in a shell.
- A project with `checks` on runs nothing paid until the operator turns `manual-tests` on.
- `flai test <tier>` now writes under `.flai-cache` for a manual tier. A tier that is not manual, and a run for paths, keep nothing, as before.
- The dashboard needs a flai that knows `tests.manual` and `test.run`'s `tier`; an older flai answers the page that it lacks them.
- A missed time is made up once on the next start of `flai serve`, unlike a formula's, since the last run is on disk.

## Alternatives considered

- **A `schedule` field on the tier.** It keeps the schedule beside the tier, but `flai manifest set tests=` writes the list whole, so the dashboard would rewrite every tier to change one time, and the settings catalog has no key per list entry.
- **`tests.<name>.schedule`.** It reads well but collides with `tests:`, which is a list, not a map.
- **The `checks` host action as the gate.** `checks` also gates the merge queue's checks and every story's checks run, so turning it on would turn paid runs on for every project that has checks on.
- **The record written by `flai serve` alone.** A run from a shell or from the dashboard would then not show on the page, and a hand run would not count as the last run, so the schedule could spend again soon after it.
- **A cadence in memory, as a formula's.** A weekly paid check missed while `flai serve` was down would wait a week more, and the operator would not know it had.
- **A thread for every failed run.** The operator would get a new thread each week while a key stays out of credit; one open thread names the failure until a run passes.
