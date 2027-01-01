---
id: S-1137
type: story
nature: feature
title: The delegate waives criteria, answers permission prompts, and agrees to the acceptance of a story that changes a protected path
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:44:55Z
updated: 2027-01-01T01:51:54Z
transitions: []
tags: [cli, dashboard]
topics: [permissions, acceptance, threads]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/thread_decide.go, flai/cmd/criteria.go, flai/cmd/accept.go, flai/cmd/accept_refusal.go, flai/internal/ask/ask.go, flai/internal/threads/permission.go, flai/internal/threads/waiverask.go, flai/internal/protected/protected.go, flai/internal/roles/baseline/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, design/workflows/roles/orchestrator.md, flaiover/src/lib/review.ts, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flaiover.md]
after: [S-1136]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 21
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 5
          output: 23
          cache_read: 162784
          cache_write: 48955
          cost: 0.271
        - model: claude-sonnet-5-6
          input: 2
          output: 17
          cache_read: 12849
          cache_write: 12819
          cost: 0.0136
draft: true
---
# S-1137 The delegate waives criteria, answers permission prompts, and agrees to the acceptance of a story that changes a protected path

## Goal

Move the three answers that only the operator could give to the delegate, so that no story stops on them.

They are a waiver, the `allow` for a path Claude Code protects, and the acceptance of a story that changed such a path. The operator chose the last one on thread TH-1829: agents improving each other over time is what delegating is for. They can turn it off.

## Acceptance criteria

- [ ] On a thread that asks for a waiver, the delegate waives the criteria it names, and each waiver records `by: delegate`, the reason, and the thread
- [ ] On a permission prompt, the delegate's allow or deny reaches the waiting agent for that one path and call, and no longer needs a person's entry
- [ ] With `accept_reviews` on, the orchestrator asks on a thread about a story that changes a protected path, and accepts the story, or puts it in the merge queue, once the delegate agreed
- [ ] The agreement holds for the content of those files as the delegate read them: a rebase that leaves them alone keeps it, and a later change to one needs a new decision
- [ ] With the class `protected_paths` off, or the host action off, only the operator answers such a prompt or accepts such a story, as before; where auto-approve is on, a write still asks nobody
- [ ] The delegate cannot agree to a change of a protected file that defines the delegate itself; that stays with the operator
- [ ] flai gives the class `protected_paths` itself to the orchestrator's request to accept such a story
- [ ] A story that changes the board's workflow file is still accepted by the operator alone (ADR-0301 §7)
- [ ] The review page says who agreed and links the thread

## Tasks

## Notes

ADR-0433, sections 5 and 7, settle how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

- It reads ADR-0433, which is on main before the stories below are.
- It waits for S-1136 because it builds on what that story writes: `flai thread decide` and the decision entry.
- The touches are a first guess from the ADR and the code as it is. Revise them when planning.
