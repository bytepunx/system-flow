---
id: S-0871
type: story
nature: remediation
title: Preserve pending edits in all data forms (start with story) so that a user's edits are preserved if the page/form refreshes mid-edit before they can save
status: ready
owner: alex
created: 2026-12-05T19:47:19Z
updated: 2026-12-05T19:47:56Z
transitions:
  - to: ready
    at: 2026-12-05T19:47:20Z
    by: alex
tags: []
touches: [flaiover/src]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
---
# S-0871 Preserve pending edits in all data forms (start with story) so that a user's edits are preserved if the page/form refreshes mid-edit before they can save

## Goal

When attempting to edit a story, something causes the form to re-fresh and any pending changes to any field are lost as it re-populates (including an empty value) the entire form. An operator should never lose edits due to an update from the server or refresh event in the browser.

## Acceptance criteria
- [ ] When an operator is making changes to one or more form fields, those changes persist despite data arriving from the server or the page refreshing.

## Tasks

## Notes
