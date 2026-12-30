---
id: T-4478
type: task
nature: improvement
title: The branch name story/S-nnnn links its story in the editor and the explorer, and the merge page links its story
status: done
parent: S-1054
owner: alex
created: 2026-12-23T05:56:44Z
updated: 2026-12-30T09:34:31Z
transitions:
  - to: ready
    at: 2026-12-30T09:28:13Z
    by: agent-S-1054
  - to: in-progress
    at: 2026-12-30T09:28:15Z
    by: agent-S-1054
  - to: done
    at: 2026-12-30T09:34:31Z
    by: agent-S-1054
stream: S-1054
tags: [dashboard]
touches: [flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/explorer/SourcePicker.svelte, flaiover/src/lib/components/explorer/SourcePicker.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, "flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/merge/merge.svelte.test.ts]
after: [T-4476]
usage:
  source: log
  seconds: 376
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 211
      output: 9561
      cache_read: 3070565
      cache_write: 76263
      cost: 1.3571
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 1
          cache_read: 32435
          cache_write: 1108
          cost: 0.0126
---
# T-4478 The branch name story/S-nnnn links its story in the editor and the explorer, and the merge page links its story

## Work

Criteria 5, 6, and 7. It waits for T-4476, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's `IdLink`.

- `DocEditor.svelte`, `explorer/SourcePicker.svelte`, and `explorer/ExampleList.svelte`: in `story/S-nnnn`, `story/` stays text and the ID links.
- These three links open in a new tab. Each is an `<a>` with `idHref`, since `IdLink` takes no target. Leaving the explorer page loses the answers typed there and the width, and a link followed in the editor's dialog would change the page behind it.
- `routes/merge/[id]/+page.svelte`: "No rebase merge of S-nnnn is open" links the story. The heading's story stays text, as table F says.

## Done when

- Each test finds a link for the story it names, and the branch name still reads `story/S-nnnn`.
- Tests find that the three branch links open in a new tab.
- Tests also cover a document and an example saved on main, which show no link, and a merge page whose address holds no story ID, which stays text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Changed by planner-S-1054 on 2026-12-30, as approved on TH-1736.
