---
id: S-1123
type: story
nature: improvement
title: The close-out's Go tests cover the domains a story changes and those that depend on them, real-git tests included, within a time limit
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:34Z
updated: 2027-01-01T03:20:53Z
transitions: []
tags: [cli]
topics: [testing, workflow, devex]
touches: [scripts/go-test-domains.sh, scripts/go-test-domains-test.sh, scripts/smoke.sh, scripts/README.md, system-flow.yaml, design/adrs/README.md, design/system/code-domains.md, design/system/project-manifest.md, design/system/workflow.md, design/conventions/tooling.md, scripts/test-cost.sh, scripts/test-cost-test.sh, scripts/test-times.tsv, scripts/close-out.sh, scripts/integration.sh, scripts/test.sh, scripts/flai-test.sh, flai/internal/verify/run.go, flai/internal/verify/run_test.go, flai/internal/verify/verify.go, flai/internal/verify/text.go, flai/internal/verify/text_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/reuse.go, flai/internal/verify/select_test.go, flai/internal/verifyrecord/record.go, flai/internal/verifyrecord/record_test.go, flai/internal/mcpserver/test.go, flai/internal/mcpserver/test_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/suites_e2e_test.go, design/conventions/code-quality.md, design/workflows/board.md, design/system/devex.md, design/system/flai-cli.md, design/tech/go.md, docs/contributors/index.md, docs/operators/index.md, docs/users/flai.md]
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
      seconds: 197
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 53
          output: 377
          cache_read: 2167456
          cache_write: 409061
          cost: 3.3073
draft: true
forecast:
  duration: 2h30m
  delivery: 2027-01-02T19:57:00Z
  basis: "Its own forecast of 2h30m; 32nd in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121 and S-1122."
  by: flai
  at: 2027-01-01T03:20:53Z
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
- T-4848 scripts/test-cost.sh times each package with and without the tests that need real git, and keeps the times in the repository
- T-4849 flai test and flai verify show what a passing tier notes about its own run
- T-4850 The conventions, guides, and script comments that describe a close-out's Go tests say what it runs now

## Notes

- The epic asks for this selection. It takes back part of what the operator gave up in ADR-0411, the importers' tests, where the set is small enough.
- `flai test <paths>` between tasks runs the same tier, so it gains the same tests.

### Planning

Planned on 2026-12-31 by planner-E-0048, and revisited twice the same day by planner-S-1123. TH-1812 summarises the plan, whose tasks the orchestrator approved there.

- **Whether to build it is still open, and the operator's to decide.** The story stays a draft until S-1117 is accepted. Then plan it again with S-1117's figures, and ask on a thread whether to build it, move it after more of the splits, or drop it. What bears on that today:
  - In 10 of the last 23 close-outs the changed packages alone took more than 4 minutes, so there the rule would add nothing.
  - The lane has sent stories back eight times for a failed suite, never for the kind of test this story is for. That is weak evidence, since the close-out ran those tests itself until 2026-12-30.
  - ADR-0411 counts 7 failures of the integration tier in 130 close-outs before that. T-4826 finds how many of them the new rule would have caught.
- `after` S-1119: this story reads the forge and base packages S-1119 writes into `flai/domains.yaml`, the first domains cut from `serve`, to show on real code that a change to one runs little else. Through S-1119 it also has S-1118's check of the file, and S-1117's `scripts/test-cost.sh` and `code-domains.md`.
- The planner proposes a limit of 4 minutes for the tier, about its median today, so that a close-out does not get slower. The ADR's thread puts it to the operator.
- The planner proposes a script as the tier's command, in place of a new placeholder or key in flai. The domains file is this repository's own, and an older flai still reads the manifest. The close-out runs the tree's flai through `flai.command`, so the change takes effect in the story's own close-out.
- `cmd` and `mcpserver` depend on every domain. Until their tests are short, the limit leaves them out of most selections, and each split of `cmd` lets more in.
- What the first revisit added:
  - T-4848, since S-1117's script times the `-short` tests alone, and no task gave the script the times criterion 4 asks for.
  - T-4849, since flai drops what a passing tier prints, and criterion 3 wants a story's agent to know it.
  - T-4850, for the documents criterion 7 covers and T-4827 does not name.
  - Two passages of T-4825's Work, corrected as approved on TH-1812, and notes on T-4825, T-4826, and T-4827.
- What the second revisit added:
  - T-4849 also changes `flai/internal/verifyrecord`. A tier reused after a run that stopped before it is built from the record's entry, which would lose the notes.
  - T-4850 also waits for T-4849. It says where to read what a run left out, which T-4849 settles, and both change `docs/users/flai.md` and `flai-cli.md`. The layers stay four.
  - T-4850 also corrects a comment of `scripts/flai-test.sh`, which describes `go-test` as a run on the changed packages.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the script and its test are layout, beside `integration.sh`. The manifest and the documents are design: they declare and describe `go-test`. The ADR's own file takes its number when the story runs.
  - Dropped, as approved on TH-1812: `flai/domains.yaml` and `domains_test.go`. The kept times go in a file of their own, so neither changes.
  - Added as layout, for T-4848: `test-cost.sh` and its test, which S-1117 makes, and `test-times.tsv`, a new file outside `flai/`.
  - Added as layout, for T-4849: the files of `flai/internal/verify` that run a tier and print its result, `flai/internal/verifyrecord/record.go`, `flai/internal/mcpserver/test.go`, `flai/cmd/verify.go`, and their tests.
  - Added as callers, for T-4827: `select_test.go` and `suites_e2e_test.go` read the tier's command from the manifest.
  - Added as design, for T-4849 and T-4850: the documents and script comments that a search for the close-out's short Go tests finds.
  - From co-change: `docs/users/flai.md`, `flai-cli.md`, `docs/operators/index.md`, and `devex.md` are also in what `flai touches suggest` lists. Its other files are left out, such as `docs/operators/settings.md`: this story adds no setting and changes no flag.
- Forecast 2h30m, against the 1h43m `flai forecast` gives from the touches and the criteria. That does not count two test runs of the whole module, which took 13 and 19 minutes on one core, nor the replay. S-1078, the nearest story in kind, took 3h, and S-1085 took 1h29m with 24 touches.
- Delivery 2027-01-02T22:49:00Z is the playout's 22:02, moved by that difference. It counts the 27 stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
