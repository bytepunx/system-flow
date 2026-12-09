---
id: T-3810
type: task
nature: remediation
title: Show the namespaces kept from review apart in flai kluster deployments and the kluster.deployments host method
status: done
parent: S-0896
owner: alex
created: 2026-12-09T00:33:07Z
updated: 2026-12-09T05:41:20Z
transitions:
  - to: ready
    at: 2026-12-09T05:20:00Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T05:20:01Z
    by: system-flow
  - to: done
    at: 2026-12-09T05:41:20Z
    by: agent-S-0896
stream: S-0896
tags: [kluster, cli, hostapi, go]
touches: [flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, docs/users/flai-reference.md]
after: [T-3806]
usage:
  source: log
  seconds: 1279
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 378
      output: 14012
      cache_read: 3059869
      cache_write: 159709
      cost: 1.8449
---
# T-3810 Show the namespaces kept from review apart in flai kluster deployments and the kluster.deployments host method

## Work

`flai kluster deployments` in `flai/cmd/kluster.go` and `kluster.deployments` in `flai/internal/hostapi/kluster.go` both call `kluster.List`. Give each the `ListOptions` T-3806 added, from the story's transitions, so both count as flai serve does. Pass the project's workflow in `ListOptions` too, as flai serve does. Today both count against the baseline's columns, so for a project with its own workflow their count could disagree with the refusal. The `story namespaces live` line counts only the namespaces that count. It names the kept ones after it, in the form T-3803's ADR gives. `--json` and the host method's answer carry the kept field, empty when there is none.

Waits for T-3806, whose `ListOptions` and `Listing` fields it fills and reads. It runs beside T-3809, the serve task: they share no path.

## Done when

- A test of `flai kluster deployments` with a story sent back from review holding its namespace prints it as kept and counts it out of the live count.
- A test of `kluster.deployments` gives the kept field and the same count.
- `flai test` on the changed paths passes, the `flaiover-flai` tier included.

## Notes
