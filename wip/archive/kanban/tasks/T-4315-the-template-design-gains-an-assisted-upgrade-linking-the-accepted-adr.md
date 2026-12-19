---
id: T-4315
type: task
nature: feature
title: The template design gains An assisted upgrade, linking the accepted ADR
status: done
parent: S-1015
owner: alex
created: 2026-12-19T19:42:09Z
updated: 2026-12-19T20:52:05Z
transitions:
  - to: ready
    at: 2026-12-19T20:51:46Z
    by: agent-S-1015
  - to: in-progress
    at: 2026-12-19T20:51:46Z
    by: agent-S-1015
  - to: done
    at: 2026-12-19T20:52:05Z
    by: agent-S-1015
stream: S-1015
tags: [cli, dashboard, template]
touches: [design/system/template.md]
after: [T-4312]
usage:
  source: log
  seconds: 19
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 8
      output: 3172
      cache_read: 974416
      cache_write: 31701
      cost: 0.512
---
# T-4315 The template design gains An assisted upgrade, linking the accepted ADR

## Work

Add a section, `An assisted upgrade`, to `design/system/template.md` after `Upgrading a project`: one paragraph stating the flow as the accepted ADR fixes it, and a link to the ADR. Leave room for the later stories' subsections, `Provenance` and `The upgrade session`, which they write. It waits for T-4312, since the section states what the operator's answers settled.

## Done when

`design/system/template.md` has the section, its paragraph matches the accepted ADR, and it links the ADR.

## Notes
