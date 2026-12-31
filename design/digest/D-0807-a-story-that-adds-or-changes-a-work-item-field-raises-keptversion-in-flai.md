---
id: D-0807
title: A story that adds or changes a work-item field raises keptVersion in flai/internal/workitem/kept.go, since a flai that knows the field otherwise reads the item cache an older flai wrote and still reports the field unknown
kind: cause
sources: [TH-1690, S-1064, S-1076, S-1099]
topics: [workflow, flai, go, code]
paths: [flai/internal/workitem/kept.go, flai/internal/workitem/front-matter-fields.txt]
date: 2026-12-29
status: absorbed
absorbed_by: "design/system/server-performance.md#kept-items-read-one-line-per-item-s-0676"
asked_again: []
cited: [S-1005, S-1099, T-4259, T-4742, T-4744, TH-1721, TH-1777]
---

# D-0807 A story that adds or changes a work-item field raises keptVersion in flai/internal/workitem/kept.go, since a flai that knows the field otherwise reads the item cache an older flai wrote and still reports the field unknown

S-1064 added the `evidence` field to work items and left `keptVersion` at 2. That number is the format of the kept items files, `.flai-cache/items-*.jsonl`, flai's cache of parsed items. A file of another version is a miss, and the constant's comment says to raise it whenever `Item`, or a type it holds, changes.

The validating lane then pulled nothing from 2026-12-29T02:26:15Z. The orchestrator gave the cause on TH-1690:

```text
The host's flai 1.136.1 does not know `evidence`. It wrote both stories to
.flai-cache/items-wip-kanban-stories.jsonl with `evidence` marked unknown.
The lane checks again with a flai built from main, which knows the field.
That flai reads the same cache and repeats the old answer.
```

The operator, alex, raised `keptVersion` to 3 on main in commit e58fa0e01, and the hold cleared. It had to be done on main, since a story carrying the change would have waited behind the same hold. The orchestrator advised against two other ways out: removing the `evidence` blocks loses the records and the hold comes back with the next tick, and a deleted cache file is written again by the host's flai.

So a story that adds a field raises `keptVersion` in the same change as `front-matter-fields.txt`. This clears only the stale cache. The host's own older flai still refuses the field: see D-0806.

S-1099 replaced this rule on 2026-12-31 and took `keptVersion` to 4. The header of a kept items file now names a hash of the fields its writer reads, so a file written by a flai that reads others is a miss. `keptVersion` is raised only when the file's lines change, or the same front matter is read differently ([server-performance.md](../system/server-performance.md#kept-items-read-one-line-per-item-s-0676)).

Sources: TH-1690, S-1064, S-1076, S-1099.
