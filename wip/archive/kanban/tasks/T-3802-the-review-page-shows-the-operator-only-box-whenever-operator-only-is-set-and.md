---
id: T-3802
type: task
nature: remediation
title: The review page shows the operator-only box whenever operator_only is set and lists the workflow file in it
status: done
parent: S-0898
owner: alex
created: 2026-12-09T00:32:39Z
updated: 2026-12-09T00:45:05Z
transitions:
  - to: ready
    at: 2026-12-09T00:40:33Z
    by: agent-S-0898
  - to: in-progress
    at: 2026-12-09T00:40:33Z
    by: agent-S-0898
  - to: done
    at: 2026-12-09T00:45:05Z
    by: agent-S-0898
stream: S-0898
tags: [flaiover]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
usage:
  source: log
  seconds: 272
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 16
      output: 2715
      cache_read: 1595923
      cache_write: 58050
      cost: 0.8379
---
# T-3802 The review page shows the operator-only box whenever operator_only is set and lists the workflow file in it

## Work

In `flaiover/src/lib/components/Review.svelte`, add `workflow_file?: string` to the `Preview` type, with a comment citing ADR-0301 §7. Rewrite the comment on `operator_only`: it is present when the branch changes protected paths, the workflow file, or both. Draw the `accept-protected` box when `preview.operator_only` is set, not only when `preview.protected` is non-empty. In its list, show `preview.workflow_file` first when set, then each protected file.

In `flaiover/src/lib/components/Review.svelte.test.ts`, beside the ADR-0106 tests, add a test with `workflow_file: 'design/workflows/board.md'`, an `operator_only` sentence, and no `protected`. It fails on the current code, since the box is missing. Add a test with both fields that lists the workflow file and the protected files. Keep the test that says nothing when the branch changes neither.

The task waits on no other task: it is the fix the other two describe and record.

## Done when

- A preview with `workflow_file` and `operator_only` and no `protected` shows the box with the sentence and the workflow file, and Accept stays enabled.
- A preview with both lists the workflow file and every protected file.
- `flai test` on the two files passes: the flaiover lint, vitest, and svelte-check tiers.

## Notes
