---
id: T-4237
type: task
nature: feature
title: flai upgrade treats the story role and sub-agent role files as the ADR decides
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:16Z
updated: 2026-12-17T21:12:16Z
transitions: []
stream: S-1000
tags: [cli, template]
touches: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go]
---
# T-4237 flai upgrade treats the story role and sub-agent role files as the ADR decides

## Work

In `flai/internal/upgrade/upgrade.go`, class the story role and sub-agent role files as the ADR decides. On the recommended answer, add them to `kept()` beside the board's file, so `Compute` adds each when missing, keeps it afterwards, and `Describe` says when the template's baseline moved. Otherwise extend the marker merge. Waits for no task.

## Done when

- `upgrade_test.go` covers a missing file, an unchanged one, one the project changed, and one whose baseline moved.

## Notes
