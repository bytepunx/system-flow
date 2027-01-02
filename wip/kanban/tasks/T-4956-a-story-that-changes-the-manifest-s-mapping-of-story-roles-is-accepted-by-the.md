---
id: T-4956
type: task
nature: feature
title: A story that changes the manifest's mapping of story roles is accepted by the operator alone
status: backlog
parent: S-1005
owner: alex
created: 2027-01-02T09:10:36Z
updated: 2027-01-02T09:10:36Z
transitions: []
stream: S-1005
tags: [cli, dashboard]
touches: [flai/internal/manifest/role_mapping.go, flai/internal/manifest/role_mapping_test.go, flai/internal/storygit/role_mapping.go, flai/internal/storygit/role_mapping_test.go, flai/internal/preview/operator_only.go, flai/internal/preview/operator_only_test.go, flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/agreement/agreement.go, flai/internal/agreement/agreement_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/cmd/accept.go, flai/cmd/accept_role_mapping_test.go, docs/users/flai-reference.md, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
after: [T-4259, T-4261, T-4859]
---
# T-4956 A story that changes the manifest's mapping of story roles is accepted by the operator alone

## Work

Hold a story whose branch changes the manifest's mapping from natures or tags to story roles for the operator's acceptance, as S-1000 holds the story role's file. The mapping decides which grants a story's agent gets, so an agent that changed it could widen its own from the next story on.

- **Compare the mapping, not the file.** Read it from the manifest where the branch left main and at the commit that is to land. A reordered key, a changed comment, or a change of any other key is no change of the mapping. `DelegateSettingsChanged` in `flai/internal/manifest/delegate_settings.go` and `flai/internal/storygit/delegate_settings.go` is the model.
- **Hold it in each place** that holds the workflow file and the delegate's settings: the preview and the orchestrator's acceptance (`flai/internal/preview/operator_only.go`), the delegate's agreement (`operatorsAlone` in `flai/internal/agreement/agreement.go`), and the merge queue (`flai/internal/mergequeue/eligible.go`). With a validating lane, the lane lands the story on the operator's approval alone.
- **Name the mapping as the reason**, with the keys that changed, in the preview, the queue, the host API's answer, and the review page, and not only the file.
- Say so in the help of `flai accept` and run `make flai-reference`.

Waits for T-4259, which writes the mapping, and for T-4859 and T-4261, which change the Go package `flai/cmd` and its importers, and the same generated reference. If S-0997's ADR does not hold the mapping for the operator, cancel this task and ask for the story's sixth criterion to be dropped.

## Done when

- Tests cover a branch that adds the mapping, one that changes an entry, and one that removes it: the orchestrator's acceptance is refused with the keys named, the operator's passes, and no agreement of the delegate's lifts it.
- Tests cover a branch that changes only other keys of `system-flow.yaml`, and one that only reorders the mapping or changes a comment in it: neither is held.
- Tests cover a manifest that does not parse, and one that git cannot read, on either side: the story is held for the operator, and the reason says what could not be read.
- Tests cover the queue without a validating lane, which never batches the story and names why, and with one, where the operator's approval lands it and the orchestrator's is refused.
- `Review.svelte.test.ts` finds the mapping named in the box for a story only the operator accepts, and a preview from a flai that lacks the field still shows the rest.
- `TestReferenceIsCurrent` passes.

## Notes

- Drafted by planner-E-0040 on 2027-01-02, as the delegate confirmed on TH-1721.
- The names of the new files are assumed. Follow the names the mapping gets in T-4259.
