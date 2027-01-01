---
id: T-4914
type: task
nature: feature
title: flai check reports an entry of the preferences record with no thread, a repeated number, or a field missing
status: done
parent: S-1139
owner: alex
created: 2027-01-01T02:26:02Z
updated: 2027-01-01T14:01:05Z
transitions:
  - to: ready
    at: 2027-01-01T13:46:16Z
    by: agent-S-1139
  - to: in-progress
    at: 2027-01-01T13:46:17Z
    by: agent-S-1139
  - to: done
    at: 2027-01-01T14:01:05Z
    by: agent-S-1139
stream: S-1139
tags: [cli]
touches: [flai/internal/check/check_records.go, flai/internal/check/check.go, flai/internal/check/preferences_test.go, flai/internal/check/concurrent_test.go]
after: [T-4912]
usage:
  source: log
  seconds: 888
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
# T-4914 flai check reports an entry of the preferences record with no thread, a repeated number, or a field missing

## Work

Add a rule to `flai check` beside the one for the digest, over the reading T-4912 writes, which this waits for. It catches a record someone edited by hand.

- `preferences.entry`, an error, for each problem the reading gives: no thread, a number used twice, struck entries included, a field missing or given twice, a kind that is neither `stated` nor `inferred`, and a strike that does not say who and when. It also reports an entry that names a thread the project does not have.
- `preferences.secret`, an error, for text with a secret's shape. It names the field and never the text.

Each finding gives the line and what to do. A project without the record gets no finding, and neither does one whose record has no entry. The rule reads the record afresh each time: it is one small file.

Add no switch and no setting for it.

## Done when

- A test gives each problem above its finding, at its line, with the right rule, and finds the sound entries beside it passed.
- Tests find nothing for a project without the record, with an empty one, and with a sound one, and nothing for a thread that is resolved or on a finished item.
- Failure cases are covered: a record that cannot be read, one with no front matter, and a secret in a struck entry, whose finding holds no part of it.
- `flai check --story` reports the finding for a story that changes the record and leaves it out for one that does not, as it does for other documents.
- `flai test` passes on the paths.

## Notes
