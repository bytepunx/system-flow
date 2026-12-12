---
id: T-3994
type: task
nature: improvement
title: Write the ADR, superseding ADR-0129, for a harness that carries its own provider
status: done
parent: S-0945
owner: alex
created: 2026-12-11T19:12:35Z
updated: 2026-12-12T01:37:44Z
transitions:
  - to: ready
    at: 2026-12-12T01:35:54Z
    by: agent-S-0945
  - to: in-progress
    at: 2026-12-12T01:35:54Z
    by: agent-S-0945
  - to: done
    at: 2026-12-12T01:37:44Z
    by: agent-S-0945
stream: S-0945
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0129-a-story-s-agent-names-a-provider-beside-its-harness-and-model-and-the-providers.md]
usage:
  source: log
  seconds: 110
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 82
      output: 5991
      cache_read: 1330375
      cache_write: 51707
      cost: 0.6641
---
# T-3994 Write the ADR, superseding ADR-0129, for a harness that carries its own provider

## Work

Write an ADR with `flai adr new` that supersedes ADR-0129: a harness of type `claude-code` or `opencode` may carry `api`, `base_url`, `key_env`, and `models`; the host's `providers` map, the manifest's `providers`, an agent's `provider`, `flai serve agent provider`, and `settings.provider` are retired; and a host configuration or a manifest that still names a provider is reported by `flai check` and refused at the start it affects, naming the harness setting that replaces it. Set `superseded_by` on ADR-0129 with flai. The code tasks implement it.

## Done when

The ADR is written, accepted in the story's branch, and indexed, and ADR-0129 names it in `superseded_by`.

## Notes
