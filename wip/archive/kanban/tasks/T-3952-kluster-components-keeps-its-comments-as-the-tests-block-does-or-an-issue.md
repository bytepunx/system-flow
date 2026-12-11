---
id: T-3952
type: task
nature: remediation
title: kluster.components keeps its comments as the tests block does, or an issue records why not
status: done
parent: S-0931
owner: alex
created: 2026-12-11T02:51:29Z
updated: 2026-12-11T03:20:01Z
transitions:
  - to: ready
    at: 2026-12-11T03:09:43Z
    by: agent-S-0931
  - to: in-progress
    at: 2026-12-11T03:09:43Z
    by: agent-S-0931
  - to: done
    at: 2026-12-11T03:20:01Z
    by: agent-S-0931
stream: S-0931
tags: [flai]
touches: [flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go]
after: [T-3951]
usage:
  source: log
  seconds: 618
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 3790
      cache_read: 597656
      cache_write: 29384
      cost: 0.4304
---
# T-3952 kluster.components keeps its comments as the tests block does, or an issue records why not

## Work

The story's Notes, under Left out, say `componentLines` drops the comments inside the `kluster:` block's component list the same way, and ask for it to be fixed here if the same change covers it. It waits for T-3951 because it reuses the old block's lines that T-3951 gives `render`, and its comment merge, in the same two files.

Run `flai manifest set kluster.components=<json>` on a manifest whose component list holds a comment after a value, on a line of its own inside a component, and between components, and see what it drops. When T-3951's merge covers it, keyed by the component's name in place of the tier's, apply it in `componentLines` and add a test in `flai/internal/manifest/settings_test.go` that keeps each comment and drops only a removed component's. When it does not, leave the code as it is and record an issue with `flai issue new`, naming what the fix would need.

Write down in this task's Notes which of the two it did, so that the docs task can say it.

## Done when

- `kluster.components` keeps its comments with a test that covers it, or an issue records why it does not and this task's Notes name the issue.
- `flai test` on `flai/internal/manifest/settings.go` and `flai/internal/manifest/settings_test.go` passes.

## Notes

Fixed: `componentLines` writes through T-3951's `listLines`, so a component keeps its comments as a tier does. `TestEditSettingsKeepsTheCommentsOfKlusterComponents` failed in every case before.
