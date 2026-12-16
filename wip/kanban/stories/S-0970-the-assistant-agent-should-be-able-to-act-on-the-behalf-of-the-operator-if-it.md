---
id: S-0970
type: story
nature: improvement
title: The Assistant agent should be able to act on the behalf of the operator. If it is unsure, it can ask for permission and permissions for common actions should be added to its settings
status: backlog
owner: alex
created: 2026-12-16T01:46:06Z
updated: 2026-12-16T01:46:06Z
transitions: []
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
---
# S-0970 The Assistant agent should be able to act on the behalf of the operator. If it is unsure, it can ask for permission and permissions for common actions should be added to its settings

## Goal

The Assistant is meant to take actions on behalf of the operator when prompted to or when a task it is asked to complete require them. Common actions (like working with the kluster/deployments) should be options in settings that the operator can opt-in to always allowing to avoid constant questions.

## Acceptance criteria
- [ ] The agent acts on behalf of the operator
- [ ] The agent has options for settings that allow it to work against the kluster, work on deployments, and run bash scripts

## Tasks

## Notes
