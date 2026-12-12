---
id: ADR-0368
title: "A project's manifest names agent.auto_restarts, which flai serve reads over the host's agent.auto_restarts, now its fallback default, and the dashboard's Story agent page sets it through flai manifest set"
status: accepted
date: 2026-12-12
supersedes: []
superseded_by: []
refines: [ADR-0108]
---

# ADR-0368 A project's manifest names agent.auto_restarts, which flai serve reads over the host's agent.auto_restarts, now its fallback default, and the dashboard's Story agent page sets it through flai manifest set

## Context

ADR-0108 §3 made `agent.auto_restarts` a host setting, kept in `~/.flai/config.json` and set with `flai serve agent set --auto-restarts N`. It is how many times in a row `flai serve` restarts a story's agent that ended with its story in progress, 2 when unset. It is the same for every project the host serves. S-0950 gives the story's agent a dashboard page whose Settings tab sets what changes its behaviour that the manifest holds for it. The manifest held nothing such. On TH-1465 the operator decided that the restart limit belongs to the project: the project's value is authoritative, and the host's stays as a fallback default.

## Decision

A project's `system-flow.yaml` names its own `agent.auto_restarts`, which `flai serve` reads over the host's `agent.auto_restarts`, now the fallback default, and the dashboard's Story agent page sets it through `flai manifest set`.

1. `agent.auto_restarts` is a whole number of 0 or more, beside the project's default agent. `flai manifest set agent.auto_restarts <n>` writes it, `flai manifest unset` removes it, and `flai check` reports a value that is not a whole number of 0 or more. A story's own `agent` block takes no `auto_restarts`: the limit is the project's, not a story's.
2. `flai serve` takes a project's restart limit from the first of these that sets it: the project's manifest `agent.auto_restarts`, as the main checkout holds it; the host's `agent.auto_restarts`; then 2. The thread `flai serve` opens past the limit says which of the three set it.
3. The host API reports, for the project, the limit in effect and where it came from (`project`, `host`, or `default`), so the dashboard shows it without reading the host's configuration.
4. The dashboard's Story agent page sets and unsets the project's value through the host write that runs `flai manifest set`, under the `settings` host action, as the strategic agents' settings are written (ADR-0101).
5. The host setting stays, as the fallback. Moving it into each project's manifest is a migration tool's work (S-0957), and so is retiring it, with the major version bump that would bring.

## Consequences

- A project can turn automatic restarts off, or allow more, without changing any other project on the host.
- Nothing breaks for an existing host: a project that names no value restarts as before.
- Two places now hold the limit. The page and the restart thread say which one is in effect.

## Alternatives considered

- **Keep it host-wide and let the dashboard set it through `settings.agent`.** Rejected by the operator on TH-1465: the project should be authoritative.
- **Move it and drop the host setting at once.** That breaks every host that set it. It is left to the migration tool's story, which carries host values into the manifests first.
