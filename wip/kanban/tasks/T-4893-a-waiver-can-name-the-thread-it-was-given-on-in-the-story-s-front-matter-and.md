---
id: T-4893
type: task
nature: feature
title: A waiver can name the thread it was given on, in the story's front matter and wherever flai shows it
status: done
parent: S-1137
owner: alex
created: 2027-01-01T02:09:42Z
updated: 2027-01-01T15:14:28Z
transitions:
  - to: ready
    at: 2027-01-01T15:11:11Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T15:11:11Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T15:14:28Z
    by: agent-S-1137
stream: S-1137
tags: [cli]
touches: [flai/internal/workitem/waivers.go, flai/internal/workitem/waivers_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, design/system/work-hierarchy.md]
usage:
  source: log
  seconds: 197
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 39
      output: 3230
      cache_read: 225346
      cache_write: 37443
      cost: 0.3206
    - model: claude-sonnet-5-6
      input: 68
      output: 43574
      cache_read: 3975438
      cache_write: 443931
      cost: 1.9432
---
# T-4893 A waiver can name the thread it was given on, in the story's front matter and wherever flai shows it

## Work

A waiver keeps the criterion, the reason, who gave it, and when. Give it one more field, `thread`, so that a waiver the delegate gives names the thread it was decided on (ADR-0433 section 5).

- The field is optional. A waiver the operator gives with `flai criteria waive`, or one written before this task, has none and reads as it did.
- It holds a thread's ID. flai refuses another shape, as it refuses a waiver with no reason.
- `itemedit.WaiversEdit` takes the thread, and writes it on each waiver of that edit.
- `itemedit.WaivedBy` ends with the thread when there is one, so `flai criteria list` and `flai check` show it.
- Add the field to `front-matter-fields.txt`. An older flai would drop or refuse it, and a release that changes that file raises the project's minimum flai.
- Describe it in `design/system/work-hierarchy.md`, in the paragraph on `waivers` and in the schema below it.

Change nothing about who may waive. That is a later task's.

## Done when

- Tests write a waiver with a thread and one without, and read both back unchanged, in a story's file and in `item_get`.
- Tests waive a criterion again under another reason and thread, and find one waiver with the new ones. Ending it removes both.
- Failure cases are covered: a thread that is not a thread's ID, a criterion reworded since, and a number that names no criterion. Each writes nothing.
- The test that compares the fields file with the code passes.
- `flai test` passes on the paths.

## Notes
