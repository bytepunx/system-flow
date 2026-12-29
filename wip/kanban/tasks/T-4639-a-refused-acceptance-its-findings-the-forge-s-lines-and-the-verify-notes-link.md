---
id: T-4639
type: task
nature: improvement
title: A refused acceptance, its findings, the forge's lines, and the verify notes link the IDs they name
status: backlog
parent: S-1082
owner: agent
created: 2026-12-29T22:00:07Z
updated: 2026-12-29T22:00:07Z
transitions: []
stream: S-1082
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/AcceptFindings.svelte, flaiover/src/lib/components/AcceptFindings.svelte.test.ts, flaiover/src/lib/components/ForgeStatus.svelte, flaiover/src/lib/components/ForgeStatus.svelte.test.ts, flaiover/src/lib/components/VerifySuites.svelte, flaiover/src/lib/components/VerifySuites.svelte.test.ts]
after: [T-4638]
---
# T-4639 A refused acceptance, its findings, the forge's lines, and the verify notes link the IDs they name

## Work

Criteria 5 and 7. It waits for the criteria and thread task, which changes the same page.

- The refusal's `linked` snippet in `Review.svelte` splits IDs in the runs its file split leaves, so each file button stays.
- `AcceptFindings.svelte`: a finding's message through `LogText`, and the story of `on S-nnnn's branch` through `IdLink`. Its own `S-nnnn is …` line stays text.
- `ForgeStatus.svelte`: the push line and each check's summary. `VerifySuites.svelte` and the page's verify notes: each message. Lines that keep their white space still do.

## Done when

- The tests find a link for an ID in a refusal beside its file button, in a finding, in a failed push's reason, in a check summary, and in a verify note.
- A refusal that names only a file draws as it did.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
