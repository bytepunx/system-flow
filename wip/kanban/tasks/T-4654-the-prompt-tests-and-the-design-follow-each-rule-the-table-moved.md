---
id: T-4654
type: task
nature: improvement
title: The prompt tests and the design follow each rule the table moved
status: backlog
parent: S-1006
owner: alex
created: 2026-12-29T23:14:23Z
updated: 2026-12-29T23:14:23Z
transitions: []
stream: S-1006
tags: [cli]
touches: [flai/internal/harness/harness_test.go, flai/internal/harness/container_test.go, design/system/agent-context.md, design/system/workflow-agents.md]
after: [T-4264]
---
# T-4654 The prompt tests and the design follow each rule the table moved

## Work

`harness_test.go` and `container_test.go` assert the prompt's rules by their phrases, so each rule T-4264 drops from the baseline `story.md` fails the tests that look for it. Go through those tests with the table in S-1006's Notes:

- A rule kept in the role's body keeps its assertions.
- A rule kept in a convention loses the assertion of its words. In its place, assert that the prompt names the convention, when the table says it does.
- An assertion that a prompt never says something stays as it is.

Correct each sentence of `design/system/agent-context.md` (§ Waiting for a sub-agent) and `design/system/workflow-agents.md` (§ The story's agent) that says the prompt carries a rule the table moved. Change neither file when no such sentence is left wrong. Waits for T-4264, whose table and baseline it follows. It shares no path with T-4265, so the two can run together.

## Done when

- Every test in `flai/internal/harness` but the golden test passes, and no assertion is dropped for a rule the table does not move.
- A test fails when a rule the table keeps in a convention comes back into a prompt, and it covers a first start and a resumed session, on the host and in a container.
- A test fails when the container's prompt loses a rule that holds only there: closing tasks with `task_done` alone, and never running `flai stream sync`.
- No sentence of the two design files says the prompt carries a rule it no longer does.

## Notes
