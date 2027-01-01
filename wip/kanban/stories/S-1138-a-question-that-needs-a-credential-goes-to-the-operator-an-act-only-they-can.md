---
id: S-1138
type: story
nature: feature
title: A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:44:56Z
updated: 2027-01-01T01:49:49Z
transitions: []
tags: [cli, template]
topics: [threads, orchestration, permissions]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/thread.go, flai/cmd/thread_decide.go, flai/internal/threads/threads.go, flai/internal/mcpserver/server.go, flai/internal/serve/confirm.go, flai/internal/check/check_roles.go, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/project-manifest.md, docs/operators/settings.md, template/CHANGELOG.md]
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
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 10
          cache_read: 66680
          cache_write: 13201
          cost: 0.1022
draft: true
---
# S-1138 A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on

## Goal

Keep credentials with the operator, and make sure nothing else waits for them unseen.

The delegate has no credentials. A question that needs one is marked, by the agent that asks or by the delegate. Spend and host changes are decided by the delegate, and only the act waits when nobody else can do it. The timeout that confirms unread stops while the delegate is on.

## Acceptance criteria

- [ ] `thread_open` takes `needs_credential`, flai writes the mark in the first entry, and the delegate is not started for that thread
- [ ] The delegate can mark a thread that needs a credential, naming what is needed, and can leave one to the operator, because it is about the delegate itself or its class is off; neither decides anything
- [ ] No run is started again for a thread the delegate left, save one left for its class once the operator turns that class on
- [ ] A decision can say that its act is the operator's to carry out, and the thread then awaits the operator as something to do and no longer to decide
- [ ] A thread marked for the operator alone is decided by the delegate while its class is on, and keeps its present meaning while the class or the host action is off
- [ ] While the `delegate` host action is on, `flai serve` confirms nothing by timeout, whatever `confirm_after` says; with it off, the timeout works as before
- [ ] `flai check` advises when `confirm_after` is set beside the delegate
- [ ] The conventions tell agents when a question needs a credential, with the ADR's definition, in the template and here

## Tasks

## Notes

ADR-0433, sections 6, 7, and 8, settle how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

- It reads ADR-0433, which is on main before the stories below are.
- It waits for S-1136 because it builds on what that story writes: `flai thread decide` and the decision entry.
- The touches are a first guess from the ADR and the code as it is. Revise them when planning.
