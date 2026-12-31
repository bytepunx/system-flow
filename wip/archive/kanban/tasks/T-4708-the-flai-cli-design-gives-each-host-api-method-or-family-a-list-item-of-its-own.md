---
id: T-4708
type: task
nature: improvement
title: The flai CLI design gives each host API method or family a list item of its own, in place of one table row for all of them
status: done
parent: S-1092
owner: alex
created: 2026-12-30T12:43:58Z
updated: 2026-12-30T16:16:29Z
transitions:
  - to: ready
    at: 2026-12-30T15:51:57Z
    by: agent-S-1092
  - to: in-progress
    at: 2026-12-30T15:51:57Z
    by: agent-S-1092
  - to: done
    at: 2026-12-30T16:16:29Z
    by: agent-S-1092
stream: S-1092
tags: [cli]
touches: [design/system/flai-cli.md]
after: [T-4705]
usage:
  source: log
  seconds: 1472
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 483
      output: 5487
      cache_read: 667374
      cache_write: 52172
      cost: 0.6278
---
# T-4708 The flai CLI design gives each host API method or family a list item of its own, in place of one table row for all of them

## Work

Waits for T-4705, whose third decision this builds.

The row of `flai hostapi` in the Commands table of `design/system/flai-cli.md` is one line of 31 KB that describes the host API's methods. I-0551's third instance names it among S-1046's conflicts.

- Keep in the row what the command does: its arguments, its output, and its exit codes, with a link to the new section.
- Move the text on the methods to a section of its own, with one list item per method, or per family of methods that share a prefix and a description. Sort the items by method.
- Move the words, do not rewrite them. Change only what the move needs: "since S-nnnn" clauses that joined one sentence to the next, and links.
- Leave the sentences that name `METHOD_RELEASES` as they are. T-4712 corrects them once the code is in.

## Done when

- The row is short enough to read as a table cell, and no method is described in it.
- Every method, link, story ID, and ADR the row named is in the section.
- The items are sorted by method, and a new method's text is a new item or a change to its own family's.
- `flai check --strict` and the markdown lint are clean for the story, and no link to the row from another document is broken.

## Notes
