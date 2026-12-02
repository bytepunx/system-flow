---
id: T-3696
type: task
nature: remediation
title: TestKlusterEnvQuotesForTheShell runs zsh without the host's startup files
status: done
parent: S-0866
owner: alex
created: 2026-12-02T20:03:03Z
updated: 2026-12-02T20:09:01Z
transitions:
  - to: ready
    at: 2026-12-02T20:03:09Z
    by: agent-S-0866
  - to: in-progress
    at: 2026-12-02T20:03:09Z
    by: agent-S-0866
  - to: done
    at: 2026-12-02T20:09:01Z
    by: agent-S-0866
stream: S-0866
tags: []
touches: [flai/cmd/kluster_test.go]
usage:
  source: log
  seconds: 352
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 3591
      cache_read: 1137805
      cache_write: 23412
      cost: 0.4409
---
# T-3696 TestKlusterEnvQuotesForTheShell runs zsh without the host's startup files

## Work

`flai test` on T-3692's paths selects `./cmd`, where `TestKlusterEnvQuotesForTheShell` in `flai/cmd/kluster_test.go` fails on this host: `zsh -c` reads the operator's `~/.zshenv`, which now prints terminal escape codes (`\x1b[<u\x1b[>4;0m`) before the test's output. The test checks the quoting `shellQuote` writes, not the operator's startup files, so it runs zsh with `-f`, which reads none of them. A five-minute fix found while working S-0866, so a task of it (`work-management.md`). It touches no path another task of S-0866 touches and waits for none.

## Done when

- The test runs `zsh -f -c`, and passes on this host with `flai test` on the file.

## Notes
