---
id: S-1119
type: story
nature: improvement
title: flai serve's forge pass is a package of its own, over a base package that holds what every pass of serve shares
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T12:59:37Z
updated: 2027-01-02T12:36:52Z
transitions: []
tags: [cli]
topics: [testing, architecture, forge]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/internal/serve/forgestatus.go, flai/internal/serve/forgestatus_test.go, flai/internal/serve/serve.go, flai/internal/serve/restart.go, flai/internal/serve/flow.go, flai/internal/serve/commit.go, flai/internal/serve/kinds.go, flai/cmd/forge.go, flai/cmd/accept_remote.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/projects.go, flai/internal/serve/projects_test.go, flai/internal/serve/serve_test.go, flai/internal/serve/flow_test.go, flai/internal/serve/kinds_test.go, flai/internal/serve/kluster.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/candidates.go, flai/internal/serve/agents_restart.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/outdated_test.go, flai/internal/serve/agents_test.go, flai/internal/hostapi/reads.go, flai/cmd/accept_remote_test.go, flai/cmd/root.go, flai/cmd/serve.go, design/system/flaiover-dashboard.md, flai/internal/serve/base/base.go, flai/internal/serve/base/base_test.go, flai/internal/serve/forgepass/forge.go, flai/internal/serve/forgepass/forge_test.go, flai/internal/serve/forgepass/forgemerge.go, flai/internal/serve/forgepass/forgemerge_test.go, flai/internal/serve/forgepass/forgestatus.go, flai/internal/serve/forgepass/forgestatus_test.go, flai/internal/serve/servetest/servetest.go, flai/internal/serve/quoted_output_test.go, system-flow.yaml, flai/internal/verify/select_test.go]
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
      seconds: 679
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 76
          output: 66988
          cache_read: 9295197
          cache_write: 566143
          cost: 7.7282
    - kind: orchestrator
      seconds: 326
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 71
          output: 468
          cache_read: 3078722
          cache_write: 588753
          cost: 4.6926
    - kind: delegate
      seconds: 24
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 7
          output: 34
          cache_read: 328372
          cache_write: 76757
          cost: 0.498
cost_of_delay:
  value: 52.5
  by: system-flow
  at: 2027-01-02T09:33:01Z
forecast:
  duration: 2h
  delivery: 2027-01-03T08:44:00Z
  basis: "Its own forecast of 2h; 21st in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006 and S-1007."
  by: flai
  at: 2027-01-02T12:36:52Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:42:14Z
---
# S-1119 flai serve's forge pass is a package of its own, over a base package that holds what every pass of serve shares

## Goal

A story that changes how flai serve pushes, reads, or merges pull requests compiles and tests the forge pass and not all of `serve`. The base package this split makes holds what every other pass of `serve` shares, so the later splits have something to stand on. This is the smallest seam in `serve`, so it is where the way of splitting is proved.

## Acceptance criteria

- [ ] A base package below `serve` holds what its passes share: the state folder, the registry's entry, the refusal, how a repository, git, and docker are opened, and the small helpers for words and threads. It imports neither `serve` nor any pass.
- [ ] The forge pass, its merge requests, and the pull request's kept status are a package of their own that imports the base and not `serve`. `serve` holds only the call that starts the pass.
- [ ] Behaviour is unchanged. Every test function of the moved files still exists and passes, in the package of the code it tests. The narrative holds the count before and after. No flag, message, journal line, or file under `.flai-cache` changes.
- [ ] A test in `serve` covers the new boundary: that serve starts the forge pass with the options it needs, and that a refusal from the pass reaches the journal as before.
- [ ] `flai/domains.yaml` holds both packages, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the packages and test time a change to the forge pass selects, before and after, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4813 The base package holds what serve's passes share
- T-4814 The forge pass, its merge requests, and the kept pull request status move to a package that serve starts
- T-4815 The rule for test files of a split domain, and the figures of the forge split, go into the design

## Notes

- Move, do not rewrite. A fix or a renamed message is another story's.
- The split touches files many stories change. Keep it to one session and land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048, revisited the same day by planner-S-1119, whose plan the orchestrator approved on TH-1806, and again on 2027-01-02 by planner-E-0048, after S-1117. Revisited last on 2027-01-02 by planner-S-1119, which read the code again at the commit of flai 1.144.3.

- `after` S-1118: this story adds its packages to `flai/domains.yaml`, and the check S-1118 writes must pass with them.
- **What S-1117 found:** alone this split saves about 1 s a story. It stands because the launcher and the acceptance need what it moves. So its target is what a change to the forge pass runs: under 5 s, against 121 s.
- **Where it goes,** as `code-domains.md` names it: `flai/internal/serve/base`, `flai/internal/serve/forgepass`, and `flai/internal/serve/servetest` for the shared test helpers, all in the domain `serve`.
- What crosses, by S-1117's count from the source with its types: the pass uses seven names of the rest, and the rest uses 15 of its names. Helpers for words, such as `short` and `codeSpan`, belong in the base. So does the forge's open send-back, which the launcher reads.
- `Dir` has 63 methods in 17 files outside `serve.go`. As TH-1806 approved, `serve` keeps them on a `Dir` of its own, over the base's, and each later split converts its own.
- A guard to carry along: `operator_text_test.go` reads `flai/internal/serve` by folder, so T-4814 adds the new packages to it.
- Touches, all files:
  - Declared and kept: the forge files and those that define the shared types are layout. `flai/cmd/forge.go` and `flai/cmd/accept_remote.go` use the forge's types. `commit.go` starts an agent and holds no shared helper, so it may stay as it is.
  - Callers, from `flai touches suggest --refs` on the names that move: `flai/cmd/root.go`, `flai/cmd/serve.go`, `accept_remote_test.go`, `agents_restart.go`, and `flai/internal/hostapi/reads.go`, whose comments name two of them.
  - Layout: `base.go` and `base_test.go` of `serve` are new files, for what it keeps over the base. `projects.go`, `kluster.go`, `orchestrate_hold.go`, and `candidates.go` define code that moves, and six test files hold tests or helpers that move.
  - Added on 2027-01-02: the files of the three new packages, now that S-1117 has named them, and `quoted_output_test.go`, which came after the plan and holds one test of the pass.
  - Added later that day, as the orchestrator asked on TH-1803: `system-flow.yaml` and `flai/internal/verify/select_test.go`, for T-4814. The paths of the `operator-text` tier there do not reach a folder below `serve`, so the guard on operator text would be skipped for the moved files.
  - Design: `flaiover-dashboard.md`, nine rows of which name the moved files, and whose section on the operator text guard lists the folders it reads.
  - Left out: the guides and the command reference, which head the list of `flai touches suggest`. They change when a command changes, and this story changes none. So too the three documents that say the `operator-text` tier runs for a Go file in `flai/internal/serve`, since that stays true of a folder below it.
- Forecast 2h, against the 1h53m `flai forecast` gives from the touches and the criteria. The tier's one path and its test cases do not change it. S-0631 split five files inside their packages in 43m. This story also exports names, moves test helpers, adds a boundary test, and measures the whole module's tests, at 10 to 20 minutes a run.
- Cost of delay 52.50 USD a week, its share by forecast of E-0048's 900. S-1240's Notes say how the 900 are shared. `flai cod` gives 48.65, since it shares by forecast alone among 14 open stories, which include S-1120 and the splits that were dropped.
