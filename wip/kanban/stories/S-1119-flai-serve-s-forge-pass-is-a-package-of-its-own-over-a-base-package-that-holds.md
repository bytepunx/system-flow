---
id: S-1119
type: story
nature: improvement
title: flai serve's forge pass is a package of its own, over a base package that holds what every pass of serve shares
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T12:59:37Z
updated: 2027-01-01T03:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, forge]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/internal/serve/forgestatus.go, flai/internal/serve/forgestatus_test.go, flai/internal/serve/serve.go, flai/internal/serve/restart.go, flai/internal/serve/flow.go, flai/internal/serve/commit.go, flai/internal/serve/kinds.go, flai/cmd/forge.go, flai/cmd/accept_remote.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/projects.go, flai/internal/serve/projects_test.go, flai/internal/serve/serve_test.go, flai/internal/serve/flow_test.go, flai/internal/serve/kinds_test.go, flai/internal/serve/kluster.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/candidates.go, flai/internal/serve/agents_restart.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/outdated_test.go, flai/internal/serve/agents_test.go, flai/internal/hostapi/reads.go, flai/cmd/accept_remote_test.go, flai/cmd/root.go, flai/cmd/serve.go, design/system/flaiover-dashboard.md]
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
      seconds: 523
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 50
          output: 51107
          cache_read: 7712021
          cache_write: 390100
          cost: 5.6855
    - kind: orchestrator
      seconds: 207
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 46
          output: 286
          cache_read: 1823509
          cache_write: 372819
          cost: 2.8206
draft: true
forecast:
  duration: 2h
  delivery: 2027-01-02T12:31:00Z
  basis: "Its own forecast of 2h; 28th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116 and S-1118."
  by: flai
  at: 2027-01-01T03:20:53Z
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

Planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1119. TH-1806 summarises the plan, which the orchestrator approved there.

- `after` S-1118: this story adds its two packages to `flai/domains.yaml`, in the form S-1118's check reads, and keeps that check passing. S-1118 waits for S-1117, so S-1117's `code-domains.md`, its targets, and `scripts/test-cost.sh` are on main by then too.
- Why the forge pass first: it is the smallest part, 1,950 lines with 34 tests, and the fewest names cross its edge. S-1117's seams replace this reading where they differ.
- What crosses, counted again by a scan of the names each file uses:
  - The forge files use seven names of the rest of `serve`: `Entry`, `Options`, `openRepo`, `gitOf`, `withActions`, `carriedActions`, and `exists`. They use nothing of `Dir`.
  - The rest of `serve` uses helpers the forge files define, such as `mainCheckout`, `short`, `codeSpan`, `link`, `count`, and `forgeAuthor`. They belong in the base.
  - The launcher reads the forge's open send-back, in `agents_restart.go`. T-4814's Notes put that reading in the base.
- `Dir` has 63 methods in 17 files outside `serve.go`, not the 31 this plan first counted. As TH-1806 approved, `serve` keeps them on a `Dir` of its own, over the base's, and each later split converts its own. 31 of them are in files S-1122 moves.
- A guard to carry along: `operator_text_test.go` reads `flai/internal/serve` by folder, so T-4814 adds both new packages to it.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the forge files and those that define the shared types are layout. `flai/cmd/forge.go` and `flai/cmd/accept_remote.go` use the forge's types. `commit.go` starts an agent and holds no shared helper, so it may stay as it is.
  - Added as callers, from `flai touches suggest --refs` on the names that move: `flai/cmd/root.go`, `flai/cmd/serve.go`, `accept_remote_test.go`, `agents_restart.go`, and `flai/internal/hostapi/reads.go`, whose comments name two of them.
  - Added as layout: `base.go` and `base_test.go` are new files of `serve`, for what it keeps over the base and over the shared test helpers. `projects.go`, `kluster.go`, `orchestrate_hold.go`, and `candidates.go` define code that moves. `projects_test.go`, `serve_test.go`, `flow_test.go`, `kinds_test.go`, `outdated_test.go`, and `agents_test.go` hold tests or test helpers that move.
  - Added as design: `flaiover-dashboard.md`, nine rows of which name the moved files.
  - Left out: the new packages' folders, which S-1117 names, and the documents `flai touches suggest` lists, such as `docs/users/flai.md`. They change with a command, and this story changes none.
- Forecast 2h, against the 1h27m `flai forecast` gives from the touches and the criteria. S-0631 split five files inside their packages in 43m of agent work. This story also exports names, moves test helpers, adds a boundary test, and measures the whole module's tests, at about 13 minutes a run.
- Delivery is flai's own replan, which plays the 2h into the pull order at an in-progress limit of 1. It counts no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
