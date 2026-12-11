---
id: ADR-0367
title: "A harness is a named entry a project keeps on the host, with a type, an enabled flag, and its type's settings, keyed by name where entries were keyed by type, and every project lists Claude Code (Default), which reads the host-wide claude-code entry until the project sets its own"
status: accepted
date: 2026-12-11
supersedes: []
superseded_by: []
refines: [ADR-0261]
---

# ADR-0367 A harness is a named entry a project keeps on the host, with a type, an enabled flag, and its type's settings, keyed by name where entries were keyed by type, and every project lists Claude Code (Default), which reads the host-wide claude-code entry until the project sets its own

## Context

A harness today is an adapter type, `claude-code`, `command`, `container`, or `opencode`, and the host configuration keeps one entry of settings per type: `agent.harnesses.<type>` host-wide and `agent.projects.<root>.harnesses.<type>` per project ([ADR-0261](0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)). So a project cannot hold two differently configured Claude Code harnesses, give one a name, turn one off, or copy one. The dashboard's Harnesses page and the agents that name a harness need a harness to be a thing the operator names.

## Decision

A harness is a named entry the project owns on the host: a name the operator gives, the adapter type it runs, an enabled flag, and the settings its type takes. Every project lists the machine-level default as `Claude Code (Default)`.

### 1. Where a harness is kept

The maps stay where ADR-0261 put them, keyed by the harness's name: `agent.projects.<root>.harnesses.<name>` for a project's own, and `agent.harnesses.<name>` host-wide. Each entry gains two keys beside the settings it had:

- `type`, the adapter it runs: `claude-code`, `command`, `container`, or `opencode`. An entry without `type` runs the adapter its name names. So a configuration an older flai wrote, keyed by type, loads unchanged and reads as harnesses of the same names and types. An entry with neither a `type` nor a name that is an adapter is refused when the configuration loads, naming the key that fixes it.
- `enabled`, absent or `true` for on, `false` for off. Nothing is written for on.

A harness's name is 1 to 64 characters, with no control character, no leading or trailing space, and no leading `-`. Spaces and capitals are taken, such as `Claude Code (fast)`. The settings a type takes are checked by the type, not by the name: only a harness of type `container` takes images, a network, and a login.

### 2. `Claude Code (Default)`

Every project lists `Claude Code (Default)`, of type `claude-code`, enabled, without any command run. Its values are the host-wide `agent.harnesses.claude-code` entry, the machine-level default that `flai serve agent harness claude-code --all-projects` has always written, until the project sets an entry of that name. Then the project's entry replaces the host-wide one whole, as ADR-0261 has a project's entry replace the host-wide entry of its harness. Removing it is refused; it can be changed, cloned, and disabled.

The project's list is `Claude Code (Default)` first, then the other entries by name: the host-wide entries but `claude-code`, which is the default's, and the project's own, each replacing a host-wide entry of the same name whole.

### 3. What a start reads

An agent names a harness by its type, as before: a story whose agent names `claude-code` starts on the settings of the project's entry named `claude-code` where it sets one, else of the project's `Claude Code (Default)` where it sets that, else of the host-wide `claude-code`. So changing the default for a project changes what its claude-code agents run with. An agent naming a harness by its name, and what a start on a disabled harness does, are decided apart from this record.

### 4. The commands and the host API

`flai serve agent harness <name>`, for the project in the working directory or `--project <root>`, adds a harness with `--add --type <type>`, clones one under a new name with every setting, its type, and its enabled flag copied with `--clone <new name>`, enables it with `--enable`, disables it with `--disable`, and removes the project's entry with `--remove`. They refuse a name already in the project's list, a type no adapter has, the removal of `Claude Code (Default)`, and the removal of a harness the project only reads from the host-wide settings. Each is the project's own: `--all-projects` is refused with them. The settings flags change a named harness as they change one named by its type; `Claude Code (Default)` with `--all-projects` writes the host-wide `claude-code` entry.

The host API's `settings.get` lists the project's harnesses, each with its name, type, enabled flag, where it comes from, and its settings, beside the map by type it gave before. `settings.harness` makes the same changes the command makes, with `add` and `type`, `clone`, `enabled`, and `remove`, under the `settings` host action as before.

## Consequences

- A project can hold several harnesses of one type, each with its own program, arguments, and folders, and turn one off without losing its settings.
- Nothing is migrated: an older configuration reads as before, and a project lists its type-keyed entries under their type names beside `Claude Code (Default)`.
- The settings index gains `type` and `enabled` under `agent.harnesses.<name>` and `agent.projects.<name>.harnesses.<name>`.

## Alternatives considered

- **A new map of named harnesses beside the type-keyed one.** It would keep two places for one setting, and an older entry would have to be moved or read twice.
- **Migrate every type-keyed entry to a name such as `Claude Code (Default)` on load.** The configuration would change under an older flai still running on the host, and the dashboard's map by type would lose its entries.
- **Keep harnesses in `system-flow.yaml`.** A program path and its arguments are facts about the host, as ADR-0261 found.
- **Subcommands such as `flai serve agent harness add`.** A harness may be named `add`; flags on the one command leave every name free.
