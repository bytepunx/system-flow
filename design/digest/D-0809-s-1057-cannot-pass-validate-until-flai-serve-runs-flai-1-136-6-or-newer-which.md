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

Merged into D-0806, which holds this fact with its sources: a story whose item file carries a front-matter field the host's flai does not know waits, with its evidence kept, until the host runs a flai that knows it. Its agent changes nothing on the branch.

The operator, alex, confirmed the orchestrator's recommendation on TH-1698, which cites ADR-0404 § Decision, at 2026-12-29T07:41:09Z. By then the host ran flai 1.136.9, which reads `evidence`, so the wait was over.

Source: TH-1698.
