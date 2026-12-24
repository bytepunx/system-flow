---
id: T-4383
type: task
nature: feature
title: "Each action can be followed: the run record the ADR decides, kept by the host API for methods with no status, with its read and its event"
status: done
parent: S-1031
owner: alex
created: 2026-12-23T03:50:30Z
updated: 2026-12-24T05:12:44Z
transitions:
  - to: ready
    at: 2026-12-24T04:42:58Z
    by: agent-S-1031
  - to: in-progress
    at: 2026-12-24T04:42:58Z
    by: agent-S-1031
  - to: done
    at: 2026-12-24T05:12:44Z
    by: agent-S-1031
stream: S-1031
tags: [cli]
touches: [flai/internal/hostapi/run_status.go, flai/internal/hostapi/run_status_test.go, flai/internal/hostapi/writes_run.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_host.go, flai/internal/guard/guard_tables.go, flai/internal/serve/serve.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts]
after: [T-4380]
usage:
  source: log
  seconds: 1786
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1013
      output: 29174
      cache_read: 7252667
      cache_write: 224282
      cost: 3.423
---
# T-4383 Each action can be followed: the run record the ADR decides, kept by the host API for methods with no status, with its read and its event

## Work

Criterion 4. It waits for T-4380, whose follow vocabulary names the kinds.

ADR-0402 § 5 decides the run record: it is the request store (`Request`, `Requests` in `writes_run.go`) and the host action journal, not a new store.

- In `methodsFrom` (`writes_methods.go`), every write records a run as begun, by its project and `request_id`, before it acts, with its method and start time, and records its end with the journal's outcome (`done`, `failed`, `refused`, `disabled`) and detail when it ends. A detached write's existing record and repeat behaviour stay as they are.
- `run.status`, a read under no host action, takes `{request_id}` and answers `{request_id, method, state, started, ended, outcome, detail, link}`; `state` is `running` or `ended`. A request_id with no record is NotFound. Register it beside `resolve.status` in `writes_host.go`, in `run_status.go`.
- flai serve sends a `run` notification, `{project, request_id, state}`, as the record begins and as it ends: a `Notify` on `Host` (`writes_actions.go`) that serve wires to its channel client (`serve.go`), nil-safe in tests.
- Add `run.status` to the guard's read list (`guard_tables.go`) and its test (`guardreads_test.go`).

## Done when

- Tests in `run_status_test.go` cover a run's start (state running, notification sent), its end with an outcome (state ended, notification sent), a read after the end, and a request_id with no record.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Revised by agent-S-1031 to ADR-0402 § 5: the read is `run.status` and the event `run`, so the files are named `run_status`; touches widened to `methodsFrom`, `Host`, serve's wiring, and the guard's read list.
