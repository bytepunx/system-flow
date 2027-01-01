---
id: T-4939
type: task
nature: feature
title: The threads package holds the summary rules in one place, and refuses a decision whose verdict or reason breaks one
status: done
parent: S-1142
owner: alex
created: 2027-01-01T02:48:06Z
updated: 2027-01-01T18:48:49Z
transitions:
  - to: ready
    at: 2027-01-01T18:44:33Z
    by: agent-S-1142
  - to: in-progress
    at: 2027-01-01T18:44:33Z
    by: agent-S-1142
  - to: done
    at: 2027-01-01T18:48:49Z
    by: agent-S-1142
stream: S-1142
tags: [cli]
touches: [flai/internal/threads/summary.go, flai/internal/threads/summary_test.go, flai/internal/threads/decide.go]
usage:
  source: log
  seconds: 256
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 92
      output: 3657
      cache_read: 448665
      cache_write: 32272
      cost: 0.4214
    - model: claude-sonnet-5-6
      input: 30
      output: 17600
      cache_read: 663507
      cache_write: 156966
      cost: 0.6348
---
# T-4939 The threads package holds the summary rules in one place, and refuses a decision whose verdict or reason breaks one

## Work

Write the rules of ADR-0433 section 11 once, in `flai/internal/threads/summary.go`. The refusal on writing and `flai check` both call it, so that they cannot differ. It waits for no other task.

**What it judges**, given a decision's fields, and what it gives back: every rule broken, not the first alone, each with the field, the rule, and by how much.

| Rule | Limit | Refused on writing |
|------|-------|--------------------|
| The verdict is there, in its own field | One line | Yes, since S-1136 |
| The verdict is short | 25 words | Yes |
| The verdict has no ID | None | Yes |
| The reason is short | 120 words | Yes |
| No ID stands alone in the choice, an option passed over, or the reason | None | No: `flai check` reports it |

- **A word** is a run of characters between spaces with a letter or a digit in it. So a dash alone is none, and a path or a linked word is one.
- **An ID** is one of this project's records: an epic, story, task, issue, thread, conversation, ADR, digest entry, or preference, by its prefix and number. `UTF-8` and `SHA-256` are none.
- **An ID stands alone** when its sentence, list entry, or field holds nothing but IDs, the names of their kinds, such as "story" or "thread", and joining words, such as "see", "per", "as", and "and". "Per ADR-0433." stands alone. "ADR-0433 leaves the order open." does not.
- Judge only what the delegate wrote. Leave out the class, the source, and the words flai itself puts in a field, such as the recommendation a confirmation names.

Call it from the function in `decide.go` that says whether a decision may be made, with its other refusals and before anything is written. A waiver of S-1137 is written on the story first, so the refusal must come before that too. Every form of a decision is held to the rules. An entry by which the delegate leaves a thread is no decision, and is not.

A refusal reads like this, one line for each rule broken, and quotes no more of the text than the IDs:

```text
the verdict has 31 words, 6 over the limit of 25
the verdict names TH-1836 and S-1136: say in words what they are, and leave the IDs to the reason or the source
the reason has 140 words, 20 over the limit of 120
```

## Done when

- Tests take a verdict of 25 words and a reason of 120, and refuse 26 and 121, naming the field and by how much.
- Tests refuse an ID of each kind in a verdict, and take `UTF-8`, a date, and a version there.
- A test breaks three rules at once and finds all three in the one refusal.
- Tests find an ID that stands alone in each of the three fields, two joined by "and", and one as a whole option passed over. They find none where words say what the ID is, before it or after it.
- Tests confirm a recommendation and find no rule broken by the words flai writes for it.
- Failure cases are covered, each with the thread's file unchanged: no verdict, one of spaces or punctuation alone, one of two lines, and a verdict both too long and holding a secret's shape, whose refusal shows nothing of the secret.
- An ID that stands alone does not stop the decision from being written.
- `flai test` passes on the paths.

## Notes
