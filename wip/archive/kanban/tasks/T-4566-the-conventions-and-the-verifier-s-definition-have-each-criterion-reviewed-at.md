---
id: T-4566
type: task
nature: improvement
title: The conventions and the verifier's definition have each criterion reviewed at the head before every move to review, and a part never ticked
status: done
parent: S-1069
owner: alex
created: 2026-12-28T20:02:00Z
updated: 2026-12-29T06:22:24Z
transitions:
  - to: ready
    at: 2026-12-29T02:17:28Z
    by: agent-S-1069
  - to: in-progress
    at: 2026-12-29T02:17:29Z
    by: agent-S-1069
  - to: done
    at: 2026-12-29T06:22:24Z
    by: agent-S-1069
stream: S-1069
tags: [conventions, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, template/root/.claude/agents/verifier.md, ".claude/agents/verifier.md", template/CHANGELOG.md]
after: [T-4565]
usage:
  source: log
  seconds: 3241
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1322
      output: 39113
      cache_read: 9155121
      cache_write: 502946
      cost: 5.9244
---
# T-4566 The conventions and the verifier's definition have each criterion reviewed at the head before every move to review, and a part never ticked

## Work

Criteria 1 and 2. It waits for T-4565, whose ADR the text follows.

- `design/conventions/delegation.md` § Rules, under "Before moving a story to `review`": once the close-out has passed, the story's agent hands the verifier the diff `main...story/S-nnnn` at the head and each criterion, every time. The two bullets that make that review optional change. The agent unticks each criterion the review finds unmet, then fixes it or asks for a waiver.
- `design/conventions/work-management.md` § Rules: the same step before the move to review. A criterion met only in part is never ticked. The agent works the rest, or asks the operator to waive the part with `thread_open` and `operator_only`, naming it. An issue filed for part of a criterion does not meet that part.
- The verifier's definition (`template/root/.claude/agents/verifier.md`, and this repository's `.claude/agents/verifier.md`): it is used before every move to review. A criterion met only in part is reported as not met, naming the part. Its `description` says "when the diff is too large", which changes too.
- Write the same convention text in each template copy, and add a line to `template/CHANGELOG.md`. Keep each change in its own bullet or sentence, since S-1062, S-1065, and S-1067 also change `work-management.md`.
- A write under `.claude/` may ask the operator first, as `delegation.md` § Project additions says, and a sub-agent may not make it.

## Done when

- Each pair of copies says the same, and `flai check --strict` and the markdown lint pass on them.
- No sentence of the two conventions or the definition still makes the review depend on the size of the diff.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1064, from T-4529 as planner-E-0045 drafted it.
