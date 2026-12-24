---
id: D-0791
title: "Criterion 5 not met: checksAt carries no settings.check, and klusterSkip's actions reach no thread: it appears all criteria have been met as they are checked, can you confirm?"
kind: answer
sources: [TH-1624]
topics: [dashboard, kluster, flai, cli, go, code, all]
paths: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md, design/issues/summary.md, flai/internal/serve/outdated_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/kluster/request.go, flai/internal/kluster/request_test.go, flai/internal/serve/kluster_checks.go, design/issues/I-0531-the-kluster-request-answers-and-the-kluster-skip-carry-their-actions-but-the.md]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0791 Criterion 5 not met: checksAt carries no settings.check, and klusterSkip's actions reach no thread: it appears all criteria have been met as they are checked, can you confirm?

The operator, alex, answered TH-1624 at 2026-12-24T16:24:13Z.

What was asked:

```text
Recommended: send S-1033 back to finish criterion 5 or have the operator reword it; the orchestrator does not approve it into the lane until then.
```

The answer:

```text
it appears all criteria have been met as they are checked, can you confirm?
```

Source: TH-1624.
