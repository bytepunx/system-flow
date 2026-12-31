---
id: S-1122
type: story
nature: improvement
title: Starting, watching, stopping, and restarting an agent is a package of its own that flai serve's passes and roles call
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:33Z
updated: 2026-12-31T13:27:00Z
transitions: []
tags: [cli]
topics: [testing, architecture, harness]
touches: [flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/serve/agent_events.go, flai/internal/serve/agent_events_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_harness.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/limit.go, flai/internal/serve/limit_test.go, flai/internal/serve/proc_linux_test.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_windows.go, flai/internal/serve/reply_read.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/stop.go, flai/internal/serve/stop_test.go, flai/internal/serve/stream.go, flai/internal/serve/stream_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/start.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flai/internal/serve/starved.go, flai/internal/serve/orchestrate.go, flai/internal/serve/curate.go, flai/internal/serve/analyze.go, flai/internal/serve/merger.go, flai/internal/serve/readyempty.go, flai/internal/serve/refused_thread.go, flai/internal/serve/checks_thread.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/dated_block.go, flai/internal/serve/kinds.go, flai/internal/serve/serve.go, flai/internal/serve/gateway_test.go, scripts/gateway-smoke.sh, scripts/litellm.sh, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md]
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
    - kind: orchestrator
      seconds: 33
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 11
          output: 70
          cache_read: 377102
          cache_write: 110893
          cost: 0.6249
draft: true
forecast:
  duration: 4h
  delivery: 2027-01-02T20:08:00Z
  basis: "Its own forecast of 4h; 27th in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-1117, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120 and S-1121."
  by: flai
  at: 2026-12-31T13:27:00Z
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

## Notes

- Move, do not rewrite, but for the methods that must become functions.
- The split touches files many stories change. Land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1119: this package stands on the base package S-1119 takes out of `serve`, with its state folder, entry, and refusal.
- Why it comes before the kluster, job, and role splits: by the planner's reading, the strategic files use 51 names defined in these files, the kluster files 19, and the job files 14. None of them can leave `serve` while the launcher is in it, without an import cycle.
- The knots, for the story's agent: 27 of the launcher's methods stand in `starved.go`, `plan.go`, `role.go`, `orchestrate.go`, `curate.go`, `analyze.go`, `merger.go`, and `readyempty.go`, and 11 more in `checks_thread.go`, `refused_thread.go`, `thread_sendback.go`, and `dated_block.go`. The launcher files use 10 names of the strategic files, 11 of the host files, and 8 of the forge files.
- Touches: the launcher's files and tests are layout. The others declare methods on its types. `scripts/gateway-smoke.sh` names the package `TestGateway` runs in, and `scripts/litellm.sh` names `gateway_test.go`.
- Agents, budget, and usage are 10,600 lines of source and 15,800 of tests, so it is the largest of the splits. If it does not fit a few sessions, split off the budget and the usage first.
- Forecast 4h, against the 2h19m `flai forecast` gives from the touches and the criteria. It is the largest move, 26,000 lines with tests, and 39 methods on the launcher become functions first.
- Delivery 2027-01-03T01:04:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
