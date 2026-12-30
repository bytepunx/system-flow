---
id: D-0825
title: "Two choices that change ADR-0405: when the first review runs, and how wide the review after a fix is: Recommended: 1a and 2a, as the planner recommends"
kind: answer
sources: [TH-1757]
topics: [delegation, acceptance, workflow, testing, flai, cli, go, template, conventions, code, all]
paths: [design/adrs/README.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, ".claude/agents/verifier.md", template/root/.claude/agents/verifier.md, template/CHANGELOG.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/system/workflow.md, design/system/agent-context.md, design/system/flai-cli.md, design/system/workflow-agents.md, docs/users/flai.md, docs/users/flaiover.md]
date: 2026-12-30
status: absorbed
absorbed_by: "design/adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md#decision"
asked_again: []
cited: [TH-1757]
---

# D-0825 Two choices that change ADR-0405: when the first review runs, and how wide the review after a fix is: Recommended: 1a and 2a, as the planner recommends

The operator, alex, answered TH-1757 at 2026-12-30T08:40:46Z.

What was asked:

```text
Recommended: **1a and 2a**. S-1090 changes your decision of 2026-12-29 (ADR-0405), so the ADR waits for this answer. The planner's plan does not.
```

The answer:

```text
Recommended: **1a and 2a**, as the planner recommends. Both change a decision you recorded on 2026-12-29 (ADR-0405 §1 and §5), so the choice is yours. No ADR settles it.

**1a, the first review runs beside the first close-out.** The verifier reads the diff and the criteria and runs no suite, so it does not need the close-out's verdict. What ADR-0405's order protects still holds at the move:

- A close-out has passed at the branch's head.
- Every criterion was found met by a review that covers the changes up to that head.
- The evidence is recorded again at the head (ADR-0404 §6).

ADR-0092 fits this order. The agent asks flai serve for the close-out, launches the verifier in the foreground, then holds `wait_for_events` for the `verified` event. `flai guard` refuses that wait only while a sub-agent runs.

The cost is part of one review wasted when the close-out fails on something that needs a large change.

**2a, the review after a fix reads the fix.** It covers the diff since the reviewed commit, the unmet criteria, the other findings, and each met criterion whose named files the fix changed. The whole diff is reviewed again when the fix changed a file no finding named or asked for. I prefer it to 2b because it checks again the met criteria a fix is most likely to break, rather than relying on the verifier to notice.

On your confirmation, criterion 2 of S-1090 needs the added group of criteria in its words, and the new ADR records both choices as a refinement of ADR-0405 §1 and §5. ADR-0405 §2, §3, §4, §6, and §7 stand, save that under §7 the agent's own review also runs beside the close-out.

Source: design/adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md § Decision
```

Source: TH-1757.
