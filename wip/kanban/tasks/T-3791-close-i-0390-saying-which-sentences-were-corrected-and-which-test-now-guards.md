---
id: T-3791
type: task
nature: remediation
title: Close I-0390 saying which sentences were corrected and which test now guards them
status: done
parent: S-0892
owner: alex
created: 2026-12-08T09:05:49Z
updated: 2026-12-08T10:36:43Z
transitions:
  - to: ready
    at: 2026-12-08T10:36:08Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T10:36:08Z
    by: system-flow
  - to: done
    at: 2026-12-08T10:36:43Z
    by: agent-S-0892
stream: S-0892
tags: [issues]
touches: [design/issues/I-0390-design-sentences-the-code-contradicts-ci-md-s-race-detector-on-macos-markdown.md, design/system/strategic-agents.md]
after: [T-3784, T-3785, T-3786, T-3787, T-3788, T-3789, T-3790]
usage:
  source: log
  seconds: 35
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 57
      output: 12682
      cache_read: 2662507
      cache_write: 108523
      cost: 1.4661
---
# T-3791 Close I-0390 saying which sentences were corrected and which test now guards them

## Work

The story's second criterion. It waits for every other task of the story, because its reason names what each one fixed.

- Read each instance in I-0390 again against the pages as the story's branch has them, and confirm none still stands, but ADR-0101's Consequences sentence, which stays with I-0440 because an accepted ADR is immutable.
- Close it with `flai issue close I-0390 --reason "<reason>"`, the reason naming the pages corrected, the metrics ADR, and the test in `flai/cmd/design_doc_test.go`, and saying that ADR-0101's sentence is left to I-0440.

## Done when

- I-0390's status is closed, and its reason names the fixes, the ADR, the test, and what was left to I-0440.
- `flai check --strict` is clean for the story.

## Notes
