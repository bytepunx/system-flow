---
id: T-4235
type: task
nature: feature
title: The roles README, the user guide, and flai-cli.md say how a project adds to the story role and how flai role shows it
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:12:06Z
updated: 2027-01-02T09:15:54Z
transitions: []
stream: S-0999
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, design/system/flai-cli.md, design/system/strategic-agents.md, design/system/workflow-agents.md, template/CHANGELOG.md]
after: [T-4233, T-4234]
---
# T-4235 The roles README, the user guide, and flai-cli.md say how a project adds to the story role and how flai role shows it

## Work

Write `## A project's additions to the story role` in the roles README and its template copy. Say in `docs/users/flai.md` § Role files how a project adds to the story role, and in `design/system/flai-cli.md` § Commands that `flai role list`, `show`, and `definition` cover it. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for T-4233 and T-4234, whose commands and rendering the text describes.

## Done when

- The documents describe what T-4233 and T-4234 built, and the markdown lint and `flai check --strict` pass.

## Notes

- Planner (planner-S-0999, 2026-12-29): two design files added to the touches.
  - `design/system/strategic-agents.md` § Role files (S-0414): its Commands entry says what `flai role list`, `show`, and `definition` print, and its Checks entry what `roles.file` reports. Both gain the story role.
  - `design/system/workflow-agents.md` § Today › The story's agent: S-0998 writes there that the prompt is rendered from the role file. Add that a project's addition for the situation is appended to it.
- Planner (planner-S-0999, 2027-01-02), what the README's section and the user guide say, as the ADR has it:
  - The heading is `### Start prompt: <situation>`, confirmed on TH-1531, with one worked example. Name the situations by a link to the README's `## The story role`, which S-0998 writes, and do not list them twice.
  - `### Start prompt` with no situation is for the strategic roles. In `story.md` it is `roles.file`, and so is a misspelled situation. The README's § The start prompt says today that a project adds to "a role's start prompt" under that heading: say there that the story role differs.
  - Text under any other heading joins the body.
  - An addition reaches the agent once it is on the main branch (TH-1534). An edit not yet accepted changes nothing an agent is told.
