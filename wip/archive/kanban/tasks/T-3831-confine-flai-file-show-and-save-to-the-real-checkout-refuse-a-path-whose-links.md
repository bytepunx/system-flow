---
id: T-3831
type: task
nature: improvement
title: "Confine flai file show and save to the real checkout: refuse a path whose links lead out of it"
status: done
parent: S-0903
owner: alex
created: 2026-12-09T05:05:05Z
updated: 2026-12-09T05:31:32Z
transitions:
  - to: ready
    at: 2026-12-09T05:11:08Z
    by: agent-S-0903
  - to: in-progress
    at: 2026-12-09T05:11:08Z
    by: agent-S-0903
  - to: done
    at: 2026-12-09T05:31:32Z
    by: agent-S-0903
stream: S-0903
tags: [flai, security]
touches: [flai/internal/docedit/confine.go, flai/internal/docedit/confine_test.go, flai/internal/docedit/file.go, flai/internal/docedit/file_test.go]
usage:
  source: log
  seconds: 1224
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 27
      output: 4613
      cache_read: 3437584
      cache_write: 49847
      cost: 1.1787
---
# T-3831 Confine flai file show and save to the real checkout: refuse a path whose links lead out of it

## Work

Fix the cause I-0392 names in `flai/internal/docedit/file.go`. `FileReach` confines the path by its string alone. `locateFile` then takes the first root where `os.Stat` finds a regular file, and `readText` reads it, so both follow a link. A link under the design or docs folder, committed on an agent's branch or in an imported repository (ADR-0035, ADR-0045), is read and saved over through `file.get` and `file.save`.

Proposed fix, after `hostapi/docs.go` (`EvalSymlinks`, then a prefix check on the real root) and ADR-0300's log read:

- Add `confine.go` with one helper, such as `confined(root, abs, clean string) error`. It resolves `abs` with `filepath.EvalSymlinks` and `root` the same way. It refuses, naming `clean`, a real path that is not under the real root. A link that stays inside the checkout is still reached.
- For a path that does not exist yet, the helper resolves the deepest folder of it that does exist. `createFile` and `MkdirAll` would otherwise create the file through a linked folder outside the checkout.
- Call it in `locateFile` for the file it finds in each root, and for the absent file it places when `create` is set. A link that leads out is refused with exit 1, as `FileReach`'s refusals are, and is never skipped over to the next root.
- Call it in `writeStylesheet` before it writes the design stylesheet.

Record the fix in the narrative's `## Decisions` as the solution the story's goal asks to propose. Name any change you make to it there.

This task waits for no other: it writes the helper the next task uses.

## Done when

- `flai file show` and `flai file save` refuse a file under the design or docs folder that is a link leading out of the checkout, and one under a linked folder that leads out of it, with exit 1 and a reason naming the path.
- A save without `--hash` creates no file through a linked folder that leads out of the checkout.
- A link that stays inside the checkout is still read and saved.
- `confine_test.go` and `file_test.go` reproduce each case with `os.Symlink` in a temporary repository, and failed before the fix.
- `scripts/flai-test.sh` passes for `flai/internal/docedit`.

## Notes

Drafted by the planner from I-0392's Impact and the code at `docedit/file.go` `FileReach`, `locateFile`, `readText`, and `writeStylesheet`.
