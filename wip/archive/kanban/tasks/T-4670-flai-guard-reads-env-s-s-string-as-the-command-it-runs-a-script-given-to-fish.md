---
id: T-4670
type: task
nature: improvement
title: flai guard reads env -S's string as the command it runs, a script given to fish, tcsh, or csh, and a program behind more wrappers
status: done
parent: S-1087
owner: alex
created: 2026-12-30T06:07:51Z
updated: 2026-12-30T06:30:57Z
transitions:
  - to: ready
    at: 2026-12-30T06:21:45Z
    by: agent-S-1087
  - to: in-progress
    at: 2026-12-30T06:21:46Z
    by: agent-S-1087
  - to: done
    at: 2026-12-30T06:30:57Z
    by: agent-S-1087
stream: S-1087
tags: [flai]
touches: [flai/internal/guard/guard_shell.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/writes.go, flai/internal/guard/authors.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_wrappers_test.go]
after: [T-4669]
usage:
  source: log
  seconds: 551
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 234
      output: 15243
      cache_read: 1235403
      cache_write: 53871
      cost: 0.9838
---
# T-4670 flai guard reads env -S's string as the command it runs, a script given to fish, tcsh, or csh, and a program behind more wrappers

## Work

It waits for T-4669, which settles what is refused when the string cannot be read.

- Split the string of `env -S` into words where `parse` builds a simple command, so that every rule that reads the line sees them: git, flai, npm, kluster, the author's name, and the files written. Read each form: `-S 'x y'`, `-S'x y'`, `-iS 'x y'`, `--split-string 'x y'`, and `--split-string='x y'`, with assignments inside the string and words after it.
- Take `fish`, `tcsh`, and `csh` as shells: their `-c` script, the file they are named, and what they are fed. `refuseIn` has its own list of shell names beside `shells`: keep one list.
- Add to `wrappers` the programs that run the command after their flags and that the guard takes for the program today: `setsid`, `ionice`, `chrt`, `taskset`, `doas`, and `flock`, each with its flags that take a value and its own operand.

Start with a test that shows `env -S 'git commit -m x'` passing today.

## Done when

- Tests show each `env -S` form refused where the command written plainly is: a `git commit` by a sub-agent, a `flai move S-0001 ready` by the planner, `FLAI_AGENT=alex` by a story's agent, and `cp a b` by a role
- A string whose program word is a variable the line does not set is refused under a role's rules, as an unread program is
- An empty string, and `-S` with no value, are read without a panic and refuse nothing
- `env -S 'ls -la'`, `env -i ls`, and `env` alone still pass
- `fish -c`, `tcsh -c`, and `csh -c` scripts are judged as `sh -c`'s, and a script file they name that is missing is refused under a role's rules
- `setsid cp a b` and `flock /tmp/l cp a b` are judged for `b`
- `flai test` passes on the package

## Notes
