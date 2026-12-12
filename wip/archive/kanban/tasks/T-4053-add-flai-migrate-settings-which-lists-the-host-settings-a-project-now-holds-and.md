---
id: T-4053
type: task
nature: feature
title: Add flai migrate settings, which lists the host settings a project now holds and writes one into each served project's manifest, with --dry-run
status: done
parent: S-0957
owner: alex
created: 2026-12-12T00:24:03Z
updated: 2026-12-12T08:55:09Z
transitions:
  - to: ready
    at: 2026-12-12T08:41:18Z
    by: agent-S-0957
  - to: in-progress
    at: 2026-12-12T08:41:19Z
    by: agent-S-0957
  - to: done
    at: 2026-12-12T08:55:09Z
    by: agent-S-0957
stream: S-0957
tags: [cli]
touches: [flai/cmd/migrate.go, flai/cmd/migrate_settings.go, flai/cmd/migrate_settings_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4050]
usage:
  source: log
  seconds: 830
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 106
      output: 37278
      cache_read: 5309968
      cache_write: 251100
      cost: 3.3747
---
# T-4053 Add flai migrate settings, which lists the host settings a project now holds and writes one into each served project's manifest, with --dry-run

## Work

Add `flai migrate settings [<key>] [--dry-run] [--json]` beside `flai migrate ids`, in `flai/cmd/migrate_settings.go`, registered in `flai/cmd/migrate.go`, on T-4050's registry and plan.

- With no key it lists each setting of the registry: the host's value, or unset, and each served project's root with its own value, or unset.
- With a key it carries out T-4050's plan for that setting. For each project to write, it validates and writes the key as `flai manifest set` does, with `manifest.WriteSettings`, opening the project by its root, and commits `system-flow.yaml` alone in that project's main checkout with a message naming the setting and that it came from the host configuration, whatever the manifest's own autocommit says. It refuses, writing nothing there, a project whose `system-flow.yaml` has uncommitted changes, and goes on with the rest. It names each project it wrote, with the commit, each it left because it sets its own value, each with nothing to do, and each refused with the reason, and exits non-zero when any was refused. An unknown key is refused with the keys the registry holds.
- `--dry-run` names every write it would make and changes nothing.
- It leaves the host's value as it is: the host setting stays the fallback default.

Run `make flai-reference` so that `docs/users/flai-reference.md` and the flag table in `docs/operators/settings.md` list the command and its flags. `flai serve checks move` (`flai/cmd/serve_checks.go`) is the pattern; change it not.

It waits for T-4050, whose registry and plan it runs.

## Done when

Tests on temporary projects cover the listing, a run that writes and commits one project and leaves one that sets its own value, a refused project with uncommitted changes, `--dry-run` changing nothing, and an unknown key. `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` pass, and the Go tiers pass under `flai test` on the files.

## Notes
