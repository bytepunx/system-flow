---
id: T-4317
type: task
nature: feature
title: The user guide, the template design, and the CLI design describe each line's provenance
status: done
parent: S-1016
owner: alex
created: 2026-12-19T19:42:19Z
updated: 2026-12-19T22:24:25Z
transitions:
  - to: ready
    at: 2026-12-19T22:23:22Z
    by: system-flow
  - to: in-progress
    at: 2026-12-19T22:23:22Z
    by: system-flow
  - to: done
    at: 2026-12-19T22:24:25Z
    by: agent-S-1016
stream: S-1016
tags: [cli, template]
touches: [docs/users/flai.md, design/system/template.md, design/system/flai-cli.md]
after: [T-4316]
usage:
  source: log
  seconds: 63
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 19
      output: 15130
      cache_read: 1616003
      cache_write: 69527
      cost: 1.0443
---
# T-4317 The user guide, the template design, and the CLI design describe each line's provenance

## Work

Add `Each line's provenance` under `Upgrade to a newer template` in `docs/users/flai.md`, with an example of `flai upgrade diff`; add `Provenance` under `An assisted upgrade` in `design/system/template.md`, naming the base, the classes, and the no-base case; and give `flai upgrade diff` its own row or sentence in `design/system/flai-cli.md`. Write each in its own subsection, so other stories of E-0042 that change these documents do not conflict. It waits for T-4316: it describes the command as built.

## Done when

The three documents describe the base, the classes, and `flai upgrade diff` as built, each in its own subsection.

## Notes
