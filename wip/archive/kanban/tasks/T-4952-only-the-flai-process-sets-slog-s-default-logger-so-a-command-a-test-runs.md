---
id: T-4952
type: task
nature: remediation
title: Only the flai process sets slog's default logger, so a command a test runs leaves it alone, and tests hold both
status: done
parent: S-1145
owner: alex
created: 2027-01-02T09:01:54Z
updated: 2027-01-02T09:21:09Z
transitions:
  - to: ready
    at: 2027-01-02T09:05:05Z
    by: agent-S-1145
  - to: in-progress
    at: 2027-01-02T09:05:05Z
    by: agent-S-1145
  - to: done
    at: 2027-01-02T09:21:09Z
    by: agent-S-1145
stream: S-1145
tags: [cli, tests]
touches: [flai/cmd/root.go, flai/cmd/root_test.go]
usage:
  source: log
  seconds: 964
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 18
      output: 8991
      cache_read: 1822528
      cache_write: 179446
      cost: 1.98
---
# T-4952 Only the flai process sets slog's default logger, so a command a test runs leaves it alone, and tests hold both

## Work

`initLogger` in `flai/cmd/root.go` calls `slog.SetDefault(a.log)` for every command. In the tests, each command has its own `app`, whose logger writes to that test's own buffer. The last command to start owns the process's default logger, so a warning another test's command logs through `slog.Default()` goes to the wrong buffer, while that buffer's test reads it.

- See the race first. From `flai/`, run `go test -race ./cmd -run 'TestFormulaStopNamesTheRulesItSkips|TestDashboardPushKeyIsRetired' -count=50`, with a higher count or more of the package's tests if it does not show. Write what you saw in the narrative.
- Make setting the default logger the process's own act. Give `app` a field that says it is the process's app, have `Execute` alone set it, and have `initLogger` call `slog.SetDefault` only when it is set. `run`, which `runCLI` calls, and the apps the other test helpers make leave it unset.
- Make the app that `Execute` runs in a small function of its own, taking the two writers, so that a test can hold that the process's app has the field set.
- Keep the comment on why the packages with no logger of their own warn through the default (S-0181), and say there why a test's app does not set it (I-0634).
- Write the tests in a new file, `flai/cmd/root_test.go`. A test that sets the default logger must not call `t.Parallel()`, and must restore the logger with `t.Cleanup`.
- Change no package under `flai/internal`. They go on logging through `slog.Default()`.

Two tests of `flai/cmd` look for the warning on a skipped rule, `TestFormulaStopNamesTheRulesItSkips` and `TestAnAcceptanceNamesTheRulesItSkips`. Both read what `warnSkipped` logs through the app's own logger, so they should pass unchanged. If another test turns out to read a line logged through the default, have that test run the process's app, without `t.Parallel()`.

It waits for no task.

## Done when

- `slog.SetDefault` is called in `flai/cmd` only for the app `Execute` makes.
- A parallel test reproduces the cause with no need of a race: it runs a command through `runCLI` or `testRoot` on a project whose `board.md` names a rule flai lacks, and holds that `slog.Default()` is the same logger after it and that the command's own stderr does not hold the default logger's line. It fails with the `root.go` of before the fix.
- A test that is not parallel holds that the process's app still shows the operator what the packages log: run on a project with an item whose front matter has a field flai does not know, its stderr holds one `WARN` line with `component` `workitem` and that field in `fields`.
- The failure case is covered: a command line that fails before the command runs, such as an unknown flag, still logs exactly one fatal event to the app's own stderr, and leaves the default logger alone in a test's app.
- The command that showed the race before the fix passes after it, at the same count. The narrative records both runs, or says that the race did not show before the fix and at what count.
- From `flai/`, `go test ./cmd` passes without `-short`.
- `flai test` passes on the two files.

## Notes
