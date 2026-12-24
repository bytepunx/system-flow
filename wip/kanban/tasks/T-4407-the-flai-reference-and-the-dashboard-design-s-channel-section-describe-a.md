---
id: T-4407
type: task
nature: improvement
title: The flai reference and the dashboard design's channel section describe a refusal's actions and returned output
status: backlog
parent: S-1035
owner: alex
created: 2026-12-23T03:54:41Z
updated: 2026-12-23T21:02:08Z
transitions: []
stream: S-1035
tags: [docs]
touches: [docs/users/flai-reference.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flai.md]
after: [T-4403, T-4405, T-4406, T-4492, T-4493, T-4494, T-4495, T-4496]
---
# T-4407 The flai reference and the dashboard design's channel section describe a refusal's actions and returned output

## Work

Criterion 4. It waits for T-4403, T-4405, and the `accept.run` task, whose behaviour it describes.

- `docs/users/flai-reference.md`, `### flai hostapi`: a refusal's `data` carries actions; `enable` stays for older dashboards; a test or verify result carries its standard error.
- `design/system/flaiover-dashboard.md`, the channel section: the same, for the dashboard's side.

## Done when

- Both documents say what the code does.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
