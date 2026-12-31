---
id: T-4771
type: task
nature: remediation
title: flai/internal/issues refuses a new, bumped, or closed issue whose markdown the project's lint rejects, writing nothing
status: done
parent: S-1107
owner: alex
created: 2026-12-30T15:24:37Z
updated: 2026-12-31T07:31:30Z
transitions:
  - to: ready
    at: 2026-12-31T07:21:16Z
    by: agent-S-1107
  - to: in-progress
    at: 2026-12-31T07:21:16Z
    by: agent-S-1107
  - to: done
    at: 2026-12-31T07:31:30Z
    by: agent-S-1107
stream: S-1107
tags: [cli, issues, tests]
touches: [design/adrs/README.md, flai/internal/issues/issues.go, flai/internal/issues/record.go, flai/internal/issues/issues_test.go, flai/internal/issues/record_test.go, flai/internal/issues/fold_test.go, flai/internal/issues/impact_test.go, flai/internal/issues/merge_test.go, flai/internal/issues/same_second_test.go, flai/internal/issues/stories_test.go, flai/internal/issues/usage_test.go, flai/cmd/issue.go, flai/cmd/accept_summary_test.go, flai/cmd/stream_sync_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/mergequeue/batch_test.go, flai/internal/serve/serve_test.go, design/adrs/0425-flai-issue-new-bump-and-close-refuse-an-issue-whose-markdown-the-project-s-lint.md, flai/internal/issues/lint_test.go]
usage:
  source: log
  seconds: 614
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 520
      output: 16339
      cache_read: 1851973
      cache_write: 139740
      cost: 1.8172
    - model: claude-sonnet-5-6
      input: 36
      output: 22265
      cache_read: 1863086
      cache_write: 266287
      cost: 1.0748
---
# T-4771 flai/internal/issues refuses a new, bumped, or closed issue whose markdown the project's lint rejects, writing nothing

## Work

Waits for no task. Build it only once the solution is confirmed on the plan's thread.

`New`, `BumpWith`, and `Close` in `flai/internal/issues/issues.go` save an issue without linting it. Work items, threads, and digest entries go through `workitem.Repo.LintGuard`, which refuses a write that brings a finding and lets one the file already had pass.

1. Write the failing tests first, in `issues_test.go`, on a repository with a `.markdownlint.yaml`. Use the text of I-0603, the pattern `.markdownlint.*` twice in one line outside a code span (MD037), and the cases of I-0613: a bare URL, a `www.` literal, and an email address (MD034).
2. Call `LintGuard` in `New`, `BumpWith`, and `Close` on the whole issue as it would be written, before saving. The text before is empty for a new issue, and the issue as it was read for the other two. Return the `*mdlint.Error` so that callers can recognise it.
3. Leave the issue in memory as it was on a refusal, as the comment on `BumpWith` promises: change a copy, and take it over only once it is saved.
4. Give `Bump` and `Close` the repository as their first argument, as `BumpWith` has, and require it in all three, so that no unguarded way in remains. `RecordOnce` passes its own. Change the calls in `flai/cmd/issue.go`, `flai/internal/mcpserver/issues.go`, and the tests in this task's touches, and nothing else there.
5. Clean a new issue's title with `workitem.CleanTitle`, as a work item's is, so that a full stop at its end is dropped rather than refused (MD026). `NewOrBump` and `RecordOnce` look for an open issue under the cleaned title.
6. Escape each unescaped pipe of a title in the table `Summary` renders. A pipe passes the lint in the issue's own file and breaks the table's columns in `summary.md` (MD056), in a code span too.
7. Record the decision with `flai adr new`, refining ADR-0061 and ADR-0318: which writes are refused, and that text is refused rather than quoted.

Leave `LinkStory`, `ChargeStrategic`, `Fold`, and the merge at a rebase unguarded. They write no text from outside, and a refusal there would stop a sync or an acceptance over text already in the repository. Say so in the ADR.

## Done when

- [ ] A test shows `New`, `BumpWith`, `Bump`, and `Close` each refuse the text of I-0603 with an `*mdlint.Error` that names MD037 and its line; it fails without the guard
- [ ] The same holds for a bare URL, a `www.` literal, and an email address, in a title, a note, the impact's evidence, and a close reason
- [ ] A test shows a refusal leaves the folder and the issue in memory as they were: no new file, and the same bytes, count, cost, and status
- [ ] A test shows a bump or close with clean text passes on an issue that already holds a finding
- [ ] A test shows a project with no markdownlint configuration is not linted, and one whose configuration cannot be read refuses the write with that error
- [ ] A test shows a title ending in a full stop is cleaned, and that recording it again with `RecordOnce` bumps the same issue
- [ ] A test shows a `summary.md` rendered from a title with a pipe, plain and in a code span, brings no finding
- [ ] The ADR is accepted and the ADR index lists it
- [ ] The tests of `./internal/issues`, `./cmd`, `./internal/mcpserver`, `./internal/mergequeue`, and `./internal/serve` pass under `-short`

## Notes
