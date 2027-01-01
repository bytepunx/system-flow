---
id: D-0862
title: A flai guard rule that must hold a session to reads refuses every word the shell makes as it runs, rather than each form that hides a write one by one, since each form closed singly leaves a neighbour that passes
kind: decision
sources: [S-1134, I-0629, I-0630, S-1135, S-1136, S-1139]
topics: [guard, flai, go, code, roles]
paths: [flai/internal/guard/delegate.go, flai/internal/guard/roles.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/internal/guard/delegate_test.go, flai/internal/guard/classes.go, flai/internal/guard/classes_test.go, flai/internal/guard/decides.go, flai/internal/guard/decides_test.go, flai/internal/guard/preferences.go, flai/internal/guard/preferences_test.go]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0862 A flai guard rule that must hold a session to reads refuses every word the shell makes as it runs, rather than each form that hides a write one by one, since each form closed singly leaves a neighbour that passes

S-1134 had `flai guard` hold the delegate and its sub-agents to reads, their log, and their issues. Its first version judged a command by its words, as the guard does for every role. Reviews then kept finding a form that hid a write: `flai check --fix`, which the guard takes for a read, a flag given as another flag's value, an unset variable, a brace expansion, a script file, a heredoc, and a `$'` quote.

The agent closed them in ten fix commits between 2027-01-01T04:24Z and 06:32Z. From its Decisions (`wip/archive/agents/S-1134.md`):

> The delegate and its sub-agents run only what their lines show: no substitution, no program or flai word the shell makes as it runs, and no script file but the project's `scripts/flai.sh`. Each form closed singly had a neighbour that passed. The other roles are judged as before, and I-0630 records what passes them.

The rule itself is in `design/system/strategic-agents.md` § The delegate's guard. In the code it is `madeWords` in `flai/internal/guard/delegate.go`, with `hidesFlag` and `writesAsRead` in `roles.go`.

What a later story takes from it:

- A story that closes one of these gaps for the other roles, I-0629 or I-0630, starts from `madeWords` and `hidesFlag` and does not list the forms again.
- A story that holds another session to reads starts from the same rule in its plan, and its tests cover the neighbours named above.

The cost is that some harmless lines are refused, such as one that substitutes a date. The refusal says how to write the line instead.

S-1135 met the same with a rule on one setting: no agent changes a class of decision under `roles.delegate.permissions`. Three fix commits after its first review, between 2027-01-01T09:32Z and 09:50Z, closed a subcommand the shell makes, the words `xargs -I` puts into a flai command, and the same in a nested shell. The last refuses any `flai hostapi` or `flai manifest` command that `xargs` gives words, whatever the words are. From its Decisions (`wip/archive/agents/S-1135.md`):

> An edit of `system-flow.yaml` whose old text does not stand in the file is refused whatever it changes, since the guard cannot tell what OpenCode would match.

So a guard rule that protects one setting also refuses what it cannot read, rather than judge it. That code is in `flai/internal/guard/classes.go`, and `design/system/strategic-agents.md` § The delegate's settings has the table.

S-1136 met it a third time, with a rule on one subcommand: only the delegate runs `flai thread decide`, and no session `flai serve` starts runs `flai thread confirm`. From its Decisions (`wip/archive/agents/S-1136.md`): the rule "also refuses a `flai thread` subcommand that the shell or xargs makes, since the guard cannot tell which one runs." That is `hidesAnswer` in `flai/internal/guard/decides.go`. A later fix, commit c0b5edd7b, had the guard read `git submodule foreach` as running flai too. The narrative names what is left: the guard does not read a whole command quoted as one word after `git submodule foreach`.

S-1139 marks where the rule stops. Its rule keeps the record of the operator's standing preferences from every session flai serve starts and every sub-agent, save for the delegate's own `flai preference add`. Most of those sessions are not held to reads. There it lets one form pass that the shell makes. From its Decisions (`wip/archive/agents/S-1139.md`):

> The guard takes a removal's relative glob only from the folders the line changes to, when the line has a cd. So `cd x && rm -rf *` passes, and so does `rm -rf des* && cd /tmp` or `cd docs && cd .. && rm -rf des*`. Holding those would refuse common harmless lines.

So a rule that holds a session to reads refuses what it cannot read, and a rule that protects one file from sessions that write elsewhere weighs that against the harmless lines it would refuse. What passes is a known gap left on purpose, not a defect to file. That code is `holds` in `flai/internal/guard/preferences.go`, whose comment says what passes, all but the line that changes back to the session's own folder.

Sources: S-1134, I-0629, I-0630, S-1135, S-1136, S-1139.
