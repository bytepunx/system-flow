---
id: T-4383
type: task
nature: feature
title: "Each action can be followed: the run record the ADR decides, kept by the host API for methods with no status, with its read and its event"
status: backlog
parent: S-1031
owner: alex
created: 2026-12-23T03:50:30Z
updated: 2026-12-23T03:50:30Z
transitions: []
stream: S-1031
tags: [cli]
touches: [flai/internal/hostapi/action_status.go, flai/internal/hostapi/action_status_test.go, flai/internal/hostapi/writes_run.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/guardreads_test.go]
after: [T-4380]
---
# T-4383 Each action can be followed: the run record the ADR decides, kept by the host API for methods with no status, with its read and its event

## Work

Criterion 4. It waits for T-4380, whose follow kind names the record.

- Today there is no generic job registry: `Request` (`flai/internal/hostapi/writes_run.go`, about line 150) stores detached writes by request id so a repeat is answered, not polled. Each kind keeps its own status (`resolve.status`, the image job, the ADR-0357 `kluster` and `checks` events in `flai/internal/serve/jobwatch.go`).
- Build what S-1030's ADR decides for methods with no status. If it is a generic run record: the host API writes one when it starts a run of such a method and ends it with an outcome; a read method (such as `action.status`, registered in `writes_host.go` beside `resolve.status`) serves it; and a change notifies the dashboard through `Client.Notify` (`flai/internal/channel/channel.go`), as `ResolveChanged` does.
- Add the read to the guard's read list test (`guardreads_test.go`).
- If the ADR decides otherwise, build what it decides and rewrite this task's touches to match.

## Done when

- Tests in `action_status_test.go` cover a run's start, its end with an outcome, and a read after the end, and that a method with its own status writes no record.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
