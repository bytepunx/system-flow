---
id: T-4565
type: task
nature: improvement
title: An ADR has a verifier review the diff against each criterion before every move to review, amending ADR-0110
status: done
parent: S-1069
owner: alex
created: 2026-12-28T20:01:24Z
updated: 2026-12-29T02:17:22Z
transitions:
  - to: ready
    at: 2026-12-29T02:15:28Z
    by: agent-S-1069
  - to: in-progress
    at: 2026-12-29T02:15:28Z
    by: agent-S-1069
  - to: done
    at: 2026-12-29T02:17:22Z
    by: agent-S-1069
stream: S-1069
tags: [cli, conventions]
touches: [design/adrs/README.md, design/adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md]
usage:
  source: log
  seconds: 114
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 146
      output: 4330
      cache_read: 1013544
      cache_write: 55680
      cost: 0.6559
    - model: claude-sonnet-5-6
      input: 34
      output: 15394
      cache_read: 1115692
      cache_write: 249556
      cost: 0.8895
---
# T-4565 An ADR has a verifier review the diff against each criterion before every move to review, amending ADR-0110

## Work

The decision under criteria 1 and 2. It waits for nothing, and the story's other tasks follow it.

- Write an ADR with `flai adr new`. It records two things: the verifier's review of the diff at the head against each criterion before every move to review, and that a criterion met only in part is never ticked. It amends ADR-0110 item 3, which starts a verifier only when the review pays, and reverses its rejected alternative "Always have a verifier review before review". Set ADR-0110's `superseded_by` only if the new ADR replaces it whole.
- Give the cost: S-1032 and S-1033, two of the 21 stories through the lane since 2026-12-18, each cost a story of rework. A verifier run reads the diff and the criteria, not the suite.
- Say when the review runs: after the close-out has passed, at the head it passed at. The agent then gives the files the verifier names as each criterion's evidence, as S-1064's ADR has it.
- Say what a fix after the review costs: a commit, a new close-out, and a review at the new head.
- Say that a formula's instance needs no review, since it has no diff.
- Say what an agent does when its harness has no sub-agents, or when the project has turned its verifier off (`agent.roles.verify.enabled`): it checks each criterion against the diff itself.

## Done when

- The ADR is accepted through flai, and the index lists it.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1064. It takes the part of T-4527 that S-1069 took over.
