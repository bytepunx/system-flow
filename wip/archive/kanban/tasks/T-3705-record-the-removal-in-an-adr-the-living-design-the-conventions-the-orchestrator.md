---
id: T-3705
type: task
nature: improvement
title: Record the removal in an ADR, the living design, the conventions, the orchestrator's role, the docs, and the changelog
status: done
parent: S-0868
owner: alex
created: 2026-12-03T22:43:01Z
updated: 2026-12-03T23:01:42Z
transitions:
  - to: ready
    at: 2026-12-03T22:43:08Z
    by: agent-S-0868
  - to: in-progress
    at: 2026-12-03T22:43:08Z
    by: agent-S-0868
  - to: done
    at: 2026-12-03T23:01:42Z
    by: agent-S-0868
stream: S-0868
tags: []
touches: [design/adrs/README.md, design/adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md, design/adrs/0155-a-rebased-story-branch-that-undoes-main-s-change-to-a-path-is-recorded-at-sync.md, design/adrs/0297-a-markdown-line-of-main-s-that-a-rebased-branch-removes-is-not-undone-when-a.md, design/adrs/0309-a-line-main-added-is-undone-only-when-the-rebased-branch-removes-it-at-the-line.md, design/adrs/0322-with-keep-removals-on-the-orchestrator-keeps-a-recorded-removal-of-main-s-lines.md, design/adrs/0337-a-one-line-yaml-or-json-flow-list-of-main-s-that-a-rebased-branch-removes-is.md, design/system/flai-cli.md, design/system/project-manifest.md, design/system/strategic-agents.md, design/system/workflow.md, design/system/server-performance.md, design/system/continuous-improvement.md, design/conventions/git.md, design/conventions/strategic-agents.md, design/workflows/roles/orchestrator.md, template/root/design/conventions/git.md, template/root/design/conventions/strategic-agents.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, template/CHANGELOG.md, docs/users/flai.md, docs/operators/index.md]
usage:
  source: log
  seconds: 1114
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 164
      output: 42406
      cache_read: 12021364
      cache_write: 331668
      cost: 5.1019
---
# T-3705 Record the removal in an ADR, the living design, the conventions, the orchestrator's role, the docs, and the changelog

## Work

A new ADR, written with `flai adr new` (no `--commit`), says flai no longer records, warns of, or blocks on a rebased branch's removal of lines main added: the rebased branch's content is what is accepted, `flai stream restore`, `--keep-removal`, the dashboard's keep controls, and `keep_removals` (retired, read and ignored) go. It supersedes ADR-0155, ADR-0322, ADR-0309, ADR-0297, and ADR-0337, and refines ADR-0336, ADR-0173, and ADR-0225 for their undone parts. The living design, the git and strategic-agents conventions (template first, then the copy above the marker), the orchestrator's role file and flai's embedded baseline copy, `docs/users/flai.md`, `docs/operators/index.md`, and the template changelog under `## Unreleased` say so. History sections stay, marked as removed by the ADR. Layer 1: markdown only, apart from every Go and flaiover file; `flaiover-dashboard.md`, `docs/users/flai-reference.md`, and `docs/operators/settings.md` are other tasks'.

## Done when

- No living design, convention, role, or guide tells an agent or operator to restore, keep, or record a removal of main's lines; `flai check --strict` on the story passes.

## Notes
