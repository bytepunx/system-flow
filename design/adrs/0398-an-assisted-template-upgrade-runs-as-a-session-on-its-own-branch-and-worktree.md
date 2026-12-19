---
id: ADR-0398
title: "An assisted template upgrade runs as a session on its own branch and worktree, compares each file across the old template, the project, and the new template, has a merger agent layer the project's changes over the new template block by block, keeps per-file approvals and per-block decisions under .flai-cache, and lands on main in one summarising merge commit once every file is approved"
status: accepted
date: 2026-12-19
supersedes: []
superseded_by: []
refines: [ADR-0015]
topics: [template, cli, dashboard]
---

# ADR-0398 An assisted template upgrade runs as a session on its own branch and worktree, compares each file across the old template, the project, and the new template, has a merger agent layer the project's changes over the new template block by block, keeps per-file approvals and per-block decisions under .flai-cache, and lands on main in one summarising merge commit once every file is approved

## Context

`flai upgrade` applies a newer template to a project in place, in the main checkout ([template.md § Upgrading a project](../system/template.md#upgrading-a-project)). It classes each rendered path against `system-flow.lock.yaml` ([ADR-0015](0015-template-lock-file.md)). A file the project changed since the template wrote it is a conflict. The operator keeps it, replaces it, or reads a diff, one file at a time in a terminal, or picks `--keep-all` or `--replace-all` for every file at once. Keeping loses the template's change. Replacing loses the project's, such as its own build and test tiers. Nothing layers one over the other. E-0042 names this: an operator who does not want to merge every template file by hand cannot take a new template's features. The upgrade also runs only in a shell (I-0487): no page shows that a newer template is out or applies it, and the guard refuses `flai upgrade` to the operator's assistant.

ADR-0015 rejected a three-way merge because the old template and the variables it was rendered with were not kept. The lock has kept every variable's value under `vars` since S-0185, and it keeps a sha256 per rendered path. A git template's old version can be cloned at the ref the lock records. So for most files the old template's version can be rendered again, and the lock's hash proves it is the file the template wrote.

The epic asks for an interactive flow:

1. a branch on which the template is applied with `--replace-all`;
2. a merge agent that layers the project's changes over the new template;
3. a page listing the files in a rail, each with its approval status;
4. each line coloured, with an icon, by where it came from;
5. collapsible blocks under the lines a merge drops or cannot settle, with buttons to restore the original, approve the erasure, or discuss the merge, a settled block turning gold;
6. per-file approval of the file as it is on disk, an approve-all, and, once every file is approved, a commit on the branch and a merge onto main with a commit that summarises the upgrade.

### Choices for the operator

TH-1553 asked the operator seven choices, each with a recommendation. The orchestrator recommended all seven as recommended. The operator answered choice 6 otherwise and left the other six as recommended: "I do not want to see every line/block as different when there are bound to be matching contents between a project and new template's files. Can we avoid showing blocks as different when their equivalent content exists in the template and the project?" §2 records that answer: content that both the project and the template hold is never a block, with a base or without one.

1. **The merge agent.** A new built-in role, `merger`, started by `flai serve` behind a new host action, `template-upgrade` (recommended); or a story made from a formula whose story agent merges.
2. **A session's state.** Under `.flai-cache/upgrade/` in the main checkout, never committed (recommended); or committed on the upgrade branch as a file the finishing commit removes.
3. **A block's discussion.** A conversation kept with the session's state, which the merger answers through flai (recommended); or a thread with a new anchor of path and line range.
4. **Deep pink and red.** Deep pink is a project line the merge drops, red a template line the merge drops (recommended).
5. **Landing on main.** A merge commit, `--no-ff`, whose message is the summary (recommended); or one squashed commit.
6. **No base.** Every line that differs from the new template is orange and opens a block (recommended); or the session refuses to start and names `flai upgrade --relock`. Answered otherwise: content both sides hold is matched however it moved or was wrapped, a run only one side holds is kept, and only a run both sides changed apart is orange.
7. **Names.** `flai upgrade` keeps its flags and gains the session's subcommands, the host methods are `upgrade.*`, and every name the operator sees says "template upgrade" (recommended); or a new top-level command, `flai template-upgrade`.

## Decision

**A template upgrade the operator wants help with runs as a session: flai cuts a branch and a worktree from main, applies the new template there as `flai upgrade --replace-all` applies it, layers the project's own changes back over it wherever a three-way merge against the old template settles them, and leaves the rest to a merger agent and the operator, block by block. The operator approves each file as it is on disk, and once every file is approved flai lands the branch on main in one merge commit whose message summarises the upgrade.** This refines [ADR-0015](0015-template-lock-file.md): the lock now serves a three-way merge where it can render the old template. `flai upgrade` with its flags and no subcommand still upgrades in place, as before.

### 1. The branch and the worktree

- `flai upgrade start` begins a session. A project has at most one session; `start` refuses while one is open, naming it.
- It resolves the version to apply as `flai upgrade` does, with `--ref` and `--var` ([template.md § Which version is applied](../system/template.md#which-version-is-applied)). It refuses when the lock's version is already that version and no `--var` is given.
- It creates the branch `template-upgrade/v<to>` from main's head commit and its worktree at `.flai-cache/upgrade/worktree/`. Uncommitted files in the main checkout are not in it; `start` names those outside the folders flai writes.
- In the worktree it applies the new template as `flai upgrade --replace-all --force` applies it: added files are added, marker files merged, files the project left alone replaced, retired files removed, and every conflict replaced by the template's file. The lock and the manifest's `template` fields are written there. flai commits the result on the branch as `chore: apply template v<to> as flai upgrade --replace-all applies it`.
- Main and the main checkout are untouched until `finish` lands the branch.

### 2. The three versions and the merge base

Each file the template renders is compared across three versions:

| Version | What it is |
|---------|------------|
| base | The old template's file: the template rendered at the repository, ref, and version the lock records, with the variables the lock records under `vars`, the manifest's five standard variables, and each variable's default for one the lock lacks, as `flai upgrade` renders |
| project | The project's file on main |
| template | The new template's file, as `start` rendered it |

- A base file counts only when its sha256 equals the hash the lock records for that path. Otherwise that file has no base: the render is not what the template wrote, because a variable or a rule changed.
- No base can be rendered for the whole project when there is no lock, when the template is a local directory, which holds only its current version, or when the lock's ref is gone from the remote. `start` says which, and the session runs with no base for every file.
- Where a file has a base, flai merges base, project, and template line by line, as `git merge-file` does. Each hunk the merge settles is written into the worktree's file. Each hunk where both sides changed the same base lines is a conflict: the template's text stays on disk, and the hunk opens an orange block.
- Content both the project and the template hold is never a block (choice 6). Before flai classes a line, it matches the two files' lines by content, wherever they stand:
  - lines equal once trailing whitespace, indentation, and line endings are set aside are equal;
  - a markdown paragraph, list item, or table row is equal to another when their words are the same in the same order, however they are wrapped;
  - a run of lines one side holds at one place and the other side at another is moved, not changed: it is shown at the template's place, as a `template` line marked moved, with no block.
- Where a file has no base, flai compares the project's file with the template's after that matching:
  - a run only the template holds stays on disk as `template` lines;
  - a run only the project holds is written into the worktree's file at its place, as `project` lines;
  - only a run where the two sides hold different lines at the same place is orange, one block per run.
  The approval shows each kept run by its colour, so a template line the project had deleted, or a project line the template had removed, is seen before the file is approved.
- A file only the project changed comes back whole: base and template agree, so the merge takes the project's lines.

### 3. Line classes

flai classes each line of a worktree file, and each line a merge dropped, from the three versions and the file on disk. It classes them again at every read, so a hand edit in the worktree shows at once.

| Class | Colour | Icon (Lucide) | A line that |
|-------|--------|---------------|-------------|
| `template` | contrast blue | `layout-template` | comes from the new template and that the project did not change, lines the new version adds included |
| `project` | green | `user-pen` | the project added or changed against the base and that the file keeps |
| `project-dropped` | deep pink | `user-minus` | the project added or changed and the file no longer holds. Shown in its block, not on disk |
| `template-dropped` | red | `file-minus` | the new template has and the file no longer holds. Shown in its block, not on disk |
| `conflict` | orange | `triangle-alert` | lies in a section both sides changed, or, with no base, where the two sides hold different lines at the same place, and that no one has settled |
| `settled` | gold | `check-check` | lies in a block that has a decision |

- Deep pink and red should be rare: a clean merge drops nothing. Each run of such lines opens a block, as an orange section does (choice 4).
- The icon carries the class, so colour is never the only signal. The dashboard adds the six colours to its own token layer, each meeting 4.5:1 for text in light and dark.

### 4. The merger

- `merger` is a built-in role, in [ADR-0207](0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)'s format: `design/workflows/roles/merger.md`, with role verb `merge`, `item: none`, `works_story: false`, and `charge: none`. Its agent is `roles.merger.agent`, merged over the project's `agent`.
- It runs behind a new host action, `template-upgrade`, off by default, the one switch for the whole flow from the dashboard: the merger's runs and the host methods that write.
- Its trigger is `asked`. `start` asks for a run once flai's own merge leaves an orange block, and each message the operator writes on a block asks for one. One run works every open block it was asked about and ends. Each run resumes the session's harness session, as the assistant's turns do ([ADR-0373](0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md)), so it keeps what it read between messages.
- It writes only two things. Files under `.flai-cache/upgrade/worktree/`, its role file's one `files` entry. And the session's state, only through two commands: `flai upgrade resolve` and `flai upgrade block` with `--say`. A new condition flai implements, `say-only`, holds its `flai upgrade block` to `--say`. It commits nothing, edits nothing under `.claude/` or `.mcp.json`, whose blocks wait for the operator, and runs no other session command.
- For each open block it rewrites the section in the worktree so that the project's intent holds over the new template, then records it with `flai upgrade resolve <block> --note "<how>"`. That sets the block's decision to `merged`, with the note, and the block turns gold. When it cannot settle a block, it says why with `flai upgrade block <block> --say "<text>"` and leaves the block open for the operator.
- Without `flai serve`, or with the host action off, the session works without it: orange blocks wait for the operator's restore or erasure.

### 5. The session's state

- A session's state is kept in the main checkout under `.flai-cache/upgrade/`, git-ignored and never committed (choice 2): `session.json`, and `conversations/<block>.jsonl` with one line per message. `flai upgrade` writes them, under a lock of their own.
- `session.json` holds the versions from and to, the ref, the branch, the worktree, who started it and when, whether a base was rendered, and per file its path, its class from `start`, and its status, `pending` or `approved`. An approved file keeps the sha256 it was approved at and who approved it and when.
- Per block it holds an ID, `B-<n>`, numbered across the session; its file; its kind, `project-dropped`, `template-dropped`, or `conflict`; its hunk in the three versions, by which flai finds its lines again after an edit; and its decision, `open`, `restored`, `erased`, or `merged`, with who made it, when, and the merger's note.
- A block's conversation is kept with the state, not as a thread (choice 3): threads anchor on main's files by heading, and a block lives in the worktree's file by its hunk. Each message records its author, `FLAI_AGENT` or the operator's login, its time, and its text.
- A file is approved as it is on disk in the worktree: `flai upgrade approve <path>...`, or `--all` for every pending file. Approving a file with an open block takes the disk's text for it: each open block is recorded `erased`, and the approval names those blocks. A file that changes on disk after its approval goes back to `pending`.

### 6. Block actions

| Action | Command | What it does to the file | What it does to the state |
|--------|---------|--------------------------|---------------------------|
| Restore the original | `flai upgrade block <block> --restore` | Puts back the lines the merge dropped: the project's lines for a deep pink block or an orange one, the template's for a red one, at the block's place | Decision `restored`, by the operator; the block's lines turn gold; the file goes back to `pending` if it was approved |
| Approve the erasure | `flai upgrade block <block> --erase` | Nothing: the file keeps what is on disk | Decision `erased`; the block turns gold |
| Discuss the merge | `flai upgrade block <block> --say "<text>"` | Nothing at once; the merger may rewrite the section and resolve it | Appends the message to the block's conversation; the operator's message asks for a merger run |

A decided block may be opened again with `--reopen`, which keeps its conversation.

### 7. How a session ends

- `flai upgrade finish` lands the session once every file is approved. It refuses while a file is pending, naming the files.
- It checks each approved file's sha256 on disk again, and sends back to `pending` any that changed.
- When main has moved since `start`, it merges main into the upgrade branch in the worktree. A path that conflicts goes back to `pending` with an orange block, and `finish` stops.
- It runs `flai check --strict` in the worktree and refuses on an error finding.
- It commits the worktree on the branch as `chore: layer the project's changes over template v<to>`.
- It lands the branch on main with `git merge --no-ff` in the main checkout (choice 5), committing the main checkout's uncommitted files under `wip/` and the design folder first, as an acceptance does ([ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)). It refuses when another uncommitted file is one the upgrade changes. The merge commit's subject is `chore: upgrade the template from v<from> to v<to>`. Its body lists the paths added, merged, replaced, removed, and settled by hand, each with a count; settled by hand names the files with a block the operator decided, restored or erased, and the blocks the merger resolved. It ends with the operator's attribution lines.
- It then removes the worktree and the branch, and moves `session.json` to `.flai-cache/upgrade/finished/v<to>.json` for the record. It pushes nothing: the commit reaches the remote when the operator publishes.
- `flai upgrade abandon` ends a session without landing it: it stops a merger run, removes the worktree and the branch, and deletes `.flai-cache/upgrade/` but `finished/`. Main is as it was.

### 8. Commands and host methods

`flai upgrade` with no subcommand keeps every flag and upgrades in place. The session is its subcommands (choice 7):

| Command | Host method | Host action | What it does |
|---------|-------------|-------------|--------------|
| `flai upgrade start [--ref] [--var]` | `upgrade.start` | `template-upgrade` | §1, §2; asks for a merger run when a block is open |
| `flai upgrade status` | `upgrade.status` | none | The session, its files with class and status, and its blocks with decision |
| `flai upgrade diff [<path>]` | `upgrade.file` | none | A file's lines with their classes and its blocks with their conversations; with no session, what an upgrade would do, rendered in a scratch folder |
| `flai upgrade approve <path>... \| --all` | `upgrade.approve` | `template-upgrade` | §5 |
| `flai upgrade block <block> --restore \| --erase \| --say \| --reopen` | `upgrade.block` | `template-upgrade` | §6 |
| `flai upgrade resolve <block> --note` | none | `template-upgrade` | The merger records a block it merged (§4) |
| `flai upgrade finish` | `upgrade.finish` | `template-upgrade` | §7 |
| `flai upgrade abandon` | `upgrade.abandon` | `template-upgrade` | §7 |

- Every command takes `--json`, which prints what the host method answers, so the shell, the assistant, and the dashboard drive one session.
- `flai serve` tells the dashboard when a session's state changes, as it tells it of an assistant's turn, so an open page follows the merger's work live.
- The dashboard's page is Template upgrade. Every name the operator sees says "template upgrade", apart from `flai self-upgrade`, `flai host upgrade`, the auto-upgrade, and the Updates page, which concern flai and flaiover releases.
- The assistant drives a session through the same commands while a new permission, `roles.assistant.permissions.upgrade_template`, is on or allowed for the message; `status` and `diff` are reads it always has.

## Consequences

- A template upgrade no longer forces a choice between losing the template's change and losing the project's. A three-way merge settles most files with no agent, and the merger and the operator settle the rest where they can see each line's source.
- The operator can take a template upgrade from the dashboard, which removes the shell trip I-0487 records.
- One new built-in role ships in the template and in flai's baseline, and one new host action joins the operator's switches. `flai check` validates `merger.md` as it validates the other roles.
- A project with no lock, a local template directory, or a ref gone from the remote gets no base: only a run where the two sides hold different lines at the same place is a block. A run one side alone holds is kept without asking, so a line one side deleted on purpose comes back from the other, shown by its colour until the file is approved. `flai upgrade --relock` still writes a lock for a project assembled by hand, and the next upgrade has a base.
- `.flai-cache/upgrade/` is lost with the cache. The branch and its first commit survive, so `abandon` and a new `start` recover.
- The upgrade's history on main is a merge with two parents. Its branch keeps two commits: the template as rendered, and the project's changes layered over it, so a reader can tell the template's change from the merge's.
- `CLAUDE.md` and the conventions merge as before; the base now shows a project line above the marker that the merge drops as deep pink, which was lost silently.

## Alternatives considered

- **A story made from a formula whose story agent merges** (choice 1b). No new role, but the upgrade would sit on the board, take an in-progress place, and be reviewed on the story review page, which has no per-line provenance. A session is not a deliverable of the project's own work.
- **State committed on the upgrade branch** (choice 2b). It would survive a lost cache, but every approval would be a commit, and the finishing commit must remove a file that never belonged in the project.
- **A thread per block** (choice 3b). The thread anchor holds a path and a heading only. It would have to widen to a line range, and it anchors on main's files, not the worktree's, whose lines move as the merge goes.
- **One squashed commit on main** (choice 5b). Simpler history, but it hides the difference between the template as rendered and the project's changes layered over it.
- **With no base, every line that differs from the new template is orange** (choice 6a, the first recommendation). The operator declined it on TH-1553: a project's file and the new template's share most of their content, and a block for every difference would hide the few that matter.
- **With no base, a block for a run only one side holds.** It would ask before keeping a line one side may have deleted on purpose, but it would open a block for every line the new template adds, which is most of an upgrade's change.
- **Refusing to start without a base** (choice 6b). Safer in one sense, but it sends the operator to the shell for `--relock`, and a relock at the current version would class every project change as the template's.
- **A top-level `flai template-upgrade` command** (choice 7b). It keeps the name apart, but splits one feature over two commands.
- **Refusing to approve a file with an open block.** It would protect a project's lines from a careless approve-all, but the epic asks that a file be approved as it is on disk. The approval names each block it settles, and `finish` lists them in the summary.
- **Letting the merger commit on the branch.** It would make each block's merge a commit of its own, but every commit stays flai's, so the agent's writes are confined to files in one folder.
