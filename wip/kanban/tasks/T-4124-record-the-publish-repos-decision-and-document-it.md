---
id: T-4124
type: task
nature: feature
title: Record the publish_repos decision and document it
status: backlog
parent: S-0974
owner: alex
created: 2026-12-16T09:40:45Z
updated: 2026-12-16T09:40:45Z
transitions: []
stream: S-0974
tags: [cli]
touches: [design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, design/system/project-manifest.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md]
after: [T-4123]
---
# T-4124 Record the publish_repos decision and document it

## Work

Write an ADR with `flai adr new`, refining ADR-0380 § 4 and ADR-0067, that records `publish_repos`: in this project the assistant publishes only through `flai release --pending` or `release_publish`, held to the `push` host action, and outside it pushes and names remotes, never forcing or deleting a ref, and never pushing the project's own checkout or worktrees; `design/adrs/README.md` is written again from the ADR files. In `design/system/strategic-agents.md` § What it does for the operator (S-0970), add this story's own row to the permissions table and its own bullet below it, and take a publish and git's push out of the What no permission opens bullet. In `docs/users/flai.md` § What the assistant may do for you, add its own row and list item. Add it to the example under `roles.assistant.permissions` in `design/system/project-manifest.md` and to the assistant's line in `design/workflows/roles/README.md` and its template copy, and note it under `## Unreleased` in `template/CHANGELOG.md`.

It waits for T-4123, so that the documents describe what the guard does.

## Done when

- The ADR is accepted and listed in the index.
- Each document names `publish_repos` in its own row or item, with what it opens and what it never opens.
- `flai check --strict` and the markdown lint pass, and `flai test` passes on the changed paths.

## Notes
