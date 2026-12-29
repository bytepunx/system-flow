---
id: T-4626
type: task
nature: remediation
title: The write tests run at once leave the shared run records alone, and I-0539 is closed
status: done
parent: S-1079
owner: alex
created: 2026-12-29T17:29:58Z
updated: 2026-12-29T18:23:25Z
transitions:
  - to: ready
    at: 2026-12-29T18:21:43Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T18:21:43Z
    by: system-flow
  - to: done
    at: 2026-12-29T18:23:25Z
    by: agent-S-1079
stream: S-1079
tags: [flai]
touches: [design/issues/I-0539-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md, design/issues/summary.md]
after: [T-4621, T-4625]
usage:
  source: log
  seconds: 100
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 14
      output: 57
      cache_read: 326352
      cache_write: 58640
      cost: 0.3276
---
# T-4626 The write tests run at once leave the shared run records alone, and I-0539 is closed

## Work

- Repeat what I-0539 records. Run `writes.test.ts`, `save.test.ts`, and `designer.test.ts` together through `scripts/flaiover-unit.sh`, in at least three runs at the same time, with `FLAI_CONFIG` set to a scratch configuration that stands in for the shared one. Never point it at `~/.flai` or at the main checkout's own configuration.
- Check that every run passes and that no `serve` folder appears beside the scratch configuration.
- Close the issue with `flai issue close I-0539 --reason`, naming both fixes: the tests' own configuration, and the lock and temporary file of each write.
- Read the plan's thread on S-1079 for the operator's answer on S-1080, I-0543, and I-0544 before closing this task.

It waits for T-4621 and T-4625, since it checks the two fixes together and its reason names both.

## Done when

- The runs at the same time all pass, and the narrative records the command and the result.
- I-0539 is closed with a reason that says what fixed it, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` is clean for the story.

## Notes
