---
id: T-4923
type: task
nature: feature
title: The digest records an overrule as the operator's answer, beside the decision it reversed
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:36:32Z
updated: 2027-01-02T03:05:10Z
transitions:
  - to: ready
    at: 2027-01-02T01:55:06Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T01:55:06Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T03:05:10Z
    by: agent-S-1140
stream: S-1140
tags: [cli]
touches: [flai/internal/digest/answer.go, flai/internal/digest/answer_test.go, flai/internal/digest/onanswer.go, flai/internal/digest/onanswer_test.go, flai/internal/digest/seed.go]
after: [T-4921]
usage:
  source: log
  seconds: 4204
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 143
      output: 15258
      cache_read: 1342084
      cache_write: 170610
      cost: 1.493
---
# T-4923 The digest records an overrule as the operator's answer, beside the decision it reversed

## Work

The digest keeps what the operator answered, and an overrule is their answer. It waits for T-4921, whose reading of an overrule it asks.

In `flai/internal/digest/answer.go`:

- An overrule is an answer of the operator's. Its text is their answer alone, without the paragraphs flai writes around it.
- The digest records it as it records an answer against a pending recommendation: with the text that was overruled, which here is the decision's choice. So the entry shows both.
- Where the decision had confirmed a recommendation, the text that was overruled is that recommendation.
- It holds for a thread on a finished item too, where the thread stays resolved.
- A permission prompt gives no entry, as today.

Every way of answering writes the digest entry through one function, and the overrule uses it too. Where an entry cites the thread already, the overrule is added to it.

## Done when

- Tests overrule a decision that confirmed a recommendation, one that overruled it, and one that answered a thread with none. Each gives an entry with the operator's answer and the text that was overruled.
- Tests find the entry for a thread on a done item, and an addition to the entry that cited the thread.
- Failure cases are covered: a permission prompt, a thread the operator opened, an overrule that holds only a list, and a plain reply by the operator after a decision, which reads as before.
- `flai digest seed` and the entry written at once give the same text.
- `flai test` passes on the paths.

## Notes
