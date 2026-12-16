---
id: D-0735
title: "flai guard splits a word around a command substitution, quoted or not, so a redirect whose target is a substitution, > \"$(mktemp)\", has no target the guard judges"
kind: decision
sources: [S-0919, T-3879, S-0974]
topics: [guard, flai, go, code]
paths: [flai/internal/guard/guard_shell.go, flai/internal/guard/guard_shell_test.go, flai/internal/guard/push.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0735 flai guard splits a word around a command substitution, quoted or not, so a redirect whose target is a substitution, > "$(mktemp)", has no target the guard judges

S-0919 made `flai guard` split a command substitution inside double quotes into commands (ADR-0361 §1). Its agent recorded what that does to a redirect, which ADR-0361 does not say, in the narrative's Decisions (`wip/archive/agents/S-0919.md`):

```text
T-3879's quoted substitution splits the word around it as the unquoted reading
does, so > "$(mktemp)" loses its redirect target as > $(mktemp) already did:
consistent, and no new hole for a read-only sub-agent.
```

So the guard reads the commands inside the substitution, but the redirect's target is not a path it can judge as a write. This was kept on purpose, for consistency with the unquoted form. A story that changes how the guard finds a write's target, such as ADR-0141's rule for a read-only sub-agent, starts from this.

S-0974 met the same gap for the operator's assistant and closed it there by refusing the whole line. From its Decisions (`wip/archive/agents/S-0974.md`):

```text
The guard refuses a clone, an import, a push, or a remote on a line that substitutes
a command's output: its reading of the line drops what the substitution adds, so a
+ refspec, or ../.. after a folder S-0973 had checked, would have passed unseen.
```

The test is `substitutes` in `flai/internal/guard/push.go`, and `design/system/strategic-agents.md` § What it does for the operator states the rule. It covers those calls and a release alone: a redirect to a substitution is still read as above.

Sources: S-0919, T-3879, S-0974.
