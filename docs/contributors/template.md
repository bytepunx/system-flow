---
title: Template guide
updated: 2026-11-28
status: active
---

# Forking and editing the template

The template is what `flai new` and `flai import` render into a repository, what `flai upgrade` brings a repository up to, and where `flai` finds the bodies of new epics, stories, tasks, and narratives. This guide is for anyone who forks it for their organisation or edits it here. The design behind it is [template.md](../../design/system/template.md); the decision to lock rendered files is [ADR-0015](../../design/adrs/0015-template-lock-file.md).

The published template is [bytepunx/system-flow-template](https://github.com/bytepunx/system-flow-template). In this monorepo it is developed in [`template/`](../../template) and published from there.

## What is in a template

```text
<template>/
├── template.yaml      # the manifest: version, variables, layout, render rules
├── CHANGELOG.md       # ## Unreleased, then one entry per version
├── README.md          # about the template; never rendered
├── root/              # rendered into the repository root
│   ├── CLAUDE.md.tmpl
│   ├── system-flow.yaml.tmpl
│   ├── design/ docs/ wip/ scripts/ .github/ ...
│   └── ...
├── items/             # rendered when flai creates a work item or narrative
│   ├── epic.md.tmpl
│   ├── story.md.tmpl
│   ├── task.md.tmpl
│   └── narrative.md.tmpl
└── projects/          # reserved for sub-project skeletons; empty
```

Only `root/` reaches a new repository. Everything beside it belongs to the template.

## Fork it and point flai at the fork

1. Fork or copy the template repository. A local directory works as well as a git remote; flai treats any existing directory as a local template and anything with `://` or starting with `git@` as a remote.
2. Tell flai where it is. Pick the scope you need:

   | Scope | How | Used by |
   |-------|-----|---------|
   | One command | `--template <url-or-dir>` and `--ref <branch-tag-or-commit>` | `flai new`, `flai import`, `flai upgrade`, `flai template show` |
   | Your machine | `flai template use <url-or-dir> --ref <ref>`, which writes `template.repo` and `template.ref` in `~/.flai/config.json` | `flai new`, `flai import`, `flai template show`, `flai template update`, `flai template push` with no directory |
   | One project | `template.repo` and `template.ref` in its `system-flow.yaml`, written when the project is created | `flai upgrade`, and the item templates for new work items |

   With no `--ref`, a ref left at the template's default branch (`main`), empty, or at a release tag follows the template's releases: `flai new`, `flai import`, and `flai upgrade` use its newest `v<version>` tag ([ADR-0103](../../design/adrs/0103-flai-new-import-and-upgrade-follow-the-template-s-releases-the-newest-version.md)). A fork that wants its branch used as it is names a branch other than its default, or a commit, or has no version tags. Each release a fork tags is taken up by the next `flai upgrade` of its projects that follow releases.

3. Check the manifest parses and the variables are what you expect:

   ```bash
   flai template show --template ./my-template
   ```

A git template is cloned into `<cache_dir>/templates/`, one clone per repository and ref. A clone of a branch is fetched again each time flai uses it, so it does not go stale; offline, flai warns and uses the clone it has. A clone of a tag or a commit is reused. `flai template update` clones the source in your config again, for a clone that is broken. Commands that create work items never fetch: they use the project's template only once it is in the cache, and flai's built-in item templates otherwise.

## template.yaml

The manifest is parsed strictly: an unknown key is an error, which catches typos.

| Key | Required | What it does |
|-----|----------|--------------|
| `version` | yes | Semantic version of the template. Rendered as `.template.version` and recorded in the project's `system-flow.yaml` and `system-flow.lock.yaml`. `flai upgrade` compares it with the project's. |
| `min_flai` | no | The oldest flai the template is meant for. `flai template show` prints it; nothing enforces it yet. |
| `description` | no | One line, printed by `flai template show`. |
| `variables` | no | The values asked for at render time. See [Variables](#variables). |
| `layout` | no | Renameable top-level folders, key to default name, such as `design: design`. `flai new --layout design=architecture` renames one. See [Render rules](#render-rules). |
| `render.suffix` | no | Files ending in it are rendered as templates and lose it. Default `.tmpl`. |
| `render.ignore` | no | Paths under `root/` never rendered. See [Render rules](#render-rules). |
| `items` | no | Item type to its template file, relative to the template root: `epic`, `story`, `task`, `narrative`. A missing entry falls back to flai's built-in template. |
| `publish.repo`, `publish.ref` | no | Where `flai template push` publishes this template. |
| `dashboard` | no | Accepted and ignored. The dashboard settings a project gets come from `root/system-flow.yaml.tmpl`. |
| `projects` | no | Accepted and ignored until sub-project skeletons exist. |

## Variables

Each variable has a `name`, and optionally a `prompt`, a `default`, and `required: true`:

```yaml
variables:
  - name: project_name
    prompt: Project name
    required: true
  - name: project_key
    prompt: Short project key
    default: "{{ .project_name | initials }}"
```

`flai new` and `flai import` choose each value, in the order the variables are listed:

1. A `--var name=value` wins. A name the manifest does not define is an error.
2. Otherwise the default. A default containing `{{` is itself a template and can use any variable listed before it and the [functions](#functions). An empty `project_name` defaults to the target directory's name.
3. In a terminal, without `--defaults`, flai prompts with `prompt` and the default filled in. Anywhere else the default is taken without asking.
4. A `required` variable that is empty, whether given with `--var`, defaulted, or prompted, stops the command before anything is written, and names it.

Every variable defined in the manifest is available in every rendered file, as `{{ .name }}`, even when its value is empty.

`flai new` records the value of every variable in the project's `system-flow.lock.yaml`, under `vars`. `flai upgrade` never prompts. It renders with each variable the new template version defines, choosing, in order:

1. A `--var name=value` given to `flai upgrade`. A name the manifest does not define is an error.
2. For the five variables the template ships with, the project's `system-flow.yaml`: `project_name` from `name`, `project_key` from `key`, `description`, `owner`, and `repo_url` from `repo`. Change these there; `--var` refuses them.
3. The value `system-flow.lock.yaml` recorded.
4. The default, for a variable added since the project last rendered.

A required variable recorded empty takes its default when the new version gives it one. Upgrade names each variable that took its default. A `required` variable still empty is named, and the upgrade stops before it changes anything: run it again with `--var`. `--var` on a project already at the template's version re-applies that version with the new value. The lock then records the values the upgrade rendered with, so a value given once is kept.

A project made before flai recorded variables (S-0185), assembled by hand, or made with `flai import` has no recorded values until its first `flai upgrade` or `flai upgrade --relock`. Until then a variable you added takes its default, which upgrade names, or `--var`. Give the value the project was made with, as `--var`, when the default is not it.

So a variable you add to a fork works in projects made before it: give it a default they can live with, or say in the changelog entry which `--var` to pass. A new `required` variable with no default, or an optional one made `required`, stops the upgrade of every project that has no value for it until it passes `--var`: treat it as a breaking change.

### Built-in data

Available in every file under `root/` and in variable defaults, besides the variables:

| Data | Value |
|------|-------|
| `.layout.<key>` | The folder name chosen for each `layout` key |
| `.today` | Render date, `YYYY-MM-DD`, UTC |
| `.now` | Render time, `YYYY-MM-DDTHH:MM:SSZ`, UTC |
| `.template.repo` | The template source; the absolute directory for a local template. Empty in variable defaults. |
| `.template.ref` | The ref rendered; empty for a local template or the default branch. Empty in variable defaults. |
| `.template.version` | `version` from the manifest |

### Functions

| Function | Does | Example |
|----------|------|---------|
| `quote` | YAML-safe double-quoted string. Use it for every free-text value in a YAML file. | `name: {{ .project_name \| quote }}` |
| `initials` | First letter of each word, lower case | `system-flow` gives `sf` |
| `slug` | Lower case, runs of other characters become `-` | `My Project!` gives `my-project` |
| `upper`, `lower` | Change case | `{{ .project_key \| upper }}` |

Everything else in Go [text/template](https://pkg.go.dev/text/template) works: `if`, `with`, `range`, comparisons. A reference to data that does not exist, such as a misspelt variable, stops the render and names the file and line.

## Render rules

flai walks `root/` and, for every path under it:

- A path matching a `render.ignore` pattern is skipped; a matching directory is skipped with everything in it. Patterns are relative to `root/`, matched exactly or with Go [`filepath.Match`](https://pkg.go.dev/path/filepath#Match), where `*` does not cross `/`.
- A file ending in `render.suffix` is rendered with the variables and built-in data, and written without the suffix: `root/README.md.tmpl` becomes `README.md`.
- Every other file is copied byte for byte, dotfiles included.
- The file mode is kept, so a script committed as executable in the template is executable in the project. Git records the executable bit; set it with `git update-index --chmod=+x` on hosts that lose it.
- A path whose first folder is a `layout` default is written under the chosen name: with `--layout design=architecture`, `root/design/README.md` becomes `architecture/README.md`. Only the first folder is renamed and only the path; a file that mentions the folder in its text says `{{ .layout.design }}` and ends in `.tmpl` so the text follows.
- An existing file is kept, not overwritten, unless `--force`. `flai new` reports how many it kept.
- Every directory is created, but git does not keep empty ones; put a `README.md` in a folder that must exist.

To add a file, put it under `root/` where it should land. Give it the suffix only if it uses the data.

## Files a project changes: the marker and the lock

Rendering is not the end of a file's life: `flai upgrade` renders the template again, in memory, and decides per path what to do.

| The project's file | Upgrade |
|--------------------|---------|
| Missing | Adds it |
| Identical to the new render | Leaves it |
| Carries `<!-- system-flow:end-of-baseline -->`, and so does the template's | Takes the template's text above the marker and keeps the project's from the marker down. The one exception is `topics` in the front matter: the lock records the topics the template gave the file, and a project's topics that differ from them are kept |
| Unchanged since it was rendered, by the hash in `system-flow.lock.yaml` | Replaces it |
| Anything else | Reports a conflict: keep, replace, or diff in a terminal; `--keep-all` or `--replace-all` otherwise |

`system-flow.yaml` is the project's from the moment it is rendered; upgrade only updates its `template` fields.

A file you delete from the template stays in the projects that have it. flai removes a project's copy only for a file it lists as retired, in `retiredDesign` in `flai/internal/upgrade`, and only while the copy still matches the hash the lock recorded; a changed copy is left and reported, with why ([ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md) §5, [template.md](../../design/system/template.md#upgrading-a-project)). The first is `design/workflows/formulas/publish.md`, which the template stopped shipping with `scripts/fetch.sh` in S-0837. The template now ships two formulas, `import` and `analysis-cadence`. To retire a file of your own fork from projects, say in the changelog entry that projects delete it.

So, when you edit:

- Put text every project must share above the marker in `CLAUDE.md.tmpl` and in each `design/conventions/` file, and leave the space below it (`## Project additions`) for projects. Keep exactly one marker per file; `flai check` fails a convention file without one.
- Expect a conflict in every project that edited a file with no marker. Add a marker to a file projects are meant to extend.
- A file you remove from the template is not removed from projects.

## Item templates

`items/` holds the templates `flai epic new`, `flai story new`, `flai task new`, and `flai stream open` render. They see item data only, not the project's variables:

| Template | Data |
|----------|------|
| `epic`, `story`, `task` | `.id`, `.title`, `.nature`, `.parent`, `.owner`, `.now`, `.today` |
| `narrative` | `.id`, `.title`, `.agent`, `.session`, `.now`, `.today` |

The output must be a valid work item or narrative: the front matter in [work-hierarchy.md](../../design/system/work-hierarchy.md) and [agent-narrative.md](../../design/system/agent-narrative.md), then a `# <ID> <Title>` heading. Quote the title in front matter with `{{ .title | quote }}`. The sections below the heading are yours to choose; the dashboard's new-item form starts from them.

## Testing a change

Render into a scratch directory and check the result:

```bash
flai new /tmp/sample --template ./my-template --defaults --no-git
flai check /tmp/sample --strict
```

`--defaults` exercises every default; add `--var` and `--layout` to exercise the rest. Then test the path existing projects take, from the last published version to your working copy:

```bash
flai new /tmp/old --template <url> --ref v1.2.0 --defaults
cd /tmp/old && git add -A && git commit -qm init
flai upgrade --template /path/to/my-template --dry-run
```

The dry run lists what each file would get. Run it without `--dry-run` and `flai check --strict` again to see the result.

In this monorepo, `make smoke` renders `template/` and checks it, and CI runs it on every change.

## Versioning

The version is the `version` line of `template.yaml`, with an entry in `CHANGELOG.md` for each one. Changes not yet released are listed under `## Unreleased` at the top of the changelog, never under a version heading. `CHANGELOG.md` merges by union (`CHANGELOG.md merge=union` in `.gitattributes`), so two branches that each add lines there never conflict ([ADR-0228](../../design/adrs/0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md)). A branch rebased across a release has its lines put back under the top `## Unreleased` by `flai stream sync` and `flai accept`, since union alone would keep the released section's old heading ([ADR-0257](../../design/adrs/0257-a-rebase-of-a-story-branch-puts-the-branch-s-own-changelog-lines-back-under-the.md)).

| Change | Bump |
|--------|------|
| A layout folder, a front matter field, a variable projects rely on, or anything else a project must migrate by hand | Major, with a migration note in the changelog entry |
| A new file, section, or convention rule projects take without editing | Minor |
| Wording, a fix, a rule clarified | Patch |

In a fork, bump the version and rename `## Unreleased` to `## <version> - <date>` by hand, with a new empty `## Unreleased` above it, then publish it and tag it `v<version>`: `flai template push --tag` does both, and a template that is its own repository is tagged by hand. The tag is the release. A project whose `template.ref` follows releases moves to it with `flai upgrade` and nothing else, and `flai new` and `flai import` make new projects at it; once a template has version tags, a version on its default branch that is not tagged reaches only a project that names a commit. A project goes to an older release with `flai upgrade --ref <tag>`, or by naming it in `system-flow.yaml` and choosing it when `flai upgrade` asks; the next `flai upgrade` with no `--ref` takes the newest release again ([Upgrade to a newer template](../users/flai.md#upgrade-to-a-newer-template)).

In this monorepo the release tooling does both. `template/` is a component of kind `template` in `system-flow.yaml`; a story tagged `template` that changes it writes its lines under `## Unreleased` and bumps the version by its nature when the next release is computed, per [git.md](../../design/conventions/git.md). `flai release` names `## Unreleased` the version, with its own lines above the stories', and leaves a new empty `## Unreleased` above it. Changes to conventions land in `design/system` first, then in `template/root/design/conventions/`, then above the marker in `design/conventions/`, in the same story.

## Publishing

A template developed inside another repository, as `template/` is here, is published to the repository named by `publish.repo` and `publish.ref`:

```bash
flai template push ./template --dry-run   # list the changes and the commit message
flai template push ./template --tag       # push, and tag v<version>
```

The command clones the branch (creating it if missing), replaces its contents with the local template, commits with the version in the message, and pushes. `--tag` refuses a tag that exists. `--remote` and `--ref` publish somewhere else; `--force` force-pushes and replaces a tag, and needs the same care as any force push. A template that is its own repository needs none of this: commit, tag `v<version>`, push.

In this monorepo publishing is part of releasing: `flai release --pending` and the board's Publish action bump `template/` when an accepted item released it, push this repository, and then run `flai template push --tag`. `flai push --pending`, the operator's shell tool outside the workflow ([ADR-0067](../../design/adrs/0067-accepted-work-reaches-the-remote-only-when-it-is-published-and-agents-publish.md)), does the same with `--publish` and the `auto-publish` host action on; without `--publish` it leaves the template repository behind, so run `flai template push ./template --tag` after it.
