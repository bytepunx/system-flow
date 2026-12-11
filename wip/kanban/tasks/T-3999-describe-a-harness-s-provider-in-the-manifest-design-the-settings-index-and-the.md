---
id: T-3999
type: task
nature: improvement
title: Describe a harness's provider in the manifest design, the settings index, and the guides, and drop the providers rows
status: backlog
parent: S-0945
owner: alex
created: 2026-12-11T19:13:07Z
updated: 2026-12-11T19:13:07Z
transitions: []
stream: S-0945
tags: [cli]
touches: [template/root/system-flow.yaml.tmpl, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md]
after: [T-3996, T-3998]
---
# T-3999 Describe a harness's provider in the manifest design, the settings index, and the guides, and drop the providers rows

## Work

Drop the commented `providers:` override from `template/root/system-flow.yaml.tmpl`; rewrite the provider paragraphs of `design/system/project-manifest.md` and `docs/operators/settings.md` as a harness's provider fields, removing the `agent.providers.*` and manifest `providers` rows; describe the harness flags in `docs/users/flai.md` and regenerate `docs/users/flai-reference.md`; and drop the Providers paragraph from the Agents section of `docs/users/flaiover.md`. Waits for T-3996 and T-3998, whose behaviour it describes, and through T-3998 for T-3997.

## Done when

The template, `settings-index`, and markdown tiers pass under `flai test` on the changed paths, and the story's last criterion is met.

## Notes
