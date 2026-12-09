---
id: T-3804
type: task
nature: remediation
title: workflow.md no longer lists I-0403 among what does not follow an added state, and I-0403 is closed
status: done
parent: S-0906
owner: alex
created: 2026-12-09T00:32:42Z
updated: 2026-12-09T01:51:10Z
transitions:
  - to: ready
    at: 2026-12-09T01:49:40Z
    by: agent-S-0906
  - to: in-progress
    at: 2026-12-09T01:49:40Z
    by: agent-S-0906
  - to: done
    at: 2026-12-09T01:51:10Z
    by: agent-S-0906
stream: S-0906
tags: [docs, issues]
touches: [design/system/workflow.md, design/issues/I-0403-a-refusal-and-a-command-s-help-name-the-baseline-s-states-where-a-project-s.md, design/issues/summary.md]
after: [T-3800]
usage:
  source: log
  seconds: 90
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7
      output: 1048
      cache_read: 765565
      cache_write: 16806
      cost: 0.3086
---
# T-3804 workflow.md no longer lists I-0403 among what does not follow an added state, and I-0403 is closed

## Work

In `design/system/workflow.md`, the paragraph on E-0034's outcome lists what does not follow a state a project's workflow adds. Take I-0403 out of that list, and say in its own sentence that a rule's refusal or warning names the state the move goes to. Bump the document's `updated`.

Close I-0403 with `flai issue close I-0403 --reason "<what fixed it>"`, naming T-3800's change to the four rules in `flai/internal/workitem/rules.go` and S-0844's to `flai board limit`'s help. That writes the issue's file and `design/issues/summary.md`.

It waits for T-3800, whose change it records.

## Done when

- `design/system/workflow.md` no longer names I-0403 among what does not follow, and says a rule names the move's target state.
- I-0403 is closed with a reason naming the fix.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
