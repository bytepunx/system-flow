---
id: T-3692
type: task
nature: remediation
title: flai's acceptance preview says whether a rebase and resolve can clear what holds the story
status: done
parent: S-0866
owner: alex
created: 2026-12-02T19:32:00Z
updated: 2026-12-02T19:51:04Z
transitions:
  - to: ready
    at: 2026-12-02T19:35:24Z
    by: agent-S-0866
  - to: in-progress
    at: 2026-12-02T19:35:26Z
    by: agent-S-0866
  - to: done
    at: 2026-12-02T19:51:04Z
    by: agent-S-0866
stream: S-0866
tags: [flai, review]
touches: [flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/cmd/accept_resolve.go, docs/users/flai.md, design/system/flai-cli.md]
usage:
  source: log
  seconds: 938
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 60
      output: 15429
      cache_read: 4888157
      cache_write: 100583
      cost: 1.8942
---
# T-3692 flai's acceptance preview says whether a rebase and resolve can clear what holds the story

## Work

I-0438: the review page offers Rebase and resolve beside any blocker, because flai's acceptance preview says nothing about which blockers a rebase and resolve can clear. Only the orchestrator's path knows the rule, in `resolveVerify.holds` in `flai/cmd/accept_resolve.go` (ADR-0331 §2). That rule says the story has a branch, and its last `flai verify` did not pass at the branch's head or `verify_behind_main` stands.

- Add a field to `preview.Acceptance` in `flai/internal/preview/accept.go`, set on the dry run the dashboard reads through `accept.preview`. For example `resolvable`, true when a rebase and resolve can clear what holds the story. The field names the blocker it would clear: a verify not passed at the head, `verify_behind_main`, or a suite the verify did not run, `verify_suites`.
- Compute the field with the same function the orchestrator's `holds` uses, so the two cannot drift. Move that rule next to the preview if that is cleaner.
- An undone path, unticked criteria, an open question, `dirty_main`, `kluster`, forge blockers, and an uncommitted worktree leave the field false.
- Leave the operator's `flai accept --resolve` as it is: it still refuses only when nothing holds the story. Say so on the plan thread if you would change it.
- Test it in `flai/internal/preview/accept_test.go` or `flai/cmd/accept_resolve_test.go`:
  - S-0065's case, an undone path and an unticked criterion, gives false.
  - S-0066's case, kluster checks not ended at the head, gives false.
  - `verify_behind_main`, and a verify that failed at the head, each give true.
- Document the field where `flai accept --dry-run --json` is described: the `docs/users/flai.md` section `## Accept and release`, and `design/system/flai-cli.md`.

The first layer; waits for nothing.

## Done when

- `flai accept S-nnnn --dry-run --json` gives the field, true only for the blockers a rebase and resolve clears.
- The orchestrator's resolve hold and the field come from one function.
- The tests above pass with `flai test` on the changed paths.
- Both documents name the field.

## Notes
