---
id: T-4207
type: task
nature: improvement
title: Decide in an ADR what flai removes of old images and finished stories' cache folders, under which host action, and why freeing a held dashboard port stays in a shell
status: done
parent: S-0983
owner: alex
created: 2026-12-17T08:36:38Z
updated: 2026-12-17T16:16:35Z
transitions:
  - to: ready
    at: 2026-12-17T16:16:30Z
    by: agent-S-0983
  - to: in-progress
    at: 2026-12-17T16:16:30Z
    by: agent-S-0983
  - to: done
    at: 2026-12-17T16:16:35Z
    by: agent-S-0983
stream: S-0983
tags: [cli, dashboard]
touches: [design/adrs/README.md, design/adrs/0393-flai-host-prune-removes-the-flaiover-images-the-dashboard-does-not-run-the.md]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 52
      output: 22256
      cache_read: 2153299
      cache_write: 142876
      cost: 0.1624
    - model: claude-opus-5-5
      input: 5
      output: 1722
      cache_read: 263979
      cache_write: 11515
      cost: 0.1538
---
# T-4207 Decide in an ADR what flai removes of old images and finished stories' cache folders, under which host action, and why freeing a held dashboard port stays in a shell

## Work

Write a proposed ADR with `flai adr new`, refining ADR-0385 and ADR-0267, from the proposal under `### Planning` in S-0983's Notes. It decides:

- Which images flai removes: flaiover images other than the one the dashboard runs and the one `flai dashboard upgrade` keeps for its restore (`flai/cmd/dashboard_upgrade.go`); `flai-agent-*` images no served project's agent needs and no container runs. Never an image the operator named with `--image`, and never one a container runs.
- Which cache folders flai removes: a served project's `.flai-cache/agents/<S-nnnn>` whose story is done, cancelled, or archived and that no container runs. Say whether the story's usage, measured from its agents' logs when it is done, still needs the folder after that, and so whether removal waits for archive.
- The command, proposed as `flai host prune` with `--dry-run` and `--json`, and the two host methods: a read that lists what would go, and a write. Name the host action the write runs under: `dashboard` for flaiover images and `agent` for agent images and cache folders, or one action for all, with the reason.
- That freeing a port another process holds stays in a shell: the `docker-proxy` and a restart of the Docker daemon need root (ADR-0267). The Host page shows the state and the holder, so the operator learns it without a shell.

Accept it only once the operator has confirmed it, as the story's agent does for any ADR. It waits for nothing: the tasks after it build what it decides.

## Done when

- The ADR is written, its decision covers the four points above, and `design/adrs/README.md` lists it.
- `flai check --strict` passes.

## Notes
