---
id: T-3786
type: task
nature: remediation
title: Make the analyzer's and the curator's guard rows in strategic-agents.md name MultiEdit and ADR-0141's shell refusal
status: done
parent: S-0892
owner: alex
created: 2026-12-08T09:05:21Z
updated: 2026-12-08T10:28:14Z
transitions:
  - to: ready
    at: 2026-12-08T10:22:52Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T10:22:52Z
    by: system-flow
  - to: done
    at: 2026-12-08T10:28:14Z
    by: agent-S-0892
stream: S-0892
tags: [docs, guard]
touches: [design/system/strategic-agents.md]
usage:
  source: log
  seconds: 322
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 34
      output: 7618
      cache_read: 1599440
      cache_write: 65193
      cost: 0.8808
---
# T-3786 Make the analyzer's and the curator's guard rows in strategic-agents.md name MultiEdit and ADR-0141's shell refusal

## Work

`design/system/strategic-agents.md` describes the analyzer's and the curator's guards against code that has moved. Waits for no task: no other task touches this file.

- The analyzer's guard, near line 956: its file tools list `Edit`, `Write`, `NotebookEdit`, while `flai/internal/guard/claudecode.go` names `MultiEdit` too, as the curator's row near line 1058 already does. Add it.
- "Other shell commands pass, as a sub-agent's do (ADR-0060)", in the analyzer's section near line 961 and the curator's near line 1063: ADR-0141 refuses a read-only sub-agent's shell command that writes a file outside the temporary folder (`flai/internal/guard/call.go`). Read the guard's code for these two roles and say what it does to their shell commands, citing ADR-0141 where it applies.

Bump the page's `updated`.

## Done when

- Both roles' guard descriptions name the same file tools `claudecode.go` does and say what the guard does to their shell commands as `call.go` implements it.
- The markdown lint passes on the page.

## Notes
