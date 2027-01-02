---
id: S-1118
type: story
nature: improvement
title: A test tier fails a change that makes a domain of flai's code import one it may not
status: ready
parent: E-0048
owner: alex
created: 2026-12-31T12:58:53Z
updated: 2027-01-02T10:30:02Z
transitions:
  - to: ready
    at: 2027-01-02T09:42:28Z
    by: orchestrator
tags: [cli]
topics: [testing, architecture, devex]
touches: [flai/internal/check/domains_test.go, flai/domains.yaml, system-flow.yaml, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go, design/system/code-domains.md, design/system/project-manifest.md, design/system/workflow.md, design/system/devex.md, design/conventions/tooling.md, design/workflows/board.md, docs/operators/index.md]
after: [S-1117]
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
      seconds: 194
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 26
          output: 19325
          cache_read: 2798884
          cache_write: 282688
          cost: 3.2079
    - kind: orchestrator
      seconds: 126
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 204
          cache_read: 1420627
          cache_write: 345811
          cost: 2.2601
cost_of_delay:
  value: 13.13
  by: system-flow
  at: 2027-01-02T09:33:00Z
forecast:
  duration: 30m
  delivery: 2027-01-02T14:05:00Z
  basis: "Its own forecast of 30m; 5th in the pull order with an in-progress limit of 2, behind S-1116, S-1240, S-1114, S-1115, S-0997 and S-1148."
  by: flai
  at: 2027-01-02T10:30:02Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:35:02Z
---
# S-1118 A test tier fails a change that makes a domain of flai's code import one it may not

## Goal

A change cannot erode the division of flai's code without its author seeing it. An import from one domain into another that `flai/domains.yaml` does not allow fails in `flai test` and in the close-out, before review, in words that name the file, the two domains, and what to do.

## Acceptance criteria

- [ ] A Go test reads `flai/domains.yaml` and the imports of every Go file under `flai/`, and fails on an import between domains that the file neither allows nor lists as an exception. It names the file, the package imported, and both domains.
- [ ] The test fails on a package in no domain or in two, on a package or a domain the file names that does not exist, and on an exception that no import uses any more, so the list of exceptions can only shrink.
- [ ] The imports of test files are judged by the rule `code-domains.md` states for them.
- [ ] A static tier in `system-flow.yaml` runs the test for any changed Go file under `flai/` and for `flai/domains.yaml`, in `flai test` and in a close-out, whatever package changed. Its time is in the story's narrative and is under 30 seconds with a warm build cache.
- [ ] `code-domains.md` says how to add a package, and how to add or remove an exception. The documents that list this repository's tiers list the new one.

## Tasks
- T-4811 A Go test judges every import under flai/ against flai/domains.yaml
- T-4812 A static tier runs the domain check for any changed Go file, and the documents that list the tiers name it

## Notes

- The model is the `source-size` tier and `TestNoSourceFileIsOver2000Lines` (I-0598): one test of `./internal/check`, run by name, that reads files only.

### Planning

Planned on 2026-12-31 by planner-E-0048, revisited the same day by planner-S-1118, and again on 2027-01-02 by planner-E-0048, now that S-1117 is accepted. TH-1803 says this story is finalized next.

- `after` S-1117, which is done: this story reads two things it wrote. One is `flai/domains.yaml`, which the test enforces. The other is the rule for imports in `design/system/code-domains.md`, test files among them, which criterion 3 names.
- A Go test and not `depguard` in golangci-lint: `depguard` would need its rules written a second time in `flai/.golangci.yml`. The story's agent may choose otherwise with a reason.
- What the revisits added, as notes on the two tasks, whose Work and Done when stand:
  - T-4811 reads every file whatever its build constraint, and refuses an unknown key. It also holds the order of the domains, and the exceptions that excuse test files alone, as S-1117 wrote them.
  - T-4812 changes three test files with the manifest, two of which list the exact tiers and fail once a new one exists. It also names the tier in four more places than its Work lists.
- Known limit: flai leaves deleted files out of a branch's changed paths, so a branch that only deletes Go files does not run the tier. The validating lane runs the test then.
- Touches, all files:
  - Declared and kept: the test is layout, beside `sourcesize_test.go`. `system-flow.yaml`, `project-manifest.md`, `workflow.md`, and `tooling.md` are design: they are where `source-size` is declared and described. `code-domains.md` and `domains.yaml` come from S-1117.
  - From what S-1106 changed for `source-size`: `select_test.go`, `newcommits_test.go`, and `suites_e2e_test.go`, which test this repository's tiers, and `devex.md`, `board.md`, and `docs/operators/index.md`, which name them.
  - Left out: `design/system/flai-cli.md` names `source-size` only where it states the 2,000-line limit. The other files `flai touches suggest` lists change when a command changes, and this story changes none.
- Forecast 30m, against the 39m `flai forecast` gives from the touches and the criteria. S-1106 changed ten of the same files in 14m of agent work, most of them by a sentence or a line, and the new test with its scratch trees is about as much again.
- Cost of delay 13.13 USD a week, its share by forecast of E-0048's 900. S-1240's Notes say how the 900 are shared. `flai cod` gives about 14, since it counts the three dropped stories too.
