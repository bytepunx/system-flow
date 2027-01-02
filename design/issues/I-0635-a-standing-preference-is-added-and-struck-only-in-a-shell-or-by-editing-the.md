---
id: I-0635
title: A standing preference is added and struck only in a shell or by editing the document, with no button on the dashboard
class: efficiency
status: open
count: 1
first_reported: 2027-01-01T15:19:33Z
last_reported: 2027-01-01T15:19:33Z
updated: 2027-01-02T09:00:55Z
---

# I-0635 A standing preference is added and struck only in a shell or by editing the document, with no button on the dashboard

## Description
A standing preference is added and struck only in a shell or by editing the document, with no button on the dashboard

## Instances

### 2027-01-01T15:19:33Z
Story: S-1139.
The operator adds a standing preference with `flai preference add` and strikes one with `flai preference strike` (ADR-0433 section 9). The dashboard has no action for either: there the operator can only edit `design/system/operator-preferences.md` as a document, numbering an entry by hand, or moving it below Struck with who struck it, when, and why. The host API has no method for them. S-1140 and S-1141 plan a method for a strike, a button for it on the preferences the delegate inferred in the last 30 days, and a stated preference given with an overrule. None plans a button that strikes a stated or an older one, or that adds one from any other answer. The row of the operators guide's shell list names this issue.

## Remediation

Story S-1232 remediates this issue, created from it at 2027-01-02T09:00:55Z.
