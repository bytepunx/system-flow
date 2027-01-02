---
id: T-5044
type: task
nature: remediation
title: The tests of flai/cmd start without the session's CLAUDE_PROJECT_DIR, and a test reproduces the three failures
status: done
parent: S-1167
owner: alex
created: 2027-01-02T12:00:45Z
updated: 2027-01-02T12:32:58Z
transitions:
  - to: ready
    at: 2027-01-02T12:26:41Z
    by: agent-S-1167
  - to: in-progress
    at: 2027-01-02T12:26:42Z
    by: agent-S-1167
  - to: done
    at: 2027-01-02T12:32:58Z
    by: agent-S-1167
stream: S-1167
tags: [cli]
touches: [flai/cmd/cmd_test.go, flai/cmd/guard_test.go, flai/cmd/guard_roles_test.go, flai/cmd/guard_decides_test.go]
usage:
  source: log
  seconds: 376
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 8
      output: 1542
      cache_read: 1121681
      cache_write: 32169
      cost: 0.5126
    - model: claude-sonnet-5-6
      input: 12
      output: 5783
      cache_read: 139186
      cache_write: 60536
      cost: 0.2231
---
# T-5044 The tests of flai/cmd start without the session's CLAUDE_PROJECT_DIR, and a test reproduces the three failures

## Work

It waits for no task.

1. Write the test that reproduces the cause first, in `flai/cmd/guard_roles_test.go`. It runs the test binary again, as `flaiProcess` in `flai/cmd/mcp_http_test.go` does, with `-test.run` naming only these three tests and `CLAUDE_PROJECT_DIR` set to a project of its own that is none of theirs, and expects all three to pass:
   - `TestGuardLetsTheDelegateRunFlaiByTheProjectsScript`
   - `TestGuardHoldsTheDelegateToTheMainCheckoutsFile`
   - `TestMCPOverHTTPHoldsTheDelegateAsTheHookDoes`
2. See it fail for each of the three before the fix. If a project of the test's own does not make one of them fail, give it what this repository has that does, such as a `delegate.md`.
3. Add `CLAUDE_PROJECT_DIR` to `sessionEnv` in `flai/cmd/cmd_test.go`, and name the project the harness tells its hooks in the comment above it.
4. Take out the four lines that set the variable to empty, which `TestMain` now does: two in `guard_test.go`, one in `guard_roles_test.go`, and one in `guard_decides_test.go`. Leave each line that sets it to a project, since those tests are about the variable.

Change neither `flai/cmd/guard.go`, which reads the variable as it should, nor the MCP tool `test`.

## Done when

- [ ] The new test fails without the change to `sessionEnv`, and the narrative says which of the three failed in it.
- [ ] It passes with the change, and it also fails when the child process ran fewer than the three tests, so that a renamed or skipped one does not pass unseen.
- [ ] When the child process fails, the test's message gives its output.
- [ ] The short Go tests of `flai/cmd` pass with `CLAUDE_PROJECT_DIR` set to this repository's main checkout and with it unset.

## Notes
