---
id: T-4865
type: task
nature: remediation
title: flai doc save creates a markdown document that is absent when it is given no hash
status: done
parent: S-1131
owner: alex
created: 2026-12-31T23:53:27Z
updated: 2027-01-01T01:58:45Z
transitions:
  - to: ready
    at: 2027-01-01T01:44:54Z
    by: agent-S-1131
  - to: in-progress
    at: 2027-01-01T01:44:54Z
    by: agent-S-1131
  - to: done
    at: 2027-01-01T01:58:45Z
    by: agent-S-1131
stream: S-1131
tags: [flai]
touches: [flai/internal/docedit/docedit.go, flai/cmd/doc.go, flai/cmd/doc_test.go, docs/users/flai-reference.md, flai/internal/docedit/create.go, flai/internal/docedit/create_test.go, flai/internal/docedit/file.go]
usage:
  source: log
  seconds: 831
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 248
      output: 12404
      cache_read: 1105139
      cache_write: 112570
      cost: 1.1971
---
# T-4865 flai doc save creates a markdown document that is absent when it is given no hash

## Work

`docedit.Save` in `flai/internal/docedit/docedit.go` replaces only a file that exists, and `flai doc save` in `flai/cmd/doc.go` requires `--hash`. So no flai command writes a new document under `design/system`, for the assistant or anyone else.

- Give `Save` the rule `FileSave` has (ADR-0164): an empty hash creates a file that is absent, with its folders, and is a conflict on a file that exists. Use `createFile` and `confine`, which `docedit` has already.
- Create only under the design and docs folders. Under `wip/`, and in the folders whose files other flai commands make, `design/adrs`, `design/issues`, and `design/digest`, refuse and name that command.
- Put everything back when the check refuses the new file, the folders made for it included.
- Keep the workflow file refused with no story.
- Let `flai doc save` run without `--hash`, say so in its help, and write `docs/users/flai-reference.md` again with `make flai-reference`.
- Leave the host API's `doc.save` as it is: it still asks for a hash.

It waits for no task. It follows ADR-0164's rule, and T-4864's ADR records that the rule now holds for documents too.

## Done when

- `flai doc save design/system/new.md < new.md` creates, checks, and commits the one file, and says so.
- Tests cover the success with the folder there and with a folder to make, and with `dashboard.autocommit: false`.
- Tests cover the refusals, each leaving no file and no folder: an existing file with no hash, a file another writer makes meanwhile, a finding of the check, a path under `wip/`, a path whose command is another, a path outside the folders, and a link that leads out of the checkout.
- A save of an existing document with its hash behaves as before.
- `flai test` on the changed paths passes.

## Notes
