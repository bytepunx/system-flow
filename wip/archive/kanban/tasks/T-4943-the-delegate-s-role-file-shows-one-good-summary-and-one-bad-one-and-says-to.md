---
id: T-4943
type: task
nature: feature
title: The delegate's role file shows one good summary and one bad one, and says to leave out how it got there
status: done
parent: S-1142
owner: alex
created: 2027-01-01T02:48:49Z
updated: 2027-01-01T19:02:30Z
transitions:
  - to: ready
    at: 2027-01-01T18:58:46Z
    by: agent-S-1142
  - to: in-progress
    at: 2027-01-01T18:58:46Z
    by: agent-S-1142
  - to: done
    at: 2027-01-01T19:02:30Z
    by: agent-S-1142
stream: S-1142
tags: [cli, template]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/roles/baseline_test.go, flai/cmd/thread_decide_test.go]
after: [T-4940, T-4941]
usage:
  source: log
  seconds: 224
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 104
      output: 4135
      cache_read: 507292
      cache_write: 36489
      cost: 0.4765
---
# T-4943 The delegate's role file shows one good summary and one bad one, and says to leave out how it got there

## Work

Teach the delegate to write a line that stands on its own, in the three copies of its role file: flai's baseline, the template's, and this repository's. It waits for T-4940, whose section it points to, and for T-4941, whose refusal it describes.

Where the file says what each field of a decision is for, add:

- **Who reads it.** The operator sees the verdict alone first, in a list, and has not read the thread.
- **Leave out how you got there**: what you read, in which order, and what you weighed first. The reason says why the choice is right, and no more.
- **Where the rules are**: the convention's section, `Decision summaries`. Do not copy the limits.
- **What to do on a refusal**: shorten the text it names and make the call again. Never move what was cut into another field.
- **Two examples of one decision**, each with its verdict and its reason. The good one keeps every rule. The bad one breaks several, and a line under it says which. Use an invented decision, and words in place of real IDs, so that no reader takes the example for a record.

The two below are a start:

| | Verdict | Reason |
|---|---------|--------|
| Good | Keep the nightly backup on the project's own disk, and add no paid storage. | The disk has room for a year of backups. A paid bucket would need an account only you can open. |
| Bad | After reading the thread and both designs, I agree with the recommendation there. | First I read the thread, then the design, and then I compared the two options. |

Keep what other stories of the epic wrote in the file.

## Done when

- A test takes the good example from the file and finds that it breaks no rule, and finds that the bad one is named as bad with the rules it breaks.
- Tests check that the three copies are equal, and hold the rule to leave out how the delegate got there and the pointer to the convention.
- `flai role definition delegate` prints the new text, and `flai check` takes the file.
- Failure case: a project whose own copy of the file lacks the new text still starts the role, and flai refuses a summary there that breaks a rule.
- `flai test` passes on the paths, the template tier among them.

## Notes
