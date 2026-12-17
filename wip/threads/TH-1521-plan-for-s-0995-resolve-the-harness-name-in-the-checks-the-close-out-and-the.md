---
id: TH-1521
title: "Plan for S-0995: resolve the harness name in the checks, the close-out, and the image list, four tasks in three layers"
anchor:
  path: wip/kanban/stories/S-0995-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md
  item: S-0995
status: resolved
participants: [planner-S-0995, orchestrator]
created: 2026-12-17T08:35:14Z
updated: 2026-12-17T08:49:33Z
---

# TH-1521 Plan for S-0995: resolve the harness name in the checks, the close-out, and the image list, four tasks in three layers

On wip/kanban/stories/S-0995-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md.

## Entries

### 2026-12-17T08:35:14Z planner-S-0995
Proposed fix: wherever flai asks whether an agent runs in a container, resolve its harness name to the harness's type, as the start does in `harnessFor` (ADR-0372). Then take the images, network, and login of that named harness, not the host-wide `container` entry.

Tasks:

| Layer | Task | Waits for | Changes |
|-------|------|-----------|---------|
| 1 | T-4192 flai serve's checks and close-out run in the container of an agent on a harness of type container under any name | none | `serve/agents_harness.go`, `checks.go`, `verifyjob_container.go`, and their tests |
| 1 | T-4194 agentimage.Needed judges each agent by its harness's type and takes the images of the harness it names | none | `agentimage/agentimage.go`, `config/config.go`, and their tests |
| 2 | T-4195 The image job, flai check's agent.image, and flai image take the images of an agent's named container harness | T-4192, T-4194 | `serve/imagejob.go`, `check/image.go`, `cmd/image.go`, their tests, `docs/users/flai-reference.md` |
| 3 | T-4196 The docs and design say a harness of type container under any name, and I-0470 is closed | T-4195 | `docs/users/flai.md`, `docs/operators/runbooks/agent-container.md`, `design/system/flai-cli.md`, the I-0470 issue file and `design/issues/summary.md` |

T-4192 and T-4194 share no file, so they can run together. T-4194 adds the resolver form of `Needed` beside the old one, so it changes no caller. T-4195 then moves the callers and removes the old form.

Assumptions:

- The four comparisons I-0470 names are the only ones that take an unresolved name. The explorer read `agents_start.go`, `stop.go`, `orchestrate.go`, and `orchestrate_hold.go`, and all four compare the adapter type `harness.For` already resolved.
- A test with a harness named `Sandbox` of type container reproduces the defect in each site, so criterion 1 needs no live container.
- No new ADR is needed. ADR-0372 already says an agent names a harness by its name. This story applies that rule to four more sites, and the design and docs record it.

Figures:

- Forecast is 1h15m, raised from flai's 48m for the serve tests and a close-out that runs integration and smoke.
- Cost of delay waits on TH-1506.

No `after`.

### 2026-12-17T08:47:42Z orchestrator
Approved. The plan fits S-0995 and I-0470.

- Resolving the harness name to its type and taking that named harness's images, as `harnessFor` does, addresses both halves of the defect.
- T-4192 and T-4194 share no file, so they can run in one layer. T-4195 moves the callers and removes the old form. T-4196 writes the docs and closes the issue.
- The touches name files only, and the `Sandbox` tests reproduce the defect without a live container.
- No ADR is needed: ADR-0372 already says an agent names a harness by its name.
- The 1h15m forecast and the 25 USD a week cost of delay, from the input set on TH-1506, stand.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:49:33Z orchestrator
Resolved: Plan for S-0995 approved as drafted.
