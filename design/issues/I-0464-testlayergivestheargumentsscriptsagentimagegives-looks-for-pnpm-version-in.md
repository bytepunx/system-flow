---
id: I-0464
title: TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-10T03:04:46Z
last_reported: 2026-12-10T03:04:46Z
updated: 2026-12-11T07:48:43Z
---

# I-0464 TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main

## Description
TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main

## Instances

### 2026-12-10T03:04:46Z
Story: S-0902.
S-0902's flai test over flai/internal/workitem, itemedit, docedit, and atomicfile failed in go-test on one test outside the story: flai/internal/agentimage/layer_test.go:162 TestLayerGivesTheArgumentsScriptsAgentImageGives, "scripts/install-tools.sh pins no PNPM_VERSION". S-0905 (dc85a6e0b, accepted 2026-12-10T02:33Z) replaced install-tools.sh's PNPM_VERSION="${PNPM_VERSION:-<version>}" pin with npm_tool_pin, which reads the version from scripts/tools/pnpm/package.json, and the test's pin helper still reads the old form. Every close-out whose go-test selects flai/internal/agentimage, such as any change to flai/internal/workitem, fails on main until the test reads the new pin. S-0902 fixes the test in a task of its own so that its close-out can pass.

## Remediation

Story S-0936 remediates this issue, created from it at 2026-12-11T04:44:27Z.
Closed 2026-12-11T07:48:43Z: Fixed by fd8d6e9df (S-0902), which made TestLayerGivesTheArgumentsScriptsAgentImageGives read PNPM_VERSION from scripts/tools/pnpm/package.json, where S-0905 moved the pin. S-0936's T-3968 reproduced the failure at that commit's parent and made the test fail, naming both files, if the pin moves again.
