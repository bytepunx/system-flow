---
id: T-4568
type: task
nature: improvement
title: The workflow and sub-agent designs and the user guides say the verifier reviews every story before it goes to review
status: done
parent: S-1069
owner: alex
created: 2026-12-28T20:02:17Z
updated: 2026-12-29T02:23:56Z
transitions:
  - to: ready
    at: 2026-12-29T02:17:29Z
    by: agent-S-1069
  - to: in-progress
    at: 2026-12-29T02:17:29Z
    by: agent-S-1069
  - to: done
    at: 2026-12-29T02:23:56Z
    by: agent-S-1069
stream: S-1069
tags: [cli, dashboard]
touches: [design/system/workflow.md, design/system/agent-context.md, docs/users/flai.md, docs/users/flaiover.md]
after: [T-4565]
usage:
  source: log
  seconds: 387
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 223
      output: 6594
      cache_read: 1543353
      cache_write: 84786
      cost: 0.9987
---
# T-4568 The workflow and sub-agent designs and the user guides say the verifier reviews every story before it goes to review

## Work

The documents that say the verifier's review is only for a large diff. It waits for T-4565, whose ADR they link. It shares no path with T-4566, so the two run together.

- `design/system/workflow.md`: § Definition of done (story) says a criterion met only in part is not ticked. In § Transitions and who makes them, the row for in-progress to review adds the verifier's review.
- `design/system/agent-context.md` § Sub-agents: the paragraph on ADR-0110 says the verifier reviews only when the diff is too large for the agent's own context.
- `docs/users/flai.md`, the section on sub-agents: the sentence on what the agent hands to a verifier, and the row for `.claude/agents/verifier.md`.
- `docs/users/flaiover.md` § Verifier: its first sentence.

Write each change as a sentence or bullet of its own, since S-1062, S-1063, S-1064, and S-1067 change some of these files too.

## Done when

- None of the four documents still says the verifier's review is only for a large diff.
- They describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1064.
