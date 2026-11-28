---
title: Git
updated: 2026-11-28
audience: agent
order: 70
status: active
topics: [all]
roles: [story]
---

# Git

How history is made in this repository.

## Rules

- Each story is worked on its branch, `story/S-nnnn`, in the worktree `flai stream open` creates under `.flai-cache/worktrees/`. Story commits land there; `wip/` is written in the main checkout and committed by `flai accept`.
- Use `flai stream sync` for the branch's git operations, never start a `git rebase` or `git merge` by hand: it rebases the story's branch onto `main`, and refuses a worktree with uncommitted changes. When it stops on conflicts, finishing that rebase is part of the sync: resolve each path it lists in the worktree, `git add` it, and run `flai stream sync` again, which continues the rebase, settles the stops after it as its own rebase does, and refuses while a path is unresolved, naming it; or run `git rebase --abort` to put the branch back as it was. Never run `git rebase --continue` yourself.
- When the sync warns that the branch undoes main's change to a path, its `undoes_main`, and the removal is a deliberate rewrite of main's line, name the path, as the warning gives it, in the narrative's `## Decisions` with why: that lets the orchestrator keep the removal at acceptance while `orchestration.permissions.keep_removals` is on ([ADR-0322](../adrs/0322-with-keep-removals-on-the-orchestrator-keeps-a-recorded-removal-of-main-s-lines.md)). Otherwise restore main's version with `flai stream restore S-nnnn --path <path>`.
- Close each task when it is done with `flai task done T-nnnn -m "<message>"` in the story's worktree, or the MCP tool `task_done`, with the task's documentation and work item updates in the change. It commits the task's own paths on `story/S-nnnn`: the changed paths its `touches` cover, and those no other open task covers. It leaves a path only another open task covers for that task's close, lists it, and goes on, so the tasks of one layer close apart. `-m` is needed only when there is something to commit. It then runs `flai stream sync`, moves the task to `done`, logs it in the narrative, adds the paths the commit changed to the task's and the story's `touches`, removes from them each file the task named that the branch does not change, runs `flai check --strict` scoped to the story, and answers the inbox, stopping at the first step that fails:
  - when the sync stops on conflicts, resolve each path it lists in the worktree, `git add` it, and call it again, which continues the rebase
  - when the check stops, fix what it found and call it again
  - then run the tests for what the task changed with `flai test` on those paths, and close any fix they need by calling it again
- To show that a new test fails without the change under test, check the files the change touches out from `main` into a scratch copy outside the worktree (`git show main:<path>`) and run the test against that copy, or build the old binary from `main` and run the test against it.
- Never use `git stash` in a worktree: every worktree of a clone shares one stash stack, so a stash pushed or popped in one session can take another session's work.
- Before moving a story to `review`, commit what is outstanding, run `flai stream sync` again, resolve any conflicts, and close out with `scripts/close-out.sh`, which runs the tests.
- Use conventional commit style. Commit messages name the story: subject line `<type>: [S-nnnn] what changed`, or the epic for cross-story work. Types: `feat`, `fix`, `refactor`, `perf`, `docs`, `test`, `build`, `ci`, `chore`. Body says what and why, not how; a reader should not need the diff to understand purpose.
- Commit messages end with a `Co-Authored-By:` trailer naming the model that authored the change, such as `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`, when an agent authored it.
- Avoid incomplete commits by including the documentation and work item updates with the associated code changes.
- Never force push. Never rewrite history that has been pushed. Never amend a commit that is not yours from this session. The one exception is a story's own branch under pull-request acceptance: after `flai stream sync` rebases `story/S-nnnn`, `flai serve`, never an agent, pushes it with `--force-with-lease` on the head it last pushed. Nothing else is ever forced, and an agent never force pushes.
- The only secrets, credentials, tokens, or private keys allowed in the repository are ones that work only against a local, disposable environment.
- If a real key lands in git, say so immediately; rotating it is the operator's decision.
- Do not commit generated output, build artifacts, caches, or dependency folders. If `git status` shows one, fix `.gitignore` in the same change.
- Verify the ignore rules do not hide files that must be committed. A fresh clone must build and pass `flai check --strict`.
- Never create a remote repository. Creating one, and choosing its organization and visibility, is the operator's.
- Under pull-request acceptance, flai opens and updates the story's pull request from `.github/pull_request_template.md`, filling the places it marks with the story's ID, its acceptance criteria, the definition of done, and its last `flai verify` result. Never open one yourself.
- Accepting an item merges it, moves it to done, archives it, and commits. Under local acceptance flai merges the story branch here. Under pull-request acceptance flai merges the story's pull request on the forge by the project's merge method, through `flai serve` when the token is not at hand, deletes the story branch on `origin`, and brings main up to `origin`'s. Either way nothing is tagged and nothing else is pushed: the acceptance commit reaches the remote only when published.
- Publishing is a deliberate step of its own, over everything accumulated since the last one, not tied to any single item: `git fetch`, then `flai release --pending` computes, tags, and pushes the branch and the tags, run by hand or from the board's Publish action, when the operator chooses to.
- A component's bump, once published, is the highest delivery type among everything accepted for it since its last release, not one release per item:
  - an epic contributes no bump of its own: its stories carry theirs
  - a `feature` story a minor bump
  - a `remediation` or `improvement` story, a documentation-only change, or a non-breaking dependency update a patch
  - any other component a story touched incidentally with additive, non-breaking changes contributes a patch when it publishes
  - a breaking change is never incidental and needs its own story against that component
- A `research` story is accepted like any other, and its findings (ADRs, design documents, new stories) land on `main`, but it contributes nothing to any component's next release. Releasing research builds with semver pre-release suffixes (`1.3.0-rc.1`) is a pattern to adopt when needed and is not yet defined.
- An `experiment` story records its results in a document under `design/experiments`, and is accepted like any other, but contributes nothing to any component's next release.
- Every release gets a changelog entry, naming every item a batched publish bundles, written by the release tooling where it exists and by hand in `CHANGELOG.md` otherwise.
- `CHANGELOG.md` merges by union (`CHANGELOG.md merge=union` in `.gitattributes`): union keeps both sides' lines, so two stories' changelog entries never conflict. A story writes its lines under `## Unreleased`, never under a version heading; `flai release` names that section the version and leaves a new empty `## Unreleased` above it. Union alone cannot follow a release, so after each clean rebase `flai stream sync`, `flai accept`, and the merge queue's batch write each `CHANGELOG.md` the branch changed as the main branch has it, with the branch's own lines under its top `## Unreleased`, and commit that on the branch: never put your lines back by hand, and never change a released line.
- Before committing, run `git status` and `git diff --stat` and read them. Unrelated changes are split out or explained.
- Attribution lines the operator or tooling requires go at the end of every commit message and pull request body, unchanged.

## When in doubt

- If a commit would need "and also" in its subject, it is two commits.
- If you are unsure whether something is safe to commit, it is not; ask.

<!-- system-flow:end-of-baseline -->

## Project additions

- The `Co-Authored-By:` trailer rule was decided on TH-0009.
- Releases are per component with prefixed tags: `flai/vX.Y.Z` (GoReleaser, see `flai/.goreleaser.yaml`) and `flaiover/vX.Y.Z`; the template is versioned in `template/template.yaml` and `template/CHANGELOG.md`. `flai accept <id> --by <operator> --trailer "Co-Authored-By: ..."` performs acceptance only (merge, done, archive, commit). Publishing is the one way accepted work reaches the remote (ADR-0067): `git fetch`, then `flai release --pending` (by hand, or the board's Publish action), when the operator chooses or asks an agent to; it is where a release is cut, and it refuses a clone behind its remote's tags or branch until that is fetched and merged. `flai push --pending` and the `auto-publish` host action (S-0144, ADR-0048) are the operator's shell tools outside the workflow; no agent runs them on its own. In a release, the component an accepted item delivers to (story tags `cli`, `dashboard`, `template`, or the epic's, and only a component its commits touched: tag a story with where it delivers, and when it touches two, put the main one first) gets the highest delivery-type bump among everything accepted for it since its last tag, every other touched component a patch, and design, docs, or wip-only items contribute nothing. Dependabot merges are a patch on the sub-project they touch, tagged by hand until they are items.
