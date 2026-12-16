---
id: T-4110
type: task
nature: feature
title: Record the decision and document what the assistant may do for the operator and how it is allowed
status: done
parent: S-0970
owner: alex
created: 2026-12-16T01:51:22Z
updated: 2026-12-16T02:47:56Z
transitions:
  - to: ready
    at: 2026-12-16T02:40:21Z
    by: system-flow
  - to: in-progress
    at: 2026-12-16T02:40:21Z
    by: system-flow
  - to: done
    at: 2026-12-16T02:47:55Z
    by: agent-S-0970
stream: S-0970
tags: []
touches: [design/system/strategic-agents.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, design/system/project-manifest.md, design/system/kluster.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/flai-reference.md, template/CHANGELOG.md, design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md]
after: [T-4109]
usage:
  source: log
  seconds: 454
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5449
      output: 17520
      cache_read: 2105757
      cache_write: 143158
      cost: 1.9383
---
# T-4110 Record the decision and document what the assistant may do for the operator and how it is allowed

## Work

- Record the ADR for the assistant's permissions and the allowance for one message.
- Update the design of the assistant, its page, the guard, the manifest's settings, and the kluster commands, and the operators' and users' documentation.
- Regenerate the command reference and write the changelog entries.

## Done when

- No document says the assistant is refused what it may now be allowed, and the settings index lists each new key.

## Notes
