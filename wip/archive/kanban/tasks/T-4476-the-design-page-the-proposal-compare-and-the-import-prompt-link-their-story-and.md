---
id: T-4476
type: task
nature: improvement
title: The design page, the proposal compare, and the import prompt link their story, and the design page drops its itemHref
status: done
parent: S-1054
owner: alex
created: 2026-12-23T05:56:34Z
updated: 2026-12-30T09:26:18Z
transitions:
  - to: ready
    at: 2026-12-30T09:20:02Z
    by: agent-S-1054
  - to: in-progress
    at: 2026-12-30T09:20:04Z
    by: agent-S-1054
  - to: done
    at: 2026-12-30T09:26:18Z
    by: agent-S-1054
stream: S-1054
tags: [dashboard]
touches: [flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts, flaiover/src/lib/components/ImportPrompt.svelte, flaiover/src/lib/components/ImportPrompt.svelte.test.ts]
after: [T-4475]
usage:
  source: log
  seconds: 374
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 189
      output: 8583
      cache_read: 2756669
      cache_write: 68466
      cost: 1.2183
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 1
          cache_read: 32436
          cache_write: 1108
          cost: 0.0126
---
# T-4476 The design page, the proposal compare, and the import prompt link their story, and the design page drops its itemHref

## Work

Criteria 3 (import prompt), 4, and 7. It waits for T-4475, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's module and `IdLink`.

- `routes/design/+page.svelte`: the story whose design system is read links, and the page's `itemHref` gives way to the module's `idHref`.
- `design/ProposalCompare.svelte`: each mention of the proposal's story links.
- `ImportPrompt.svelte`: the story an import's formula made links, inside its `<code>`. The link is `projectHref(idHref(story), result.key)`, drawn once `projectState.list` shows that project connected.

## Done when

- Each test finds a link for the story it names, and the design page has no `itemHref` of its own.
- Tests also cover an import whose project has not connected, which shows the story as text, and an import that made no story.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Changed by planner-S-1054 on 2026-12-30, as approved on TH-1736.
