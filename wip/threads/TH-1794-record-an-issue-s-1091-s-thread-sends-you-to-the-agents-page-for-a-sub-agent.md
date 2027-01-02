---
id: TH-1794
title: "Record an issue: S-1091's thread sends you to the Agents page for a sub-agent option that page does not show"
anchor:
  path: design/system/strategic-agents.md
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-30T16:08:44Z
updated: 2027-01-02T09:15:58Z
---

# TH-1794 Record an issue: S-1091's thread sends you to the Agents page for a sub-agent option that page does not show

On design/system/strategic-agents.md.

## Entries

### 2026-12-30T16:08:44Z orchestrator
**Recommended:** record this as a low-severity issue, with no story yet. It does not hold S-1091, which I enqueued at `902c199`.

**What is wrong.** S-1091 adds a thread that lists the agents `flai serve` cannot start. For a strategic agent, it says to fix the refused option on the Agents page, "in its own settings" or in the default agent. The Agents page shows no sub-agent roles for a strategic agent's own settings, such as `planning.agent.roles.verify.config`. The same advice is in `docs/operators/index.md`.

**When it matters.** Only when the refused option is under a sub-agent role in a strategic agent's own block. After S-1091, flai refuses to save one, so it has to come from a hand edit, another host, or an older flai. An option in the default agent, which is what happened in I-0586, can be fixed on the page.

**Way round it.** `flai check` gives the right step for this case: `flai manifest set`, or a hand edit of `system-flow.yaml`.

**Fix, if you want one.** Either have the thread give the step `flai check` gives (`blockRemoval` in `flai/internal/check/hostchecks.go`), or show those roles on the Agents page. The second fits ADR-0385, since it needs no shell.

**How it was found.** S-1091's verifier reported it. I read the thread's text and `blockRemoval`, whose comment says the page shows no role of those blocks. I did not try it on the page.

### 2027-01-02T09:07:07Z delegate (decision)
Verdict: The advice that sends the operator to an option the Agents page does not show is recorded as an issue, with no story yet.

Class: routine

Choice: Recorded as I-0647, with no story yet. When it gets one, show those sub-agent roles on the Agents page, which needs no shell. Until then, `flai check` names the step that works.

No act: nothing is left for the operator to carry out.

Passed over:

- Write a story now: no case of it is known since the option is refused on saving

Reason: flai no longer saves such an option, so it comes only from a hand edit, another host, or an older flai. The check already names a step that works. Waiting leaves a wrong pointer in a rare case, and costs nothing else.

No source: this decision rests on none.

### 2027-01-02T09:15:58Z orchestrator
Resolved: The wrong pointer to the Agents page is recorded as I-0647, with no story yet, as the delegate decided on 2027-01-02. Nothing was left to do.
