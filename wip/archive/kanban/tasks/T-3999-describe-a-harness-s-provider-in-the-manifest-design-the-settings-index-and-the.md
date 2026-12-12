---
id: T-3999
type: task
nature: improvement
title: Describe a harness's provider in the manifest design, the settings index, and the guides, and drop the providers rows
status: done
parent: S-0945
owner: alex
created: 2026-12-11T19:13:07Z
updated: 2026-12-12T04:10:44Z
transitions:
  - to: ready
    at: 2026-12-12T03:58:47Z
    by: agent-S-0945
  - to: in-progress
    at: 2026-12-12T03:58:47Z
    by: agent-S-0945
  - to: done
    at: 2026-12-12T04:10:44Z
    by: agent-S-0945
stream: S-0945
tags: [cli]
touches: [template/root/system-flow.yaml.tmpl, design/system/project-manifest.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/work-hierarchy.md, design/system/metrics.md, design/system/agent-adapters.md, design/system/agent-prose.md, design/system/strategic-agents.md, docs/operators/settings.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, template/CHANGELOG.md]
after: [T-3998]
usage:
  source: log
  seconds: 717
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1181
      output: 86531
      cache_read: 19214358
      cache_write: 746797
      cost: 9.5915
---
# T-3999 Describe a harness's provider in the manifest design, the settings index, and the guides, and drop the providers rows

## Work

- Drop the commented `provider:` and `providers:` lines from `template/root/system-flow.yaml.tmpl`, with a line in `template/CHANGELOG.md` under `## Unreleased` if the template changes.
- Rewrite the provider paragraphs of `design/system/project-manifest.md` and `docs/operators/settings.md` as a harness's provider fields (ADR-0369), removing the `agent.providers.*`, manifest `providers.*`, and `agent.provider` rows, or marking them retired where the index test still needs a row for a parsed retired key.
- `docs/users/flai.md`: rewrite "Where its model's calls go: a provider" as the harness's provider fields and flags; drop `flai serve agent provider` from the command list.
- `docs/users/flaiover.md`: drop the Providers section of the Agents page and `via provider`; describe the harness form's provider fields.
- Living design: `design/system/flai-cli.md` (named harnesses, pricing from the spend log, the budget state), `design/system/flaiover-dashboard.md`, `design/system/work-hierarchy.md` (the story's `agent.provider`, retired), and `design/system/metrics.md` (where a cost came from), each linking ADR-0369.

Waits for T-3998, and through it for T-3996 and T-3997, whose behaviour it describes.

## Done when

The template, `settings-index`, and markdown tiers pass under `flai test` on the changed paths, and criterion 5 is met.

## Notes
