---
id: T-4454
type: task
nature: improvement
title: A vitest test fails on a command in flaiover's operator-facing text that has no action and no shell-list row
status: done
parent: S-1047
owner: alex
created: 2026-12-23T04:03:06Z
updated: 2026-12-25T08:27:02Z
transitions:
  - to: ready
    at: 2026-12-25T07:00:14Z
    by: agent-S-1047
  - to: in-progress
    at: 2026-12-25T07:00:18Z
    by: agent-S-1047
  - to: done
    at: 2026-12-25T08:27:02Z
    by: agent-S-1047
stream: S-1047
tags: [dashboard]
touches: [flaiover/src/lib/no-host-commands.test.ts]
after: [T-4550, T-4455]
usage:
  source: log
  seconds: 5204
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 134
      output: 73869
      cache_read: 10277671
      cache_write: 673259
      cost: 7.2484
  strategic:
    - kind: orchestrator
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 10
          cache_read: 26768
          cache_write: 1376
          cost: 0.0106
---
# T-4454 A vitest test fails on a command in flaiover's operator-facing text that has no action and no shell-list row

## Work

Criteria 2 and 3, flaiover's side. It waits for nothing in this story.

- Scan `flaiover/src`'s `.svelte` and `.ts` files, leaving out tests, as `lib/server/no-project-files.test.ts` scans its files. Find text that names a `flai`, `git`, or `sudo` command for the operator.
- Pass it when it is a step the operators guide's shell list names (read from `docs/operators/index.md`), when it is built through `flaiover/src/lib/actions.ts` (ADR-0402 § 2), or when the component draws it beside `Actions.svelte`, `HostActionNotice.svelte`, `UpgradeNotice.svelte`, or `Refusal.svelte`.
- Report each failure with its file, line, and command. Add a fixture that fails.

## Done when

- The test passes on the branch and fails on its fixture.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Work revised by planner-S-1047 as TH-1593 approved: text built through `flaiover/src/lib/actions.ts` passes too.
