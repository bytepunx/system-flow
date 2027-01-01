---
id: D-0735
title: "flai guard splits a word around a command substitution, quoted or not, so a redirect whose target is a substitution, > \"$(mktemp)\", has no target the guard judges"
kind: decision
sources: [S-0919, T-3879, S-0974, S-1087, I-0593, S-1134, I-0630]
topics: [guard, flai, go, code]
paths: [flai/internal/guard/guard_shell.go, flai/internal/guard/guard_shell_test.go, flai/internal/guard/push.go, flai/internal/guard/effects.go, flai/internal/guard/writers_test.go, flai/internal/guard/delegate.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0735 flai guard splits a word around a command substitution, quoted or not, so a redirect whose target is a substitution, > "$(mktemp)", has no target the guard judges

The title's second half held until S-1087 (2026-12-30). The guard still splits a word around a command substitution, but it now judges a redirect whose whole target is one. `parse` in `flai/internal/guard/guard_shell.go` gives that redirect the target `madeName`, a file whose name the guard cannot tell. An operand that is wholly a substitution, as in `rm $(cat list)`, is read the same way. `writers_test.go` holds `echo x > $(cat to)` and `tee "$(cat to)"` to it.

What S-1087 left is that the words after a substitution are read as a command of their own. From its Decisions (`wip/archive/agents/S-1087.md`):

```text
The verifier's second review found that curl -H "$(date)" -o x and
git -C "$(pwd)" commit pass, since parse ends a command at a substitution
(ADR-0361). It was so before this story and touches every rule of the guard, so
it is filed as I-0593 rather than changed here.
```

I-0593 is open, and `design/system/strategic-agents.md` § Role files names the gap. A story that closes it changes `parse` for every rule, not one rule alone.

How it was before: S-0919 made `flai guard` split a command substitution inside double quotes into commands (ADR-0361 §1). Its agent recorded in the narrative's Decisions (`wip/archive/agents/S-0919.md`):

```text
T-3879's quoted substitution splits the word around it as the unquoted reading
does, so > "$(mktemp)" loses its redirect target as > $(mktemp) already did:
consistent, and no new hole for a read-only sub-agent.
```

S-0974 met the same gap for the operator's assistant and closed it there by refusing the whole line. From its Decisions (`wip/archive/agents/S-0974.md`):

```text
The guard refuses a clone, an import, a push, or a remote on a line that substitutes
a command's output: its reading of the line drops what the substitution adds, so a
+ refspec, or ../.. after a folder S-0973 had checked, would have passed unseen.
```

The test is `substitutes` in `flai/internal/guard/push.go`, and `design/system/strategic-agents.md` § What it does for the operator states the rule. It covers those calls and a release alone.

S-1134 did the same for the delegate and its sub-agents, on every line and not only for some calls: `madeWords` in `flai/internal/guard/delegate.go` refuses a line that holds a command or process substitution outside single quotes. The other roles still pass one, as I-0593 and I-0630 record.

Sources: S-0919, T-3879, S-0974, S-1087, I-0593, S-1134, I-0630.
