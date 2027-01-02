---
id: T-4949
type: task
nature: feature
title: flai says which settings under roles.delegate a story's branch changes
status: done
parent: S-1137
owner: alex
created: 2027-01-01T09:11:37Z
updated: 2027-01-01T15:26:28Z
transitions:
  - to: ready
    at: 2027-01-01T15:11:12Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T15:11:13Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T15:26:28Z
    by: agent-S-1137
stream: S-1137
tags: [cli]
touches: [flai/internal/manifest/delegate_settings.go, flai/internal/manifest/delegate_settings_test.go, flai/internal/storygit/delegate_settings.go, flai/internal/storygit/delegate_settings_test.go, flai/internal/threads/decide_forms.go, flai/internal/threads/decide_forms_test.go, flai/internal/threads/decide_prompt_test.go]
usage:
  source: log
  seconds: 915
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 228
      output: 18779
      cache_read: 1310189
      cache_write: 217701
      cost: 1.8641
---
# T-4949 flai says which settings under roles.delegate a story's branch changes

## Work

The operator alone accepts a story whose branch changes anything under `roles.delegate` in `system-flow.yaml` (TH-1835). That file is no protected path, so no rule sees such a change today. Give flai one function that does, for the request, the acceptance, and the enqueue to share. Nothing calls it yet.

**The comparison**, in `flai/internal/manifest/delegate_settings.go`, takes two versions of the manifest and returns the keys under `roles.delegate` that differ, each written out, such as `roles.delegate.permissions.spend`, sorted.

- It compares what the two files say, and not what flai makes of it. A key added, changed, or removed counts, and so does `design: true`, although an absent class reads as on. So does a key flai does not know.
- It compares parsed values, so that an alias or a merge key that brings in another value from elsewhere in the file counts. A comment, the order of keys, and the layout do not.
- A block added or removed whole is named key by key. An empty one is named `roles.delegate`.

**The read**, in `flai/internal/storygit/delegate_settings.go`, takes a story and the commit that is to land. It reads the file there and at the merge base with main, as `StoryDiff` does, so that a setting the operator changed on main since is no change of the branch's. A branch that does not change the file costs no more than that answer.

**When in doubt, it is a change.** A file the branch deletes or renames away removes every key. A version that does not parse, or that git cannot show, is an error that says which version and why, and never "nothing changed". The callers hold the story on it.

## Done when

- Tests find the key named for a branch that changes one, one that adds one, and one that removes one: a class, the schedule, the wait, and a key of `agent`.
- A test finds nothing for a branch that changes only other settings of the file, `roles.assistant` among them, and nothing for one that only moves the block, comments it, or reorders it.
- A test changes the value behind an alias the block uses, and finds the key.
- Tests cover the whole block added and removed, an empty block, the file deleted, and the file renamed.
- In a repository with real git, a test finds nothing where main changed a key and the branch did not, before the branch is rebased and after it.
- Failure cases are covered: a version that is not valid YAML, on either side, a commit that does not exist, and a git that fails. Each returns an error.
- `flai test` passes on the paths.

## Notes
