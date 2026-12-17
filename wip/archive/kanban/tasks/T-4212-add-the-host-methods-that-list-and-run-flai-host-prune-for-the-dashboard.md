---
id: T-4212
type: task
nature: improvement
title: Add the host methods that list and run flai host prune for the dashboard
status: done
parent: S-0983
owner: alex
created: 2026-12-17T08:36:59Z
updated: 2026-12-17T17:09:27Z
transitions:
  - to: ready
    at: 2026-12-17T16:57:42Z
    by: agent-S-0983
  - to: in-progress
    at: 2026-12-17T16:57:42Z
    by: agent-S-0983
  - to: done
    at: 2026-12-17T17:09:27Z
    by: agent-S-0983
stream: S-0983
tags: [cli, dashboard]
touches: [flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_actions.go, flaiover/src/lib/server/agent.ts]
after: [T-4208]
usage:
  source: log
  seconds: 705
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 47
      output: 17713
      cache_read: 2715642
      cache_write: 118463
      cost: 1.5825
---
# T-4212 Add the host methods that list and run flai host prune for the dashboard

## Work

Give the dashboard the command T-4208 builds, as `dashboard.*` and `host.*` reach theirs in `flai/internal/hostapi/writes_host.go`. It waits for T-4208, whose command and `--json` shape the methods run.

- A read, proposed as `prune.get`, that runs `flai host prune --dry-run --json` under no host action.
- A write, proposed as `prune.run`, that runs `flai host prune --json` under the host action T-4207's ADR names, with a describe line in `writes_describe.go` for the board's log.
- Tests: the read runs the dry run, the write is refused while its action is off and runs the command while it is on, and `guardreads_test.go` lists the read as digest D-0612 asks for a new method.

## Done when

- The two methods run the command as the ADR says, and the write is refused while its host action is off, as the tests show.
- `flai test` passes on the changed paths.

## Notes
