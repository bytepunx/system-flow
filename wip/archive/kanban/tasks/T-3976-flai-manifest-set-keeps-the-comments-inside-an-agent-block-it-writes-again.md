---
id: T-3976
type: task
nature: remediation
title: flai manifest set keeps the comments inside an agent block it writes again
status: done
parent: S-0939
owner: alex
created: 2026-12-11T05:22:39Z
updated: 2026-12-11T08:06:55Z
transitions:
  - to: ready
    at: 2026-12-11T07:55:52Z
    by: agent-S-0939
  - to: in-progress
    at: 2026-12-11T07:55:52Z
    by: agent-S-0939
  - to: done
    at: 2026-12-11T08:06:55Z
    by: agent-S-0939
stream: S-0939
tags: [flai]
touches: [flai/internal/manifest/settings_list.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/manifest/agent.go]
usage:
  source: log
  seconds: 663
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 6
      output: 10
      cache_read: 859937
      cache_write: 23615
      cost: 0.3516
---
# T-3976 flai manifest set keeps the comments inside an agent block it writes again

## Work

The `KindAgent` render in `Setting.parse` (`flai/internal/manifest/settings.go`) writes the block whole from `AgentBlock` and keeps only the key's own line. Setting `analysis.agent` to the value it already had deleted a comment after its `model` (I-0465).

- In `flai/internal/manifest/settings_list.go`, beside the list merge S-0931 wrote, add a merge for a nested mapping: it reads the old block's keys with the comments above each, after its value, and inside it, and writes the new keys in `AgentBlock`'s order. A key whose value reads back as it was keeps its lines. A changed key is written anew, with its first line's comment after it and the comments inside its old value above it. The comments of a key no longer there stay where it was, as `oldItem.lines` keeps a gone field's. It recurses into `config`, `roles.<name>` with its `config`, and `image` with its `args`.
- Use it in the `KindAgent` render for `planning.agent`, `analysis.agent`, `digest.agent`, and `roles.<name>.agent`. Leave `AgentBlock` as it is for a story's front matter.
- Tests in `flai/internal/manifest/settings_test.go`: the issue's instance, `analysis.agent` set to the value it had keeps every comment and line; a changed `model` keeps the comments of `harness` and `config`; a removed `config` key's comment stays; a role's agent keeps its comments.

First layer: it waits for no task. The tasks after it reuse the merge it adds.

## Done when

- [ ] Setting an agent key to the value it has leaves `system-flow.yaml` byte for byte as it was
- [ ] A changed agent keeps the comments of every key still in it, in the cases above, each covered by a test
- [ ] `flai test` on the changed paths passes

## Notes
