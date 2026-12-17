---
id: T-4201
type: task
nature: feature
title: Add the host API method host.autostart behind the host host action
status: backlog
parent: S-0986
owner: alex
created: 2026-12-17T08:35:44Z
updated: 2026-12-17T08:35:44Z
transitions: []
stream: S-0986
tags: [flai, hostapi, host]
touches: [flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go]
after: [T-4198]
---
# T-4201 Add the host API method host.autostart behind the host host action

## Work

Add `host.autostart` to `flai/internal/hostapi/writes_host.go`, modelled on `host.process`: under `ActionHost`, it takes `{"enabled": true|false}` and runs `flai host autostart enable` or `disable`, with a `say` line for the dashboard's log. It waits for T-4198, whose ADR names the method, its host action, and the command it runs; it builds only the command line, so it need not wait for the command itself.

Add tests to `flai/internal/hostapi/writes_test.go`: the command line for each value, a refusal of a missing or non-boolean `enabled`, and a refusal while the `host` host action is off.

## Done when

- `go test ./internal/hostapi/...` passes, with the new tests.
- `host.autostart` is refused with the host action off, and builds `host autostart enable` and `host autostart disable` with it on.
- `flai test` on the two files passes.

## Notes
