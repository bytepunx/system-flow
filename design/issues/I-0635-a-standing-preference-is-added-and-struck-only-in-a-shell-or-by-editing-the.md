---
id: I-0635
title: A standing preference is added and struck only in a shell or by editing the document, with no button on the dashboard
class: efficiency
status: open
count: 1
first_reported: 2027-01-01T15:19:33Z
last_reported: 2027-01-01T15:19:33Z
updated: 2027-01-01T15:19:33Z
---

# I-0635 A standing preference is added and struck only in a shell or by editing the document, with no button on the dashboard

## Description
A standing preference is added and struck only in a shell or by editing the document, with no button on the dashboard

## Instances

### 2027-01-01T15:19:33Z
Story: S-1139.
`flai preference add` and `flai preference strike` (ADR-0433 section 9) are the operator's, and the dashboard has no action for either: there the operator can only edit `design/system/operator-preferences.md` as a document, numbering an entry or moving it below Struck by hand. The host API has no method for them. S-1140 and S-1141 plan a method and a button for a strike, and a stated preference given with an overrule; none plans adding one from any other answer. The row of the operators guide's shell list names this issue.

## Remediation
