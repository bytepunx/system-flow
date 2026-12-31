---
id: ADR-0420
title: "The owner's confirmation of a recommendation on a permission thread is their answer, by the recommendation's first word, and a recommendation there begins with allow or refuse"
status: accepted
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0090, ADR-0097]
topics: [cli, orchestration]
---

# ADR-0420 The owner's confirmation of a recommendation on a permission thread is their answer, by the recommendation's first word, and a recommendation there begins with allow or refuse

## Context

flai's `permission_prompt` holds a write to a protected path and asks on a thread. [ADR-0097](0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md) takes the first entry by the story's owner or the project's owner as the answer: `allow`, or a word like it, as its first word lets the write through, and anything else refuses it.

[ADR-0090](0090-a-thread-entry-is-marked-a-recommendation-in-its-heading-and-cites-its-source.md) lets the orchestrator recommend an answer on a thread, and the operator confirm it. The confirmation is an entry that flai writes: `Confirmed the recommendation of <time> <author>.` Its first word is always "Confirmed", so on a permission thread it always refused the write.

[I-0571](../issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md) records what that cost. On TH-1687 the orchestrator recommended `allow` and the operator confirmed it. The write was refused with "the operator refused: Confirmed the recommendation…", and the agent had to ask again on a new thread. About 45 minutes were lost.

Reading the first word of the recommendation is not enough alone. The one on TH-1687 began "Recommended for alex: reply `allow`".

alex, the project's owner, confirmed this solution on TH-1778 at 2026-12-31T04:39:02Z.

## Decision

**The owner's confirmation of a recommendation on a permission thread is their answer, and the recommendation's first word decides which.** This refines ADR-0097 on what an answer is, and ADR-0090 on what a recommendation on such a thread says. Who may answer does not change.

1. **What a confirmation answers.** Confirming a recommendation that begins with `allow` lets the write through. Confirming one that begins with `refuse` refuses it, and the agent gets the recommendation's words as the reason.
2. **The words.** `allow`, `yes`, `approve`, `approved`, and `ok` allow. `refuse`, `deny`, and `no` refuse. Case, punctuation after the word, and code or bold marks around it do not count. An owner's plain reply is read by the same rule: a word that allows lets the write through, and anything else refuses it, as before.
3. **What may be recommended.** flai refuses to write a recommendation on a permission thread that begins with neither kind of word, and says to begin it with `allow` or `refuse`. A permission thread is known by its title, `Allow <tool> <path>?`, and by its opening entry, which begins `<opener> asks to <tool>`.
4. **A confirmation that is no answer.** The write stays held when an owner confirms a recommendation that begins with neither word, as an older flai may have written, or one that is not on the thread after the request. The refusal the agent gets at the bound says so. A plain `allow` or a refusal by an owner on the same thread is then the answer.
5. **Whose confirmation.** Only one by a person who may answer under ADR-0097 counts. The one `flai serve` writes after `orchestration.permissions.confirm_after` never does, even when neither the story nor the project names an owner.
6. **Where the recommendation is looked for.** Only among the entries after the request. The request shows the content the agent would write, and that content can hold lines that read as a recommendation.
7. **A recommendation is not itself an answer,** whoever wrote it, even when neither the story nor the project names an owner and any entry but the agent's answers.
8. **The thread awaits the owner again.** Confirming sets a thread to `answered`. When its newest entry is a confirmation that is no answer, the asking agent adds one entry that says so and asks for a plain `allow`. That sets the thread back to `open`, and it is listed as awaiting the operator again.

## Consequences

- The operator can answer a permission thread with the confirm action the dashboard already offers on it.
- No agent gains a permission. A write still needs an act of an owner, and the operator sees the word they confirm at the start of the recommendation.
- The orchestrator learns the rule from the thread, whose request states it, and from flai's refusal.
- The request's text changes. A write asked by an older flai and made again by this one asks once more, on a new thread, since flai finds an earlier ask by its text.
- A bare `Resolved.` by an owner is still read as a refusal ([I-0597](../issues/I-0597-permission-prompt-takes-the-dashboard-s-own-resolved-entry-as-the-owner-s.md)). That is another cause and needs a decision of its own.

## Alternatives considered

- **Offer no confirm action on a permission thread.** The operator would type `allow` each time, and a recommendation nobody can confirm would be left on the thread.
- **Take any confirmation as an allow.** A recommendation to refuse, confirmed, would let the write through.
- **Search the recommendation for the word `allow`.** "Do not allow this" holds it too.
- **Set only the status back to `open`.** The inbox tells whom a thread awaits by who wrote last, so a thread that ends in the owner's confirmation would still not be listed as theirs.
