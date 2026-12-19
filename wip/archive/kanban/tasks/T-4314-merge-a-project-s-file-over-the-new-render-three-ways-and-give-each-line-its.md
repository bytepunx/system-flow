---
id: T-4314
type: task
nature: feature
title: Merge a project's file over the new render three ways and give each line its class
status: done
parent: S-1016
owner: alex
created: 2026-12-19T19:42:03Z
updated: 2026-12-19T21:39:59Z
transitions:
  - to: ready
    at: 2026-12-19T20:57:43Z
    by: system-flow
  - to: in-progress
    at: 2026-12-19T20:57:44Z
    by: system-flow
  - to: done
    at: 2026-12-19T21:39:59Z
    by: agent-S-1016
stream: S-1016
tags: [cli, template]
touches: [flai/internal/upgrade/provenance.go, flai/internal/upgrade/provenance_test.go]
usage:
  source: log
  seconds: 2535
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 26
      output: 20352
      cache_read: 2173738
      cache_write: 93523
      cost: 1.4047
---
# T-4314 Merge a project's file over the new render three ways and give each line its class

## Work

In `flai/internal/upgrade/provenance.go`, take three texts, the base, the new render, and the project's file, merge the project's changes over the new render, and give each line of the result its class as ADR-0398 §2 and §3 name them: `template`, `project`, `project-dropped`, `template-dropped`, or `conflict`, with a `template` line marked moved where a run moved. Group conflicting lines into blocks, each with its base, template, and project text. Give the same classification for any result text against the three, so a file a merge agent wrote is classified too. Before classing, match the two sides' lines by content (ADR-0398 §2, the operator's answer on choice 6): lines equal but for trailing whitespace, indentation, and line endings; markdown paragraphs, list items, and table rows equal by their words however wrapped; and a run one side holds at another place is moved, not changed. With no base, a run only one side holds is kept as `template` or `project` lines, and only a run where the two sides hold different lines at the same place is a conflict block. Test a file the project never changed, one it added lines to, changes in different places and in the same place, a marker file, the kept workflow file classified as the project's file, a moved and a rewrapped run, and no base. It waits for no task: it works on texts alone.

## Done when

Each line of a merged or given result gets its class and conflicts come in blocks, for every case the story names, under tests.

## Notes
