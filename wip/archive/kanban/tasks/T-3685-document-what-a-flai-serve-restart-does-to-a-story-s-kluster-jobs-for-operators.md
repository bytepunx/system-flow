---
id: T-3685
type: task
nature: remediation
title: Document what a flai serve restart does to a story's kluster jobs for operators and users, and close I-0431
status: done
parent: S-0862
owner: alex
created: 2026-11-29T08:53:35Z
updated: 2026-11-29T10:20:25Z
transitions:
  - to: ready
    at: 2026-11-29T10:19:40Z
    by: agent-S-0862
  - to: in-progress
    at: 2026-11-29T10:19:40Z
    by: agent-S-0862
  - to: done
    at: 2026-11-29T10:20:25Z
    by: agent-S-0862
stream: S-0862
tags: []
touches: [docs/operators/index.md, docs/users/flai.md, design/issues/I-0431-a-flai-serve-restart-cancels-a-story-s-kluster-deploy-or-checks-and-the.md, design/issues/summary.md, design/system/flai-cli.md]
after: [T-3684]
usage:
  source: log
  seconds: 45
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 20
      output: 8653
      cache_read: 1524004
      cache_write: 91428
      cost: 0.9718
---
# T-3685 Document what a flai serve restart does to a story's kluster jobs for operators and users, and close I-0431

## Work

Write down what the story built, and close the issue. It waits for T-3684, the last of the code, so the documentation says what was built.

- In `docs/operators/index.md`, add kluster jobs to the auto-upgrade's drain beside close-out, rebase and resolve, and state jobs, and say that a kluster job a restart cuts is interrupted and run or asked again.
- In `docs/users/flai.md`, under "When a story's deploy or its checks fail", say in its own paragraph that a run serve's restart cut is no failure and sends nothing back, and that a held `kluster_deploy` or `flai checks run --job` answers `held`.
- Close I-0431 with `flai issue close I-0431 --reason`, naming the ADR and what fixed each instance, which regenerates `design/issues/summary.md`.

## Done when

- Both documents say what a restart does to a kluster job.
- I-0431 is closed with its reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
