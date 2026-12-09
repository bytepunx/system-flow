---
id: T-3889
type: task
nature: improvement
title: Say in the manifest design, the user guide, and the settings index that a sync installs a sub-project whose install paths main changed
status: done
parent: S-0914
owner: alex
created: 2026-12-09T05:08:11Z
updated: 2026-12-09T16:26:17Z
transitions:
  - to: ready
    at: 2026-12-09T16:06:01Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T16:07:29Z
    by: agent-S-0914
  - to: done
    at: 2026-12-09T16:26:17Z
    by: agent-S-0914
stream: S-0914
tags: [flai, docs]
touches: [design/system/project-manifest.md, docs/users/flai.md, docs/operators/settings.md]
after: [T-3882]
usage:
  source: log
  seconds: 1110
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 66
      output: 511
      cache_read: 2898236
      cache_write: 71967
      cost: 1.1692
---
# T-3889 Say in the manifest design, the user guide, and the settings index that a sync installs a sub-project whose install paths main changed

## Work

Describe the rule T-3882's ADR records, in the present tense, linking the ADR.

- `design/system/project-manifest.md`: extend the `projects[].install` bullet so that it says `flai stream sync` and `flai task done`'s sync run the command in the story's worktree when the rebase brings in a matching path, beside `flai accept` in the main checkout.
- `docs/users/flai.md`: under Story branches, add a bullet after "The lint fix" that says what a sync installs, when, where, what a failure prints, and `installs` in `--json`. Under Accept and release, make the install paragraph name the sync too, in one sentence that links the bullet.
- `docs/operators/settings.md`: make the `projects[].install.command` and `projects[].install.paths` rows say that a sync runs it too.

Waits for T-3882 alone: the ADR fixes the behaviour and the `installs` key, so this runs beside T-3884 and T-3886, whose files it does not share.

## Done when

- The three documents describe the sync's install and link the ADR.
- The markdown lint and `flai test` on the changed paths pass, `settings-index` among them.

## Notes

Each document gets its own sentence or bullet, so no line lists which stories have landed.
