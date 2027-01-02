---
id: T-5071
type: task
nature: improvement
title: The roles package writes a role's generated definition into .flai-cache/agents, and flai role definition --write uses it
status: backlog
parent: S-1174
owner: alex
created: 2027-01-02T12:37:32Z
updated: 2027-01-02T12:37:56Z
transitions: []
stream: S-1174
tags: [cli]
touches: [flai/internal/roles/write.go, flai/internal/roles/write_test.go, flai/cmd/role.go, flai/cmd/role_test.go]
---
# T-5071 The roles package writes a role's generated definition into .flai-cache/agents, and flai role definition --write uses it

## Work

It waits for no task. T-5072, the look of `flai serve`, needs what this task moves.

Today `roleDefinitionWrite` in `flai/cmd/role.go` generates the definitions, writes them, and prints the commands that make the links. `flai serve` cannot call it there.

- **The function.** In a new file, `flai/internal/roles/write.go`, add what generates and writes the definitions into `.flai-cache/agents/<name>.md` under a checkout's root. It compares each with the file that is there, writes only one that is missing or differs, through `atomicfile`, and says which it wrote. One role that cannot be generated or written does not stop the others: its error is returned beside what was written, naming the role and the file.
- **The folder's name.** Keep `.flai-cache/agents` and the link's target in one place in that package, and use it in `flai/cmd/role.go`.
- **The command.** `flai role definition --write` uses the function and behaves as now. It prints every path, also one that was the same already, and the link commands. It generates every named role first, so a name that fails writes nothing.

`roles` is in the domain `project`, which may import `atomicfile` from `foundation`. Nothing under `.claude/` is written.

## Done when

- [ ] Tests in `write_test.go` cover a missing file, a file that differs, and one that is the same, which is not written again.
- [ ] They cover a role that lacks its description and a file that cannot be written: the other roles are written, and the error names the role and the file. They cover a folder that cannot be made, where nothing is written and the error names the folder.
- [ ] They cover a role file that does not parse: the built-in role's definition is the baseline's, as `flai serve` runs it.
- [ ] `TestRoleDefinitionWriteWritesIntoTheCache` passes unchanged.

## Notes
