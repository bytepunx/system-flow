---
id: T-3935
type: task
nature: remediation
title: ci-pins.sh fails when the agent images' Go differs from the Go flai/go.mod builds with
status: done
parent: S-0924
owner: alex
created: 2026-12-10T02:36:53Z
updated: 2026-12-10T04:13:31Z
transitions:
  - to: ready
    at: 2026-12-10T04:12:49Z
    by: agent-S-0924
  - to: in-progress
    at: 2026-12-10T04:12:49Z
    by: agent-S-0924
  - to: done
    at: 2026-12-10T04:13:31Z
    by: agent-S-0924
stream: S-0924
tags: [cli, security]
touches: [scripts/ci-pins.sh, scripts/ci-pins-test.sh]
after: [T-3929, T-3931, T-3934]
usage:
  source: log
  seconds: 42
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 4699
      cache_read: 1354229
      cache_write: 48334
      cost: 0.7188
---
# T-3935 ci-pins.sh fails when the agent images' Go differs from the Go flai/go.mod builds with

## Work

I-0460's Go moved in one place and not the others, so the agent's Go, the release's, and the scan's can drift apart again. Add a rule to `scripts/ci-pins.sh`: the version `flai/go.mod` builds with (its `toolchain` line, else its `go` line), each `ARG GO_VERSION` default in `flai/images/*/Dockerfile`, and `system-flow.yaml`'s `agent.image.args.GO_VERSION` when it is set must be the same. Print one `<path>:<line>: <reason>` finding for each that differs, as the script's other rules do, and describe the rule in its header comment.

Extend `scripts/ci-pins-test.sh` with a case: `ci-pins.sh` passes this repository and fails a copy whose Dockerfile, or whose manifest, names Go 1.26.0 while `flai/go.mod` names go1.26.12. That copy is I-0460 as it was found.

It waits for T-3929, T-3931, and T-3934, because it reads the three versions they write: until all three agree, the new rule fails this repository.

## Done when

- `scripts/ci-pins.sh` passes this repository and names each file whose Go differs in a copy that differs.
- `scripts/ci-pins-test.sh` passes, with the new case.
- `flai test scripts/ci-pins.sh scripts/ci-pins-test.sh` passes, ShellCheck included.

## Notes
