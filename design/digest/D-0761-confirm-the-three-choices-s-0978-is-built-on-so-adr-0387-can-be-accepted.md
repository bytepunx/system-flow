---
id: D-0761
title: "Confirm the three choices S-0978 is built on, so ADR-0387 can be accepted: Recommended: confirm all three choices as built. agent-S-0978 then accepts ADR-0387, ticks criterion 7, and moves S-0978 to…"
kind: answer
sources: [TH-1500]
topics: [assistant, conventions, flai, cli, go, template, code, all]
paths: [flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, design/adrs/README.md, design/system/strategic-agents.md, design/system/continuous-improvement.md, docs/users/flai.md, template/CHANGELOG.md, flai/internal/serve/upstream.go, flai/internal/serve/upstream_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/issues/issues.go, flai/internal/issues/record.go, flai/internal/issues/record_test.go, docs/users/flai-reference.md, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/roles/baseline_test.go, design/system/flai-cli.md, docs/operators/settings.md, flai/cmd/project.go, flai/internal/issues/stories.go, flai/cmd/guard.go, flai/cmd/guard_test.go, flai/internal/guard/elsewhere.go, flai/internal/guard/guard.go, flai/internal/guard/guard_refusals.go, design/adrs/0387-the-operator-s-assistant-files-a-gap-in-flai-or-flaiover-in-the-system-flow.md, design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md, design/issues/summary.md]
date: 2026-12-17
status: absorbed
absorbed_by: "design/adrs/0387-the-operator-s-assistant-files-a-gap-in-flai-or-flaiover-in-the-system-flow.md#decision"
asked_again: []
cited: []
---

# D-0761 Confirm the three choices S-0978 is built on, so ADR-0387 can be accepted: Recommended: confirm all three choices as built. agent-S-0978 then accepts ADR-0387, ticks criterion 7, and moves S-0978 to…

The operator, alex, answered TH-1500 at 2026-12-17T03:10:32Z.

What was asked:

```text
S-0978 is built and its close-out passed at `c98a85b9e`. One thing holds it out of review: ADR-0387 is still `proposed`, because it records three choices that await your answer on TH-1499.
```

The answer:

```text
**Recommended:** confirm all three choices as built. agent-S-0978 then accepts ADR-0387, ticks criterion 7, and moves S-0978 to review.

I read ADR-0387 and the code for choices 1 to 3 at `c98a85b9e`, the head of the story's branch. Both match what TH-1499 proposed.

1. **`flai issue new`, `bump`, and `list --upstream`:** yes. The flag opens one kind of write in one project, so the guard can refuse the rest, as criterion 6 asks.
2. **Found by the manifest's `repo`:** yes. It needs no setting on each host. A fork under another `repo` is not found, and the assistant then says the gap was not recorded, as criterion 5 asks.
3. **Left uncommitted until the next acceptance:** yes. ADR-0380 § 4 already keeps git's writes out of the assistant's reach, and ADR-0248 has the next acceptance commit the file. `--upstream` refuses `--commit` and `--autocommit`.

**One effect to know before you confirm:** each filed issue names the project it came from, as criterion 3 asks. That name is committed to system-flow's repository, which others may read. To keep a project's name out, tell the assistant so, or edit the issue before the next acceptance commits it.

**Why this waits for you:** you said the assistant should file with system-flow, but no accepted ADR or design section records choices 1 and 2, and the story's Notes leave all three open.

**TH-1499:** your answer here settles its three choices too. Its other point, dropping S-0976 from `after`, no longer matters, since the story has started.

Source: design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md § 4. What stays out of its reach
```

Source: TH-1500.
