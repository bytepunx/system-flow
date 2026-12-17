---
id: T-4208
type: task
nature: improvement
title: Add flai host prune, which lists and removes old flaiover images, unused agent images, and finished stories' agent cache folders
status: done
parent: S-0983
owner: alex
created: 2026-12-17T08:36:48Z
updated: 2026-12-17T16:47:24Z
transitions:
  - to: ready
    at: 2026-12-17T16:16:59Z
    by: agent-S-0983
  - to: in-progress
    at: 2026-12-17T16:17:00Z
    by: agent-S-0983
  - to: done
    at: 2026-12-17T16:47:24Z
    by: agent-S-0983
stream: S-0983
tags: [cli]
touches: [flai/cmd/host.go, flai/cmd/host_prune.go, flai/cmd/host_prune_test.go, flai/internal/agentimage/prune.go, flai/internal/agentimage/prune_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4207]
usage:
  source: log
  seconds: 1824
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 115
      output: 43535
      cache_read: 6674677
      cache_write: 291166
      cost: 3.8896
---
# T-4208 Add flai host prune, which lists and removes old flaiover images, unused agent images, and finished stories' agent cache folders

## Work

Build the command T-4207's ADR decides, proposed as `flai host prune` with `--dry-run` and `--json`. It waits for T-4207, whose ADR names what may go and what must stay.

- `flai/internal/agentimage/prune.go`: the `flai-agent-*` images no served project's agent needs, from what `Needed` and `For` give, less those a container runs.
- `flai/cmd/host_prune.go`, added to `flai host` in `flai/cmd/host.go`:
  - The flaiover images other than the one `serve/dashboard-container.json` records as running and the one the upgrade keeps for its restore.
  - Each served project's `.flai-cache/agents/<S-nnnn>` (`harness.ContainerCache`) whose story is done, cancelled, or archived and that no container runs.
  - `--dry-run` lists them with their sizes and removes nothing. Without it, flai removes them with `docker image rm` and the folder removal and reports what it removed. `--json` gives both as data.
- Tests with a faked docker runner: an image a container runs is kept, the restore image is kept, the image an agent needs is kept, the folder of a story in progress is kept, and the rest are listed and removed. They reproduce I-0495's instance, the images and folder the runbooks remove by hand.
- Run `make flai-reference` so that `docs/users/flai-reference.md` and the flag table in `docs/operators/settings.md` name the command and its flags.

## Done when

- `flai host prune --dry-run` lists what would go and removes nothing, and `flai host prune` removes exactly that, as the tests show.
- `flai test` passes on the changed paths, `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` among them.

## Notes
