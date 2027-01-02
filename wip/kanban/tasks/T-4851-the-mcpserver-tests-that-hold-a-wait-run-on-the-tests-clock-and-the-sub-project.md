---
id: T-4851
type: task
nature: improvement
title: The mcpserver tests that hold a wait run on the tests' clock, and the sub-project tests build flai once
status: backlog
parent: S-1125
owner: alex
created: 2026-12-31T14:32:10Z
updated: 2027-01-02T09:54:30Z
transitions: []
stream: S-1125
tags: [cli]
touches: [flai/internal/mcpserver/timing_test.go, flai/internal/mcpserver/work_test.go, flai/internal/mcpserver/folder_test.go, flai/internal/mcpserver/messages_test.go, flai/internal/mcpserver/inbox_test.go, flai/internal/mcpserver/orchestrator_threads_test.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/subproject_test.go]
---
# T-4851 The mcpserver tests that hold a wait run on the tests' clock, and the sub-project tests build flai once

## Work

Criterion 2. It waits for nothing. It changes test files only.

Many tests call `wait_for_work` or `wait_for_events` with `timeout_seconds: 1` or `2`, or a helper such as `held(t, 1)`, to check that nothing is answered yet. Each then sleeps for that time. Give those tests the clock that `newDeadlines` in `timing_test.go` already gives others through `Options.After`: wait until the deadline is armed, move the clock on, and read the answer.

Leave a test on real time where real time is what it checks, such as the progress notifications of a held wait, and say so in its comment.

The tests that build flai with `go build`, two of `subproject_edit` in November and three by the count of S-1117, each build it anew. Build it once for the package and share it.

Take the times before and after from `go test -json -short -count=1` on the package, run as the `go-test` tier in `system-flow.yaml` runs it, and log both in the narrative.

## Done when

- No test of `mcpserver` sleeps for a wait's whole timeout, save those whose comment says why.
- Each changed test still checks what it did. A wait with nothing to answer still answers `timed_out` with what it waits for, and not before its deadline.
- A wait that is never armed or never answers fails its test within seconds, with a message that names the tool, and does not hang.
- A truncated or half-written item during a held wait still leaves it waiting.
- A failed build of flai fails each test that needs it, with the build's output.
- The package's tests pass with `-short`, without it, and with `-race`, and the narrative has the two times.

## Notes

- Measured by planner-S-1125 in eight whole runs of 15 and 16 November. The tests that `-short` runs took 55 s in all, summed test by test. 16 of them that hold a wait took 22 s, and the two that build flai 4.5 s.
- The poll interval in the tests is 20 ms of real time. It is short enough to stay.

Added by planner-S-1125 on 2027-01-02, from the code of that day:

- **Two tests build flai, not three.** Only `builtFlai` in `subproject_test.go` runs `go build`, and two tests call it. The built file has to outlive the test that builds it, so a test's own `t.TempDir` is no place for it. `TestMain` in `server_test.go` already removes a folder of the package's at its end.
- **Some short waits stay on real time.** `orchestrator_threads_test.go` and `work_test.go` look for 600 ms that nothing is answered, and `server_test.go` sleeps for 300 ms. They check that real polls find nothing, and the tests' clock moves the deadline but not the polls. Their comments have to say so, as criterion 2 asks.
- **The fixtures keep `MaxWait` at 3 s and `holdLong` at 30 s.** A test given the clock no longer waits for either, so leave them as they are for the others.
