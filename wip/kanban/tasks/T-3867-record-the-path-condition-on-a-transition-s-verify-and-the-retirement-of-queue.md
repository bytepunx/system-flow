---
id: T-3867
type: task
nature: improvement
title: "Record the path condition on a transition's verify, and the retirement of queue and when, in an ADR refining ADR-0312 §2 and ADR-0323"
status: done
parent: S-0917
owner: alex
created: 2026-12-09T05:07:07Z
updated: 2026-12-09T21:19:45Z
transitions:
  - to: ready
    at: 2026-12-09T21:15:35Z
    by: agent-S-0917
  - to: in-progress
    at: 2026-12-09T21:15:35Z
    by: agent-S-0917
  - to: done
    at: 2026-12-09T21:19:45Z
    by: agent-S-0917
stream: S-0917
tags: [flai, adr]
touches: [design/system/workflow.md, design/adrs/README.md, design/adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md]
usage:
  source: log
  seconds: 250
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 285
      output: 34358
      cache_read: 4672580
      cache_write: 337722
      cost: 3.4652
---
# T-3867 Record the path condition on a transition's verify, and the retirement of queue and when, in an ADR refining ADR-0312 §2 and ADR-0323

## Work

Write a new ADR with `flai adr new`, refining ADR-0312 §2 and ADR-0323 §1 to §5, from I-0429's recommendation. It decides:

- The shape: a transition's `verify` may give `when`, a map from a suite it names to path patterns in the language a tier's `paths` and `when` use (`manifest.Claims`). `suites: all` takes a `when` too, which then applies only to the suites it names, so that a suite added later is still needed by default. Example: `verify: {suites: all, severity: warn, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}`. A suite in `when` that the `verify` does not name is an error.
- The meaning: a move by that transition needs a suite named in `when` only for a story whose claim or a path its branch changes matches one of its patterns, as ADR-0233 matches a tier's `when`. Otherwise the suite is left to the merge queue's batch and recorded `queued`, as a queue tier is today, which the `verified` rule already counts as held.
- Whether the condition holds while the merge queue cannot batch. ADR-0233's `when` defers a tier only while it can. Recommended: the same, so the migration stays exact as the operator chose on TH-1336. While the queue cannot batch, every suite the `verify` names runs at the close-out, as before.
- Whether `verify_at` takes `when` too. Recommended: no, only a transition's `verify`.
- Which readers apply it: the close-out's choice of suites, the move's `verified` rule, and the acceptance's gates (`verify_suites`, `queue_tiers`, `verify_behind_main`) and the merge queue's eligibility, each where the transition it reads gives `when`.
- The mapping: ADR-0323 §1's mapping carries a `queue` tier's `when` over to the move to review's `verify.when` for its suite. A suite whose tiers give different `when` lists takes their union, and `flai check` says so.
- The retirement: once a project's file decides (ADR-0323 §2), flai ignores `queue` and `when` on every tier. `flai check` advises each tier that sets `queue` with `manifest.tests-retired` and gives the lines to write. `flai upgrade` writes them into a file it adds. The manifest still parses both keys, for a project whose keys are honoured.
- The new key in the workflow file: an older flai refuses a file that gives it (ADR-0301's strict parse, `front-matter-fields.txt`), so say what `flai.minimum` the release raises, and that the template's file does not use it before then.
- What it supersedes: set `superseded_by` on ADR-0174 and ADR-0233 when the decision leaves nothing of them standing for a project whose file decides, and say what still governs a project whose keys are honoured. Do the same for ADR-0221 if `queue_tiers` goes.

Then rewrite `design/system/workflow.md` § "What stands in place of queue and when (S-0813)" to say what the ADR decides. Change no other section of it. The new ADR's file joins this task's touches when the task closes.

## Done when

- The ADR is accepted and names ADR-0312 and ADR-0323 in `refines`.
- `design/system/workflow.md` § "What stands in place of queue and when (S-0813)" describes the path condition, the mapping, and the retirement.
- Each ADR the new one supersedes carries it in `superseded_by`.
- `flai check --strict` passes on the story.

## Notes
