---
id: T-5072
type: task
nature: improvement
title: flai serve writes a role's definition again when its role file changes, with an ADR
status: backlog
parent: S-1174
owner: alex
created: 2027-01-02T12:37:46Z
updated: 2027-01-02T12:38:11Z
transitions: []
stream: S-1174
tags: [cli]
touches: [flai/internal/serve/roledefinitions.go, flai/internal/serve/roledefinitions_test.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/cmd/role.go, design/adrs/README.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai-reference.md]
after: [T-5071]
---
# T-5072 flai serve writes a role's definition again when its role file changes, with an ADR

## Work

It waits for T-5071: it calls the function that task adds, and changes the help in `flai/cmd/role.go` after it.

**The decision.** Record it in an ADR that refines [ADR-0236](../../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md), which has a person run `flai role definition --write` after each change of a role file. `flai serve` writes the definitions again itself, in the main checkout of each project it serves. It needs no host action, since it starts nothing and writes only a generated file that git ignores. What ADR-0236 says of `.claude/` stands: flai writes nothing there, and the operator makes the links once.

**The look.** In a new file, `flai/internal/serve/roledefinitions.go`, add a look per served project, called from the loop in `serve.go`.

- It looks when the project is first served, when the watcher reports a change under the design folder's `workflows/roles`, and every minute. The watcher's callback starts looks only for changes under `kanban` and `threads` today, so add the roles folder there, read from the manifest's layout. The first look after a restart on a newer flai brings in a changed baseline.
- It writes what `flai role definition --write` with no name writes, so that the two never differ, and only a file that is missing or differs. S-1001 adds the sub-agents to that set; whichever story lands second keeps the two the same.
- It also writes again the file of a role the project defines, when that file is there already. Somebody wrote it by name once, and it goes stale in the same way.
- A built-in role whose file does not parse gets the baseline's definition, as the command gives it and as `flai serve` runs the role. A role it cannot generate or write keeps the file that is there, and the other roles are written. Each is warned of once in `flai serve`'s log, until the reason changes.

**The words.** The `roles.definition` finding in `agentCopies`, `flai/internal/check/check_roles.go`, which I-0534 names, no longer tells the operator to write the definition. It gives the `ln -sf` command alone, and says that `flai serve` writes the file the link points to. The help of `flai role definition` says when the command is still needed: in a checkout `flai serve` does not serve, such as a story's worktree, and to print the links. Write `docs/users/flai-reference.md` again with `make flai-reference`.

Describe the look in `design/system/strategic-agents.md`, under "Role files", in the items on a session started by hand and on the commands, and in the row on `flai role` in `design/system/flai-cli.md`.

## Done when

- [ ] A test that runs `flai serve`'s loop changes a role file of a served project and finds the new definition in `.flai-cache/agents/`, with no command run. It fails without the look.
- [ ] Tests of the look cover a missing file, one that is the same and is not written again, a role file that is added, one that is removed, which brings the baseline's definition, and a defined role with and without a file there.
- [ ] They cover the failures: a role file that does not parse, a role that lacks its tools, and a folder that cannot be written. Each is warned of once, and the next look after the repair writes the file.
- [ ] A test finds nothing written under `.claude/`.
- [ ] The tests of the finding in `roles_test.go` hold its new words.
- [ ] The ADR is accepted and in the index, `TestReferenceIsCurrent` passes, and the two design documents say what `flai serve` does.

## Notes
