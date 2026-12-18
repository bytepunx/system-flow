---
id: T-4279
type: task
nature: remediation
title: lookBehind asks for a rebase and resolve only when the gate would send back a tier or main changed a path the branch changes, and the asked line names those paths
status: done
parent: S-1010
owner: alex
created: 2026-12-18T00:07:53Z
updated: 2026-12-18T01:15:23Z
transitions:
  - to: ready
    at: 2026-12-18T01:03:17Z
    by: agent-S-1010
  - to: in-progress
    at: 2026-12-18T01:03:17Z
    by: agent-S-1010
  - to: done
    at: 2026-12-18T01:15:23Z
    by: agent-S-1010
stream: S-1010
tags: [cli]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go]
after: [T-4278]
usage:
  source: log
  seconds: 726
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 45
      output: 13756
      cache_read: 3741010
      cache_write: 177153
      cost: 2.1307
---
# T-4279 lookBehind asks for a rebase and resolve only when the gate would send back a tier or main changed a path the branch changes, and the asked line names those paths

## Work

Narrow the trigger in `flai/internal/serve/autoresolve.go` to what the acceptance's gate counts (criteria 1 to 3).

- In `behindMain`, replace "any path of main's outside `wip/`" with the shared function T-4278 exports. A story is behind when the overlapping paths send back a tier, as the preview's `verify_behind_main` would at main's head. It is also behind when a path main brought in is one the story's branch changes, since its rebase could then stop. The `wip/` rule of the sync step goes with it, since the shared function leaves out flai's folders unless the branch changes them.
- Keep everything else `lookBehind` does: once per story per main head, and the skips for a running job, a waiting or held request, the merge queue, an open thread, no worktree, a rebase waiting, and an upgrade's drain.
- In `askBehind`, make the journal's `asked` detail name the paths that made the request, the overlapping ones or those the branch also changes, shortened as now with `workitem.Shorten`.
- Rewrite the file's header comment and `lookBehind`'s doc comment, which state the old rule, to the new one.
- In `autoresolve_test.go`, give the `behindGit` fake the git calls the shared function makes. Add a test in which main gains only a digest entry, only an issue file, or only a Go package the story neither changes nor imports, and the story is not asked for. Keep `TestAReviewStoryBehindMainIsAskedForItsRebaseAndResolveOncePerMainHead` asking once for a path in the change set, with its detail naming that path.

It waits for T-4278 because it calls the function that task exports.

## Done when

- `lookBehind` asks only when the shared function reports tiers sent back or a path the branch changes, and the `asked` line names those paths.
- The new test covers the three cases that are not asked for, and the existing auto-resolve tests pass, with their expected detail updated.
- `flai test flai/internal/serve/autoresolve.go flai/internal/serve/autoresolve_test.go` passes.

## Notes
