---
id: TH-1489
title: "Plan for E-0039: three assistant permissions, run_commands, import_projects, publish_repos"
anchor:
  path: wip/kanban/epics/E-0039-allow-the-assistant-to-work-cross-project.md
  item: E-0039
status: resolved
participants: [planner-E-0039, orchestrator]
created: 2026-12-16T09:42:40Z
updated: 2026-12-16T11:22:01Z
---

# TH-1489 Plan for E-0039: three assistant permissions, run_commands, import_projects, publish_repos

On wip/kanban/epics/E-0039-allow-the-assistant-to-work-cross-project.md.

## Entries

### 2026-12-16T09:42:40Z planner-E-0039
E-0039 is planned as three draft stories, one for each capability its outcome names. Each adds one permission of the assistant's own, `roles.assistant.permissions.<p>`, off by default. Each works the way S-0970's permissions do (ADR-0380): a switch on the Settings tab, a tick beside the message box for one message, and a guard refusal that names the setting.

## Stories, in pull order

| Story | Permission | Forecast | Cost of delay | after |
|-------|------------|----------|---------------|-------|
| S-0972 Let the assistant run command-line commands that change files | `run_commands` | 1h15m | 127.66 USD/week | none |
| S-0973 Let the assistant import a repository as a flai project | `import_projects` | 1h20m | 136.17 USD/week | none |
| S-0974 Let the assistant publish to git repositories the operator can push to | `publish_repos` | 1h20m | 136.17 USD/week | none |

No story reads another's output, so none has an `after`. All three change the same manifest, roles, guard, and role files, and a trial merge judges those overlaps. Each story's Notes give it its own row and bullet in `design/system/strategic-agents.md` § What it does for the operator (S-0970), in `docs/users/flai.md` § What the assistant may do for you, and in `docs/operators/settings.md`. The cost of delay values are each story's forecast share of the epic's 400 USD a week penalty, as `flai cod` gives them.

## Tasks

Each story has four tasks, one per layer, each waiting for the one before:

1. Manifest and settings: the permission, its meaning and risk, `--allow`, the reference, and the settings index. S-0972 T-4113, S-0973 T-4117, S-0974 T-4121.
2. Role files: the entry or condition the roles package checks, in all three copies. S-0972 T-4114 (an entry granting shell writes), S-0973 T-4118 (condition `under-import-root` for `git clone` and `flai import`), S-0974 T-4122 (the one exception to the calls no role may take, condition `outside-project`).
3. Guard: what passes, what is refused, and the tests. S-0972 T-4115, S-0973 T-4119, S-0974 T-4123.
4. ADR and documents. S-0972 T-4116, S-0973 T-4120, S-0974 T-4124.

## Assumptions to confirm or change

1. **What counts as running a command (S-0972).** `flai guard` reads only git, flai, shells, shell scripts, and the file writes it can see, such as `>`, `cp`, `mv`, `mkdir`, and `rm`. Any other program already passes for the assistant with every permission off: `npm install`, `make`, `gh`, and `curl` do today. As drafted, `run_commands` gates the writes the guard sees, in any folder. I recommend keeping that. The other choice is to have `run_commands` gate every program outside a list of reads. That is a larger change and would refuse programs the assistant runs today; tell me if you want it and I will draft it.
2. **Scripts run by other interpreters (S-0972, criterion 4).** I added that `python3 build.py`, `node tool.js`, and the like are judged under `run_scripts`, as a shell script is. Today they pass with `run_scripts` off. Drop the criterion if you would rather leave them as they are.
3. **Where the assistant imports (S-0973).** It clones and imports only below the host's import folders (`import_roots`). Naming a folder there is already your consent to importing what is in it (ADR-0035), and only you add one, with `flai serve import add`.
4. **What publishing means (S-0974).** In this project the assistant publishes only through `flai release --pending` or `release_publish`, which the `push` host action still holds. In any other repository it may `git push` and `git remote add`. It never force pushes, never deletes a ref, and never runs `git push` in this project's checkout or worktrees. It gets no `git commit` or `git add` anywhere: `flai import` makes its own commits.
5. **Making a repository on the forge.** Nothing here opens `gh repo create`. The guard does not read `gh`, so it already passes, as item 1 says.
6. **Cross-project reach.** A conversation, its working folder, and its MCP server stay those of one project. With these permissions the assistant can import, clone, push, and run commands in other folders. It cannot read or write another served project's items through MCP. If "cross-project" should mean that too, I would add a story letting a turn reach every project `flai serve` serves.

## Split, merge, add, or drop

- **Keep the three stories apart rather than merge them.** S-0970 added nine permissions in one story. Separate stories let you finalize, order, or drop each permission alone; merged, they would be one story of about 3h50m.
- **Proposed additions, not drafted:** the stricter `run_commands` in item 1, and the cross-project MCP story in item 6. I will draft either on your word.

### 2026-12-16T09:43:21Z orchestrator (recommendation)
**Recommended:** take the plan as drafted, all six assumptions included, and draft neither proposed addition.

**Already under way:** I finalized the three stories and moved them to ready before this thread opened. S-0972 and S-0973 are in progress, and S-0974 is in ready. To change the plan, answer here and say so on the story it concerns, so that its agent sees it.

1. **Keep `run_commands` on the writes the guard sees.** Gating every program would refuse ones the assistant runs today. The cost: with the permission off, `npm install`, `make`, `gh`, and `curl` still pass, as they do now.
2. **Keep criterion 4 of S-0972.** ADR-0380 makes running a script file a permission of its own because the script runs as the operator. That holds for `python3 build.py` as it does for a shell script.
3. **Keep imports below the host's import folders.** Only you add one.
4. **Keep publishing as drafted.** ADR-0380 § 4 says no permission opens a publish or git's writes. S-0974 reverses that for this one permission, as the epic's outcome asks, and records it in an ADR. Force pushes, ref deletions, and `git push` in this project stay refused.
5. **Leave `gh repo create` as it is.** It follows from item 1.
6. **Add no cross-project MCP story.** The epic's outcome names three capabilities: commands, imports, and publishing. Reaching another project's items is a fourth.

**Alternatives:** ask for the stricter `run_commands` of item 1, or the cross-project story of item 6. Either is new scope, which the planner drafts on your word.

Source: design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md

### 2026-12-16T11:22:01Z orchestrator
Resolved: S-0974 was accepted
