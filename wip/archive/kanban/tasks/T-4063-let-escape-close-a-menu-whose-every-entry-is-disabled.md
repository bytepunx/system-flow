---
id: T-4063
type: task
nature: feature
title: Let Escape close a menu whose every entry is disabled
status: done
parent: S-0955
owner: alex
created: 2026-12-13T03:23:08Z
updated: 2026-12-13T03:27:09Z
transitions:
  - to: ready
    at: 2026-12-13T03:23:12Z
    by: agent-S-0955
  - to: in-progress
    at: 2026-12-13T03:23:12Z
    by: agent-S-0955
  - to: done
    at: 2026-12-13T03:27:09Z
    by: agent-S-0955
stream: S-0955
tags: []
touches: [flaiover/src/lib/components/Menu.svelte, flaiover/src/lib/components/Menu.svelte.test.ts, flaiover/e2e/assistant.e2e.ts]
after: [T-4043]
usage:
  source: log
  seconds: 237
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 39
      output: 16113
      cache_read: 2449751
      cache_write: 72694
      cost: 1.2586
---
# T-4063 Let Escape close a menu whose every entry is disabled

## Work

`Menu.svelte` focuses its first enabled entry when it opens and handles Escape only while focus is inside it. A menu whose every entry is disabled, as the Assistant page's tile menu is while its conversation's turn runs (T-4043's walk found it), takes no focus, so Escape does not close it. Focus the menu itself when no entry is enabled; it already takes focus with `tabindex="-1"`. Waits for T-4043, whose walk found it.

## Done when

A test opens a menu with only a disabled entry, presses Escape, and sees it closed with `escape`, and the flaiover tiers pass under `flai test` on the files.

## Notes
