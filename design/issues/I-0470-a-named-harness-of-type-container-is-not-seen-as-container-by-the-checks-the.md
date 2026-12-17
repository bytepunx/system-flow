---
id: I-0470
title: A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container
class: defect
status: closed
count: 2
first_reported: 2026-12-12T21:15:56Z
last_reported: 2026-12-14T06:11:52Z
updated: 2026-12-17T15:45:48Z
usage:
  strategic:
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
---

# I-0470 A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container

## Description
A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container

## Instances

### 2026-12-12T21:15:56Z
Story: S-0944.
S-0944 resolves an agent's harness name to its type at the start (ADR-0372), but the checks container (serve/checks.go checksContainerOf), the verify job's container (serve/verifyjob_container.go), and the images the project needs (agentimage.Needed, read by serve/imagejob.go, check/image.go, cmd/image.go) still compare the agent's harness to the literal container. An agent on a harness of type container under a name of its own, such as Sandbox, starts in its container, but its checks and verify run on the host, and flai image ensure builds no image for it. They should resolve the name through the project's harnesses and take the named harness's images, as the start does.

### 2026-12-14T06:11:52Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959): confirmed in the code, with every site listed. No new instance and no measured cost.

## Impact
The four sites, read today at fcacd2838: flai/internal/serve/checks.go line 298, "if agent == nil || agent.Harness != harness.Container"; flai/internal/serve/verifyjob_container.go line 59, "if a == nil || a.Harness != harness.Container"; flai/internal/agentimage/agentimage.go line 105, "if a != nil && a.Harness == harness.Container", whose caller the explorer read at flai/internal/serve/imagejob.go lines 841 to 848 passing the manifest's agents as written; and flai/internal/check/image.go line 61, Harnesses[config.ContainerHarness], a lookup by key. The start path resolves the name to its type (flai/internal/serve/agents_harness.go lines 163 to 180, read by the explorer). ADR-0372 says the name is resolved "At each start" and is silent on these four.

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Story S-0995 remediates this issue, created from it at 2026-12-17T08:26:38Z.
Closed 2026-12-17T15:45:48Z: S-0995: flai resolves an agent's harness name to its type wherever it asks whether the agent runs in a container, as the start does (ADR-0372 § 2). flai serve's checks and close-out use AgentConfig.onContainer and take the named harness's image, network, and login (T-4192); agentimage.Needed takes a resolver, so the image job, flai check's agent.image, and flai image status, ensure, and build list the named harness's images (T-4194). Tests reproduce each site with a harness named Sandbox of type container.
