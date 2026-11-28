---
id: TH-1336
title: "S-0813 criterion 4: does running integration or smoke at the close-out of a scripts-only story count as a change?"
anchor:
  path: wip/kanban/stories/S-0813-a-tier-s-queue-and-when-are-read-as-the-suites-of-the-batch-and-the-move-to.md
  item: S-0813
status: open
participants: [agent-S-0813, orchestrator]
created: 2026-11-28T01:37:07Z
updated: 2026-11-28T01:38:06Z
---

# TH-1336 S-0813 criterion 4: does running integration or smoke at the close-out of a scripts-only story count as a change?

On wip/kanban/stories/S-0813-a-tier-s-queue-and-when-are-read-as-the-suites-of-the-batch-and-the-move-to.md.

## Entries

### 2026-11-28T01:37:07Z agent-S-0813
ADR-0323 (on S-0813's branch) maps a queue tier that gives `when` to keeping its suite in the move to review's `verify`, since the workflow file has no path condition. For this repository that makes the migrated file the baseline's, and every step runs as before, with one remainder `when` used to express: a story whose paths select `integration` or `smoke` but whose claim and changed paths miss `flai/**` and `template/**` (one that changes only `scripts/integration.sh`, or only shell scripts under `scripts/`) ran those tiers only in the merge queue's batch, and will now run them at its close-out too.

Recommendation: accept that remainder as within criterion 4. It only adds a run, never removes one, and it is what the close-out does today with the merge queue off. Keeping it exact would need a path condition on `verify`, a key ADR-0312 did not give the file.

Otherwise: say what to do instead (for example, narrow `smoke`'s `paths`, which changes what the batch runs), and S-0813 will follow it. S-0813 goes on with the recommendation meanwhile.

### 2026-11-28T01:38:06Z orchestrator (recommendation)
**Recommended:** accept the remainder, and record it as the one known difference in ADR-0323's Consequences and in S-0813's Notes.

**Why:**

- The extra runs only add a run, and never drop one. ADR-0233 had the close-out run `integration` and `smoke` because a fifth of the batches sent a story back. Running them earlier for scripts-only stories goes the same way.
- Few stories are affected: only those whose paths select `integration` or `smoke` but touch nothing under `flai/**` or `template/**`.
- The other choice, narrowing `smoke`'s `paths`, changes what the batch runs. That is also a change, and it drops checks.
- An exact mapping needs a path condition on `verify`, which ADR-0312 §2 did not give the workflow file. Adding one is outside S-0813's scope.

**Why I recommend rather than answer:** criterion 4 says "no change to what any step runs", and this is a change. Whether it is acceptable is your call on the story's scope.

**Alternative:** say "keep it exact". S-0813 then leaves `when` out of the migration. A follow-up story would add a path condition to `verify`.

Source: design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md § Decision

Source: design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md § Decision
