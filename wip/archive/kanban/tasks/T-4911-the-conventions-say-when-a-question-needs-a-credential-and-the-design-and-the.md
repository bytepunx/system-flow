---
id: T-4911
type: task
nature: feature
title: The conventions say when a question needs a credential, and the design and the guides say what stays with the operator while the delegate is on
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:20:50Z
updated: 2027-01-01T15:34:33Z
transitions:
  - to: ready
    at: 2027-01-01T14:41:00Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T14:41:01Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T14:45:22Z
    by: agent-S-1138
stream: S-1138
tags: [cli, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, template/CHANGELOG.md, design/components/flaiover/src/lib/components/Threads.examples.json, design/system/flaiover-dashboard.md, design/workflows/roles/delegate.md, docs/users/flaiover.md, flai/internal/roles/baseline/delegate.md, flai/internal/serve/agents_restart.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/threads/act_test.go, flai/internal/threads/leave.go, flai/internal/threads/leave_test.go, flai/internal/threads/owner.go, flai/internal/threads/threads.go, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, template/root/design/workflows/roles/delegate.md, design/system/workflow.md, flai/internal/serve/agents_restart_test.go, flai/internal/harness/harness.go]
after: [T-4907, T-4908, T-4910]
usage:
  source: log
  seconds: 261
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 3253
      output: 22075
      cache_read: 2207063
      cache_write: 124418
      cost: 1.7869
---
# T-4911 The conventions say when a question needs a credential, and the design and the guides say what stays with the operator while the delegate is on

## Work

Describe what was built, in the present tense. It waits for the other tasks, since it says what they turned out to do.

- **The conventions**, here and in the template, above the marker.
  - `work-management.md`, where it tells a story's agent how to ask: when a question needs a credential, in ADR-0433's words; that the agent then gives `thread_open` `needs_credential: true`; that using a credential the project already has is no such question; and that no credential is ever written on a thread. Beside it, that while the delegate is on, the mark for the operator alone keeps the act with the operator and not the decision.
  - `strategic-agents.md`, under "Asking the operator": the same rule for the strategic agents, in a sentence that links to the first. Under the orchestrator, that `flai serve` confirms its recommendations only while the delegate is off, and that it never answers a thread that needs a credential.
- **The strategic agents' design.** Write the delegate's subsection "What stays the operator's" in place of the decision that stands there, for credentials, for the threads the delegate leaves, and for acts. In "The delegate's settings", the paragraph on `confirm_after`. In "Answering threads", where the timeout and the two marks are described, what changes while the delegate is on. Leave the sentence on the board's workflow file as it is.
- **The CLI's design.** The new flags and arguments, the marks of an entry and of a thread, whom a left thread and a waiting act await, the condition, and the new advice of `flai check`.
- **The guide to flai.** In "Threads": how a thread is marked, what the delegate's leave looks like, and how the operator says that an act is done. Where it describes `confirm_after`, that it does nothing while the delegate is on.
- **The operator's guide.** In the delegate's section: what still comes to the operator, and in what form; where to put a credential, and that it never goes on a thread; and that turning the delegate on stops the timeout.
- **The template's changelog**, under `Unreleased`: the changed role files and conventions, and the flai release they need.

Link to ADR-0433 rather than repeat its reasons. Search the folders above for `confirm_after` and for "operator alone", and correct each sentence that is no longer true while the delegate is on. Name no story still to come as the one that adds something.

## Done when

- Each document says what flai does, checked against the commands' own output.
- The conventions here and in the template have the same new words above the marker, with the ADR's definition of a question that needs a credential.
- The operator's guide takes a reader from a thread that needs a credential to an answer that gives none away, and from an act on the delegate's list to the agent going on.
- `flai check --strict` and the markdown lint pass on the paths, the template tier among them.

## Notes
