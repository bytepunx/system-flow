---
id: S-0872
type: story
nature: improvement
title: Make the touches paths show an auto-complete list based on the path being typed into the box
status: in-progress
owner: alex
created: 2026-12-05T19:50:17Z
updated: 2026-12-05T19:53:35Z
transitions:
  - to: ready
    at: 2026-12-05T19:50:18Z
    by: alex
  - to: in-progress
    at: 2026-12-05T19:50:25Z
    by: agent-S-0872
tags: [dashboard, cli]
touches: [flai/internal/hostapi/paths.go, flai/internal/hostapi/paths_test.go, flai/internal/hostapi/hostapi.go, design/system/flaiover-dashboard.md, flaiover/src/lib/components/TouchesInput.svelte, flaiover/src/lib/components/TouchesInput.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/routes/api/paths/+server.ts, flaiover/src/lib/server/repo.ts, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
---
# S-0872 Make the touches paths show an auto-complete list based on the path being typed into the box

## Goal

When a user is attempting to add touches via the story creation/edit form, display a list of the potential matches for the item they are currently modifying in the text box so that they don't have to memorize their project's file structure.

## Acceptance criteria
- [ ] As a user types, a box below appears to show potential matches given the path they have entered so far.

## Tasks
- T-3717 flai answers paths.complete: the repository's paths under what is typed
- T-3718 The touches box on the new item page and the edit form lists the paths under what is typed

## Notes
