---
id: I-0643
title: The zsh rule of the tooling convention leaves out a variable before a colon, which zsh changes even inside double quotes
class: efficiency
status: open
count: 2
first_reported: 2027-01-02T09:04:47Z
last_reported: 2027-01-02T09:04:56Z
updated: 2027-01-02T09:05:34Z
---

# I-0643 The zsh rule of the tooling convention leaves out a variable before a colon, which zsh changes even inside double quotes

## Description
The zsh rule of the tooling convention leaves out a variable before a colon, which zsh changes even inside double quotes

## Instances

### 2027-01-02T09:04:47Z
Shown by TH-1047, where the operator confirmed that the rule goes in the baseline by a story that follows S-0667. In zsh, a variable followed by a colon and a letter takes a history modifier even inside double quotes, so `"$ROOT:$ROOT:ro"` reaches docker as another path (I-0276). The baseline convention, `template/root/design/conventions/tooling.md`, still says only to quote every glob, URL, and variable. This repository's own addition covers it, and every other project made from the template lacks it. What would stop the question: the baseline's rule says to write `${name}` before a colon.

### 2027-01-02T09:04:56Z
Shown by TH-1053: the story that the operator confirmed on TH-1047 was never created, and the question came back because only the operator could create it. What would stop it: the story itself, made from this issue.

## Remediation

Story S-1236 remediates this issue, created from it at 2027-01-02T09:05:34Z.
