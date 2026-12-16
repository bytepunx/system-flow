---
id: T-4120
type: task
nature: feature
title: Record the import_projects decision and document it
status: done
parent: S-0973
owner: alex
created: 2026-12-16T09:40:13Z
updated: 2026-12-16T10:04:06Z
transitions:
  - to: ready
    at: 2026-12-16T10:03:59Z
    by: agent-S-0973
  - to: in-progress
    at: 2026-12-16T10:03:59Z
    by: agent-S-0973
  - to: done
    at: 2026-12-16T10:04:06Z
    by: agent-S-0973
stream: S-0973
tags: [cli]
touches: [design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, design/system/project-manifest.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, design/system/flai-cli.md, design/adrs/0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md]
after: [T-4119]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models: []
---
# T-4120 Record the import_projects decision and document it

## Work

Write an ADR with `flai adr new`, refining ADR-0380 and ADR-0035, that records `import_projects`: the assistant clones and imports only below the host's import folders, since naming a folder there is the operator's consent to importing what is in it, and every other git write and every change to the import folders stay the operator's; `design/adrs/README.md` is written again from the ADR files. In `design/system/strategic-agents.md` § What it does for the operator (S-0970), add this story's own row to the permissions table and its own bullet below it. In `docs/users/flai.md` § What the assistant may do for you, add its own row and list item. Add it to the example under `roles.assistant.permissions` in `design/system/project-manifest.md` and to the assistant's line in `design/workflows/roles/README.md` and its template copy, and note it under `## Unreleased` in `template/CHANGELOG.md`.

It waits for T-4119, so that the documents describe what the guard does.

## Done when

- The ADR is accepted and listed in the index.
- Each document names `import_projects` in its own row or item, with what it opens and where.
- `flai check --strict` and the markdown lint pass, and `flai test` passes on the changed paths.

## Notes
