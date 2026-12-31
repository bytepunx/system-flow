---
id: T-4773
type: task
nature: remediation
title: The design and the user guide say what flai issue refuses, and I-0605 and I-0613 are closed with what fixed them
status: done
parent: S-1107
owner: alex
created: 2026-12-30T15:24:58Z
updated: 2026-12-31T07:40:32Z
transitions:
  - to: ready
    at: 2026-12-31T07:39:58Z
    by: agent-S-1107
  - to: in-progress
    at: 2026-12-31T07:39:58Z
    by: agent-S-1107
  - to: done
    at: 2026-12-31T07:40:32Z
    by: agent-S-1107
stream: S-1107
tags: [docs, issues]
touches: [design/system/flai-cli.md, design/system/continuous-improvement.md, docs/users/flai.md, design/issues/I-0605-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md, design/issues/I-0613-flai-issue-new-bump-and-close-write-a-title-note-or-reason-into-design-issues.md, design/issues/summary.md]
after: [T-4772]
usage:
  source: log
  seconds: 34
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 107
      output: 3370
      cache_read: 382000
      cache_write: 28824
      cost: 0.3748
---
# T-4773 The design and the user guide say what flai issue refuses, and I-0605 and I-0613 are closed with what fixed them

## Work

Waits for T-4772, whose answers it describes.

1. In the `flai issue` row of `design/system/flai-cli.md`, say that `new`, `bump`, and `close` refuse text the project's markdown lint rejects, with exit 4, writing nothing, and link the ADR.
2. In `design/system/continuous-improvement.md`, say under Issue file what is linted and what is not: a hand edit of an issue's body is still caught only by the project's own lint. Correct the Cadence item on what a close-out records if it describes the form of a finding's line.
3. In `docs/users/flai.md`, in the text below the `flai issue` commands and in the rows of `issue_new`, `issue_bump`, and `issue_close`, say what is refused and how to put it right: put a pattern, a URL, or an address in backticks.
4. Close I-0605 with `flai issue close I-0605 --commit --reason`, naming this story and the ADR. Do the same for I-0613, whose cause is the same missing lint, once each of its cases is covered by a test of T-4771.

## Done when

- [ ] The three documents describe the refusal as T-4771 and T-4772 built it
- [ ] I-0605 and I-0613 are closed, each with a reason that says what fixed it, and `summary.md` lists neither
- [ ] `flai check --strict` and the markdown lint pass

## Notes
