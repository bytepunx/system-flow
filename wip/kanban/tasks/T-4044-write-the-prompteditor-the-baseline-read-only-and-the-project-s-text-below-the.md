---
id: T-4044
type: task
nature: feature
title: "Write the PromptEditor: the baseline read-only and the project's text below the marker editable, saved alone through flai"
status: backlog
parent: S-0956
owner: alex
created: 2026-12-11T19:16:58Z
updated: 2026-12-11T19:17:07Z
transitions: []
stream: S-0956
tags: [dashboard]
touches: [flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/routes/api/assistant/settings/+server.ts, design/components/flaiover/src/lib/components/PromptEditor.examples.json]
---
# T-4044 Write the PromptEditor: the baseline read-only and the project's text below the marker editable, saved alone through flai

## Work

Write `PromptEditor.svelte`: given a role file, show its text above the marker read-only and an editor for the text below it, linted as the operator types with flai's markdown subset as the document editor does (ADR-0145); Save sends only the text below the marker to `/api/assistant/settings`, which writes it into `design/workflows/roles/assistant.md` under its marker and saves it through `doc.save`, the hash guarding a change made meanwhile; a refusal is said beside the editor. Add its examples. First layer, beside T-4045, with no file in common.

## Done when

Tests cover the split at the marker, a save that changes only the project's text, a stale hash refused, and a lint refusal, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
