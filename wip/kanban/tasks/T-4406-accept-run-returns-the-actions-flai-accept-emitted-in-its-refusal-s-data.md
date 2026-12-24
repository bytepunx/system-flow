---
id: T-4406
type: task
nature: improvement
title: accept.run returns the actions flai accept emitted in its refusal's data
status: backlog
parent: S-1035
owner: alex
created: 2026-12-23T03:54:38Z
updated: 2026-12-23T03:54:38Z
transitions: []
stream: S-1035
tags: [cli]
touches: [flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_items_test.go]
after: [T-4404]
---
# T-4406 accept.run returns the actions flai accept emitted in its refusal's data

## Work

Criterion 2, the host API's half. It waits for T-4404, whose structured output it reads.

- `accept.run` (`flai/internal/hostapi/writes_items.go`, about line 814) and `accept.resolve` (about line 870) map exit 4 to `Refused`. Read the actions `flai accept` emitted and put them in the refusal's `Data`, in the shape the ADR decides.

## Done when

- Tests in `writes_items_test.go` run a refused acceptance and find its actions in the refusal.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
