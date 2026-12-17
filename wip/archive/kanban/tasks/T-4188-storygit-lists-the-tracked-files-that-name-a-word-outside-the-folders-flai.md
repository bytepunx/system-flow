---
id: T-4188
type: task
nature: improvement
title: storygit lists the tracked files that name a word, outside the folders flai writes
status: done
parent: S-0988
owner: alex
created: 2026-12-17T08:33:21Z
updated: 2026-12-17T11:03:57Z
transitions:
  - to: ready
    at: 2026-12-17T10:48:55Z
    by: agent-S-0988
  - to: in-progress
    at: 2026-12-17T10:48:55Z
    by: agent-S-0988
  - to: done
    at: 2026-12-17T11:03:57Z
    by: agent-S-0988
stream: S-0988
tags: [flai, planning]
touches: [flai/internal/storygit/refs.go, flai/internal/storygit/refs_test.go]
usage:
  source: log
  seconds: 902
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 21
      output: 3802
      cache_read: 2318789
      cache_write: 41029
      cost: 0.8231
---
# T-4188 storygit lists the tracked files that name a word, outside the folders flai writes

## Work

Add `flai/internal/storygit/refs.go` beside `cochange.go`: a function, such as `FilesNaming(r execx.Runner, repo *workitem.Repo, words []string)`, that returns, per word, the tracked files of the main checkout (`repo.MainRoot`) that name it as a whole word, sorted by path. Run it through the runner as `CommitFiles` does: `git -c core.quotePath=false grep -l -w -F -e <word>`, with pathspecs that exclude the folders flai writes, the wip folder and the design folder's `digest/`, `analysis/`, and `issues/`, resolved through the manifest's layout as the touches drift leaves them out (ADR-0284; reuse its helper if one exists). Exit 1 from `git grep` means no file names the word and is an empty list, not an error; any other failure is an error naming the word and the command.

This is the source of callers that co-change cannot give: I-0469's S-0945 removed a providers map, an agent provider key, and a command, and its callers were files that name them, not files that changed with them.

Test it in `flai/internal/storygit/refs_test.go` against a real temporary repository, as the package's other real-git tests do (skipped under `-short` if those are): a file that names the word, one that names it only inside a longer word, one under `wip/`, and one under the design folder's `issues/`. Only the first is listed.

It waits for no task.

## Done when

- `go test ./internal/storygit/` in `flai/` passes, and the new test fails when the whole-word match or the exclusions are taken out.
- A word no file names gives an empty list and no error.

## Notes
