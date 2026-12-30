---
id: T-4702
type: task
nature: remediation
title: flai check advises on each agent block of the manifest and of an open story that holds an option its harness refuses
status: backlog
parent: S-1091
owner: alex
created: 2026-12-30T12:38:03Z
updated: 2026-12-30T12:38:03Z
transitions: []
stream: S-1091
tags: [cli]
touches: [flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go]
after: [T-4699]
---
# T-4702 flai check advises on each agent block of the manifest and of an open story that holds an option its harness refuses

## Work

Waits for T-4699, whose function it calls. `HostChecks` in `flai/internal/check/hostchecks.go` already reads the host's harnesses for `agent.harness`. Add beside it, under one new rule:

- a finding for each refused option of the manifest's agent blocks (`Manifest.KeyedAgents`) and the roles under them, on `system-flow.yaml`, naming the key;
- a finding for each refused option of an open story's own agent block, on the story's file, naming the story and `flai edit <S-nnnn> --role-config <role>.<key>=`, which removes it. A done, cancelled, or archived story is history and is left alone.

Both are warnings that `--strict` passes over, marked `unchecked` as the host's other findings are: what a harness name resolves to is the host's, so CI and another host must not fail (ADR-0372 §1). A check scoped to a story then leaves out another story's finding, and a close-out records no issue for it.

List the open stories through one function that `flai serve`'s thread can call too, so that the check and the thread name the same stories.

## Done when

- Tests cover a refused role option in the manifest's default agent and in `planning.agent`, and in a story in backlog, ready, and in progress, each named with its key.
- Tests cover a done and an archived story with the refused block, a story whose harness is `none`, a harness that does not resolve, and a host configuration that cannot be read. None of them gives the new finding.
- A test holds that `--strict` passes over it, and that a check scoped to one story shows its own finding and not another's.
- `flai check --strict` on this repository reports no new error.

## Notes
