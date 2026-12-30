---
id: T-4685
type: task
nature: improvement
title: The conventions and the verifier's definition have the first review run beside the close-out, and a fix reviewed on its own
status: done
parent: S-1090
owner: alex
created: 2026-12-30T07:49:53Z
updated: 2026-12-30T09:40:23Z
transitions:
  - to: ready
    at: 2026-12-30T08:44:45Z
    by: agent-S-1090
  - to: in-progress
    at: 2026-12-30T08:44:47Z
    by: agent-S-1090
  - to: done
    at: 2026-12-30T09:40:23Z
    by: agent-S-1090
stream: S-1090
tags: [conventions, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, ".claude/agents/verifier.md", template/root/.claude/agents/verifier.md, template/CHANGELOG.md]
after: [T-4684]
usage:
  source: log
  seconds: 1178
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 432
      output: 25595
      cache_read: 2162106
      cache_write: 181590
      cost: 2.2083
---
# T-4685 The conventions and the verifier's definition have the first review run beside the close-out, and a fix reviewed on its own

## Work

It waits for T-4684, whose ADR these files follow and link.

Change the template's copies first, then this repository's, in the same words above the marker.

- **`delegation.md`, "Before moving a story to `review`".** Put the hand-off to the verifier after the request for the close-out and before the wait for `verified`. Say that:
  - the agent commits first, and gives the verifier the worktree, the commit it asked the close-out at, and each criterion;
  - it launches the verifier in the foreground, then holds `wait_for_events` for `verified`;
  - it edits nothing in the worktree until that event, then fixes what both found in one commit;
  - after a fix it asks for the close-out again and hands a verifier the review of the fix, as the ADR bounds it;
  - the bullet that tells the verifier the run passed goes for a review that runs beside the close-out;
  - with no sub-agents, or the verifier off, the agent reviews the diff itself while the close-out runs;
  - where no flai serve runs, the order is the ADR's;
  - a formula's instance still needs no review.
- **`delegation.md`, the rest.** The bullet on never waiting for a sub-agent with `wait_for_events` stays true; add that a foreground verifier has returned before that wait. "As an explorer or a verifier" gains the two kinds of review and what each answers, and no longer has the verifier fault a close-out still running or at another commit.
- **`work-management.md`.** The bullet that has the verifier review "after the close-out passes" says the new order, the review of a fix, and what the move to review needs: a close-out passed at the head, and reviews that together cover the head's change. The bullet on recording the evidence again at the head stands; the files are the ones the review that found the criterion met named. Leave the long close-out bullet alone but for a sentence that no longer holds.
- **The verifier's definition.** Its description, its opening paragraph, and its steps 2, 3, and 5:
  - it reads `git diff main...<commit>` at the commit it is given;
  - a review beside a running close-out leaves the run's result out of the verdict;
  - a review of a fix reads the diff between the two commits it is given, answers for each criterion and finding it is handed whether it is now met, and names anything the fix broke;
  - the rule that a part met is not met stays.

  The orchestrator hands its own verifier a story in review with a passed result. Keep that use working: the definition reads the last result when its prompt says the run has ended.
- **`template/CHANGELOG.md`.** Under `## Unreleased`, one entry for the convention change, naming the files and the ADR.

The two `verifier.md` files are under `.claude/`, so the story's agent writes them itself, through `permission_prompt`, once no sub-agent runs. A story that changes them is accepted by the operator alone (ADR-0106).

If S-1001 has landed, the verifier's definition is its role file instead: change that, and say so in the narrative.

## Done when

- `work-management.md` and `delegation.md` each equal their template copy above the marker, and so do the two copies of `verifier.md`.
- Both conventions and the definition say the order, the fixed commit, no edit while the close-out runs, the review of a fix and its bound, what covers the head, and the case with no verifier.
- No sentence in these files still says the review waits for the close-out to pass, or that every fix costs a review of the whole diff.
- The changelog has the entry, and `flai test` on the changed paths passes.

## Notes
