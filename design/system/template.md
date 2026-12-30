---
title: Template repository
updated: 2026-12-30
status: active
topics: [template]
---

# Template repository

The template is the executable form of the standard. It lives in its own git repository, [bytepunx/system-flow-template](https://github.com/bytepunx/system-flow-template) (private, published 2026-09-17 at 1.0.0), so it can be versioned, forked, and pointed at from `flai` config. The development copy is [./template](../../template) in this monorepo; this repository points `flai` at that local path and publishes it with `flai template push` when a release bumps it (see [Publishing a template](#publishing-a-template)). How to fork, edit, test, and version it is the [template guide](../../docs/contributors/template.md).

Default source: `https://github.com/bytepunx/system-flow-template`, ref `main`. Overridable per user in `~/.flai/config.json` and per project in `system-flow.yaml`. `main` follows releases: with no `--ref`, flai applies the template's newest version tag ([Which version is applied](#which-version-is-applied), [ADR-0103](../adrs/0103-flai-new-import-and-upgrade-follow-the-template-s-releases-the-newest-version.md)).

## Structure

```text
<template repo>/
├── README.md              # about the template itself, not copied
├── template.yaml          # manifest: version, variables, prompts, layout, file rules
├── root/                  # everything below is rendered into the target repo root
│   ├── CLAUDE.md.tmpl
│   ├── README.md.tmpl
│   ├── system-flow.yaml.tmpl # sets agent: {harness: claude-code}, so a new project has a default agent (ADR-0261)
│   ├── .editorconfig
│   ├── .gitignore
│   ├── .gitattributes
│   ├── .markdownlint.yaml
│   ├── Makefile
│   ├── .github/workflows/system-flow-check.yml # CI: installs flai, runs flai check --strict and flai test --at ci
│   ├── design/ ...         # includes conventions/, the baseline agent norms, see conventions.md
│   │   └── workflows/board.md # the baseline workflow flai carries, with the validating lane (ADR-0301, ADR-0394)
│   ├── docs/ ...
│   └── wip/ ...
├── items/                 # rendered by flai at item creation time, not at project creation
│   ├── epic.md.tmpl
│   ├── story.md.tmpl
│   ├── task.md.tmpl
│   └── narrative.md.tmpl
└── projects/              # reserved for sub-project skeletons, one per kind; empty
```

## Manifest

```yaml
# template.yaml
version: 0.1.0
min_flai: 0.1.0
variables:
  - name: project_name
    prompt: Project name
    required: true
  - name: project_key
    prompt: Short project key
    default: "{{ .project_name | initials }}"
  - name: description
    prompt: One line description
    default: ""
  - name: owner
    prompt: Owner or team
    default: ""
layout:                    # renameable folders and their defaults
  design: design
  docs: docs
  wip: wip
render:
  suffix: .tmpl            # files with this suffix are rendered with Go text/template and the suffix removed
  ignore: []               # paths under root/ never rendered: exact, or filepath.Match globs; a matched directory is skipped whole
items:
  epic: items/epic.md.tmpl
  story: items/story.md.tmpl
  task: items/task.md.tmpl
  narrative: items/narrative.md.tmpl
projects: []               # parsed, not yet used: sub-project skeletons do not exist
publish:                   # the template's git home, used by flai template push
  repo: git@github.com:bytepunx/system-flow-template.git
  ref: main
```

The manifest is parsed strictly; an unknown key is an error. `version` is required. `min_flai` is printed by `flai template show` and not enforced. A `dashboard` section is accepted and ignored: a project's dashboard settings come from `root/system-flow.yaml.tmpl`.

## Variables

`flai new` and `flai import` take each variable, in manifest order, from `--var`, else its default (an empty `project_name` defaults to the target directory's name), else a prompt in a terminal. A required variable left empty, whichever way it was set, stops the command before anything is written or, for `flai import`, moved (S-0185, I-0041). `flai new` records every value in `system-flow.lock.yaml` under `vars`; `flai upgrade` renders with them, as [Upgrading a project](#upgrading-a-project) says, so a variable a fork adds survives upgrades. `flai import` writes the lock too, as `flai new` does, so an imported project records its values when it is imported (I-0302). Its hashes are the render's, kept files included: a file the repository already had and the import kept counts as the project's own wherever it differs from the template, so the next `flai upgrade` reports it as a conflict rather than replace it. Hashing the files as they are, as `--relock` does, would let that upgrade overwrite the repository's own file as unchanged baseline.

## Built-in variables

Available in every rendered file in addition to the manifest variables.

| Variable | Value |
|----------|-------|
| `.layout.design`, `.layout.docs`, `.layout.wip` | Chosen folder names |
| `.today` | `YYYY-MM-DD` UTC at render time |
| `.now` | `YYYY-MM-DDTHH:MM:SSZ` UTC at render time |
| `.template.repo`, `.template.ref`, `.template.version` | Template source being applied |
| `.id`, `.title`, `.nature`, `.parent`, `.owner` | Epic, story, and task templates only, supplied by `flai epic new`, `flai story new`, `flai task new`. Pipe `.title` through `quote` in YAML. |
| `.id`, `.title`, `.agent`, `.session` | The narrative template only, supplied by `flai stream open`. |

Item templates see `.now` and `.today` besides these, and not the manifest variables or `.layout`. A variable default that is itself a template sees the variables listed before it and the built-ins, with `.template.repo` and `.template.ref` empty. A reference to data that does not exist stops the render with the file name (`missingkey=error`).

Template functions: `initials`, `slug`, `upper`, `lower`, `quote` (YAML-safe double-quoted scalar, use it for every free-text value in YAML files). For a local template source, `.template.repo` is the absolute directory so the manifest stays meaningful from any working directory.

## Rendering rules

- Files ending in `.tmpl` are rendered with Go `text/template`. Variables are available as `{{ .project_name }}`. Layout folder names are available as `{{ .layout.design }}` and are used inside rendered files so renamed folders stay consistent.
- Every other file is copied byte for byte. It may hold `{{` as content of its own, such as a formula's input placeholder (ADR-0238 §4) or a role file's start prompt (ADR-0250), which flai fills later and the render leaves alone. So the template's render test, `TestRenderPrototypeTemplate`, looks for template syntax left behind only in a file rendered from a `.tmpl` source, or one that does not match its source byte for byte (I-0249, S-0616).
- Paths containing a layout folder name at their first segment are rewritten to the chosen name at render time, so `root/design/README.md` lands in whatever `layout.design` is.
- Rendering never overwrites an existing file unless `--force`. `flai new` and `flai import` keep an existing file and report how many they kept.
- Executable bits are preserved.

## The baseline CLAUDE.md

The entry point for an agent. It opens with a priming section that tells the agent to read `conventions/` in order, then the streams index, then the board, before any change (S-0024). The rest is a map: the layout table and pointers to `design/system`. Norms themselves live in `design/conventions/`, not here. Projects append their own sections below a marker line; `flai upgrade` replaces only the section above the marker.

## Conventions

`root/design/conventions/` holds the baseline agent norms, one file per topic with a marker line for project additions, exactly as specified in [conventions.md](conventions.md). They are copied verbatim (no `.tmpl`) so they read the same in the template repository and in projects.

## Versioning

Semantic versions in `template.yaml`. Each release is tagged `v<version>` by `flai template push --tag`. `flai` records the applied ref and version in `system-flow.yaml` and in `system-flow.lock.yaml`. Breaking changes to layout or front matter schema bump the major version and ship with a migration note in the template's `CHANGELOG.md`.

## Which version is applied

`flai new`, `flai import`, and `flai upgrade` follow the template's releases ([ADR-0103](../adrs/0103-flai-new-import-and-upgrade-follow-the-template-s-releases-the-newest-version.md)).

- **The ref.** `flai new` and `flai import` take `template.ref` from the config; `flai upgrade` takes it from `system-flow.yaml`. `--ref` wins over both, and `--template` over `template.repo`.
- **Refs that follow releases.** With no `--ref`, a ref that is empty, the template's default branch (`main`), or a version tag resolves to the newest version tag of a git template: `vX.Y.Z`, the newest in semantic version order, pre-releases excluded. A template with no version tags falls back to the ref. Another branch or a commit is used as given. A local template directory has no tags and is used as it is. The config's default `template.ref` is `main`, so a new project starts at the newest release.
- **`--ref`.** It names what to apply. `--ref 1.0.60` matches the tag `v1.0.60`. It is written to `template.ref` in `system-flow.yaml` and, by `flai new` and `flai upgrade`, to the lock.
- **The version a project is at** is the lock's, or the manifest's when there is no lock. The lock records what was applied; it is never a target.
- **The cache.** A git template is cloned into the cache once per repo and ref. A clone at a branch is fetched again before each use; a clone at a tag is reused. When the fetch fails, as offline, flai warns and uses the clone it has.

## Upgrading a project

`flai upgrade` brings a conforming repo from the version its lock records to the version [Which version is applied](#which-version-is-applied) resolves, at `template.repo` in `system-flow.yaml` or `--template` ([ADR-0015](../adrs/0015-template-lock-file.md), [ADR-0103](../adrs/0103-flai-new-import-and-upgrade-follow-the-template-s-releases-the-newest-version.md)).

With no `--ref`, it asks the operator which version to apply when `system-flow.yaml` names a different `template.ref` or `template.version` than the lock recorded, because the operator edited it, and that differs from the newest tag. A changed version names the tag `v<version>`. The choices are the version the manifest names, the newest tag, and changing nothing. An edit that equals the newest tag is applied without asking. A recorded tag equal to the lock's is not a pin: the next upgrade takes the newest tag without asking. Without a terminal, or with `--yes`, a run that would ask changes nothing and exits non-zero, naming the choices and the `flai upgrade --ref <tag>` to run. `--dry-run` says which version it would apply and whether it would ask. The version applied, chosen or not, is written to `template.ref` and `template.version` and to the lock.

`system-flow.lock.yaml`, written by `flai new`, `flai import`, and `flai upgrade`, records a sha256 per rendered path, the `topics` the template gave each marker file, and under `vars` the value of every template variable the project was last rendered with. On upgrade each template path is classified: added when absent, merged when both sides carry the baseline marker (template above, project below, except that a project's own `topics` on the file stay: [conventions.md](conventions.md#topics)), replaced when the project file still matches the lock, skipped when identical, otherwise a conflict. In a terminal each conflict offers keep, replace, or a diff; non-interactive runs need `--keep-all` or `--replace-all` and otherwise change nothing. The manifest's `template.version` and `template.applied` and the lock are updated only when no conflict is unresolved. A dirty git tree is refused unless `--force`, so the upgrade is reviewable as one diff. Upgrade never prompts for a variable. It renders with each variable the template defines, taken from `--var`, then, for the five standard variables, from `system-flow.yaml` (`name`, `key`, `description`, `owner`, `repo`; `--var` refuses these), then from the values the lock recorded (a required variable recorded empty is passed over), then from the variable's default, naming each variable that took it; a required variable left empty is named and nothing is changed (S-0185, I-0040). `--var` on a project already at the template's version re-applies it. See [Variables](#variables). `system-flow.yaml` itself is never re-rendered; only its `template` fields are updated. A file removed from the template stays in projects, unless flai lists it as retired, as the next paragraph says. `--relock` writes the lock at the current version for projects assembled by hand.

The board's workflow file, `design/workflows/board.md`, is the one rendered path upgrade adds and never writes after ([ADR-0307](../adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)). The template ships the baseline flai carries with the validating lane after review (ADR-0394 choice 10). A test holds the two the same but for the lane: its state, the transitions into and out of it, and the cluster's steps, which move from review to it. Upgrade adds it to a project that lacks it. Once the project has one, upgrade never writes it, whatever its content or the lock: it is the project's board, and a merge would replace its front matter, which is the whole workflow. When the template's file differs from the hash the lock recorded, the plan classes it `keep` and the summary says the template's baseline changed and that the operator carries the change over in a story; the new lock records the new hash, so it says so once per change.

When the template stops shipping a file, flai lists it as retired (`retiredDesign` in `flai/internal/upgrade`), and upgrade removes the project's copy if it still matches the hash the lock recorded, and drops it from the lock ([ADR-0316](../adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md) §5). A copy the project changed, one the lock has no hash for, or any copy in a project with no lock, is left and reported with why, and the lock keeps its hash, so a later upgrade removes it once the project undoes its change.

| Class | When | What upgrade does |
|-------|------|-------------------|
| `remove` | The copy matches the hash the lock recorded | Deletes it, drops it from the lock, and names it in the summary, `removed N files the template no longer ships: <paths>`, and in `--json`'s `removed` |
| `retain` | The copy differs, or the lock records no hash for it | Leaves it, prints `retain <path>: <why>` in the dry run, and keeps the hash the lock had |

The first retired file is `design/workflows/formulas/publish.md`: a publish the orchestrator starts is one `release_publish` call since S-0837, so the template no longer ships the publish formula, or `scripts/fetch.sh`, which only its fetch step ran. flai does not list `scripts/fetch.sh` as retired, so a project keeps its copy until it deletes it.

## An assisted upgrade

An assisted upgrade is a session that `flai upgrade start` begins, and that the `flai upgrade` subcommands and the `upgrade.*` host methods drive alike from the shell, the assistant, and the dashboard's Template upgrade page ([ADR-0398](../adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md)). flai cuts the branch `template-upgrade/v<to>` from main with its worktree at `.flai-cache/upgrade/worktree/`, applies the new template there as `flai upgrade --replace-all` applies it, and commits that. It then compares each file across three versions: the old template, rendered from what the lock records and counted only where its hash matches the lock's; the project's file on main; and the new template. Content both the project and the new template hold matches however it moved or was wrapped. A three-way merge writes back every project change it settles, and with no base a run only one side holds is kept. Each line shows its source by colour and icon: template blue, project green, a dropped project line deep pink, a dropped template line red, an unsettled conflict orange, and a settled block gold. The merger, a built-in role behind the `template-upgrade` host action, works each orange block in the worktree and records how it settled it. The operator restores, approves the erasure of, or discusses each block, and approves each file as it is on disk, one by one or all at once. Approvals, block decisions, and block conversations are kept under `.flai-cache/upgrade/`, never committed. `flai upgrade finish` commits the worktree on the branch and lands it on main with a `--no-ff` merge whose message summarises the upgrade: the versions, and the files added, merged, replaced, removed, and settled by hand. `flai upgrade abandon` drops the session and leaves main as it was.

### Provenance

`flai upgrade diff` shows each line's provenance before any session starts (S-1016). Three parts in `flai/internal/upgrade` make it.

- **The base.** `RenderBase` (`base.go`) renders, in memory, the template at the repository, ref, and version the lock records, with the manifest's five standard fields, then the lock's `vars`, then each variable's default, and with the lock's `applied` time, so `.today` renders as it did. When the lock's ref is a branch, or empty, it renders at the release tag of the lock's version, since a branch moves on. A rendered file is a base file only when its sha256 is the lock's; `FileReason` says why another has none. There is no base for any file without a lock, for a local template directory, or when the lock's ref, or a branch's template version, is gone from the remote, and `Reason` says which. None of these is an error.
- **The merge.** `MergeFile` (`provenance.go`) layers the project's file over the new template against the base, as `git merge-file` does: a section only one side changed takes that side, and a section both changed is a conflict whose template text stays. Before it compares, it matches lines by content: two lines are equal when their words are, whatever their indentation, spacing, or line endings; a paragraph, list item, or table row rewrapped is equal to its other form; and a run of at least three words that one side holds at another place is moved, shown at the template's place. So content both sides hold is never a block. With no base, a run one side alone holds is kept, and only a run the two sides hold differently at one place is a conflict.
- **The classes.** `Classify` classes any result against the three versions, so a file the merger or the operator wrote is classed as one the merge wrote; `MergeFile` returns the classing of its own text. A result line the template holds is `template`, marked `moved` where its run moved; any other line is `project`, since it was written for the project. A conflict stays `conflict` only while the result holds the template's whole side of it and none of the project's; otherwise what the result lost shows as `template-dropped` or `project-dropped` lines in blocks. A template line the project had deleted, or a project line that carried no change of the project's, is not dropped. Each block holds its base, template, and project text and the result line it stands after.

`flai upgrade diff` takes the plan's class of each path from `Compute`. A replaced file with no base is merged with the project's file as its base, since that file has the hash the lock records. The board's workflow file, which an upgrade never writes ([ADR-0307](../adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)), is classed with the project's file as the result.

### The upgrade session

`flai upgrade start`, `status`, `approve`, `finish`, and `abandon` run a session on the main checkout, from wherever in the repository they run (`flai/cmd/upgrade_session.go`; `session.go`, `approve.go`, and `finish.go` in `flai/internal/upgrade`). `Start` refuses while a session is open and while the main checkout has uncommitted files outside the folders flai writes. It cuts `template-upgrade/v<to>` from main's head commit, adds its worktree at `.flai-cache/upgrade/worktree`, applies the plan there with every conflict replaced, as `flai upgrade --replace-all --force` does, writes the lock and the manifest's template fields, and commits that as the branch's first commit, `chore: apply template v<to> as flai upgrade --replace-all applies it`. The project's own changes are not layered over the template at start: the merger, or a person, settles in the worktree what the project had changed before each file is approved. `Start` keeps, under `.flai-cache/upgrade/`, each changed file's base from `RenderBase` (`base/`), the new template's rendering (`template/`), and the project's file as main held it (`project/`), and writes `session.json`: the versions, ref, and repository, the branch and worktree, main's commit and the applied commit, who started it and when, whether a base was rendered or why not, and each file the plan changed with its class (add, merge, replace, conflict, or remove) and its status, pending.

`Start` and `Finish` refuse a main checkout that is not on the project's main branch, and change nothing (S-1095, [ADR-0418](../adrs/0418-a-template-upgrade-session-starts-and-finishes-only-on-the-project-s-main.md)). `storygit.RequireOnMain` tells which branch is main: the first that exists of the local branch origin's default names, `main`, `master`, and the branch checked out. The refusal names the branch checked out, main, and the way back. They refuse rather than work from main's head with another branch checked out, because the lock and the manifest are read from the main checkout and the upgrade lands there: a session cut from main ([ADR-0398](../adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md) §1) would mix the two branches. `Start` also refuses while a branch stops git from making `template-upgrade/v<to>`: one named `template-upgrade`, or one below `template-upgrade/v<to>/`. It gives the `git branch -m` that clears it, and one refusal names both faults when both hold (`RequireStartable`). `flai upgrade start` looks at the checked-out branch before it resolves the version, since the lock of another branch would answer for it.

`StatusOf` lists each file with its status, its start class, its count of lines per class from `Classify` over the worktree's file, and its count of blocks open and merged. `Approve` and `ApproveAll` record a file's sha256 on disk in the worktree, who approved it, and when; `Session.Refresh`, which status and finish call first, sends an approved file whose hash no longer matches back to pending. `Finish` refuses while a file is pending. It writes the lock's applied time and the manifest's template fields and commits the worktree on the branch, merges main into the branch when main moved since the start, sending each conflicting path back to pending and stopping with the merge in progress, and runs `flai check --strict` on the worktree. It lands the branch on main with `git merge --no-ff` in one commit that `Summary` writes: the subject `chore: upgrade the template from v<from> to v<to>`, then the paths added, merged, replaced (a conflict counts as replaced), removed, and settled by hand, a path changed on the branch since the applied commit that did not come cleanly from main, then each `--trailer`. It removes the worktree and the branch, keeps the session in `.flai-cache/upgrade/finished/v<to>.json`, clears the rest of the state, and pushes nothing. `Abandon` removes the worktree, the branch, and the state but the finished records, and leaves main as it was. `flai upgrade` with no subcommand is the in-place upgrade above.

A block is named by its file and its number among the file's blocks as `Start` left it (S-1018, `resolve.go`): `Classify` over the three copies `Start` kept, with the template's copy as the result. Since those copies never change, a block keeps its number however the worktree's file is rewritten. `StartBlocks`, which `flai upgrade status <path>` prints, gives each block with its kind, its base, template, and project text, and its decision, `open` until one is recorded, then the file's lines on disk with their classes. `Resolve`, behind `flai upgrade resolve <path> <block> --note <text> [--open]`, records a block's decision under `decisions` in `session.json`: `merged`, or `open` with `--open`, with the note, the agent, the time, and the block's hash, under the session's lock. It refuses, writing nothing, with no session open, a path the session does not hold, a block number the file lacks, and an empty note. A later resolve of the block replaces the earlier one. A decision whose block's hash no longer matches is reported as stale and applied to no block.

`flai upgrade block <path> <block>` takes one action on a block named as `Resolve` names it (S-1021, `flai/cmd/upgrade_block.go`, `blocks.go`), under the session's lock, and records its author, `FLAI_AGENT` or the operator's login, and its time. It refuses, writing nothing, with no session open, a path the session does not hold, a block number the file lacks, no action or more than one, and empty text.

- **`--restore`** (`Restore`) writes the block back at its place in the worktree's file as it is on disk now: the project's lines of a `conflict`, in place of what the file holds there, or of a `project-dropped` block, inserted; the template's lines of a `template-dropped` block, inserted. It keeps the file's line endings, and records the block `restored`. An approved file whose content the restore changes goes back to pending.
- **`--approve`** (`ApproveBlock`) changes nothing on disk and records the block `approved`: the operator accepts the erasure or the merge it holds. ADR-0398 §6 names this action `--erase` and its decision `erased`; flai names them `--approve` and `approved`, since the action can also approve a merge.
- **`--say <text>`** (`Say`) appends a message, its author, time, and text, to the block's conversation, one JSON line in `.flai-cache/upgrade/conversations/<path>/<block>.jsonl` beside `session.json`, and leaves the block's decision as it is. `Conversation` reads it back, oldest first.

A block whose decision is `merged`, `restored`, or `approved` is settled. `settle` classes each line on disk in its place `settled`, the gold class, in `StatusOf`'s counts, in `flai upgrade status <path>`, and in the host read `upgrade.file`, whatever its class would be otherwise. `StatusOf` counts each file's blocks per decision, and `StartBlocks` gives each block's conversation with its decision, which `flai upgrade status <path>` prints and `upgrade.file` answers. The host write `upgrade.block`, under the `template-upgrade` host action, runs `flai upgrade block` with `{path, block, action, text}`, action `restore`, `approve`, or `say`, with text for `say` alone.

The merger, a built-in role behind the `template-upgrade` host action, merges each session ([strategic-agents.md § The merger](strategic-agents.md#the-merger-s-1018)). `flai serve` starts it once for each session it finds open in `session.json`, in the main checkout, and again when the last message on a block's conversation is not its own. It reads each file's three copies, rewrites the worktree's file so that the project's own changes hold over the new template, and records each block with `Resolve`: `merged` with how it settled it, or `open` with why only the operator can. It answers a block's conversation with `flai upgrade block --say`. `flai guard` holds it to files under `.flai-cache/upgrade/worktree/`, never a `.git` or `.claude` folder or a `.mcp.json` there, to `flai upgrade status` and `resolve`, and to `flai upgrade block` with `--say`. It restores, approves, commits, finishes, and abandons nothing; the operator reviews its merge, approves each file, and finishes.

#### A story's rebase merge on the same model (S-1027)

[ADR-0400](../adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md). A story's rebase onto main that stops on conflicts flai cannot settle is kept on the session's model, as a rebase merge. The session code works over a `Store` (`session.go`), the upgrade's or a story's (`RebaseStore` in `rebase.go`), so `Resolve`, `Say`, `Restore`, and `ApproveBlock` serve both, and the commands reach a story's merge with `--story S-nnnn` ([flai-cli.md](flai-cli.md#a-storys-rebase-merge-in-the-sync-the-jobs-and-the-acceptance-s-1027)). The upgrade session and its `session.json` are unchanged.

- **Where it is kept.** `.flai-cache/merge/S-nnnn/` in the main checkout, git-ignored with the cache, holds the merge's `session.json`, each conflicting path's copies under `base/`, `main/`, and `story/`, and the round's conversations under `conversations/`.
- **What it records.** `RecordRebase` records the story, its worktree, its branch, the commit of main the rebase replays it onto, and the story's commit whose replay stopped. It takes each unmerged path's copies from the stop's index stages: base from stage 1, main from stage 2, the side laid down first and so the template's part, and story from stage 3, the project's part. It writes the three-way merge of each text file into the worktree in place of git's conflict markers, as the session's start merges a file, so a section both sides changed apart holds main's text and opens a conflict block. A binary file is left as git left it, pending. The same stop recorded again changes nothing.
- **Rounds.** A later stop of the same rebase opens the merge's next round. The earlier round's copies and conversations move under `rounds/<n>/`, and its files and decisions stay in `session.json` under `rounds`. A merge left open by another rebase of the story is finished as `superseded` first.
- **Approval.** A decision that settles a file's last open block approves the file at once, which the upgrade's store never does (`approvesSettled`). A file whose merge left no block is approved when the stop is recorded. `StageRebase` stages every file with `git add` in the story's worktree once all are approved, and refuses while one is pending, naming it. `Refresh` sends an approved file back to pending when its content in the worktree changed since.
- **The end.** `FinishRebase` records the outcome, `completed` or `aborted`, and moves the merge under `.flai-cache/merge/finished/S-nnnn/<time>/`.

## Publishing a template

A template developed inside another repository, as `./template` is here, is published with `flai template push`. The manifest's `publish` section names its home. The command clones the remote branch into the cache (creating the branch from the default branch if it does not exist), replaces its contents with the local template, commits with the template version in the message, pushes, and with `--tag` also pushes `v<version>`, refusing if that tag exists. It assumes push permission exists, reports git failures verbatim, never retries, and never force-pushes without `--force`. It never changes the calling project's `system-flow.yaml`. `flai release --pending` runs it with `--tag` for a template component after bumping the version, as part of publishing everything accumulated (S-0087); `flai accept` no longer bumps or publishes anything. The first publish (S-0003) used a subtree split to seed the history; every push since is a commit on top.

## Testing the template

The monorepo's CI (`make smoke`, `scripts/template-test.sh`) renders the template into a temporary directory with `flai new --template ./template` and runs `flai check` on the result, then `flai test --at ci` in it. This is the sample repo used by dashboard fixture tests.

A project made from the template runs the same in its own CI. Its `.github/workflows/system-flow-check.yml` installs the newest flai release with `install.sh`, then runs `flai check --strict` and `flai test --at ci`, and no lint or test command of its own ([ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §6). `flai test --at ci` runs the suites the workflow file's `verify_at` names for ci, which the baseline gives as `all`: every tier in `system-flow.yaml`'s `tests` but the manual ones, the markdown lint among them. A project adds a check to its CI as a tier, not as a step.
