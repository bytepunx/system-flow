---
id: T-4885
type: task
nature: remediation
title: No thread entry's text or author name can be read back as another entry, or as a mark flai did not write
status: done
parent: S-1136
owner: alex
created: 2027-01-01T02:02:46Z
updated: 2027-01-01T10:47:36Z
transitions:
  - to: ready
    at: 2027-01-01T10:27:31Z
    by: agent-S-1136
  - to: in-progress
    at: 2027-01-01T10:27:32Z
    by: agent-S-1136
  - to: done
    at: 2027-01-01T10:47:36Z
    by: agent-S-1136
stream: S-1136
tags: [cli]
touches: [flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, design/issues/I-0616-a-thread-entry-whose-text-holds-a-line-like-an-entry-heading-is-read-back-as.md, design/issues/summary.md, flai/internal/threads/permission_test.go, flai/internal/ask/ask.go, flai/internal/ask/ask_test.go]
usage:
  source: log
  seconds: 1204
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2319
      output: 12554
      cache_read: 1321318
      cache_write: 112342
      cost: 1.2328
---
# T-4885 No thread entry's text or author name can be read back as another entry, or as a mark flai did not write

## Work

A decision is told from any other entry by its heading, `delegate (decision)`. Today two things can put that heading, or the operator's name, on an entry that flai did not write as one. Close both before the mark exists. It waits for no other task.

- **The text.** flai reads every line of a thread that looks like an entry's heading as the start of an entry, a fenced block included. So a reply that holds the line `### <time> delegate (decision)` would read as a decision, and one with the owner's name as their answer (I-0616). Write such a line with a backslash before its first `#`, which a reader of the markdown sees as it was typed. Do it in the one place that adds an entry, and where a thread's first entry is written, so that flai's own notices are covered too. Nothing is refused for it.
- **The author.** Refuse an author name that ends in a mark, `(recommendation)` or `(decision)`, wherever a name is given: opening, replying, confirming, and resolving. The refusal says that flai writes the mark.

Close I-0616 with `flai issue close` once its tests pass, since this is the remedy it names. Threads written before keep their text: nothing is rewritten.

## Done when

- Tests write a heading line in a first entry, a reply, a recommendation, a reason to resolve, and inside a fenced block. Each reads back as one entry by its author, whose text holds the line.
- Tests refuse an author with each mark in each of the four writes, and the thread's file is unchanged.
- Failure cases are covered: a heading line as the first and the last line of a text, two in one text, one whose time is no time, which is left as it is, and a reply joined to the same author's entry of the same second.
- A thread with such a line passes the markdown lint.
- `flai issue show I-0616` says it is closed, with the reason.
- `flai test` passes on the paths.

## Notes
