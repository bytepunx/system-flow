---
id: T-3808
type: task
nature: remediation
title: Describe the namespace kept from review in the docs of flai, flaiover, the settings index, and the manifest
status: done
parent: S-0896
owner: alex
created: 2026-12-09T00:32:56Z
updated: 2026-12-09T05:19:47Z
transitions:
  - to: ready
    at: 2026-12-09T05:06:56Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T05:06:56Z
    by: system-flow
  - to: done
    at: 2026-12-09T05:19:47Z
    by: agent-S-0896
stream: S-0896
tags: [kluster, docs]
touches: [docs/users/flai.md, docs/users/flaiover.md, docs/operators/settings.md, design/system/project-manifest.md]
after: [T-3803]
usage:
  source: log
  seconds: 771
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 143
      output: 5289
      cache_read: 1155071
      cache_write: 60289
      cost: 0.6964
---
# T-3808 Describe the namespace kept from review in the docs of flai, flaiover, the settings index, and the manifest

## Work

Say the rule T-3803's ADR decides wherever the limit is described. In `docs/users/flai.md`: The limit, the `story namespaces live` line of `flai kluster deployments` and what it names apart, and the deploy refusal over the limit. In `docs/users/flaiover.md`: The limit on the Deployments page. In `docs/operators/settings.md`: the `kluster.agent_namespaces` row. In `design/system/project-manifest.md`: the `agent_namespaces` comment and bullet. Each says a namespace a story kept from review across a send-back does not count, and a new one after a teardown does.

Waits for T-3803, whose ADR fixes the rule and the deployments line's wording. It runs beside T-3806: they share no path.

## Done when

- The four documents state the rule and agree with `design/system/kluster.md`.
- The markdown lint and `flai test` on the changed paths pass, the `settings-index` tier included.

## Notes
