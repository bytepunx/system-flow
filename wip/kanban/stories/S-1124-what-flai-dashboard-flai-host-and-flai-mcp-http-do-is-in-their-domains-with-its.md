---
id: S-1124
type: story
nature: improvement
title: What flai dashboard, flai host, and flai mcp http do is in their domains with its tests, and the commands only read flags and print
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:46Z
updated: 2026-12-31T13:27:00Z
transitions: []
tags: [cli]
topics: [testing, architecture, dashboard]
touches: [flai/cmd/dashboard.go, flai/cmd/dashboard_agent.go, flai/cmd/dashboard_agent_test.go, flai/cmd/dashboard_folder_test.go, flai/cmd/dashboard_porthold.go, flai/cmd/dashboard_porthold_test.go, flai/cmd/dashboard_test.go, flai/cmd/dashboard_token.go, flai/cmd/dashboard_upgrade.go, flai/cmd/dashboard_versions.go, flai/cmd/dashboard_versions_test.go, flai/cmd/dashboard_watch.go, flai/cmd/dashboard_watch_test.go, flai/cmd/host.go, flai/cmd/host_autostart.go, flai/cmd/host_autostart_test.go, flai/cmd/host_integration_test.go, flai/cmd/host_prune.go, flai/cmd/host_prune_test.go, flai/cmd/host_test.go, flai/cmd/host_versions_test.go, flai/cmd/mcp_http.go, flai/cmd/mcp_http_permission_test.go, flai/cmd/mcp_http_test.go, flai/internal/dashboard/digests.go, flai/internal/host/host.go, flai/internal/mcphttp/mcphttp.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md]
after: [S-1121]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 43594
          cache_write: 10148
          cost: 0.0689
draft: true
forecast:
  duration: 3h
  delivery: 2027-01-02T23:42:00Z
  basis: "Its own forecast of 3h; 29th in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-1117, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121, S-1122 and S-1123."
  by: flai
  at: 2026-12-31T13:27:00Z
---
# S-1124 What flai dashboard, flai host, and flai mcp http do is in their domains with its tests, and the commands only read flags and print

## Goal

A story that changes how the dashboard's container is chosen and run, how the host process keeps its children, or how the HTTP MCP server listens tests that domain. Its tests no longer run for every story that changes any command.

## Acceptance criteria

- [ ] Choosing, pulling, building, running, watching, and stopping the dashboard's container is in the dashboard's domain. Keeping the host's children and pruning is in the host's. The HTTP MCP server's addresses, state file, token, and restart are in the MCP server's. None imports Cobra or `cmd`.
- [ ] The commands in `flai/cmd` read flags, call those packages, and print.
- [ ] The tests of that behaviour are in those packages and call them directly. What stays in `cmd` checks flags, words printed, exit codes, and `--json`.
- [ ] Behaviour is unchanged. Each test function that moved is listed in the narrative with where it went, and none is dropped without the test that covers the same case.
- [ ] A test covers each boundary: a failure from docker, from a child process, and from a taken address reaches the command with the exit code and the words it had.
- [ ] `flai/domains.yaml` is current, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the time of `cmd`'s short tests before and after, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4836 The dashboard's container and its images are chosen, run, watched, and stopped by the dashboard's domain
- T-4837 Keeping the host's children, pruning, and serving MCP over HTTP are in the host's and the MCP server's domains
- T-4838 The figures of the dashboard and host commands' split go into code-domains.md

## Notes

- Docker and the host's processes stay behind the interfaces the tests already replace. No test gains a need for Docker.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1121: this story reads the pattern S-1121 writes for a command's logic and tests outside `cmd`, and the figure in `code-domains.md` that says whether moving them pays.
- Why these commands second: `dashboard*`, `host*`, and `mcp_http*` hold logic that packages already exist for, `flai/internal/dashboard`, `host`, and `mcphttp`. With `image`, `selfupgrade`, `migrate`, and `mcp`, they are 6,900 lines of source and 9,600 of tests.
- Touches: the `cmd` files are layout. The three package files are the planner's reading of where the logic goes, and the story's agent may choose others or add new ones there.
- Forecast 3h, against the 1h19m `flai forecast` gives from the touches and the criteria. Its tests are read and moved one by one as the acceptance's are, for 7,000 lines in place of 10,200.
- Delivery 2027-01-03T04:37:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
