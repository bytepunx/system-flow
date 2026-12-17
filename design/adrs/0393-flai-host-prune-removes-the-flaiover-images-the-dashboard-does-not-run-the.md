---
id: ADR-0393
title: "flai host prune removes the flaiover images the dashboard does not run, the agent images no served project needs, and finished stories' agent cache folders, from a shell or the Host page behind the host host action, and freeing a held dashboard port stays in a shell because it needs root"
status: accepted
date: 2026-12-17
supersedes: []
superseded_by: []
refines: [ADR-0267, ADR-0385]
topics: [host, dashboard, cli]
---

# ADR-0393 flai host prune removes the flaiover images the dashboard does not run, the agent images no served project needs, and finished stories' agent cache folders, from a shell or the Host page behind the host host action, and freeing a held dashboard port stays in a shell because it needs root

## Context

Nothing in flai or flaiover removes an image, an agent cache folder, or a process that holds a port ([I-0495](../issues/I-0495-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md)). Each `flai dashboard upgrade` leaves the flaiover image it replaced. Each flai release, and each rebuild of a stale agent image, leaves the agent images it replaced; the Images page makes agent images and removes none. The container harness makes `.flai-cache/agents/<S-nnnn>` for each story whose agent runs in a container ([docker.md](../tech/docker.md)), and nothing removes it once the story is accepted or cancelled. The runbooks `delete.md` and `agent-container.md` have the operator remove them with `docker image rm` and `rm` in a shell.

[ADR-0385](0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md) makes each such trip friction to remove, unless a document gives the reason the step stays in a shell. The operators guide lists the three steps on one row, as a gap.

The third step differs. When a process other than the dashboard's container holds its published port, `flai host` restarts nothing and names the holder, a `docker-proxy` ([ADR-0267](0267-flai-host-does-not-restart-a-dashboard-whose-published-port-another-process.md)). The Host page shows a port-held dashboard as running, since the route that feeds it drops `state` and `port_holder`.

## Decision

**`flai host prune` removes the flaiover images the dashboard does not run, the agent images no served project needs, and the agent cache folders of finished stories, from a shell or from the Host page behind the `host` host action; freeing a dashboard port another process holds stays in a shell, because it needs root.**

1. **The command.** `flai host prune` lists what it would remove and removes it; `--dry-run` lists and removes nothing; `--json` prints each item with its kind, what it is, its size where Docker gives one, and, after a removal, whether it went and why not. It removes three kinds of leftover, across every project `flai serve` serves, and nothing else.
2. **flaiover images.** Every local image of the repository the dashboard's recorded reference names, `ghcr.io/bytepunx/flaiover` by default, except the image the dashboard record holds and any image a container, running or stopped, uses. The record's image stays even when its container is gone, since the watch starts it again from that image ([ADR-0062](0062-flai-host-restarts-the-dashboard-container-flai-dashboard-recorded-when-it-is.md)).
3. **Agent images.** Every local image named `flai-agent-*`, or `ghcr.io/bytepunx/flai-agent-*`, or carrying the label `dev.system-flow.flai`, untagged ones included, except the images some served project's agents need (`agentimage.Needed`, the host's own images among them), the images those build on, followed through their `dev.system-flow.base` labels, and any image a container uses. An image the host names with `--image` for a harness is never removed.
4. **Cache folders.** In each served project, each folder `.flai-cache/agents/<S-nnnn>` whose story is done, cancelled, archived, or no longer exists, and that no container of that story mounts (`flai-agent-<story>-*`, `flai-closeout-<story>-*`, `flai-check-<story>-*`). A folder of another name, a role's or a role definition's, stays.
5. **How it removes.** An image goes with `docker image rm` by its ID, never forced, so Docker refuses one a container has started on meanwhile. A folder goes with the files under it. A refusal is reported for that item and the others still go.
6. **The Host page.** Two host API methods run the command: `host.prune_list`, a read under no host action, which runs `flai host prune --dry-run`, and `host.prune`, a write under the `host` host action, which runs `flai host prune`. The write lists again and removes what is prunable then, so nothing that came into use since the page listed it goes. The Host page shows the list, its kinds and sizes, and a button to remove them while the `host` action is on. The `host` action is chosen as for `host.autostart` ([ADR-0390](0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md)): the prune works on the host as a whole, not on one project.
7. **The held port.** The Host page shows a dashboard whose port another process holds as port held, not running, with the holder `flai dashboard status --json` names in `port_holder`, its PID and the container address it forwards to, and how to free it: stop that `docker-proxy` and the orphan's `containerd-shim`, or restart the Docker daemon. flai does neither. Both run as root, as ADR-0267 says, and the operators guide gives that reason on its list of shell steps.

## Consequences

- Disk taken by superseded images and finished stories' folders comes back from the Host page, with no shell.
- A removed agent image that a project needs again, such as after its manifest names another layer, is pulled or built again by the image job before the start that needs it.
- A removed flaiover image cannot be restored by `flai dashboard upgrade --tag` without pulling it again.
- Freeing a held port stays the operator's, in a shell, as root. The Host page says what holds the port and what to run.

## Alternatives considered

- **`docker image prune` and `docker system prune`.** They reach every image and container on the host, not only flai's, and know nothing of what a served project needs.
- **Remove on each upgrade, rebuild, and acceptance.** Each event would delete on its own, with no list for the operator to see first, and an interrupted event would leave what it missed.
- **A host action of its own.** One more switch for a step whose reach, the host's images and folders, is the one `host` already covers.
- **flai frees the held port.** Killing a root `docker-proxy` or restarting Docker needs root, and restarting Docker stops every container on the host (ADR-0267).
