---
id: T-4837
type: task
nature: improvement
title: Keeping the host's children, pruning, and serving MCP over HTTP are in the host's and the MCP server's domains
status: backlog
parent: S-1124
owner: agent
created: 2026-12-31T13:03:46Z
updated: 2026-12-31T13:04:23Z
transitions: []
stream: S-1124
tags: [cli]
touches: [flai/cmd/host.go, flai/cmd/host_autostart.go, flai/cmd/host_autostart_test.go, flai/cmd/host_integration_test.go, flai/cmd/host_prune.go, flai/cmd/host_prune_test.go, flai/cmd/host_test.go, flai/cmd/host_versions_test.go, flai/cmd/mcp_http.go, flai/cmd/mcp_http_permission_test.go, flai/cmd/mcp_http_test.go, flai/internal/host/host.go, flai/internal/mcphttp/mcphttp.go, flai/domains.yaml]
after: [T-4836]
---
# T-4837 Keeping the host's children, pruning, and serving MCP over HTTP are in the host's and the MCP server's domains

## Work

Criteria 1 to 6 for the host and the MCP server. Its place in the plan: after the dashboard's, since `host.go` and `dashboard.go` share helpers in one package.

Move the host's launcher, its versions and upgrade, and the prune into `flai/internal/host`. Move the addresses, listeners, state file, token, start, stop, and restart of the HTTP MCP server into `flai/internal/mcphttp`. The functions return data and typed errors, and `cmd` prints. Move or split the tests as `code-domains.md` says, and go on with the list in the narrative.

## Done when

- Neither package imports Cobra, `cmd`, or `serve`.
- The tests cover a child that ends and one that never answers, a taken and a malformed address, a state file that is missing or stale, a token that is rotated, and a prune where Docker fails.
- The list accounts for every test function there was before, and the tests of `./cmd`, `./internal/host`, and `./internal/mcphttp` pass, those that need real git too.

## Notes
