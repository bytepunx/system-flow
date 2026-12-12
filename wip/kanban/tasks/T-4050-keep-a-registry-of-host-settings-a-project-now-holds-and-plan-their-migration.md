---
id: T-4050
type: task
nature: feature
title: Keep a registry of host settings a project now holds and plan their migration per served project
status: done
parent: S-0957
owner: alex
created: 2026-12-12T00:23:40Z
updated: 2026-12-12T08:40:53Z
transitions:
  - to: ready
    at: 2026-12-12T08:28:33Z
    by: agent-S-0957
  - to: in-progress
    at: 2026-12-12T08:28:33Z
    by: agent-S-0957
  - to: done
    at: 2026-12-12T08:40:53Z
    by: agent-S-0957
stream: S-0957
tags: [cli]
touches: [flai/internal/hostmigrate/hostmigrate.go, flai/internal/hostmigrate/hostmigrate_test.go]
usage:
  source: log
  seconds: 734
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 36
      output: 174
      cache_read: 1044978
      cache_write: 79264
      cost: 0.4499
---
# T-4050 Keep a registry of host settings a project now holds and plan their migration per served project

## Work

Add the package `flai/internal/hostmigrate`. It holds a registry of the host settings a project now holds, one entry per setting, and computes what migrating one would do on each served project.

- An entry names the dotted key, the same in `~/.flai/config.json` and in `system-flow.yaml`, a reader of the host's value from `config.Config` (set or unset), and a reader of the project's value from its manifest (set or unset). The first and only entry is `agent.auto_restarts`, read on the host through `AgentStart.AutoRestarts` and in the manifest through the key S-0950 adds.
- The served projects are those `flai serve` serves: the registered ones, `serve.Dir.Projects()`, and the projects under the host's import folders, as `flai/internal/serve/candidates.go` finds them, each once by its root. Read them through those functions; change neither file.
- The plan, per setting and project, is one of: write the host's value; leave it, the project sets its own value (named); nothing to do, the host does not set it, so the project falls back to the same default; or refused, with the reason, such as a manifest that does not parse.
- Adding the next setting is one more entry in the registry and nothing else.

It waits for no task: the command and its tests build on it.

## Done when

Tests cover the registry's `agent.auto_restarts` entry and each outcome of the plan on temporary projects: host set and project unset, project set, host unset, and a project refused. The Go tiers pass under `flai test` on the package.

## Notes
