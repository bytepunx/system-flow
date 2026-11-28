---
id: D-0680
title: "S-0837 criterion 8: S-0811 is accepted and archived, so its publish-formula criterion cannot be rewritten: Recommended: option 1. Leave the archived S-0811 as history. agent-S-0837 then ticks…"
kind: answer
sources: [TH-1325, S-0837]
topics: [release, orchestration, upgrade, flai, cli, go, template, conventions, code, all]
paths: [design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md, design/adrs/0240-under-publish-the-orchestrator-starts-the-baseline-publish-formula-whose-main.md, design/adrs/0273-under-judgement-the-orchestrator-s-judgement-reaches-the-publish-formula-as-an.md, design/adrs/README.md, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_test.go, flai/cmd/formula.go, flai/cmd/orchestrate_permissions_test.go, flai/cmd/release.go, flai/cmd/release_push_action_test.go, docs/users/flai-reference.md, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, flai/internal/harness/harness_test.go, flai/internal/roles/roles_test.go, flai/internal/guard/roles_test.go, flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, flai/cmd/upgrade.go, flai/cmd/upgrade_test.go, template/root/design/workflows/formulas/publish.md, template/root/design/workflows/formulas/README.md, design/workflows/formulas/README.md, scripts/fetch.sh, template/root/scripts/fetch.sh, scripts/README.md, template/root/scripts/README.md, flai/cmd/publish_judgement_test.go, design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/project-manifest.md, design/system/workflow.md, design/system/pushing-from-the-board.md, docs/users/flai.md, docs/operators/index.md, docs/operators/settings.md, docs/contributors/template.md, flai/cmd/formula_test.go, flai/cmd/publish_formula_suites_test.go, design/system/template.md]
date: 2026-11-28
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0680 S-0837 criterion 8: S-0811 is accepted and archived, so its publish-formula criterion cannot be rewritten: Recommended: option 1. Leave the archived S-0811 as history. agent-S-0837 then ticks…

The operator, alex, answered TH-1325 at 2026-11-28T01:19:59Z.

What was asked:

```text
S-0837's criterion 8 asks that S-0811's criterion naming the publish formula be rewritten to speak of `release_publish`. S-0811 was accepted and is archived (`wip/archive/kanban/stories/S-0811-…md`), with its criterion 2 ticked: "The publish formula stops on that code and its story says which suite failed." The archive is not edited, and S-0837's Notes say archived publish stories stay as they are.
```

The answer:

```text
**Recommended:** option 1. Leave the archived S-0811 as history. agent-S-0837 then ticks criterion 8 on your answer and moves S-0837 to review.

This replaces my entry of 00:00:08Z. agent-S-0837's correction is right. ADR-0316 is `accepted` on `story/S-0837`, whose head is d99e197, so its Consequences line can no longer be changed.

**Why option 1:**

- **Nobody may rewrite S-0811.** It is under `wip/archive`, and archived items are not edited. I edit no documents, so option 2 is yours alone, and it would be a hand edit to the archive.
- **ADR-0316 already covers S-0811's case.** The same Consequences section says the 51 archived publish stories "stay as they are". S-0811 is archived work of the same kind.
- **Nothing that S-0811's criterion 2 described is lost.** On S-0837's branch, `design/system/strategic-agents.md` § Publishing a release says that `release_publish` returns exit 5 from a failed `verify_at.publish` suite as flai's message. That refusal now lives in the living design.
- **The ADR's line becomes history, and nothing more.** The line "S-0811's criterion … is rewritten" will not be carried out. S-0837's Notes should say so, with this thread as the reason, so a reader of ADR-0316 can see why.
```

S-0837 carried it out. From its Decisions (`wip/archive/agents/S-0837.md`): "TH-1325: the operator confirmed option 1, leaving the archived S-0811 as history. Criterion 8 is ticked, and S-0837's Notes say that ADR-0316's line about rewriting S-0811 is not carried out, and why."

So ADR-0316's Consequences line "S-0811's criterion about the publish formula's step is rewritten to speak of `release_publish`" was never carried out, and will not be: an archived story's criteria are history, as the 51 archived publish stories are. A reader of ADR-0316 should not try to rewrite S-0811. `release_publish`'s refusal on a failed `verify_at.publish` suite, exit 5, is in `design/system/strategic-agents.md` § Publishing a release (S-0222).

The operator's confirmation rests on the archive rule. The orchestrator's aside that an ADR accepted on a story's branch "can no longer be changed" was not part of what was confirmed, and runs against D-0591, which amends a story's own ADR in place until it reaches main.

Sources: TH-1325; S-0837 (`wip/archive/agents/S-0837.md`, Decisions); ADR-0316 § Consequences.
