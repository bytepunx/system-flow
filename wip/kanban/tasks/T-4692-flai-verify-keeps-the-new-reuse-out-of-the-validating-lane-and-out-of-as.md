---
id: T-4692
type: task
nature: improvement
title: flai verify keeps the new reuse out of the validating lane and out of --as-acceptance, and its help says when a tier is reused after a commit
status: done
parent: S-1089
owner: agent
created: 2026-12-30T07:51:38Z
updated: 2026-12-30T08:32:31Z
transitions:
  - to: ready
    at: 2026-12-30T08:27:19Z
    by: agent-S-1089
  - to: in-progress
    at: 2026-12-30T08:27:19Z
    by: agent-S-1089
  - to: done
    at: 2026-12-30T08:32:31Z
    by: agent-S-1089
stream: S-1089
tags: [cli]
touches: [flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/accept_suites_test.go, flai/internal/verify/story.go, flai/internal/verify/newcommits.go, flai/internal/verify/newcommits_test.go, docs/users/flai-reference.md]
after: [T-4691]
usage:
  source: log
  seconds: 312
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 83
      output: 1340
      cache_read: 265012
      cache_write: 8618
      cost: 0.1491
---
# T-4692 flai verify keeps the new reuse out of the validating lane and out of --as-acceptance, and its help says when a tier is reused after a commit

## Work

It waits for the rule, which it keeps out of the lane and describes in the command's help.

- flai serve's state job runs `flai verify <story> --all`, with `--suite <suite>` when the state names suites. Such a run reads the story's last report, so a close-out made with `--all` could lend it an `integration` tier by the new rule. Turn the rule off when the story's state has `runs` (`Workflow.StateRuns`), and with `--as-acceptance`, which a rebase and resolve job passes.
- Leave the acceptance's gates and the merge queue as they are. They read a reused tier at the head as they do today.
- Check that the text output shows each new note under its tier, and that `--json` carries it.
- Rewrite the paragraph on reuse in the command's long help, whose last sentence says that any other change makes the run full. Then write the reference again with `make flai-reference`.

## Done when

- A test shows a story in the lane run `integration` whole after a close-out with `--all` passed it at an ancestor of the head
- A test shows a run with `--as-acceptance` at a descendant head decide as before
- A test shows the acceptance's blockers for a report with a tier reused by the new rule to be those of any reused tier, and a report not at the head still refused
- A test shows the text output and `--json` for a tier run again, a tier reused, and a tier that fails when run again
- `flai verify --help` and `docs/users/flai-reference.md` say when a tier is reused after a new commit, and `TestReferenceIsCurrent` passes

## Notes
