---
id: T-4362
type: task
nature: improvement
title: Bring the design and the docs up to the story rebase merge and the rebased rule
status: done
parent: S-1027
owner: alex
created: 2026-12-22T12:53:19Z
updated: 2026-12-22T16:32:18Z
transitions:
  - to: ready
    at: 2026-12-22T16:24:45Z
    by: agent-S-1027
  - to: in-progress
    at: 2026-12-22T16:24:45Z
    by: agent-S-1027
  - to: done
    at: 2026-12-22T16:32:18Z
    by: agent-S-1027
stream: S-1027
tags: [cli]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, design/system/template.md, design/system/workflow.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md]
after: [T-4356, T-4361]
usage:
  source: log
  seconds: 453
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 737
      output: 46819
      cache_read: 9816528
      cache_write: 348485
      cost: 4.8274
---
# T-4362 Bring the design and the docs up to the story rebase merge and the rebased rule

## Work

S-1027: the living design and the user docs say what the story built, citing T-4357's ADR.

- `design/system/strategic-agents.md` § The merger (S-1018): add a section on the merger's run on a story's rebase merge. Cover what starts it, the host action, the scope its guard holds it to, approval B, and the fallback.
- `design/system/flai-cli.md` § The close-out job and the sync it runs: a stop on conflicts goes to the merger and resumes once approved. Describe the `--story` flag of `flai upgrade status`, `resolve`, and `block`.
- `design/system/template.md` § The upgrade session: the model is shared with a story's rebase merge under `.flai-cache/merge/`.
- `design/system/workflow.md`: the `rebased` rule as T-4356 left it, and the rebase-and-resolve job's and the lane's send-back on conflicts now handing to the merger.
- `docs/users/flai.md`, under the close-out and sync sections: what an agent sees when the merger has its conflicts, and how the rebase resumes. Regenerate `docs/users/flai-reference.md` for the new flags. Add the new host action to `docs/operators/index.md` beside `template-upgrade`.
- Where text would go into a table row another open story edits, write it in a section of its own (D-0734).

## Done when

- Each document above describes the behaviour as built and links T-4357's ADR.
- `flai check --strict` and the markdown lint pass, and `flai-reference.md` matches the commands.

## Notes
