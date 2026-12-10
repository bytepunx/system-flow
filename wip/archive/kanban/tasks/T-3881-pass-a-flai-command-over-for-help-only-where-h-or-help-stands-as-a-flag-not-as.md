---
id: T-3881
type: task
nature: improvement
title: Pass a flai command over for help only where -h or --help stands as a flag, not as a flag's value
status: done
parent: S-0919
owner: alex
created: 2026-12-09T05:07:42Z
updated: 2026-12-09T23:45:56Z
transitions:
  - to: ready
    at: 2026-12-09T23:35:37Z
    by: agent-S-0919
  - to: in-progress
    at: 2026-12-09T23:35:38Z
    by: agent-S-0919
  - to: done
    at: 2026-12-09T23:45:56Z
    by: agent-S-0919
stream: S-0919
tags: [guard, security]
touches: [flai/internal/guard/guard_refusals.go, flai/internal/guard/authors.go, flai/internal/guard/guard_help_test.go]
after: [T-3876]
usage:
  source: log
  seconds: 618
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 11657
      cache_read: 1467691
      cache_write: 68870
      cost: 0.922
---
# T-3881 Pass a flai command over for help only where -h or --help stands as a flag, not as a flag's value

## Work

Build T-3876's ADR's remedy for the fourth form of I-0442. It waits for T-3876 because the ADR decides the rule this builds.

`refuse` in `flai/internal/guard/guard_refusals.go` and its twin in `flai/internal/guard/authors.go`, which applies ADR-0143's own-name rule, pass a flai command over when any of its arguments is `-h` or `--help`. pflag takes `-h` as the value of a flag that takes one, as in `flai block T-1 --reason -h`, so the command runs and the guard never judged it. Read the arguments as `FlaiCommand` reads them, with `flaiNoValue` and `takesNext`, and pass the command over only when `-h` or `--help` stands as a flag. Share one helper between the two files rather than two copies.

Write the cases in `flai/internal/guard/guard_help_test.go`: a refused flai command with `-h` or `--help` given as a flag's value, refused to a sub-agent and to the planner, and `--by alex --reason -h` refused under the own-name rule; a bare `flai move --help` and `flai move S-1 -h` still passing.

## Done when

- `flai move S-1 done --reason -h` is refused to a sub-agent and `flai thread reply TH-1 x --by alex --reason -h` to the planner, each by a test in `guard_help_test.go` that fails before the change.
- The guard package's tests pass with `flai test flai/internal/guard/guard_refusals.go flai/internal/guard/authors.go`.

## Notes
