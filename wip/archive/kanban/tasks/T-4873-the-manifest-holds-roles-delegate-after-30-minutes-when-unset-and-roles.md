---
id: T-4873
type: task
nature: feature
title: The manifest holds roles.delegate.after, 30 minutes when unset, and roles.delegate.schedule, every hour when unset
status: done
parent: S-1134
owner: alex
created: 2027-01-01T01:48:45Z
updated: 2027-01-01T02:13:54Z
transitions:
  - to: ready
    at: 2027-01-01T02:02:05Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T02:02:05Z
    by: system-flow
  - to: done
    at: 2027-01-01T02:13:54Z
    by: system-flow
stream: S-1134
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings_test.go, flai/cmd/manifest.go, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai-reference.md]
usage:
  source: log
  seconds: 709
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 512
      output: 21225
      cache_read: 2055675
      cache_write: 186463
      cost: 1.8946
---
# T-4873 The manifest holds roles.delegate.after, 30 minutes when unset, and roles.delegate.schedule, every hour when unset

## Work

Give the delegate's two times their settings, as ADR-0433 section 2 says. It waits for no other task: it changes the manifest alone.

- `roles.delegate.after` is a Go duration, 30 minutes when unset. `0` means no wait. It is read for the delegate alone: `roles.<name>.after` for any other role is an error that says so.
- `roles.delegate.schedule` is the schedule every role has, and reads as every hour when unset, for this role alone.
- `roles.delegate.agent` is `roles.<name>.agent` as it is today. The merger's agent is set the same way, so the delegate gets no entry in `builtinAgents`.

`flai manifest set` reads and writes `after`. `RoleSettingValues` lists it for the delegate, after the schedule, with its default and its meaning in words, so that the settings page shows it with no change to the dashboard. The schedule's entry for the delegate shows the hourly default.

Add a row for `roles.delegate.after` to `docs/operators/settings.md` in the same commit, since the settings-index test fails on a key with no row, and say there what the delegate's schedule defaults to. Add both to the manifest design. Regenerate the reference when a command's help changes.

## Done when

- Tests cover each setting set, unset, and written with `flai manifest set`, and both listed among the delegate's settings with their defaults.
- Failure cases are covered: an `after` that is no duration, a negative one, one on another role, and a schedule that does not parse. Each is refused and the manifest is left as it was.
- A manifest with no `roles.delegate` loads as before, and another role's unset schedule still means none.
- `flai test` passes on the paths, the settings index among them.

## Notes
