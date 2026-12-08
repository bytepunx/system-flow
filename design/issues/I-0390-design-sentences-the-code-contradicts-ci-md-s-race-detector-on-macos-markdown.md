---
id: I-0390
title: "Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit"
class: defect
status: closed
count: 4
cost: 15m
first_reported: 2026-11-16T06:16:30Z
last_reported: 2026-12-07T06:09:50Z
updated: 2026-12-08T10:36:36Z
usage:
  strategic:
    - kind: analyzer
      seconds: 418
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 102
          output: 12117
          cache_read: 740537
          cache_write: 63820
          cost: 2.0683
        - model: claude-fable-5-2
          input: 31
          output: 19348
          cache_read: 2905734
          cache_write: 104788
          cost: 3.0319
        - model: claude-haiku-5-5
          input: 106
          output: 44389
          cache_read: 6252407
          cache_write: 160078
          cost: 0.3939
        - model: claude-opus-5-5
          input: 29
          output: 4665
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
---

# I-0390 Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit

## Description
Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit

## Instances

### 2026-11-16T06:16:30Z
Report: design/analysis/2026-11-16-all.md.
Analysis 2026-11-16: design/tech/ci.md:37 says the race detector runs on Linux and macOS, .github/workflows/flai.yml:38-41 runs it on ubuntu only; design/tech/markdown.md:13 lists yaml 2.9 in flaiover, which flaiover/package.json does not name; design/system/metrics.md:42 defines WIP as a series where metrics.go:179 emits one count, and § Aggregates names no JSON key for summary, throughput, cfd, burnup, aging, or groups; design/system/flai-cli.md § Commands has no row for flai dashboard logs (flai/cmd/dashboard.go:1038); design/system/strategic-agents.md:940 lists the analyzer's file tools without MultiEdit (flai/internal/guard/claudecode.go:39).

### 2026-11-27T22:47:23Z
Report: design/analysis/2026-11-27-all.md.
Analysis of 2026-11-27 adds nine sentences: two the code has outgrown (project-manifest.md's "Nothing acts on pull-request yet", strategic-agents.md's "No page shows the curator's runs yet"), two manifest keys, one config key and two stored entries, four command rows, and three flaiover versions the lockfile has moved past. The first five instances stand. I-0401 no longer reproduces at ea7d124c6: TestPublishFormulaUnderJudgement passes and design/workflows/formulas holds no publish formula.

### 2026-12-02T20:10:48Z
Report: design/analysis/2026-12-02-all.md.
From the analysis of 2026-12-02 (Finding 6): four more sentences the code has overtaken, two of the earlier fourteen fixed, twelve standing. The two in CLAUDE.md and tooling.md are read by every agent at the start of every session.

### 2026-12-07T06:09:50Z
Report: design/analysis/2026-12-07-all.md.
The analyzer's run of 2026-12-07. Standing: CLAUDE.md's "Not started; see E-0003" and tooling.md's "The dashboard does not exist yet (E-0003)", read by every agent in a week when most stories changed the dashboard; project-manifest.md's "Nothing acts on pull-request yet", which flai accept now contradicts; ci.md's race detector on macOS; markdown.md's yaml 2.9 in flaiover; sveltekit.md's kit 2.63, svelte 5.56, and playwright 1.60 against 2.70.3, 5.57.0, and 1.63.0; metrics.md naming no aging, window_days, burnup, or cfd key; and the analyzer's guard table without MultiEdit. Fixed since 2026-12-02: strategic-agents.md no longer says "No page shows the curator's runs yet".

## Impact
project-manifest.md line 379 "Nothing acts on pull-request yet" against flai/cmd/accept_remote.go acceptThroughRemote (ADR-0170); strategic-agents.md line 1135 "No page shows the curator's runs yet" against flaiover/src/routes/workflow/[role]/+page.svelte; manifest keys checks and dashboard.bind (flai/internal/manifest/manifest.go) absent from project-manifest.md; config key dashboard.no_restart and stored entries components and mcp absent from flai-cli.md § Configuration; flai-cli.md rows omit flai serve components max-servers, flai formula run --ready, MCP tools subprojects and subproject_edit, flai kluster deployments --with-limit; design/tech/sveltekit.md 2.63/5.56/1.60 against pnpm-lock.yaml 2.70.3/5.57.0/1.63.0.

New on 2026-12-02: CLAUDE.md, About this repository: "flaiover/ is the SvelteKit dashboard ... Not started; see E-0003", and design/conventions/tooling.md, Project additions: "The dashboard does not exist yet (E-0003); until then flai board and flai stats are the views", while flaiover/ is built, released by .github/workflows/release-flaiover.yml, and run by flai dashboard. design/system/strategic-agents.md, The analyzer's guard: "Other shell commands pass, as a sub-agent's do (ADR-0060)", while ADR-0141 refuses a read-only sub-agent's shell write. design/adrs/0101, Consequences: "the dashboard cannot offer a value flai would refuse", while commit b5376ac41 saved harness meclod from the dashboard (I-0440). Fixed since 2026-11-27: flai-cli.md now has the rows for flai dashboard logs (line 78) and flai formula run --ready (line 641). Still standing, as the explorer read them today: ci.md line 37 against line 45 and flai.yml 42-51; markdown.md line 13; metrics.md naming no aging, window_days, burnup, or cfd key; project-manifest.md line 386 "Nothing acts on pull-request yet"; strategic-agents.md line 1154 "No page shows the curator's runs yet"; no checks or dashboard.bind in project-manifest.md; no dashboard.no_restart, serve components max-servers, or kluster deployments --with-limit in flai-cli.md; sveltekit.md 2.63, 5.56, 1.60 against the lockfile's 2.70.3, 5.57.0, 1.63.0.

Read at 435a17ea2 on 2026-12-07: CLAUDE.md line 63 and design/conventions/tooling.md line 46; design/system/project-manifest.md line 385 against flai/cmd/accept.go:559 and flai/cmd/accept_remote.go:84-96; design/tech/ci.md line 37 against .github/workflows/flai.yml:42-51; design/tech/markdown.md line 13 against flaiover/package.json; design/tech/sveltekit.md lines 12-19 against flaiover/pnpm-lock.yaml; design/system/strategic-agents.md line 956 against flai/internal/guard/claudecode.go:39.

## Remediation

Found by the analysis in [2026-11-16-all.md](../analysis/2026-11-16-all.md).

Found by the analysis in [2026-11-27-all.md](../analysis/2026-11-27-all.md).

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).

Found by the analysis in [2026-12-07-all.md](../analysis/2026-12-07-all.md).

Story S-0892 remediates this issue, created from it at 2026-12-08T08:46:51Z.
Closed 2026-12-08T10:36:36Z: S-0892 corrected every standing sentence: CLAUDE.md and tooling.md now say flai dashboard runs flaiover; design/tech/ci.md runs the race detector on Linux only; markdown.md drops yaml; sveltekit.md matches pnpm-lock.yaml; strategic-agents.md names MultiEdit and ADR-0141's shell refusal in the analyzer's and curator's guards and the curator's role page; project-manifest.md says what acts on pull-request acceptance (ADR-0166, ADR-0169, ADR-0170) and names dashboard.bind; flai-cli.md gains dashboard.no_restart, the components and mcp entries, max-servers, --with-limit, --ready, and the subprojects tools; metrics.md defines WIP as one count and names every stats report key (ADR-0343). flai/cmd/design_doc_test.go now fails when flai-cli.md misses a registered MCP tool or metrics.md a top-level key of metrics.Report. ADR-0101's Consequences sentence is left to I-0440, since an accepted ADR is immutable.
