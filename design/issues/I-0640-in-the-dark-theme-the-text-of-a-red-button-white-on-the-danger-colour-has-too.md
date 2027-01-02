---
id: I-0640
title: In the dark theme the text of a red button, white on the danger colour, has too little contrast
class: defect
status: open
count: 1
cost: 5m
first_reported: 2027-01-02T07:35:11Z
last_reported: 2027-01-02T07:35:11Z
updated: 2027-01-02T09:00:02Z
---

# I-0640 In the dark theme the text of a red button, white on the danger colour, has too little contrast

## Description
In the dark theme the text of a red button, white on the danger colour, has too little contrast

## Instances

### 2027-01-02T07:35:11Z
Story: S-1141.
The Strike button on the Ledger page shows it, as do the other buttons drawn with `bg-danger text-on-primary`, on the assistant, klusters, deployments, and template upgrade pages among them. The text is about 2.4:1 against the dark theme's `#f28b82`, and the design system asks 4.5:1.

## Remediation

Story S-1195 remediates this issue, created from it at 2027-01-02T09:00:02Z.
