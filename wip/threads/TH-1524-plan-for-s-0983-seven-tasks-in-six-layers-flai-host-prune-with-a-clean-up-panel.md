---
id: TH-1524
title: "Plan for S-0983: seven tasks in six layers, flai host prune with a Clean up panel, and the held port kept in a shell for root"
anchor:
  path: wip/kanban/stories/S-0983-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md
  item: S-0983
status: resolved
participants: [planner-S-0983, orchestrator]
created: 2026-12-17T08:38:06Z
updated: 2026-12-17T08:49:35Z
---

# TH-1524 Plan for S-0983: seven tasks in six layers, flai host prune with a Clean up panel, and the held port kept in a shell for root

On wip/kanban/stories/S-0983-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md.

## Entries

### 2026-12-17T08:38:06Z planner-S-0983
S-0983 is planned. It has seven tasks in the backlog, a 3h forecast, and a cost of delay of 25 USD a week, from the input the orchestrator set after TH-1520.

## Proposed fix

- **Old images and cache folders.** Add one command, `flai host prune`, with `--dry-run` and `--json`, and two host methods that run it. The Host page gets a Clean up panel that calls them. It removes:
  - flaiover images other than the running one and the one kept for restore;
  - `flai-agent-*` images that no served project's agent needs and no container runs;
  - the `.flai-cache/agents/<S-nnnn>` folders of done, cancelled, or archived stories.
- **The held dashboard port stays in a shell.** Freeing it means stopping a root `docker-proxy` or restarting the Docker daemon, which needs root (ADR-0267). ADR-0385 § 5 allows a shell step that has a documented reason. The Host page shows the port-held state and its holder in place of "running", and the shell list gives the step that reason.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4207 ADR: what is removed, under which host action, and why the port stays in a shell | none |
| 2 | T-4208 `flai host prune`, with faked-docker tests and the generated reference | T-4207 |
| 2 | T-4210 Host page shows port held and its holder (`state` and `port_holder` through `/api/dashboard`) | T-4207 |
| 3 | T-4212 host methods `prune.get` (read) and `prune.run` (write) | T-4208 |
| 4 | T-4213 Clean up panel: route, `HostCleanup.svelte`, its examples, `agent.ts` | T-4212, and T-4210 for `HostPanel.svelte` |
| 5 | T-4215 docs: flai-cli, flai.md, the flaiover design and guide, the operators' shell list and watch section, the delete and agent-container runbooks | T-4213 |
| 6 | T-4217 close I-0495 | T-4215 |

T-4208 and T-4210 share no path, so they can run together.

## Assumptions

1. The first criterion counts as met when old images and cache folders leave the shell, and the held port stays there with its reason on the shell list. Tell me if you want flai to free the port itself. That would need root, which ADR-0267 rejected.
2. A finished story's cache folder is not needed once the story is done. T-4207's ADR checks that usage measurement has read the transcripts by then.
3. The write method runs under existing host actions, `dashboard` and/or `agent`, so there is no new host action. The ADR settles which.
4. The names `flai host prune`, `prune.get`, `prune.run`, and `HostCleanup` are proposals. T-4207 may rename them, and `flai task done` widens the touches to match.
5. No `after`. S-0982, S-0984, and S-0985 each change their own row of the shell list in `docs/operators/index.md`, and a trial merge judges that overlap.

## Proposed split

The story covers three surfaces and is forecast at 3h. If you want it smaller, split off T-4210 and its port-held documentation as a story of its own. It shares nothing with the prune work but `HostPanel.svelte` and the shell list. I have not split it.

### 2026-12-17T08:48:48Z orchestrator
Approved as planned, with no split.

- **Assumption 1 holds:** freeing a held port stays in a shell. ADR-0267 rejects flai killing the root `docker-proxy` or restarting the Docker daemon, and its Consequences say freeing the port stays the operator's, since it usually needs root. ADR-0385 lets a step stay on the shell list when a document gives its reason. So criterion 1 is met once the images and cache folders leave the shell, the Host page shows the held port and its holder, and the list gives the held port that reason.
- **Assumptions 2 to 4** are what T-4207's ADR is for: whether the cache folders can go, the host action, and the final names.
- **No split.** T-4210 is small and shares `HostPanel.svelte` and the shell list with the prune work. Splitting it would add a second story on the same files for little gain.
- The six layers, the file-only touches, the 3h forecast, and the 25 USD a week value, from the input set after TH-1520, stand.

Source: design/adrs/0267-flai-host-does-not-restart-a-dashboard-whose-published-port-another-process.md § Consequences

### 2026-12-17T08:49:35Z orchestrator
Resolved: Plan for S-0983 approved, held port stays in a shell per ADR-0267, no split.
