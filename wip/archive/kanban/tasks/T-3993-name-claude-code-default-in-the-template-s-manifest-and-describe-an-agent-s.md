---
id: T-3993
type: task
nature: feature
title: Name Claude Code (Default) in the template's manifest and describe an agent's harness by name and enabled in the manifest design and the guides
status: done
parent: S-0944
owner: alex
created: 2026-12-11T19:12:32Z
updated: 2026-12-12T21:15:28Z
transitions:
  - to: ready
    at: 2026-12-12T21:13:39Z
    by: agent-S-0944
  - to: in-progress
    at: 2026-12-12T21:13:39Z
    by: agent-S-0944
  - to: done
    at: 2026-12-12T21:15:28Z
    by: agent-S-0944
stream: S-0944
tags: [cli]
touches: [template/root/system-flow.yaml.tmpl, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md]
after: [T-3991, T-3992]
usage:
  source: log
  seconds: 109
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 150
      output: 6328
      cache_read: 1299097
      cache_write: 65005
      cost: 0.758
---
# T-3993 Name Claude Code (Default) in the template's manifest and describe an agent's harness by name and enabled in the manifest design and the guides

## Work

Set the template's default agent to `harness: Claude Code (Default)` in `template/root/system-flow.yaml.tmpl`, with a comment saying it names a harness of the project on the host. Write the paragraph on an agent's `harness` by name and `enabled` in `design/system/project-manifest.md` and `docs/operators/settings.md`, and the start's refusals in `docs/users/flai.md`, leaving the provider paragraphs to S-0945. Waits for T-3991 and T-3992, whose behaviour it describes.

## Done when

The template tier and the `settings-index` tier pass under `flai test` on the changed paths, and the story's last criterion is met.

## Notes
