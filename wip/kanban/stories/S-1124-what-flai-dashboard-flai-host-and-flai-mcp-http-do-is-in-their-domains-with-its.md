---
id: S-1124
type: story
nature: improvement
title: What flai dashboard, flai host, and flai mcp http do is in their domains with its tests, and the commands only read flags and print
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:46Z
updated: 2027-01-02T11:01:45Z
transitions: []
tags: [cli]
topics: [testing, architecture, dashboard]
touches: [flai/cmd/dashboard.go, flai/cmd/dashboard_agent.go, flai/cmd/dashboard_agent_test.go, flai/cmd/dashboard_folder_test.go, flai/cmd/dashboard_porthold.go, flai/cmd/dashboard_porthold_test.go, flai/cmd/dashboard_test.go, flai/cmd/dashboard_token.go, flai/cmd/dashboard_upgrade.go, flai/cmd/dashboard_versions.go, flai/cmd/dashboard_versions_test.go, flai/cmd/dashboard_watch.go, flai/cmd/dashboard_watch_test.go, flai/cmd/host.go, flai/cmd/host_autostart.go, flai/cmd/host_autostart_test.go, flai/cmd/host_integration_test.go, flai/cmd/host_prune.go, flai/cmd/host_prune_test.go, flai/cmd/host_test.go, flai/cmd/host_versions_test.go, flai/cmd/mcp_http.go, flai/cmd/mcp_http_permission_test.go, flai/cmd/mcp_http_test.go, flai/internal/dashboard/digests.go, flai/internal/host/host.go, flai/internal/mcphttp/mcphttp.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/cmd/serve.go, flai/cmd/serve_project.go, flai/cmd/import_serve.go, flai/cmd/image.go, flai/cmd/root.go, flai/internal/serve/operator_text_test.go, flai/cmd/serve_test.go, flai/cmd/serve_mcp.go, flai/cmd/serve_mcp_test.go, flai/cmd/serve_pprof.go, flai/cmd/serve_settings_test.go, flai/cmd/serve_view.go, flai/cmd/selfupgrade_test.go, flai/internal/proc/proc_unix.go, flai/internal/proc/proc_windows.go, flai/internal/proc/proc_test.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_windows.go, flai/internal/serve/agents_start.go, design/system/flaiover-dashboard.md, design/system/release-signing.md]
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
    - kind: planner
      seconds: 46
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 4012
          cache_read: 442233
          cache_write: 61850
          cost: 0.6635
    - kind: orchestrator
      seconds: 296
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 59
          output: 328
          cache_read: 2671204
          cache_write: 429021
          cost: 3.9819
draft: true
cost_of_delay:
  value: 0
  by: system-flow
  at: 2027-01-02T09:34:23Z
forecast:
  duration: 3h
  delivery: 2027-01-03T22:01:00Z
  basis: "Its own forecast of 3h; 26th in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122 and S-1123."
  by: flai
  at: 2027-01-02T11:01:45Z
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

**Dropped. Do not finalize this story.** The delegate decided it for the operator on TH-1826, 2027-01-02. The planner may not cancel a story, so it waits in the backlog until the operator does.

- **Why:** S-1117 measured a mean saving of 10 s a story at most. The tests take 12 s, and about half of that would stay in `cmd`. E-0048 keeps a split only if it moves its target, and the test time of one story's own close-outs varies by more.
- `design/system/code-domains.md` has the figures. S-1129 judges it again with the other parts that remain.
- Cost of delay 0 USD a week, since it is not to be built.

What follows was planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1124. TH-1813 summarises the plan, whose tasks, layers, touches, and forecast the orchestrator approved there.

- **Whether to build it is open.** The planner recommends dropping it if S-1117's figures confirm these:
  - The tests in scope are quick. In eight whole test runs of 15 and 16 November, those that run under `-short` took about 9 s of the 121 s of `cmd`'s tests, summed test by test. The 80 tests of the dashboard took 1.1 s of that.
  - About 4.6 s of the 9 s is two tests that compare or drive the whole MCP server, which stay in `cmd`. So about 4.5 s can leave it.
  - Few stories change this code. Of the 121 stories that changed `cmd` in December, 9 changed one of these files, and none a `dashboard*` file.
  - The host's tests have grown since, from 9 functions to 22, so S-1117 measures them again.
- **Decided on TH-1813 by the orchestrator:**
  - The story stays a draft until S-1117 is accepted. Then put the choice to the operator on a thread: build it, keep it for the thinner commands alone, or drop it.
  - If the operator keeps it, T-4837 becomes two tasks, the MCP server first and then the host, since `host.go` calls `mcpAddrsFor` and `listenableHosts` of `serve_mcp.go`. Split it then, not before.
- **For S-1117, how to check the 4.5 s.** `scripts/test-cost.sh` prints one time for the whole of `cmd`, so it cannot confirm that figure. Sum the times of the tests in this story's files, from the `go test -json` output of the same run.
- **For S-1117, the question of domains.** 20 packages depend on `flai/internal/dashboard`, 27 on `mcphttp`, and 3 on `host`, while only `main` depends on `cmd`. S-1123 selects tests by domain, as T-4825 says: the other packages of a changed package's domain, and the domains that may import it. So a change to this code would run more tests from the domains criterion 1 names than it does from `cmd`, even in a package that only `cmd` imports. To avoid that, the new packages need a domain of their own, or S-1123 has to select by package. Decide it once `flai/domains.yaml` is written.
- `after` S-1121: this story reads the pattern S-1121 writes for a command's logic and tests outside `cmd`, and the figure in `code-domains.md` that says whether moving them pays.
- Not in `after`: S-1122. It moves `proc_unix.go` and `proc_windows.go` of `serve`, which T-4837 takes two functions from. T-4837 can do so in either place.
- Why planner-E-0048 chose these commands second: `dashboard*`, `host*`, and `mcp_http*` hold logic that packages already exist for, `flai/internal/dashboard`, `host`, and `mcphttp`. They are 5,100 lines of source and 6,600 of tests, and `serve_mcp_test.go` adds 740.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the `dashboard*`, `host*`, and `mcp_http*` files of `flai/cmd` are layout. `host.go` and `mcphttp.go` are where it placed the logic, and `digests.go` too, though that one need not change if the dashboard's code gets a package of its own. `domains.yaml` and `code-domains.md` come from S-1117, and `flai-cli.md` is design.
  - Added as callers, from a scan of the names each file uses and `flai touches suggest --refs`: `serve.go`, `serve_project.go`, `import_serve.go`, `image.go`, `root.go`, `serve_pprof.go`, and `serve_view.go` in `flai/cmd`.
  - Added as holding logic or tests of this story under another name: `serve_mcp.go`, `serve_mcp_test.go`, `selfupgrade_test.go`, `serve_test.go`, and `serve_settings_test.go`.
  - Added as what must leave `serve`, which imports `host` and `mcphttp`: `agents_start.go` and the `proc` files of `serve`, and those of `flai/internal/proc` that take the code.
  - Added as a guard: `operator_text_test.go`, which reads `flai/cmd` by folder.
  - Added as design: `flaiover-dashboard.md` and `release-signing.md` name files that move.
  - Left out: the folders of new packages, which S-1117 names, and the documents `flai touches suggest` lists, such as `docs/users/flai.md`. They change with a command's behaviour, and this story changes none.
- Forecast 3h, as before, against the 2h4m `flai forecast` gives from the touches and the criteria. 62 of the dashboard's 80 tests run the command, and each is rewritten or split, as in S-1121.
- Delivery 2027-01-03T02:09:00Z is the playout's 01:13, moved by that difference. It counts the 28 stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
