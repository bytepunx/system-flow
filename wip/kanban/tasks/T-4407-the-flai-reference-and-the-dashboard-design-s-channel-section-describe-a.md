---
id: T-4407
type: task
nature: improvement
title: The flai reference and the dashboard design's channel section describe a refusal's actions and returned output
status: done
parent: S-1035
owner: alex
created: 2026-12-23T03:54:41Z
updated: 2026-12-24T18:57:01Z
transitions:
  - to: ready
    at: 2026-12-24T18:47:35Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T18:47:36Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T18:57:01Z
    by: agent-S-1035
stream: S-1035
tags: [docs]
touches: [docs/users/flai-reference.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flai.md, flai/cmd/hostapi.go]
after: [T-4403, T-4405, T-4406, T-4492, T-4493, T-4494, T-4495, T-4496]
usage:
  source: log
  seconds: 565
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 263
      output: 32541
      cache_read: 6249720
      cache_write: 251736
      cost: 3.3453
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
