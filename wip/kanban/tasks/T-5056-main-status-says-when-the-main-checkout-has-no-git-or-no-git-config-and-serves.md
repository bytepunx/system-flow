---
id: T-5056
type: task
nature: improvement
title: main.status says when the main checkout has no git or no .git/config, and serves the button for it
status: backlog
parent: S-1170
owner: alex
created: 2027-01-02T12:13:03Z
updated: 2027-01-02T12:13:03Z
transitions: []
stream: S-1170
tags: [cli]
touches: [flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, design/system/flai-cli.md]
after: [T-5055]
---
# T-5056 main.status says when the main checkout has no git or no .git/config, and serves the button for it

## Work

It waits for T-5055, whose state reader and actions it uses, and which changes `design/system/flai-cli.md` too.

`main.status` asks git first, so for a folder with no git it fails with git's own error, and the page Ops › Main checkout shows that error and nothing to do.

- Read the state of the folder before asking git, and answer it as `git`: one short word for each state T-5055's reader tells apart.
- While there is no repository, or the config is missing or a folder, answer with the rest empty, in the shape it has now, with the action of T-5055 that puts it right, served in `actions`. Ask git nothing.
- For a folder inside another repository, a `.git` that is a file, and a `.git` that is no repository, there is no button, since `main.init` would refuse. Give the reason in the same words as its refusal. A project in a folder of another repository, or in a linked worktree, goes on getting the answer it gets today beside that.
- Say as `empty` that the repository has no commit yet. Today such a checkout reads as one on no branch, whose main branch flai cannot tell.
- `main.switch` reads the same part of the answer through `readCheckout`. Its refusals stay as they are.

Describe both keys under `main.status` in `design/system/flai-cli.md`.

## Done when

- [ ] Tests cover the answer for a folder with no `.git`, a missing config, and a config that is a folder, each with its served button, and show that no git command ran.
- [ ] Tests cover the three states with no button and their reason, and a repository with no commit, on which `empty` is set.
- [ ] `TestMainStatusAnswersAFailedGitAsAnError` still holds that a git command that fails is an error, never an empty answer. Its case of a folder with no git moves to the new answer.
- [ ] A checkout with its config gets the answer it got before, with the new keys beside it.
- [ ] `flai-cli.md` describes the keys, and `flai test` on the changed paths passes.

## Notes
