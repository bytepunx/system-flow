---
id: T-4068
type: task
nature: remediation
title: Put a fragment link in a code span where flai serve quotes a run's reply into an activity summary
status: done
parent: S-0960
owner: alex
created: 2026-12-14T20:17:52Z
updated: 2026-12-14T21:18:49Z
transitions:
  - to: ready
    at: 2026-12-14T20:56:26Z
    by: agent-S-0960
  - to: in-progress
    at: 2026-12-14T20:56:28Z
    by: agent-S-0960
  - to: done
    at: 2026-12-14T21:18:49Z
    by: agent-S-0960
stream: S-0960
tags: [flai, mdlint, serve]
touches: [flai/internal/mdlint/quote.go, flai/internal/mdlint/quote_test.go, flai/internal/serve/activity.go, flai/internal/serve/activity_test.go]
after: [T-4066]
usage:
  source: log
  seconds: 1341
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 28
      output: 145
      cache_read: 791138
      cache_write: 112330
      cost: 0.3624
---
# T-4068 Put a fragment link in a code span where flai serve quotes a run's reply into an activity summary

## Work

flai serve logs a run's final reply as its activity summary (`flai/internal/serve/activity.go`), and already puts the reply's bare URLs in code spans with `mdlint.QuoteBareURLs`, since no agent checked that line against the activity document. With MD051 judged, a reply that quotes `[Keys](#keys)` from a task, as the orchestrator's did in I-0473, would make the entry's write refused and the entry lost. Add a helper beside `QuoteBareURLs` in `flai/internal/mdlint/quote.go` that puts each link whose destination is a fragment alone in a code span, using the inline parser `QuoteBareURLs` uses, and call it on the run-end summary in `activity.go`. An agent's own `activity_log` call stays refused, with the rule and the line, so that the agent rewrites it, as `tooling.md` says.

Check `flai/internal/serve/forgestatus.go`'s `quote` while there: it joins quoted paragraphs with a `>` line, which MD028 passes, so it needs no change unless a test shows otherwise.

Waits for T-4066: the tests prove the quoted summary passes the MD051 rule it adds.

## Done when

- A test in `quote_test.go` shows the helper wraps `[Keys](#keys)` and leaves `[Doc](other.md#keys)` and plain text alone.
- A test in `activity_test.go`, after the shape of `TestARunEndQuotesABareURLInItsSummary`, shows a run whose reply holds `[Keys](#keys)` logs its entry with the link in a code span, and the activity document lints clean.

## Notes

None.
