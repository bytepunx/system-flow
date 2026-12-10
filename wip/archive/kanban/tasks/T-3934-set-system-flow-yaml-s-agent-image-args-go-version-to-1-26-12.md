---
id: T-3934
type: task
nature: remediation
title: Set system-flow.yaml's agent.image.args.GO_VERSION to 1.26.12
status: done
parent: S-0924
owner: alex
created: 2026-12-10T02:36:46Z
updated: 2026-12-10T04:12:00Z
transitions:
  - to: ready
    at: 2026-12-10T04:06:51Z
    by: agent-S-0924
  - to: in-progress
    at: 2026-12-10T04:06:51Z
    by: agent-S-0924
  - to: done
    at: 2026-12-10T04:12:00Z
    by: agent-S-0924
stream: S-0924
tags: [cli, security]
touches: [system-flow.yaml]
usage:
  source: log
  seconds: 309
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 9
      output: 2232
      cache_read: 643232
      cache_write: 22957
      cost: 0.3414
---
# T-3934 Set system-flow.yaml's agent.image.args.GO_VERSION to 1.26.12

## Work

`system-flow.yaml` passes `GO_VERSION` to the layer's build under `agent.image.args`, and it overrides the Dockerfile's default, so the layer stays on 1.26.0 until the manifest moves too. In the story's worktree, run `flai manifest set agent.image.args.GO_VERSION=1.26.12`, the command S-0839 made for these arguments, and `flai check`. Change no other key.

TH-1436 settled that the story's agent sets this value: `design/system/project-manifest.md` § system-flow.yaml keeps the args the same pins as the Dockerfile's defaults, which T-3931 moves.

Once the story is accepted, the layer's recipe differs from the image built, so `flai serve`'s image job rebuilds it before the next start that needs it.

This task waits for no other: it changes `system-flow.yaml` alone, and the version it writes is the one this story fixes.

## Done when

- `system-flow.yaml`'s `agent.image.args.GO_VERSION` is `"1.26.12"`, quoted, and no other line changed.
- `flai check` reports no `manifest.agent` finding.

## Notes
