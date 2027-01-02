---
id: I-0595
title: Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-30T07:56:07Z
last_reported: 2026-12-30T07:56:07Z
updated: 2027-01-02T08:59:22Z
---

# I-0595 Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger

## Description
Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger

## Instances

### 2026-12-30T07:56:07Z
Story: S-1088.
Found in the review of S-1088, which corrected the lists I-0513 names and those beside them. Left, by their lines at 10ae9e289: `design/system/flaiover-dashboard.md:1009` and `design/system/flai-cli.md:132` say `settings.get`'s `roles` leaves out the four built-in ones, where `DefinedRoleSettings` leaves out five, the assistant too, and gives the merger's; `docs/users/flai.md:3618` says flai decides from its own code when each of the four agents starts, where the role files' triggers say so; `docs/users/flai.md:3605` and `:3634`; the help of `flai activity` (`flai/cmd/activity.go:22`, `:39`) and of `flai guard` (`flai/cmd/guard.go:31`, `:152`, `:198`, `:406`), with the reference made from them; and the `strategic-agents.md` row of `design/system/README.md:26`. No test holds these lists to `roles.Baseline`, as `flai/internal/roles/baseline_test.go` holds the convention's.

## Remediation

Story S-1163 remediates this issue, created from it at 2027-01-02T08:59:22Z.
