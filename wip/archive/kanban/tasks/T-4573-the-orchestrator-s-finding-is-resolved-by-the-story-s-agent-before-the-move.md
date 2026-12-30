---
id: T-4573
type: task
nature: remediation
title: The orchestrator's finding is resolved by the story's agent before the move back to review, in the conventions and in what the agent is told
status: done
parent: S-1067
owner: alex
created: 2026-12-28T20:20:12Z
updated: 2026-12-29T23:38:30Z
transitions:
  - to: ready
    at: 2026-12-29T22:21:35Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T22:21:35Z
    by: agent-S-1067
  - to: done
    at: 2026-12-29T23:38:30Z
    by: agent-S-1067
stream: S-1067
tags: [cli, conventions, template]
touches: [design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go]
after: [T-4570, T-4542, T-4544]
usage:
  source: log
  seconds: 4615
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 79
      output: 11654
      cache_read: 2458528
      cache_write: 102648
      cost: 1.2714
---
# T-4573 The orchestrator's finding is resolved by the story's agent before the move back to review, in the conventions and in what the agent is told

## Work

Criteria 1 and 4. It waits for T-4570, which decides who resolves the finding, and for T-4542 and T-4544, which change the same files.

S-1061 has the orchestrator resolve its finding's thread once the story is back in review. The rule on the move refuses that move while the thread is open, so the two would wait on each other as S-1029 did.

- `strategic-agents.md` § Accepting a story: the story's agent resolves the finding's thread before it moves the story back. The orchestrator checks the finding at the new head, and opens a new thread if it still stands.
- `work-management.md` § Rules: before the move to review, the agent resolves each finding it was sent back on, with a reason naming the fix and the commit. It leaves a planner's thread to the orchestrator or the operator, and asks there when that thread holds the move.
- `flai/internal/harness/harness.go`: the prompt of an agent sent back on the operator's reply tells it to reply with the change and the commit, resolve the thread, and move the story back.
- Write the same convention text in each template copy, and add a line to `template/CHANGELOG.md`.

If T-4570 decides otherwise, write what it decides.

## Done when

- A test in `harness_test.go` covers the prompt's words. A send back that repeats an earlier one still tells the agent to leave the thread to the operator.
- The copies agree, and `flai check --strict` and the markdown lint pass on them.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1067.
