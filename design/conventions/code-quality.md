---
title: Code quality
updated: 2026-12-31
audience: agent
order: 60
status: active
topics: [all]
roles: [story, verify, analyze]
---

# Code quality

How to write maintainable code, and how it is tested.

## Rules

- Observe SOLID principles:
  - SRP at every level: functions, modules, or services, in ascending order.
  - No direct dependency on I/O libraries, depend on an idealized abstraction.
- Model behavior in modules that can be tested without concrete I/O dependencies.
- Transport modules deliver functionality by integrating behavioral modules and their dependency adapters.
- Tests come in three increasingly expensive tiers, each with its own command and folder:
  - Each tier runs only once the prior passes.
  - Behavior tests:
    - cover a module's public API, with no I/O
    - take seconds to run
    - use the language's native test layout
    - run with `make test`
  - Integration tests:
    - one service or component against real adapters
    - located in `<project>/tests/integration/`
    - run with `make integration`
  - Smoke tests:
    - end-to-end paths through the full system from the consumer's perspective
    - located in `tests/smoke/` at the repository root
    - run with `make smoke`
    - run once before review and in CI
  - A change is not done until affected tiers pass.
  - A story is not done until all three suites pass.
  - New or changed behavior gets a test that fails without it; a fixed bug gets a test that reproduces it.
  - Each behavior a story adds or changes gets tests for its failure paths as well as its success path. A suite that covers only the passing case does not meet a criterion about that behavior. The failure paths include:
    - an error or a refusal returned
    - a record or file missing
    - a dependency failing or timing out
    - an input out of range
    - work that ends without the result it waits for
  - Worked example, system-flow's S-1032: its tests covered only a passing run record, and its review found a failed close-out shown as Done and a kluster run that failed before it wrote its record followed forever. The tests it lacked: a followed run that fails shows failed, and a job that ends without writing its record ends the follow.
  - While working, run only the tests for what you changed, for quick feedback.
  - Before moving to review, have the whole suite run through the close-out, which runs `flai verify`: ask flai serve for its job and wait for its `verified` event, or, where no flai serve runs, run it yourself, as `delegation.md` says; do not hand that run to a sub-agent.
  - A test that runs git sets its own `user.name` and `user.email` in the repository it makes. The tiers run without the host's git identity, so that a test relying on it fails before review and not in CI.
- Lint clean. Run the project's linter as configured; fix findings rather than suppressing them. A suppression needs a comment saying why.
- Report test and lint results as they are. "Tests pass" means you ran them and saw them pass in this environment.
- Keep changes small and reviewable:
  - one story at a time
  - one logical concern per commit where possible
- Fix root causes:
  - Do not hide errors with retries or over-broad catches.
  - Special cases should only be introduced when specified in requirements.
- Abstractions:
  - Abstract I/O and external dependencies with adapters.
  - Delay speculative abstractions, generalize after the second use arrives.
- No dead code, no commented-out code, no TODO comments: work left to do is a task or a story.
- Dependencies:
  - Adding one needs a reason in `design/tech`.
  - Include version, use, and alternatives considered.
  - Pin versions.
  - Prefer the standard library where possible.
- Consistency & Idioms:
  - Use dominant language idioms.
  - Use consistent naming, structure, error handling, formatting.
- Public interfaces get a one-line doc comment saying what, not how.
- Errors carry actionable context:
  - what was attempted
  - on what
  - what to do
  - no silent swallowing
- Do not optimize without a measurement.
- Do not leave a known performance cliff unmentioned.
- Fixtures and test data belong in the source tree, never gitignored.
- Read the existing code before changing it. Do not guess an API; open the file.

## When in doubt

- If you would not want to review it, do not submit it.
- If a test is hard to write, revisit the design; note it in the narrative.

<!-- system-flow:end-of-baseline -->

## Project additions
- Go: standard library `testing` only, no assertion framework; the close-out runs `go test -short` for the changed packages alone, on two cores without `-race`, and the manual `race` tier runs `-race` (below); golangci-lint v2 config in `flai/.golangci.yaml`.
- The I/O abstraction for git and docker is `flai/internal/execx.Runner`. cobra and goccy/go-yaml are used directly as the CLI and serialization layers; they are the boundary, not behind it.
- Fixture projects live under `internal/*/testdata/`; the round-trip test in `internal/workitem` and the render test in `cmd` run against this repository and the template and must stay green.
- Tiers here: `make test` runs `go test -short ./...` in `flai/` (behavior; tests that need real git or the monorepo skip under `-short`); `make integration` runs the full `go test ./...` including the git-clone and monorepo round-trip tests; both run without the race detector, `make test` on one core (`GOMAXPROCS=1`, `-p 1`, S-0722), and `make integration` on four, as the validating lane's `integration` tier does (S-1078); `make race` runs the full suite under `-race` on every core, as the manual `race` tier, `flai test race`, and `make flai-test` do; `make smoke` runs `scripts/template-test.sh` (render the template, `flai check --strict` on the result). `flai/tests/integration/` holds the tests that need something beside the code, each skipping without it: `mcp_http_test.go` a running dashboard, `golangci_lock_test.go` golangci-lint, `forge_github_test.go` a GitHub repository and token, and `opencode_test.go` node and OpenCode. The integration tier runs them with the rest of `./...`. There is no `tests/smoke/`: the smoke tier is its scripts. Elsewhere the tiers are selected by `-short` and by script. CI runs the behavior and integration tests in `flai.yml`, with its own `go test` commands, under `-race` on Linux and without it on macOS, and the smoke tier in `system-flow-check.yml` with `flai test --at ci --suite smoke` ([ci.md](../tech/ci.md)). Two tiers are manual: they run only by name, never in a close-out, under `--all`, or in the merge queue's batch. `race` (`flai test race`) runs the full Go suite under `-race`: no close-out catches a data race, so run it after a change to concurrent code, such as goroutines, locks, channels, or shared caches, and before a release (S-0722). The paid gateway tests, `TestGatewayOpenRouter` and `TestGatewayLiteLLM`, run in no tier but the `gateway` tier, `scripts/gateway-smoke.sh`, which is manual: only by name, `flai test gateway`, on its `test_schedules` entry while the `manual-tests` host action is on, or from the dashboard's Ops › Tests page ([ADR-0391](../adrs/0391-a-manual-tier-is-run-from-the-dashboard-s-tests-page-and-on-a-schedule-the.md)), never in a close-out, under `--all`, or in the merge queue's batch, and the smoke tier no longer runs them (S-0548). They are the only check that the guard and `permission_prompt` hold through a gateway (S-0351, S-0356); a run spends about 0.09 USD at OpenRouter, about 0.32 USD a check in Claude Code's count, which `FLAI_TEST_GATEWAY_BUDGET` caps. `flai test` runs, in its `go-test` tier, the tests of the changed packages alone with `-short`, on two cores (`GOMAXPROCS=2`, `-p 1`), so that several close-outs at once do not saturate the host, skipping `^TestGateway` too. So the `TestGateway` prefix names only a paid check that `scripts/gateway-smoke.sh` runs by name: a gateway test that needs no network takes another name, and `TestOnlyThePaidChecksAreNamedTestGateway` in `flai/internal/serve` fails on a `TestGateway*` function the script does not run (I-0334). The close-out of a story that changes `flai/` runs that `go-test` tier and no integration tier ([ADR-0411](../adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md)). The whole `integration` tier, `scripts/integration.sh`, and `smoke` run only in the validating lane, for a story that changes `flai/` or `template/` ([ADR-0409](../adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md)). So a test that your change breaks in a package that imports yours, or one that needs real git, passes the close-out, and the lane sends the story back. When you change what such tests cover, run them before the close-out: name the importing package to `flai test`, or run `flai test --suite integration-changed <paths>`, which runs the changed packages and their importers without `-short`, on one core. The tests that skip under `-short` are those that need real git or the monorepo, among them the four that check, lint, and prime the whole monorepo, `TestMonorepoIsClean`, `TestRepositoryLintsClean`, `TestPrimeOnThisRepository`, and `TestPrimeComesInPartsOnThisRepository`, which took minutes under `-race`, as the Go tests then ran, and test the repository rather than the change. This reverses I-0201's choice: a test you gate under `-short` first runs in the lane, after the review, or when you name the suite `integration-changed`, so gate only a test that needs real git or the monorepo (S-0548). Under `flai verify`, in a close-out or the lane, `TestMonorepoIsClean` skips, and so does `TestRepositoryLintsClean` unless the stories change `flai/internal/mdlint`, the markdownlint configuration, or `scripts/lint-md.sh`: the close-out's `check` step and `markdown` tier run the check and the lint before the lane, and the smoke tier's `scripts/check.sh` and `scripts/lint-md.sh` in it.
- Git identity here: the `go-test` tier, `make test`, and every run of `scripts/integration.sh` (the `integration-changed`, `integration`, and manual `race` tiers, `make flai-test`) run `go test` through `scripts/no-git-identity.sh`. Git then has no system configuration, `scripts/no-git-identity.gitconfig`'s `user.useConfigOnly` as its global one, and no identity in the environment (I-0558, [workflow.md](../system/workflow.md#what-a-close-outs-go-tests-run-s-0722)). A test that does not call `t.Parallel` calls `flai/internal/gittest`'s `Identity` first, which isolates git from the host and names the identity in the environment with `t.Setenv`, or `NoIdentity` to check what git does with none. A test that calls `t.Parallel` cannot use `t.Setenv`, so it sets `user.name` and `user.email` with `git config` in its repository right after `git init`, as `landSyncLab` in `flai/internal/serve` does. An identity given to the test's own git commands alone, with `-c` or their environment, does not reach the git that the code under test runs.
- A story that adds a front-matter field to work items: commit the field with its line in `front-matter-fields.txt` before you write it on any item, and write it only on the story's own item and tasks until the story lands. The steps are in [A story uses the field it adds](../system/work-hierarchy.md#a-story-uses-the-field-it-adds).
- Lists that several stories add to ([ADR-0422](../adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md)): make each addition a unit of its own, so that two stories that each add one rebase without a conflict. In Go, give an entry a top-level declaration beside the code it is about, such as an `init` that registers it, and leave no comment on its own between two declarations; do not add an entry inside a declaration other stories add to, unless a part below names it. Keep a long list that must stay in one place sorted by name, one line an entry. A story that adds a host API method puts each part here:
  - for a write, or a read declared as a `spec` with `reads: true`, its spec in a table of its own, not in one that is there, registered with `registerWrites` in an `init` beside it, and covered with `coverWrites`, a valid call and the refused params of each method, in an `init` in that file's test file, or in `writes_test.go` where it has none; both hold for a table added to a file that has one
  - for a read served as a `channel.Method`, its entry in its family's map of reads, or a new map joined on the line of `MethodsFor` in `flai/internal/hostapi/hostapi.go`
  - for a method that needs state of flai serve's process, its field of `Host` in `flai/internal/hostapi/writes_actions.go`, set in `flai/internal/serve/serve.go` or `flai/cmd/serve_actions.go`
  - its line, in name order, in `METHODS` in `flaiover/src/lib/server/agent.ts`, with the release that brings it, the next one as `flai release --pending --dry-run` gives it
  - its name, in order, in `HostAPIReads` in `flai/internal/guard/guard_tables.go` for a read any agent may run, else its line, in name order, in `hostAPIWrites` in `flai/internal/hostapi/guardreads_test.go`, with the reason
  - the constructor of an action that names it in `flai/internal/actions/action.go`, with its `example` in an `init` after it and a test of its own in `action_test.go`, and the host action it needs with `needs` in an `init` in `flai/internal/hostapi/contract_test.go`
  - its list item, in name order, in [The host API's methods](../system/flai-cli.md#the-host-apis-methods)
