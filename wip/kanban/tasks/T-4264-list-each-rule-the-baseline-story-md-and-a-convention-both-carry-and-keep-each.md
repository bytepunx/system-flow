---
id: T-4264
type: task
nature: improvement
title: List each rule the baseline story.md and a convention both carry, and keep each in one place
status: backlog
parent: S-1006
owner: alex
created: 2026-12-17T21:14:36Z
updated: 2026-12-29T21:19:45Z
transitions: []
stream: S-1006
tags: [template, conventions]
touches: [flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/continuous-improvement.md, template/root/design/conventions/continuous-improvement.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/conventions/git.md, template/root/design/conventions/git.md, design/conventions/tooling.md, template/root/design/conventions/tooling.md, design/conventions/session-start.md, template/root/design/conventions/session-start.md, design/conventions/decisions.md, template/root/design/conventions/decisions.md, design/conventions/code-quality.md, template/root/design/conventions/code-quality.md, template/CHANGELOG.md]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 6
          output: 65
          cache_read: 191194
          cache_write: 31310
          cost: 0.0813
---
# T-4264 List each rule the baseline story.md and a convention both carry, and keep each in one place

## Work

Compare the baseline `story.md` with `work-management.md`, `continuous-improvement.md`, `delegation.md`, `git.md`, `tooling.md`, `session-start.md`, `decisions.md`, and `code-quality.md`, and write the table of rules both carry in S-1006's Notes, with where each is kept and why. Among them are the verifier's review before review (ADR-0405), the evidence on a tick (ADR-0404), and asking for a waiver (ADR-0408). Keep each rule once: drop or shorten it in the other place, naming where it is kept. Change the template's copies and this repository's alike, above the marker of a convention only as the template's baseline does. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for no task.

## Done when

- The table is in S-1006's Notes, each rule in it is kept once, the copies are equal, and the baseline tests and the markdown lint pass.

## Notes
