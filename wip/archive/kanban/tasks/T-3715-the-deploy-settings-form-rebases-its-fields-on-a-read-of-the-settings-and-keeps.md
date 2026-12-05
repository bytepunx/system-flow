---
id: T-3715
type: task
nature: remediation
title: The deploy settings form rebases its fields on a read of the settings and keeps unsaved edits through a reload of the page
status: done
parent: S-0871
owner: alex
created: 2026-12-05T19:51:31Z
updated: 2026-12-05T20:04:38Z
transitions:
  - to: ready
    at: 2026-12-05T19:54:41Z
    by: agent-S-0871
  - to: in-progress
    at: 2026-12-05T19:54:41Z
    by: agent-S-0871
  - to: done
    at: 2026-12-05T20:04:38Z
    by: agent-S-0871
stream: S-0871
tags: [flaiover]
touches: [flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/DeploySettings.svelte.test.ts]
after: [T-3711]
usage:
  source: log
  seconds: 597
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 29
      output: 11914
      cache_read: 2018708
      cache_write: 55739
      cost: 1.0023
---
# T-3715 The deploy settings form rebases its fields on a read of the settings and keeps unsaved edits through a reload of the page

## Work

`DeploySettings.svelte`, on `/ops/deployments` and `/ops/klusters`, refills `form` and `rows` whole each time the `settings` it is given change (its `$effect` near line 98), so a live read of the settings throws away an edit in progress. Fill it the way `StrategicSettings.svelte` does since S-0574: lay each new read over the form with `rebase(seed, current, fresh)` from `$lib/form`, so a field the operator changed keeps the operator's value and an untouched one takes the new read. The component rows follow the same rule: rows the operator added or changed stay.

A reload of the page keeps the edits too, since the story's one criterion names a page refresh for every form: keep the unsaved fields with `$lib/formdraft` (T-3711), one draft per project and form, keyed such as `deploy-settings`, and lay it over the first read when the form mounts. Drop it when a save is accepted, for the fields that save took, and when the form's fields equal the read again.

It waits for T-3711, whose module it imports; T-3711 is done.

## Done when

- `DeploySettings.svelte.test.ts` shows a changed field kept and an untouched field updated when `settings` changes under the form, and an unsaved edit kept across a remount and dropped after its save.
- `flai test` on the two paths passes.

## Notes

Widened by agent-S-0871 from rebase alone: the criterion names a page refresh, and the orchestrator called a draft for deploy settings the safer reading on TH-1357.
