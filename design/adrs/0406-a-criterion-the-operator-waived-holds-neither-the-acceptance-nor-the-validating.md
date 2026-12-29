---
id: ADR-0406
title: A criterion the operator waived holds neither the acceptance nor the validating lane
status: accepted
date: 2026-12-29
supersedes: []
superseded_by: []
refines: [ADR-0093, ADR-0379]
topics: [workflow, review, cli, flai, dashboard, orchestration]
---

# ADR-0406 A criterion the operator waived holds neither the acceptance nor the validating lane

## Context

A waiver is the operator's explicit approval of a story with one acceptance criterion unticked ([ADR-0379](0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md)). Item 6 of that decision limited it to the way into review: the move to done, the merge queue, and the orchestrator's acceptance still refused every unticked criterion, waived or not. [ADR-0093](0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md) had the orchestrator accept only a story whose every criterion is ticked, with evidence for each.

In use, the operator waived a criterion, with a reason, and the story then stopped in review on that criterion. To let it through they had to tick a box nobody had verified, which is what the waiver exists to avoid (S-1070). S-1056 shows it: its criteria 2 and 3 were waived, and TH-1653 still asked the operator to tick them.

## Decision

**A criterion the operator waived holds no acceptance.** This replaces item 6 of ADR-0379 and its rejection of a waiver that also passes done. The rest of ADR-0379 stands. It refines ADR-0093's second condition and its evidence.

1. **Satisfied.** A criterion is satisfied when it is ticked, or when it is unticked and has a live waiver, one that names it by its words as they are now. A criterion that is neither refuses every acceptance, as before.
2. **Where it holds.** Every reader of a story's criteria on its way to done uses this one rule:
   - the workflow rule `criteria-ticked`, on every transition that lists it, one into a state of the `accepted` kind included;
   - the acceptance preview, and so `flai accept`, `flai move <story> done`, and the dashboard's Accept;
   - the approval for the validating lane, and the lane's landing;
   - the merge queue's eligibility, its batch, and its landing;
   - the orchestrator's acceptance and its enqueue;
   - `flai check`'s `story.unchecked` on a done story, archived or not.
3. **A waiver ticks nothing.** The box stays unticked and the waiver stays beside it, in review, when done, and in the archive. A tick still means the criterion was verified, and a reader of the archive can tell the two apart.
4. **The orchestrator's evidence** needs no item for a waived criterion, and an item given for one is not refused. Its verifier checks the ticked criteria. The same holds for a formula's instance.
5. **What ends a waiver** is unchanged: rewording the criterion, or `flai criteria unwaive`. The story is then held again, wherever it waits, the lane included, until it lands.
6. **Waivers already recorded** count as those recorded after this decision.
7. **Who waives** is unchanged: the operator alone.

## Consequences

- A story whose criteria are each ticked or waived is approved, validated, landed, and published with no edit of the story.
- The operator who waives a criterion is approving the story's acceptance without it, not only its review. The dashboard's words beside the waiver say so.
- A done story may have an unticked criterion. Its waiver says who approved that, when, and why.
- An older flai reports `story.unchecked`, an error, on a story accepted with a waiver, and refuses its acceptance. The host's flai is upgraded to the release that carries this first.
- A pull request's body still shows a waived criterion's box as the story has it, unticked.

## Alternatives considered

- **Keep item 6, and have the operator tick after review.** Rejected by the operator in S-1070: it asks for a tick on a criterion nobody verified, after they had already approved the story without it.
- **A waiver that ticks the box.** Rejected: a tick would no longer mean the criterion was verified.
- **A second kind of waiver, for the acceptance.** Rejected: the operator would approve the same criterion twice, for the same reason.
