---
id: T-3887
type: task
nature: improvement
title: Read a script piped, redirected, or named to a shell, and refuse one flai guard cannot read under a role's rules
status: done
parent: S-0919
owner: alex
created: 2026-12-09T05:08:04Z
updated: 2026-12-10T00:34:33Z
transitions:
  - to: ready
    at: 2026-12-10T00:12:19Z
    by: agent-S-0919
  - to: in-progress
    at: 2026-12-10T00:12:20Z
    by: agent-S-0919
  - to: done
    at: 2026-12-10T00:34:33Z
    by: agent-S-0919
stream: S-0919
tags: [guard, security]
touches: [flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_shell.go, flai/internal/guard/guard.go, flai/internal/guard/guard_scripts_test.go]
after: [T-3883]
usage:
  source: log
  seconds: 1333
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 93
      output: 48815
      cache_read: 6146025
      cache_write: 288398
      cost: 3.8611
---
# T-3887 Read a script piped, redirected, or named to a shell, and refuse one flai guard cannot read under a role's rules

## Work

Build T-3876's ADR's remedy for I-0442's third form. Today a shell's script is read for `-c`, `eval`, and a heredoc on its line only, so `echo 'git commit -m x' | sh`, `sh < /tmp/x.sh`, `bash /tmp/x.sh`, and `/tmp/x.sh` run a script the guard never reads. It waits for T-3883, which changes `refuse` in `flai/internal/guard/guard_refusals.go` too, and so for T-3879's `parse` in `guard_shell.go`.

- In `parse`, keep what a pipe feeds a shell: the words an `echo` or `printf` before the pipe writes, as the heredoc case keeps a body today.
- In the shell case of `refuse`, check that text as a script, and a script file the shell names or is redirected from, or a file under the temporary folder run as a program, read when it exists at the hook's time, with `script`.
- Under a role's rules, refuse a shell whose script the guard cannot read, as the ADR words the refusal. The checkout's committed scripts under `scripts/` pass as today, and so does `scripts/flai.sh`, which `refuse` reads as flai.

Write the cases in `flai/internal/guard/guard_scripts_test.go`, with a script written to `t.TempDir()`: each form refused to a sub-agent and to a strategic role when its script runs a refused command, passing when it does not, and `sh scripts/close-out.sh` and `cat <<EOF | sh` judged as today.

## Done when

- `echo 'git commit -m x' | sh`, `sh < <tmp>/x.sh`, `bash <tmp>/x.sh`, and `<tmp>/x.sh`, with `x.sh` running `git commit`, are refused to a sub-agent and to the planner, each by a test in `guard_scripts_test.go` that fails before the change.
- The guard package's tests pass with `flai test flai/internal/guard/guard_refusals.go flai/internal/guard/guard_shell.go`.

## Notes
