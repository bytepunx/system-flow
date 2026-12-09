---
id: T-3806
type: task
nature: remediation
title: Keep a namespace's held_since across deploys in place and count namespaces kept from review apart in kluster.List
status: done
parent: S-0896
owner: alex
created: 2026-12-09T00:32:50Z
updated: 2026-12-09T05:19:17Z
transitions:
  - to: ready
    at: 2026-12-09T05:06:55Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T05:06:56Z
    by: system-flow
  - to: done
    at: 2026-12-09T05:19:17Z
    by: agent-S-0896
stream: S-0896
tags: [kluster, go]
touches: [flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go]
after: [T-3803]
usage:
  source: log
  seconds: 741
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 179
      output: 6632
      cache_read: 1448284
      cache_write: 75593
      cost: 0.8732
---
# T-3806 Keep a namespace's held_since across deploys in place and count namespaces kept from review apart in kluster.List

## Work

In `flai/internal/kluster/deploy.go`, add `HeldSince` to `Record` (`held_since`). The first deploy of a namespace sets it. A deploy in place carries it from the record it replaces, and a teardown drops it with the record. A record written before the field reads its `StartedAt`.

Add one predicate in package `kluster`, used by `List` here and by flai serve in later tasks. It says whether a story's namespace counts against `kluster.agent_namespaces`, given the story's state kind, the time of its latest entry into that state, and the state it came from. A namespace held since before an entry from a later state, a send-back from review, does not count. Give `ListOptions` what the predicate needs from the story. Count only the namespaces that count in `Live` and `Holding`. Name the kept ones in a new `Listing` field, such as `Kept`.

Waits for T-3803, whose ADR fixes the rule and the field's name.

## Done when

- A test shows a deploy in place keeps `HeldSince`, and a teardown and new deploy sets it afresh.
- A test shows `List`, with a story sent back from review whose namespace predates the send-back, names that story in the kept field, not in `Holding`, and counts it out of `Live`.
- A test shows a story pulled into in-progress that deploys still counts.
- `flai test` on the changed paths passes.

## Notes
