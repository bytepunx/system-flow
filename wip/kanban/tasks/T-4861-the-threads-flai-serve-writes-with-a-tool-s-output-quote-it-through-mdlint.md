---
id: T-4861
type: task
nature: remediation
title: The threads flai serve writes with a tool's output quote it through mdlint.Fenced
status: done
parent: S-1130
owner: alex
created: 2026-12-31T23:48:59Z
updated: 2027-01-01T00:06:22Z
transitions:
  - to: ready
    at: 2026-12-31T23:53:38Z
    by: agent-S-1130
  - to: in-progress
    at: 2026-12-31T23:53:39Z
    by: agent-S-1130
  - to: done
    at: 2027-01-01T00:06:22Z
    by: agent-S-1130
stream: S-1130
tags: [flai]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster.go, flai/internal/serve/forge.go, flai/internal/serve/closeoutcontinue.go]
usage:
  source: log
  seconds: 763
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 343
      output: 8615
      cache_read: 1197394
      cache_write: 73633
      cost: 1.0022
---
# T-4861 The threads flai serve writes with a tool's output quote it through mdlint.Fenced

## Work

Write the test that reproduces I-0614 first. A finding whose message holds a blank line, as eslint prints one, makes `stepText` in `flai/internal/serve/resolvejob.go` write a line of six spaces: four from `verify.Finding.Text` and two from the list item. MD009 refuses it.

- In `stepText`, put the findings in one block made by `mdlint.Fenced` in place of list items, so that no tool's words are read as markdown. Keep the limit of ten findings and the count of the rest, outside the block.
- In `threadText` of `flai/internal/serve/statejob.go`, quote the last lines through `mdlint.Fenced` in place of a fence written by hand.
- Do the same for the three failure texts in `flai/internal/serve/kluster.go` and for `failureText` in `flai/internal/serve/forge.go`.
- Have `quotedOutput` in `flai/internal/serve/closeoutcontinue.go` keep its limit of ten lines and quote through `mdlint.Fenced`.
- Look at the tool output these texts give inline, such as a suite's last line in the state job's reason. Where it can hold markdown, put it in a code span or in the block.

It waits for no task. It shares no file with T-4860, the task on `sendback.Thread`, and calls that function as it is, so the two run together.

## Done when

- A rebase and resolve job whose close-out stops with a finding that holds a blank line opens the send back's thread in a project with a markdown lint, and the job's record names the thread.
- One test per writer runs under a project's lint with output that holds trailing spaces, tabs, `** !`, a bare URL, and a line of three backticks, and finds the thread written.
- Tests cover output that is empty and findings past the limit of ten.
- The five files build no fence around a tool's output by hand.
- `flai test` on the changed paths passes.

## Notes
