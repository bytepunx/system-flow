---
id: S-1123
type: story
nature: improvement
title: The close-out's Go tests cover the packages a story changes and those that import them, real-git tests included, within a time limit
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:34Z
updated: 2027-01-02T09:43:14Z
transitions: []
tags: [cli]
topics: [testing, workflow, devex]
touches: [scripts/smoke.sh, scripts/README.md, system-flow.yaml, design/adrs/README.md, design/system/code-domains.md, design/system/project-manifest.md, design/system/workflow.md, design/conventions/tooling.md, scripts/test-cost.sh, scripts/test-cost-test.sh, scripts/test-times.tsv, scripts/close-out.sh, scripts/integration.sh, scripts/test.sh, scripts/flai-test.sh, flai/internal/verify/run.go, flai/internal/verify/run_test.go, flai/internal/verify/verify.go, flai/internal/verify/text.go, flai/internal/verify/text_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/reuse.go, flai/internal/verify/select_test.go, flai/internal/verifyrecord/record.go, flai/internal/verifyrecord/record_test.go, flai/internal/mcpserver/test.go, flai/internal/mcpserver/test_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/suites_e2e_test.go, design/conventions/code-quality.md, design/workflows/board.md, design/system/devex.md, design/system/flai-cli.md, design/tech/go.md, docs/contributors/index.md, docs/operators/index.md, docs/users/flai.md, scripts/go-test-importers.sh, scripts/go-test-importers-test.sh]
after: [S-1128, S-1241]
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
      seconds: 146
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 28
          output: 17540
          cache_read: 1310355
          cache_write: 113838
          cost: 1.5237
    - kind: orchestrator
      seconds: 206
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 55
          output: 386
          cache_read: 2306040
          cache_write: 435971
          cost: 3.5182
draft: true
cost_of_delay:
  value: 65.63
  by: system-flow
  at: 2027-01-02T09:34:02Z
forecast:
  duration: 2h30m
  delivery: 2027-01-03T14:39:00Z
  basis: "Its own forecast of 2h30m; 23rd in the pull order with an in-progress limit of 2, behind S-1145, S-1235, S-1240, S-1114, S-0997, S-1118, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1115, S-1116, S-1119, S-1120, S-1121 and S-1122."
  by: flai
  at: 2027-01-02T09:43:14Z
---
# S-1123 The close-out's Go tests cover the packages a story changes and those that import them, real-git tests included, within a time limit

## Goal

A test that a story breaks in a package that imports the one it changed, or a test that needs real git, fails in the story's close-out and not in the validating lane after review. The close-out does not get slower for it.

## Acceptance criteria

- [ ] The close-out's `go-test` tier runs the tests of the packages the story changes and of the packages that import them, directly or through others, on two cores.
- [ ] Tests that need real git run too where the measured time of the whole selection is within the limit an ADR sets. Over the limit, the tier first leaves out the real-git tests, then the importers with the longest times, and never a package the story changed.
- [ ] The tier prints what it ran and what it left out, with the reason, so a story's agent knows what only the lane will run.
- [ ] The times it judges by are kept in the repository, written by `scripts/test-cost.sh`. A package with no kept time is run.
- [ ] An ADR that refines ADR-0411 is accepted. It gives the limit, what it changes of the close-out the operator chose on 2026-12-30, and the figures it rests on.
- [ ] `code-domains.md` holds a replay over the stories landed in the last four weeks: for each, the packages selected and their time under the old rule and the new. It says how many of the suite failures the lane sent back in that time the new rule would have caught.
- [ ] The documents that describe a close-out's Go tests say what it does now.

## Tasks
- T-4825 scripts/go-test-importers.sh picks the packages and the kinds of test to run from the imports, the kept times, and a limit
- T-4826 A replay over four weeks of landed stories gives the limit, and an ADR refining ADR-0411 settles it with the operator
- T-4827 The go-test tier runs the script, and the documents say what a close-out's Go tests are now
- T-4848 scripts/test-cost.sh times each package with and without the tests that need real git, and keeps the times in the repository
- T-4849 flai test and flai verify show what a passing tier notes about its own run
- T-4850 The conventions, guides, and script comments that describe a close-out's Go tests say what it runs now

## Notes

- This takes back part of what the operator gave up in ADR-0411, the tests of the importers, where the set is small enough. The epic asks for a selection by domain. TH-1826 decided on one by imports.
- `flai test <paths>` between tasks runs the same tier, so it gains the same tests.

### Planning

Planned on 2026-12-31 by planner-E-0048, revisited twice the same day by planner-S-1123, whose tasks the orchestrator approved on TH-1812, and planned again on 2027-01-02 by planner-E-0048, as TH-1826 decided.

- **What changed:** the selection follows what imports a package, and no longer the domains. The title, the goal, and criteria 1 and 2 say so, and T-4825 is written again. By domain, a story would run the tests of packages its change cannot reach, and still miss some it can break.
- **Why it waits:** with the packages of today only 6 of 170 stories could run their importers' tests within four minutes. Every selection ends in `cmd` and `mcpserver`.
- `after` S-1241 and S-1128, in place of S-1119: this story reads the packages they leave and the times they write in `code-domains.md`, the last two splits of `cmd` and of `serve`. The replay that settles the limit runs on that code. Through them it has S-1118, S-1119, S-1121, S-1122, and S-1240.
- **Keep it a draft until those two are accepted.** Their figures say whether enough stories fit the limit for it to be worth building. What bears on that so far:
  - The lane has sent stories back eight times for a failed suite, never for the kind of test this story is for. That is weak evidence, since the close-out ran those tests itself until 2026-12-30.
  - ADR-0411 counts 7 failures of the integration tier in 130 close-outs before that. T-4826 finds how many of them the new rule would have caught.
- The planner proposes a limit of 4 minutes for the tier, about its median of 2026-12-31, so that a close-out does not get slower. TH-1803 left it to the thread T-4826 opens.
- The planner proposes a script as the tier's command, in place of a new placeholder or key in flai, so that an older flai still reads the manifest. The close-out runs the tree's flai through `flai.command`, so the change takes effect in the story's own close-out.
- Layers: T-4848 and T-4849; T-4825; T-4826; T-4827 and T-4850.
- Touches, all files:
  - Declared and kept: the script and its test are layout, beside `integration.sh`. They are named `go-test-importers` now. The manifest and the documents are design: they declare and describe `go-test`. The ADR's own file takes its number when the story runs.
  - Layout, for T-4848: `test-cost.sh` and its test, and `test-times.tsv`, a new file outside `flai/`.
  - Layout, for T-4849: the files of `flai/internal/verify` that run a tier and print its result, `flai/internal/verifyrecord/record.go`, `flai/internal/mcpserver/test.go`, `flai/cmd/verify.go`, and their tests.
  - Callers, for T-4827: `select_test.go` and `suites_e2e_test.go` read the tier's command from the manifest.
  - Design, for T-4849 and T-4850: the documents and script comments that a search for the close-out's short Go tests finds.
  - From co-change: `docs/users/flai.md`, `flai-cli.md`, `docs/operators/index.md`, and `devex.md` are also in what `flai touches suggest` lists. Its other files are left out: this story adds no setting and changes no flag.
- Forecast 2h30m, against the 1h43m `flai forecast` gives from the touches and the criteria. That does not count two test runs of the whole module, which took 13 and 19 minutes on one core, nor the replay. S-1078, the nearest story in kind, took 3h.
- Cost of delay 65.63 USD a week, its share by forecast of E-0048's 900. S-1240's Notes say how the 900 are shared. What it saves is failures found before review, which S-1117 did not measure.
