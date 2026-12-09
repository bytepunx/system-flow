---
id: T-3798
type: task
nature: remediation
title: "TestKlusterEnvQuotesForTheShell runs its zsh against a ~/.zshenv that prints terminal escapes, and passes"
status: done
parent: S-0899
owner: alex
created: 2026-12-09T00:31:54Z
updated: 2026-12-09T00:55:49Z
transitions:
  - to: ready
    at: 2026-12-09T00:40:34Z
    by: agent-S-0899
  - to: in-progress
    at: 2026-12-09T00:40:34Z
    by: agent-S-0899
  - to: done
    at: 2026-12-09T00:55:49Z
    by: agent-S-0899
stream: S-0899
tags: [test, kluster]
touches: [flai/cmd/kluster_test.go]
usage:
  source: log
  seconds: 915
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 17
      output: 1761
      cache_read: 1800253
      cache_write: 34692
      cost: 0.6729
---
# T-3798 TestKlusterEnvQuotesForTheShell runs its zsh against a ~/.zshenv that prints terminal escapes, and passes

## Work

The fix I-0439 needs is on main already: T-3696 (S-0866, commit 9c9ce624a) runs the test's zsh with `-f`, so it reads none of the host's startup files. What the story still lacks is a test that reproduces the cause, so that dropping `-f` fails on every host, not only on one whose `~/.zshenv` prints.

In `flai/cmd/kluster_test.go`, make the zsh case of `TestKlusterEnvQuotesForTheShell` run with `ZDOTDIR` set to a `t.TempDir()` holding a `.zshenv` that prints the escapes I-0439 names (`\x1b[<u\x1b[>4;0m`) to standard output, and `HOME` set to the same folder, through the command's `Env`. Leave the sh case and the quoting it checks as they are. Before closing the task, remove `-f` by hand once and see the test fail on the printed escapes, then put it back; say in the task's Notes that you saw it fail.

grep found no other `exec.Command` of `zsh` or `bash` under `flai/` (2026-12-09); the `sh -c` calls read no startup file when not interactive. If you find one that does, give it the same treatment in this task and widen its touches.

This task waits for none: it is the first layer.

## Done when

- The zsh case of `TestKlusterEnvQuotesForTheShell` runs against a `.zshenv` that prints terminal escapes and passes.
- With `-f` removed, the test fails on those escapes, as the task's Notes record.
- `flai test` on `flai/cmd/kluster_test.go` passes.

## Notes

- 2026-12-09: with `-f` removed by hand, `flai test flai/cmd/kluster_test.go` failed at the go-test tier: `TestKlusterEnvQuotesForTheShell` reported `zsh reads '' back as "": <nil> "\x1b[<u\x1b[>4;0m"`, the escapes the test's `.zshenv` prints. With `-f` put back, every tier passed (gofmt, vet, golangci-lint, go-test).
