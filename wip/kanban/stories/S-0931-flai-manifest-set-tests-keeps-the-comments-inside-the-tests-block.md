---
id: S-0931
type: story
nature: remediation
title: flai manifest set tests keeps the comments inside the tests block
status: backlog
owner: alex
created: 2026-12-11T02:43:41Z
updated: 2026-12-11T02:49:48Z
transitions: []
tags: []
topics: [tooling]
touches: [flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/cmd/manifest.go, docs/users/flai-reference.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1m
    by: alex
    at: 2026-12-11T02:43:41Z
finalized:
  by: alex
  at: 2026-12-11T02:49:48Z
---
# S-0931 flai manifest set tests keeps the comments inside the tests block

## Goal

`flai manifest set tests=<json>` keeps the comments inside the `tests` block of `system-flow.yaml`, as its help says it does. Today it keeps only the comment on the `tests:` line and deletes the rest without a warning, so a project loses the notes that say why a tier is set up as it is.

## Acceptance criteria
- [ ] Setting `tests` to the tiers the manifest already declares keeps every comment in the block: after a value, on a line of its own inside a tier, and on a line of its own between tiers
- [ ] Changing, adding, or reordering tiers keeps the comments of every tier whose name is still in the list, with that tier; removing a tier removes only its own comments
- [ ] Setting a tier's field keeps the comment on that field's line, and the manifest reads back as the value given
- [ ] A test in `flai/internal/manifest/settings_test.go` covers each case above, and the first case fails on the code before the fix
- [ ] The help of `flai manifest set` and `docs/users/flai-reference.md` say what the command does with comments, including those of a removed tier

## Tasks

## Notes

Found in kluster, recorded there as I-0005. kluster's S-0011 only avoids it, with a rule to edit the block by hand that is to be removed once a flai release carries this fix.

### Reproduction

Run on 2026-12-10 with flai 1.115.59 (6f03c5056), on a scratch copy of kluster's `system-flow.yaml`: `flai manifest set tests=<json>`, with the six tiers already declared as the value. It exited 0 and dropped all five comments inside the list: four after a tier's name, and one commented-out field, `# parallel: true`, on a line of its own. It also took the quotes off some list entries, such as `"go.work"`, which changes no value and is not part of this story.

### Cause

Read in the source:

- `testsLines` (`flai/internal/manifest/settings.go`) writes the list from its parsed `[]TestTier`, which holds no comments.
- A write's `render` is given only the key's own line, `old`, not the block it replaces. So the fix needs the old block's lines, or an edit of the parsed YAML's nodes, as well as a change to `testsLines`.
- `TestEditSettingsWritesTests` expects a list to be replaced whole. Its example has a comment only on the `tests:` line, which is still kept, so it need not change for that.

### Left out

The renderer of the `kluster:` block's component list, just above `testsLines`, is written the same way and by reading drops comments too. It was not run. Fix it here if the same change covers it; otherwise it is an issue of its own.

Touches, from reading only: `settings.go` and `settings_test.go` for the fix, `flai/cmd/manifest.go` for the help, and `docs/users/flai-reference.md`, which repeats the help.
