---
id: T-5073
type: task
nature: improvement
title: The guides say flai serve keeps the definitions up to date, the shell list keeps only the links, and I-0534 is closed
status: backlog
parent: S-1174
owner: alex
created: 2027-01-02T12:38:03Z
updated: 2027-01-02T12:38:03Z
transitions: []
stream: S-1174
tags: [cli, template]
touches: [docs/operators/index.md, docs/users/flai.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, design/system/flaiover-dashboard.md, design/issues/I-0534-a-role-s-harness-definition-is-written-again-only-in-a-shell-with-flai-role.md, design/issues/summary.md]
after: [T-5072]
---
# T-5073 The guides say flai serve keeps the definitions up to date, the shell list keeps only the links, and I-0534 is closed

## Work

It waits for T-5072: it describes what that task makes `flai serve` do, links its ADR, and takes the step off the list of shell steps only once nobody has to do it.

- **`docs/operators/index.md`.** In "What you still do in a shell", the row on writing a role's harness definition again goes. In its place comes one on making the links from `.claude/agents/<name>.md`, once per project, with the `ln -sf` commands `flai role definition --write` prints. Its reason is ADR-0236's: Claude Code protects `.claude/`, and flai writes nothing there. Under "A session you start by hand", say that `flai serve` keeps the definitions up to date, that the links are made once, and that a checkout it does not serve, such as a story's worktree, still needs the command.
- **`docs/users/flai.md`.** The same in "Role files", where it tells the reader to run the command again after a role file changes.
- **The roles folder's `README.md`.** The same in "The harness definition", here and in `template/root/`, which hold the same text. Say from which flai release `flai serve` does it, since a project may run an older one. Add the line to `template/CHANGELOG.md`.
- **`design/system/flaiover-dashboard.md`.** Row B142 of the inventory says that no one takes the step `role definition` any more, since `flai serve` does, and names this story in place of the gap. Give the functions their present lines.
- **The issue.** Close I-0534 with `flai issue close I-0534 --reason`, saying what fixed it. flai writes `design/issues/summary.md` again.

## Done when

- [ ] The shell list has the row on the links with its reason and no row on writing a definition again, and the tiers `operator-text` and `no-host-commands` pass.
- [ ] No guide tells the reader to run the command after a role file changes in a checkout that `flai serve` serves.
- [ ] The two copies of the roles `README.md` are equal, and the template's changelog has its line.
- [ ] Row B142 says what flai does now.
- [ ] I-0534 is closed with a reason that names the look and its ADR, and `flai check --strict` passes.

## Notes
