---
id: T-4810
type: task
nature: research
title: An ADR decides how flai's code is divided and when a split is kept
status: done
parent: S-1117
owner: agent
created: 2026-12-31T12:59:10Z
updated: 2026-12-31T23:58:45Z
transitions:
  - to: ready
    at: 2026-12-31T23:57:57Z
    by: agent-S-1117
  - to: in-progress
    at: 2026-12-31T23:57:57Z
    by: agent-S-1117
  - to: done
    at: 2026-12-31T23:58:45Z
    by: agent-S-1117
stream: S-1117
tags: [cli]
touches: [design/adrs/README.md, design/system/code-domains.md, design/adrs/0431-flai-s-code-is-divided-into-domains-inside-one-go-module-and-one-binary-imports.md, flai/domains.yaml]
after: [T-4809]
usage:
  source: log
  seconds: 48
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 521
      output: 7339
      cache_read: 1094170
      cache_write: 37596
      cost: 0.6685
---
# T-4810 An ADR decides how flai's code is divided and when a split is kept

## Work

Criterion 6. Its place in the plan: after the seams are proposed, since the figures there are its context.

Write the ADR with `flai adr new`: domains inside one Go module and one binary; which way imports may go; what a thin entry point is and what may stay in one; that a new boundary names the test covering it; and that a split is kept only if it moves its target measure, with what happens when it does not. Give the alternatives the epic names: separate services, separate modules, and splitting by file size.

It refines ADR-0411 only where test selection is said to follow the domains later. Leave that selection to the story that builds it. Ask the operator on a thread on this story only for a choice the epic does not settle.

## Done when

- The ADR is accepted, in the index, and linked from `code-domains.md`.
- `flai check --strict` and the markdown lint pass.

## Notes
