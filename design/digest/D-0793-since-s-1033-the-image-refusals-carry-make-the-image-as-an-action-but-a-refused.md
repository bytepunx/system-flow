---
id: D-0793
title: Since S-1033 the image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes it to no thread (I-0530), and docs/operators/settings.md and runbooks/agent-container.md still say the refusal names flai image ensure
kind: decision
sources: [S-1033, TH-1624, I-0530]
topics: [flai, cli, go, code, dashboard]
paths: [flai/internal/serve/imagejob.go, flai/internal/serve/container.go, docs/operators/settings.md, docs/operators/runbooks/agent-container.md, design/system/flai-cli.md, design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0793 Since S-1033 the image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes it to no thread (I-0530), and docs/operators/settings.md and runbooks/agent-container.md still say the refusal names flai image ensure

S-1033 turned the image errors in `flai/internal/serve/imagejob.go` and `container.go` from "run `flai image ensure`" into a **Make the image** action. It stopped short of passing that action to the operator. Its narrative (`wip/archive/agents/S-1033.md`, Decisions) says:

> The image errors carry Make the image through an Actions method only: no thread or refusal data passes them on yet, since a refused start, close-out, or checks run reaches the operator through AgentRun, the job record, and the checks run. Recorded as I-0530 rather than widening the story into the agent run record and the host API.

The orchestrator's review on TH-1624 found the documents behind the code too:

```text
these documents still say the image refusal names `flai image ensure`. They are
`docs/operators/settings.md:56`, `docs/operators/runbooks/agent-container.md:193`
(both outside the touches), and `design/system/flai-cli.md` lines 1018 and 1087
```

On main after S-1033's acceptance, the `agent.projects.<name>.image.auto` row of `docs/operators/settings.md` still says a start "refuses, naming the image, `flai image ensure`, and `flai serve agent image auto on`". So the story that carries the action through the agent run record, the job record, and the checks run (I-0530) also rewrites those lines, and a story touching those documents for another reason checks them against what the refusal now says.

Sources: S-1033, TH-1624, I-0530.
