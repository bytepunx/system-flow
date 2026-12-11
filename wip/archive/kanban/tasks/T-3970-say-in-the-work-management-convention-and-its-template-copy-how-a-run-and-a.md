---
id: T-3970
type: task
nature: remediation
title: Say in the work-management convention and its template copy how a run and a session started by hand reach the HTTP MCP server
status: done
parent: S-0937
owner: alex
created: 2026-12-11T05:15:25Z
updated: 2026-12-11T06:10:37Z
transitions:
  - to: ready
    at: 2026-12-11T06:10:30Z
    by: agent-S-0937
  - to: in-progress
    at: 2026-12-11T06:10:30Z
    by: agent-S-0937
  - to: done
    at: 2026-12-11T06:10:37Z
    by: agent-S-0937
stream: S-0937
tags: [conventions, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 173
      cache_read: 209511
      cache_write: 4932
      cost: 0.0848
---
# T-3970 Say in the work-management convention and its template copy how a run and a session started by hand reach the HTTP MCP server

## Work

In the second bullet of `## Rules` in `design/conventions/work-management.md`, replace the clause "with the token `flai mcp token` prints as a bearer and its name in the `X-Flai-Agent` header" with what ADR-0348 decided: a run `flai serve` starts presents the credential it was handed in `FLAI_MCP_TOKEN` and is named by its run, whatever `X-Flai-Agent` says; a session started by hand presents the token `flai mcp token` prints, names itself in `X-Flai-Agent`, and gets no orchestrator role and no auto-approve. Link [ADR-0348](../adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md). Keep the bullet's last sentence, "It is never reached through the dashboard."

Make the same change, byte for byte, in the baseline copy `template/root/design/conventions/work-management.md`, and set `updated:` in both to the day of the change. Add an entry under `## Unreleased` in `template/CHANGELOG.md` naming S-0937 and the bullet, marked patch, with ADR-0348 and I-0455.

It waits for no task: it is the story's first layer.

## Done when

- Both copies' second bullet say how a run's credential and a session started by hand each reach the server, and neither says any longer that every HTTP agent sends the project token and names itself in `X-Flai-Agent`.
- The two copies' text above `<!-- system-flow:end-of-baseline -->` is identical, checked with a diff of the two files.
- `template/CHANGELOG.md` has the entry under `## Unreleased`.
- `flai check --strict` and the markdown lint pass on the three files.

## Notes
