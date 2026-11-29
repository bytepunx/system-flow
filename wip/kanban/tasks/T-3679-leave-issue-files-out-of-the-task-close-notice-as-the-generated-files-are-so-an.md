---
id: T-3679
type: task
nature: improvement
title: Leave issue files out of the task-close notice, as the generated files are, so an issue bump tells no other story
status: done
parent: S-0863
owner: alex
created: 2026-11-29T08:52:28Z
updated: 2026-11-29T09:28:59Z
transitions:
  - to: ready
    at: 2026-11-29T08:54:43Z
    by: agent-S-0863
  - to: in-progress
    at: 2026-11-29T08:59:36Z
    by: agent-S-0863
  - to: done
    at: 2026-11-29T09:28:59Z
    by: agent-S-0863
stream: S-0863
tags: [flai, go]
touches: [flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go]
after: [T-3677]
usage:
  source: log
  seconds: 1763
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 5
      output: 36
      cache_read: 740163
      cache_write: 13333
      cost: 0.2929
---
# T-3679 Leave issue files out of the task-close notice, as the generated files are, so an issue bump tells no other story

## Work

Reproduce it first in `flai/internal/taskdone/taskdone_test.go`: a task whose commit changes only an issue file under the design folder's `issues` folder, with another open story that claims that file, sends that story a notice today.

Then have `tell` in `flai/internal/taskdone/taskdone.go` leave out issue files under the design folder's `issues` folder, beside the generated files it already leaves out (S-0372). flai's rebase merges an issue file by its instances (ADR-0126), so a bump is never a change another story must read. A commit that also changes another claimed path still tells of that path.

It waits for T-3677, whose ADR it names in its doc comment. It shares no file with T-3678, so the two run together.

## Done when

- The reproducing test failed before the change and passes after it.
- A commit that changes an issue file and another claimed path still tells of the other path alone.
- `flai test` passes on the changed paths.

## Notes
