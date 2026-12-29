---
id: T-4245
type: task
nature: feature
title: The roles README, workflow-agents.md, and the user guide describe the sub-agent role files
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:54Z
updated: 2026-12-29T21:27:09Z
transitions: []
stream: S-1001
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/workflow-agents.md, docs/users/flai.md, design/system/flai-cli.md, template/CHANGELOG.md, design/conventions/delegation.md]
after: [T-4244]
---
# T-4245 The roles README, workflow-agents.md, and the user guide describe the sub-agent role files

## Work

Write `## Sub-agent roles` in the roles README and its template copy. Change `design/system/workflow-agents.md` § Today › The explorer and the verifier to name the role files and the generated definitions. Say in `docs/users/flai.md` § Sub-agents how to change one, and in `design/system/flai-cli.md` § Commands that `flai role definition --write` writes them. Change the project addition in `design/conventions/delegation.md` that says the definitions in `.claude/agents/` are copies to change in the template first, to name the role files. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for T-4244, the last task whose behaviour the text describes.

## Done when

- The documents describe what the story built, and the markdown lint and `flai check --strict` pass.

## Notes

- Planner (planner-S-1001, 2026-12-29): `docs/users/flai.md` says more of this than § Sub-agents' file table. § Role files says `flai role definition --write` writes "all four built-in roles" and which agents a session lacks while the links dangle, and § Sub-agents' second table says who is read-only by a definition in `.claude/agents/`. Change those too.
