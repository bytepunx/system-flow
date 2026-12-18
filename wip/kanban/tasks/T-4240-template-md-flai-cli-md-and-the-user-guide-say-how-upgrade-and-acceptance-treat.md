---
id: T-4240
type: task
nature: feature
title: template.md, flai-cli.md, and the user guide say how upgrade and acceptance treat the story role and sub-agent role files
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:27Z
updated: 2026-12-17T21:12:27Z
transitions: []
stream: S-1000
tags: [cli]
touches: [design/system/template.md, design/system/flai-cli.md, docs/users/flai.md]
after: [T-4237, T-4238, T-4239]
---
# T-4240 template.md, flai-cli.md, and the user guide say how upgrade and acceptance treat the story role and sub-agent role files

## Work

Say in `design/system/template.md` § Upgrading a project how `flai upgrade` treats the files, in `design/system/flai-cli.md` § The acceptance gate that a story changing them is the operator's to accept, and the same for users in `docs/users/flai.md`. Waits for T-4237, T-4238, and T-4239, the last of the tasks whose rules the text describes; T-4239 follows T-4236.

## Done when

- The documents describe what the story built, and the markdown lint and `flai check --strict` pass.

## Notes
