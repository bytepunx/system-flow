---
id: T-5074
type: task
nature: improvement
title: flai answers one changed file's patch from any place in it, with a new read, stream.patch
status: backlog
parent: S-1175
owner: alex
created: 2027-01-02T12:41:00Z
updated: 2027-01-02T12:41:00Z
transitions: []
stream: S-1175
tags: [cli]
touches: [flai/internal/storygit/diff.go, flai/internal/storygit/diff_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/guard/guard_tables.go, flai/cmd/stream_diff_test.go, design/system/flai-cli.md, docs/users/flai.md]
---
# T-5074 flai answers one changed file's patch from any place in it, with a new read, stream.patch

## Work

It waits for no task.

`StoryDiff` in `flai/internal/storygit/diff.go` keeps at most 64 KiB of a file's patch. Once the patches of a branch reach 768 KiB together, it leaves out those of the files after that. No method of the host API returns what was cut, so the dashboard can only send the operator to a shell. This is the cause I-0535 records. Both limits stay, since they keep the first page light.

**What `stream.diff` adds.** Two fields, which an older dashboard passes over:

- `head`, the full commit of the story's branch the diff was read at.
- `next` on each file marked `truncated`: the byte of its patch where the rest begins, 0 for a file left out whole. The browser cannot work it out from the text, because it counts characters and not bytes.

**The new read, `stream.patch`.** It takes `{id, path, offset?}`, `path` being one the branch changes, as `stream.diff` names it, and `offset` 0 when it is not given. It answers `{story, branch, base, head, path, offset, patch, next?}`. `patch` is the part of that file's hunks from `offset`, and `next` is where the following part begins, left out when this part is the last.

- A part is at most 256 KiB, well under the 16 MiB one message of the channel may hold.
- A part ends after a whole line where it can. A line longer than a part, as in a minified file, is cut between two characters, so that every part moves on. The parts joined are the whole patch, byte for byte.
- Read the patch with the function `StoryDiff` uses, factored out of it, so that a part continues the text already shown.
- Look the path up among the files the branch changes before git is given it, and hand it to git as `:(top,literal)`. `StoryDiff` hands git the plain path, relative to the project's folder, while the names it lists are from the repository's root ([D-0866](../../../design/digest/D-0866-storygit-storydiff-gives-paths-from-the-repository-s-root-so-code-that-compares.md)). From reading the code, a project in a folder of its repository gets empty patches today. Check this with a test, and fix it in the shared function if it is so.

**Where it is listed.** Beside `stream.diff` in `flai/internal/hostapi/reads.go`, under no host action and timed as the phase `stream.patch`, in the two tables of `reads_test.go`, and in `HostAPIReads` in `flai/internal/guard/guard_tables.go`, which a test holds to the host API's own list.

Give `stream.patch` an item of its own in the list of methods in `design/system/flai-cli.md`, and say in the row of `flai stream diff` how the rest of a cut patch is read. Add the phase to the list in `docs/users/flai.md`. The command `flai stream diff` gains no flag: it prints no hunks, and nothing asks for one.

## Done when

- [ ] A test reproduces I-0535 in flai: of a branch with one patch over 64 KiB, and one left out because the patches together passed 768 KiB, `stream.diff` cuts both, and `stream.patch`, followed from `next` to the end, gives the rest of each. Joined to what was shown, it equals what git prints.
- [ ] Tests cover a patch that ends exactly at a part's limit, a line longer than a part with characters of several bytes, and a renamed file.
- [ ] Tests cover the refusals, each in words that say what was asked: a path the branch does not change, a binary file, an offset below 0 or past the end, no path, a story with no branch, and an ID that names nothing.
- [ ] A test runs both reads on a project that is a folder of its repository.
- [ ] The two documents describe the method, and `flai test` on the changed paths passes.

## Notes
