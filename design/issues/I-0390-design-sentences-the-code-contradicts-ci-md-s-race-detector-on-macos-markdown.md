---
id: I-0390
title: "Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics.md's WIP series and unnamed keys, flai-cli.md's missing dashboard logs row, the analyzer's MultiEdit"
class: defect
status: open
count: 3
cost: 15m
first_reported: 2026-11-16T06:16:30Z
last_reported: 2026-12-02T20:10:48Z
updated: 2026-12-02T20:10:48Z
usage:
  strategic:
    - kind: analyzer
      seconds: 292
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 102
          output: 12117
          cache_read: 740537
          cache_write: 63820
          cost: 2.0683
        - model: claude-fable-5-2
          input: 9
          output: 7073
          cache_read: 799264
          cache_write: 38598
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 71
          output: 29738
          cache_read: 4503970
          cache_write: 97165
          cost: 0.2883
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

## Impact
project-manifest.md line 379 "Nothing acts on pull-request yet" against flai/cmd/accept_remote.go acceptThroughRemote (ADR-0170); strategic-agents.md line 1135 "No page shows the curator's runs yet" against flaiover/src/routes/workflow/[role]/+page.svelte; manifest keys checks and dashboard.bind (flai/internal/manifest/manifest.go) absent from project-manifest.md; config key dashboard.no_restart and stored entries components and mcp absent from flai-cli.md § Configuration; flai-cli.md rows omit flai serve components max-servers, flai formula run --ready, MCP tools subprojects and subproject_edit, flai kluster deployments --with-limit; design/tech/sveltekit.md 2.63/5.56/1.60 against pnpm-lock.yaml 2.70.3/5.57.0/1.63.0.

New on 2026-12-02: CLAUDE.md, About this repository: "flaiover/ is the SvelteKit dashboard ... Not started; see E-0003", and design/conventions/tooling.md, Project additions: "The dashboard does not exist yet (E-0003); until then flai board and flai stats are the views", while flaiover/ is built, released by .github/workflows/release-flaiover.yml, and run by flai dashboard. design/system/strategic-agents.md, The analyzer's guard: "Other shell commands pass, as a sub-agent's do (ADR-0060)", while ADR-0141 refuses a read-only sub-agent's shell write. design/adrs/0101, Consequences: "the dashboard cannot offer a value flai would refuse", while commit b5376ac41 saved harness meclod from the dashboard (I-0440). Fixed since 2026-11-27: flai-cli.md now has the rows for flai dashboard logs (line 78) and flai formula run --ready (line 641). Still standing, as the explorer read them today: ci.md line 37 against line 45 and flai.yml 42-51; markdown.md line 13; metrics.md naming no aging, window_days, burnup, or cfd key; project-manifest.md line 386 "Nothing acts on pull-request yet"; strategic-agents.md line 1154 "No page shows the curator's runs yet"; no checks or dashboard.bind in project-manifest.md; no dashboard.no_restart, serve components max-servers, or kluster deployments --with-limit in flai-cli.md; sveltekit.md 2.63, 5.56, 1.60 against the lockfile's 2.70.3, 5.57.0, 1.63.0.

## Remediation

Found by the analysis in [2026-11-16-all.md](../analysis/2026-11-16-all.md).

Found by the analysis in [2026-11-27-all.md](../analysis/2026-11-27-all.md).

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).
