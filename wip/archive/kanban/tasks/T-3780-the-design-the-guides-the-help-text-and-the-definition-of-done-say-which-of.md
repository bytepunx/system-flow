---
id: T-3780
type: task
nature: improvement
title: The design, the guides, the help text, and the definition of done say which of main's commits a close-out passes over and which tiers a round runs again
status: done
parent: S-0888
owner: alex
created: 2026-12-08T08:59:20Z
updated: 2026-12-08T10:06:27Z
transitions:
  - to: ready
    at: 2026-12-08T09:58:46Z
    by: agent-S-0888
  - to: in-progress
    at: 2026-12-08T09:58:46Z
    by: agent-S-0888
  - to: done
    at: 2026-12-08T10:06:27Z
    by: agent-S-0888
stream: S-0888
tags: [docs, conventions, template]
touches: [design/system/flai-cli.md, docs/users/flai.md, flai/cmd/verify.go, docs/users/flai-reference.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/system/devex.md, design/system/workflow.md, scripts/README.md, scripts/close-out.sh, template/root/scripts/README.md, template/root/scripts/close-out.sh]
after: [T-3778, T-3779]
usage:
  source: log
  seconds: 461
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1040
      output: 35593
      cache_read: 7469646
      cache_write: 258390
      cost: 3.7761
---
# T-3780 The design, the guides, the help text, and the definition of done say which of main's commits a close-out passes over and which tiers a round runs again

## Work

It waits for T-3778 and T-3779, whose messages and notes the guides quote. Write what the ADR from T-3776 decided, citing it.

- `design/system/flai-cli.md`, § The close-out job: the sync step's pass-over and the reuse across a rebase name flai's folders, and, if T-3779 was built, only the tiers main's paths select run again.
- `docs/users/flai.md`, § Resuming across a clean rebase: the paths left out of main's new paths, which tiers run again, and the example output with the notes as they now read. The sync step's text where it says "outside wip/".
- `flai/cmd/verify.go`: the help text that says "only paths under the wip folder" and "outside the wip folder". Regenerate `docs/users/flai-reference.md` with `make flai-reference`, so `TestReferenceIsCurrent` passes.
- `design/conventions/work-management.md` and `template/root/design/conventions/work-management.md`, the definition of done: the branch may lack commits on the main branch that change only the folders flai writes, `wip/` and the design folder's `digest/`, `analysis/`, and `issues/`, that it does not change. Change the baseline in both, as one story may.
- `template/CHANGELOG.md`: an entry under the unreleased heading for the convention's change, naming the flai version that passes over those commits.

## Done when

- Every place above says what the code now does and cites the new ADR.
- `docs/users/flai-reference.md` is current, and `flai test` passes on the changed paths, the markdown lint and `settings-index` among them.

## Notes
