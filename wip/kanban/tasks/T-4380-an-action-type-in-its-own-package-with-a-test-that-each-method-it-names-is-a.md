---
id: T-4380
type: task
nature: feature
title: An action type in its own package, with a test that each method it names is a registered host API write
status: backlog
parent: S-1031
owner: alex
created: 2026-12-23T03:50:12Z
updated: 2026-12-23T03:50:12Z
transitions: []
stream: S-1031
tags: [cli]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go]
---
# T-4380 An action type in its own package, with a test that each method it names is a registered host API write

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1030's ADR.

- Add the package (`flai/internal/actions` is a prediction; take the ADR's name if it gives one). The type holds the method, parameters, label, the host action it needs, and the follow kind, as the ADR decides. Give it constructors for the actions the inventory uses most, such as `accept.resolve`, `accept.run`, `settings.action`, and `host.upgrade`, so that writers do not spell methods by hand.
- The package must not import `hostapi`, which imports `threads`. Put the test that checks each constructor's method and host action against `writeMethods` (`flai/internal/hostapi/writes_methods.go`) in `flai/internal/hostapi/contract_test.go`.

## Done when

- The type and its constructors exist, with unit tests in `action_test.go`.
- The contract test fails for a constructor whose method is not registered or whose host action differs.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
