---
id: S-0995
type: story
nature: remediation
title: A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container
status: done
owner: alex
created: 2026-12-17T08:26:38Z
updated: 2026-12-17T16:13:29Z
transitions:
  - to: ready
    at: 2026-12-17T14:34:42Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-17T14:58:29Z
    by: agent-S-0995
  - to: review
    at: 2026-12-17T16:11:53Z
    by: agent-S-0995
  - to: done
    at: 2026-12-17T16:13:29Z
    by: orchestrator
tags: [cli]
topics: [agents, harness]
touches: [flai/internal/serve/agents_harness.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/agentimage/agentimage.go, flai/internal/agentimage/status_test.go, flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/check/image.go, flai/internal/check/image_test.go, flai/cmd/image.go, flai/cmd/image_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/runbooks/agent-container.md, design/system/flai-cli.md, design/issues/I-0470-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md, design/issues/summary.md, design/issues/I-0501-a-refusal-about-a-story-on-a-named-container-harness-names-flai-serve-agent.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4414
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 3
      work: 58
  subagents:
    - type: general-purpose
      runs: 2
      calls: 62
      cost: 2.7601
      last: 2026-12-17T15:20:23Z
  models:
    - model: claude-opus-5-5
      input: 264
      output: 75507
      cache_read: 21547317
      cache_write: 829065
      cost: 10.8701
  strategic:
    - kind: planner
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 6
          output: 1541
          cache_read: 461034
          cache_write: 10861
          cost: 0.2099
    - kind: orchestrator
      seconds: 194
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 65
          output: 687
          cache_read: 3279313
          cache_write: 415872
          cost: 1.3309
        - model: claude-sonnet-5-5
          input: 5
          output: 49
          cache_read: 22943
          cache_write: 37858
          cost: 0.0512
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 7
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 34
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
cost_of_delay:
  inputs:
    penalty_per_week: 25
    by: orchestrator
    at: 2026-12-17T08:37:05Z
  value: 25
  by: planner-S-0995
  at: 2026-12-17T08:37:23Z
forecast:
  duration: 1h15m
  delivery: 2026-12-17T15:59:00Z
  basis: "Its own forecast of 1h15m; 1st in the pull order with an in-progress limit of 2, behind S-0982 and S-0985."
  by: flai
  at: 2026-12-17T14:35:39Z
finalized:
  by: alex
  at: 2026-12-17T08:27:00Z
---
# S-0995 A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container

## Goal

This story remediates [I-0470](../../../design/issues/I-0470-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md), "A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0470 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0470 is closed with `flai issue close I-0470 --reason` saying what fixed it

## Tasks
- T-4192 flai serve's checks and close-out run in the container of an agent whose harness is of type container under any name
- T-4194 agentimage.Needed takes each agent's named container harness's images, and the image job, flai check's agent.image, and flai image pass them
- T-4195 The image job, flai check's agent.image, and flai image take the images of an agent's named container harness
- T-4196 The docs and design say a harness of type container under any name, and I-0470 is closed

## Notes

The analyzer found I-0470: the analysis the goal links gives its evidence.

Strategic usage carried over from I-0470: analyzer 1m38s, 0.9252 USD.

### Planning

Proposed fix, from the issue's instances: resolve the agent's harness name to its type and its host settings wherever flai asks whether an agent runs in a container, as the start already does in `harnessFor` (`flai/internal/serve/agents_harness.go`, ADR-0372), and take the images, network, and login of the named harness rather than the host-wide `container` entry. Comparing the type alone would still give a named harness the host-wide images, so both halves are needed.

Touches, all files, no folder:

- Declared: none; the story declared no touches.
- Layout, from I-0470's Impact and the explorer's read of the code: `flai/internal/serve/checks.go` (`checksContainerOf`), `flai/internal/serve/verifyjob_container.go` (`containerAgentOf`), `flai/internal/agentimage/agentimage.go` (`Needed`), its callers `flai/internal/serve/imagejob.go`, `flai/internal/check/image.go` (with the by-key lookup in `HostImages`), and `flai/cmd/image.go`; the resolver's homes `flai/internal/serve/agents_harness.go` and `flai/internal/config/config.go` (`AgentStart.ResolveHarness`); and the test file beside each: `checks_test.go`, `verifyjob_test.go` (no `verifyjob_container_test.go` exists), `agentimage/status_test.go` (no `agentimage_test.go` exists), `imagejob_test.go`, `check/image_test.go`, `cmd/image_test.go`, `config/config_test.go`.
- Design: `docs/users/flai.md` and `docs/operators/runbooks/agent-container.md` say a story "runs on `container`" for the close-out and checks; `design/system/flai-cli.md` describes `Needed` and the one-command container under "The container harness (S-0508)", and was also the top co-change of `flai touches suggest` (23%); `docs/users/flai-reference.md` is regenerated from `flai image`'s help text.
- Criterion 2: the I-0470 issue file and `design/issues/summary.md`, which `flai issue close` writes.
- Left out: the other comparisons with `harness.Container` (`agents_start.go`, `stop.go`, `orchestrate.go`, `orchestrate_hold.go`) compare the adapter type `harness.For` already resolved, and `cmd/mcp_http.go` reads the host's `container` entry with no agent in scope; the explorer confirmed none takes an unresolved name. ADR-0372 is accepted and stays as it is.

Forecast: `flai forecast` gave 48m from size 21 (2 criteria, 19 touches). Raised to 1h15m: the change crosses four Go packages, adds serve tests, and the close-out runs integration and smoke for a story under `flai/`, as S-0979's 15m33s close-out did. Delivery moves by the same 27m.

Cost of delay: 25 USD a week, as `flai cod` works it out from the one input, `penalty_per_week: 25`, which the orchestrator set from TH-1506's recommendation. It stands: no occurrence of lost work is recorded, and the defect reaches only an agent on a container harness under a name of its own.

No `after`: the story reads no other open story's output. S-0944, which made harnesses named, is done.

### Accepted by the orchestrator

- Verified: b701bcaaef3319551a0dfa87925a4365ebb609de
- At: 2026-12-17T16:13:29Z

Verdict: met at b701bcaaef3319551a0dfa87925a4365ebb609de
- 1: flai/internal/serve/agents_harness.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/agentimage/agentimage.go, flai/internal/agentimage/status_test.go, flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/check/image.go, flai/internal/check/image_test.go, flai/cmd/image.go, flai/cmd/image_test.go, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/runbooks/agent-container.md
- 2: design/issues/I-0470-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md, design/issues/summary.md
