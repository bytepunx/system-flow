---
id: T-4886
type: task
nature: feature
title: The threads package writes and reads a decision of the delegate's, sets or checks its classes, and refuses one it may not make
status: done
parent: S-1136
owner: alex
created: 2027-01-01T02:03:06Z
updated: 2027-01-01T10:52:16Z
transitions:
  - to: ready
    at: 2027-01-01T10:50:04Z
    by: agent-S-1136
  - to: in-progress
    at: 2027-01-01T10:50:04Z
    by: agent-S-1136
  - to: done
    at: 2027-01-01T10:52:16Z
    by: agent-S-1136
stream: S-1136
tags: [cli]
touches: [flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/threads/threads.go, flai/internal/threads/answered.go, flai/internal/threads/owner.go]
after: [T-4884, T-4885]
usage:
  source: log
  seconds: 132
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 776
      output: 4201
      cache_read: 442115
      cache_write: 37590
      cost: 0.4125
---
# T-4886 The threads package writes and reads a decision of the delegate's, sets or checks its classes, and refuses one it may not make

## Work

Make the decision in one place, `flai/internal/threads/decide.go`, as ADR-0433 section 5 says. The command and the MCP tool only call it. It waits for T-4884, whose check for a secret's shape it calls, and for T-4885, which keeps anyone else from writing the mark.

**What it writes.** An entry headed `### <time> delegate (decision)`, and the thread's status `answered`. Its paragraphs are fixed, each opening with its name:

| Paragraph | What it holds |
|-----------|---------------|
| `Verdict:` | The decision in one line |
| `Class:` | Every class it names, in the ADR's order |
| `Choice:` | The answer given, or the recommendation confirmed, named by its time and author |
| `Overrules:` | The recommendation overruled, by its time and author; left out when there was none |
| `Passed over:` | The options not taken, or that there was no other |
| `Reason:` | Why |
| `Source:` | The path and heading, as on any entry; with none, a sentence that says the decision rests on no source |

The sentence for no source must not begin as a source line does, since flai would read a path from it. The `Choice:` of a confirmation must not use the words a confirmation opens with, which mean the operator's or the timeout's.

**What it gives readers.** An entry carries the decision as data, with a field for each paragraph, in `thread_get`, `flai thread show --json`, and the host API. One reader of the heading and the paragraphs serves the later stories of the epic too.

**The classes.** They come from the list and the method S-1135 writes in the manifest. A permission prompt is `protected_paths` and a thread that asks for a waiver is `waivers`: flai sets these itself, and refuses any other class named there. On any other thread at least one class is needed. All named must be on, and the manifest is read as it stands at the decision.

**What it refuses**, writing nothing, each with what to do instead:

- a thread that is resolved, or that the delegate opened;
- a recommendation of the delegate's own, and a second decision with nothing written since the first;
- a thread the operator answered since the question was last asked: an entry of theirs, a confirmation too, newer than the newest entry by any agent that is no recommendation;
- a confirmation with no recommendation pending;
- a class that is off or unknown, or none where one is needed;
- a missing verdict, a verdict of more than one line, a missing reason, or a missing choice;
- a source or a heading that does not exist;
- a text with a secret's shape, in any field: the refusal names the rule, the field, and the kind of secret, and no character of the text.

**Two kinds of thread wait for S-1137**, whose forms they need, and the refusal says so after the class is judged:

- A permission prompt is not decided yet. An answer that is no allow would end the operator's turn while the agent still stands blocked.
- A confirmation on a waiver ask is refused while a criterion it names is neither ticked nor waived, since it would read as a waiver and waive nothing. An answer there passes: it says what the agent is to do instead.

**What the package's other readers make of it.** A decision counts as the operator's answer, and as the operator's reply on a story in review. It ends a pending recommendation, and no entry of it reads as the operator's own. An entry by `delegate` without the mark answers nothing: the status stays as it was, a recommendation stays pending, and the thread's owner has no reply. Give the package one exported answer to whether a thread still awaits an answer to an agent's question, since `flai serve` and the MCP server each keep a copy of that rule today.

## Done when

- Tests confirm a recommendation, overrule one, and answer a thread with none, and read each entry back with every field, with and without a source. The operator's name is in none of them.
- Tests cover each refusal above, and check that the thread's file is unchanged.
- Tests cover the classes: set by flai on both kinds of thread, another named there, two with one off, and each of the nine.
- A test gives a secret in each field and finds no part of it in the refusal.
- Tests cover who answered last: the operator before the question was asked again, after it, and after a recommendation; and the story's owner where that is another name than the project's.
- Tests find a decision among the story's answered threads, as a reply to the thread's owner, and as the operator's reply on a story in review; and an unmarked entry by `delegate` in none of them.
- An entry written passes the markdown lint, and a thread with no decision reads as before.
- `flai test` passes on the paths.

## Notes
