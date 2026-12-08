---
id: T-3790
type: task
nature: remediation
title: Test that flai-cli.md names every MCP tool the server registers and metrics.md every top-level key of the stats report
status: done
parent: S-0892
owner: alex
created: 2026-12-08T09:05:44Z
updated: 2026-12-08T10:36:02Z
transitions:
  - to: ready
    at: 2026-12-08T10:28:45Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T10:28:45Z
    by: system-flow
  - to: done
    at: 2026-12-08T10:36:02Z
    by: agent-S-0892
stream: S-0892
tags: [flai, test]
touches: [flai/cmd/design_doc_test.go, design/system/flai-cli.md]
after: [T-3788, T-3789]
usage:
  source: log
  seconds: 437
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 19
      output: 3393
      cache_read: 1379983
      cache_write: 27857
      cost: 0.5201
---
# T-3790 Test that flai-cli.md names every MCP tool the server registers and metrics.md every top-level key of the stats report

## Work

This is the test that reproduces I-0390 where one fits: the MCP tools and the stats report's keys are the instances the code can check against the design itself. It waits for T-3788 and T-3789, because it reads the pages they write and fails until they are done.

- Add `flai/cmd/design_doc_test.go`, reusing the helpers in `flai/cmd/settings_doc_test.go` (`pageSection`, the repository-root lookup).
- One test asserts that each tool name the MCP server registers (`flai/internal/mcpserver`, or the names `flai/internal/guard/guard_tables.go` lists, whichever is the full registered set) appears in backticks in `design/system/flai-cli.md`.
- One test asserts that each top-level `json` key of `metrics.Report` in `flai/internal/metrics/metrics.go` appears in backticks in `design/system/metrics.md`, by reflection, as `TestSettingsIndexHasEveryKey` reflects the config.
- Each failure names the missing tool or key and the page to add it to. Keep both cheap enough to run under `-short`.
- When the tool test finds tools other than `subprojects` and `subproject_edit` missing from `flai-cli.md`, add them to the page rather than exempting them.

Check that each test fails with a name removed from its page, then passes with the pages as they are.

## Done when

- `flai test flai/cmd/design_doc_test.go` passes, and each test was seen to fail when a name it checks was removed from its page.
- `design/system/flai-cli.md` names every registered MCP tool.

## Notes
