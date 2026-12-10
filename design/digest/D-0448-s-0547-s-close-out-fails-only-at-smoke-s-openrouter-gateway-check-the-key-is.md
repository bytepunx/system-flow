---
id: D-0448
title: "S-0547's close-out fails only at smoke's OpenRouter gateway check: the key is out of credits (I-0237): choice 2 - I have removed the OpenRouter key from my environment for now"
kind: recommendation
sources: [TH-0789, S-0547]
topics: [testing, cli, git, orchestration, planning, flai, go, code, all]
paths: [flai/internal/check, flai/internal/verify, flai/cmd, system-flow.yaml, design/system/flai-cli.md, design/conventions/testing.md, docs/users/flai.md, design/adrs, design/adrs/README.md, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/mcpserver/verify.go, flai/internal/mcpserver/verify_test.go, docs/operators/settings.md, docs/users/flai-reference.md, design/system/project-manifest.md, design/conventions/code-quality.md, design/conventions/tooling.md, design/issues/I-0221-the-close-out-s-go-test-tier-runs-only-the-changed-packages-so-a-change-that-breaks-a-caller-package-s-tests-passes-before-review.md, design/issues/I-0203-a-story-the-operator-accepts-outside-the-merge-queue-lands-without-the-queue-tiers-so-a-stale-generated-file-on-main-fails-every-later-batch-at-integration.md, design/issues/summary.md, design/issues/I-0226-two-flai-serve-tests-check-before-what-they-wait-for-has-happened-and-fail-a-loaded-merge-queue-batch-on-timing.md, design/issues/I-0237-the-smoke-tier-s-openrouter-gateway-check-fails-on-a-402-because-the-operator-s.md]
date: 2026-11-01
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0685, TH-0989]
---

# D-0448 S-0547's close-out fails only at smoke's OpenRouter gateway check: the key is out of credits (I-0237): choice 2 - I have removed the OpenRouter key from my environment for now
