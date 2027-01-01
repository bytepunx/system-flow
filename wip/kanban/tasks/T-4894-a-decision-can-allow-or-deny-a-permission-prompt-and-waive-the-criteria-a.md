---
id: T-4894
type: task
nature: feature
title: A decision can allow or deny a permission prompt and waive the criteria a thread asks about, and neither sends a story in review back
status: done
parent: S-1137
owner: alex
created: 2027-01-01T02:09:51Z
updated: 2027-01-01T15:26:50Z
transitions:
  - to: ready
    at: 2027-01-01T15:11:12Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T15:11:12Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T15:26:50Z
    by: agent-S-1137
stream: S-1137
tags: [cli]
touches: [flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/threads/threads.go, flai/internal/protected/protected.go, flai/internal/protected/protected_test.go]
usage:
  source: log
  seconds: 938
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 578
      output: 47528
      cache_read: 3316018
      cache_write: 550989
      cost: 4.7179
---
# T-4894 A decision can allow or deny a permission prompt and waive the criteria a thread asks about, and neither sends a story in review back

## Work

S-1136 makes a decision in `flai/internal/threads/decide.go` and refuses two kinds of thread there until this story gives them their forms. Add the forms and lift both refusals. The rules S-1136 wrote stay: the class flai sets, the source, the secret's shape, and the operator's newer answer.

**Allow and deny**, on a permission prompt and nowhere else:

- The decision carries which of the two it is, as data, so that no reader takes it from the words.
- On such a thread it is the only form. A confirmation or a plain answer is refused, naming the two.
- Allowing or denying ends a pending recommendation, and the entry says whether it followed or overruled it.

**Waive**, on a thread that asks for a waiver and nowhere else:

- It takes the numbers of the criteria. Each must be one the thread asks about that is neither ticked nor waived. Any other number is refused, and so is a criterion reworded since.
- The entry names the criteria it waives and those it leaves. An answer that waives nothing stays allowed, as S-1136 has it.
- This package writes the decision. The waiver on the story is the caller's to write.

**What defines the delegate** stays with the operator. Give `flai/internal/protected/protected.go` a function that says which of some paths define a named role: the role's agent definition of each harness that has one, such as `.claude/agents/delegate.md`, and its role file under the project's design folder. A decision on a prompt for such a path is refused, to allow and to deny.

**A story in review.** S-1136 sends one back on a decision, as on the operator's reply. An allow, a deny, and a waiver that settles every criterion the thread asks about are no such reply. One that leaves a criterion open still is.

## Done when

- Tests allow and deny a prompt, with and without a recommendation pending, and read each back.
- Tests waive every criterion asked about, and some of them, and find the rest still named as open.
- Tests cover each refusal and find the thread's file unchanged:
  - allow on a thread that is no prompt, and a confirmation or an answer on one that is;
  - a criterion the thread does not ask about, one ticked, one waived, and one reworded since;
  - the class `protected_paths` off, and the class `waivers` off;
  - a prompt for the delegate's definition under each harness, and for its role file.
- Tests find no operator's reply in an allow, a deny, and a full waiver on a story in review, and find one in a part waiver.
- A prompt whose shown content holds lines like a decision is not read as decided.
- `flai test` passes on the paths.

## Notes
