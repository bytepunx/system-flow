---
id: S-1120
type: story
nature: improvement
title: What the host API promises is a package apart from the code that answers it, so flai serve no longer compiles every handler
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T12:59:38Z
updated: 2027-01-02T11:12:49Z
transitions: []
tags: [cli]
topics: [testing, architecture, devex]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_run.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/images.go, flai/internal/hostapi/components.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/contract_test.go, flai/internal/check/hostchecks_external_test.go, flai/domains.yaml, system-flow.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/hostapi/import.go, flai/internal/hostapi/kluster_forward.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/run_status.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/internal/hostapi/notify_test.go, flai/internal/serve/serve.go, flai/internal/serve/upgrade.go, flai/internal/serve/candidates.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/restart_test.go, flai/internal/verify/select_test.go, flai/cmd/serve.go, flai/cmd/serve_actions.go, flai/cmd/serve_methods_test.go, design/system/flaiover-dashboard.md, design/conventions/code-quality.md]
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
    - kind: planner
      seconds: 145
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 17100
          cache_read: 1742299
          cache_write: 137463
          cost: 1.7903
    - kind: orchestrator
      seconds: 169
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 296
          cache_read: 1755697
          cache_write: 392664
          cost: 2.7587
        - model: claude-sonnet-5-6
          input: 4
          output: 49
          cache_read: 23414
          cache_write: 22974
          cost: 0.0244
draft: true
cost_of_delay:
  value: 0
  by: system-flow
  at: 2027-01-02T09:34:22Z
forecast:
  duration: 2h
  delivery: 2027-01-03T08:51:00Z
  basis: "Its own forecast of 2h; 22nd in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007 and S-1119."
  by: flai
  at: 2027-01-02T11:12:49Z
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
- T-4844 serve's tests reach no host API handler, and a test in cmd covers serve with the real ones

## Notes

- The epic asks for a split of `hostapi`. Its own tests are quick, so this split cuts what depends on it, not its test time.

### Planning

**Put off. Keep this story a draft until S-1123 is accepted.** The delegate decided it for the operator on TH-1826, 2027-01-02.

- **Why it waits:** it cuts what depends on the handlers of the host API. A close-out tests only the packages a story changed, so by the measure of S-1117 it saves 0 s today. It starts to save once S-1123 has a close-out test what imports a changed package too.
- **Why S-1123 is no `after`:** this story reads nothing that S-1123 writes.
- **Before it is finalized, plan it again.** `flai/internal/hostapi` has gained files since this plan, such as `ledger.go` and five named `main_*.go`, and S-1119 to S-1128 will have moved part of `serve`.
- **Where it goes, by S-1117:** `flai/internal/hostapi/contract`. The names of the host actions are better placed in `config`, which holds the setting they are keys of. The target is that `integration-changed` selects 3 packages that import a changed handler, against 46.

What follows was planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1120, whose thread on this story, TH-1808, summarises the plan. The orchestrator approved it there.

- `after` S-1118: this story adds its package to `flai/domains.yaml`, in the form S-1118's check reads, and keeps that check passing. S-1118 waits for S-1117, so S-1117's `code-domains.md`, its targets, and `scripts/test-cost.sh` are on main by then too.
- S-1119 is no `after`, since this story reads nothing it writes. If it lands first, T-4817 covers its forge and base packages too.
- Why the handlers are not divided among packages: S-1092 changed `actions` and `hostapi`, and its `go-test` tier took 14 s.
- What reaches a handler, counted from the imports of the module's 90 packages, the main package included. This replaces the 17 this plan first gave:
  - By Go's own rule, 6 packages must be tested again when a handler changes: the main package, `cmd`, `mcpserver`, `serve`, `hostmigrate`, which imports `serve`, and `check`, for one test. After T-4817 they are 4, and after T-4844 they are 3.
  - `flai test --suite integration-changed` also follows the importers of a package that only a test ties to `hostapi`. It selects 46 today, 5 after T-4817, and 3 after T-4844. The fall to 5 comes from the one test of `check`.
- Who gains: 62 of the 169 stories that changed Go code in December changed `hostapi`, and 20 of those did not change `serve`. The close-out tests only the changed packages today, so the gain shows once S-1123 also selects the packages that depend on them.
- `serve` uses 43 names of `hostapi`, tests left out. All are types, constants, errors, or a question about an action, but `MethodsFor`, `ImportMethods`, and `WritesRunning`, which are handlers, and `ExecRunner`, which only a comment names.
- T-4844 was added because no task took the handlers out of serve's tests, and `scripts/test-cost.sh` counts the imports of test files.
- What the revisit added to the other three tasks, whose Work and Done when stand, is in their Notes.
- A second revisit, after the approval, changed no task's Work, Done when, or layer, and no figure. One test of `serve` is the only one that checks `flai_outdated` in what `project.info` answers. T-4844 now keeps that check, in `hostapi_test.go`.
- Touches, all files:
  - Declared by planner-E-0048 and kept: each file of `hostapi` that defines one of those names is layout, as is the test of `check`. `system-flow.yaml` holds the `flaiover-flai` tier's paths. `code-domains.md` and `flai-cli.md` are design. No task plans a change to `contract_test.go`, which criterion 3 names.
  - Added as layout, for T-4816: the files of `hostapi` that call the methods of `Host` and `Requests` or read `Written.stderr`, and `flai/cmd/serve_actions.go`. An alias carries neither a method nor an unexported field, so these change.
  - Added as layout, for T-4817 and T-4844: `flai/cmd/serve.go`, which hands the methods over, `select_test.go`, which tests this repository's tiers, the files of `serve` that change by more than their import, and `flai/cmd/serve_methods_test.go`, a new file.
  - Added as design: `code-quality.md` and `flaiover-dashboard.md`, which name `writes_actions.go` for what moves.
  - Left out: the other files of `serve`, which change by their import alone and are on T-4817. So is the new package's folder, which S-1117 names, and the documents `flai touches suggest` lists, such as `docs/users/flai.md`. They change with a command, and this story changes none. So are the tests of `mcpserver`, which already check most of what T-4844 may move there.
- Forecast 2h, against the 1h36m `flai forecast` gives from the touches and the criteria. That figure leaves out the 90 files of `serve` whose import changes, the real-git tests of five packages, and a run of the whole module's tests for the figures, about 13 minutes.
- Cost of delay 0 USD a week, not the share `flai cod` gives: put off, it saves nothing until S-1123 lands. Work its share out again when it is planned again.
