---
id: T-4427
type: task
nature: improvement
title: Host API methods move the host-wide checks to a root and clear them, behind the host action S-1030 names
status: backlog
parent: S-1040
owner: alex
created: 2026-12-23T03:59:24Z
updated: 2026-12-23T06:29:52Z
transitions: []
stream: S-1040
tags: [cli]
touches: [flai/internal/hostapi/checks_state.go, flai/internal/hostapi/checks_state_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, design/system/flai-cli.md]
---
# T-4427 Host API methods move the host-wide checks to a root and clear them, behind the host action S-1030 names

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add the two specs in a new `checks_state.go` and merge them in `writeMethods` (`flai/internal/hostapi/writes_methods.go`). Their `build` runs `flai serve checks move --to <root>` and `flai serve checks clear` (`flai/cmd/serve_checks.go`, about lines 109–147). Validate the root as a served project's. Give them the host action S-1030 decides, and a `describe` each.
- Add them to the contract test.

## Done when

- Tests in `checks_state_test.go` cover a move, a clear, a root that is not served, and a refusal with the host action off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
