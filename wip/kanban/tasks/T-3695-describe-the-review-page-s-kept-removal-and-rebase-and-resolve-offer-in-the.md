---
id: T-3695
type: task
nature: remediation
title: Describe the review page's kept removal and Rebase and resolve offer in the design and the user guide, and close I-0438
status: done
parent: S-0866
owner: alex
created: 2026-12-02T19:32:25Z
updated: 2026-12-02T20:09:23Z
transitions:
  - to: ready
    at: 2026-12-02T20:03:09Z
    by: agent-S-0866
  - to: in-progress
    at: 2026-12-02T20:03:10Z
    by: agent-S-0866
  - to: done
    at: 2026-12-02T20:09:23Z
    by: agent-S-0866
stream: S-0866
tags: [flaiover, docs, review]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0438-the-review-page-s-keep-on-an-undone-path-changes-nothing-the-operator-can-see.md, design/issues/summary.md]
after: [T-3694]
usage:
  source: log
  seconds: 351
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 50
      output: 311
      cache_read: 2192891
      cache_write: 71911
      cost: 0.8821
---
# T-3695 Describe the review page's kept removal and Rebase and resolve offer in the design and the user guide, and close I-0438

## Work

- `design/system/flaiover-dashboard.md`: rewrite the `/review/:id` row under `## Views` and the resolve rows under `## Writes (S-0075, ADR-0029)` to say what T-3693 and T-3694 made true:
  - A kept removal is held in the browser and sent with Accept, and its card names what still holds Accept.
  - Rebase and resolve is offered under the blockers only when the preview says a rebase and resolve clears them.
  - The entry job shows in the button's place while it runs.
  - A kluster-only hold names what it waits for.
- `docs/users/flaiover.md`, under `### Reviewing a story`: the same, in the paragraphs **Rebase and resolve.**, **Runs on entering a state.**, and **A branch that undoes main's change.** Remove the advice to reload to see a job that started while the page was open, if T-3694 made it untrue.
- Close I-0438 with `flai issue close I-0438 --reason "<what fixed it>"`. The reason names the preview field, the kept card, and the narrowed offer, and the story.

Waits for T-3694, the last change the documents describe. It is the story's last layer.

## Done when

- Both documents say what the page now does.
- `flai check --strict` and the markdown lint are clean on them.
- I-0438 is closed with its reason, and `design/issues/summary.md` no longer lists it.

## Notes
