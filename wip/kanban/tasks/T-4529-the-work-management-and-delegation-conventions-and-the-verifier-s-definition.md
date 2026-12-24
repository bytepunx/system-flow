---
id: T-4529
type: task
nature: improvement
title: The work-management and delegation conventions and the verifier's definition have a criterion checked against the diff at the head before it is ticked, and a part never ticked
status: backlog
parent: S-1064
owner: alex
created: 2026-12-24T17:21:23Z
updated: 2026-12-24T17:21:23Z
transitions: []
stream: S-1064
tags: [conventions, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, template/root/.claude/agents/verifier.md, ".claude/agents/verifier.md", template/CHANGELOG.md]
after: [T-4527]
---
# T-4529 The work-management and delegation conventions and the verifier's definition have a criterion checked against the diff at the head before it is ticked, and a part never ticked

## Work

Criteria 2 and 4. It waits for T-4527, whose ADR the text follows. It shares no path with T-4528.

- `design/conventions/work-management.md` § Rules: rewrite the tick bullet. A criterion is ticked only with evidence, once it is checked against the diff at the head. A criterion met only in part is never ticked. The agent works the rest or asks the operator to waive the part with `thread_open` and `operator_only`. An issue filed for part of a criterion does not meet it.
- `design/conventions/delegation.md`: before every move to review, the story's agent hands the verifier the diff `main...story/S-nnnn` at the head and each criterion. It unticks what the verifier finds unmet, then fixes it or asks for a waiver.
- The verifier's definition (`template/root/.claude/agents/verifier.md`, and this repository's `.claude/agents/verifier.md`): a criterion met only in part is reported not met, naming the part.
- Write the same convention text in each template copy, and add a line to `template/CHANGELOG.md`. Keep each change in its own bullet, since S-1062, S-1065, and S-1067 also change `work-management.md`.

## Done when

- Each pair of copies says the same, and `flai check --strict` and the markdown lint pass on them.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
