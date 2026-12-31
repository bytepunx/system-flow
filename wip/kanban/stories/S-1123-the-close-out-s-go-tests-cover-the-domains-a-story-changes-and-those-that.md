---
id: S-1123
type: story
nature: improvement
title: The close-out's Go tests cover the domains a story changes and those that depend on them, real-git tests included, within a time limit
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:34Z
updated: 2026-12-31T13:27:00Z
transitions: []
tags: [cli]
topics: [testing, workflow, devex]
touches: [scripts/go-test-domains.sh, scripts/go-test-domains-test.sh, scripts/smoke.sh, scripts/README.md, flai/domains.yaml, system-flow.yaml, flai/internal/check/domains_test.go, design/adrs/README.md, design/system/code-domains.md, design/system/project-manifest.md, design/system/workflow.md, design/conventions/tooling.md]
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
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 43594
          cache_write: 10148
          cost: 0.0689
draft: true
forecast:
  duration: 1h30m
  delivery: 2027-01-02T19:17:00Z
  basis: "Its own forecast of 1h30m; 28th in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-1117, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121 and S-1122."
  by: flai
  at: 2026-12-31T13:27:00Z
---
# S-1123 The close-out's Go tests cover the domains a story changes and those that depend on them, real-git tests included, within a time limit

## Goal

A test that a story breaks in a domain that depends on the one it changed, or a test that needs real git, fails in the story's close-out and not in the validating lane after review. The close-out does not get slower for it.

## Acceptance criteria

- [ ] The close-out's `go-test` tier runs the tests of the domains the story changes and of the domains that depend on them, as `flai/domains.yaml` gives them, on two cores.
- [ ] Tests that need real git run too where the measured time of the whole selection is within the limit an ADR sets. Over the limit, the tier first leaves out the real-git tests, then the dependents with the longest times, and never a package the story changed.
- [ ] The tier prints what it ran and what it left out, with the reason, so a story's agent knows what only the lane will run.
- [ ] The times it judges by are kept in the repository, written by `scripts/test-cost.sh`. A package with no kept time is run.
- [ ] An ADR that refines ADR-0411 is accepted. It gives the limit, what it changes of the close-out the operator chose on 2026-12-30, and the figures it rests on.
- [ ] `code-domains.md` holds a replay over the stories landed in the last four weeks: for each, the packages selected and their time under the old rule and the new. It says how many of the suite failures the lane sent back in that time the new rule would have caught.
- [ ] The documents that describe a close-out's Go tests say what it does now.

## Tasks
- T-4825 scripts/go-test-domains.sh picks the packages and the kinds of test to run from the domains, the kept times, and a limit
- T-4826 A replay over four weeks of landed stories gives the limit, and an ADR refining ADR-0411 settles it with the operator
- T-4827 The go-test tier runs the script, and the documents say what a close-out's Go tests are now

## Notes

- The epic asks for this selection. It takes back part of what the operator gave up in ADR-0411, the importers' tests, where the set is small enough.
- `flai test <paths>` between tasks runs the same tier, so it gains the same tests.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1119: this story reads the forge and base packages S-1119 writes into `flai/domains.yaml`, the first domains cut from `serve`, to show on real code that a change to one runs little else. Through S-1119 it also has S-1118's check of the file.
- The planner proposes a limit of 4 minutes for the tier, about its median today, so that a close-out does not get slower. The ADR's thread puts it to the operator.
- The planner proposes a script as the tier's command, in place of a new placeholder or key in flai. The domains file is this repository's own, and an older flai still reads the manifest. The close-out runs the tree's flai through `flai.command`, so the change takes effect in the story's own close-out.
- `cmd` and `mcpserver` depend on every domain. Until their tests are short, the limit leaves them out of most selections, and each split of `cmd` lets more in.
- Touches: the script and its test are layout, beside `integration.sh`. The manifest and the documents are design: they declare and describe `go-test`. The ADR's own file takes its number when the story runs.
- Forecast 1h30m, against the 41m `flai forecast` gives from the touches and the criteria. It replays four weeks of stories and puts a limit to the operator, which the median of code stories does not count.
- Delivery 2027-01-03T01:02:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
