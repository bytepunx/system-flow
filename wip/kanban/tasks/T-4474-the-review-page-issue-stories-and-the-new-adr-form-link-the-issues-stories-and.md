---
id: T-4474
type: task
nature: improvement
title: The review page, issue stories, and the new ADR form link the issues, stories, and ADRs they name
status: done
parent: S-1053
owner: alex
created: 2026-12-23T05:56:25Z
updated: 2026-12-30T10:19:24Z
transitions:
  - to: ready
    at: 2026-12-30T10:11:51Z
    by: agent-S-1053
  - to: in-progress
    at: 2026-12-30T10:11:53Z
    by: agent-S-1053
  - to: done
    at: 2026-12-30T10:19:24Z
    by: agent-S-1053
stream: S-1053
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts]
after: [T-4473]
usage:
  source: log
  seconds: 451
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 75
      output: 24323
      cache_read: 4348855
      cache_write: 156719
      cost: 2.3828
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 11
          cache_read: 64867
          cache_write: 18470
          cost: 0.1048
---
# T-4474 The review page, issue stories, and the new ADR form link the issues, stories, and ADRs they name

## Work

Criteria 4, 5, 6, and 7. It waits for T-4473, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's `IdLink` and its `/go` route, which issues and ADRs link through.

- `Review.svelte`: the issues in the release plan, the issue a story was made from, and the issues no story could be made for. The reviewed story's own ID stays text, as table F says.
- `IssueStories.svelte`: the issue a story was made from, the issues no story could be made for, each issue recorded on a story's branch, and the story in its notes about a story's branch.
- `NewAdrForm.svelte`: each ADR in the supersedes and refines pickers links and opens in a new tab, so the form keeps what was typed; a click on the link does not toggle the box.
- On the review page and in the issue stories, flai's reason that an issue got no story, and the note that something was not committed, go through S-1049's `LogText`.
- The form's line `ADR-nnnn cannot be both superseded and refined` links its ADRs, in a new tab as the pickers do. `IdLink` takes no target, so the form draws an `<a>` with `idHref`.

## Done when

- The tests find a link for each of these, and the ADR picker's box keeps its state when its link is clicked.
- Tests also cover a reason with no ID, which reads as it did.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Added by planner-S-1053 on 2026-12-29, approved on TH-1735: the last two items of Work and the second of Done when. A link in a checkbox's label needs no handler: a click on it does not toggle the box.

Narrowed by agent-S-1053 on 2026-12-30: TH-1735's change 2, whether an issue that only a story's branch holds links, still awaits the operator. This task does what holds under either answer and leaves an issue only a branch holds drawn as main draws it today. In `IssueStories.svelte`'s string such as `I-0449 on S-0900's branch` it links the story and leaves the issue. A task of its own carries the branch issues once TH-1735 is answered.
