---
id: T-4916
type: task
nature: feature
title: Every pack primed for the delegate holds each preference that applies, whole, whatever the budget
status: done
parent: S-1139
owner: alex
created: 2027-01-01T02:26:15Z
updated: 2027-01-01T14:01:21Z
transitions:
  - to: ready
    at: 2027-01-01T13:46:17Z
    by: agent-S-1139
  - to: in-progress
    at: 2027-01-01T13:46:18Z
    by: agent-S-1139
  - to: done
    at: 2027-01-01T14:01:20Z
    by: agent-S-1139
stream: S-1139
tags: [cli]
touches: [flai/internal/context/strategic.go, flai/internal/context/preferences.go, flai/internal/context/preferences_test.go, flai/internal/context/context.go, flai/internal/context/design.go, flai/internal/context/story.go]
after: [T-4912]
usage:
  source: log
  seconds: 902
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 227
      output: 5310
      cache_read: 683849
      cache_write: 28820
      cost: 0.4744
---
# T-4916 Every pack primed for the delegate holds each preference that applies, whole, whatever the budget

## Work

Load the record into the pack of the role `decide`, which the delegate primes with at the start of every run. It waits for T-4912, whose reading says which entries apply.

- The pack holds the document whole but for the struck entries: what it says above the entries, and every entry that applies. It comes before the briefs, as what an item names does in the planner's pack, and its reason says that these are the operator's standing preferences.
- The budget never leaves it out or turns it into a brief. In this repository the conventions alone exceed the budget, and a pack over its budget still holds all of them.
- It is loaded for the delegate whatever topics its role file names, and is not briefed a second time.
- The pack's header says for the delegate that it holds the preferences, and how many.
- A record with a problem is loaded as the file stands, struck entries included, with a line that says what is wrong. The delegate must not run as if there were none.
- A project without the record gets the pack it got before.

Every other role's pack stays as it is: for them the record is a design document like any other.

## Done when

- Tests prime the delegate in a project with the record and find each entry that applies, whole, once, and no struck one, by command and through the MCP tool's parts.
- A test gives a budget smaller than the conventions, and one where the record alone exceeds it, and finds every entry in both.
- Failure cases are covered: no record, one with no entry, one whose entries are all struck, one with a broken entry, and one that cannot be read, which the pack names.
- Tests find the packs of the planner, the orchestrator, the analyzer, and the curator as they were but for the record being one more design document.
- `flai test` passes on the paths.

## Notes
