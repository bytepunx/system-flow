---
id: T-4226
type: task
nature: feature
title: The roles README names the story role and its sub-agents and links the accepted ADR
status: backlog
parent: S-0997
owner: alex
created: 2026-12-17T21:07:31Z
updated: 2026-12-17T21:14:59Z
transitions: []
stream: S-0997
tags: [conventions, template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md]
after: [T-4225]
---
# T-4226 The roles README names the story role and its sub-agents and links the accepted ADR

## Work

Add a short section, `## The story role and its sub-agents`, to `design/workflows/roles/README.md` and its template copy. It says that `story.md`, `explore.md`, and `verify.md` are built-in role files, links the accepted ADR, and leaves the detail to the sections the later stories of E-0040 write. Waits for the task that accepts the ADR, whose link and decisions it names.

## Done when

- Both READMEs carry the section and link the accepted ADR.
- `flai check --strict` and the markdown lint pass.

## Notes
