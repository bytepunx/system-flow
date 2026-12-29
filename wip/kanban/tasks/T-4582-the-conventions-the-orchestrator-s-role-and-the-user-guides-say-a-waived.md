---
id: T-4582
type: task
nature: remediation
title: The conventions, the orchestrator's role, and the user guides say a waived criterion no longer waits for a tick
status: done
parent: S-1070
owner: alex
created: 2026-12-28T23:33:53Z
updated: 2026-12-29T07:05:21Z
transitions:
  - to: ready
    at: 2026-12-29T06:39:32Z
    by: agent-S-1070
  - to: in-progress
    at: 2026-12-29T06:39:32Z
    by: agent-S-1070
  - to: done
    at: 2026-12-29T07:05:21Z
    by: agent-S-1070
stream: S-1070
tags: [dashboard, template]
touches: [template/root/design/conventions/work-management.md, design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, design/conventions/strategic-agents.md, template/root/design/workflows/roles/orchestrator.md, design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, flai/internal/harness/harness_test.go, template/CHANGELOG.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/conventions.md, design/system/workflow.md]
after: [T-4579]
usage:
  source: log
  seconds: 1549
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 135
      output: 10700
      cache_read: 1825136
      cache_write: 132652
      cost: 1.3627
---
# T-4582 The conventions, the orchestrator's role, and the user guides say a waived criterion no longer waits for a tick

## Work

It waits for T-4579 and T-4580, so that it describes what they built.

- `work-management.md`, the template's copy first and then this repository's: the definition of done says every criterion is ticked or waived by the operator.
- `strategic-agents.md`, both copies, § Accepting a story: the orchestrator matches every ticked criterion to changed files and writes no evidence item for a waived one. A waived criterion is no reason to leave a story in review or to open a thread asking for a tick, as TH-1653 did on S-1056.
- The orchestrator's role file says the same in its `start` text and in its body. Its three copies stay byte for byte alike: `template/root/design/workflows/roles/`, `design/workflows/roles/`, and `flai/internal/roles/baseline/`. `harness_test.go` pins some of the changed sentences.
- `template/CHANGELOG.md`: a line under `## Unreleased`.
- `docs/users/flai.md`: the paragraph on waivers under § Ticking acceptance criteria, which says a waiver goes no further than review; `flai move` to done; the `criterion_unticked` and `criteria_unticked` rows; the queue's eligibility list; the evidence's items; and the `story.unchecked` rule where it is described.
- `docs/users/flaiover.md`: § Waiving a criterion, the Criteria row of the review page, and the holds of **Accept** and **Approve**.
- `docs/users/conventions.md`: what holds a story from `done`, and the definition of done.

Leave `design/workflows/board.md` and its template copy alone. They speak only of the move to review, which does not change, and a story that changes the workflow file can be accepted by the operator alone.

## Done when

- No convention, role file, or user guide says a waived criterion must be ticked before a story is accepted.
- The orchestrator's three role files are alike, and the tests of `flai/internal/roles` and `flai/internal/harness` pass.
- The text above the marker is alike in each convention and its template copy.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1070.
