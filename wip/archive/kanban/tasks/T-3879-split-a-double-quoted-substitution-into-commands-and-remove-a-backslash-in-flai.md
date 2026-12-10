---
id: T-3879
type: task
nature: improvement
title: Split a double-quoted substitution into commands and remove a backslash in flai guard's parse
status: done
parent: S-0919
owner: alex
created: 2026-12-09T05:07:34Z
updated: 2026-12-09T23:28:48Z
transitions:
  - to: ready
    at: 2026-12-09T23:18:09Z
    by: agent-S-0919
  - to: in-progress
    at: 2026-12-09T23:18:10Z
    by: agent-S-0919
  - to: done
    at: 2026-12-09T23:28:48Z
    by: agent-S-0919
stream: S-0919
tags: [guard, security]
touches: [flai/internal/guard/guard_shell.go, flai/internal/guard/guard_shell_test.go]
after: [T-3876]
usage:
  source: log
  seconds: 638
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 25
      output: 13173
      cache_read: 1658588
      cache_write: 77828
      cost: 1.042
---
# T-3879 Split a double-quoted substitution into commands and remove a backslash in flai guard's parse

## Work

Change `parse` in `flai/internal/guard/guard_shell.go` as T-3876's ADR decides for the first two forms of I-0442. It waits for T-3876 because the ADR decides the rules this builds.

- Inside double quotes, `$(` and a backtick open a command substitution whose text is split into simple commands, as outside quotes, so that `echo "$(git commit -m x)"` yields `git commit -m x` as a command. The quoted text around it stays one word. Single quotes stay literal.
- Outside single quotes, a backslash is removed and the character after it kept, so that `\git commit` and `g\it commit` read as `git commit`. A backslash before a newline joins the lines.
- Mark a word that holds an unexpanded `$name`, `${name}`, or substitution, so that T-3883 can tell a program word that is an expansion, if the ADR's variable rule needs it. Keep `commands`, `arguments`, and the redirection targets the writes check reads as they are for every other line.

Update the cases of `TestCommands` in `guard_test.go` that pin the old split of these forms. Write the new cases in `flai/internal/guard/guard_shell_test.go`: each form reproduced as a refused call for a sub-agent and a strategic role, and the lines that pass today still passing.

## Done when

- `echo "$(git commit -m x)"`, ``echo "`flai move S-1 done`"``, and `\git commit -m x` are refused to a sub-agent, each by a test in `guard_shell_test.go` that fails before the change.
- The guard package's tests pass with `flai test flai/internal/guard/guard_shell.go`.

## Notes
