---
id: D-0759
title: flai guard reads past git's own flags by the gitFlags table in flai/internal/guard/guard_tables.go, so a git flag that takes a value as the next word must be listed there, else the guard takes that value for git's command and the real command goes unread
kind: decision
sources: [S-0976, T-4132]
topics: [flai, go, code]
paths: [flai/internal/guard/guard_tables.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/commit.go, flai/internal/guard/commit_test.go]
date: 2026-12-16
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0759 flai guard reads past git's own flags by the gitFlags table in flai/internal/guard/guard_tables.go, so a git flag that takes a value as the next word must be listed there, else the guard takes that value for git's command and the real command goes unread

S-0976 held the assistant's `git add`, `git commit`, and `git tag` to its `commit_repos` permission ([ADR-0386](../adrs/0386-the-operator-s-assistant-commits-and-tags-with-git-in-repositories-outside-this.md)). Its agent found two ways a line could hide a commit from the guard, and recorded in its Decisions (`wip/archive/agents/S-0976.md`):

> Beyond the tasks' text, the git rule reads --config-env, --attr-source, and --shallow-file as taking a value for every role, and refuses the assistant a git alias made on the line, since either hid a commit --amend or a core.hooksPath.

`gitSubcommand` in `guard_tables.go` skips each word that starts with `-`, and the word after it only when `gitFlags` lists the flag. The first other word is git's command. So in `git --config-env core.hooksPath=X commit`, with `--config-env` not listed, `core.hooksPath=X` was taken for the command. The table serves every role, not the assistant alone, so a flag a new git release adds that takes a separate value belongs there.

An alias is the other way: `git -c alias.X='commit --amend' X` names a command the guard cannot know. Under the rules that hold an agent to a role, `refuseIn` in `guard_refusals.go` refuses a command word it cannot read, and says to write it out. The cases are in `commit_test.go`. ADR-0386 § 3 and § 5 state what is refused, not this table.

Sources: the Decisions of `wip/archive/agents/S-0976.md`, and T-4132.
