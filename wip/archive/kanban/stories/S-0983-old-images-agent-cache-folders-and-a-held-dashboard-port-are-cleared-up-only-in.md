---
id: S-0983
type: story
nature: improvement
title: Old images, agent cache folders, and a held dashboard port are cleared up only in a shell
status: done
owner: alex
created: 2026-12-17T08:26:25Z
updated: 2026-12-17T17:47:56Z
transitions:
  - to: ready
    at: 2026-12-17T14:34:43Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-17T16:11:57Z
    by: agent-S-0983
  - to: review
    at: 2026-12-17T17:46:13Z
    by: agent-S-0983
  - to: done
    at: 2026-12-17T17:47:56Z
    by: orchestrator
tags: [cli, dashboard]
topics: [dashboard, cli, server-side]
touches: [design/adrs/README.md, flai/cmd/host.go, flai/cmd/host_prune.go, flai/cmd/host_prune_test.go, flai/internal/agentimage/prune.go, flai/internal/agentimage/prune_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/routes/api/prune/+server.ts, flaiover/src/routes/api/prune/prune.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, design/components/flaiover/src/lib/components/HostCleanup.examples.json, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts, flaiover/src/routes/api/dashboard/+server.ts, flaiover/src/routes/api/dashboard/dashboard.test.ts, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, docs/operators/runbooks/delete.md, docs/operators/runbooks/agent-container.md, design/issues/I-0495-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md, design/issues/summary.md, design/adrs/0393-flai-host-prune-removes-the-flaiover-images-the-dashboard-does-not-run-the.md, flai/internal/hostapi/writes_actions.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5667
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 2
      work: 45
  subagents:
    - type: explorer
      runs: 1
      calls: 25
      cost: 0.1624
      last: 2026-12-17T16:12:46Z
    - type: general-purpose
      runs: 5
      calls: 201
      cost: 10.0351
      last: 2026-12-17T17:28:49Z
  models:
    - model: claude-haiku-5-5
      input: 52
      output: 22256
      cache_read: 2153299
      cache_write: 142876
      cost: 0.1624
    - model: claude-opus-5-5
      input: 518
      output: 195733
      cache_read: 30008972
      cache_write: 1309067
      cost: 17.4876
  strategic:
    - kind: planner
      seconds: 88
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 140
          output: 32823
          cache_read: 13550571
          cache_write: 259707
          cost: 5.4069
    - kind: orchestrator
      seconds: 130
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 33
          output: 388
          cache_read: 1227555
          cache_write: 162541
          cost: 0.5027
        - model: claude-sonnet-5-5
          input: 7
          output: 53
          cache_read: 54325
          cache_write: 46802
          cost: 0.0852
cost_of_delay:
  inputs:
    penalty_per_week: 25
    by: orchestrator
    at: 2026-12-17T08:37:12Z
  value: 25
  by: planner-S-0983
  at: 2026-12-17T08:37:53Z
forecast:
  duration: 3h
  delivery: 2026-12-17T20:15:00Z
  basis: "Its own forecast of 3h; 1st in the pull order with an in-progress limit of 2, behind S-0984 and S-0995."
  by: flai
  at: 2026-12-17T15:16:51Z
finalized:
  by: system-flow
  at: 2026-12-17T08:38:19Z
---
# S-0983 Old images, agent cache folders, and a held dashboard port are cleared up only in a shell

## Goal

This story remediates [I-0495](../../../design/issues/I-0495-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md), "Old images, agent cache folders, and a held dashboard port are cleared up only in a shell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0495 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0495 is closed with `flai issue close I-0495 --reason` saying what fixed it

## Tasks
- T-4207 Decide in an ADR what flai removes of old images and finished stories' cache folders, under which host action, and why freeing a held dashboard port stays in a shell
- T-4208 Add flai host prune, which lists and removes old flaiover images, unused agent images, and finished stories' agent cache folders
- T-4210 Show on the Host page when another process holds the dashboard's port, naming the holder and how to free it
- T-4212 Add the host methods that list and run flai host prune for the dashboard
- T-4213 Add a Clean up panel to the Host page that lists old images and finished stories' cache folders and removes them
- T-4215 Document flai host prune, the Host page's Clean up panel and port-held line, and give the held port its reason on the shell list
- T-4217 Close I-0495 with the reason that the dashboard now removes old images and cache folders and a held port stays in a shell for root

## Notes

### Planning

Planned by planner-S-0983. The plan's thread is on S-0983.

Proposed solution, from I-0495's one instance (S-0977), for the first task's ADR to settle:

- Today nothing in flai or flaiover removes an image, an agent cache folder, or a process that holds a port. The Images page makes agent images and removes none.
- **Images and cache folders.** One host command, proposed as `flai host prune`, with `--dry-run` and `--json`. It lists, and without `--dry-run` removes, three kinds of leftover:
  - flaiover images other than the one the dashboard runs and the previous one `flai dashboard upgrade` keeps for its restore;
  - `flai-agent-*` images that no served project's agent needs (`agentimage.Needed`) and no container runs;
  - each served project's `.flai-cache/agents/<S-nnnn>` folder whose story is done, cancelled, or archived and that no container runs.
- **From the dashboard.** Two host methods run that command: a read that lists what would go, and a write under the host action the ADR names. A Clean up panel on the Host page calls them.
- **The held port stays in a shell, with its reason.** ADR-0267 keeps freeing it with the operator: the `docker-proxy` runs as root, and so does a restart of the Docker daemon. ADR-0385 § 5 lets a step stay in a shell when a document gives the reason. So the Host page shows the port-held state and its holder, which `flai dashboard status --json` already gives as `state` and `port_holder`. The operators' list then gives the step its reason in place of I-0495.

Touches, by source:

- Declared: none. The story declared no touches, so `flai touches suggest` was seeded with the paths below.
- Layout:
  - `flai/cmd/host.go`, where `flai host`'s subcommands are added, and the new `flai/cmd/host_prune.go` and its test.
  - The new `flai/internal/agentimage/prune.go` and its test, beside `status.go`, which knows the images an agent needs.
  - `flai/internal/hostapi/writes_host.go`, where the `dashboard.*` and `host.*` methods are, with `writes_describe.go`, `writes_test.go`, and `guardreads_test.go`. Digest D-0612 lists `guardreads_test.go` and flaiover's `agent.ts` for every new method.
  - `flaiover/src/lib/server/agent.ts` and its test.
  - The new route `flaiover/src/routes/api/prune/+server.ts` and its test.
  - The new component `HostCleanup.svelte`, its test, and its examples under `design/components/`.
  - `HostPanel.svelte` and its test, and `flaiover/src/routes/api/dashboard/+server.ts` and its test. The route's type has no `state` or `port_holder` today, and `HostPanel` shows a port-held dashboard as running.
  - `docs/users/flai-reference.md` and `docs/operators/settings.md`, which `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` hold to every command and flag.
- Design:
  - `design/system/flai-cli.md`, `docs/users/flai.md`, `design/system/flaiover-dashboard.md`, and `docs/users/flaiover.md`, for the command, the methods, and the Host page.
  - `docs/operators/index.md`, whose shell list ADR-0385 makes the one to keep, and whose section "The dashboard's watch" says how to free the port.
  - `docs/operators/runbooks/delete.md` and `agent-container.md`, which have the operator remove the images and the folder by hand.
  - `design/adrs/README.md`, the index of the new ADR. `flai adr new` names the ADR's own file, and `flai task done` adds it to the touches.
- Criterion 2: I-0495's file and `design/issues/summary.md`, which `flai issue close` writes.
- Co-change: `flai touches suggest` lists hub files, such as `design/system/workflow.md`, `template/CHANGELOG.md`, and `flai/internal/hostapi/writes.go`, that change with most flai changes. None was taken. `flai/cmd/serve_actions.go` changes only if the ADR adds a host action, and `flai task done` adds it then.

No folder touch is kept. Every file is named.

Forecast 3h, delivery 2026-12-17T18:14:00Z.

- `flai forecast` gave 1h6m: 115 s per unit of size over 232 done improvement stories on claude-opus-5-5, times size 34 (2 criteria, 32 touches). It placed delivery at 16:20, 13th in the pull order.
- Raised, because the story crosses three layers. It has an ADR, a Go command that removes Docker images and folders with faked-docker tests, two host methods, a new component and route, the Host page's port-held line, seven documents, and an issue close. S-0982 alone, one dashboard component set with no Go, is planned at 2h.
- Delivery is flai's 16:20, moved by the 1h54m added.

Cost of delay 25 USD a week, as `flai cod` works it out from `penalty_per_week: 25`. The orchestrator set that input after TH-1520, where the planner recommended it: the steps are housekeeping, met at upgrades and after a run of stories, and S-0982's more frequent shell gap is recommended at 50. The figure stands.

No `after`: S-0983 reads nothing that another open story writes. S-0982, S-0984, and S-0985 each remove their own row from the shell list in `docs/operators/index.md`, and a trial merge judges that overlap.

### Accepted by the orchestrator

- Verified: 31c7668aade73832372e39ed4879a6110cbbf1d3
- At: 2026-12-17T17:47:56Z

Verdict: pass
- 1: design/adrs/0393-flai-host-prune-removes-the-flaiover-images-the-dashboard-does-not-run-the.md, flai/cmd/host_prune.go, flai/cmd/host_prune_test.go, flai/internal/agentimage/prune.go, flai/internal/agentimage/prune_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flaiover/src/routes/api/prune/+server.ts, flaiover/src/routes/api/prune/prune.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts, docs/operators/index.md
- 2: design/issues/I-0495-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md, design/issues/summary.md
