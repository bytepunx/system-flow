---
id: T-4501
type: task
nature: research
title: Sweep flai/ for text that tells a reader to type a command, and add each miss to the inventory's tables A, B, and D
status: done
parent: S-1058
owner: alex
created: 2026-12-24T04:25:58Z
updated: 2026-12-24T06:33:18Z
transitions:
  - to: ready
    at: 2026-12-24T06:23:40Z
    by: agent-S-1058
  - to: in-progress
    at: 2026-12-24T06:23:41Z
    by: agent-S-1058
  - to: done
    at: 2026-12-24T06:33:18Z
    by: agent-S-1058
stream: S-1058
tags: [cli, docs]
touches: [design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 577
  estimated: true
  priced_by: estimate
  models:
    - model: claude-haiku-5-5
      input: 117
      output: 128656
      cache_read: 5605675
      cache_write: 529734
      cost: 0.6661
    - model: claude-opus-5-5
      input: 12
      output: 7128
      cache_read: 867673
      cache_write: 29189
      cost: 0.5497
---
# T-4501 Sweep flai/ for text that tells a reader to type a command, and add each miss to the inventory's tables A, B, and D

## Work

Search every non-test Go file of `flai/` for a string that tells the operator or an agent to type a command: a `flai` command, a `git` command, or another program such as `claude` or `docker`. Start with what I-0524 names: the places TH-1606 spot-checked (`flai/internal/preview/accept.go` lines 863 and 1556, `flai/internal/workitem/rules.go` lines 286 and 449, `flai/internal/verify/story.go` lines 448 and 1385), the files its partial sweep found under `flai/internal`, and the packages it did not reach: `flai/cmd` and `flai/internal/hostapi`, `images`, `import`, `kluster`, `manifest`, `mcpserver`, `mergequeue`, `pending`, `pilot`, `release`, `roles`, `selfupgrade`, `serve`, and `sendback`. Hand the search to explorers, a package group each.

For each place not already a row in `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043), add a row to table A (threads and send-backs) or table B (refusals), numbered on from the last row, with its file, line, function, the text, its audience, and the host API method and status that could take the step, by ADR-0402's follow vocabulary. Leave its Place empty for the settlement task. Add each place checked that tells no one to type a command, such as help text, a log line, or a pattern, to table D with its reason. Group the lines of one function in one row, as S-1030's rows do.

This task waits for nothing in the story. It reads S-1030's table, which the story's `after` brings in.

## Done when

- Every file and package I-0524 names has been searched, and the task's Notes say which were searched and by what pattern.
- Each place in `flai/` that tells a reader to type a command is a row in table A or B, or a line in table D with its reason.
- `flai check --strict` and the markdown lint pass on `design/system/flaiover-dashboard.md`.

## Notes
