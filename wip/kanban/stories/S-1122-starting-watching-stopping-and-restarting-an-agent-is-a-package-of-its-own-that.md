---
id: S-1122
type: story
nature: improvement
title: Starting, watching, stopping, and restarting an agent is a package of its own that flai serve's passes and roles call
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:33Z
updated: 2027-01-02T11:12:49Z
transitions: []
tags: [cli]
topics: [testing, architecture, harness]
touches: [design/system/agent-adapters.md, design/system/agent-coordination.md, design/system/agent-prose.md, design/system/code-domains.md, design/system/design-system-tool.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/kluster.md, design/system/server-performance.md, design/system/strategic-agents.md, design/system/workflow-agents.md, flai/domains.yaml, flai/internal/mcpserver/server.go, flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/serve/agent_events.go, flai/internal/serve/agent_events_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_harness.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/analysis_schedule.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_thread.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/commit.go, flai/internal/serve/commit_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/dated_block.go, flai/internal/serve/dated_block_test.go, flai/internal/serve/default_agent_test.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/gateway_test.go, flai/internal/serve/handover_test.go, flai/internal/serve/hold_test.go, flai/internal/serve/imagecheck_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/kinds.go, flai/internal/serve/kinds_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/limit.go, flai/internal/serve/limit_test.go, flai/internal/serve/mcpbind.go, flai/internal/serve/mcpbind_test.go, flai/internal/serve/mcpwait_next_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/notify.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/orchestrate_timeout_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/proc_linux_test.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_windows.go, flai/internal/serve/readyempty.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan.go, flai/internal/serve/replan_test.go, flai/internal/serve/reply_read.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/review_wait_test.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_schedule.go, flai/internal/serve/role_test.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/starved.go, flai/internal/serve/stop.go, flai/internal/serve/stop_test.go, flai/internal/serve/stream.go, flai/internal/serve/stream_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/testdata/auth-expired-result.jsonl, flai/internal/serve/testdata/opencode-run.jsonl, flai/internal/serve/testdata/usage-limit-result.jsonl, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/usage/litellm_test.go, flai/internal/usage/openrouter_test.go, scripts/README.md, scripts/gateway-smoke.sh, scripts/litellm.sh, flai/internal/serve/sendback_record.go, flai/internal/serve/sendback_record_test.go, flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/internal/serve/quoted_output_test.go, system-flow.yaml, flai/internal/verify/select_test.go, design/system/workflow.md]
after: [S-1119]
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
      seconds: 937
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 110
          output: 102957
          cache_read: 14750875
          cache_write: 690703
          cost: 10.4712
    - kind: orchestrator
      seconds: 280
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 56
          output: 372
          cache_read: 2565542
          cache_write: 474288
          cost: 3.8929
cost_of_delay:
  value: 137.81
  by: system-flow
  at: 2027-01-02T09:33:26Z
forecast:
  duration: 5h40m
  delivery: 2027-01-03T18:48:00Z
  basis: "Its own forecast of 5h40m; 24th in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120 and S-1121."
  by: flai
  at: 2027-01-02T11:12:49Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:42:16Z
---
# S-1122 Starting, watching, stopping, and restarting an agent is a package of its own that flai serve's passes and roles call

## Goal

How an agent is started, watched, restarted, stopped, and paid for is one package. A story that changes it tests that package, and a story that changes a pass or a role of `serve` no longer runs its tests. The strategic roles can then leave `serve` too, since they start agents through it.

## Acceptance criteria

- [ ] A package holds the launcher, the kept runs and their states, the container and Claude Code checks, the budget and limits, the usage taken from an agent's log, the restarts, and the stops. It imports the base package and not `serve`, and it names no strategic role's rules.
- [ ] What a role or a pass needs of the launcher is an interface or a set of exported functions, listed in `code-domains.md`. No file outside the package declares a method on its types.
- [ ] Behaviour is unchanged. Every test function of the moved files still exists and passes, in the package of the code it tests, and the narrative holds the count before and after. `flai test gateway` still finds its test.
- [ ] A test in `serve` covers the boundary: a story in ready gets its agent, a run that ends is seen by the pass that waits for it, and a hold on the budget holds a role's start and a story's.
- [ ] `flai/domains.yaml` holds the package, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the packages and test time a change to the launcher selects, and those a change to another part of `serve` selects, before and after, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4822 The roles' and passes' methods on the launcher become functions over what it exports
- T-4823 The launcher's files and tests move to their package, and serve and the commands call it
- T-4824 The figures of the launcher split and the interface it offers go into code-domains.md
- T-4846 The launcher keeps its state and its options over the base package, and takes nothing of serve's own Dir or Options
- T-4847 The launcher's tests stand on a lab of their own, apart from the tests of the roles and jobs

## Notes

- Move, do not rewrite, but for the methods that must become functions.
- The split touches files many stories change. Land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048, revisited the same day by planner-S-1122, whose plan the orchestrator approved on TH-1811, and again on 2027-01-02, first by planner-E-0048, after S-1117, and then by planner-S-1122.

- `after` S-1119: this package stands on the base package S-1119 takes out of `serve`, with its state folder, entry, and refusal.
- **What S-1117 found:** the split stands, at about 16 s a story that changes `serve`. The launcher's tests take 31 s, and 48 of the 90 stories that changed `serve` changed nothing they check. The target is 25 s less for a change to another part of `serve`.
- **Why it comes before S-1128:** the strategic roles use 74 names of the launcher. They cannot leave `serve` while it is there, without an import cycle.
- **The kluster pass and the jobs stay in `serve`,** since TH-1826 dropped S-1126 and S-1127. The goal no longer names them. What the launcher uses of theirs, `serve` passes in.
- **Where it goes:** `flai/internal/serve/launch`, in the domain `serve`.
- Layers, one task each, since all but the last change one Go package: T-4822; T-4846; T-4847; T-4823; T-4824. The first three change `serve` from inside and leave it working. If the story grows past a few sessions, cut it after the third.
- What crosses: `code-domains.md` lists each name. 37 methods on the launcher's types stand outside its files, and T-4822 turns them into functions, with three of the new `delegate.go`. 32 methods on types of other parts stand in its files, which T-4846 cuts. About 65 of its tests name something that stays, and T-4847 divides them.
- **What the last revisit found,** as notes on the tasks, whose Work and Done when stand:
  - T-4823: the `operator-text` tier of `system-flow.yaml` reads `flai/internal/serve/*.go`, which leaves out a package below that folder. Without a wider pattern the guard would no longer run for a change to the launcher.
  - T-4847: `restart_test.go` holds the only `TestMain` of `serve`, and the one test that runs the real MCP server. That test stays in `serve`, or the domain check needs a new exception, which criterion 5 refuses.
  - T-4824: both times are taken in one session, before and after.
- Touches, all files:
  - Declared and kept: the launcher's files and tests are layout. The others declare methods on its types. `scripts/gateway-smoke.sh` names the package `TestGateway` runs in, and `scripts/litellm.sh` names `gateway_test.go`.
  - Layout: `commit.go`, `mcpbind.go`, their tests, five test files of the launcher under other names, and three files of `testdata` move too. `base.go` and `base_test.go` come from S-1119. `launcher_test.go` is new.
  - Callers: the files of `serve` that read the launcher's fields or call an unexported method of its types, and their tests.
  - Guards and paths in words: `operator_text_test.go`, `scripts/README.md`, two test files of `flai/internal/usage`, and `flai/internal/mcpserver/server.go`.
  - Design: nine documents that name files which move, `code-domains.md` with the figures, and `workflow.md`, which counts the packages the guard reads.
  - Added on 2027-01-02, as files that came after the plan: `sendback_record.go` and `delegate.go` with their tests, which declare methods on the launcher, and `quoted_output_test.go`.
  - Added by the last revisit, for the `operator-text` tier: `system-flow.yaml` and `flai/internal/verify/select_test.go`, which tests what selects it.
  - Left out: the new package's files, which are the moved ones under their names, and `flai/cmd`, whose files keep their names through `base.go`. `flai touches suggest` lists the user and operator guides first, which change with a command, and this story changes none.
- Forecast 5h40m, up from 5h15m. `flai forecast` gives 5h19m with the new touches, and two runs of the whole module's tests, before and after, add about 20 minutes.
- Cost of delay 137.81 USD a week, kept as planner-E-0048 set it. It is the story's share by forecast of E-0048's 900, as S-1240's Notes say. `flai cod` gives 133.10, since it counts the dropped stories too and gives S-1240 no more than its share. The shares of the epic's stories add up to the 900, so one is not changed alone for 25 minutes of forecast.
