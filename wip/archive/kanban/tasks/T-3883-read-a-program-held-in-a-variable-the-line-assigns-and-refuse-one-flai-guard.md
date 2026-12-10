---
id: T-3883
type: task
nature: improvement
title: Read a program held in a variable the line assigns, and refuse one flai guard cannot read under a role's rules
status: done
parent: S-0919
owner: alex
created: 2026-12-09T05:07:50Z
updated: 2026-12-10T00:12:05Z
transitions:
  - to: ready
    at: 2026-12-09T23:46:11Z
    by: agent-S-0919
  - to: in-progress
    at: 2026-12-09T23:46:12Z
    by: agent-S-0919
  - to: done
    at: 2026-12-10T00:12:05Z
    by: agent-S-0919
stream: S-0919
tags: [guard, security]
touches: [flai/internal/guard/guard_shell.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/authors.go, flai/internal/guard/guard.go, flai/internal/guard/guard_rules.go, flai/internal/guard/roles.go, flai/internal/guard/guard_expansion_test.go, flai/internal/guard/writes_test.go]
after: [T-3879, T-3881]
usage:
  source: log
  seconds: 1553
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 84
      output: 44139
      cache_read: 5557378
      cache_write: 260776
      cost: 3.4913
---
# T-3883 Read a program held in a variable the line assigns, and refuse one flai guard cannot read under a role's rules

## Work

Build T-3876's ADR's remedy for a program in a variable, the second half of I-0442's second form, in `refuse` in `flai/internal/guard/guard_refusals.go`. It waits for T-3879, whose `parse` marks a word that is an unexpanded expansion, and for T-3881, which changes `refuse` in the same file.

- Substitute the literal values the line itself assigns before a later command reads them: `e=git; $e commit`, `export e=git && $e commit`, `e=git $e commit` as the ADR rules on each.
- Under a role's rules, refuse a simple command whose program word is still an expansion after that, naming the word and asking for the program written out, as the ADR words the refusal. Leave a story's agent with no role and the operator's own session as the ADR says.
- An expansion in an argument, such as `flai show "$id"` or `> "$TMPDIR/x"`, is judged as today.

Write the cases in `flai/internal/guard/guard_expansion_test.go`: each form refused to a sub-agent and to a strategic role, and the lines with an expansion in an argument that pass today still passing.

## Done when

- `e=git; $e commit -m x` and `${e} commit -m x` are refused to a sub-agent and to the planner, each by a test in `guard_expansion_test.go` that fails before the change.
- The guard package's tests pass with `flai test flai/internal/guard/guard_refusals.go`.

## Notes
