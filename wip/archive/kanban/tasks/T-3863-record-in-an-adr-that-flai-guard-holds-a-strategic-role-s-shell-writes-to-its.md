---
id: T-3863
type: task
nature: improvement
title: Record in an ADR that flai guard holds a strategic role's shell writes to its role file's folders
status: done
parent: S-0920
owner: alex
created: 2026-12-09T05:07:03Z
updated: 2026-12-09T10:07:55Z
transitions:
  - to: ready
    at: 2026-12-09T10:07:28Z
    by: agent-S-0920
  - to: in-progress
    at: 2026-12-09T10:07:28Z
    by: agent-S-0920
  - to: done
    at: 2026-12-09T10:07:55Z
    by: agent-S-0920
stream: S-0920
tags: [guard, adr]
touches: [design/adrs/README.md, design/adrs/0351-flai-guard-holds-a-strategic-role-s-shell-command-to-the-folders-its-role-file.md]
usage:
  source: log
  seconds: 27
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 1093
      cache_read: 506672
      cache_write: 17840
      cost: 0.2535
---
# T-3863 Record in an ADR that flai guard holds a strategic role's shell writes to its role file's folders

## Work

Write an ADR with `flai adr new`, refining ADR-0141, and accept it. It records that `flai guard` judges every simple command of a strategic role's own shell line by `written` (`flai/internal/guard/writes.go`), as ADR-0141 does a read-only sub-agent's. This covers the planner, the orchestrator, the analyzer, the curator, and a role a project defines. Each file such a command writes outside `/tmp`, the system temporary folder, or `/dev` is allowed only where the role file's `files` lets the role edit it with `Edit` or `Write` (`held.edit`, `under-folder`). So the analyzer writes under `{design}/analysis/` through the shell, and the planner, the orchestrator, and the curator write no file through the shell but under the temporary folder. Say that a redirection that duplicates a descriptor or points at `/dev/null` still passes, so S-0613's rule stands. Say that a relative path is taken from the project's root and a variable is not expanded, as ADR-0141 says. Give the context from I-0443 and `design/analysis/2026-12-02-all.md` Finding R3: ADR-0099, ADR-0247, and `design/conventions/strategic-agents.md` say the guard holds the role, while only the file tools were held. Name the alternative of refusing every shell write regardless of `files`, and why it was not taken: the analyzer's `files` already allows its report folder.

The file's name is `flai adr new`'s, known only when it runs. The story keeps `design/adrs/` for it, and `flai task done` narrows the touches to it.

## Done when

- The ADR is accepted under `design/adrs/`, and `design/adrs/README.md` lists it.
- It names ADR-0141 as the decision it refines, and I-0443 as the cause.
- `flai check --strict` passes.

## Notes
