---
id: T-4921
type: task
nature: feature
title: The threads package writes and reads the operator's overrule of a decision, also on a finished item's thread, which stays resolved
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:36:10Z
updated: 2027-01-02T01:54:15Z
transitions:
  - to: ready
    at: 2027-01-02T01:24:20Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T01:24:31Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T01:54:15Z
    by: agent-S-1140
stream: S-1140
tags: [cli]
touches: [flai/internal/threads/overrule.go, flai/internal/threads/overrule_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/decide.go]
usage:
  source: log
  seconds: 1784
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 383
      output: 40903
      cache_read: 3597765
      cache_write: 457360
      cost: 4.0022
    - model: claude-sonnet-5-6
      input: 67
      output: 55266
      cache_read: 3927532
      cache_write: 501797
      cost: 2.2
---
# T-4921 The threads package writes and reads the operator's overrule of a decision, also on a finished item's thread, which stays resolved

## Work

Give the overrule of ADR-0433 section 10 its entry, in `flai/internal/threads/overrule.go` beside the decision. This task writes the thread alone. What else an overrule does is a later task's. It waits for no other task.

**What it writes.** An entry headed `### <time> <operator> (overrule)`. Its paragraphs are fixed, each opening with its name:

| Paragraph | What it holds |
|-----------|---------------|
| `Overrules:` | The decision, by its time and author, and its verdict |
| `Answer:` | The operator's answer, in their words |
| `Preference:` | The number of the preference they gave with it; left out when they gave none |
| `For the agent:` | One sentence by flai: undo what was built on the decision, and go by the answer. Left out on a finished item, where no agent works |

The caller may give further paragraphs of flai's own, such as the files an allow let through or the draft story that follows.

**What it does to the thread** depends on the item, and this package says which case holds:

| The item | The thread |
|----------|------------|
| Open, or the thread is on a document | Reopened when it was resolved, with the status `answered` |
| Done or cancelled, archived or not | Takes the entry and keeps the status `resolved` |

A task that is done while its story is open counts as open, as `LeftOn` in `sweep.go` has it: the story's agent still works there. The refusal of a plain reply on a finished item's thread stays as it is (ADR-0365). The overrule is the one entry such a thread takes.

**What it refuses**, writing nothing:

- a thread with no decision, and one the delegate left and did not decide;
- a decision that was overruled already. The refusal says to reply on the thread, or on a finished item to change the draft story that the first one made;
- a decision that is no longer the newest on the thread, when the caller names the one they read by its time;
- an author who is none of the operator's names, and an empty answer.

**What it gives readers.** An entry carries the overrule as data: the decision it overrules, the answer, and the preference. One exported reading lists a thread's decisions, each with the overrule that reversed it, if any. The ledger, the delegate's trigger, and the rate of a later story all ask it. Every reader that takes the operator's entry as an answer takes this one so. It ends the wait for an act the decision left to them.

Add `(overrule)` to the marks that no author's name may end in.

## Done when

- Tests overrule a confirmation, an answer, and a decision with an act that still waits. They read each entry back with its fields, on an open thread and on a resolved one of an open item.
- Tests overrule on a done, a cancelled, and an archived item, and find the thread resolved and `flai check` with nothing to say of it. A plain reply there is still refused.
- Tests find a done task's thread reopened while its story is open, and not after the story is done.
- Tests find the overrule among the operator's answers: as a reply to the thread's owner, and as the operator's reply on a story in review.
- Tests cover each refusal above and find the file unchanged, and a thread with two decisions where the first was overruled and the second stands.
- An entry by the operator without the mark overrules nothing, and an author's name with the mark is refused in each write.
- The entry passes the markdown lint, also with an answer that holds a list or a line like a heading.
- `flai test` passes on the paths.

## Notes
