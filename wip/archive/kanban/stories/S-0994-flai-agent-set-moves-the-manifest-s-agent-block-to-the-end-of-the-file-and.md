---
id: S-0994
type: story
nature: remediation
title: flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it
status: done
owner: alex
created: 2026-12-17T08:26:37Z
updated: 2026-12-17T14:35:38Z
transitions:
  - to: ready
    at: 2026-12-17T08:33:41Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T13:58:25Z
    by: agent-S-0994
  - to: review
    at: 2026-12-17T14:33:49Z
    by: agent-S-0994
  - to: done
    at: 2026-12-17T14:35:38Z
    by: orchestrator
tags: [flai, manifest]
touches: [flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/cmd/agent_test.go, design/system/project-manifest.md, design/issues/I-0468-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2133
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 2
      work: 38
  models:
    - model: claude-opus-5-5
      input: 88
      output: 13870
      cache_read: 9342113
      cache_write: 264037
      cost: 4.2585
  strategic:
    - kind: planner
      seconds: 47
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 138
          output: 613
          cache_read: 9991330
          cache_write: 209724
          cost: 0.696
        - model: claude-opus-5-5
          input: 230
          output: 11332
          cache_read: 19821890
          cache_write: 202852
          cost: 6.4546
    - kind: orchestrator
      seconds: 96
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 17
          output: 169
          cache_read: 618041
          cache_write: 43263
          cost: 0.239
        - model: claude-sonnet-5-5
          input: 2
          output: 755
          cache_read: 37378
          cache_write: 2455
          cost: 0.0341
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2m
    by: flai
    at: 2026-12-17T08:26:37Z
  value: 5
  by: planner-S-0994
  at: 2026-12-17T08:30:49Z
forecast:
  duration: 20m
  delivery: 2026-12-17T14:42:00Z
  basis: "Its own forecast of 20m; 1st in the pull order with an in-progress limit of 2, behind S-0985 and S-0990."
  by: flai
  at: 2026-12-17T13:21:05Z
finalized:
  by: alex
  at: 2026-12-17T08:27:02Z
---
# S-0994 flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it

## Goal

This story remediates [I-0468](../../../design/issues/I-0468-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md), "flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0468 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0468 is closed with `flai issue close I-0468 --reason` saying what fixed it

## Tasks
- T-4157 WriteAgent rewrites the manifest's agent block where it stands and keeps its comments and those around it
- T-4162 flai agent set and clear keep a mid-file agent block in place, tested through the command
- T-4164 The manifest design says flai agent set keeps the agent block's place and comments, and I-0468 is closed

## Notes

Cost of delay inputs set by flai from I-0468. time_lost_per_cycle 2m: 2m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-11T08:28:51Z, 6 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0468's one instance: `WriteAgent` in `flai/internal/manifest/agent.go` drops every line from `agent:` to the next top-level key, top-level comment lines among them, and appends `AgentBlock` at the end of the file. Rewrite it to replace the `agent:` block where it stands, through `setKey` (`flai/internal/manifest/settings.go`) with a render that calls `mapLines` (`flai/internal/manifest/settings_list.go`, S-0939) on `mapField{key: "agent", fields: agentFields(a)}`, so a field that says what it did keeps its line and its comment. Remove the block with `removeKey` when the agent is empty, which `flai agent clear` asks for. Keep `keeping` as it is, so the image, `auto_restarts`, and `enabled` the file names stay. A manifest with no `agent:` block still gets it appended at the end.

Touches, each a file:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/manifest/agent.go` | design (I-0468) | `WriteAgent` is the cause the issue names |
| `flai/internal/manifest/agent_test.go` | co-change (with `agent.go` in 14 of 14 commits), layout | the test that reproduces I-0468, beside `TestWriteAgentKeepsEverythingElse` |
| `flai/cmd/agent_test.go` | co-change (4 of 14) | `flai agent set` and `clear` end to end on a manifest whose `agent:` block is in the middle |
| `design/system/project-manifest.md` | co-change (3 of 14), design | the `agent` paragraph says `flai agent set` and `clear` rewrite the block alone; it gains that the block keeps its place and its comments |
| `design/issues/I-0468-…md` | criterion 2 | `flai issue close I-0468` writes it |

Left out: `flai/internal/manifest/settings.go` and `settings_list.go`, whose `setKey`, `removeKey`, and `mapLines` are used as they are; the other co-change paths (`manifest.go`, `docs/operators/settings.md`, `flai/internal/workitem/…`, `flai/internal/check/…`) came with stories that added agent fields, which this one does not. A task that finds a helper needs a change widens its touches at `task_done`.

No folder touch. No `after`: the story reads nothing another open story writes.

Forecast: `flai forecast` gave 20m, delivery 2026-12-17T11:22:00Z, from the median of 84 done remediation stories in the medium band times size 7. Kept: the issue names the cause and the helpers that replace it, which S-0939 wrote and tested.

Cost of delay: `flai cod` gave 5.00 USD a week from flai's input, 2m lost per 168h cycle at 150 USD an hour. Kept: the issue has one occurrence, and no operator input changes it.

### Accepted by the orchestrator

- Verified: 09f588379bbbc4c2cdf1ae4c6f2ffec91cd2710f
- At: 2026-12-17T14:35:38Z

Verdict: pass. Close-out passed every step at 09f588379bbbc4c2cdf1ae4c6f2ffec91cd2710f; the diff meets both criteria.
- 1: flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/cmd/agent_test.go, design/system/project-manifest.md
- 2: design/issues/I-0468-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md, design/issues/summary.md
