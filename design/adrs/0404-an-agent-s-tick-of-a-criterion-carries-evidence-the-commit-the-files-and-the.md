---
id: ADR-0404
title: "An agent's tick of a criterion carries evidence, the commit, the files, and the test that show it, kept in the story's front matter, and the move to review refuses a tick whose evidence no longer holds at the branch head"
status: accepted
date: 2026-12-28
supersedes: []
superseded_by: []
refines: [ADR-0271, ADR-0379]
---

# ADR-0404 An agent's tick of a criterion carries evidence, the commit, the files, and the test that show it, kept in the story's front matter, and the move to review refuses a tick whose evidence no longer holds at the branch head

## Context

[ADR-0379](0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md) §1 and §2 have the story's agent tick a criterion through flai, by its number, once it has verified it. The tick takes nothing but the number, so it records only that the agent believes the criterion met. S-1033's agent ticked all seven criteria in one call after its close-out passed, although it had filed I-0531 for part of what criterion 5 names. S-1032's agent ticked criterion 2 as soon as its first layer's tests passed. The orchestrator's verifier found both unmet in review (TH-1623, TH-1624), and both stories were accepted with the gaps. The operator asked that agents never tick a criterion that is not met (E-0045, S-1064).

A sync rebases the story's branch onto main and gives its commits new names, and the close-out syncs. So what showed a criterion met before the last sync names commits that are no longer on the branch.

## Decision

**An agent's tick of a criterion carries evidence: the commit, the changed files that meet it, and the test or check that shows it. flai keeps it in the story's front matter beside the waivers, shows it wherever the criteria are listed, and the move to review refuses a ticked criterion whose evidence no longer holds at the branch's head.** This refines ADR-0379 §1 and §2, and [ADR-0271](0271-a-formula-step-may-name-the-exits-that-stop-its-instance-cleanly-flai-formula.md) §2's ticks. The rest of both stands.

### 1. The evidence

A story's front matter key `evidence` is a list, one entry per ticked criterion:

```yaml
evidence:
  - criterion: <the words after the box>
    commit: <the commit's full hash>
    files: [<path>, ...]
    test: <the test or check that shows it, one line>
    by: <who ticked it>
    at: <when>
```

- It names the criterion by its words, as a waiver does, so adding or removing another criterion does not move it. Rewording the criterion ends it.
- `commit`, `files`, and `test` are required, but for an entry with `task` (§5). `files` are paths from the repository root.
- Every write drops the entries whose words no ticked criterion has any more, so unticking a criterion drops its evidence.
- It lives in front matter, where no edit of the body reaches, for the reason ADR-0379 §3 gives for waivers. A new front matter field, so the release that carries it raises `flai.minimum`.

### 2. The tick

- `criteria_tick` takes `evidence`, a list of entries each naming a criterion by its number with its commit, files, and test. Every criterion it ticks needs an entry. A tick without one is refused, naming the criteria and saying what to give, and nothing is written. Every MCP caller is an agent, as ADR-0379 §4 says.
- `flai criteria tick <story> <n>... --commit <rev> --file <path>... --test "<what>"` gives the same evidence to every criterion it names. For an agent, a session `flai serve` started or one with a role or a story in its environment, as `flai move` judges the mover, a tick without `--commit`, `--file`, and `--test` is refused the same way.
- The commit is resolved to its full hash in the story's worktree, and a commit the worktree's git does not know is refused. Where there is no worktree or no git, it is kept as given.
- Ticking a ticked criterion again with evidence replaces its evidence. That is how the agent records it again at the head.
- The operator's tick needs none: `flai criteria tick` in the operator's own shell, and the dashboard's host action `item.criteria`, which runs it as the operator. A tick given evidence keeps it, whoever gives it.

### 3. An edit of the body

An agent's edit of a story's body, through `item_edit` or `flai edit`, is refused when it leaves a criterion ticked whose words were not ticked before the edit, naming `criteria_tick`. That covers a box ticked by hand and a ticked criterion reworded. Unticking through an edit is allowed, and drops the evidence as §1 says. The operator's edit, the dashboard's item page among them, is not refused.

### 4. The move to review

- The rule `criteria-ticked`, on every transition it is listed on but one into a state of the `accepted` kind, also refuses a story with a ticked criterion whose evidence names a commit that is not the branch's head or an ancestor of it, or names a file the branch no longer changes against the main branch. It judges at the rule's severity, as for an unticked criterion.
- The refusal names each such criterion by number and why, and says to check it again at the head and tick it again with evidence from the head.
- The check reads git, which `workitem` leaves to its caller: it reaches the move as a callback in `MoveChecks`, beside the rebase check, set by `flai move` and the MCP `item_move`. Without the callback, without a worktree or a branch, or when git cannot answer, the evidence is not judged, and a check that could not be made warns, as the rebase check does.
- A ticked criterion with no evidence, the operator's, or one ticked before this release, is not refused for it.

### 5. A formula's instance

- An entry may name `task`, a task of the story, in place of `commit`, `files`, and `test`. Only a story with `formula:` takes such an entry, and only for a task of its own that is done or cancelled.
- `flai formula stop` records, for each criterion it ticks, the step's task as its evidence: the stopping step's task, done, and each cancelled step's task.
- The move holds a `task` entry while its task is done, or cancelled by a stop.

### 6. What the story's agent does

The agent ticks each criterion with its evidence once it has verified it. After the close-out passes, and before it moves the story, it records the evidence again at the branch's head, since the close-out's sync renames the commits. `work-management.md`, its template copy, and the story agent's prompt say so.

## Consequences

- A ticked criterion at review says what showed it met, at the commit the story goes to review at, and the review page shows it.
- Every sync makes the evidence before it stale, so the agent ticks again after the close-out. The move's refusal says to.
- The evidence shows what the agent claims, not that the claim is true. The verifier's review before the move, S-1069's, checks the claim.
- An agent that hand-writes `evidence` into the item's file is not stopped, as ADR-0379 says of waivers: the conventions forbid it, and the file's history shows it.

## Alternatives considered

- **Evidence as text on the criterion's line.** Rejected: agents write the body, and every reader of the boxes would have to parse it.
- **Refuse a ticked criterion with no evidence at the move.** Rejected: the operator's tick needs none, and flai cannot tell whose tick it was.
- **Judge the evidence at the tick too.** Rejected: the sync after the tick renames the commits anyway, so the move is where it must hold.
- **Keep the commit by its tree rather than its hash, so that a rebase does not stale it.** Rejected: a rebase that brings main's change to a file the evidence names changes what the file holds, and the criterion should be checked again.
