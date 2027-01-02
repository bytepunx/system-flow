---
id: T-4897
type: task
nature: feature
title: flai thread decide and thread_decide take allow, deny, waive, and accept, and the orchestrator opens the thread that asks for an acceptance
status: done
parent: S-1137
owner: alex
created: 2027-01-01T02:10:32Z
updated: 2027-01-01T16:51:30Z
transitions:
  - to: ready
    at: 2027-01-01T15:49:05Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T15:49:06Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T16:51:29Z
    by: agent-S-1137
stream: S-1137
tags: [cli]
touches: [flai/cmd/thread_decide.go, flai/cmd/thread_decide_test.go, flai/cmd/thread.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4893, T-4896]
usage:
  source: log
  seconds: 3743
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1849
      output: 151968
      cache_read: 10602778
      cache_write: 1761756
      cost: 15.0852
---
# T-4897 flai thread decide and thread_decide take allow, deny, waive, and accept, and the orchestrator opens the thread that asks for an acceptance

## Work

Give the new forms their flags and their tool arguments. It waits for T-4893, whose thread field a waiver takes, and for T-4896, whose request and agreement it calls.

**The decision**, by `flai thread decide` and by the MCP tool `thread_decide`:

| Form | What it takes | What it does beside the decision |
|------|---------------|----------------------------------|
| `--allow`, `--deny` | Nothing more | Nothing: the waiting agent reads the entry |
| `--waive <n>`, more than once | The criteria by number | Writes each waiver on the story, `by: delegate`, with the decision's reason and the thread |
| `--accept --commit <hash>` | The commit it read, the head of the story's branch | Nothing: the acceptance reads the entry |

- One form to a call. Together with `--confirm` or `--answer`, or two of them, is refused.
- **A waiver is two writes**, the story's and the thread's. Check everything the decision may be refused for before the first. Write the waiver first, so that no thread says something was waived that was not. If the second write fails, say what was written and that the same call finishes it, and let it.
- The waiver goes through the code `flai criteria waive` uses, with the story's hash, so that a story changed meanwhile is refused rather than overwritten.
- `flai criteria waive` and `unwaive` stay refused to every session `flai serve` starts, the delegate among them. The refusal tells the delegate to use `flai thread decide --waive`.

**The request**, by `flai thread new --ask-acceptance` and by `thread_open` with `ask_acceptance: true`. It is for the orchestrator on a story in review. It is refused, naming what is off, while the delegate's host action or the class `protected_paths` is off, or while `accept_reviews` is: the thread is then the operator's, and the orchestrator asks them as it does today. In a role's container a shell cannot read the host's actions, so the command there points to the MCP tool, as `flai accept` does.

`thread_get` and `flai thread show` give the request and what became of it: no decision, an agreement that stands, or one that fell and why.

Regenerate the command reference and the index of flags in the same commit.

## Done when

- Tests make each form by the command and by the tool, and find the same entry and the same JSON.
- Tests waive one criterion and two, and find each waiver with `by: delegate`, the reason, and the thread, and the story able to go to review.
- Tests open the request as the orchestrator and have it agreed to.
- Failure cases are covered: two forms at once, `--accept` with no commit, a story changed since it was read, a thread that cannot be written after the waiver was, and the same call made again after that.
- Tests refuse the request to a story's agent, the delegate, and the operator's own session, with the host action off, with the class off, and with `accept_reviews` off, and find no thread opened.
- Tests find `flai criteria waive` still refused to the delegate and to the orchestrator.
- `flai test` passes on the paths.

## Notes
