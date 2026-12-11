---
id: T-3962
type: task
nature: improvement
title: "The Issues page makes a story from a branch issue, passing its recording story through POST /api/issues/:id/story"
status: done
parent: S-0933
owner: alex
created: 2026-12-11T05:01:26Z
updated: 2026-12-11T07:01:53Z
transitions:
  - to: ready
    at: 2026-12-11T06:58:37Z
    by: agent-S-0933
  - to: in-progress
    at: 2026-12-11T06:58:37Z
    by: agent-S-0933
  - to: done
    at: 2026-12-11T07:01:53Z
    by: agent-S-0933
stream: S-0933
tags: [flaiover]
touches: ["flaiover/src/routes/api/issues/[id]/story/+server.ts", flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
after: [T-3961]
usage:
  source: log
  seconds: 196
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 595
      output: 2521
      cache_read: 746408
      cache_write: 23164
      cost: 0.3868
---
# T-3962 The Issues page makes a story from a branch issue, passing its recording story through POST /api/issues/:id/story

## Work

`IssueStories.svelte` disables a branch issue's Create Story checkbox with "make a story once S-nnnn is accepted". The route `flaiover/src/routes/api/issues/[id]/story/+server.ts` posts `{id, epic?}` to `issue.story`.

- The route reads an optional `story` from the body and passes it to `repo().write('issue.story', …)`. `Review.svelte` also posts to this route without `story`, so it is unchanged and its tests must still pass.
- In the branch section of `IssueStories.svelte`, enable the checkbox. Make `create()` post the issue's recording story, the `by` of its branch group, as `story`. Change the component's header comment, which says the checkbox stays disabled until the story is accepted.
- Tests: in `flaiover/src/routes/api/issues/issues.test.ts`, a POST with `story` reaches `issue.story` with it. In `IssueStories.svelte.test.ts`, replace the disabled-checkbox assertion with one that a checked branch issue posts its `story`.
- Describe making a story from a branch issue in `docs/users/flaiover.md`, beside the Issues page's existing text.

It waits for T-3961: the route passes `story` to a host method that must accept it.

## Done when

- A branch issue's Create Story is enabled on the Issues page and posts `story` with the recording story's ID.
- The route passes `story` to `issue.story`, and a post without it behaves as before.
- The flaiover tiers `flai test` selects for these paths pass, `flaiover-flai` and `svelte-check` among them.

## Notes
