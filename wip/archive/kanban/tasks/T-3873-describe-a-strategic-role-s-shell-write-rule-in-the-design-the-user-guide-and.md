---
id: T-3873
type: task
nature: improvement
title: Describe a strategic role's shell-write rule in the design, the user guide, and flai guard's help
status: done
parent: S-0920
owner: alex
created: 2026-12-09T05:07:21Z
updated: 2026-12-09T15:31:43Z
transitions:
  - to: ready
    at: 2026-12-09T15:24:46Z
    by: agent-S-0920
  - to: in-progress
    at: 2026-12-09T15:24:46Z
    by: agent-S-0920
  - to: done
    at: 2026-12-09T15:31:43Z
    by: agent-S-0920
stream: S-0920
tags: [guard, docs]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, flai/cmd/guard.go, docs/users/flai-reference.md]
after: [T-3869]
usage:
  source: log
  seconds: 417
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 24
      output: 4845
      cache_read: 2245261
      cache_write: 79055
      cost: 1.1233
---
# T-3873 Describe a strategic role's shell-write rule in the design, the user guide, and flai guard's help

## Work

Write down the rule as T-3869 built it; this task waits for T-3869 because it describes that task's refusal and the cases its tests fix. Each document gets its own sentences, in the present tense, citing the new ADR.

- `design/system/strategic-agents.md`:
  - Role files › The guard (S-0416): add a sub-item saying a role's shell command that writes a file is judged by its `files` as its file edits are.
  - The guard (the planner's): replace "Other shell commands pass, as a sub-agent's do (ADR-0060)" with the rule.
  - The analyzer's guard: replace the sentence that a file the analyzer writes through the shell is not seen; it writes through the shell only under the reports folder.
  - The curator's guard: the same, for no folder.
  - Its permissions and the guard (the orchestrator's): add the rule beside the S-0613 paragraph.
  - In a container (S-0509): change "a shell command the guard does not see can write any file" to what the guard now sees.
- `design/system/flai-cli.md`, the `flai guard` row: the sentences "other shell commands pass, as a sub-agent's do" for the planner, the analyzer, and the curator.
- `docs/users/flai.md`: beside the read-only sub-agent's shell-write table, say which strategic roles write through the shell and where.
- `flai/cmd/guard.go`: extend the help paragraph on ADR-0141 to the roles. Then regenerate `docs/users/flai-reference.md` with `make flai-reference`.

## Done when

- No design or docs line says a strategic role's shell write passes unseen.
- `docs/users/flai-reference.md` matches the help (`TestReferenceIsCurrent` passes).
- The markdown lint and `flai check --strict` pass.

## Notes
