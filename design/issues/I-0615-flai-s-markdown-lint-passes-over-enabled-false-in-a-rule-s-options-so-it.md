---
id: I-0615
title: "flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off"
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-30T16:15:47Z
last_reported: 2026-12-30T16:15:47Z
updated: 2027-01-02T08:59:26Z
---

# I-0615 flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off

## Description
flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off

## Instances

### 2026-12-30T16:15:47Z
Story: S-1103.
Found while reading markdownlint 0.42's getEffectiveConfig for I-0603's fix; no project is known to have met it. A rule's value may be an object with `enabled` and `severity` beside its options, and `enabled: false` turns the rule off. `build` in `flai/internal/mdlint/config.go` turns a rule on for any object, so `MD022: {enabled: false}` still reports MD022 in wip/, which markdownlint-cli2 does not. Not fixed in S-1103: it is about a rule's value, not which file the rules come from.

## Remediation

Story S-1166 remediates this issue, created from it at 2027-01-02T08:59:26Z.
