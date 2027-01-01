---
id: ADR-0434
title: "The operator's assistant writes documents under the design and docs folders through flai's own saves, on the main checkout, only while edit_documents is on or allowed for the message, never the files under the design folder's workflows, and flai doc save with no hash creates a document that is absent"
status: accepted
date: 2027-01-01
supersedes: []
superseded_by: []
refines: [ADR-0023, ADR-0380, ADR-0382]
---

# ADR-0434 The operator's assistant writes documents under the design and docs folders through flai's own saves, on the main checkout, only while edit_documents is on or allowed for the message, never the files under the design folder's workflows, and flai doc save with no hash creates a document that is absent

## Context

The operator asked the assistant to work on a design document and it could not (I-0624). Another project's operator asked it to record an ADR and it could not (I-0585). [ADR-0380](0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md) § 4 keeps a file edit out of its reach whatever its permissions, and its role file grants none of the commands that change a document: `flai doc save`, `flai file save`, and `flai adr`.

`run_commands` ([ADR-0382](0382-the-assistant-s-shell-commands-write-files-in-any-folder-only-while-run.md)) lets its shell write most files under the design folder. What it writes that way is not checked, no hash shows that somebody else changed the file meanwhile, and nothing commits it. The assistant may not commit in this project, so the change waits in the main checkout for the operator. Code it runs is refused when its text names a closed file such as `system-flow.yaml`, which many design documents do.

The dashboard's editor has solved this already. [ADR-0023](0023-dashboard-edits-are-saved-through-flai.md) has it save through `flai doc save`, which checks the result, puts the old content back when the check finds something new, refuses a file that changed since it was read, and commits the one path. It replaces a document that exists and makes no new one, while `flai file save` has made an absent file on an empty hash since [ADR-0164](0164-a-component-s-examples-are-named-sets-of-props-in-one-json-file-per-component.md).

What the assistant may edit was asked on the thread [TH-1825](../../wip/threads/TH-1825-plan-for-s-1131-six-tasks-in-five-layers-forecast-2h16m-and-two-questions-what.md). The operator confirmed the orchestrator's recommendation there, which is this decision's scope.

## Decision

**The operator's assistant writes documents under the design and docs folders through flai's own saves, on the main checkout, only while edit_documents is on or allowed for the message, never the files under the design folder's workflows, and flai doc save with no hash creates a document that is absent.** This refines ADR-0380 § 2 and § 4 with one more permission and what it opens, ADR-0382 § 2 with flai commands that write what the shell may not, and ADR-0023 with a document's creation.

### 1. The permission

`roles.assistant.permissions.edit_documents` is `true` or `false`, off by default, and the assistant's alone. The operator sets it, lists it, and allows it for one message as they do the others. It gives no other permission, and no other gives it: `run_commands` opens no save, and `edit_documents` opens no shell write.

### 2. What it opens

| Command | What it does |
|---------|--------------|
| `flai doc save <path>` | Replaces or creates a markdown document. |
| `flai file save <path>` | Replaces or creates a file that is not markdown, such as a component's examples. |
| `flai adr new`, `flai adr accept`, `flai adr topics` | Records a decision, accepts it, and sets its topics. |

Each runs on the main checkout, runs `flai check` on the result, and refuses what the check finds. The saves commit their one path, and `flai adr` its own with `--autocommit`, unless the project sets `dashboard.autocommit: false`. So neither save takes `--no-commit`, and `flai adr` needs `--autocommit` unless it only prints its template: nothing is left uncommitted for somebody else to find.

The role file grants the two saves under the condition `under-documents`: the path lies under the design or the docs folder the manifest names, once it is cleaned and its links are followed, and outside what § 3 closes. It grants the three `flai adr` commands under `on-main`: the line gives `--autocommit`, no `--commit`, and no `--story`. Neither condition stands under another permission.

Reading needs no permission. `flai file show` and `flai doc lint` are reads for every role, as `flai doc show` is.

### 3. What stays closed

- **The design folder's `workflows/`.** It holds the role files, which say what the assistant may do, and the board and the formulas, which say what flai runs. A story changes them. Otherwise the assistant could widen its own permissions.
- **The `wip/` folder.** Work items, threads, and narratives have commands of their own, which the assistant has.
- **A file outside both folders**, though `flai file save` reaches one the manifest names, such as a stylesheet or the kluster's configuration. It is not a document. One is written all the same: a save of the design token file writes the stylesheet flai makes from it, and commits both.
- **A story's worktree**, so neither save takes `--story`. A story's branch is its agent's.
- **`Edit`, `Write`, and the shell's writes**, which the permission does not open: they skip the check, the hash, and the commit.
- **What flai refuses every editor.** An accepted ADR's words, an issue's file, and a generated file stay as ADR-0023 and the commands that own them have it.

### 4. A new document

`flai doc save` with no `--hash` creates a markdown file that is absent, with its folders, as ADR-0164 has it for other files. On a file that exists it is refused as a conflict, exit 3, with the current content and hash. When the check refuses the new document, the file and the folders made for it are removed.

It creates only under the design and docs folders. Where another command makes the files it refuses, and names the command: under `wip/`, and in the design folder's `adrs`, `issues`, and `digest`. A path is judged as it is written and by where its links lead. The host API's `doc.save` still asks for a hash, so the dashboard creates nothing it did not before.

### 5. How the assistant uses it

Its role file has it read the document and its hash first, save with that hash, and on a conflict read again rather than save over the other change. It writes what the operator asked for and no more. It accepts an ADR only when the operator says so, since nobody edits an accepted one.

In `design/conventions/` it writes only below the marker that ends the baseline, as every agent does: the text above it comes from the template. That is an instruction, not a check.

## Consequences

- The operator asks for a change to a design document in a conversation, and it is checked and on main in one turn, or after one question while the permission is off.
- With the permission on, the assistant can rewrite any design or users' document on main with no review before it lands. Each save is a commit of one path, so it can be seen and reverted.
- A convention's project additions are open to it. They are rules every agent works by, so the setting's risk says so.
- Anybody, and any session that may run `flai doc save`, can now create a document with it.
- A project whose `assistant.md` names one of the five commands plainly, with no condition, gets a `roles.grant` error from `flai check`, and the entry grants nothing. Another role's file may still name them so.
- A line that names `xargs`, `parallel`, or `find -exec`, or on which a script or another program runs the same command again, is refused beside one of these commands, since what runs may have words the line does not show. This holds for the assistant's pushes, commits, releases, and packages too.
- A project whose role file predates this has the old grants until `flai upgrade`, and `flai check` warns of the setting that is on and allows nothing.

## Alternatives considered

- **Open `design/workflows/` too.** The assistant could then grant itself every other permission with one save. ADR-0382 closes `workflows/roles` to its shell for the same reason.
- **Open the design folder alone.** It is the issue's own wording. The same commands save both folders by the same rules, and the docs folder would be left to the shell, unchecked and uncommitted.
- **Open `Edit` and `Write` on the two folders with the role file's `files`.** The writes skip the check, the hash, and the commit, and `files` cannot be allowed for one message.
- **Let the assistant commit in this project under `run_commands`.** Nothing would check what it commits, and the guard would have to tell its paths from everybody else's in the main checkout.
- **Grant the saves under `run_commands`.** An operator who wants documents edited would have to open every folder on the host.
- **Grant them with no permission, as drafts and threads are.** A document on main reaches every story's branch at its next sync, and no one reviews it first. Drafts change nothing until the operator finalizes them.
- **Have the assistant file a story for each change.** It is what it does today, and a one-line correction then waits for a story's agent and an acceptance.
- **Add a command of its own, such as `flai doc new`.** It would be the same checks and commit behind a second name, while `flai file save` already creates with no hash.
