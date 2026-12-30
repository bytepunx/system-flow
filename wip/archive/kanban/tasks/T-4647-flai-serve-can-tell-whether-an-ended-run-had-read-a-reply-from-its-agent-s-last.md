---
id: T-4647
type: task
nature: remediation
title: flai serve can tell whether an ended run had read a reply, from its agent's last look at the inbox
status: done
parent: S-1081
owner: alex
created: 2026-12-29T22:00:35Z
updated: 2026-12-30T04:51:28Z
transitions:
  - to: ready
    at: 2026-12-30T04:30:24Z
    by: agent-S-1081
  - to: in-progress
    at: 2026-12-30T04:30:24Z
    by: agent-S-1081
  - to: done
    at: 2026-12-30T04:51:27Z
    by: agent-S-1081
stream: S-1081
tags: [cli]
touches: [flai/internal/serve/reply_read.go, flai/internal/serve/reply_read_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/inbox/look.go, flai/internal/inbox/look_test.go]
after: [T-4645]
usage:
  source: log
  seconds: 1263
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 172
      output: 5425
      cache_read: 1551142
      cache_write: 50074
      cost: 0.8198
---
# T-4647 flai serve can tell whether an ended run had read a reply, from its agent's last look at the inbox

## Work

- In `flai/internal/inbox/inbox.go`, export a read-only function that answers whether an agent's cursor has passed an entry on a thread: its `Seen` is later than the entry's second, or is that second and its `Keys` hold the thread's change at that time. It also gives the time of the look, and says when there is no readable cursor. It never writes the cursor.
- In a new `flai/internal/serve/reply_read.go`, write the one rule the planner's and the story's agent's starts both use: whether a run had read a reply, from the run's agent, its start, its end, and the reply. It follows T-4645's ADR: a reply written after the run's end is unread, a look later than the run's end counts as no look on record, and with none the rule falls back to the run's start.

It waits for T-4645, whose ADR gives the rule.

## Done when

- Table tests over the rule cover a look after the reply (read), a look before it (unread), a look in its second that reported it (read), and one in its second that did not (unread).
- They cover a look later than the run's end, for a reply written after that end and for one written during the run: both are unread.
- They cover the failure cases: no cursor file, a file that is not JSON, a cursor with an empty or malformed `seen`, and a run whose start or end cannot be parsed. Each falls back as the ADR says and none panics.
- A reply written before the run started, or in the second it started, is read whatever the cursor says.
- A test shows that asking leaves the cursor file unchanged.
- `scripts/flai-test.sh` passes for `internal/inbox` and `internal/serve`.

## Notes
