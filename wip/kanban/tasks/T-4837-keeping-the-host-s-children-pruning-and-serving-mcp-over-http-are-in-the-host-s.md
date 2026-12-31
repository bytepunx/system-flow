---
id: T-4837
type: task
nature: improvement
title: Keeping the host's children, pruning, and serving MCP over HTTP are in the host's and the MCP server's domains
status: backlog
parent: S-1124
owner: agent
created: 2026-12-31T13:03:46Z
updated: 2026-12-31T14:19:16Z
transitions: []
stream: S-1124
tags: [cli]
touches: [flai/cmd/host.go, flai/cmd/host_autostart.go, flai/cmd/host_autostart_test.go, flai/cmd/host_integration_test.go, flai/cmd/host_prune.go, flai/cmd/host_prune_test.go, flai/cmd/host_test.go, flai/cmd/host_versions_test.go, flai/cmd/mcp_http.go, flai/cmd/mcp_http_permission_test.go, flai/cmd/mcp_http_test.go, flai/internal/host/host.go, flai/internal/mcphttp/mcphttp.go, flai/domains.yaml, flai/cmd/serve.go, flai/cmd/serve_test.go, flai/cmd/serve_mcp.go, flai/cmd/serve_mcp_test.go, flai/cmd/serve_pprof.go, flai/cmd/serve_settings_test.go, flai/cmd/serve_view.go, flai/cmd/selfupgrade_test.go, flai/internal/proc/proc_unix.go, flai/internal/proc/proc_windows.go, flai/internal/proc/proc_test.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_windows.go, flai/internal/serve/agents_start.go, flai/internal/serve/operator_text_test.go]
after: [T-4836]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 32
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 13
          cache_read: 189502
          cache_write: 4991
          cost: 0.2499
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

Added by planner-S-1124 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled.

- **`serve` imports both packages already,** so an import of `serve` from either is a cycle, not only a breach of the Done when. Three things come out of `serve` first:
  - `Detach` and `Terminate`, in its `proc_unix.go` and `proc_windows.go`, go to `flai/internal/proc`. `serve` keeps the names and calls them there, as it does for `Alive`. S-1122 moves those two files to the launcher's package, and may land first.
  - The names of the token and state files, the age at which a state is stale, and the two variables, in `agents_start.go`, go to `mcphttp`.
  - `ContainerGateways`, `ResolveMCPBinds`, and the registry of projects are passed in as functions or as answers already read.
- **`mcphttp` cannot import `mcpserver`,** which reaches it through `harness`. What builds a caller's server and binds it to a run stays in `cmd`: `mcpHTTPOptions`, `mcpHTTPServer`, `mcpBind`, `mcpServedAgent`, and `runsNow`. The moved code takes an `http.Handler`.
- **27 packages depend on `mcphttp`,** `harness`, `serve`, and `mcpserver` among them, and 3 on `host`. Only `main` depends on `cmd`. Where the code goes instead is open until S-1117 is accepted, as the Planning notes of S-1124 say.
- **The prune cannot be in a package the dashboard's code imports.** It reads the dashboard's record and imports `agentimage`, which imports `flai/internal/dashboard`.
- **The choice of addresses is in `serve_mcp.go`,** which no task named: `mcpAddrsFor`, `listenableHosts`, the port helpers, and `rememberedMCPAddr`. The launcher calls them. The commands of `flai serve mcp` in the same file stay.
- **Other callers in `cmd`:** `serve.go` and `serve_view.go` read the server's state, and `serve_pprof.go` uses `loopback`.
- **`host_autostart.go`** calls `flai/internal/autostart` already. What is left there is mostly printing.
- **The tests to account for:** 22 functions in the five host files, 17 in the two of `mcp_http`, and 13 in `serve_mcp_test.go`.
  - Two of the 17 are named `test`, and a parent in `stream_sync_test.go` runs them. A search for `func Test` misses them.
  - `TestTheHostRestartsOnWhatTheUpgradeInstalled` in `selfupgrade_test.go` tests the launcher.
  - `serve_test.go` and `serve_settings_test.go` call the state and token functions.
  - The tests of who may call which tool, in `mcp_http_test.go` and `mcp_http_permission_test.go`, stay with the wiring they test. `mcp_judge_test.go` uses their helpers.
- **The operator text guard,** `flai/internal/serve/operator_text_test.go`, needs each new folder in its `opScanned`, as in T-4836.
