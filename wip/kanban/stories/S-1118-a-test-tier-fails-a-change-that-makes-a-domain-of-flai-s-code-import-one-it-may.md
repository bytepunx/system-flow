---
id: S-1118
type: story
nature: improvement
title: A test tier fails a change that makes a domain of flai's code import one it may not
status: backlog
parent: E-0048
owner: alex
created: 2026-12-31T12:58:53Z
updated: 2027-01-01T03:20:53Z
transitions: []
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
      seconds: 86
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 18
          output: 126
          cache_read: 772126
          cache_write: 160924
          cost: 1.1978
draft: true
forecast:
  duration: 30m
  delivery: 2027-01-02T08:43:00Z
  basis: "Its own forecast of 30m; 27th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115 and S-1116."
  by: flai
  at: 2027-01-01T03:20:53Z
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

Planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1118.

- `after` S-1117: this story reads two things S-1117 writes. One is `flai/domains.yaml`, which the test enforces. The other is the rule for test files' imports in `design/system/code-domains.md`, which T-4808 writes and criterion 3 names.
- A Go test and not `depguard` in golangci-lint: the same file then serves this check and the test selection, and `depguard` would need its rules written a second time in `flai/.golangci.yml`. The story's agent may choose otherwise with a reason.
- What the revisit added, as notes on the two tasks, whose Work and Done when stand:
  - T-4811 reads every file whatever its build constraint, and refuses an unknown key in `flai/domains.yaml`.
  - T-4812 changes three test files with the manifest, two of which list the exact tiers and fail once a new one exists. It also names the tier in four more places than its Work lists.
- Known limit: flai leaves deleted files out of a branch's changed paths, so a branch that only deletes Go files does not run the tier. The validating lane runs the test then.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the test is layout, beside `sourcesize_test.go`. `system-flow.yaml`, `project-manifest.md`, `workflow.md`, and `tooling.md` are design: they are where `source-size` is declared and described. `code-domains.md` and `domains.yaml` come from S-1117.
  - Added from what S-1106 changed for `source-size`: `select_test.go`, `newcommits_test.go`, and `suites_e2e_test.go`, which test this repository's tiers, and `devex.md`, `board.md`, and `docs/operators/index.md`, which name them.
  - Left out: `design/system/flai-cli.md` names `source-size` only where it states the 2,000-line limit. The other files `flai touches suggest` lists, such as `docs/users/flai.md`, change when a command changes, and this story changes none.
- Forecast 30m, against the 39m `flai forecast` gives from the touches and the criteria. S-1106 changed ten of the same files in 14m of agent work, most of them by a sentence or a line, and the new test with its scratch trees is about as much again.
- Delivery 2027-01-02T12:15:00Z is the playout's 12:24, moved by that difference. It counts the 22 stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
