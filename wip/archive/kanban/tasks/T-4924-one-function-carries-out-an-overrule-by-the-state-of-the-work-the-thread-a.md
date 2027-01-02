---
id: T-4924
type: task
nature: feature
title: "One function carries out an overrule by the state of the work: the thread, a waiver, an agreement, a preference, and a draft story"
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:36:45Z
updated: 2027-01-02T03:05:15Z
transitions:
  - to: ready
    at: 2027-01-02T01:55:07Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T01:55:07Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T03:05:15Z
    by: agent-S-1140
stream: S-1140
tags: [cli]
touches: [flai/internal/overrule/overrule.go, flai/internal/overrule/overrule_test.go, flai/internal/overrule/draft.go, flai/internal/overrule/draft_test.go, flai/internal/preferences/preferences.go, flai/internal/preferences/preferences_test.go, flai/internal/agreement/agreement_test.go, flai/domains.yaml]
after: [T-4921]
usage:
  source: log
  seconds: 4208
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 738
      output: 78820
      cache_read: 6932815
      cache_write: 881323
      cost: 7.7122
---
# T-4924 One function carries out an overrule by the state of the work: the thread, a waiver, an agreement, a preference, and a draft story

## Work

Do what the table in ADR-0433 section 10 says, in one package, `flai/internal/overrule`. The command and the host API only call it. It waits for T-4921, which writes the thread.

**It says first what it will do.** One function takes a decision and answers what an overrule would do now, and what flai cannot undo. It writes nothing. The ledger's card and a dry run show its answer, and the overrule itself follows it, so the two cannot differ.

| The item | What the overrule does beside the entry on the thread |
|----------|------------------------------------------------------|
| Waiting or in progress | The thread reopens, and `flai serve` starts the agent |
| In review or validating | The same, and `flai serve` sends the story back |
| Done | A draft remediation story |
| Cancelled | Nothing |
| None: the thread is on a document | The thread reopens, and a draft story for the change |

| The decision | What it does as well |
|--------------|----------------------|
| Waived criteria | Removes the waivers this decision gave and no other, unless the item is done or cancelled |
| Allowed a write | Names the path on the thread, with the story's commits that changed it since, or that none did and the worktree may hold the change. In a draft story's Notes too |
| Agreed to an acceptance | The agreement falls, since the operator wrote after it. Say so on the thread |
| Of the class `outside`, or one whose act the operator carried out | Says that flai cannot undo what was done outside the repository |

**The draft story.** It is made as `flai issue story` makes one, with flai's check run on it, and committed on its own. It has:

- the nature `remediation`, or `improvement` for a document's;
- the item's tags and topics, and its epic while that is open;
- as touches, the files an overruled allow let through, or the document. The planner predicts the rest;
- in its goal, the decision's verdict and choice and the operator's answer, each quoted, with a link to the thread and the item;
- one criterion: what was built on the decision now follows the operator's answer.

**A preference** the operator gives is one sentence, written as `stated` with the thread as its source. When it applies may be given too. Left out, flai writes the decision's classes and what the thread is about, in words. The preferences package gains a check that refuses an entry without writing it. On a cancelled item the preference is still written, since the operator asked for it, and nothing else is.

**The order of the writes.** Everything that can be refused is checked before the first one. Then come the preference, the draft, the thread, which names both, and last the waivers. While the thread is open the story can neither go to review nor land, so a waiver that is still there does no harm. When a write fails, say what was written, and let the same call finish the rest. It finds the preference and the draft it made by the thread and the decision's time, and makes neither twice.

It starts no agent and moves no story itself. `flai serve` does, and T-4922 has that.

## Done when

- A test covers each row of both tables, each on a real repository, and finds that what was done is what the first function said.
- Tests remove the waivers of an overruled decision and keep one the operator gave and one of another decision. They cover a criterion ticked since and one reworded since.
- A test overrules an agreement and finds that none stands for the story, and that the orchestrator's acceptance has its blocker again.
- Tests give a preference with and without when it applies, and none.
- Tests make the draft from a done story, a done epic, a done task of a done story, an archived item, and a document. Each passes `flai check --strict` and is a draft in the backlog.
- Failure cases are covered: a preference flai refuses, such as two sentences or a secret's shape; a draft the check refuses; a git that cannot be read; and each write failing in turn, after which the same call finishes and nothing is there twice.
- An overrule whose item was accepted between the card and the call follows the state it finds, and says so.
- `flai test` passes on the paths.

## Notes
