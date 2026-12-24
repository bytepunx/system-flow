---
id: T-4400
type: task
nature: improvement
title: The forge's threads carry Turn on forge and Accept
status: done
parent: S-1034
owner: alex
created: 2026-12-23T03:53:42Z
updated: 2026-12-24T17:38:11Z
transitions:
  - to: ready
    at: 2026-12-24T16:54:57Z
    by: agent-S-1034
  - to: in-progress
    at: 2026-12-24T16:54:58Z
    by: agent-S-1034
  - to: done
    at: 2026-12-24T17:38:11Z
    by: agent-S-1034
stream: S-1034
tags: [cli]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/forge/pullrequest.go, flai/internal/forge/pullrequest_test.go]
after: [T-4397]
usage:
  source: log
  seconds: 2593
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 272
      output: 14360
      cache_read: 3824251
      cache_write: 136833
      cost: 1.8403
---
# T-4400 The forge's threads carry Turn on forge and Accept

## Work

Criteria 3, 5, and 6. It waits for T-4397, whose constructors it uses.

- `flai/internal/serve/forge.go` (about lines 223, 286, and 292, rows A21–A23): `settings.action` for `forge` where the text says `flai serve enable forge`, and `accept.run` where it says `flai accept`. `flai forge push` and `flai stream open` keep their words; S-1042 and S-1043 add their methods and buttons.
- `failureText` in `forge.go` (about line 775, A34): words that send the operator to the review page's forge status, not `flai forge status`.
- `verifyText` in `flai/internal/forge/pullrequest.go` (about line 139, A35): the pull request's body names the review page, where the close-out runs, in place of `flai verify` for the operator. A pull request's body is drawn on the forge, which draws no button.

## Done when

- Tests in `forge_test.go` and `pullrequest_test.go` find the actions, and the operator's words name no command.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Widened by agent-S-1034 to rows A34 and A35, placed in S-1034 on TH-1620.
