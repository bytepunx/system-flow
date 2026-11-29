---
id: D-0529
title: "A task that adds or changes real-git tests, which skip under flai test's -short, runs them with scripts/integration.sh -run '<tests>' before it closes"
kind: decision
sources: [S-0609, S-0702, S-0817, S-0860, S-0863]
topics: [testing, go, flai]
paths: [scripts/integration.sh, system-flow.yaml, design/conventions/code-quality.md, flai/internal/mergequeue/batch_test.go, flai/cmd/accept_conflict_test.go, flai/cmd/stream_sync_test.go, flai/internal/storygit/sync_test.go, flai/internal/issues/merge_test.go, flai/internal/taskdone/taskdone_test.go]
date: 2026-11-08
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0529 A task that adds or changes real-git tests, which skip under flai test's -short, runs them with scripts/integration.sh -run '<tests>' before it closes

`flai test` and the close-out's `go-test` tier run the Go tests with `-short`, and the tests that need real git or the monorepo skip there; they are the integration tier's own (`design/conventions/code-quality.md`, S-0548). So a task that changes the real-git acceptance tests gets no run of them from `flai test`.

S-0609 ran them through the project's integration entry point with a filter: "The real-git acceptance tests skip under `flai test`'s `-short`, so each Go task's were run through `scripts/integration.sh -run '<tests>'`, the project's integration entry point with a filter: all passed" (wip/archive/agents/S-0609.md, Decisions).

S-0702 did the same for the merge queue's batch tests in `flai/internal/mergequeue`: "T-3009's sub-agent ran the mergequeue batch tests through scripts/integration.sh with a -run filter, since the test tool's -short run skips real-git tests; the close-out's integration tier runs them all" (wip/archive/agents/S-0702.md, Decisions).

S-0817 did the same for its real-git reproductions of I-0387 in `flai/cmd/accept_conflict_test.go` and `flai/cmd/stream_sync_test.go`: "The real-git tests were run by name with `scripts/integration.sh -run ...`, because `flai test` runs the integration tier only for the whole checkout. This is the narrowest run that does not go through flai test" (wip/archive/agents/S-0817.md, Decisions). It also swapped main's file in and restored it with `git checkout` to show the reproductions fail without the fix.

S-0860, which fixed I-0428, made the same exception for its real-git sync tests in `flai/internal/storygit` and `flai/cmd`, with a hand `go test` by name in place of the script: "The real-git tests that skip under -short were run by name with go test (no -short), against the rule that tests run through flai test, because flai test's go tier runs -short and skips them (D-0492's exception) ... Pass or fail of each change was judged with flai test, and the close-out's integration tier runs them all." Its sub-agents also ran the new tests before the fix, to show them failing (wip/archive/agents/S-0860.md, Decisions).

`scripts/integration.sh` passes its arguments to `go test`, with `-skip '^TestGateway'` and `./...`, so a `-run` filter runs only the named tests and never the paid gateway checks (D-0451). Since S-0722 it runs on one core without `-race` under `-timeout 10m`, and with `--race` first under `-race` on every core with `-timeout 20m` (D-0585). Use it rather than a hand `go test`; a hand `go test` of `flai/internal/serve` must pass `-skip '^TestGateway'` itself.

S-0863 did the same for `TestRunTellsNoOneOfAnIssueFile` in `flai/internal/taskdone/taskdone_test.go`: "It was run through scripts/integration.sh -run, since it needs real git and flai test runs only -short; it fails against main's taskdone.go and passes with the fix" (wip/archive/agents/S-0863.md, Decisions).

Sources: S-0609, S-0702, S-0817, S-0860, S-0863.
