---
id: T-4879
type: task
nature: feature
title: "The manifest holds the nine classes as roles.delegate.permissions.<class>, each on when absent for the delegate alone, and flai manifest set reads and writes them"
status: done
parent: S-1135
owner: alex
created: 2027-01-01T01:54:20Z
updated: 2027-01-01T08:49:29Z
transitions:
  - to: ready
    at: 2027-01-01T08:34:00Z
    by: agent-S-1135
  - to: in-progress
    at: 2027-01-01T08:34:00Z
    by: agent-S-1135
  - to: done
    at: 2027-01-01T08:49:29Z
    by: agent-S-1135
stream: S-1135
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/check/roles_test.go, flai/cmd/manifest.go, flai/cmd/manifest_test.go, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai-reference.md, flai/cmd/settings_doc_test.go, flai/internal/check/check_layout.go, flai/internal/manifest/delegate_classes_test.go]
usage:
  source: log
  seconds: 929
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2959
      output: 25627
      cache_read: 2018282
      cache_write: 200763
      cost: 2.2196
    - model: claude-sonnet-5-6
      input: 60
      output: 37510
      cache_read: 2157271
      cache_write: 295015
      cost: 1.3285
---
# T-4879 The manifest holds the nine classes as roles.delegate.permissions.<class>, each on when absent for the delegate alone, and flai manifest set reads and writes them

## Work

Give the delegate's nine classes their settings, as ADR-0433 section 4 lists them: `design`, `scope`, `waivers`, `protected_paths`, `figures`, `spend`, `host`, `outside`, and `routine`. It waits for no other task: every other task reads the list and the answers this one gives.

- **The list.** One exported list in `manifest_roles.go` holds the classes in the ADR's order, and each one's words on what it covers come from the ADR's table. Every later task takes them from there.
- **On when absent.** One exported method of the manifest says whether the delegate decides a class: on when the key is absent, off when it is `false`. flai has to tell an absent key from one written `false`, which today's plain booleans do not. No other permission changes: absent still reads as off for every other role and for the orchestrator.
- **A value it cannot read is never on.** A class written by hand as anything but `true` or `false`, an empty value included, reads as off, and `flai check` reports it as `manifest.roles`.
- **A key in the wrong place.** A class under another role's permissions, or under `orchestration.permissions`, is an error that says only the delegate has it. A key under `roles.delegate.permissions` that is no class is an error that lists the nine.
- **Writing.** `flai manifest set roles.delegate.permissions.<class>=false` writes the key. `true` removes it, since absent says the same, as an agent's `enabled` does. `--unset` removes it too. A key that is no class, and a value that is neither `true` nor `false`, are refused with the nine classes, or the two values, to choose from, and nothing is written.
- **Reading.** `RoleSettingValues` lists the nine for the delegate, after its agent, schedule, and wait, each with its default `true` and what it covers. The dashboard draws them from there.
- **No false advice.** `flai check` warns today of a permission that is on with no entry in the role's file. The classes have no such entry, so it must not warn of them.

Add a row for each new key to `docs/operators/settings.md` in the same commit, since the settings-index test fails on a key with no row. Describe the classes in the manifest's design. Regenerate the reference for the command's help.

## Done when

- Tests cover each of the nine: absent, `true`, and `false`, set and unset with `flai manifest set`, and listed among the delegate's settings with its default and its words.
- A test shows that an absent permission of the orchestrator, of the assistant, and of a role a project defines still reads as off.
- Failure cases are covered: a class that is not in the list, a value that is neither `true` nor `false`, a class under another role and under `orchestration.permissions`, and an existing permission such as `publish` set on the delegate. Each is refused with what to choose from, and the manifest is left as it was.
- A class written by hand with an unreadable or an empty value reads as off, and `flai check` names its key and line.
- A manifest with no `roles.delegate` loads as before, and `flai check` warns of no class that is on.
- `flai test` passes on the paths, the settings index among them.

## Notes
