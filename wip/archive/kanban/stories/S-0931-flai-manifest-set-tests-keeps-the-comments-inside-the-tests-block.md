---
id: S-0931
type: story
nature: remediation
title: flai manifest set tests keeps the comments inside the tests block
status: done
owner: alex
created: 2026-12-11T02:43:41Z
updated: 2026-12-11T03:55:11Z
transitions:
  - to: ready
    at: 2026-12-11T02:53:01Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T02:53:05Z
    by: agent-S-0931
  - to: review
    at: 2026-12-11T03:52:54Z
    by: agent-S-0931
  - to: done
    at: 2026-12-11T03:55:11Z
    by: orchestrator
tags: []
topics: [tooling]
touches: [flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/cmd/manifest.go, docs/users/flai-reference.md, docs/users/flai.md, design/system/project-manifest.md, flai/internal/manifest/settings_list.go, design/issues/I-0465-flai-manifest-set-drops-the-comments-inside-an-agent-block-or-a-command-list-it.md, design/issues/summary.md, design/issues/I-0466-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3594
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 1
      test_runs: 6
      work: 17
  models:
    - model: claude-opus-5-5
      input: 54
      output: 41992
      cache_read: 6621628
      cache_write: 325555
      cost: 4.7688
  strategic:
    - kind: planner
      seconds: 119
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 38
          output: 11956
          cache_read: 2937159
          cache_write: 205417
          cost: 2.47
    - kind: orchestrator
      seconds: 167
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 235
          cache_read: 1132938
          cache_write: 240971
          cost: 0.4725
        - model: claude-sonnet-5-5
          input: 30
          output: 281
          cache_read: 627614
          cache_write: 55236
          cost: 0.5778
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1m
    by: alex
    at: 2026-12-11T02:43:41Z
  value: 2.5
  by: planner-S-0931
  at: 2026-12-11T02:51:13Z
forecast:
  duration: 45m
  delivery: 2026-12-11T03:41:00Z
  basis: flai forecast's 30m (164 s per unit of size times 11) raised by half for a per-tier comment merge across reorder and removal, a render signature change in setKey, and three tasks in sequence
  by: planner-S-0931
  at: 2026-12-11T02:51:13Z
finalized:
  by: alex
  at: 2026-12-11T02:49:48Z
---
# S-0931 flai manifest set tests keeps the comments inside the tests block

## Goal

`flai manifest set tests=<json>` keeps the comments inside the `tests` block of `system-flow.yaml`, as its help says it does. Today it keeps only the comment on the `tests:` line and deletes the rest without a warning, so a project loses the notes that say why a tier is set up as it is.

## Acceptance criteria
- [x] Setting `tests` to the tiers the manifest already declares keeps every comment in the block: after a value, on a line of its own inside a tier, and on a line of its own between tiers
- [x] Changing, adding, or reordering tiers keeps the comments of every tier whose name is still in the list, with that tier; removing a tier removes only its own comments
- [x] Setting a tier's field keeps the comment on that field's line, and the manifest reads back as the value given
- [x] A test in `flai/internal/manifest/settings_test.go` covers each case above, and the first case fails on the code before the fix
- [x] The help of `flai manifest set` and `docs/users/flai-reference.md` say what the command does with comments, including those of a removed tier

## Tasks
- T-3951 flai manifest set tests keeps the comments inside the tests block, with a test of each case
- T-3952 kluster.components keeps its comments as the tests block does, or an issue records why not
- T-3953 The help of flai manifest set and the docs say what it does with comments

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

### Planning

Touches, file by file, no folder:

| Touch | From | Why |
|-------|------|-----|
| `flai/internal/manifest/settings.go` | declared | `setKey`, `testsLines`, and `componentLines` |
| `flai/internal/manifest/settings_test.go` | declared | the tests of criterion 4 |
| `flai/cmd/manifest.go` | declared | the help of `flai manifest set` (criterion 5) |
| `docs/users/flai-reference.md` | declared | generated from the help by `make flai-reference` |
| `docs/users/flai.md` | co-change (40%), design | its `flai manifest set` section says every comment is kept; the documentation convention updates it with the command |
| `design/system/project-manifest.md` | co-change (7%), design | its "How it writes" item says the comments are kept, a replaced line's included |

Left out of the co-change list: `docs/operators/settings.md` (42%), whose flag index `make flai-reference` regenerates but no flag changes; `design/system/flai-cli.md` (35%), which does not describe how `flai manifest set` writes; and `flai/internal/manifest/manifest.go`, since `TestTier` needs no new field.

Figures:

- Forecast 45m, from `flai forecast`'s 30m (164 s per unit of size over 81 done remediation stories, times size 11: 5 criteria, 6 touches), raised by half. The merge has to match tiers by name across reorder and removal and place comments between tiers, `setKey`'s `render` changes signature for every kind, and the three tasks run in sequence. Delivery 2026-12-11T03:41:00Z, `flai forecast`'s delivery moved by the 15 minutes added.
- Cost of delay 2.50 USD a week, as `flai cod` works it from the operator's input of 1m lost per cycle: 1m at 150 USD an hour, one cycle a week. It stands: kluster's S-0011 works around the defect with a rule to edit the block by hand, so a week's delay costs little.

No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: 853c68df5208e409e20a2ac9b45adc75d6312c6c
- At: 2026-12-11T03:55:11Z

Verdict: all five criteria are met at 853c68df5208e409e20a2ac9b45adc75d6312c6c; no defect found; the close-out passed every step at that commit.
- 1: flai/internal/manifest/settings_list.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go
- 2: flai/internal/manifest/settings_list.go, flai/internal/manifest/settings_test.go
- 3: flai/internal/manifest/settings_list.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go
- 4: flai/internal/manifest/settings_test.go
- 5: flai/cmd/manifest.go, docs/users/flai-reference.md, docs/users/flai.md
