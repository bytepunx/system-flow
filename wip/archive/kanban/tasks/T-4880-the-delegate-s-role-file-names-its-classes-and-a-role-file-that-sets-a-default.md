---
id: T-4880
type: task
nature: feature
title: The delegate's role file names its classes, and a role file that sets a default or grants a call under a class is refused
status: done
parent: S-1135
owner: alex
created: 2027-01-01T01:54:29Z
updated: 2027-01-01T09:19:51Z
transitions:
  - to: ready
    at: 2027-01-01T08:50:05Z
    by: agent-S-1135
  - to: in-progress
    at: 2027-01-01T08:50:05Z
    by: agent-S-1135
  - to: done
    at: 2027-01-01T09:19:51Z
    by: agent-S-1135
stream: S-1135
tags: [cli]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/cmd/role_test.go]
after: [T-4879]
usage:
  source: log
  seconds: 1786
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1770
      output: 15328
      cache_read: 1207177
      cache_write: 120080
      cost: 1.3276
---
# T-4880 The delegate's role file names its classes, and a role file that sets a default or grants a call under a class is refused

## Work

Tell the delegate its classes, and keep a role file from changing what they say. It waits for T-4879, whose list of classes both parts read.

**The role file**, the same in flai's baseline, the template, and this repository. Its body gains a section on the classes:

- a table of the nine, each with what it covers, in the words of ADR-0433 section 4;
- that a thread may fit several, and all of them have to be on;
- that the operator's settings are under `roles.delegate.permissions` in `system-flow.yaml`, where an absent class is on, and that only the operator changes one;
- that a thread in a class that is off stays with the operator.

It gets no `permissions` entry. A class gates a decision and not a call: one decision may fit several classes, and flai checks them all where the decision is made. The file still says that it decides nothing yet, since flai has no command that records a decision.

**The check on role files.** An absent class is on because flai's own list says so, and no file can say it:

- a `permissions` entry with a key such as `default` is refused, and the finding says that only flai's own list makes a setting on when absent;
- an entry whose `setting` names a class is refused, in the delegate's file and in any other, and the finding says that a class grants no call.

## Done when

- A test checks that the three copies are equal and name each class in the list with what it covers, so that a class added later fails here.
- `flai role definition delegate` prints the section.
- Tests refuse a `default` key on an entry of the delegate's file, of the assistant's, and of a role a project defines, and a class as a `setting` in the delegate's file and in another role's. Each finding names the file and the line.
- The role files flai ships and the template's pass as before.
- `flai test` passes on the paths, the template tier among them.

## Notes
