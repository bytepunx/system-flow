---
id: T-4743
type: task
nature: improvement
title: The design, the guides, and the code-quality rules say how a story uses the front-matter field it adds on its own item
status: done
parent: S-1099
owner: alex
created: 2026-12-30T13:23:02Z
updated: 2026-12-31T05:22:47Z
transitions:
  - to: ready
    at: 2026-12-31T05:13:31Z
    by: agent-S-1099
  - to: in-progress
    at: 2026-12-31T05:13:32Z
    by: agent-S-1099
  - to: done
    at: 2026-12-31T05:22:47Z
    by: agent-S-1099
stream: S-1099
tags: [cli]
touches: [design/system/work-hierarchy.md, design/system/flai-cli.md, design/system/server-performance.md, docs/users/flai.md, docs/operators/index.md, design/conventions/code-quality.md]
after: [T-4741, T-4742]
usage:
  source: log
  seconds: 555
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 115
      output: 4390
      cache_read: 785752
      cache_write: 39899
      cost: 0.5646
---
# T-4743 The design, the guides, and the code-quality rules say how a story uses the front-matter field it adds on its own item

## Work

Waits for T-4741 and T-4742, whose behaviour it describes.

- `design/system/work-hierarchy.md` § Fields an older flai does not know: when `flai check` advises rather than fails, by the ADR, and the steps by which a story uses its new field on its own item:
  1. Commit the field and its line in `front-matter-fields.txt` on the story's branch.
  2. Write the field with the worktree's flai, `scripts/flai.sh`. The MCP tools are the installed flai's, which has no parameter for it but keeps it on a write.
  3. Write it on the story's own item and its tasks alone until the story lands.
- The same section says what the steps do not reach: a story whose agent runs in a container, where `wip/` is read-only and every write goes through the installed flai, and a field written inside a block an older flai already reads, such as `agent`, which that flai drops on a write.
- `design/system/flai-cli.md`: the `flai check` row, and the kept items file in the paragraph on listing items.
- `design/system/server-performance.md` § Kept items read one line per item: the header's new key and the version.
- `docs/users/flai.md` and `docs/operators/index.md`: the two passages that call every unknown field an error.
- `design/conventions/code-quality.md`, below the marker under Project additions: one short rule that names the steps' section, so that the agent of a story that adds a field reads it.

Give each its own sentence or list item, in the present tense, as `documentation.md` asks.

## Done when

- Each of the six documents agrees with the code of T-4741 and T-4742, and `updated` is bumped where the file carries it.
- No document still says that every unknown field on a work item is an error.
- The steps are written once, in `work-hierarchy.md`, and the others link to them.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
