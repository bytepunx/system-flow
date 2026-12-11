---
id: T-3971
type: task
nature: remediation
title: Close I-0455 saying the convention's bullet now follows ADR-0348
status: done
parent: S-0937
owner: alex
created: 2026-12-11T05:15:30Z
updated: 2026-12-11T06:10:47Z
transitions:
  - to: ready
    at: 2026-12-11T06:10:43Z
    by: agent-S-0937
  - to: in-progress
    at: 2026-12-11T06:10:43Z
    by: agent-S-0937
  - to: done
    at: 2026-12-11T06:10:47Z
    by: agent-S-0937
stream: S-0937
tags: [issues]
touches: [design/issues/I-0455-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md, design/issues/summary.md]
after: [T-3970]
usage:
  source: log
  seconds: 4
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 177
      cache_read: 214436
      cache_write: 5048
      cost: 0.0868
---
# T-3971 Close I-0455 saying the convention's bullet now follows ADR-0348

## Work

Run `flai issue close I-0455 --reason "<reason>"`, the reason saying that S-0937 rewrote the second bullet of `## Rules` in `design/conventions/work-management.md` and its template copy to say that a run `flai serve` starts reaches the HTTP MCP server with its run's credential and is named by its run, and that only a session started by hand sends the project token and names itself in `X-Flai-Agent` (ADR-0348).

It waits for T-3970, because the reason names the fix T-3970 makes and the issue must not close before the fix is committed.

## Done when

- I-0455's status is closed with that reason, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` passes.

## Notes
