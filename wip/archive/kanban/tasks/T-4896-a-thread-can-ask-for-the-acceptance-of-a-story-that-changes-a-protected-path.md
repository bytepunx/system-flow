---
id: T-4896
type: task
nature: feature
title: A thread can ask for the acceptance of a story that changes a protected path, and a decision can agree to it for those files as they were read
status: done
parent: S-1137
owner: alex
created: 2027-01-01T02:10:18Z
updated: 2027-01-01T15:48:55Z
transitions:
  - to: ready
    at: 2027-01-01T15:27:22Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T15:27:23Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T15:48:55Z
    by: agent-S-1137
stream: S-1137
tags: [cli]
touches: [flai/internal/agreement/agreement.go, flai/internal/agreement/agreement_test.go, flai/internal/threads/acceptask.go, flai/internal/threads/acceptask_test.go, flai/internal/threads/threads.go, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/workitem/front-matter-fields.txt]
after: [T-4893, T-4894, T-4949]
usage:
  source: log
  seconds: 1292
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 566
      output: 46490
      cache_read: 3243567
      cache_write: 538951
      cost: 4.6148
    - model: claude-sonnet-5-6
      input: 21
      output: 12461
      cache_read: 1103963
      cache_write: 129503
      cost: 0.5588
---
# T-4896 A thread can ask for the acceptance of a story that changes a protected path, and a decision can agree to it for those files as they were read

## Work

Give flai the request and the agreement ADR-0433 section 7 describes, with no command yet. It waits for T-4894, which edits the same decision code and says what defines the delegate, for T-4893, which edits the same list of fields, and for T-4949, which says whether a branch changes the delegate's settings.

**The request** is a mark on a thread, kept in its front matter as `asks_acceptance`, as `asks_waiver` is. flai reads the class off it: such a thread is `protected_paths`, and another class is refused. The mark is refused when the thread is opened:

- by anyone but the orchestrator, or on anything but a story in review;
- on a story whose branch changes no protected path;
- on one whose branch also changes the board's workflow file, since the operator accepts that alone;
- on one whose branch also changes what defines the delegate;
- on one whose branch also changes anything under `roles.delegate` in `system-flow.yaml`, naming the keys;
- while another such request on the story is open, which it names.

**The agreement** is a form of the decision, for such a thread alone. It names the commit the delegate read. The entry lists each protected file the branch changes, with a fingerprint of its content at that commit: git's own hash of the file and its mode, or that it is deleted. A renamed file counts under both names. A change pushed between the reading and the decision makes flai refuse, naming the files that changed, so that nobody agrees to what they did not read.

The branch may have come to change the workflow file, what defines the delegate, or its settings after the request was opened. flai judges these three again at the commit the delegate read, and refuses the agreement for them as it refuses the request.

An agreement sends no story back. An answer that is no agreement does, with the delegate's words, as S-1136 has it.

**Whether an agreement stands** is one function in a new package, `flai/internal/agreement`, which reads git and the threads. It takes the story, the commit that is to land, and whether the delegate's host action is on, and it reads the class in the manifest. It answers who agreed, when, and on which thread, or why none stands. An agreement stands while every protected file the branch changes at that commit has the content that was agreed to. So:

| What changed since | The agreement |
|--------------------|---------------|
| A rebase that leaves those files alone, or a change to other files | Stands |
| One of those files has other content, another mode, or is gone | Falls, naming the file |
| The branch changes one more protected path | Falls, naming it |
| The branch no longer changes one of them | Stands |
| The class or the host action was turned off | Does not count while it is off |
| The thread was resolved after the agreement | Stands |
| The operator answered on the thread after it | Falls |

The newest agreement on the story's threads is the one read. Only an entry flai wrote as a decision is one.

## Done when

- Tests open the request, agree to it, and find the agreement standing, in a repository with real git.
- A test covers each row of the table, with a real rebase for the first one. Another has a rebase that merges main's change into a protected file, which needs a new decision.
- Tests cover each refusal of the request and of the agreement, and find nothing written. Among them: a branch that changes a key under `roles.delegate`, a commit that is not on the branch, a branch that is gone, a file changed since the commit read, and a manifest or a git that cannot be read.
- Tests refuse the agreement on a branch that came to change the workflow file, the delegate's definition, or one of its settings after the request was opened.
- A test finds no agreement in an unmarked entry by `delegate` that lists the same files.
- The test that compares the fields file with the code passes.
- `flai test` passes on the paths.

## Notes
