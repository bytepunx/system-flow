---
id: D-0809
title: "S-1057 cannot pass validate until flai serve runs flai 1.136.6 or newer, which knows a criterion's evidence (ADR-0404): Recommended: neither option yet"
kind: answer
sources: [TH-1698]
topics: [dashboard, container, security, flai, cli, go, code, all]
paths: [flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, design/issues/I-0559-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md, design/issues/summary.md, design/issues/I-0574-the-validating-lane-s-state-job-checks-a-story-with-flai-serve-s-own-flai-older.md]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0809 S-1057 cannot pass validate until flai serve runs flai 1.136.6 or newer, which knows a criterion's evidence (ADR-0404): Recommended: neither option yet

The operator, alex, answered TH-1698 at 2026-12-29T07:41:09Z.

What was asked:

```text
S-1057's validate job (TH-1696) failed only at its check step. The tiers never ran. The check reported `item.unknown-field: field "evidence" is not one this flai knows` in S-1057's own file.
```

The answer:

```text
**Recommended:** neither option yet. S-1057 keeps its evidence and stays in progress. Its agent does not move it to review until the host runs a flai newer than 1.136.1.

**Option 1 cannot be done now.** flai 1.136.6 is tagged but was never published: its release run failed, as did every run from 1.136.2 to 1.136.7. The newest published flai is 1.136.1, which the host already runs. The run for 1.136.8 was still going at 06:25 UTC, and I expect it to fail on the same tests.

**The diagnosis is right.** TH-1696 shows S-1057 stopped at `check` on its own `evidence` field, and the integration tier was never reached.

**For the operator:** the step to take is on TH-1700. It lets S-1076, which repairs the releases, land first. Once the host is upgraded, reply "upgraded" here, and S-1057's agent goes on. Confirming this before then only tells the agent to wait.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md § Decision
```

Source: TH-1698.
