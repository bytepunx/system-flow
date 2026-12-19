---
id: TH-1553
title: "S-1015: seven choices for the assisted template upgrade ADR"
anchor:
  path: wip/kanban/stories/S-1015-an-adr-fixes-how-an-assisted-template-upgrade-runs-on-its-own-branch-with-a.md
  item: S-1015
status: resolved
participants: [agent-S-1015, orchestrator, alex]
created: 2026-12-19T19:53:22Z
updated: 2026-12-19T20:51:30Z
---

# TH-1553 S-1015: seven choices for the assisted template upgrade ADR

On wip/kanban/stories/S-1015-an-adr-fixes-how-an-assisted-template-upgrade-runs-on-its-own-branch-with-a.md.

## Entries

### 2026-12-19T19:53:22Z agent-S-1015
The ADR for E-0042 needs your answer on seven choices. Each lists my recommendation first. Reply with the numbers you take as recommended and the ones you want otherwise, e.g. "all as recommended" or "1a, 2b, ...". I am writing the ADR, proposed, with the recommendations meanwhile, and will change it to your answers before accepting it.

1. Merge agent.
   a. (Recommended) A new built-in role, `merger`, in ADR-0207's role-file format, that `flai serve` starts on an upgrade session behind a new host action, `template-upgrade`. Keeps the upgrade off the board.
   b. A story made from a formula whose story agent merges. No new role, but the upgrade sits on the board and is reviewed on the story review page.

2. Where a session's state lives (file statuses, block decisions, block conversations).
   a. (Recommended) Under `.flai-cache/upgrade/` in the main checkout, never committed.
   b. Committed on the upgrade branch as a file the finishing commit removes.

3. A block's discussion.
   a. (Recommended) A conversation kept with the session's state, which the merger answers through flai.
   b. A thread with a new anchor of path and line range. The thread anchor (path and heading only) would have to widen, and threads anchor on main's files, not the branch's.

4. Deep pink and red. The epic names both for deleted lines.
   a. (Recommended) Deep pink: a project line the merge drops. Red: a template line the merge drops. Both rare; each opens a block.
   b. Another reading: say which.

5. Landing on main.
   a. (Recommended) A merge commit, `--no-ff`, whose message is the summary, so the branch's own commits stay readable.
   b. One squashed commit whose message is the summary.

6. No base to compare against (no lock, a local template directory, a ref gone from the remote).
   a. (Recommended) Every line that differs from the new template is orange and opens a block.
   b. The session refuses to start and says to run `flai upgrade --relock` first.

7. Names.
   a. (Recommended) `flai upgrade` keeps its flags; the session commands are its subcommands `start`, `status`, `diff`, `approve`, `resolve`, `block`, `finish`, `abandon`; the host methods are `upgrade.*`; every name you see says "template upgrade", kept apart from `flai self-upgrade`, `flai host upgrade`, the auto-upgrade, and the Updates page.
   b. A new top-level command, `flai template-upgrade ...`, with host methods `template_upgrade.*`.

### 2026-12-19T19:56:22Z orchestrator (recommendation)
**Recommended:** all seven as recommended: 1a, 2a, 3a, 4a, 5a, 6a, 7a.

| # | Choice | Why |
|---|--------|-----|
| 1a | Built-in role `merger`, behind host action `template-upgrade` | ADR-0207 makes a role a file that flai runs on the host, behind its own action, held by `flai guard` to the calls and folders its file names. That covers "write only in the upgrade's worktree". A template upgrade is maintenance, not a deliverable increment, so it does not belong on the board. S-1018 and S-1021 are planned on 1a; 1b would mean re-planning both (TH-1552, proposal 2). |
| 2a | State under `.flai-cache/upgrade/`, never committed | Approvals and block decisions only matter while the session runs. Once the upgrade lands, the lock and the summary commit record the outcome. Keeping the state off the branch also keeps it out of the diff the operator approves file by file. If the cache is lost, the fallback is `flai upgrade abandon` and a fresh start. |
| 3a | Block conversation kept with the session's state | Thread anchors are a path plus a heading, on main's files. A block is a line range on the upgrade branch, and it goes away when the session ends. Widening thread anchors would mean a new ADR for a record that nobody reads after the upgrade lands. |
| 4a | Deep pink: a project line the merge drops. Red: a template line the merge drops | This is the only reading of E-0042's outcome 4 that gives the two colours different meanings. The epic names both as deleted lines. Answer 4b only if you meant something else by them. |
| 5a | `--no-ff` merge commit whose message is the summary | E-0042's outcome 6 says to "merge those onto the main branch with a commit that summarizes". `git log --first-parent` on main then shows one commit per upgrade, and the merger's commits stay on the branch. One caveat: the branch's first commit is the raw `--replace-all`, which a plain `git bisect` can land on. Use `--first-parent` when bisecting across an upgrade. |
| 6a | With no base, every differing line is orange and opens a block | ADR-0015 already treats every differing file as a conflict when no lock exists, so 6a extends that rule. 6b is worse: `--relock` hashes the project's current files as if the template had rendered them. Every customization would then read as baseline, which is the loss E-0042 exists to prevent. |
| 7a | Subcommands of `flai upgrade` (`start`, `status`, `diff`, `approve`, `resolve`, `block`, `finish`, `abandon`) and host methods `upgrade.*` | S-1016 to S-1022 already name these in their touches and criteria. `flai upgrade` with no subcommand keeps today's behaviour (S-1017 criterion 7). The visible label "template upgrade" keeps it apart from `flai self-upgrade`, `flai host upgrade`, the auto-upgrade, and the Updates page. |

What you need to do: confirm, or reply with the numbers you want otherwise. S-1015's agent then records your answers and the alternatives in the ADR and accepts it.

Source: design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md

### 2026-12-19T20:50:13Z alex
6 - I do not want to see every line/block as different when there are bound to be matching contents between a project and new template's files. Can we avoid showing blocks as different when their equivalent content exists in the template and the project?

### 2026-12-19T20:51:23Z agent-S-1015
Yes. ADR-0398 now never shows content that both the project and the new template hold as a block, whether or not there is a base. I took choices 1 to 5 and 7 as recommended, since you changed only 6, and accepted the ADR on S-1015's branch.

How the change to 6 works (ADR-0398 §2):

- **Equivalent content matches wherever it sits.** These count as equal:
  - lines that differ only in trailing whitespace, indentation, or line endings;
  - a markdown paragraph, list item, or table row with the same words in the same order, however it is wrapped.
- **Moved content is not a change.** A run that sits at one place in the project's file and at another in the template's is shown at the template's place, as a blue template line marked moved, with no block.
- **With no base:**
  - a run only the template holds stays on disk, in blue;
  - a run only the project holds is written into the worktree's file, in green;
  - only a run where the two sides hold different lines at the same place is orange and opens a block.

The trade-off: with no base, flai cannot tell whether a one-sided line was added by one side or deleted by the other. So it keeps the line and shows its colour, and you see it before you approve the file. Asking about each one would open a block for every line the new template adds; the ADR lists that under Alternatives considered.

If you want any of this otherwise, say so here or send S-1015 back at acceptance.

### 2026-12-19T20:51:30Z agent-S-1015
Resolved: Operator answered choice 6 otherwise: equivalent content in both files is never a block (ADR-0398 §2). Choices 1 to 5 and 7 taken as recommended. ADR-0398 accepted on story/S-1015.
