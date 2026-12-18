---
id: T-4235
type: task
nature: feature
title: The roles README, the user guide, and flai-cli.md say how a project adds to the story role and how flai role shows it
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:12:06Z
updated: 2026-12-17T21:12:06Z
transitions: []
stream: S-0999
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, design/system/flai-cli.md, template/CHANGELOG.md]
after: [T-4233, T-4234]
---
# T-4235 The roles README, the user guide, and flai-cli.md say how a project adds to the story role and how flai role shows it

## Work

Write `## A project's additions to the story role` in the roles README and its template copy. Say in `docs/users/flai.md` § Role files how a project adds to the story role, and in `design/system/flai-cli.md` § Commands that `flai role list`, `show`, and `definition` cover it. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for T-4233 and T-4234, whose commands and rendering the text describes.

## Done when

- The documents describe what T-4233 and T-4234 built, and the markdown lint and `flai check --strict` pass.

## Notes
