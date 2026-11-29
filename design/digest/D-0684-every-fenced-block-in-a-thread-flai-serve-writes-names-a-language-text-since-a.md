---
id: D-0684
title: Every fenced block in a thread flai serve writes names a language, text, since a project's markdown lint refuses a fence without one (MD040) and the thread is then never written
kind: cause
sources: [I-0423, S-0815]
topics: [flai, go, code, workflow, verify]
paths: [flai/internal/serve/statejob.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/statejob_test.go]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0684 Every fenced block in a thread flai serve writes names a language, text, since a project's markdown lint refuses a fence without one (MD040) and the thread is then never written

S-0815's T-3466 test failed a suite in the `integration` state of a project made from the template. `flai serve`'s state job sent the story back to in-progress but wrote no thread: the job's reason said the thread would fail the project's markdown lint, MD040 fenced-code-language, at its "The last lines it printed" block (I-0423). `threadText` in `flai/internal/serve/statejob.go` opened that fence with no language, where every other thread `flai serve` writes gives its fence the language `text`. So in any project from the template a failed suite sent the story back silently, and its agent was never started.

S-0815's T-3661 made the fence `text`. I-0423 records why tests missed it:

> statejob_test.go's lab project has no markdown lint, so it never showed.

So a new thread, entry, or item text that `flai serve` or another flai writer composes gives each fence a language, and a test of a write that must land in a project from the template runs on one with its markdown lint, as `flai/internal/serve/suites_e2e_test.go`'s failing-tier subtest does, not only on a lab project without lint.

Sources: I-0423; S-0815's narrative, `wip/archive/agents/S-0815.md`, § Decisions.
