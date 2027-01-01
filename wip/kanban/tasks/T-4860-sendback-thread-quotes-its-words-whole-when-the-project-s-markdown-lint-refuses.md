---
id: T-4860
type: task
nature: remediation
title: sendback.Thread quotes its words whole when the project's markdown lint refuses them, so a send back still gets its thread
status: done
parent: S-1130
owner: alex
created: 2026-12-31T23:48:53Z
updated: 2027-01-01T00:06:00Z
transitions:
  - to: ready
    at: 2026-12-31T23:53:37Z
    by: agent-S-1130
  - to: in-progress
    at: 2026-12-31T23:53:38Z
    by: agent-S-1130
  - to: done
    at: 2027-01-01T00:06:00Z
    by: agent-S-1130
stream: S-1130
tags: [flai]
touches: [flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/lane_restart_test.go, flai/internal/serve/quoted_output_test.go, flai/internal/serve/statejob_flai_test.go]
usage:
  source: log
  seconds: 742
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 269
      output: 6753
      cache_read: 938649
      cache_write: 57722
      cost: 0.7856
    - model: claude-sonnet-5-6
      input: 82
      output: 36251
      cache_read: 3764675
      cache_write: 342533
      cost: 1.5955
---
# T-4860 sendback.Thread quotes its words whole when the project's markdown lint refuses them, so a send back still gets its thread

## Work

`sendback.Thread` in `flai/internal/sendback/sendback.go` answers the lint's refusal to its caller, which only logs it. The rebase and resolve job, the state job, and `flai accept` all call it, so one fallback here serves the three.

- When the write fails with a `*mdlint.Error`, write once more, with the same title and the same actions. The text is then one plain sentence saying the project's markdown lint refused these words as written, followed by the words whole through `mdlint.Fenced`.
- Do the same whether the entry opens a new thread or replies on the one still open.
- Log or answer that the fallback was used, so that the lint's finding is not lost.
- Answer any other error as today, and write nothing a second time for it.
- Check that nothing in flai reads back a phrase of these entries in a way the fence breaks, such as `sendback.IsRepeat` or the kinds a move to review resolves.

It waits for no task.

## Done when

- With a project whose lint refuses the text, `sendback.Thread` answers a thread that holds every word of the text and carries the operator's actions.
- Tests cover a new thread, a reply on an open one, a text that passes and is written unquoted, and a text with runs of backticks in it.
- Tests cover the failures: a second refusal is answered as an error with nothing written, and an error that is not the lint's is answered without a second write.
- `flai test` on the changed paths passes.

## Notes
