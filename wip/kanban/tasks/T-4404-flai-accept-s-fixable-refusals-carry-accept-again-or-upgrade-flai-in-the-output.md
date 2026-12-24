---
id: T-4404
type: task
nature: improvement
title: flai accept's fixable refusals carry Accept again or Upgrade flai in the output accept.run reads
status: done
parent: S-1035
owner: alex
created: 2026-12-23T03:54:29Z
updated: 2026-12-24T17:52:53Z
transitions:
  - to: ready
    at: 2026-12-24T17:16:46Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T17:16:46Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T17:52:53Z
    by: agent-S-1035
stream: S-1035
tags: [cli]
touches: [flai/cmd/accept.go, flai/cmd/accept_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/accept_markdown.go, flai/cmd/accept_markdown_test.go, flai/cmd/accept_refusal.go, flai/cmd/refusal.go]
after: [T-4496]
usage:
  source: log
  seconds: 2167
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 337
      output: 41677
      cache_read: 8004392
      cache_write: 322413
      cost: 4.2846
---
# T-4404 flai accept's fixable refusals carry Accept again or Upgrade flai in the output accept.run reads

## Work

Criterion 2, the CLI's half. It waits for nothing in this story.

- Find the refusals that end "then run `flai accept <id>` again": `flai/cmd/accept.go` (about lines 1165, 1190, 1304, 1434, and the `rule:` refusals S-1030's inventory lists), `catchUpMain` and `removeStoryCheckout` in `accept_remote.go` (about lines 182–260), and `unfixedError` in `accept_markdown.go` (about line 314). Give each an `accept.run` action for its story.
- `resolveAccept` in `accept_resolve.go` (about lines 72–137): `accept.run` where it says "accept it with `flai accept`", and `host.upgrade` where it says "upgrade with `flai self-upgrade`".
- Emit the actions in the structured output `accept.run` reads (the NDJSON stream or `--json`), as the ADR decides. The words a shell user reads stay as they are.
- `accept.go` is also changed by S-1029 and S-1031: sync first.

## Done when

- Tests in each file's `_test.go` find the action in the structured output for each refusal, and the words unchanged. `accept_markdown_test.go` is new.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
