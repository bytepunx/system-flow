---
id: T-4231
type: task
nature: feature
title: The roles README describes the story role's situations and fields, and workflow-agents.md says the prompt comes from it
status: backlog
parent: S-0998
owner: alex
created: 2026-12-17T21:08:12Z
updated: 2026-12-29T22:24:05Z
transitions: []
stream: S-0998
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/workflow-agents.md, design/system/strategic-agents.md, template/CHANGELOG.md]
after: [T-4230]
---
# T-4231 The roles README describes the story role's situations and fields, and workflow-agents.md says the prompt comes from it

## Work

Write `## The story role` in `design/workflows/roles/README.md` and its template copy: the file, each situation, each field, and that a project with no file runs the baseline. Change `design/system/workflow-agents.md` § Today › The story's agent: its prompt and definition bullets now name the role file. Waits for T-4230, whose rendering the text describes.

## Done when

- Both READMEs and `workflow-agents.md` describe what T-4230 built, and the markdown lint and `flai check --strict` pass.

## Notes

- Planner (planner-S-0998, 2026-12-29): `design/system/strategic-agents.md` names two of the Go functions T-4230 removes, `instance` and `answeredStep`, where it describes how a formula's instance is worked. Make it name the story role file instead.
