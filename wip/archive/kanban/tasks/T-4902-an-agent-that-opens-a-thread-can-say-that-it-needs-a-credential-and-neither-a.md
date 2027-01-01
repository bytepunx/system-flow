---
id: T-4902
type: task
nature: feature
title: An agent that opens a thread can say that it needs a credential, and neither a decision nor the timeout then answers it
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:19:09Z
updated: 2027-01-01T13:50:45Z
transitions:
  - to: ready
    at: 2027-01-01T13:39:19Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T13:39:19Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T13:50:45Z
    by: agent-S-1138
stream: S-1138
tags: [cli]
touches: [flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 686
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2570
      output: 17439
      cache_read: 1743575
      cache_write: 98290
      cost: 1.4117
---
# T-4902 An agent that opens a thread can say that it needs a credential, and neither a decision nor the timeout then answers it

## Work

Give a thread the credentials mark of ADR-0433 section 6, set by the agent that asks. It waits for no other task.

- **Setting it.** `thread_open` takes `needs_credential: true`, and `flai thread new` takes `--needs-credential`. flai ends the first entry with a paragraph that starts `Needs a credential:`, written as the mark for the operator alone is. The paragraph says that the operator answers the thread, and that the credential itself is never written on it.
- **Reading it.** The mark is the opener's, read from the first entry only. The thread's view carries it as data, so `thread_get`, `flai thread show --json`, and the host API all give it.
- **What it stops.** A decision is refused on such a thread, in each of its forms, and so is a confirmation by timeout, with the delegate on or off. Each refusal names the mark. The operator's own reply and confirmation pass as on any thread.
- **Beside the other marks.** It may stand with `operator_only`, and adds nothing to it then. It may not stand with `ask_waiver`, since a waiver needs no credential.

Write the ADR's definition into the tool's and the flag's descriptions: a question needs a credential when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login. Using one the project already has is no such question.

Regenerate the command reference and the index of flags in the same commit, since a test compares each with the commands.

## Done when

- Tests open such a thread by the command and by the tool, and find the same paragraph, the same JSON, and the mark read back.
- Tests refuse a decision on it in each form, and a confirmation by timeout, and find the thread's file unchanged.
- Tests let the operator reply there and confirm a recommendation.
- Failure cases are covered: the mark in a later entry, which marks nothing; the mark with `ask_waiver`; a thread on a finished item, which opens nothing; and a thread written before this task, which reads as unmarked.
- The first entry passes the markdown lint.
- `flai test` passes on the paths, the settings index among them.

## Notes
