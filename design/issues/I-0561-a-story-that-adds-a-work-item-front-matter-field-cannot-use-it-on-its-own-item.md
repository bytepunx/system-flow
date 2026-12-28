---
id: I-0561
title: A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released
class: efficiency
status: open
count: 1
cost: 20m
first_reported: 2026-12-28T23:13:54Z
last_reported: 2026-12-28T23:13:54Z
updated: 2026-12-28T23:13:54Z
---

# I-0561 A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released

## Description
A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released

## Instances

### 2026-12-28T23:13:54Z
Story: S-1064.
S-1064 adds the `evidence` front-matter field and asks its agent to tick each criterion with evidence at the branch head. Every worktree's flai reads items from the main checkout's wip/ (workitem.Repo.WipDir), and `flai check` reports a key it does not know as an item.unknown-field error. So writing `evidence` into S-1064's own file with the tree's flai before release would fail the close-out check of every other open story, which is built from trees that lack the field. The installed MCP server (flai 1.136.1) also has no evidence parameter on criteria_tick. The agent ticked through the installed tool and recorded each criterion's evidence in the narrative's Decisions instead. A story that adds a field needs a stated way to dogfood it, or the start prompt should not ask for the new field on the story that adds it.

## Remediation
