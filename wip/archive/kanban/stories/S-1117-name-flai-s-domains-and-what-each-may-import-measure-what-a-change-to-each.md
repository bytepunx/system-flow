---
id: S-1117
type: story
nature: research
title: Name flai's domains and what each may import, measure what a change to each package costs in tests, and propose the seams for serve, cmd, and hostapi
status: done
parent: E-0048
owner: alex
created: 2026-12-31T12:58:26Z
updated: 2027-01-01T00:39:39Z
transitions:
  - to: ready
    at: 2026-12-31T13:21:50Z
    by: alex
  - to: in-progress
    at: 2026-12-31T23:31:13Z
    by: agent-S-1117
  - to: review
    at: 2027-01-01T00:08:13Z
    by: agent-S-1117
  - to: validate
    at: 2027-01-01T00:31:01Z
    by: flai
  - to: done
    at: 2027-01-01T00:39:39Z
    by: alex
tags: [cli]
topics: [testing, architecture, devex]
touches: [scripts/test-cost.sh, scripts/test-cost-test.sh, scripts/README.md, scripts/smoke.sh, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, design/adrs/README.md, design/system/README.md, design/issues/I-0625-the-short-tests-of-guard-components-and-one-command-take-over-two-minutes-much.md, design/issues/summary.md, design/adrs/0431-flai-s-code-is-divided-into-domains-inside-one-go-module-and-one-binary-imports.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 2227
  priced_by: harness
  turns:
    - day: 2026-12-31
      test_runs: 6
      hand_edits: 1
      work: 58
    - day: 2027-01-01
      test_runs: 2
      work: 17
  subagents:
    - type: explorer
      runs: 1
      calls: 14
      cost: 0.1911
      last: 2026-12-31T23:34:55Z
    - type: verifier
      runs: 3
      calls: 32
      cost: 1.3295
      last: 2027-01-01T00:07:36Z
  models:
    - model: claude-haiku-5-5
      input: 30
      output: 47391
      cache_read: 1246459
      cache_write: 160509
      cost: 0.1911
    - model: claude-opus-5-6
      input: 9298
      output: 130891
      cache_read: 19514597
      cache_write: 670521
      cost: 11.9221
    - model: claude-sonnet-5-6
      input: 70
      output: 38591
      cache_read: 2781876
      cache_write: 266086
      cost: 1.3295
  strategic:
    - kind: planner
      seconds: 310
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 54
          output: 27165
          cache_read: 2239623
          cache_write: 183444
          cost: 2.459
    - kind: orchestrator
      seconds: 357
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 68
          output: 481
          cache_read: 2495458
          cache_write: 516982
          cost: 3.8688
        - model: claude-sonnet-5-6
          input: 12
          output: 68
          cache_read: 306242
          cache_write: 119407
          cost: 0.2228
forecast:
  duration: 1h30m
  delivery: 2027-01-01T08:23:00Z
  basis: "Its own forecast of 1h30m; 3rd in the pull order with an in-progress limit of 1, behind S-1105, S-1108 and S-1113."
  by: flai
  at: 2026-12-31T19:09:00Z
finalized:
  by: alex
  at: 2026-12-31T13:21:44Z
evidence:
  - criterion: "`scripts/test-cost.sh` prints, for each Go package under `flai/`, the time of its `-short` tests, the packages that import it, directly or through others, and the test time of it and them together. It also prints the packages and the test time that the Go paths of each story landed in a window would select. It runs the same way before and after a split."
    commit: a45f18549bee29e23ea5da8ae7d62b8a402968ed
    files: [scripts/test-cost.sh, scripts/test-cost-test.sh, scripts/smoke.sh, scripts/README.md]
    test: "scripts/test-cost-test.sh passes; the script printed both tables for this repository, 90 packages and 170 stories"
    by: agent-S-1117
    at: 2027-01-01T00:08:05Z
  - criterion: "`flai/domains.yaml` puts every Go package under `flai/` in exactly one domain, and gives the domains each domain may import. The imports the code has today that this does not allow are listed there as exceptions."
    commit: a45f18549bee29e23ea5da8ae7d62b8a402968ed
    files: [flai/domains.yaml]
    test: "the diff of go list ./... against the file, in the narrative's Decisions, and a read of every Go file's imports: 90 packages in 13 domains, 8 exceptions used, none forbidden; checked again by the verifier"
    by: agent-S-1117
    at: 2027-01-01T00:08:05Z
  - criterion: "`design/system/code-domains.md` describes each domain in a few sentences: its concern, and the interface it offers the others. It links `flai/domains.yaml` for the packages and does not repeat them."
    commit: a45f18549bee29e23ea5da8ae7d62b8a402968ed
    files: [design/system/code-domains.md, design/system/README.md, design/system/flai-cli.md]
    test: the verifier's review, and the close-out's markdown tier
    by: agent-S-1117
    at: 2027-01-01T00:08:05Z
  - criterion: "The same document has a table of the epic's measures before any split, each with the command it came from. \"Packages a change to `serve` causes to be tested\" is among them."
    commit: a45f18549bee29e23ea5da8ae7d62b8a402968ed
    files: [design/system/code-domains.md]
    test: the verifier ran the table's commands 2, 5, and 6 again and got its figures
    by: agent-S-1117
    at: 2027-01-01T00:08:05Z
  - criterion: "The same document proposes the seams for `serve`, `cmd`, and `hostapi`. For each seam it names the files that move, the symbols that cross it, the test that covers the new boundary, the saving expected, and the target measure. It puts the seams in order, and says of each one the epic already plans whether it stands, changes, or should be dropped."
    commit: a45f18549bee29e23ea5da8ae7d62b8a402968ed
    files: [design/system/code-domains.md]
    test: "the verifier's second review: each seam has its files, names, boundary test, saving, and target, and each planned one a verdict"
    by: agent-S-1117
    at: 2027-01-01T00:08:05Z
  - criterion: "An ADR is accepted that decides the division: domains inside one Go module and one binary, which way imports may go, what a thin entry point is, and that a split is kept only if it moves its target measure."
    commit: a45f18549bee29e23ea5da8ae7d62b8a402968ed
    files: [design/adrs/0431-flai-s-code-is-divided-into-domains-inside-one-go-module-and-one-binary-imports.md, design/adrs/README.md]
    test: flai check --strict in the close-out, and the verifier's review of its four points
    by: agent-S-1117
    at: 2027-01-01T00:08:05Z
---
# S-1117 Name flai's domains and what each may import, measure what a change to each package costs in tests, and propose the seams for serve, cmd, and hostapi

## Goal

The operator and flai's agents know which parts flai's code has, what each part may depend on, and what a change to each part costs in tests today. Each split that follows starts from a named seam, with the saving expected from it and the figure that will show whether it came.

## Acceptance criteria

- [x] `scripts/test-cost.sh` prints, for each Go package under `flai/`, the time of its `-short` tests, the packages that import it, directly or through others, and the test time of it and them together. It also prints the packages and the test time that the Go paths of each story landed in a window would select. It runs the same way before and after a split.
- [x] `flai/domains.yaml` puts every Go package under `flai/` in exactly one domain, and gives the domains each domain may import. The imports the code has today that this does not allow are listed there as exceptions.
- [x] `design/system/code-domains.md` describes each domain in a few sentences: its concern, and the interface it offers the others. It links `flai/domains.yaml` for the packages and does not repeat them.
- [x] The same document has a table of the epic's measures before any split, each with the command it came from. "Packages a change to `serve` causes to be tested" is among them.
- [x] The same document proposes the seams for `serve`, `cmd`, and `hostapi`. For each seam it names the files that move, the symbols that cross it, the test that covers the new boundary, the saving expected, and the target measure. It puts the seams in order, and says of each one the epic already plans whether it stands, changes, or should be dropped.
- [x] An ADR is accepted that decides the division: domains inside one Go module and one binary, which way imports may go, what a thin entry point is, and that a split is kept only if it moves its target measure.

## Tasks
- T-4807 scripts/test-cost.sh prints each package's test time, its importers, and what each landed story's paths would select
- T-4808 flai/domains.yaml puts each package in a domain with what it may import, and code-domains.md describes the domains
- T-4809 The figures before any split and the proposed seams for serve, cmd, and hostapi go into code-domains.md
- T-4810 An ADR decides how flai's code is divided and when a split is kept

## Notes

- Out of scope, from the epic: separate services, binaries, or Go modules, and any division of flaiover.
- This story moves no Go code.

### Planning

Planned on 2026-12-31 by planner-E-0048, and revisited twice the same day by planner-S-1117. TH-1804 summarises the plan.

- What planner-E-0048 measured, from the imports, `git log`, and `.flai-cache/verify`, for this story to check:
  - `serve` holds 40,900 lines of source and 65,600 of tests, `cmd` 43,600 and 72,900, `hostapi` 15,800 and 20,500, and `mcpserver` 6,700 and 17,500.
  - `cmd` imports 71 of flai's packages and `serve` 52. A change to `workitem` reaches 47 of the 89 packages through imports.
  - Of 169 stories that changed Go code in December, 121 changed `cmd`, 89 `serve`, 62 `hostapi`, and 31 `mcpserver`.
  - The close-out's `go-test` tier took 14 s for S-1092, which changed `actions` and `hostapi`, 155 s for S-1106, which changed `cmd` and `verify`, and 129 to 235 s for S-1097, which changed `manifest` and `serve`. So a split of `hostapi` can save little test time.
- What the revisits added, as notes on the tasks, whose Work and Done when stand:
  - T-4808 also writes the rule for the imports of test files, which criterion 3 of S-1118 enforces and no task wrote. It also places the packages the Internal structure list leaves out, and adds the new document to the design index.
  - T-4808 settles whether `flai/internal/pilot` is an entry point, since a test of `harness` imports it.
  - T-4807 also names a package that a landed story changed and that no longer exists, so that a replay after a split does not count it as a saving. It runs the tests with `-count=1`, so that no time comes from Go's cache.
- Touches, all files:
  - Declared by planner-E-0048 and kept: `flai/domains.yaml` and `design/system/code-domains.md` are new files the criteria name. The scripts are layout, `scripts/smoke.sh` because it runs the script tests. `design/system/flai-cli.md` is design: its Internal structure section links the new document. `design/adrs/README.md` is the index the ADR adds a row to. The ADR's own file takes its number when the story runs, so no touch names it.
  - Added: `design/system/README.md` is design. It lists the documents of its folder, and the stories that added the last three each changed it.
  - Left out: the files `flai touches suggest` lists, such as `docs/users/flai.md`. They change with `flai-cli.md` when a command changes, and this story changes none.
- No `after`: the story reads no output of an open story.
- Forecast 1h30m, against the 44m `flai forecast` gives from the touches and the criteria. It tests the whole module at least twice, at 13 minutes a run on one core, and settles the seams and an ADR.
- Delivery 2027-01-02T07:15:00Z is the playout's 06:29, moved by that difference. It counts the 22 stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
- 2027-01-01T00:31:01Z: moved to validate: approved by alex at 2027-01-01T00:25:09Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
