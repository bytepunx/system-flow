---
id: ADR-0371
title: "flai migrate settings copies a host setting that a project now holds into each served project's manifest, one commit of system-flow.yaml per project, leaving a project's own value alone, and the host setting stays the fallback default until a later major release retires it"
status: accepted
date: 2026-12-12
supersedes: []
superseded_by: []
refines: [ADR-0108, ADR-0368]
topics: [cli, manifest, settings]
---

# ADR-0371 flai migrate settings copies a host setting that a project now holds into each served project's manifest, one commit of system-flow.yaml per project, leaving a project's own value alone, and the host setting stays the fallback default until a later major release retires it

## Context

[ADR-0108](0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md) §3 made `agent.auto_restarts` a host setting, set with `flai serve agent set --auto-restarts N`. [ADR-0368](0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md) gave each project's manifest its own `agent.auto_restarts`. `flai serve` reads the project's value first, then the host's, then 2. ADR-0368 §5 left two things to S-0957: moving the host's value into each project's manifest, and retiring the host setting.

A host that sets the value today applies it to every project it serves. After S-0950 those projects still get it, but only through the fallback. Until each project holds its own value, the host key cannot be removed without changing how some project restarts its agents.

Precedents:

- `flai serve checks move` ([ADR-0341](0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md) part 4) copies a host value into the places a project owns, and only when the operator runs it. ADR-0341 rejected moving it automatically (option 2B).
- The dashboard writes the manifest through the code `flai manifest set` runs ([ADR-0101](0101-with-the-settings-host-action-on-the-dashboard-edits-the-strategic-agents.md)).
- `flai guard` refuses host-configuration writes to every sub-agent and every session `flai serve` started ([ADR-0220](0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)).
- A breaking change gets its own story ([ADR-0078](0078-an-accepted-epic-contributes-no-release-bump-of-its-own-its-stories-carry-theirs.md)).

`agent.auto_restarts` will not be the last host setting to move into the project, so the tool is general.

## Decision

`flai migrate settings` copies each host setting that a project now holds into the manifest of every served project that does not set it yet. It makes one commit of `system-flow.yaml` per project and leaves a project's own value alone. The host setting stays the fallback default until a later major release retires it.

1. **The listing.** `flai migrate settings` with no key lists every host setting that a project now holds. For each one it shows the host's value, or unset, and each served project's own value, or unset. The served projects are the registered projects and the projects under the host's import folders, each listed once, as `flai serve` serves them.
2. **The migration.** `flai migrate settings <key>` writes the host's value into the manifest of each served project that does not set the key.
   - It writes through the code `flai manifest set` runs, `manifest.WriteSettings`.
   - It commits `system-flow.yaml` alone in that project's main checkout, whatever the manifest's `autocommit` says. The commit message names the setting and says the value came from the host configuration.
   - A project that sets its own value is left alone and named.
   - When the host does not set the key, nothing is written: every project already falls back to the same default.
   - A project is refused and named when its `system-flow.yaml` has uncommitted changes or its manifest does not parse. Nothing is written there, and the other projects go on. The command exits non-zero when any project was refused.
   - An unknown key is refused, and the refusal names the registry's keys.
   - `--dry-run` names every write and commit it would make and changes nothing.
   - It never changes the host's value.
3. **The registry.** flai keeps one entry for each setting that moved from the host to the project. An entry holds the setting's dotted key, which is the same on both sides, a reader of the host's value, and a reader of the project's value. The next setting to move is one more entry, not a new command. The first entry is `agent.auto_restarts`.
4. **The host stays the fallback.** After the migration the host setting keeps working as the fallback default, by ADR-0368 §2's precedence: the project's value, then the host's, then 2. A project that unsets its value later falls back to the host's again.
5. **Retirement.** This release keeps the host key as the fallback, so it is a minor release. A later major release retires the host key `agent.auto_restarts` and its `flai serve agent set --auto-restarts` flag. That happens once `flai migrate settings` lists no served project without its own value of the key. That release is its own story against the cli component, because a breaking change gets its own story (ADR-0078). This part is the recommendation the planner and the orchestrator gave on TH-1467, and it is waiting for the operator's answer there. If the operator confirms it on TH-1467, it stands. If the operator answers differently, for example by keeping the host fallback for good, a new ADR records that answer and supersedes this part.
6. **The guard.** `flai guard` refuses `flai migrate settings <key>` without `--dry-run`, in any form a shell line takes, to every sub-agent and every session `flai serve` started, as ADR-0220 refuses host writes. The command writes and commits the manifest of every served project, outside the agent's own story. The listing, `--dry-run`, and help are allowed. A sub-agent is still refused every `flai migrate` form by [ADR-0060](0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md)'s rule for any flai command its reads do not list. The operator runs the migration in their own shell.

## Consequences

- An operator moves a host value into every served project with one command and reviews one commit per project.
- After the migration, each project's restart limit is in its own repository and travels with its clone.
- Hosts that never run the migration keep working: the host value is still read as the fallback.
- Until the major release, the limit can be set in two places. The Story agent page and the restart thread say which value is in effect (ADR-0368 §3).
- Each later setting that moves from the host to the project adds one registry entry and reuses the listing, the migration, the guard, and the commit.
- A served agent cannot run the migration. It reports the need in its final message or on a thread, and the operator runs it.

## Alternatives considered

- **Migrate automatically when flai is upgraded or `flai serve` starts.** That would write and commit in every project without the operator. Rejected, as ADR-0341 rejected option 2B.
- **Drop the host key now, with a major bump.** That breaks every host that sets it, before any project holds its own value.
- **A tool per setting, like `flai serve checks move`.** Each later move would need a new command and its own guard rule. The registry makes each move one entry.
- **Write the manifests without committing.** That leaves each project's main checkout dirty, and the story's criterion asks for a reviewable commit per project.
- **Keep the host fallback for good, with no major release.** This is the alternative on TH-1467. It keeps two places for the limit indefinitely. It stays open until the operator answers there (part 5).
