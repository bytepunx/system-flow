---
id: T-4639
type: task
nature: improvement
title: A refused acceptance, its findings, the forge's lines, and the verify notes link the IDs they name
status: done
parent: S-1082
owner: agent
created: 2026-12-29T22:00:07Z
updated: 2026-12-30T10:51:12Z
transitions:
  - to: ready
    at: 2026-12-30T10:44:12Z
    by: agent-S-1082
  - to: in-progress
    at: 2026-12-30T10:44:13Z
    by: agent-S-1082
  - to: done
    at: 2026-12-30T10:51:12Z
    by: agent-S-1082
stream: S-1082
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/AcceptFindings.svelte, flaiover/src/lib/components/AcceptFindings.svelte.test.ts, flaiover/src/lib/components/ForgeStatus.svelte, flaiover/src/lib/components/ForgeStatus.svelte.test.ts, flaiover/src/lib/components/VerifySuites.svelte, flaiover/src/lib/components/VerifySuites.svelte.test.ts]
after: [T-4638]
usage:
  source: log
  seconds: 419
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 435
      output: 3837
      cache_read: 604254
      cache_write: 45877
      cost: 0.5663
---
# T-4639 A refused acceptance, its findings, the forge's lines, and the verify notes link the IDs they name

## Work

Criteria 5, 6, and 7 for these texts. It waits for the criteria and thread task, which changes the same page.

- The refusal's `linked` snippet in `Review.svelte` splits IDs in the runs its file split leaves, so each file button stays.
- `AcceptFindings.svelte`: a finding's message through `LogText`, and the story of `on S-nnnn's branch` through `IdLink`. Its own `S-nnnn is …` line stays text.
- `ForgeStatus.svelte`: the push line and each check's summary. `VerifySuites.svelte` and the page's verify notes: each message. Lines that keep their white space still do.
- An acceptance's progress lines and warnings in `Review.svelte` go through `LogText`.
- So do the page's read errors: its red box when the story cannot be read, the line `S-nnnn could not be read again: …`, which draws `followError`, and the errors of its changes and its issues. In that line flai's words link and the story's ID in front stays text.
- The sentence under **Committed with the acceptance** no longer names ADR-0248, since flaiover shows it in every project. The test `shows the shared set as committed and the rest as left alone, and asks nothing` looks for the number, so it changes too.

## Done when

- The tests find a link for an ID in a refusal beside its file button, in a finding, in a failed push's reason, in a check summary, and in a verify note.
- The tests also find one in a progress line, in a warning, and in each of the four read errors, and the ID in front of the line that draws `followError` stays text.
- A refusal that names only a file draws as it did.
- Tests also cover a finding on main, which shows no branch story, a push with no reason, and a check with no summary.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. planner-S-1082 changed Work and Done when on 2026-12-30, as approved on TH-1739.
