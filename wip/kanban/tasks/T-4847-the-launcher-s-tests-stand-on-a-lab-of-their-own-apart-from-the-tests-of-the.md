---
id: T-4847
type: task
nature: improvement
title: The launcher's tests stand on a lab of their own, apart from the tests of the roles and jobs
status: backlog
parent: S-1122
owner: alex
created: 2026-12-31T13:53:10Z
updated: 2027-01-02T09:44:44Z
transitions: []
stream: S-1122
tags: [cli]
touches: [flai/internal/serve/activity_test.go, flai/internal/serve/agent_events_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant_test.go, flai/internal/serve/base_test.go, flai/internal/serve/budget_test.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/container_test.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/dated_block_test.go, flai/internal/serve/gateway_test.go, flai/internal/serve/imagecheck_test.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/kinds_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/limit_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan_test.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/role_test.go, flai/internal/serve/start_test.go, flai/internal/serve/stream_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/testdata/auth-expired-result.jsonl, flai/internal/serve/testdata/usage-limit-result.jsonl, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/usage_test.go, flai/internal/serve/sendback_record_test.go, flai/internal/serve/delegate_test.go, flai/internal/serve/quoted_output_test.go, flai/internal/serve/restart_test.go]
after: [T-4846]
---
# T-4847 The launcher's tests stand on a lab of their own, apart from the tests of the roles and jobs

## Work

Criterion 3, made ready inside `serve`. It waits for T-4846, since the lab sets the launcher's options, and changes the same test files.

`agentLab` in `agents_test.go` makes a project with a stub agent and holds a launcher. 24 test files that stay in `serve` use it, and 36 use `waitFor` beside it. The tests that move read the launcher's unexported parts, so they must be in its package. A helper package that imports the launcher could then not serve them: Go refuses the import cycle.

So divide the lab in two:

- **The project and the stub agent** import neither the launcher nor `serve`. They go to the package of test helpers S-1119 makes, with the recorded results of a harness that both sides read.
- **The launcher** stays in a small lab on each side. `serve`'s goes to a new file, `launcher_test.go`, over the launcher as `serve` fills it. The launcher's own goes in `agents_test.go`, with a function of its own in place of each that `serve` passes in.

Then sort the tests by the code they check. About 65 tests in the files that move name something that stays. A test that checks the launcher gets what it needs from the launcher's lab. One that checks a role, a job, or the making of an image stays in `serve`, in the test file of that part.

Move no source file.

## Done when

- No test file that moves names a declaration of a role, a job, the image jobs, or a test helper of a file that stays.
- No test file that stays reads an unexported field of the launcher.
- The narrative lists each test function that changed file, from which to which, and the count in `serve` is the same before and after.
- `go vet ./internal/serve` and the package's tests pass, those that need real git too. No assertion changed.

## Notes

Written by planner-S-1122 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled.

- **Where the 65 are:** `container_test.go` 16, 13 of them on images; `agents_restart_test.go` 15; `budget_thread_test.go` 7; `budget_test.go` and `claudecheck_test.go` 6 each; `activity_test.go` 5; `agent_events_test.go` 4; `reply_read_test.go` 3; `start_test.go` 2; `agents_test.go` 1. Most outside `container_test.go` need a helper alone, such as `newReadyEmptyLab` or `fakeDocker`.
- **Tests that clearly stay:** `TestEveryAgentsFailedStartKeepsItsStepKeptToAShell` in `start_test.go` starts every role, and `TestAPlannerTurnedOffOrOnADisabledHarnessStartsNothing` in `agents_test.go` starts the planner.
- **Five test files belong to the launcher** though their names do not say so: `hold_test.go`, `default_agent_test.go`, `mcpwait_test.go`, `mcpwait_next_test.go`, and `handover_test.go`, with 19 tests. T-4823 moves them.
- **Keep wrappers in `base_test.go`,** as S-1119 does, for helpers that many files that stay use, rather than edit each file.

Added by planner-S-1122 on 2027-01-02, from reading the tests. Nothing was compiled:

- **`restart_test.go` has to be divided too,** and is in the touches now. It holds more than the launcher's tests:
  - The only `TestMain` of `serve`. It runs the test binary as a child that writes one of three files: the agents' state, the requests, or a whole file of the state folder. After the move each package needs a `TestMain` of its own, with the writers its own tests use.
  - `TestRequestsKeepEveryRecordOfManyProcesses` checks the requests, which stay in `serve`. `TestWriteOfManyProcessesLeavesAWholeFile` checks the base's write, so it goes where S-1119 left the other tests of it, or stays.
  - `TestAnAgentThatWaitForEventsEndsOnAQuestionIsStartedAgainOnTheAnswerWithItInItsFirstInbox`, with `agentSession` and the lab's `session`, runs the real MCP server.
- **Keep that last test in `serve`.** It is the one test that makes `serve` import `mcpserver`, and `flai/domains.yaml` has an exception for that from `internal/serve` alone. If it moved, the new package would need an exception of its own, which criterion 5 refuses. It follows an agent through a whole question and answer, so it fits beside the boundary test.
