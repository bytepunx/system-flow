---
id: T-4276
type: task
nature: feature
title: Read the rework sources for flai stats, warn of an unreadable one, and print the rework heading, with its docs
status: done
parent: S-1009
owner: alex
created: 2026-12-18T00:02:25Z
updated: 2026-12-18T19:22:36Z
transitions:
  - to: ready
    at: 2026-12-18T18:56:17Z
    by: agent-S-1009
  - to: in-progress
    at: 2026-12-18T18:56:22Z
    by: agent-S-1009
  - to: done
    at: 2026-12-18T19:22:36Z
    by: agent-S-1009
stream: S-1009
tags: [cli]
touches: [flai/internal/statsread/statsread.go, flai/internal/statsread/statsread_test.go, flai/cmd/stats.go, flai/cmd/stats_test.go, docs/users/flai.md, docs/users/flai-reference.md]
after: [T-4274]
usage:
  source: log
  seconds: 1574
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1778
      output: 29376
      cache_read: 7699650
      cache_write: 155959
      cost: 3.0854
---
# T-4276 Read the rework sources for flai stats, warn of an unreadable one, and print the rework heading, with its docs

## Work

In `flai/internal/statsread/statsread.go`, pass the section's sources into the options T-4274 added:

- the whole serve journal, read once with the close-outs;
- the conflict log;
- the merge queue's events;
- the send-back reasons, which come with the items.

Warn on stderr of each source that cannot be read, naming it and what is left out, as the conflict log's warning does. Test it in `statsread_test.go`.

In `flai/cmd/stats.go`, add `printRework` after the close-outs:

- a `rework:` heading, then a line per week: landed, revalidations, per landed, sent back by cause, rework and job time;
- the repeated stories after the weeks;
- nothing when the section is absent.

Add `rework` to the command's help, where it lists the sections, and write `docs/users/flai-reference.md` again with `make flai-reference`. Test the heading in `stats_test.go`.

In `docs/users/flai.md`, after the close-outs paragraph, say:

- what the section reports and where each figure comes from;
- how to read it before and after a change to the board: the weeks before a change are its baseline, and the definitions follow the state the acceptance leaves from, so they read the same across the change.

Waits for T-4274: it reads and prints the types that task adds.

## Done when

- `flai test` on these paths passes, `TestReferenceIsCurrent` included.
- `flai stats` prints the `rework` heading over a fixture repository with a journal, and warns and prints no rework values for a source it cannot read.

## Notes
