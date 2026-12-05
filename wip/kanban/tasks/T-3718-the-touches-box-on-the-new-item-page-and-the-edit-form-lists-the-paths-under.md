---
id: T-3718
type: task
nature: feature
title: The touches box on the new item page and the edit form lists the paths under what is typed
status: done
parent: S-0872
owner: alex
created: 2026-12-05T19:53:28Z
updated: 2026-12-05T20:30:00Z
transitions:
  - to: ready
    at: 2026-12-05T20:22:17Z
    by: agent-S-0872
  - to: in-progress
    at: 2026-12-05T20:22:22Z
    by: agent-S-0872
  - to: done
    at: 2026-12-05T20:30:00Z
    by: agent-S-0872
stream: S-0872
tags: []
touches: [flaiover/src/lib/components/TouchesInput.svelte, flaiover/src/lib/components/TouchesInput.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/routes/api/paths/+server.ts, flaiover/src/routes/api/paths/paths.test.ts, flaiover/src/lib/server/repo.ts, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
after: [T-3717]
usage:
  source: log
  seconds: 451
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 100
      output: 459
      cache_read: 5515720
      cache_write: 151841
      cost: 2.2113
---
# T-3718 The touches box on the new item page and the edit form lists the paths under what is typed

## Work

Add `Repo.pathsComplete(prefix)` in `flaiover/src/lib/server/repo.ts`, asking `paths.complete` without keeping the answer (flai sends no change for files outside the three folders), and a route `GET /api/paths?prefix=` in `flaiover/src/routes/api/paths/+server.ts`. Add a component `TouchesInput.svelte` that wraps the touches text input: as the user types, it asks the route, debounced, for the comma- or space-separated word under the caret, and shows a list below the box of the paths it answers. Arrow keys move through the list, Enter or Tab takes the highlighted path into the word, Escape and a blur close it, and a click takes a path; taking a folder keeps the list open on its contents. It carries the combobox and listbox roles and `aria-activedescendant`, and is built from the design tokens' utilities. Use it for the touches box in `NewItemForm.svelte` (keeping `data-testid="touches"`) and `ItemEditor.svelte`. Give the component an examples file under `design/components/` if `flai check`'s `components.examples` needs one. Say what the box does in `docs/users/flaiover.md` (the new item page and editing a story) and in `design/system/flaiover-dashboard.md`.

It waits for T-3717, whose host method the route asks.

## Done when

- Typing `flai/c` into either form's touches box shows a list below it with `flai/cmd/`, and choosing it puts the path into the box, in component tests with the API mocked.
- The route answers what flai's `paths.complete` answers, in a test.
- `flai test` passes on the paths it changed.

## Notes
