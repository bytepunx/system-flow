---
id: T-4397
type: task
nature: improvement
title: Action constructors for queue.hold, publish.run, curate.run, settings.action, accept.run, story.start, and verify.run, checked against the host API
status: backlog
parent: S-1034
owner: alex
created: 2026-12-23T03:53:27Z
updated: 2026-12-23T03:53:27Z
transitions: []
stream: S-1034
tags: [cli]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go]
---
# T-4397 Action constructors for queue.hold, publish.run, curate.run, settings.action, accept.run, story.start, and verify.run, checked against the host API

## Work

Criteria 1 to 4. It waits for nothing in this story; the story waits for S-1031's action package.

- Add a constructor for each method this story's threads use, with its label, parameters, host action, and follow kind as S-1030's ADR names them. Skip any S-1031 or S-1033 already added.
- Extend the contract test in `flai/internal/hostapi/contract_test.go` to cover them.

## Done when

- Unit tests cover each constructor, and the contract test passes for them.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. The writer tasks wait for this one, so that they do not each change `action.go`.
