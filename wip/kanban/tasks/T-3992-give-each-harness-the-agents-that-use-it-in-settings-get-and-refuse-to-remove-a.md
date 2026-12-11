---
id: T-3992
type: task
nature: feature
title: Give each harness the agents that use it in settings.get, and refuse to remove a harness an agent names
status: backlog
parent: S-0944
owner: alex
created: 2026-12-11T19:12:27Z
updated: 2026-12-11T19:12:27Z
transitions: []
stream: S-0944
tags: [cli]
touches: [flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/cmd/serve_harness.go, flai/cmd/serve_actions_test.go]
after: [T-3990]
---
# T-3992 Give each harness the agents that use it in settings.get, and refuse to remove a harness an agent names

## Work

In `flai/internal/hostapi/settings.go`, give each harness in `settings.get` `used_by`, the agents of the project that name it, and the list of the project's agents with their harness, model, and `enabled`, from the manifest; make the remove change refuse a harness in use, naming its agents. Make `flai serve agent harness remove` (`flai/cmd/serve_harness.go`) refuse the same way. Waits for T-3990, whose manifest fields it reads; runs beside T-3991, with no file in common.

## Done when

Tests cover `used_by` with the default agent, a sub-agent role, a strategic agent, and a defined role, and the refused removal through the command and the host API, and `flai test` passes on the changed packages.

## Notes
