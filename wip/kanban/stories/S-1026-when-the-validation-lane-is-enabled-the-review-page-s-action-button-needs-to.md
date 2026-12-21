---
id: S-1026
type: story
nature: remediation
title: When the validation lane is enabled the review page's action button needs to change
status: ready
owner: alex
created: 2026-12-21T07:54:22Z
updated: 2026-12-21T07:54:23Z
transitions:
  - to: ready
    at: 2026-12-21T07:54:23Z
    by: alex
tags: [dashboard]
touches: [flaiover/src, flai/cmd]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-21T07:54:22Z
---
# S-1026 When the validation lane is enabled the review page's action button needs to change

## Goal

The review page still has only an accept button which is always disabled when the validate lane is in place since the full test suite comes after the review lane.

When the validating lane is in place, the review button should  no longer be gated on the test runs completing. I noticed the orchestrator is able to move the story from review to validating.

Finally, change the case and word from `Validating` to `validate`.

## Acceptance criteria
- [ ] Change the `Validating` lane to `validate`
- [ ] Change the accept button on the review page so that it does not block on full test suite completion when the validate step comes after review

## Tasks

## Notes
