---
id: T-4397
type: task
nature: improvement
title: Action constructors for queue.hold, publish.run, curate.run, settings.action, accept.run, story.start, and verify.run, checked against the host API
status: done
parent: S-1034
owner: alex
created: 2026-12-23T03:53:27Z
updated: 2026-12-24T16:45:58Z
transitions:
  - to: ready
    at: 2026-12-24T16:31:26Z
    by: agent-S-1034
  - to: in-progress
    at: 2026-12-24T16:31:26Z
    by: agent-S-1034
  - to: done
    at: 2026-12-24T16:45:58Z
    by: agent-S-1034
stream: S-1034
tags: [cli]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go]
usage:
  source: log
  seconds: 872
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 52
      output: 272
      cache_read: 2445445
      cache_write: 105704
      cost: 1.0494
---
# T-4397 Action constructors for queue.hold, publish.run, curate.run, settings.action, accept.run, story.start, and verify.run, checked against the host API

## Work

Criteria 1 to 5. It waits for nothing in this story; the story waits for S-1031's action package.

- Add a constructor for each method this story's threads and refusals use, with its label, parameters, and follow kind as ADR-0402 names them, so that no writer task changes `action.go`. Skip those already there (`TurnOn`, `UpgradeFlai`, `RebaseAndResolve`, `RunTier`). The methods, by inventory row of `design/system/flaiover-dashboard.md` § Actions a message carries: `queue.hold` to resume (A17, criterion 1), `publish.run` (A17), `curate.run` (A20, B35, B132), `accept.run` (A22, B85), `story.start` (criterion 4), `verify.run` (A31, A35, criterion 4), `queue.add` (A31), `upgrade.start` (B54), `host.process` to start the project's MCP server (B40), and `plan.run`, `analyze.run`, and `orchestrate.start` where the role texts (B35, B132) can name the method with parameters a button can supply. Read each method's spec in `flai/internal/hostapi` for its parameters; leave out a method whose parameters a button cannot supply, such as `assistant.send`'s message, and say why in the doc comment.
- Add each to `Examples()` so the host API's contract test checks it is a write the dashboard may call, and extend `flai/internal/hostapi/contract_test.go` where it needs more.

## Done when

- Unit tests cover each constructor, and the contract test passes for them.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. The writer tasks wait for this one, so that they do not each change `action.go`. Widened by agent-S-1034 to the methods the rows TH-1620 placed in S-1034 need.
