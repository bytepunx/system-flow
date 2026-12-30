---
id: TH-1794
title: "Record an issue: S-1091's thread sends you to the Agents page for a sub-agent option that page does not show"
anchor:
  path: design/system/strategic-agents.md
status: open
participants: [orchestrator]
created: 2026-12-30T16:08:44Z
updated: 2026-12-30T16:08:44Z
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
