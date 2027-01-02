---
id: T-5060
type: task
nature: improvement
title: A test tier runs a script's own test for the scripts flai test is given
status: backlog
parent: S-1171
owner: alex
created: 2027-01-02T12:17:15Z
updated: 2027-01-02T12:22:14Z
transitions: []
stream: S-1171
tags: [cli]
touches: [system-flow.yaml, scripts/script-tests.sh, scripts/script-tests-test.sh, scripts/smoke.sh, scripts/README.md, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go, design/conventions/tooling.md, design/system/devex.md, docs/operators/index.md]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 14
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 8
          cache_read: 49467
          cache_write: 440
          cost: 0.0627
---
# T-5060 A test tier runs a script's own test for the scripts flai test is given

## Work

It waits for no task: it changes this repository's test tiers, and the guard passes `flai test` already.

The decision on TH-1905 keeps the guard strict, so a task sub-agent runs a new script's test through `flai test`. In this repository that does nothing today: a changed script gets ShellCheck alone, and its test first runs in the smoke tier, in the validating lane.

- **The runner.** Write `scripts/script-tests.sh`, which takes files relative to the root and runs the tests they name: a given `scripts/<name>-test.sh` itself, and for a given `scripts/<name>.sh` the `scripts/<name>-test.sh` beside it, each once. A script with no test of its own is passed over with a line that says so. It runs no other test, and exits non-zero once one fails, naming it. A file that does not exist, as a deleted script's, is passed over too.
- **What it leaves out.** Keep a list in the runner, each with its reason: `flai-test.sh` and `flaiover-test.sh`, which run a whole suite and test no script of that name; `template-test.sh`, which has a tier; and the tests that need the network, Docker, or a release build, such as `install-published-test.sh`, `agent-vcs-test.sh`, and `install-test.sh`. Without the list, a change to `flai.sh` would run every tier.
- **The tier.** Add `script-tests` to `tests` in `system-flow.yaml` after `shellcheck`, with the runner and `{files}`, the paths `scripts/**/*.sh`, and the suite `behavior`, so that the close-out runs it too. Under `--all` it runs every test the runner does not leave out.
- **Its test.** `scripts/script-tests-test.sh` checks the runner in a scratch copy, and `scripts/smoke.sh` runs it as it does the others.
- **The documents.** Describe the tier where the tiers are listed, each in a sentence of its own: `scripts/README.md`, the project additions of `design/conventions/tooling.md`, `design/system/devex.md`, and `docs/operators/index.md`.

## Done when

- [ ] `flai test scripts/test-cost.sh` and `flai test scripts/test-cost-test.sh` each run `scripts/test-cost-test.sh` once and no other script test, and so does a run given both.
- [ ] `scripts/script-tests-test.sh` covers a test that passes, a test that fails, which fails the run by name, a script with no test, a deleted script, a new script and test git does not track, and each name on the list, which runs nothing.
- [ ] `TestRepositoryManifestRunsScriptTestsForScriptChanges` and the tests of the tiers a path selects, in `select_test.go`, `newcommits_test.go`, and `suites_e2e_test.go`, hold the new tier, and `flai test scripts/flai.sh` runs no suite.
- [ ] The four documents describe the tier.

## Notes

- The plan first had this task write an ADR for an exemption in the guard, which the decision on TH-1905 turned down. ADR-0361 keeps its rule. Write an ADR only if the tier turns out to need one.
- S-1118 adds another tier to the same files. A trial merge judges that, so neither waits for the other.
- Measure what the close-out gains in time, since every story that changes a tested script now runs its test there. Put a test that takes minutes on the runner's list, and say why there.
