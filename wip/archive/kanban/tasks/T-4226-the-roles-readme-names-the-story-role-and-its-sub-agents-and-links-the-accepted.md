---
id: T-4226
type: task
nature: feature
title: The roles README names the story role and its sub-agents and links the accepted ADR
status: done
parent: S-0997
owner: alex
created: 2026-12-17T21:07:31Z
updated: 2027-01-02T11:58:45Z
transitions:
  - to: ready
    at: 2027-01-02T11:58:18Z
    by: agent-S-0997
  - to: in-progress
    at: 2027-01-02T11:58:19Z
    by: agent-S-0997
  - to: done
    at: 2027-01-02T11:58:45Z
    by: agent-S-0997
stream: S-0997
tags: [conventions, template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md]
after: [T-4225]
usage:
  source: log
  seconds: 26
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7
      output: 3808
      cache_read: 601062
      cache_write: 18084
      cost: 0.3136
---
# T-4226 The roles README names the story role and its sub-agents and links the accepted ADR

## Work

Add a short section, `## The story role and its sub-agents`, to `design/workflows/roles/README.md` and its template copy. It says that `story.md`, `explore.md`, and `verify.md` are built-in role files, links the accepted ADR, and leaves the detail to the sections the later stories of E-0040 write. Waits for the task that accepts the ADR, whose link and decisions it names.

## Done when

- Both READMEs carry the section and link the accepted ADR.
- `flai check --strict` and the markdown lint pass.

## Notes
