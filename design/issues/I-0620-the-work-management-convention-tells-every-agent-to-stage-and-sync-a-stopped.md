---
id: I-0620
title: The work-management convention tells every agent to stage and sync a stopped rebase itself, which an agent in a container cannot do
class: defect
status: open
count: 1
first_reported: 2026-12-31T13:09:02Z
last_reported: 2026-12-31T13:09:02Z
updated: 2027-01-02T09:00:49Z
---

# I-0620 The work-management convention tells every agent to stage and sync a stopped rebase itself, which an agent in a container cannot do

## Description
The work-management convention tells every agent to stage and sync a stopped rebase itself, which an agent in a container cannot do

## Instances

### 2026-12-31T13:09:02Z
Story: S-1102.
Found by S-1102 (T-4756). design/conventions/work-management.md, on a story in review, and its copy in template/root say to git add each path and run flai stream sync. In a container the main checkout's .git is read-only, so both refuse; ADR-0428 §4 has such an agent edit the files and call the MCP tool verify. The start prompt says so, so the convention only contradicts it. The rule on the overlapped notice names flai stream sync for a story in progress too, where task_done is the way in a container.

## Remediation

Story S-1227 remediates this issue, created from it at 2027-01-02T09:00:49Z.
