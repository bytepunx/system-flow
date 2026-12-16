---
id: T-4116
type: task
nature: feature
title: Record the run_commands decision and document it
status: done
parent: S-0972
owner: alex
created: 2026-12-16T09:39:42Z
updated: 2026-12-16T10:11:55Z
transitions:
  - to: ready
    at: 2026-12-16T10:11:42Z
    by: agent-S-0972
  - to: in-progress
    at: 2026-12-16T10:11:42Z
    by: agent-S-0972
  - to: done
    at: 2026-12-16T10:11:55Z
    by: agent-S-0972
stream: S-0972
tags: [cli]
touches: [design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, design/system/project-manifest.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, docs/operators/settings.md, design/system/flai-cli.md, flai/internal/manifest/settings.go]
after: [T-4115]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: estimate
  models: []
---
# T-4116 Record the run_commands decision and document it

## Work

Write an ADR with `flai adr new`, refining ADR-0380 and ADR-0351, that records `run_commands`: what it opens, what stays refused while it is on, and that a script run by any interpreter is judged under `run_scripts`; `design/adrs/README.md` is written again from the ADR files. In `design/system/strategic-agents.md` § What it does for the operator (S-0970), add this story's own row to the permissions table and its own bullet below it, and widen the Script files bullet to interpreters. In `docs/users/flai.md` § What the assistant may do for you, add its own row and list item. Add it to the example under `roles.assistant.permissions` in `design/system/project-manifest.md` and to the assistant's line in `design/workflows/roles/README.md` and its template copy, and note it under `## Unreleased` in `template/CHANGELOG.md`.

It waits for T-4115, so that the documents describe what the guard does.

## Done when

- The ADR is accepted and listed in the index.
- Each document names `run_commands` in its own row or item, with what it opens and what it never opens.
- `flai check --strict` and the markdown lint pass, and `flai test` passes on the changed paths.

## Notes
