---
id: T-4559
type: task
nature: improvement
title: The convention, the workflow and narrative designs, and the user guide no longer say that only an answered question or the orchestrator wakes a thread's owner
status: done
parent: S-1063
owner: alex
created: 2026-12-28T19:46:42Z
updated: 2026-12-29T11:13:15Z
transitions:
  - to: ready
    at: 2026-12-29T11:07:09Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T11:07:09Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T11:13:15Z
    by: agent-S-1063
stream: S-1063
tags: [cli, conventions, template]
touches: [design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/system/workflow.md, design/system/agent-narrative.md, docs/users/flai.md]
after: [T-4556, T-4557, T-4522, T-4523, T-4524, T-4525, T-4558]
usage:
  source: log
  seconds: 366
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 117
      output: 18553
      cache_read: 2819918
      cache_write: 198691
      cost: 1.9972
---
# T-4559 The convention, the workflow and narrative designs, and the user guide no longer say that only an answered question or the orchestrator wakes a thread's owner

## Work

These documents state the rules this story replaces, and criterion 5 names none of them. It waits for the tasks above, so that it describes what they built, for T-4556, whose ADR it links, and for T-4557, which changes the template's changelog too. It shares no path with T-4526, so they run together.

- `design/conventions/strategic-agents.md` § As the orchestrator, and its copy under `template/root/`: the bullet on `flai plan --candidates` has the orchestrator start the planner again when the operator writes on a thread. Say that flai serve starts it for a reply on a thread the planner opened, and that the orchestrator judges only the operator's entries on other threads. Resolving a plan thread it has answered keeps a needless planner run from starting. Add a line to `template/CHANGELOG.md`.
- `design/system/workflow.md`, the item "An answered agent": the agent starts on any reply on a thread on its story in progress, not only on its own question.
- `design/system/agent-narrative.md` § What an agent is told through MCP: a pending recommendation on a thread on the agent's story awaits the operator, whoever opened the thread.
- `docs/users/flai.md` § When you write on an item planned before: your reply on a planner's thread starts the planner. Say what an entry on another thread does. The `inbox` row follows `agent-narrative.md`.

## Done when

- Each document states the behaviour in the present tense, with no forward reference to unstarted stories, and none still says that a reply on a planner's thread starts nothing.
- The convention and its template copy agree.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1063.
