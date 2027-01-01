---
id: S-1136
type: story
nature: feature
title: The delegate decides a thread with flai thread decide, which records the class, the choice, the reason, and the source as its own
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:44:54Z
updated: 2027-01-01T01:49:47Z
transitions: []
tags: [cli]
topics: [orchestration, threads, mcp]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/thread.go, flai/cmd/thread_decide.go, flai/internal/threads/threads.go, flai/internal/threads/owner.go, flai/internal/threads/answered.go, flai/internal/threads/decide.go, flai/internal/mcpserver/server.go, flai/internal/guard/guard_rules.go, flai/internal/guard/roles.go, flai/internal/inbox/threadevents.go, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md]
after: [S-1134, S-1135]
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
          input: 2
          output: 10
          cache_read: 66680
          cache_write: 13201
          cost: 0.1022
draft: true
---
# S-1136 The delegate decides a thread with flai thread decide, which records the class, the choice, the reason, and the source as its own

## Goal

Let the delegate answer a thread in the operator's place, in a way that always shows that it was the delegate.

One command makes every decision, so flai can check the class, the source, and who asks in one place. The agent that asked goes on as if the operator had answered.

## Acceptance criteria

- [ ] `flai thread decide` and the MCP tool `thread_decide` confirm a recommendation, overrule one, or answer a thread that has none
- [ ] The entry's heading reads `delegate (decision)`, its paragraphs give the verdict, the class, the choice, the options passed over, the reason, and the source, and the operator's name is on none of it
- [ ] A decision ends the thread's wait and starts the agent that asked again; an entry by an author named `delegate` that flai did not write as a decision does neither
- [ ] flai refuses a decision by any session but one `flai serve` started as the delegate, on a thread the delegate opened, on a thread the operator answered since the question was last asked, and when a class it names is off
- [ ] flai sets the class itself on a thread that asks for a waiver (`waivers`) and on a permission prompt (`protected_paths`), and refuses another class there
- [ ] flai refuses a source that does not exist, and a decision with no source says so in the entry
- [ ] flai refuses a decision whose text has a secret's shape, and names the rule and never the text
- [ ] `flai thread confirm` stays refused to every session `flai serve` starts

## Tasks

## Notes

ADR-0433, section 5, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

- It reads ADR-0433, which is on main before the stories below are.
- It waits for S-1134 because it builds on what that story writes: the delegate's role file, trigger, and settings page.
- It waits for S-1135 because it builds on what that story writes: the classes and their settings.
- The touches are a first guess from the ADR and the code as it is. Revise them when planning.
