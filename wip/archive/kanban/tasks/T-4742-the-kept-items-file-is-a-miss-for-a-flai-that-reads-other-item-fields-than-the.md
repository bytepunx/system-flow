---
id: T-4742
type: task
nature: improvement
title: The kept items file is a miss for a flai that reads other item fields than the flai that wrote it
status: done
parent: S-1099
owner: alex
created: 2026-12-30T13:22:50Z
updated: 2026-12-31T04:34:53Z
transitions:
  - to: ready
    at: 2026-12-31T04:31:00Z
    by: agent-S-1099
  - to: in-progress
    at: 2026-12-31T04:31:00Z
    by: agent-S-1099
  - to: done
    at: 2026-12-31T04:34:53Z
    by: agent-S-1099
stream: S-1099
tags: [cli]
touches: [flai/internal/workitem/kept.go, flai/internal/workitem/kept_test.go]
usage:
  source: log
  seconds: 233
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 94
      output: 3586
      cache_read: 641937
      cache_write: 32596
      cost: 0.4613
---
# T-4742 The kept items file is a miss for a flai that reads other item fields than the flai that wrote it

## Work

In the first layer: it waits for no task and shares no path with the check's task.

The branch's flai and the host's flai share one cache of parsed items, `.flai-cache/items-<folder>.jsonl`. Both accept a file of the same `keptVersion`, whichever wrote it. When a story adds a field and leaves that number, two things go wrong:

- The flai that knows the field reads it back as unknown. That held the lane on 2026-12-29, until the operator raised the number on main (D-0807).
- The flai that does not know it restores an item without the field and without a trace of it in the unknown fields, because `json.Unmarshal` passes over the key. A write from that item would drop the field. Read in the code, not observed: confirm it with a test first.

Make the header carry what the writing flai reads, such as a hash of the item fields and their blocks' keys, taken from the code. A file whose header differs is a miss for the whole file, as another version is. Raise `keptVersion` once, so that an older flai, which does not read the new header key, never takes a new file. Rewrite the constant's comment: a new field no longer needs the number raised, and a change of the file's lines still does.

## Done when

- A test shows a kept file written by a flai with other item fields is a miss: every item is parsed again, and a field the reader knows is on the item and not among the unknown ones.
- A test shows the other direction: a field the reader does not know, written to the kept file by a flai that knows it, is among the reader's unknown fields, and a save gives it back unchanged.
- A test covers a header with no fields key, and one with a damaged value: each is a miss, never an error.
- A test shows the value changes when a field is added to an item or to a block of it, so nobody has to remember to raise a number.
- A file the same flai wrote is still restored with no parse, as the present tests check.
- `flai test` passes on the changed files.

## Notes
