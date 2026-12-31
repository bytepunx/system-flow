---
id: T-4799
type: task
nature: feature
title: The design and the guides say when a story's prose is read cold, and by whom
status: backlog
parent: S-1115
owner: alex
created: 2026-12-31T05:11:44Z
updated: 2026-12-31T05:11:44Z
transitions: []
stream: S-1115
tags: [template]
touches: [design/system/workflow.md, design/system/agent-context.md, design/system/workflow-agents.md, design/system/conventions.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md]
after: [T-4797]
---
# T-4799 The design and the guides say when a story's prose is read cold, and by whom

## Work

It waits for T-4797, because the ADR settles what these documents say. It shares no file with the convention and prompt tasks, so the three can run together.

Each of these documents describes the sub-agents or the steps before review, and would be incomplete once the cold read exists. Give the step its own sentence, list item, or row in each, and link the ADR rather than repeat its reasons.

- `design/system/workflow.md`, "Definition of done (story)": the step, and that it refuses nothing.
- `design/system/agent-context.md`, "Sub-agents": a row in the table of roles, and a sentence saying this one does not prime, and why.
- `design/system/workflow-agents.md`, "The explorer and the verifier": the reader's definition, model, and what it does, and its name among the reserved names.
- `design/system/conventions.md`, "Baseline topics": the row for `delegation.md`.
- `design/system/flai-cli.md`, the `flai serve agent` row: what the story agent's prompt says of the step.
- `docs/users/flai.md`, "Sub-agents": what the operator can expect, the definition in the table of files, and that `model` in the definition changes its model. `agent.roles` does not reach it.
- `docs/operators/index.md`, "Starting an agent when a story becomes ready": the sentence that names an explorer and a verifier.

## Done when

- Each document above describes the step as the ADR decides it, and none says there are only two sub-agents.
- `docs/users/flai.md` tells an operator what the cold read is, what it costs them, and that it never holds a story.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
