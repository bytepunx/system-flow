---
id: T-4993
type: task
nature: remediation
title: The kluster and close-out request tests that expect an answer give flai serve's stand-in 30 seconds to take the request, and the stand-in ends with its test
status: in-progress
parent: S-1152
owner: alex
created: 2027-01-02T10:54:04Z
updated: 2027-01-02T11:14:15Z
transitions:
  - to: ready
    at: 2027-01-02T11:14:15Z
    by: agent-S-1152
  - to: in-progress
    at: 2027-01-02T11:14:15Z
    by: agent-S-1152
stream: S-1152
tags: [flai, tests]
touches: [flai/internal/kluster/request_test.go, flai/internal/closeout/closeout_test.go]
---
# T-4993 The kluster and close-out request tests that expect an answer give flai serve's stand-in 30 seconds to take the request, and the stand-in ends with its test

## Work

Both test files share one wait, `quick`, between two kinds of test: those where nobody takes the request, which need a short wait, and those where a goroutine stands in for flai serve, which fail when the host does not run that goroutine within 50ms.

- Write the reproducing test first, in each package: a stand-in that looks for the request only after 200ms is still answered. Run it against `quick` and see it fail with the words "did not take the request", as in I-0632.
- Add a second wait to each file for the tests that expect an answer: `Take` and `Answer` 30 seconds, `Poll` 5ms, as `shortWait` in `flai/internal/serve/forgemerge_test.go` has for the same reason. A test returns as soon as the answer is there, so it takes no longer on a quiet host.
- Use it in each test that starts a stand-in and asks with `quick`. In `request_test.go` these are `TestAskAnswersTheJobFlaiServeQueues`, `TestAskAsksForAChecksRun`, `TestAskAnswersAJobAlreadyQueued`, `TestAskAnswersARefusal`, `TestKlusterRefActARefusalCarriesItsActionsToTheAsker`, `TestAskAnswersAHeldRequestWhichIsNotRefused`, and `TestAskThroughAStorysAgentFolder`. In `closeout_test.go` these are `TestAskAnswersTheJobFlaiServeStarts` and `TestAskAnswersARefusalsActions`.
- Keep `quick` at 50ms for the tests where nobody takes the request. Two of them compare the error's words, which name 50ms. Say in each wait's comment which tests it is for.
- Make the two stand-ins, `serveIn` and `take`, look for the request until their test ends rather than for five seconds, and wait for the goroutine in a `t.Cleanup`. Today a stand-in can give up before a slow asker writes its request. It can also report on a test that has ended, which panics the test binary. `standIn` in `flai/internal/mcpserver/kluster_test.go` shows the shape, and D-0844 gives the reason.
- Change no file outside the two test files. `Ask` gives flai serve 10 seconds in use, so the product does not have this fault.

It waits for no task.

## Done when

- In both packages, a test whose stand-in starts looking after 200ms passes, and was seen to fail with the 50ms wait.
- No test in either file that expects an answer asks with a 50ms `Take`.
- The failure cases keep their tests: a request nobody takes is withdrawn within the short wait, with the same words as before, and a stand-in whose request never comes stops when its test ends.
- `go test -race -count=20 ./internal/kluster ./internal/closeout` passes in `flai/`, and passes again while the host is kept busy, for example by the integration suite running beside it. The task's Notes give the load average seen.
- `flai test` passes on the two files.

## Notes
