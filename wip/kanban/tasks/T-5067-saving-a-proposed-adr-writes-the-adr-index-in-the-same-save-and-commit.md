---
id: T-5067
type: task
nature: improvement
title: Saving a proposed ADR writes the ADR index in the same save and commit
status: backlog
parent: S-1173
owner: alex
created: 2027-01-02T12:33:52Z
updated: 2027-01-02T12:33:52Z
transitions: []
stream: S-1173
tags: [cli, dashboard]
touches: [flai/internal/adrindex/commit.go, flai/internal/adrindex/commit_test.go, flai/internal/adr/adr.go, flai/internal/docedit/docedit.go, flai/internal/docedit/adr_index_test.go, flai/cmd/doc.go, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, design/system/flai-cli.md]
---
# T-5067 Saving a proposed ADR writes the ADR index in the same save and commit

## Work

It waits for no task.

**What goes wrong today.** A proposed ADR can be edited in the dashboard's editor, which saves through `docedit.Save`. An edit of its title or status makes the ADR index, `design/adrs/README.md`, differ from the ADR files. `judge` then counts the finding `adr.index` as one the save introduced, so the save is refused and the file put back. The refusal tells the operator to run `flai check --fix`, which has nothing to fix, since nothing was saved. The plan read this in the code and did not run it, so write the failing test first.

**The save.** When `Save` in `flai/internal/docedit/docedit.go` writes an ADR file, as `adrindex.Source` tells one, it writes the index again with `adrindex.Write` before the second check, as `FileSave` writes the design stylesheet beside the tokens.

- A project with no index gets none, as `flai adr new` leaves it.
- When the check refuses the save, both files are put back.
- When an ADR file cannot be read for the index, the save goes on to the check, which reports that file if this save broke it. An ADR that was unreadable before does not stop the save of another.
- The commit holds the ADR and the index, with a message that names both. Without a commit, for `--no-commit` or `dashboard.autocommit: false`, both are left uncommitted.
- The result names the index when the save changed it, in a field of its own in the JSON.
- A save that names a story does all this in the story's worktree, on its branch.

**The index a commit records.** `flai/internal/adr/adr.go` already commits the index that the ADR files at HEAD and the changed ones render, not one with a row for another ADR that is still uncommitted (`stageCommittedIndex`, `headADRs`, I-0336). `adr` imports `docedit`, so move those functions to `flai/internal/adrindex/commit.go` and have both use them there. What `flai adr new`, `accept`, and `topics` commit does not change.

**The documents.** Say what a save of an ADR writes in the help of `flai doc save`, from which `docs/users/flai-reference.md` is generated, in `docs/users/flai.md`, in the row on `flai doc save` in `design/system/flai-cli.md`, and in `docs/users/flaiover.md` where it says that a proposed ADR can still be edited.

## Done when

- [ ] A test saves a proposed ADR with a new title and with a new status, and finds the ADR and the index in one commit and no `adr.index` from `flai check`. It fails on the code before this task.
- [ ] Tests cover the failures: a save the check refuses leaves both files as they were; an index that cannot be written fails the save and puts the ADR back; a front matter that does not parse is refused with the check's own finding; another ADR that was unreadable before does not stop the save.
- [ ] Tests cover a save with no commit, a save on a story's branch, a project with no index, a save of a document that is no ADR, which writes no index, and a commit made while another ADR is uncommitted, which records no row for it.
- [ ] The tests of `flai/internal/adr` and `flai/cmd` on ADRs pass unchanged.
- [ ] The help, the reference, both guides, and the design's row say what the save writes.

## Notes
