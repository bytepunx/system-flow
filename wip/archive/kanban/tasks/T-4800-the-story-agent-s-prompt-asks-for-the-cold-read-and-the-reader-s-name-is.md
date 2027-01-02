---
id: T-4800
type: task
nature: feature
title: The story agent's prompt asks for the cold read, and the reader's name is reserved
status: done
parent: S-1115
owner: alex
created: 2026-12-31T05:11:50Z
updated: 2027-01-02T11:04:56Z
transitions:
  - to: ready
    at: 2027-01-02T10:57:06Z
    by: agent-S-1115
  - to: in-progress
    at: 2027-01-02T10:57:06Z
    by: agent-S-1115
  - to: done
    at: 2027-01-02T11:04:56Z
    by: agent-S-1115
stream: S-1115
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go]
after: [T-4797]
usage:
  source: log
  seconds: 470
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 110
      output: 3962
      cache_read: 514281
      cache_write: 35828
      cost: 0.4625
    - model: claude-sonnet-5-6
      input: 36
      output: 19108
      cache_read: 1044372
      cache_write: 224828
      cost: 0.8577
---
# T-4800 The story agent's prompt asks for the cold read, and the reader's name is reserved

## Work

It waits for T-4797, because the prompt repeats what the ADR decides.

An agent `flai serve` starts follows the steps its prompt gives before a move to review. A step only the convention describes would compete with that list, so the prompt names it too.

- **The prompt.** In `flai/internal/harness/harness.go`, `delegation` and `review` write these steps. Add the cold read in a few sentences: which text, that the sub-agent gets the text alone, when it is read, that the agent revises and records it, and that it holds nothing. Keep the detail in `delegation.md`.
- **Who is told.** Only a first prompt has the workflow. A resumed session keeps the one it had and is not told again (D-0810, the digest entry on steps added to the prompt). Turning the verifier off does not turn the cold read off. A formula's instance is told what the ADR says.
- **The name.** Add the reader's name to `ReservedNames` in `flai/internal/roles/roles.go`, so that no project role takes the name of its definition.

If S-0998, which moves the prompt's text into a role file, is on main by then, make the change in that file and change this task's touches to match.

## Done when

- A test over `storyStarts` shows that every first prompt, on the host and in a container, asks for the cold read of the report and of the thread entries, and says that nothing else about the story is handed over.
- Tests show that the step stands with the verifier turned off, that a resumed session is not told it again, that the operator's own command (the `command` harness) is not told it, and that a formula's instance is told what the ADR says.
- A test shows that a role file with the reader's name is refused, as one named `explorer` is.
- `flai test` passes on the changed paths.

## Notes
