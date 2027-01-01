---
id: S-1122
type: story
nature: improvement
title: Starting, watching, stopping, and restarting an agent is a package of its own that flai serve's passes and roles call
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:33Z
updated: 2027-01-01T03:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, harness]
touches: [design/system/agent-adapters.md, design/system/agent-coordination.md, design/system/agent-prose.md, design/system/code-domains.md, design/system/design-system-tool.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/kluster.md, design/system/server-performance.md, design/system/strategic-agents.md, design/system/workflow-agents.md, flai/domains.yaml, flai/internal/mcpserver/server.go, flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/serve/agent_events.go, flai/internal/serve/agent_events_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_harness.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/analysis_schedule.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_thread.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/commit.go, flai/internal/serve/commit_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/dated_block.go, flai/internal/serve/dated_block_test.go, flai/internal/serve/default_agent_test.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/gateway_test.go, flai/internal/serve/handover_test.go, flai/internal/serve/hold_test.go, flai/internal/serve/imagecheck_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/kinds.go, flai/internal/serve/kinds_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/limit.go, flai/internal/serve/limit_test.go, flai/internal/serve/mcpbind.go, flai/internal/serve/mcpbind_test.go, flai/internal/serve/mcpwait_next_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/notify.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/orchestrate_timeout_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/proc_linux_test.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_windows.go, flai/internal/serve/readyempty.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan.go, flai/internal/serve/replan_test.go, flai/internal/serve/reply_read.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/review_wait_test.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_schedule.go, flai/internal/serve/role_test.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/starved.go, flai/internal/serve/stop.go, flai/internal/serve/stop_test.go, flai/internal/serve/stream.go, flai/internal/serve/stream_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/testdata/auth-expired-result.jsonl, flai/internal/serve/testdata/opencode-run.jsonl, flai/internal/serve/testdata/usage-limit-result.jsonl, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/usage/litellm_test.go, flai/internal/usage/openrouter_test.go, scripts/README.md, scripts/gateway-smoke.sh, scripts/litellm.sh]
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
      seconds: 666
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 72
          output: 76059
          cache_read: 11916124
          cache_write: 481281
          cost: 7.6908
    - kind: orchestrator
      seconds: 192
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 50
          output: 323
          cache_read: 1963355
          cache_write: 437013
          cost: 3.0779
draft: true
forecast:
  duration: 5h2m
  delivery: 2027-01-02T22:03:00Z
  basis: "Its own forecast of 5h2m; 31st in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120 and S-1121."
  by: flai
  at: 2027-01-01T03:20:53Z
---
# S-1122 Starting, watching, stopping, and restarting an agent is a package of its own that flai serve's passes and roles call

## Goal

How an agent is started, watched, restarted, stopped, and paid for is one package. A story that changes it tests that package, and a story that changes a pass or a role of `serve` no longer runs its tests. The kluster pass, the job pass, and the strategic roles can then leave `serve` too, since each of them starts agents through it.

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

Planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1122. TH-1811 summarises the plan, which the orchestrator approved there.

- `after` S-1119: this package stands on the base package S-1119 takes out of `serve`, with its state folder, entry, and refusal.
- Layers, one task each, since all but the last change one Go package: T-4822; T-4846; T-4847; T-4823; T-4824. The first three change `serve` from inside and leave it working. If the story grows past a few sessions, cut it after the third.
- Why it comes before the kluster, job, and role splits: by the planner's reading, the strategic files use 51 names defined in these files, the kluster files 19, and the job files 14. None of them can leave `serve` while the launcher is in it, without an import cycle.
- What crosses, counted again by a scan of the names each file uses:
  - 39 methods on the launcher stand outside its files, as first counted. T-4822 turns them into functions.
  - 31 methods on `serve`'s `Dir` stand in its files, as TH-1807 says, and it takes the whole `Options`. T-4846 cuts both.
  - The lab of its tests is used by 24 test files that stay, and about 65 of its tests name something that stays. T-4847 divides them.
- What there is to gain: 90 of the 170 stories that changed Go code in December changed `serve`. 48 of them changed no file of the launcher and would skip its tests, about 22% of the time of `serve`'s in the recorded runs of 15 and 16 November. 29 changed both.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the launcher's files and tests are layout. The others declare methods on its types. `scripts/gateway-smoke.sh` names the package `TestGateway` runs in, and `scripts/litellm.sh` names `gateway_test.go`.
  - Added as layout: `commit.go`, `mcpbind.go`, their tests, five test files of the launcher under other names, and three files of `testdata` move too. `base.go` and `base_test.go` come from S-1119. `launcher_test.go` is new, for `serve`'s lab and the boundary test.
  - Added as callers: the files of `serve` that read the launcher's fields or call an unexported method of its types, and their tests. `imagejob.go` and `notify.go` hold what it uses of the host's upkeep.
  - Added as guards and paths in words: `operator_text_test.go`, `scripts/README.md`, two test files of `flai/internal/usage`, and `flai/internal/mcpserver/server.go`.
  - Added as design: nine documents that name files which move.
  - Left out: `flai/cmd`, whose 37 files keep their names through `base.go`; the new package's folder, which S-1117 names; and the documents `flai touches suggest` lists, such as `docs/users/flai.md`, which change with a command.
- Forecast 5h2m, up from 4h. It is the figure `flai forecast` gives with the new touches, unadjusted. The two tasks added are the reason for the hour more.
- Delivery 2027-01-02T23:26:00Z is the playout's. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
