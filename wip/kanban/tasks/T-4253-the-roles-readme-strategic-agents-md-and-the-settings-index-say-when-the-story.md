---
id: T-4253
type: task
nature: feature
title: The roles README, strategic-agents.md, and the settings index say when the story's agent starts and where auto_restarts comes from
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T21:13:33Z
updated: 2026-12-17T23:07:30Z
transitions: []
stream: S-1003
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/strategic-agents.md, design/system/project-manifest.md, docs/operators/settings.md, template/CHANGELOG.md]
after: [T-4252]
---
# T-4253 The roles README, strategic-agents.md, and the settings index say when the story's agent starts and where auto_restarts comes from

## Work

Write `## When the story's agent starts` in the roles README and its template copy. Name the story role's triggers in `design/system/strategic-agents.md` § Role files, and the role's `auto_restarts` beside `agent.auto_restarts` in `docs/operators/settings.md`. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for T-4252, whose behaviour the text describes.

## Done when

- The documents describe what T-4252 built, and the markdown lint, `flai check --strict`, and the settings index test pass.

## Notes
