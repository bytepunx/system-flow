---
id: T-4069
type: task
nature: remediation
title: Reproduce I-0473's two writes as refused, record the rules in flai-cli.md, and close I-0473
status: done
parent: S-0960
owner: alex
created: 2026-12-14T20:18:01Z
updated: 2026-12-14T21:27:36Z
transitions:
  - to: ready
    at: 2026-12-14T21:19:00Z
    by: agent-S-0960
  - to: in-progress
    at: 2026-12-14T21:19:18Z
    by: agent-S-0960
  - to: done
    at: 2026-12-14T21:27:36Z
    by: agent-S-0960
stream: S-0960
tags: [flai, mdlint]
touches: [flai/internal/workitem/lint_test.go, flai/internal/digest/write_test.go, design/system/flai-cli.md, design/issues/I-0473-flai-s-lint-of-what-it-writes-in-wip-judges-no-md051-or-md028-so-a-link-a.md, design/issues/summary.md]
after: [T-4067, T-4068]
usage:
  source: log
  seconds: 495
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 40
      output: 264
      cache_read: 1463112
      cache_write: 116664
      cost: 0.6337
---
# T-4069 Reproduce I-0473's two writes as refused, record the rules in flai-cli.md, and close I-0473

## Work

Reproduce I-0473 where it happened. In `flai/internal/workitem/lint_test.go`, create a task whose body links `[Keys](#keys)` with no Keys heading, as planner-S-0909's did, and log an activity entry quoting it: both are refused with `MD051` and the line, and nothing is written. In `flai/internal/digest/write_test.go`, a `digest.New` whose body has a blank line between two blockquotes is refused with `MD028`.

Add MD051 (S-0960) and MD028 (S-0960) to the rules the `mdlint/` line of `design/system/flai-cli.md`'s internal structure names, beside MD007, MD038, and MD056. Run `flai check` in the story's worktree and note in the story's Notes any `markdown.MD051` or `markdown.MD028` the rules now find in wip files the story does not change: those are main's, warned and not failed (I-0117).

Then close the issue: `flai issue close I-0473 --reason "..."`, saying that flai's lint now judges MD051 and MD028 and that flai serve quotes a fragment link in a run's summary.

Waits for T-4067 and T-4068: the reproductions need both rules, and the activity entry's refusal sits beside T-4068's quoting.

## Done when

- The two reproductions fail on the story's base and pass on its branch.
- `design/system/flai-cli.md` names MD051 and MD028 among mdlint's rules.
- I-0473 is closed with its reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` and the markdown lint pass.

## Notes

None.
