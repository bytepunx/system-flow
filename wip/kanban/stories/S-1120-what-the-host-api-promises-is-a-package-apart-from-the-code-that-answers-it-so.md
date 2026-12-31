---
id: S-1120
type: story
nature: improvement
title: What the host API promises is a package apart from the code that answers it, so flai serve no longer compiles every handler
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T12:59:38Z
updated: 2026-12-31T13:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, devex]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_run.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/images.go, flai/internal/hostapi/components.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/contract_test.go, flai/internal/check/hostchecks_external_test.go, flai/domains.yaml, system-flow.yaml, design/system/code-domains.md, design/system/flai-cli.md]
after: [S-1118]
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
      seconds: 17
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 31
          cache_read: 149012
          cache_write: 37684
          cost: 0.239
draft: true
forecast:
  duration: 1h15m
  delivery: 2027-01-02T16:32:00Z
  basis: "Its own forecast of 1h15m; 25th in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1117, S-1118 and S-1119."
  by: flai
  at: 2026-12-31T13:20:53Z
---
# S-1120 What the host API promises is a package apart from the code that answers it, so flai serve no longer compiles every handler

## Goal

A story that changes how a host API method answers no longer reaches `serve` through an import, and one that changes `serve` depends only on the types and names both sides agreed on. The contract between flai serve and the host API is written in one small package.

## Acceptance criteria

- [ ] A contract package holds what the packages outside `hostapi` use of it: the host actions, the journal entry, the request and what a write answers, the `Host` a caller fills in, the errors, and the types of the image, component, and kluster jobs. It imports none of the handlers.
- [ ] `serve` uses the contract package for all of these. The one place that still needs the handlers, where the methods are given to the channel, takes them from its caller or is a listed exception with its reason.
- [ ] Behaviour is unchanged. Every test function still exists and passes. The method names, parameters, answers, and errors the dashboard sees are the same, as `contract_test.go` and flaiover's tests of the built flai show.
- [ ] The `flaiover-flai` tier selects a change to the contract package.
- [ ] `flai/domains.yaml` holds the package, and the domain check passes.
- [ ] `code-domains.md` has this split's row in its table of figures: the packages that import a handler, directly or through others, before and after, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4816 The contract package holds what serve and the commands use of hostapi, and hostapi's handlers import it
- T-4817 serve uses the contract package alone, and takes the host methods from its caller
- T-4821 The figures of the host API contract split go into code-domains.md

## Notes

- The epic asks for a split of `hostapi`. Its own tests are quick, so this split cuts what depends on it, not its test time.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1118: this story adds its package to `flai/domains.yaml`, in the form S-1118's check reads, and keeps that check passing.
- Evidence: S-1092 changed `actions` and `hostapi`, and its `go-test` tier took 14 s. So dividing the handlers among packages would save little, and the plan does not propose it. A change to `hostapi` reaches 17 other packages through imports, since `serve`, `mcpserver`, and `cmd` import it, and a test of `check` does.
- `serve` uses 43 names of `hostapi`, tests left out. All but `MethodsFor`, `ImportMethods`, and `ExecRunner` are types, constants, errors, or a question about an action.
- Touches: each file is where one of those names is defined. `hostchecks_external_test.go` imports `hostapi` for the actions. `system-flow.yaml` holds the `flaiover-flai` tier's paths. The new package's folder does not exist yet, so it is not claimed.
- Forecast 1h15m, against the 47m `flai forecast` gives from the touches and the criteria. Its second task also changes the import in 90 files of serve, by one command, and runs the real-git tests of five packages.
- Delivery 2027-01-02T15:37:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
