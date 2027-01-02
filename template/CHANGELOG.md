# Changelog

## Unreleased

## 1.3.0 - 2027-01-02

- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (minor).
- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (patch).
- S-0997 `design/workflows/roles/README.md`: a section names the story role, `story.md`, and its sub-agents, `explore.md` and `verify.md`, which ADR-0440 makes role files, and says what each holds, how a story role is chosen, how `flai upgrade` treats them, and that a story changing any file of the folder but its README is accepted by the operator alone. No flai release reads them yet: until one does, the story's agent and its sub-agents work as today.

## 1.2.0 - 2027-01-02

- S-1115 Before review, a reader with none of the story's context reads what the story wrote for the operator and says what it understood (minor).
- S-1115 `.claude/agents/cold-reader.md`, a third sub-agent: it is given one text a story's agent wrote for the operator, and nothing else about the story, and says what it understood and what it could not follow (ADR-0439). It runs on `sonnet`; change the `model` line to have another. A project role named `cold-reader` has to take another name from the flai release that carries S-1115, which reserves it.
- S-1115 `design/conventions/delegation.md` and `design/conventions/work-management.md`: a story's agent has a cold reader read each thread entry before it posts it, and the report the operator reads at review once the last close-out has passed. It revises the text, and records in the narrative what the reader missed. The read never holds a story.

## 1.1.116 - 2027-01-02

- S-1114 The communication and documentation conventions describe the reader and give each writing rule its reason (patch).
- S-1114 `design/conventions/communication.md`: the rules open with the reader, the operator who arrives cold, and each gives its reason. An ID gets a few words beside it where it first appears, and sentences say how they relate, in place of "one idea per sentence", "short sentences", and "refer to things via item ID". A report or a thread entry for the operator opens with a few lines that stand alone, and hashes, job names, and bare lists of IDs go at the end.
- S-1114 `design/conventions/documentation.md`: each rule gives its reason, and "write plainly" no longer asks for short sentences but points to the communication convention for IDs and sentences. No other rule changes its meaning.
- S-1114 `design/conventions/README.md`: a rule gives its reason in a few words, and only a longer reason is a link. Word your own rules below the marker the same way when you next change them.

## 1.1.115 - 2027-01-02

- S-1140 flai ledger lists what needs the operator, what was decided for them, and what is done, and flai thread overrule reverses a decision (patch).
- S-1140 `design/workflows/roles/delegate.md` and the roles `README.md`: the operator may overrule a decision of the delegate's (ADR-0433). When they give no preference with it, the delegate is started to work one out from their answer, and decides nothing there. The role file says how to draw the rule, and when to write none. It needs flai 1.144.0 or newer: an older one starts no run for an overrule.
- S-1140 `design/conventions/work-management.md` and `design/conventions/strategic-agents.md`: an entry headed `(overrule)` is the operator's answer in place of the delegate's. The agent undoes what it built on the decision, goes by the answer, and resolves the thread. No agent overrules one: it asks the operator. `flai thread overrule` and `flai ledger`, which lists the decisions, need flai 1.144.0 or newer.

## 1.1.114 - 2027-01-02

- S-1137 The delegate waives criteria, answers permission prompts, and agrees to the acceptance of a story that changes a protected path (patch).
- S-1137 `design/workflows/roles/delegate.md`: the delegate allows or denies a permission prompt, waives criteria on a thread that asks for it, and agrees to the acceptance of a story that changes a protected path, with `thread_decide` or `flai thread decide` (ADR-0433). It leaves each to the operator when it concerns what defines the delegate or its settings. Turn the class `waivers` or `protected_paths` off to keep them for yourself. They need the flai release that carries S-1137: an older one refuses the forms.
- S-1137 `design/workflows/roles/orchestrator.md` and `design/conventions/strategic-agents.md`: with `accept_reviews` on, the orchestrator asks the delegate on a thread with `ask_acceptance` before it accepts a story that changes a protected path. It asks the operator alone about one that changes the workflow file or anything under `roles.delegate` in `system-flow.yaml`, which the new blocker `delegate_settings` holds. They need the flai release that carries S-1137.
- S-1137 `design/conventions/work-management.md` and `design/conventions/delegation.md`: a criterion may be waived by the delegate as well as by the operator.

## 1.1.113 - 2027-01-02

- S-1111 A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds (patch).
- S-1111 A sync takes out the branch's copy of an import that main added too (patch).
- S-1111 `design/conventions/delegation.md`: the removal of an import that main and the branch both added, which `flai stream sync` commits on the branch from the flai release that carries S-1111, needs no new review, as the changelog lines it puts back need none (ADR-0437).

## 1.1.112 - 2027-01-01

- S-1142 A convention says how a decision is summed up for the operator, and flai refuses a summary that breaks it (patch).
- S-1142 `design/conventions/communication.md` and the conventions `README.md`: the new section `Decision summaries` has the four rules for summing up a decision made for the operator, each with its reason (ADR-0433). The verdict comes first, in one line of at most 25 words with no ID in it. The reason has at most 120 words, an ID there has words beside it that say what it is, and nothing tells how the decision was reached. From the flai release that carries S-1142, `flai thread decide` refuses what breaks the limits, and `flai check` reports it as `threads.decision-summary`, a warning `--strict` passes over.
- S-1142 `design/workflows/roles/delegate.md`: the delegate's role file shows one good summary and one bad one, says to leave out how it got there, and says what to do when flai refuses a summary. A `delegate.md` of your own without that text is still held to the limits.

## 1.1.111 - 2027-01-01

- S-1139 The operator's standing preferences are one document that the delegate reads on every run and cites (patch).
- S-1139 `design/workflows/roles/delegate.md`: the delegate decides by the operator's standing preferences (ADR-0433). Its pack holds each one that applies, and a decision cites one by its number. The file says which one wins when two disagree, and what to do on a design choice none covers. It grants the command `flai preference add`, for a rule drawn from an answer that reversed a decision. The preferences are `design/system/operator-preferences.md`, which the template does not ship: add the first with `flai preference add`, in your own shell. A `delegate.md` of your own without the command adds none. It needs the flai release that carries S-1139: an older one reports the command as `roles.file`.
- S-1139 `design/workflows/roles/curator.md` and `design/conventions/strategic-agents.md`: the curator leaves the record of the standing preferences alone, and absorbs no digest entry by it. `flai digest absorb` refuses it.

## 1.1.110 - 2027-01-01

- S-1138 A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on (patch).
- S-1138 A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on (patch).
- S-1138 `design/conventions/work-management.md` and `design/conventions/strategic-agents.md`: an agent whose question needs a credential opens the thread with `needs_credential: true`, or `flai thread new --needs-credential`, and only the operator answers it. The convention says when a question needs one, with ADR-0433's definition, and that no credential is ever written on a thread. While the `delegate` host action is on, a thread marked for the operator alone keeps the act with them and not the decision, and `flai serve` confirms nothing by timeout. They need the flai release that carries S-1138: an older one refuses the flag and the argument.
- S-1138 `design/workflows/roles/delegate.md`, `design/workflows/roles/orchestrator.md`, and the roles `README.md`: the delegate leaves a thread to the operator with `thread_decide`, because it needs a credential, is about the delegate itself, or is of a class that is off, and no run is started for it again while that stands. A decision names what only the operator can carry out with `act`, and the thread then awaits them to do it. The orchestrator answers no thread that needs a credential. They need the flai release that carries S-1138.

## 1.1.109 - 2027-01-01

- S-1136 The delegate decides a thread with flai thread decide, which records the class, the choice, the reason, and the source as its own (patch).
- S-1136 `design/workflows/roles/delegate.md`: the delegate decides the threads that await the operator (ADR-0433). Its role file grants it the MCP tool `thread_decide` and the command `flai thread decide`, and no other write on a thread. It says how to confirm a recommendation, overrule one, or answer a thread that has none, what each field of a decision is for, and which threads to leave to the operator. Keep a kind of decision to yourself by turning its class off on the Settings tab of the delegate's page. A `delegate.md` of your own without the two calls lets it decide nothing. The calls need the flai release that carries S-1136: an older one reports them as `roles.file`.
- S-1136 `design/conventions/work-management.md` and `design/conventions/strategic-agents.md`: a decision by the delegate on a thread, an entry headed `delegate (decision)`, is the operator's answer, and the agent that asked carries it out.

## 1.1.108 - 2027-01-01

- S-1135 Each class of decision the delegate makes is a setting of its own, on by default, that the operator turns off on its settings page (patch).
- S-1135 `design/workflows/roles/delegate.md`: the delegate's role file names its nine classes of decision and what each covers: `design`, `scope`, `waivers`, `protected_paths`, `figures`, `spend`, `host`, `outside`, and `routine` (ADR-0433). Each is a setting of the operator's, `roles.delegate.permissions.<class>`, on unless it is `false`. Turn one off with `flai manifest set roles.delegate.permissions.<class>=false`, or on the Settings tab of the delegate's page. The delegate still decides nothing. A `permissions` entry in a `delegate.md` of your own is now a `roles.grant` error: remove it. The settings need the flai release that carries S-1135: an older one reports them as `manifest.roles`.

## 1.1.107 - 2027-01-01

- S-1134 The delegate is a built-in role with its own agent settings, started by threads that await the operator and by a schedule (patch).
- S-1134 `design/workflows/roles/delegate.md`, new, and the roles `README.md`: the delegate is the seventh built-in role. It reads the threads that await the operator and logs what it found in `wip/agents/delegate.md`. It can file an issue, or make a draft story of one, and it decides nothing (ADR-0433). It runs behind the host action `delegate`, off by default: turn it on with `flai serve enable delegate`, or on the delegate's page of the dashboard. Its settings are `roles.delegate.agent`, for a model of its own, `roles.delegate.after`, how long a thread waits for the orchestrator first, 30 minutes when unset, and `roles.delegate.schedule`, every hour when unset. It needs the flai release that carries S-1134: an older one reports the file as `roles.file`.
- S-1134 `design/conventions/strategic-agents.md` and the conventions `README.md`: the delegate is named beside the assistant and the merger, with its host action, as a built-in role that follows its own role file. `wip/agents/README.md` lists its activity document.

## 1.1.106 - 2027-01-01

- S-1131 The assistant doesn't have the ability to work on any file under design (patch).
- S-1094 `design/conventions/work-management.md`: an agent whose story can only go on at a date blocks it with `flai block --until <date>`, which moves the story back to ready so that it holds no lane, once its work is committed and its narrative's state is written, and then ends its session (ADR-0418). It needs the flai release that carries S-1094: an older one refuses the flag.
- S-1131 `design/workflows/roles/assistant.md` and the roles `README.md`: the assistant may write documents under the design and docs folders, and record decisions, through `flai doc save`, `flai file save`, and `flai adr`, while the operator's new permission `roles.assistant.permissions.edit_documents` is on or allowed for the message (ADR-0434). It is off by default: turn it on with `flai manifest set roles.assistant.permissions.edit_documents=true`, or on the assistant's Settings tab. Files under `design/workflows/` still change through a story alone. An `assistant.md` of your own that names one of these commands plainly is now a `roles.grant` error: give it `when: under-documents`, or `when: on-main` for `flai adr`. It needs the flai release that carries S-1131: an older one reports the entry as `roles.file`.

## 1.1.105 - 2026-12-30

- S-1090 The verifier's first review runs while the close-out runs, and a fix after a review costs one close-out and a review of the fix (patch).
- S-1090 `design/conventions/work-management.md` and `delegation.md`, and the verifier's definition: the story's agent has its verifier review the diff `main...<commit>` while the first close-out runs, at the commit it asked the close-out at, edits nothing in the worktree until the close-out has ended, and fixes what both found in one commit. After a fix, a fresh verifier reviews the fix beside the next close-out: its diff, the criteria found unmet, the other findings, and each criterion found met whose named files the fix changed; the whole diff is reviewed again only when the fix changed a file no finding named or asked for. The move to `review` needs a close-out passed at the head, every criterion found met by a review or waived, and reviews that together cover the branch's own change there. An agent with no sub-agents, or whose verifier is off, reviews the diff itself in the same order (patch, ADR-0416).

## 1.1.104 - 2026-12-30

- S-1086 The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold (patch).
- S-1086 `design/conventions/strategic-agents.md`: a role is held to its rules by `flai guard` and, for a call over HTTP with its run's credential, by flai's MCP server, which applies the same rules (ADR-0413). It needs the flai release that carries S-1086: under an older one the guard alone holds it.

## 1.1.103 - 2026-12-30

- S-1088 CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger (patch).
- S-1088 `CLAUDE.md`: the states an item moves through are those of the project's board, `design/workflows/board.md`, and `validate`, the validating lane, is named among them.
- S-1088 `design/conventions/strategic-agents.md` and the conventions `README.md`: the assistant and the merger are named beside the planner, the orchestrator, the analyzer, and the curator, with their host actions. Each follows its own role file, and the rules of the convention after its first two bind the other four, as before. The merger's activity document is listed, in `wip/agents/README.md` too, and the assistant is said to have no start prompt.

## 1.1.102 - 2026-12-30

- S-1067 A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock (patch).
- S-1067 `design/conventions/work-management.md`, `design/conventions/strategic-agents.md`, and the planner's role file: no criterion is written that only review, the lane, or the acceptance can meet, such as "the operator accepts", "passes in validate", or "lands on main", since every story passes those gates anyway. `strategic-agents.md`: the orchestrator's only thread on a story in review is a finding, which the operator's reply sends back to the story's agent.
- S-1067 `design/conventions/work-management.md` and `strategic-agents.md`: the story's agent resolves the orchestrator's finding before the move back to review, once it has replied there with the fix and the commit. The orchestrator checks the finding at the new head and opens a new thread if it still stands.

## 1.1.101 - 2026-12-29

- S-1070 Waiving criteria has no effect (patch).
- S-1070 `design/conventions/work-management.md`, `strategic-agents.md`, and the orchestrator's role: a criterion the operator waived no longer waits for a tick. A story is done with every criterion ticked or waived, and the box of a waived one stays unticked. The orchestrator writes evidence for each ticked criterion alone, and neither leaves a story in review nor opens a thread for a waived one (ADR-0406).

## 1.1.100 - 2026-12-29

- S-1075 A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held (patch).
- S-1075 A thread asking the operator to waive a criterion names it, so that it is not resolved in silence with nothing waived and the story still held (patch).
- S-1075 `design/conventions/work-management.md`: a story's agent that asks for a waiver gives each criterion's number to `thread_open` as `ask_waiver`, or to `flai thread new` as `--ask-waiver`, in place of `operator_only`; when the thread is resolved with a criterion neither ticked nor waived, it works the criterion as the reason in the resolving entry says and does not ask the same again (ADR-0408). It needs the flai release that carries S-1075: an older one has neither.

## 1.1.99 - 2026-12-29

- S-1065 Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them (patch).
- S-1065 `design/conventions/code-quality.md`: each behaviour a story adds or changes gets tests for its failure paths as well as its success path, with the failure paths listed and S-1032 as the worked example. `work-management.md`: the story's agent checks a criterion's failure-path tests before it ticks it. `strategic-agents.md` and the planner's role file: the planner names in each behaviour-changing task's Done when the failure cases its tests cover, and the orchestrator's review reports a missing failure-path test against the criterion it bears on.

## 1.1.98 - 2026-12-29

- S-1063 Any reply on a thread wakes the agent that owns it: the story's agent whatever state its story is in, and the orchestrator, planner, or role that opened it (patch).
- S-1063 `design/workflows/roles/planner.md`'s `start`, and the roles README's `.AskedOn`: a planner started to plan an item again for a reply on a thread is told the item was planned before and the thread has had a reply since, whoever wrote it and whoever asked for the run, in place of saying the orchestrator asked and the operator wrote; it reads the thread, plans what the replies ask for, and, when they ask for no change to the plan, says so in its one-line summary and ends.
- S-1063 `design/conventions/strategic-agents.md`: flai serve starts the planner on its item for a reply on a thread the planner opened, whoever wrote it, flai serve's confirmation of a recommendation included, once `orchestration.coalesce` has passed with the thread still open; the orchestrator leaves such a thread to flai serve and judges only the operator's entries on the item's other threads, and resolving a planner's thread it has answered keeps a needless planner run from starting.

## 1.1.97 - 2026-12-29

- S-1069 The story's agent has its verifier check every criterion at the branch head before each move to review, and never ticks a criterion met only in part (patch).
- S-1069 `design/conventions/work-management.md` and `delegation.md`, and the verifier's definition: before every move to `review`, once the close-out has passed, the story's agent has its verifier review the diff `main...story/S-nnnn` at the head against each criterion, naming for each the files that meet it or what is missing; the agent unticks each criterion the review finds unmet, then fixes it or asks the operator to waive it, and ticks each met one with the files the verifier names as evidence. An agent with no sub-agents, or whose verifier is off, checks each criterion itself; a formula's instance needs no review. A criterion met only in part is never ticked: the agent works the rest, or asks the operator to waive the part, naming it, and an issue filed for part of a criterion does not meet that part (patch, ADR-0405).

## 1.1.96 - 2026-12-29

- S-1076 Three flai tests commit or rebase with no git identity of their own, so each flai release since 1.136.2 fails in CI and is never published (patch).
- S-1076 `design/conventions/code-quality.md`: a test that runs git sets its own `user.name` and `user.email` in the repository it makes, and the test tiers run without the host's git identity, so that a test relying on it fails before review and not in CI.

## 1.1.95 - 2026-12-29

- S-1061 The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread (patch).
- S-1061 `design/conventions/strategic-agents.md`: when the orchestrator leaves a story in review for a criterion not met, or another finding, it words the thread to name what the story's agent is to change, since the operator's reply on it sends the story back to that agent. Once the story is back in review, it checks the finding again at the new head and resolves the thread with a reason once the finding is gone.

## 1.1.94 - 2026-12-29

- S-1064 An agent's tick of a criterion carries evidence, and the move to review refuses evidence that no longer holds at the branch head (patch).
- S-1064 `design/conventions/work-management.md`: an agent's tick of a criterion carries evidence, the commit, the changed files that meet it, and the test or check that shows it, through `criteria_tick` with `evidence` or `flai criteria tick` with `--commit`, `--file`, and `--test`; a tick without it is refused, and the operator's needs none. After the close-out passes, and before the move to `review`, the agent ticks each criterion again with evidence from the branch's head, since the close-out's sync renames the commits; the move to `review` refuses a ticked criterion whose evidence no longer holds at the head. `flai formula stop` records the step's task as the evidence (ADR-0404).

## 1.1.93 - 2026-12-28

- S-1062 A thread whose question is answered and carried out is resolved: its agent resolves it, flai nudges it to, and flai resolves it at the move to review (patch).
- S-1062 `design/conventions/work-management.md` and `strategic-agents.md`: an agent resolves each thread it opened with `thread_resolve` and a reason naming the answer and what it did, once the answer is carried out, before its next `task_done` or the story's move to `review`; the orchestrator resolves a thread it opened once a reply leaves nothing for it to do.

## 1.1.92 - 2026-12-24

- S-1029 When a story lands, flai rebases each open story it overlaps at once, and settles its conflicts without sending it back (patch).
- S-1029 `design/conventions/work-management.md`: the agent of a story in `review` still does nothing with an `overlapped` change, since `flai serve` rebases the story when main overlaps it and the merger settles a conflict; when `flai serve` starts the agent on a `Rebase stopped: S-nnnn` thread, it resolves each path, `git add`s it, runs `flai stream sync`, asks for the close-out, and ends with the story in review. The agent of a story in progress reads the `synced` change, saying whether `flai serve` already synced the story, and runs `flai stream sync` at once when that sync stopped.

## 1.1.91 - 2026-12-22

- S-1027 Use the merger agent when rebasing runs into conflicts (patch).

## 1.1.90 - 2026-12-21

- S-1026 When the validation lane is enabled the review page's action button needs to change (patch).
- S-1026 The validating lane's state is named `validate` in the template's `design/workflows/board.md`, with no title, so its column reads `validate` as every other column reads its state's name, and `wip/kanban/board.md` sets its limit under that name. `validating` stays as its alias: an item, a limit in `wip/kanban/board.md`, and `flai move` that name it still work, and `flai board limit` takes `validate`. `flai upgrade` keeps your project's own `design/workflows/board.md`, and a board whose lane is still named `validating` works as before; the runbook on changing the board says how to rename it (patch, ADR-0301).

## 1.1.89 - 2026-12-20

- S-1021 A block of a template upgrade is restored, its erasure approved, or its merge discussed with the merger, through flai upgrade block and an upgrade.block host method (patch).
- S-1021 The merger answers each message on a block's conversation with `flai upgrade block <path> <block> --say`, rewrites the block's section when you ask it to and records it with `flai upgrade resolve`, and never restores or approves a block, which `flai guard` holds it to. `flai serve` starts it again when you write on a block's conversation, once no merger runs, and each message starts it once at most. `flai upgrade` brings the role file. Upgrade flai to the release that carries S-1021 with it: an older flai does not know `flai upgrade block` (minor, ADR-0398).

## 1.1.88 - 2026-12-20

- S-1018 A merger agent layers a project's own changes over the new template in an upgrade's worktree, block by block, and records how it settled each (patch).
- S-1018 The template ships the merger's role file, `design/workflows/roles/merger.md`, a sixth built-in role behind the `template-upgrade` host action. When a template upgrade session starts, `flai serve` starts the merger on the session's worktree: it carries your project's own changes over the new template, block by block, records each with `flai upgrade resolve`, and leaves open, with a note, each block it cannot settle. It edits only the worktree, and commits, approves, and finishes nothing. `flai upgrade` brings the role file. Upgrade flai to the release that carries S-1018 with it: an older flai does not know the role or `flai upgrade resolve` (minor, ADR-0398).

## 1.1.87 - 2026-12-19

- S-1013 The template and this repository's board gain the validating lane with a limit of 1, and the dashboard's board and review page show it (patch).
- S-1013 The template's board gains the validating lane after review, with the WIP limit 1: `design/workflows/board.md` has the state `validating`, the acceptance leaves from it alone, and `wip/kanban/board.md` sets its limit. `flai upgrade` keeps your project's own `design/workflows/board.md` and says once that the template's board gained the lane; carry it over in a story (minor, ADR-0394).
- S-1013 `work-management.md`'s rule on an `overlapped` change names a story in progress. A story in `review` still gets the change, and where `design/workflows/board.md` has the validating lane its agent does nothing with it and runs no `flai stream sync` while the story waits: the lane rebases and verifies the story over main at its turn, and sends it back when that fails. `flai upgrade` brings the rule (patch, ADR-0394).

## 1.1.86 - 2026-12-17

- S-0988 A planner's touches for a removal story miss the callers of what it removes (patch).
- S-0988 The planner's role file and `strategic-agents.md` tell it, for a story that removes or renames a key, field, flag, command, type, or function, to run `flai touches suggest <S-nnnn> --refs <name>` on each name, keep every file it lists among the story's touches and its tasks', or say under `### Planning` why one is left out, and size the forecast from those touches. `flai upgrade` brings the role file. Upgrade flai to the release that carries S-0988 with it: an older flai does not know `--refs` (patch).

## 1.1.85 - 2026-12-17

- S-0981 The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there (patch).
- S-0981 The assistant's role file names `git fetch`, `git ls-remote`, `git switch`, `git checkout`, `git merge`, and `git pull` under `roles.assistant.permissions.commit_repos`: before it changes a file in another repository on the host, the assistant fetches its remote, switches to the branch you named or the one the package releases from, and fast-forwards it with `merge --ff-only` or `pull --ff-only`. It leaves local changes and unpushed commits to you, and never forces or prunes a fetch, discards local changes, resets a branch, or writes a bare `git checkout <name>`. A switch or a checkout and a merge or a pull run that repository's hooks as you. `flai upgrade` brings the role file. Upgrade flai to the release that carries S-0981 with it: an older flai reports the six commands in the file (patch, ADR-0388).

## 1.1.84 - 2026-12-17

- S-0978 The assistant files an issue in system-flow when it has to send the operator to a shell, from whichever project it is working in (patch).
- S-0978 The assistant's role file has it file each gap in flai or flaiover that sends you to a shell as an issue in the system-flow project on the host, from whichever project it works in, with `flai issue new --upstream`, or bump the issue that records it already. Where no system-flow project is served, its answer gives the issue's text instead. `flai upgrade` brings the role file. Upgrade flai to the release that carries S-0978 with it: an older flai does not know `--upstream` (minor, ADR-0387).

## 1.1.83 - 2026-12-16

- S-0976 Let the assistant release a fix to a dependency: commit and tag in repositories outside the project, and publish an npm package, each under a permission of its own (patch).
- S-0976 The assistant's role file grants `roles.assistant.permissions.commit_repos` and `roles.assistant.permissions.publish_packages`, each off until you turn it on or allow it for a message. With the first the assistant commits and tags in other repositories on the host. With the second it publishes an npm package from a folder outside the project, with `npm`, `pnpm`, or `yarn publish`. It never amends a commit, skips a hook, moves or deletes a tag, takes back a published version, changes the npm account, or runs `npm version`. `flai upgrade` brings the role file. Upgrade flai to the release that carries S-0976 with it: an older flai does not know the permissions and reports the file (minor, ADR-0386).

## 1.1.82 - 2026-12-16

- S-0977 Write down the principle that the operator works through flaiover, and that each need for a shell is friction to record and remove (patch).
- S-0977 `continuous-improvement.md` counts a trip to the shell as friction: when the operator has to use a shell for something flaiover could do, or an agent has to send them to one, the agent records it as an `efficiency` issue. A step a document gives a reason to keep in a shell is not one (patch).

## 1.1.81 - 2026-12-16

- S-0974 Let the assistant publish to git repositories the operator can push to while its publish_repos permission is on (patch).
- S-0974 The assistant's role file grants `roles.assistant.permissions.publish_repos`, off until you turn it on or allow it for a message: the assistant may then publish the project with `flai release --pending` or `release_publish`, while the `push` host action is on, and push any other repository on the host with `git push`. It never forces a push, deletes a branch or a tag, or runs `git push` in the project. `flai upgrade` brings the role file. Upgrade flai to the release that carries S-0974 with it: an older flai does not know the permission and reports the file (minor, ADR-0383).

## 1.1.80 - 2026-12-16

- S-0972 Let the assistant run command-line commands that change files while its run_commands permission is on (patch).
- S-0972 The assistant's role file grants `roles.assistant.permissions.run_commands`, off until you turn it on or allow it for a message: its shell commands may then change files in any folder on the host, but not those that hold its permissions, the host's settings, or git's records. `run_scripts` governs the script files of `python3`, `node`, and other interpreters too. `flai upgrade` brings the role file. Upgrade flai to the release that carries S-0972 with it: an older flai does not know the permission and reports the file (minor, ADR-0382).

## 1.1.79 - 2026-12-16

- S-0973 Let the assistant import a repository as a flai project while its import_projects permission is on (patch).
- S-0973 The assistant imports a repository as a flai project while `roles.assistant.permissions.import_projects` is on: its role file, `design/workflows/roles/assistant.md`, grants `git clone` and `flai import` below the folders you named with `flai serve import add`, and nowhere else. `flai upgrade` brings it; a setting turned on before that allows nothing. Upgrade flai to the release that carries S-0973 with it, since an older `flai check` reports the new entry as an error

## 1.1.78 - 2026-12-16

- S-0970 The Assistant agent should be able to act on the behalf of the operator. If it is unsure, it can ask for permission and permissions for common actions should be added to its settings (patch).
- S-0970 The assistant acts for the operator: its role file, `design/workflows/roles/assistant.md`, has it do what the operator asks and ask when it is unsure, and lists the permissions under `roles.assistant.permissions`, each off until you turn it on: working with the kluster, deployments, scripts, planning, cost of delay inputs, finalizing, promoting, and ordering. `flai upgrade` brings it; a setting turned on before that allows nothing. Upgrade flai to the release that carries S-0970 with it: an older flai does not know the three new permissions and reports the file (patch, ADR-0380).

## 1.1.77 - 2026-12-15

- S-0969 Stories should not reach review with unaccepted criteria (patch).
- S-0969 The move to review refuses a criterion neither ticked nor waived: `design/workflows/board.md` names `criteria-ticked` there at its default, `refuse`, and `work-management.md` has the story's agent ask the operator, on a thread opened `operator_only`, to waive one it cannot verify. Only the operator waives, with `flai criteria waive <story> <n> --reason "<why>"` or from the dashboard. A project that keeps the warning gives `{rule: criteria-ticked, severity: warn}`. Upgrade flai to the release that carries S-0969 with it: an older flai refuses the move with no waiver to give (minor, ADR-0379).

## 1.1.76 - 2026-12-14

- S-0965 Threads remain open after a story is accepted (patch).
- S-0965 Threads remain open after a story is accepted (patch, ADR-0377): `work-management.md` says a `threads.archived` outside the story names an open thread on a finished item, done, cancelled, or archived, and that `flai thread resolve --finished` clears every such thread at once.

## 1.1.75 - 2026-12-14

- S-0962 A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then (patch).
- S-0962 The planner asks for a story's cost of delay input only while the story is in the backlog or ready, and the orchestrator resolves such a question on a started story, setting nothing: the role files and the strategic-agents convention say so (patch).

## 1.1.74 - 2026-12-13

- S-0953 flai runs the operator's assistant: conversations kept on the host, a turn per message on the assistant's harness, and the project's prompt added to the baseline (patch).

## 1.1.73 - 2026-12-12

- S-0944 Every agent names a project harness by its name and can be turned off, and each harness says which agents use it (patch).

## 1.1.72 - 2026-12-12

- S-0945 A harness carries its own provider, and the host's providers map and an agent's provider key are retired (patch).
- S-0945 The manifest template, `system-flow.yaml`, drops its commented `provider:` and `providers:` lines: a harness carries its own provider, its `api`, `base_url`, `key_env`, `spend_key_env`, and `models`, set on the host with `flai serve agent harness <name>`, and the host's providers map, the manifest's `providers`, an agent's `provider`, and `flai serve agent provider` are retired. A file that still holds one loads, `flai check` warns of it (`host.providers`, `manifest.providers`, `manifest.provider`, `item.agent-provider`) with the `flai serve agent harness` command that replaces it, and a start whose agent names a provider is refused (patch, ADR-0369). It needs a flai that has it, the release that carries S-0945: an older flai reads the providers map and an agent's provider.

## 1.1.71 - 2026-12-11

- S-0940 The orchestrator doesn't plan items in the backlog (patch).
- S-0940 The orchestrator's role file, `design/workflows/roles/orchestrator.md`, and the strategic-agents convention say that `flai serve` itself starts the planner for each epic and story in the backlog that lacks a plan, under `plan_backlog_epics` and `plan_backlog_stories`, and that the orchestrator asks for it only on an item planned before that the operator has written on since. Upgrade flai to the release that carries S-0940 with it: an older `flai serve` starts none of them (patch).

## 1.1.70 - 2026-12-11

- S-0937 The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand (patch).
- S-0937 The work-management convention's bullet on the `flai` MCP server says how each caller reaches it over HTTP: a run `flai serve` starts presents the credential it was handed in `FLAI_MCP_TOKEN` and is named by its run, and only a session started by hand presents the token `flai mcp token` prints and names itself in `X-Flai-Agent`, with no orchestrator role and no `auto-approve` (patch, ADR-0348, I-0455).

## 1.1.69 - 2026-12-11

- S-0929 Every thread on a story closes when the story is accepted, cancelled, or archived, and none is opened on it after (patch).
- S-0929 The work-management and strategic-agents conventions and the curator's and orchestrator's role files, `design/workflows/roles/curator.md` and `orchestrator.md`, say that no thread opens on an item that is done, cancelled, or archived, and where to ask instead: on the document the answer would change, on `system-flow.yaml`, or on an open story. Each publish conflict's thread and a refused release's go on `system-flow.yaml` (patch).

## 1.1.68 - 2026-12-10

- S-0917 The workflow file's verify has no path condition, so a queue tier that gives when cannot be migrated and keeps both keys (patch).
- S-0917 The workflow file's prose, `design/workflows/board.md`, says that a transition's `verify` may give `when`, path patterns per suite, so that while the merge queue can batch a move needs the suite only for a story they match, and that once any transition's `verify` gives it flai ignores `queue` and `when` on every test tier; `scripts/close-out.sh`'s comments say which tiers that leaves to the batch (patch, ADR-0359).

## 1.1.67 - 2026-12-10

- S-0904 A formula input's value is substituted raw into a step's command line, and only ADR-0273's wording keeps the orchestrator's judgement shell-safe (patch).
- S-0904 The formulas README, `design/workflows/formulas/README.md`, tells a formula's author to write an input's use in a `flai` or `script` run line bare, never inside quotes or after a backslash, since flai fills the value there as one shell word that it quotes itself, and says that `flai formula run` refuses a value with a newline, a tab, or another control character for an input a run line uses (patch, ADR-0362, I-0393). It needs a flai that has it, the release that carries S-0904: an older flai fills a run line's value as written.

## 1.1.66 - 2026-12-09

- S-0922 A send-back's Notes line re-conflicts every acceptance rebase of a story whose branch appends to its Notes, sending it back forever (patch).
- S-0922 The strategic-agents convention's step 5 of Accepting a story says that `flai serve` leaves the send-back thread open for the operator when the send-back repeats the story's last over the same paths with only flai's own commits on the main branch since, and resolves it otherwise once the story is back in review (patch, ADR-0360). It needs a flai that has it, the release that carries S-0922: an older flai resolves every send-back thread.

## 1.1.65 - 2026-12-09

- S-0921 When checks are running, the UI needs to reflect this (patch).

## 1.1.64 - 2026-12-09

- S-0915 Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote (patch).
- S-0915 The roles README's `awaits-orchestrator` row, `design/workflows/roles/README.md`, names the authors whose threads awaiting the operator start the orchestrator: a thread that awaits the operator qualifies only when its newest entry is by a story's agent or a planner, so the starved board's thread and `flai serve`'s other notices start no run (patch, ADR-0350, I-0445).

## 1.1.63 - 2026-12-08

- S-0893 flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed (patch).
- S-0893 The orchestrator's role file, `design/workflows/roles/orchestrator.md`, and the strategic-agents convention have the orchestrator mark `operator_only` a recommendation whose act only the operator can carry out, one that neither it nor the asking agent will make once it is confirmed, such as a setting in `system-flow.yaml` that is the operator's, a settings page, a login, a purchase, or anything outside the repository, beside money and host changes, so `flai serve` does not confirm it after `orchestration.permissions.confirm_after` (patch, ADR-0345, I-0441).
- S-0893 A story's agent marks for the operator alone a question whose answer only the operator can carry out (patch, ADR-0345, I-0441): the rule in `work-management.md` on asking the designer says to open such a question, a setting in `system-flow.yaml` the guard refuses, a settings page, a host action, or anything outside the repository, with `thread_open`'s `operator_only` or `flai thread new --operator-only`, so `flai serve` never confirms a recommendation on it after `orchestration.permissions.confirm_after`, and to mark no question whose answer is a decision the agent then carries out. It needs a flai that has it, the release after flai 1.115.23 that carries S-0893: an older flai has no `operator_only` on `thread_open` and no `--operator-only` on `flai thread new`.

## 1.1.62 - 2026-12-08

- S-0888 A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it (patch).
- S-0888 A close-out passes over main's commits under every folder flai writes, and a round reuses each tier main's new paths do not select (patch, ADR-0342, I-0444): the definition of done and the close-out rule in `work-management.md` say that a story's branch may lack commits on the main branch that change only paths under `wip/` and the design folder's `digest/`, `analysis/`, and `issues/` that the branch does not change, and that across a clean rebase only the tiers main's new paths select run again, wherever they stand in the order. `flai verify`'s sync step, the close-out's last check, and the acceptance's `verify_behind_main` pass over such commits, so a curator's digest entries or an analyzer's report on main start no round. `scripts/close-out.sh` is unchanged. It needs a flai that has it, the release after flai 1.115.20 that carries S-0888: an older flai verify passes over `wip/` alone and runs again every tier after the first main's paths select.

## 1.1.61 - 2026-12-06

- S-0875 Stories being planned do not show an indicator (patch).

## 1.1.60 - 2026-12-05

- S-0874 Add more color coded agent indicators (patch).

## 1.1.59 - 2026-12-03

- S-0868 Remove "removals from main" (patch).
- S-0868 flai no longer checks a rebased story branch for lines main added that it removes, so nothing records, warns of, or blocks on such a removal; the git and strategic-agents conventions and the orchestrator's role file drop the `undoes_main` steps, `flai stream restore`, `--keep-removal`, and `keep_removals`, and `orchestration.permissions.keep_removals` is retired: a manifest that still sets it reads with no error and it grants nothing (patch, ADR-0339).

## 1.1.58 - 2026-12-03

- S-0867 Rebase and resolve is a first-class feature (patch).
- S-0867 `scripts/close-out.sh` passes `--as-acceptance` to a rebase and resolve job's record run, `flai verify S-nnnn --record-issues --as-acceptance`, only under `CLOSE_OUT_RESOLVE_REUSE=1`, which a flai serve from this release sets for that job alone, so the job runs no tier again when the rebase changed none of the story's code and main's new paths overlap none of it; an older flai serve never sets it (patch, ADR-0338).

## 1.1.57 - 2026-11-29

- S-0813 A tier's queue and when are read as the suites of the batch and the move to review, flai upgrade writes them into a project's file, and the two keys are retired (patch).
- S-0813 A tier's `queue` without `when` is retired in favour of the workflow file's `verify` on the move to review and `verify_at.batch`, and flai honours it only while the file names no suites; a `queue` tier that gives `when` keeps both keys (patch).
- S-0813 `flai check` advises each tier that sets `queue` without `when` with the advisory warning `manifest.tests-retired`, which `--strict` passes over, giving the lines to write into `design/workflows/board.md`; `flai upgrade` writes them into the workflow file it adds to a project that has none; and `scripts/close-out.sh`'s comments say which tiers are left to the batch (patch, ADR-0323).

## 1.1.56 - 2026-11-29

- S-0852 The orchestrator's accept takes no --keep-removal, so a story that rewrites a line main added waits in review for the operator even after the story's agent and the orchestrator agree the removal is right (patch).
- S-0852 flai's new permission `orchestration.permissions.keep_removals`, off by default and working only beside `accept_reviews`, lets the orchestrator keep a recorded removal of main's lines, through `flai accept --by orchestrator --keep-removal`, the MCP tool `accept`'s `keep_removals`, and `queue_add`'s, for a path the story's narrative names under `## Decisions`; the template's manifest does not set it, and the template changes only the orchestrator's role file and the conventions, which say that a story's agent names under `## Decisions` each recorded path it rewrote on purpose (patch, ADR-0322, I-0415).

## 1.1.55 - 2026-11-29

- S-0845 A story in review whose close-out fails after main moved waits for the operator to send it back, while its after chain holds the backlog and the board starves (patch).
- S-0845 Under `accept_reviews` the orchestrator asks for a review story's rebase and resolve, with the MCP tool `resolve` or `flai accept --resolve --by orchestrator`, when its verify did not pass at its head or does not cover main, in place of a thread to the operator (patch, ADR-0331).

## 1.1.54 - 2026-11-29

- S-0824 A rebase and resolve job runs the whole close-out again each time main moves under it, so one took three rounds and 33 minutes while other stories were accepted (patch).
- S-0824 A rebase and resolve job's close-out ends in the round it verified when main moved without sending back a tier (patch, ADR-0330): `scripts/close-out.sh` reads `CLOSE_OUT_RESOLVE=1`, which flai serve sets for a rebase and resolve job and for no other, unsets it before the tiers run, and passes `--as-acceptance` to every round's last check, `flai verify S-nnnn --sync-only --as-acceptance`. That check passes over a main that moved while the tiers ran when the acceptance's `verify_behind_main` would send back no tier at the head it verified, and the close-out ends passing in that round; when it would, the next round's line reads `close-out: main moved during the run and sends back <tiers> for <paths>; flai stream sync S-nnnn (round N of 3)`. A close-out job, and so the agent's close-out before review, sets no variable and syncs and verifies again as before. It needs a flai that has it, the release after flai 1.114.5 that carries S-0824: an older flai serve never sets the variable, and an older flai verify has no `--as-acceptance`.

## 1.1.53 - 2026-11-29

- S-0854 A story in review whose close-out or resolve job passed is not a reason that starts the orchestrator, so an eligible story waits for the operator or for an unrelated event (patch).
- S-0854 The orchestrator's role file, `design/workflows/roles/orchestrator.md`, gains the trigger `{event: verified, when: passed-in-review}`, so a close-out or rebase-and-resolve job that passes on a story in review starts the orchestrator, and the strategic-agents convention says it starts the later run that reads the verdict (patch, ADR-0329).

## 1.1.52 - 2026-11-28

- S-0837 A publish the orchestrator starts is a release_publish call and makes no story, and the baseline publish formula is retired (patch).
- S-0837 A publish is a `release_publish` call (patch, ADR-0316): the template no longer ships the baseline publish formula, `design/workflows/formulas/publish.md`, or `scripts/fetch.sh`. `flai upgrade` removes a project's copy of the formula that still matches the hash `system-flow.lock.yaml` recorded, and drops it from the lock; it keeps a changed copy and reports why. The orchestrator's role file lists only `release_publish` under `orchestration.permissions.publish`, and its rule 13 calls `release_publish` when `release_evaluate` is met, with the figure or, under `judgement`, its reasoning as the reason; it runs no formula. In `strategic-agents.md`, "As the orchestrator" says the same, and no strategic agent, the orchestrator included, runs a formula. In `work-management.md`, the publishing rule no longer says publishing is the formula's steps. It needs a flai that has it, the release that carries S-0837: an older flai's `release_publish` refuses while a publish formula exists and does not fetch, and an older flai lets the orchestrator run the publish formula.

## 1.1.51 - 2026-11-27

- S-0811 The release's publish runs the suites verify_at.publish lists at the main branch's head before it tags, and publishes nothing when one fails (patch).
- S-0811 The publish formula's body says that its publish step exits 5 when a suite the workflow file's `verify_at.publish` lists fails at the main branch's head, before anything is tagged or pushed; that exit is not in the step's `stop`, which stays `[2]`, so it fails the step, and the instance's agent blocks the task and asks on a thread naming the suite, the tier, and the log path (patch, ADR-0312).

## 1.1.50 - 2026-11-27

- S-0839 No flai command writes agent.image.args, so a project's layer build arguments can only be written by hand (patch).
- S-0839 The template's manifest says, in its commented `layer:` and `args:` lines, that `flai manifest set agent.image.layer=<path>` and `flai manifest set agent.image.args.<NAME>=<value>` write them (patch, I-0364).

## 1.1.49 - 2026-11-21

- S-0812 flai test --at ci runs the suites verify_at.ci lists, and the template's and this repository's CI call it (patch).
- S-0812 The template's CI workflow, `.github/workflows/system-flow-check.yml`, installs flai with `install.sh`, runs `flai check --strict`, then `flai test --at ci`, the suites the workflow file's `verify_at` names for ci, in place of its markdownlint step and its `go install` (patch, ADR-0312).

## 1.1.48 - 2026-11-21

- S-0810 flai serve runs a state's suites and the cluster's deploy and checks as a job when a story enters it, skips the cluster's steps where none is configured, and sends the story back when a step fails (patch).
- S-0810 The board's workflow file says that a state's `runs` starts flai serve's state job when a story enters the state, which runs its suites and the cluster's steps and sends the story back when one fails (patch, ADR-0312).

## 1.1.47 - 2026-11-18

- S-0807 A story's move needs the suites its transition's verify lists to have passed at its head, and the close-out runs the suites its next transitions need (patch).
- S-0807 The close-out runs the tiers of the suites the story's next moves need, those the `verify` of each move out of its state in `design/workflows/board.md` lists, or every suite when one gives `all` or none gives `verify`, as the baseline's move to review does, so on the baseline it runs every tier its paths select as before; `work-management.md` and `delegation.md` say so and that the move to review runs the rule `verified`, and `scripts/close-out.sh`'s comments say what `--all` and the tiers now cover (patch, ADR-0312).

## 1.1.46 - 2026-11-18

- S-0806 The workflow file takes verify on a transition, runs on a state, and verify_at for the batch, the publish, and CI, and the baseline and the template's file give today's behaviour (patch).
- S-0806 The board's workflow file, `design/workflows/board.md`, gives today's behaviour as data: `verify: {suites: all, severity: warn}` on the move to review, `verify: all` on the acceptance, `runs: {kluster: [deploy, checks]}` on `review`, and `verify_at: {batch: all, ci: all}`, and its body says what they mean; nothing reads them to decide a run yet (patch, ADR-0312).

## 1.1.45 - 2026-11-17

- S-0805 A tier in the manifest belongs to a suite, flai test --suite runs one, and the template's tiers are labelled static, behavior, integration, and smoke (patch).
- S-0805 The template's manifest labels its test tiers with the suite each belongs to, `static` for `markdown`, `behavior` for `test`, and `integration` and `smoke` for those tiers, which `flai test --suite <name>` runs, and its `tests:` comment says what a suite is; what each command runs is unchanged (patch, ADR-0312).

## 1.1.44 - 2026-11-16

- S-0798 A close-out asked for a story whose branch is behind main stops at sync without syncing, and the failed report makes a story the merge queue could batch not eligible (patch).
- S-0798 A close-out asked for a story whose branch is behind main stops at sync without syncing (patch).
- S-0798 The template's `scripts/close-out.sh` syncs and verifies again when a round's first `flai verify` stops at sync, committing what is outstanding first, within the same three rounds, and the close-out rule in `work-management.md` and the scripts' README say so (patch, ADR-0310, I-0383).

## 1.1.43 - 2026-11-16

- S-0755 flai reads a project's own workflow file in place of the baseline, the template ships the baseline, flai upgrade keeps the project's file, and the guides say how to change the board (patch).
- S-0755 The template ships the board's workflow file, `design/workflows/board.md`, the baseline flai carries byte for byte; flai reads a project's own file in place of the baseline and refuses one it cannot run, and `flai upgrade` adds the file to a project that lacks it and never changes it afterwards, saying when the template's baseline changed so that the operator carries the change over in a story (minor, ADR-0301, ADR-0307).

## 1.1.42 - 2026-11-16

- S-0748 A role file's to-review and to-backlog conditions become one condition that names any state the workflow has, and the baseline role files use it (patch).
- S-0748 The baseline orchestrator and planner role files write the state a move goes to as `when: {to: <state>}`, `{event: moved, when: {to: review}}`, `{event: moved, when: {to: backlog}}`, and `{call: item_move, when: {to: backlog}}` and `{call: flai move, when: {to: backlog}}`, with the same triggers and grants as before; a project's role file that names `to-review` or `to-backlog` keeps working, read as `{to: review}` and `{to: backlog}` (patch, ADR-0304).

## 1.1.41 - 2026-11-14

- S-0781 flai check finds `story.unaccepted` outside the story at close-out (patch).
- S-0781 A close-out records no `story.unaccepted` outside the story (patch, ADR-0299, I-0371): the close-out rule in `work-management.md` says that a `story.unaccepted` outside the story, a done story never accepted or one whose `story/S-nnnn` branch was never merged, is left out of a close-out's check and recorded in no issue, since only `flai accept`, or the operator's merge or deletion of the branch, in the main checkout clears it, and the main checkout's check still reports it.

## 1.1.40 - 2026-11-13

- S-0730 A story's agent can overwrite a work item file whole with Write, front matter included, and nothing refuses it (patch).
- S-0730 `tooling.md` says to hand-edit an item's body with `Edit` and never to replace an item file whole with `Write`, and `flai guard` refuses a `Write` whose content is not that item, with its own `id` and `type` in front matter that parses (patch, ADR-0298, I-0352).

## 1.1.39 - 2026-11-13

- S-0760 This repository builds its agent images through flai's general path, with scripts/agent-image.sh as its own build command, and the documents and the template say how any project gets its images (patch).
- S-0760 The operators guide and the commented `agent.image` block of `system-flow.yaml` say that a project on the container harness gets its agent images from flai, which pulls them by their signed digests or builds them, how it names a layer and its build arguments, and the host's own build command and the switch that turns the image job off (patch, ADR-0295).

## 1.1.38 - 2026-11-13

- S-0662 The move to review, the close-out, and the review page say what was deployed and checked in the story's namespace and at which commit, and agents are told to verify there first (patch).
- S-0662 `strategic-agents.md` and the orchestrator's role let its evidence name a story's kluster record for a criterion, `- <n>: kluster deploy and checks passed at <commit>`, which `flai accept --by orchestrator` takes only when the namespace's deploy and, while the checks host action is on, its checks run passed at the verified head and the commit is the record's or at that head, and otherwise refuses with `criterion_unevidenced`, naming the criterion and what the record says (minor, ADR-0292).
- S-0662 `work-management.md` tells a story's agent in a project whose `kluster:` block names a `deploy` to deploy its story at the branch's head with `flai kluster deploy S-nnnn --job`, run the checks with `flai checks run S-nnnn --job`, run its own commands with `flai kluster exec`, and tick each criterion it verified there before the close-out and the move to review, leaving unticked only what it could not verify, with the reason (minor, ADR-0292).

## 1.1.37 - 2026-11-13

- S-0745 flai image ensure builds the project's agent.image.layer over the harness image itself, with build arguments the manifest gives in any project (patch).
- S-0745 The commented agent.image block of system-flow.yaml names the layer's build arguments, agent.image.args, which flai image ensure builds the layer with (patch, ADR-0295).

## 1.1.36 - 2026-11-13

- S-0761 flai check finds `item.blocked-closed` outside the story at close-out (patch).
- S-0761 A close-out records no `item.blocked-closed` outside the story (patch, ADR-0296, I-0354): the close-out rule in `work-management.md` says that an `item.blocked-closed` outside the story, a done or cancelled item whose blocked interval was left open at its close, is left out of a close-out's check and recorded in no issue, since only `flai unblock` on that item in the main checkout closes it, and the main checkout's check still reports it.

## 1.1.35 - 2026-11-13

- S-0726 A git rebase --continue run by hand after a sync's stop meets later stops on issue files and summary.md that flai's sync would have merged itself (patch).
- S-0726 `git.md` and `work-management.md` say to resolve each path a sync's stop lists, `git add` it, and run `flai stream sync` again, call `flai task done` again, or ask for the close-out again, which continues the rebase and settles the stops after it, instead of running `git rebase --continue` (patch, ADR-0294, I-0351).

## 1.1.34 - 2026-11-11

- S-0674 Declared touches match what a story changes in 16 percent of completed stories, so claims mislead the pull hold, the trial merge, and the conversations (patch).
- S-0692 No analysis.schedule or analysis.formula is set, so the analyzer ran once in thirty days (patch).
- S-0674 `git.md` and `work-management.md` say `flai task done` narrows the touches too: it removes from the closing task's touches each file the branch does not change, and from the story's when no other open task names it (patch, ADR-0284, I-0286).
- S-0692 `flai manifest set` and the Analyzer page write `analysis.formula`, and refuse, writing nothing, a formula no file defines or one with an input that has no default, as `flai check`'s `manifest.analysis` reports them (patch, I-0292).

## 1.1.33 - 2026-11-10

- S-0671 scripts/close-out.sh takes no --fresh, so at a commit the verify record holds a pass for it runs no tier, and a second close-out in another place cannot check the same commit again (patch).
- S-0687 A strategic agent's container runs flai with no host configuration, so the orchestrator's flai accept and flai verify inside it see no host actions and lack the test tiers' tools (patch).
- S-0668 A story's agent in a container cannot write its narrative's Decisions, Context, or Open questions, since wip is read-only there and flai stream state writes only Current state and Next steps (patch).
- S-0671 `scripts/close-out.sh` takes `--fresh` and `--all` before the story, or `CLOSE_OUT_FRESH=1` and `CLOSE_OUT_ALL=1`, and passes them to `flai verify`, `--fresh` to the first round alone, so a second close-out at a commit the verify record passed runs every step again, and flai serve's close-out job asks for them by those variables (patch, I-0280).
- S-0687 The orchestrator's role and the strategic-agents convention accept through the MCP tool `accept` and verify through the MCP tool `verify`, which run on the host, in place of the shell's `flai accept` and tier-running `flai verify`, which refuse in a role's container (patch, ADR-0278, I-0256).
- S-0668 `tooling.md` says `flai stream state` and `stream_state` record `## Context`, `## Decisions`, and `## Open questions` too, with `--context`, `--decision`, and `--question`, so an agent whose `wip/` is read-only in a container records them; they may still be edited by hand where `wip/` is writable (patch, I-0277).

## 1.1.32 - 2026-11-10

- S-0643 A publish instance's evaluate and publish steps race a publish made meanwhile, so its last step finds nothing pending and closes on a release it did not make (patch).
- S-0643 The baseline `publish` formula's publish step runs `flai release --pending --require-pending --json` with `stop: [2]` (patch): when another publish released what was pending after the evaluate step ran, the step stops the run cleanly and its output's `covered_by` names that release, rather than closing on a release it did not make (I-0320).

## 1.1.31 - 2026-11-10

- S-0625 Under the judgement release policy the publish permission publishes nothing: every release since 2026-11-02 was the operator's by hand (patch).
- S-0630 CI actions and base images are pinned by tag, three workflows have no permissions block, and flaiover tracks two lockfiles (patch).
- S-0625 Under the judgement release policy the publish permission publishes nothing: every release since 2026-11-02 was the operator's by hand (patch).
- S-0625 The baseline `publish` formula takes the input `judgement`, empty by default, and its evaluate step passes it to `flai release --evaluate --require-met --judged`, so the orchestrator's reasoning meets the `judgement` policy (patch, ADR-0273).
- S-0625 The orchestrator's role file and the `strategic-agents.md` convention tell the orchestrator, under `judgement`, to run `flai formula run publish` with its reasoning as `--input judgement="<reasoning>"`, one sentence with no double quote, backtick, or dollar sign (patch, ADR-0273).

## 1.1.30 - 2026-11-10

- S-0616 TestRenderPrototypeTemplate refuses any double curly brace in a rendered project, so a baseline formula the template ships cannot use an input (patch).
- S-0616 `design/workflows/formulas/README.md` shows an input placeholder as `{{name}}` again, in place of describing it in words (patch): the template's render test no longer takes a `{{` in a file copied byte for byte for template syntax left unrendered (I-0249).

## 1.1.29 - 2026-11-09

- S-0621 A publish instance with nothing to release stops at its evaluate step down the failure path, blocking and asking the operator every time (patch).
- S-0621 A formula step may stop its instance cleanly (minor, ADR-0271): a `flai` or `script` step may name `stop`, the exits that end the run without failing it. The baseline `publish` formula's evaluate step names `stop: [2]`, so with nothing to release its instance goes to review and acceptance without asking the operator. The instance rule in `work-management.md` says to run `flai formula stop` on such an exit and move the story to review, asking nothing, and the orchestrator's acceptance in `strategic-agents.md` takes `- <n>: T-nnnn skipped` as a skipped step's evidence. The formulas README documents the field.

## 1.1.28 - 2026-11-09

- S-0610 The close-out runs independent test tiers at once and smoke skips what the close-out already ran, saving about 40 to 150 s a close-out (patch).

## 1.1.27 - 2026-11-07

- S-0407 flai guard judges an OpenCode agent's calls through a plugin on tool.execute.before, and the opencode adapter states the guard only where the plugin can tell a sub-agent's call (patch).
- S-0407 The template ships the OpenCode plugin `.opencode/plugins/flai-guard.js` (minor, ADR-0130): it hands each OpenCode tool call to `flai guard --harness opencode` on `tool.execute.before`, with the session's `parentID` that marks a sub-agent's call, and throws the guard's reason when it refuses, so a story's agent on OpenCode and its sub-agents are held as on Claude Code. With `flai` not on `PATH` it passes every call and says so once, but in a session `flai serve` started it refuses every call (ADR-0235). `.opencode/` is a protected path, so `flai upgrade` brings the plugin in only with the operator's approval.

## 1.1.26 - 2026-11-07

- S-0587 Default harness and agent should work out of the box (patch).
- S-0587 A new project names a default agent (patch, ADR-0261): `system-flow.yaml` ships `agent: { harness: claude-code }` set rather than commented out, with no model, so the harness's own default model is used. `flai new` and `flai import` write it, and every story made then carries a copy of it.

## 1.1.25 - 2026-11-07

- S-0406 A story's agent may run on OpenCode headless with flai's MCP server, no guard, and no roles, tested on fixtures, with the open OpenCode findings settled from its source at a pinned release (patch).
- S-0406 A story's agent may run on OpenCode, the template ships an `opencode.json` skeleton, flai check warns when the root has neither AGENTS.md nor CLAUDE.md, and OpenCode's files are protected (minor).
- S-0406 The template ships `opencode.json` for the `opencode` harness (minor, ADR-0260): a skeleton holding only `$schema`, with no MCP entry and no key, since `flai serve` gives a story's OpenCode flai's MCP entry, and under `--deny-protected` its deny rules, through the environment at each start, and OpenCode merges the project's file under them. The template keeps `CLAUDE.md` as the map, which OpenCode reads when there is no `AGENTS.md`.
- S-0406 `flai check` warns `instructions.missing` when the project's root has neither `AGENTS.md` nor `CLAUDE.md` (minor): a project made from the template has `CLAUDE.md` and gets no warning.
- S-0406 OpenCode's own files are protected paths whatever the harness (minor, ADR-0130): `.opencode/`, `opencode.json`, `opencode.jsonc`, and `AGENTS.md` join Claude Code's list, so while `auto-approve` is off a story's agent writes one only with the owner's approval on a thread, and a story whose branch changes one is accepted by the operator alone (ADR-0106).

## 1.1.24 - 2026-11-07

- S-0571 flai serve does not start a defined role that takes items on a schedule entry under each-ready-story, though flai check passes it (patch).
- S-0555 flai check finds `narrative.missing` outside the story at close-out (patch).
- S-0558 safety.md says every force push needs confirmation, while git.md exempts flai serve's force-with-lease push of a story's branch (patch).
- S-0570 A story branch rebased across a release brings back the changelog's old Unreleased heading and the lines the release moved, since union merge keeps both sides (patch).
- S-0556 flai guard still lists the verify MCP tool among a sub-agent's reads, though it now asks flai serve for a close-out job that commits in the story's worktree (patch).
- S-0556 A sub-agent can no longer start a close-out that commits (patch): the orchestrator's role file names the MCP tool `verify` in its `tools`, and the rule in `delegation.md` says `flai guard` refuses every sub-agent that tool and `flai verify --job`, rather than leaving it to the prompt. A project whose `orchestrator.md` predates this takes its baseline from `flai upgrade`: until then `flai check` reports `roles.definition` and its orchestrator is refused the tool.
- S-0571 flai serve starts a role your project defines once for each ready story, in pull order, when a `{schedule: <setting>, when: each-ready-story}` entry comes round, and flai check reports that entry on a role that takes no story (patch). The roles README says so.
- S-0555 flai check finds `narrative.missing` outside the story at close-out (patch).
- S-0555 A close-out records no `narrative.missing` outside the story (patch, ADR-0256): the close-out rule in `work-management.md` says that a `narrative.missing` on another story, one in progress or in review with no narrative, is left out of a close-out's check and recorded in no issue, since only that story's agent or the operator clears it, with `flai stream open` on that story, and the main checkout's check still reports it.
- S-0558 `safety.md` no longer says every force push needs confirmation against `git.md`'s exception (patch): the clause says an agent's force push always needs it, and names `flai serve`'s `--force-with-lease` push of a story's own branch under pull-request acceptance as the one force push that needs none, linking `git.md`.
- S-0570 A story's changelog lines stay under `## Unreleased` across a release (patch, ADR-0257): the `CHANGELOG.md` rule in `git.md` says that after each clean rebase `flai stream sync`, `flai accept`, and the merge queue's batch write the changelog as the main branch has it with the branch's own lines under its top `## Unreleased`, so a story never puts them back by hand or changes a released line.

## 1.1.23 - 2026-11-07

- S-0545 flai serve wakes a story's agent that is paused on a thread for every task-done message from another story, each needing only a settled reply (patch).
- S-0582 flai check finds `agent.image` outside the story at close-out (patch).
- S-0582 A story's scoped check leaves out the `agent.image` findings only the host clears (patch, ADR-0255): the close-out rule in `work-management.md` says the findings for `docker` not on `PATH` or unable to say and for the layer's image not built are left out and recorded in no issue unless the story changes `system-flow.yaml` or the layer's Dockerfile, and the main checkout's check still reports them.
- S-0545 A task-done notice is marked `(notice)`, and an agent ended on its own question is not started again for notices alone (patch, ADR-0252): the work-management rule on a task-done notice says its heading ends in `(notice)`, and that while you have ended on your own question to the designer, `flai serve` starts you again only on the answer, with the notices in your first `inbox` to answer then.

## 1.1.22 - 2026-11-03

- S-0510 A project's manifest names an image layer for its test tiers' tools, flai serve runs it, flai check warns when it is not built, and this repository's layer runs the close-out inside the container (patch).

## 1.1.21 - 2026-11-03

- S-0554 A role file's start prompt and its triggers replace the planner's, the orchestrator's, the analyzer's, and the curator's start prompts and schedules in Go, so the built-in roles are defined by their files alone (patch).

## 1.1.20 - 2026-11-02

- S-0424 The template ships baseline formulas for importing a repository from the board and for the analyzer's cadence, the board's import starts its formula, and each is run once here (patch).
- S-0553 flai generates the planner's, the orchestrator's, the analyzer's, and the curator's harness definitions from their role files alone, flai check holds a .claude/agents copy to them, and a session started by hand reads the same definition (patch).
- S-0518 flai guard does not run as the hook inside the agent container, and the hook lets every call through when the guard cannot start (patch).
- S-0424 Import and the analyzer's cadence are baseline formulas (patch): the template ships `design/workflows/formulas/import.md`, whose input `path` names the imported repository and whose steps run `flai check --strict`, then `flai import test`, which `flai import --formula`, and so the board's Import, starts once the import is committed; and `design/workflows/formulas/analysis-cadence.md`, whose input `focus` defaults to empty for all three and whose steps run the analyzer, then `flai issue list --report latest --json` in the main checkout, which `analysis.formula` has the analysis schedule start. The formulas README lists all three baseline formulas, and says a scheduled formula may declare inputs that all carry a default.
- S-0553 A strategic agent's definition is generated from its role file, so its prompt is changed there alone (patch, ADR-0236): the template no longer ships `.claude/agents/planner.md`, `orchestrator.md`, `analyzer.md`, or `curator.md`. flai generates each one's whole definition, its description, tools, model, and prompt, from `design/workflows/roles/<name>.md`, and `flai serve` passes it at every start, reading nothing under `.claude/`. `flai role definition <name>` prints it as a Claude Code agent file, and `flai role definition --write` writes every built-in role's to the git-ignored `.flai-cache/agents/<name>.md` and prints, for each `.claude/agents/<name>.md` that is not yet a link to it, the `ln -sf ../../.flai-cache/agents/<name>.md .claude/agents/<name>.md` that makes one; a session the operator starts by hand reads the link. In `strategic-agents.md`, the first rule says a strategic agent's prompt and definition are changed in its role file alone, never in `.claude/agents/`, and `design/workflows/roles/README.md` gains a section "The harness definition" saying what `flai role definition` does and how a hand-started session reads it. An existing project does this once: run `flai role definition --write`, replace each of its four copies in `.claude/agents/` with the link the command prints by running that command, and commit the links; `flai upgrade` removes none of them, and until then `flai check` reports `roles.definition` on a copy that differs from its role file. Run `flai role definition --write` again after a role file changes. It needs a flai that has it, the release that carries S-0553: an older flai has no `flai role definition`, reads a built-in role's description, tools, and model from `.claude/agents/<name>.md`, and refuses to start one whose file is missing, naming `flai upgrade`.
- S-0518 The guard hook refuses a call when `flai guard` cannot start (patch, ADR-0235): the `PreToolUse` hooks in `.claude/settings.json` keep the guard's exit code, refuse with `flai guard did not run (exit N)` and the guard's output on exit 126 or 127, the guard not found or not executable, still refuse with the guard's output on exit 2, and allow on 0 and every other exit, as before. A host or an agent image without `flai` on `PATH` refuses every guarded call in place of running unguarded.
- S-0554 A built-in role's start prompt and triggers are read from its role file, so the four built-in roles are defined by their files alone (minor, ADR-0250): each baseline role file in `design/workflows/roles/` gains a front matter field `start`, a Go `text/template` holding what one run is told, rendered over the run's fields, `.Item`, `.Kind`, `.Reasons`, `.Focus`, `.Since`, and the rest, which the roles README lists in a new section "The start prompt". A project adds to it under a `### Start prompt` heading in `## Project additions`, below the marker, which flai appends to the rendered start prompt and leaves out of the definition's prompt; `flai upgrade` keeps it. A built-in role's file with no `start` renders the baseline's, and a role the project defines with none renders flai's default, which says what it was told before. `flai serve` starts the planner, the analyzer, and the curator only on the entries their files' `trigger` names, as it starts the orchestrator, and the baseline files name what started each before; taking an entry out stops those starts. `flai check` reports `roles.file` for a `start` or `### Start prompt` section that does not parse or names an unknown field, for a trigger entry a built-in role's launcher does not serve, and for a schedule entry without `when: each-ready-story` on a role that takes an item. In `strategic-agents.md`, the rule on a project's additions to a built-in role says its `### Start prompt` text follows the run's start prompt and that flai starts each role only on its file's `trigger`; the roles README says how a project changes a built-in role's start prompt and triggers, and that an edit of `start` or `trigger` lasts only until the next `flai upgrade`, which replaces the front matter but `topics`. `flai upgrade` brings the new `start` fields. It needs the release of flai that carries S-0554: an older flai tells the built-in roles what it always did and starts them on its own rules, whatever their files say.
- S-0510 A project's manifest may name a Dockerfile for its test tiers' tools under `agent.image.layer` (patch, ADR-0203): `system-flow.yaml` shows the key as a comment under `agent`, a path from the root built over the harness's image as `flai-agent-<key>-<inner>:local`, the project's alone and never copied into a story. The template ships no Dockerfile and names none. It needs a flai that has it, the release that carries S-0510: an older flai reads past the key, and its `flai agent set` and `flai agent clear` drop it.

## 1.1.19 - 2026-11-02

- S-0423 The template ships a baseline publish formula that fetches, evaluates orchestration.release, and publishes what is pending, the orchestrator starts it in place of calling release_publish, and it is run once here (patch).
- S-0423 Publishing is the baseline `publish` formula (patch, ADR-0240): the template ships `design/workflows/formulas/publish.md`, whose three steps, each `in: main`, run `scripts/fetch.sh`, `flai release --evaluate --require-met`, and `flai release --pending --json`, and ships `scripts/fetch.sh`. The orchestrator's role file lists `flai formula run publish` under `orchestration.permissions.publish`, and its rule 13 runs `flai formula run publish --ready --autocommit` when `release_evaluate` is met, calling `release_publish` only where the project has no publish formula. In `strategic-agents.md`, "As the orchestrator" says the same, and a strategic agent runs no formula but the orchestrator's `publish`. In `work-management.md`, the publishing rule says publishing is the `publish` formula's steps, in the main checkout, and that `flai release --pending` refuses an agent `flai serve` started while the `push` host action is off. It needs a flai that has it, the release that carries S-0423: an older flai reads past a step's `in` and runs it in the worktree, has no `--require-met`, and lets a served agent publish with `push` off.

## 1.1.18 - 2026-11-02

- S-0422 A story's agent works a formula's instance on its branch, a role step runs its role charged to the instance, a failed step asks on a thread, and a formula starts from its schedule or a role (patch).
- S-0422 A story's agent works a formula's instance step by step, and a formula starts from its schedule or a role (patch, ADR-0239): in `work-management.md`, "Rules" gains a rule that a story with `formula:` is that formula's instance, whose tasks are its steps, written already: the agent writes, reviews, adds, rewrites, and cancels none of them, works them in their layers, runs each step itself from the root of the worktree, starts a role step with `role_run` on the story with the step's prompt and inputs and holds `wait_for_events` until it ends, writes each step's exit in its task's Notes and closes the task with `task_done`; the same rule says a step fails when its command or script exits other than 0 or its role run ends `failed` or `asked`, that the role run's end is the change of kind `agent` on the story, not to be let pass, and that on a failure the agent runs nothing after the step, blocks its task naming the step and its exit, writes the exit and the last 40 lines of its output in the task's Notes, opens a thread on the story naming the step, writes its Current state and Next steps, and ends, then, started again on the answer, unblocks the task, runs the step again, and goes on. In `strategic-agents.md`, the orchestrator's acceptance says a formula's instance is accepted as any story even when its branch changes nothing, its evidence one item per criterion, `- <n>: T-nnnn done`, naming the task of its step, and that flai refuses a task not done or not the instance's. `design/workflows/formulas/README.md` lists `schedule` among a formula's front-matter fields, a cron expression in UTC or `daily` on which `flai serve` makes the instance in ready while the `formula` host action is on, and not on a formula with inputs; it names `flai formula run <name> --ready`, how the instance's agent works and fails a step, and a role file's `flai formula run <name>` entry. It needs a flai that has it, the release that carries S-0422: an older flai tells an instance's agent nothing of its steps, refuses its `role_run`, wants changed files as an instance's evidence, has no `--ready` and no `formula` host action, and reads past a `schedule`.

## 1.1.17 - 2026-11-02

- S-0421 A formula is a markdown file under design/workflows/formulas that flai check validates, and flai formula run makes a story from it with one task per step and the steps' after between them (patch).
- S-0550 Hub files merge without a stop (patch, ADR-0228): `.gitattributes`, in the root and in the template repository's own root, gives `CHANGELOG.md` `merge=union`, and `git.md` says a story writes its changelog lines under `## Unreleased`, which `flai release` names the version, leaving a new empty `## Unreleased` above it. This changelog starts with that section. In `decisions.md`, `flai adr new` writes the ADR index again from the ADR files in place of adding a row, and the index is never edited by hand. `design/adrs/README.md` says its table is generated by `flai adr index` and written the same way by `flai adr new` and `flai adr accept`, and that `flai check` reports a table that differs. It needs a flai that has it, the release that carries S-0550: an older flai edits one row of the index, reports no `adr.index` difference but a missing or extra row, has no `flai adr index` or `flai check --fix`, and puts its release bullets under a new version heading above `## Unreleased`, whose lines it leaves where they are.
- S-0546 The close-out is a flai serve job the story's agent waits on (patch, ADR-0229): in `work-management.md`, `delegation.md`, and `code-quality.md`, the story's agent asks flai serve for the close-out with the MCP tool `verify`, or `flai verify S-nnnn --job -m "<message>"`, holds `wait_for_events` until its `verified` event, reads the result with `flai verify S-nnnn --last`, and never runs the close-out script in a turn while flai serve runs. A passing verdict the verify record holds at a clean commit is answered at once and is the passing run. Where no flai serve runs, the request says so after ten seconds and the agent runs `scripts/close-out.sh` itself as before. `wait_for_events` is for the `verified` event too, a verifier asks for no job unless its prompt says to, and `scripts/close-out.sh`'s header says the job runs it. It needs a flai that has it, the release that carries S-0546: an older flai's `verify` tool runs `flai verify` in the MCP server and knows no `--job`.
- S-0551 A story starts on a trial merge instead of an overlap hold, and after holds a story for a dependency only, so the worktrees run stories in parallel as people on one remote do (patch).
- S-0551 The conventions say a trial merge settles an overlap and `after` names a read dependency, with its reason in the story's Notes (patch, ADR-0230): in `work-management.md`, "Rules" gains a rule that a ready story whose claim overlaps a story in progress starts when a trial merge of that story's branch at the ready story's base is clean, and is held on overlap only when the trial conflicts, the hold's reason naming the conflicting paths, or when it cannot run, for want of a branch or of git 2.38, with the shared paths and the paths shared by agreement clearing an overlap before any trial; and a rule that a story's `after` names only a story whose output it reads, with the reason in its `## Notes` naming that story, never an order of preference or a guard against a conflict, and that `flai check` advises `wip.after-reason` of an `after` the Notes do not name. The rule on a message about a ready story your story holds on overlap says it is held because the trial conflicted or could not run; the close-out rule leaves out a `wip.after-reason` on another story beside a `wip.after-hub`, and keeps the story's own, advisory; and the rule on a trial-merge conflict at sync settles it by narrowing a change or leaving the paths to the other story until it is accepted, no longer by naming it in `after:`. In `strategic-agents.md`, "As the planner" says a folder touch overlaps a ready story, which a trial merge judges, so two stories that touch one file may run together; that the planner names in `after` only a story whose output the story reads, with the reason under `### Planning` in its Notes, never an order of preference nor a guard against a conflict; and that the plan's thread names each `after` with the output it reads. It needs a flai that has it, the release that carries S-0551: an older flai holds every overlap outside the shared paths and the shares, and gives no `wip.after-reason`.
- S-0421 A repeatable process is a formula (minor, ADR-0238): `design/workflows/formulas/README.md` says what a formula file holds, its inputs and its steps, each running a flai command, a script under `scripts/`, or a role with a prompt, and how `flai formula run` makes from it a backlog story with one task per step; `design/workflows/README.md` links it in place of "Not yet". In `strategic-agents.md`, the rule in "Rules" that a strategic agent never edits a role file adds that a repeatable process is a formula, run with `flai formula run`, which makes an ordinary story a story's agent works, and that a strategic agent never writes, edits, or runs one. It needs a flai that has `flai formula`, the release that carries S-0421: an older flai has no `flai formula` and reports no `formulas.file`.

## 1.1.16 - 2026-11-01

- S-0551 A story starts on a trial merge instead of an overlap hold, and after holds a story for a dependency only, so the worktrees run stories in parallel as people on one remote do (patch).

## 1.1.15 - 2026-11-01

- S-0546 The close-out runs as a flai serve job the story's agent waits on by event, so it never dies at the harness's tool timeout and is never re-run from the start (patch).

## 1.1.14 - 2026-11-01

- S-0550 Hub files merge without conflict: the ADR index, the issues summary, and the changelog take a union merge or are generated, and shared paths raise no overlap notice (patch).

## 1.1.13 - 2026-10-31

- S-0523 The orchestrator cannot set a cost of delay input the operator decided on an epic or a story past the backlog (patch).

## 1.1.12 - 2026-10-30

- S-0419 The planner, the orchestrator, and the analyzer start through the path a defined role takes, with their prompts read from their role files, and behave exactly as today (patch).
- S-0419 The planner, the orchestrator, the analyzer, and the curator run from their role files (patch, ADR-0207 §4): each one's harness definition takes as its prompt the body of `design/workflows/roles/<name>.md`, the baseline text with the project's additions below the marker, so a project changes what a built-in role is told by writing there. A project that lacks one of the four files runs the baseline flai carries, and `flai check` gives a new advisory warning, `roles.baseline`, which `--strict` passes over, naming `flai upgrade`, which adds the file. The description, the tools, and the model still come from `.claude/agents/<name>.md`. In `strategic-agents.md`, the section "Rules" gains a rule saying a project adds to a built-in role below its role file's marker, never above it, and `design/workflows/roles/README.md` names `roles.baseline` beside the other role checks. It needs a flai that has it, the release that carries S-0419: an older flai gives a built-in role its `.claude/agents/<name>.md` prompt and does not read the role file's body.
- S-0523 The orchestrator cannot set a cost of delay input the operator decided on an epic or a story past the backlog (patch).
- S-0523 A new permission, `orchestration.permissions.set_cost_of_delay`, off by default, lets the orchestrator add or change the cost of delay inputs of any epic or story that is not done, cancelled, or archived (patch, ADR-0224): in `strategic-agents.md`, "As the orchestrator" gains a rule that, with `set_cost_of_delay`, the orchestrator sets a cost of delay input the operator decided on a thread, as their answer or a recommendation they confirmed, on the epic or the story it concerns, whether or not it or its epic has inputs, with `item_edit` `cost_of_delay` or `flai edit`'s input flags, the inputs only, never a value, a removal, another field, or a figure of its own. The `plan_backlog_stories` rule keeps a backlog story's first inputs, when neither it nor its epic has any, and has the orchestrator recommend any other input a story's planner asks for and leave the thread open; the `autonomous` rule's money exception names that first input alone; and "Asking the operator" names both cases and says the orchestrator never sets a value and never changes an input on its own judgement. Rules 3 and 10 of `design/workflows/roles/orchestrator.md` say the same, and its front matter grants `item_edit` and `flai edit` under `cost-inputs` to the new setting. It needs a flai that has it, the release that carries S-0523: an older flai's `flai check` reports `set_cost_of_delay` in a role file as `roles.file` and in the manifest as `manifest.orchestration`, and it refuses the orchestrator an epic and a started story.

## 1.1.11 - 2026-10-30

- S-0524 flai plan --candidates lists no epic or story planned before, so the orchestrator cannot ask the planner to plan one again (patch).
- S-0524 The orchestrator may ask the planner again for an epic or a story planned before, on which the operator has written since its newest planner run ended (patch, ADR-0222): in `strategic-agents.md`, the `plan_backlog_epics` and `plan_backlog_stories` rule of "As the orchestrator" says that `flai plan --candidates` lists some epics and stories as planned before, with a `thread`, that the orchestrator reads that thread with `thread_get` first, and that it starts the planner for such an item only when the operator's entry asks for a change to the plan, a story or task to add, split, merge, or drop, a changed outcome, or a changed figure, and never for a confirmation that changes nothing. Such a run records the trigger `orchestrator; TH-nnnn`, and the planner's prompt names the thread. It needs a flai that has it, the release that carries S-0524: an older flai lists no item planned before, so the orchestrator asks for none.

## 1.1.10 - 2026-10-30

- S-0512 search.test.ts 'lists ADRs with the supersession chain' fails on main since ADR-0202's status became rejected, a status outside the four the test and the ADR template name (patch).

## 1.1.9 - 2026-10-30

- S-0512 An ADR's status may be `rejected`, the fifth status, immutable as an accepted one is, and flai check reports adr.status on any status outside the five (patch).
- S-0512 The ADR template names `rejected` as the fifth status (patch, ADR-0223): the status comment in `design/adrs/0000-template.md` reads `proposed | accepted | superseded | deprecated | rejected`. A rejected ADR is a proposed decision the operator declined in favour of another, and it is immutable once set. `flai check` reports `adr.status` on an ADR whose status is outside the five, and `flai doc` refuses any change to a rejected ADR but its `topics`. It needs a flai that has it, the release that carries S-0512: an older flai reports no `adr.status` and lets `flai doc` change a rejected ADR.

## 1.1.8 - 2026-10-29

- S-0418 A role a project defines starts on an event or on a schedule, as its role file's trigger says, coalesced and logged with its trigger as the planner's runs are (patch).
- S-0418 `flai serve` starts a role a project defines on each trigger its role file names (patch, ADR-0207 §3): `asked`, as before, through `flai role run`, the MCP tool `role_run`, and the host API's `role.run`; `{event: <event>, when?: <condition>}`, when an event of ADR-0211's vocabulary happens that the entry matches, coalesced over `orchestration.coalesce` into one run per item, or one for a role that takes none, with the events waiting kept in `serve/role-reasons.json`; and `{schedule: <setting>}`, on no item, each time the setting comes round: a new manifest setting, `roles.<name>.schedule`, a five-field cron expression in UTC or `daily`, or a built-in role's `planning.schedule`, `analysis.schedule`, `digest.schedule`, or `orchestration.schedule`. Each runs only while the host action the file names is on. A run records its trigger, `asked`, `<event> <ID>` such as `moved S-0012`, or `schedule <spec>` such as `schedule daily`, joined by semicolons when coalesced, in `serve/agents.json`, on its activity entry's `- Trigger:` line in `wip/agents/<name>.md`, and in the journal. `flai manifest set roles.<name>.schedule=<value>` writes the setting, and `flai check` reports one that does not parse, never comes round, or is set on a built-in role as `manifest.roles`. No template file changes. It needs a flai that has it, the release that carries S-0418: an older flai starts a defined role only when asked, and reads no `roles.<name>.schedule`.

## 1.1.7 - 2026-10-29

- S-0537 flai prime --role orchestrate takes the run's reasons and primes for them, the role's conventions once and per reason what it needs, instead of the general pack (patch).
- S-0537 The conventions mark the sections a pack primed for the orchestrator's reasons keeps (patch, ADR-0217): in `strategic-agents.md`, the section "As the orchestrator" gains two sections, "Drafts and the ready column" (`all, draft, ready`) and "Accepting a story" (`all, review`), by moving its rules, whose words do not change, and its list of permissions is written on one line; the rules for every action, planning, threads, and sub-projects stay under the section's own heading. "As the planner" carries the heading topics `all, planning, planned`, "As the analyzer" `all, analysis`, and "As the curator" `all, digest`, and in `work-management.md` "Rules" carries `all, review, draft, planned`. `all` keeps each section in every pack that has it today, so no other pack changes; a pack primed with reasons keeps a section tagged with other words only when one of them is a reason of the run or `orchestration`. It needs a flai that has it, the release that carries S-0537: an older flai prints these sections in every pack, a reason pack among none, and its `flai check` warns `doc.topic` on each of the reason and role words in these headings that no sub-project, story, or epic of the project uses.
- S-0537 The orchestrator primes for the reasons its start prompt names (patch, ADR-0217): step 1 of `design/workflows/roles/orchestrator.md` calls `prime` with role `orchestrate` and the forms the prompt gives its reasons, such as `thread:TH-nnnn` or `review:S-nnnn`, as `reasons`, and with none for the general pack when the prompt says so. In `strategic-agents.md`, the first rule of "As the orchestrator" says the same. Such a pack holds the role's conventions with the sections the reasons do not need left out, what each reason loads, and the digest's answers ranked against the reasons' threads, and no briefs or catalog. It needs a flai that has it, the release that carries S-0537: an older `flai serve` gives the reasons no forms, so the orchestrator primes with the general pack, and an older `prime` does not take `reasons`.

## 1.1.6 - 2026-10-29

- S-0536 The orchestrator runs for a reason and ends: its trigger names events, flai check rejects continuous, flai serve coalesces the reasons into one run naming them, wait_for_events ends the run when they are done, and ADR-0209 is accepted (patch).
- S-0536 The orchestrator runs for a reason and ends (patch, ADR-0209): `design/workflows/roles/orchestrator.md` names under `trigger` the events it acts on, `asked`, `{event: thread, when: awaits-orchestrator}`, `{event: moved, when: to-review}`, `{event: moved, when: to-backlog}`, `{event: edited, when: draft-changed}`, `{event: planned}`, `{event: release-due}`, `{event: ready-empty}`, `{event: reordered}`, and `{schedule: orchestration.schedule}`, in place of `continuous`, which `flai check` now reports on any role as `roles.file`. Its prompt says to act on each reason the start prompt lists, log each action, then end, and that `wait_for_events` answers `end: true`, `why: reasons done`, once they are done. In `strategic-agents.md`, the section "As the orchestrator" says the same and no longer says to wait on `wait_for_events` between decisions, and "Asking the operator" says the orchestrator ends rather than hold for an answer. `design/workflows/roles/README.md` drops `continuous` from the trigger vocabulary and lists `orchestration.schedule` among the schedules a trigger may name. It needs a flai that has it, the release that carries S-0536: an older flai's `flai check` reports `orchestration.schedule` in a trigger as `roles.file`, and its `flai serve` starts the orchestrator again whenever a run ends.

## 1.1.5 - 2026-10-29

- S-0417 flai serve starts a role a project defines on the operator's word, behind the host action its file names, with an activity document under wip/agents and the same journal entries as the built-in roles (patch).
- S-0417 A role a project defines in a role file under `design/workflows/roles/` runs on the operator's word (patch, ADR-0207): `flai role run <name> [<item>] [--input name=value]...`, the MCP tool `role_run`, and the host API's `role.run` start it behind the host action its file names, which `flai serve enable <action>` turns on, on an item its file takes or on none, in the main checkout, as `<name>` or `<name>-<item>`, with `FLAI_ROLE` set to its file's `role`. Its agent is `roles.<name>.agent` in `system-flow.yaml` over `agent`, which `flai manifest set roles.<name>.agent=<json>` writes; on `claude-code` it runs as a definition flai generates from its file, and nothing is written under `.claude/`. flai serve records the run in `serve/agents.json` under `roles`, its output in `serve/agents/<key>-<name>-<time>.log`, and what it did and cost in its own activity document, `wip/agents/<name>.md`, which `wip/agents/index.md` lists and `flai check` validates; `activity_log` and the new `flai activity log <kind> "<summary>"` take its name as the kind. No template file changes. It needs a flai that has it, the release that carries S-0417: an older flai has no `flai role run` or `flai activity log`, ignores `roles.<name>.agent`, and neither lists nor checks a defined role's activity document.

- S-0416 flai guard reads a role's permitted calls from its role file and refuses the rest, and the planner's, the orchestrator's, and the analyzer's rules move into their files with their guard tests unchanged (patch).

## 1.1.3 - 2026-10-29

- S-0535 flai emits the events the orchestrator's trigger names: planned, ready-empty, release-due, a thread coming to await an agent, and the conditions awaits-orchestrator, draft-changed, and to-review (patch).
- S-0535 The roles README lists the trigger events and conditions (patch, ADR-0211): `design/workflows/roles/README.md` gains a section, "Triggers", with a table of every event a role file's `trigger` may name, `moved`, `thread`, `planned`, `ready-empty`, and `release-due` among them, and a table of every trigger condition, with the event it qualifies and when it holds, `to-review`, `to-backlog`, `draft-changed`, and `awaits-orchestrator` among them. No role file changes. It needs a flai that has it, the release that carries S-0535: an older flai's `flai check` reports a role file that names a new event or condition as `roles.file`.

## 1.1.3 - 2026-10-28

- S-0416 `flai guard` holds every strategic role to its role file (patch, ADR-0207, ADR-0210): the `Edit|MultiEdit|Write|NotebookEdit` entry of `.claude/settings.json` runs `flai guard` for any `FLAI_ROLE`, not only `plan`, `orchestrate`, `analyze`, and `curate`, behind `[ -n "$FLAI_ROLE" ] || [ -n "$FLAI_STORY" ] || exit 0;`, so the file edits of a role a project defines are held too. `flai guard` reads each role's rules from its file under `design/workflows/roles/`: the reads every agent has pass; each MCP tool, flai command, and folder to edit the file lists passes under its condition, and a call under a `permissions` entry only while the operator has its setting on, `orchestration.permissions.<p>` for the orchestrator and `roles.<name>.permissions.<p>` in `system-flow.yaml` for any other role; everything else is refused, naming the role, the rule, and the file. A built-in role with no file is held to flai's own copy; a defined role with no file, or a role whose file does not parse, is refused every write. A defined role writes as itself alone, as the planner does. The planner may no longer set or clear a story's cost of delay inputs. It needs a flai that has it, the release that carries S-0416: an older `flai guard` holds only the four built-in roles, from its own code, and passes a defined role's calls.

## 1.1.2 - 2026-10-28

- S-0502 A thread with a pending orchestrator recommendation waits on the operator however long it takes, with no setting to confirm it after a threshold (patch).

## 1.1.1 - 2026-10-28

- S-0502 The orchestrator marks a recommendation on money or a change to the host for the operator alone, and `flai serve` confirms its other recommendations after `orchestration.permissions.confirm_after` (patch, ADR-0206): in `strategic-agents.md`, the section "As the orchestrator" says that wherever it posts a recommendation, under `answer_threads` or `plan_backlog_stories`, it gives `thread_reply` `operator_only: true` with one about money (spend, a paid service, a price) or a change to the host (installing or upgrading software, configuration outside the repository, credentials), that while `confirm_after` is set `flai serve` confirms its other recommendations on a thread a story's agent or a planner opened once they have waited that long with no answer from the operator, and that it recommends there only an answer it would stand behind as the answer. The section "Asking the operator" says that on a planner's thread such a confirmation is the answer, as the operator's confirmation is. The orchestrator's definition, `.claude/agents/orchestrator.md`, says the same. It needs a flai that has it, the release that carries S-0502: an older flai does not know `orchestration.permissions.confirm_after`, so its `flai check` reports it as a permission it does not know and its `flai serve` confirms nothing, and its `thread_reply` has no `operator_only`.

## 1.1.0 - 2026-10-28

- S-0414 A strategic role is a markdown file under design/workflows/roles that flai reads and flai check validates, and the template ships the planner, the orchestrator, and the analyzer as baseline role files (minor).

## 1.0.122 - 2026-10-28

- S-0414 A strategic role is a file under `design/workflows/roles/` (patch, ADR-0207): the template ships a new design folder, `design/workflows/`, for what flai runs as data, with `roles/` holding `planner.md`, `orchestrator.md`, `analyzer.md`, and `curator.md` and a `README.md` listing them. A role file's front matter names the role, its host action, its triggers, the items a run takes, its topics, the calls `flai guard` allows it, plain or under a condition flai implements, the calls only the operator's settings allow under `permissions`, and the fields flai generates its harness definition from; its body is the definition's prompt, with the baseline marker, below which a project adds its own and `flai upgrade` keeps it. `design/README.md` and `CLAUDE.md` list the folder. In `strategic-agents.md`, the first rule says each role is defined by its role file, from which flai generates its harness definition, and that a role, a project's own included, runs as the operator, on the host with the operator's credentials, so the safety note on starting an agent applies to it; the rule on code says never to edit a role file, since a change to a role is a story the operator accepts. `flai check` reports `roles.file`, `roles.grant`, and `roles.definition`, each an error, on a file that does not parse or names what flai does not know, grants a call outside the permission that gates it, or has a harness definition its rules refuse. Nothing reads the files to decide yet: `.claude/agents/` keeps the definitions, and `flai serve` starts only the four built-in roles. It needs a flai that has it, the release that carries S-0414: an older flai has no `flai role`, and its `flai check` does not read the role files.

## 1.0.121 - 2026-10-28

- S-0504 The curator has never run on system-flow, so no thread is in any entry's asked_again and the digest's repeat measure reads 0 whatever was asked (patch).

## 1.0.120 - 2026-10-28

- S-0504 The analyzer reads the curator's runs before the digest's repeats (patch, ADR-0204): in `strategic-agents.md`, the section "As the analyzer" says to read `digest.curator` of `flai stats --json` before `asked_again`. A week without `asked_again`, or a curator with `runs` 0, is unmeasured, not zero repeats, and is never reported as a finding that the digest works. It needs a flai that has it, the release that carries S-0504: an older flai sends `asked_again` 0 in every week and no `curator`, so the analyzer cannot tell an unmeasured week from one without repeats.

## 1.0.119 - 2026-10-28

- S-0498 A pending recommendation waits a day or more for the operator's confirmation while its story idles in progress (patch).

## 1.0.118 - 2026-10-26

- S-0498 The manifest's `threads` block says when `flai serve` reminds the operator of a thread that awaits them (patch, ADR-0205): the template's `system-flow.yaml` gains a commented `threads:` block with `remind_after`, how long a thread may await the operator before they are reminded of it, unset by default so that nothing is reminded, and `remind_every`, how often they are reminded again while it still awaits them, `24h` when unset, both Go durations that `flai manifest set` writes. It needs a flai that has it, the release that carries S-0498: an older flai does not know `threads.remind_after` or `threads.remind_every`: its `flai manifest set` refuses both keys, and written by hand they are ignored, by its `flai check` too, and its `flai serve` reminds no one.
- S-0498 `flai serve` blocks a story whose agent ended its session asking the operator, until the answer starts it again (patch, ADR-0205): in `work-management.md`, the rule on asking the designer says that while the agent waits on its question, `flai serve` blocks the story with the reason `awaiting the operator on TH-nnnn` and closes that interval before it starts the agent again on the answer, so the agent need not run `flai block` for the question, and that a block it wrote itself with `flai block` stays open until it runs `flai unblock`. It needs a flai that has it, the release that carries S-0498: an older `flai serve` blocks nothing, and an agent that ends on a question there leaves its story unmarked.

## 1.0.117 - 2026-10-25

- S-0434 flai stats reports per week the threads opened to the operator per completed story and how many asked what a digest entry already answered, and the dashboard charts it (patch).

## 1.0.116 - 2026-10-24

- S-0434 The analyzer reads the digest's measure on a bottlenecks run (patch, ADR-0200): in `strategic-agents.md`, the section "As the analyzer" says that on a bottlenecks run it reads `digest.weeks[]` of `flai stats --json` as evidence of the questions that wait on the operator, the threads opened to the operator per completed story, `per_story`, and the repeats, `asked_again`, and says whether both fell over the window. It needs a flai that has it, the release that carries S-0434: an older flai's `flai stats --json` has no `digest`, so the analyzer finds no such figures to read.

## 1.0.115 - 2026-10-24

- S-0432 The curator runs after each acceptance and on a schedule, marks an entry the design now records absorbed, and compacts an entry no one has cited within the window (patch).

## 1.0.114 - 2026-10-24

- S-0432 The curator runs after acceptances and on `digest.schedule`, marks absorbed the entries a document now records, and compacts the entries no one cited within `digest.compact_after` (patch, ADR-0199): the curator's definition, `.claude/agents/curator.md`, says `flai serve` starts it after a story's acceptance, when `digest.schedule` comes round, or when the operator asks, and gains two steps: in every run it searches the design with `doc_search` on each active entry's title and marks absorbed with `flai digest absorb <id> --by <path>`, and `--heading`, only an entry a design document, convention, or ADR states, then runs `flai digest compact` once; its one-line summary names the entries it absorbed and compacted too. In `strategic-agents.md`, the section "As the curator" says the curator keeps the digest through `flai digest new`, `edit`, `absorb`, and `compact`, looks for absorption in every run, runs `flai digest compact` once after its absorptions, and ends naming the entries it wrote, merged, absorbed, and compacted. The template's `system-flow.yaml` gains a commented `digest:` block with `schedule` and `compact_after`, which `flai manifest set` writes. It needs a flai that has it, the release that carries S-0432: an older flai has no `flai digest absorb`, `cited`, or `compact`, and its `flai serve` starts the curator only when the operator asks. It does not know `digest.schedule` or `digest.compact_after`: its `flai manifest set` refuses both keys, and written by hand they are ignored, by its `flai check` too. Its guard refuses the curator `flai digest absorb`, `cited`, and `compact`.

## 1.0.113 - 2026-10-24

- S-0431 The curator, a strategic agent behind the curate host action, takes in what the archive and the threads gained since its last run as digest entries written through flai alone (patch).

## 1.0.112 - 2026-10-24

- S-0431 The curator, a fourth strategic agent, keeps the digest behind the `curate` host action (patch, ADR-0196): the template ships `.claude/agents/curator.md`, the curator's definition, which reads what `flai digest harvest` lists since its last run, writes an entry with `flai digest new` for each fact the digest lacks, merges one into the entry that holds it with `flai digest edit`, records `asked_again`, never writes a secret's value, edits no file, authors no work item, and ends with a one-line summary naming the entries it wrote and merged. `.claude/settings.json` runs `flai guard` on `Edit|MultiEdit|Write|NotebookEdit` when `FLAI_ROLE` is `curate`, as for `plan`, `orchestrate`, and `analyze`. In `strategic-agents.md`, `roles` gains `curate`, the opening, the rules, and "Asking the operator" name the curator, a new section "As the curator" says the same as its definition, and "Logging your activity" names `wip/agents/curator.md`. The conventions README's row for `strategic-agents.md` and `wip/agents/README.md` name the curator and its activity document. It needs a flai that has it, the release that carries S-0431: an older flai has no `flai curate`, no `curate` host action, no MCP tool `curate`, and no `--role curate` for `flai prime`, and its `flai check` warns `conventions.roles` on `curate`. Its guard does not know the role: it passes a curator's calls unchecked, file edits and work item writes included, save the shared-paths rules and `flai forge push`, which hold every session `flai serve` starts, and `release_publish`, which only the orchestrator may call.

## 1.0.111 - 2026-10-23

- S-0430 flai prime gives a story's agent the digest entries its topics and touches select, and the orchestrator the entries on the threads it answers, ranked within the budget and marked as the digest's (patch).
- S-0491 Add sub-project management (patch).
- S-0491 Sub-projects are added, changed, and removed through `flai subproject`, and the orchestrator may do it with `edit_subprojects` (patch, ADR-0195): in `strategic-agents.md`, the section "As the orchestrator" says that with `orchestration.permissions.edit_subprojects` it adds, changes, or removes a sub-project only when a story or a thread asks, reads them with `subprojects`, runs `flai subproject add`, `set`, or `remove` with `--autocommit` and a `Co-Authored-By:` trailer, never `subproject_edit`, which commits nothing, and logs the change with `activity_log`. The orchestrator's agent definition, `orchestrator.md`, gains the tool `subprojects`, the permission in its step 3, and the same rule in a new step 13. The template's `system-flow.yaml` gains a comment above `projects` saying what an entry holds and that `flai subproject add` writes one, and `CLAUDE.md`'s row for `system-flow.yaml` says `flai subproject` adds, changes, and removes sub-projects. It needs a flai that has it, the release that carries S-0491: an older flai has no `flai subproject`, no MCP tools `subprojects` and `subproject_edit`, and no `manifest.projects` check. It does not know `edit_subprojects`: its `flai manifest set` refuses the key, and a permission written by hand stays off, its `flai check` reports it as a `manifest.orchestration` error, and its `flai manifest set` refuses every other change while it is there.

## 1.0.110 - 2026-10-23

- S-0430 flai prime gives a story's agent the digest entries its topics or claim select, and the orchestrator the answers the operator gave to the questions its threads ask again (patch, ADR-0194): in `work-management.md`, the rule on asking the designer says to read first the digest entries the pack loads under its `digest` heading, what past stories decided and the operator answered; to ask only what no entry answers; and, when relying on an entry, to cite its `D-nnnn` in the narrative's `## Decisions` or on the thread and check it against the design before changing what it describes, since citing an entry is what keeps it from being compacted. In `strategic-agents.md`, the section "As the orchestrator" says under `answer_threads` that its pack carries the digest's `answer` and `recommendation` entries ranked against each thread awaiting the operator, with the reason `thread TH-nnnn; rank n`, and that when one answers a thread's question it is the answer the operator gave last time: it gives the entry's path as the `source` and names its `D-nnnn` in the reply. It needs a flai that has it, the release that carries S-0430: an older flai's prime loads no digest entry.

## 1.0.109 - 2026-10-23

- S-0428 The digest, what past stories learned, is one markdown file per fact in `design/digest/`, written through `flai digest` (patch, ADR-0191): the template ships `design/digest/README.md`, which says what an entry is, that it is named `D-nnnn-<slug>.md`, what its front matter holds, that the folder has no index since `flai digest list` is one, that an entry says where a secret lives and never its value, that only flai and the digest's keeper write there, and that nothing is deleted. `design/README.md` and `CLAUDE.md` gain the folder's row beside `analysis/`. Writing, listing, and checking entries need a flai that has them, the release that carries S-0428: `flai digest new`, `edit`, `list`, and `show`, and `flai check`'s `digest.entry` and `digest.secret`; an older flai has no `flai digest`, and its `flai check` warns `doc.updated` on every entry, since it checks the folder as ordinary design documents.

## 1.0.108 - 2026-10-22

- S-0476 A component's example may carry `answers`, so the component harness answers a framed component's requests to the app's own server from them (patch, ADR-0187): `design/components/README.md` says each example may carry the `answers` the harness gives the component's requests to the app's own server, as fixtures not checked against the app's routes, and that a story that changes what a route answers edits the examples' answers that copy it. Checking answers and answering from them need a flai that has them, the release that carries S-0476; an older flai's `flai check` reports `answers` as a key it does not name.
- S-0467 The orchestrator accepts on a dirty main, leaves a story sent back to its agent, finishes an acceptance of its own that stopped, and resolves a thread of its own once its concern is gone (patch, ADR-0189): in `strategic-agents.md`, the section "As the orchestrator" says under `accept_reviews` that files the main checkout has not committed stop nothing, and the blocker `dirty_main` holds a story only while its change would overwrite one of them; that a thread it opened that nobody else wrote on is the blocker `own_thread_open`, which it resolves with `thread_resolve` and a reason once its concern is gone, then accepts; that it opens a thread on a story in review only for a reason not to accept it, and resolves that thread once the reason is gone; that when `flai accept` says it sent the story back over a rebase it cannot settle, it logs that and does nothing more, since flai moved the story back to `in-progress` and `flai serve` starts its agent on flai's thread; and that it runs `flai accept <S-nnnn> --by orchestrator` again to finish an acceptance of its own that stopped after its move to `done`, while one anyone else made stays the operator's. The orchestrator's agent definition, `orchestrator.md`, says the same in its step 11. It needs a flai that has it, the release that carries S-0467: an older flai refuses the orchestrator's acceptance on any uncommitted file outside `wip/`, lists no `dirty_main` or `own_thread_open`, leaves a stopped rebase in the story's worktree, and refuses the orchestrator the finishing of any stopped acceptance.
- S-0468 A task names files in its touches, the planner keeps a folder on a story only with its Planning note, and `after` names only a change a story needs (patch, ADR-0188): in `strategic-agents.md`, the section "As the planner" says flai refuses a task a folder touch and refuses the planner's folder touch on a story unless the story's `### Planning` heading names the folder, and that `after` on a story names only a story whose accepted change it needs on main, never an order of preference, which the pull order sets. In `work-management.md`, the touches rule says flai refuses a task's folder touch, and the close-out leaves out a `touches.folder` or a `wip.after-hub` on another story, both advisory, keeping the story's own, advisory. The planner's agent definition, `planner.md`, says the same folder and `after` rules in its step 3. It needs a flai that has it, the release that carries S-0468: an older flai neither refuses a folder touch nor reports `touches.folder` and `wip.after-hub`.

## 1.0.107 - 2026-10-21

- S-0464 The merge queue's batch runs smoke with no CLOSE_OUT_STORY, so scripts/check.sh runs an unscoped flai check --strict and fails every batch on findings outside its stories (patch).
- S-0464 The merge queue's batch scopes `scripts/check.sh` to the stories it verifies, so a finding on main outside every one of them no longer fails it (patch): with `MERGE_QUEUE_STORIES` set, as the merge queue's batch and each bisection step set it to the stories they verify, comma-separated, and `CLOSE_OUT_STORY` unset, `check.sh` runs `flai check --strict --story "$MERGE_QUEUE_STORIES"`, so a finding outside every one of them is a note, and records no issue, since the batch's checkout is never committed. With `CLOSE_OUT_STORY` set it runs as before, and with neither, as in CI and make, every finding counts. `scripts/README.md` says so. It needs a flai that has it, the release that carries S-0464: `flai check --story` with several stories, and the batch's `MERGE_QUEUE_STORIES`; an older flai's batch sets neither variable, and the check is unscoped as before.

## 1.0.106 - 2026-10-21

- S-0453 A thread awaits an agent only when the agent takes part in it or it is on the agent's own story, so a story's agent no longer counts the threads awaiting the operator as its own (patch).
- S-0453 The orchestrator answers the threads `inbox` marks `awaiting: "operator"` (patch, ADR-0181): in `strategic-agents.md`, the section "As the orchestrator" says that under `answer_threads` it takes from `inbox` the threads it marks `awaiting: "operator"`, which `inbox` lists in the orchestrator's role without `all: true`, and leaves out those it opened, those whose last entry is its own, those with a `pending_recommendation`, and those whose last entry is by neither a story's agent nor a planner, such as `flai serve`'s notices. The orchestrator's agent definition, `orchestrator.md`, names them the same way in its step 9. It needs a flai that has it, the release that carries S-0453: an older flai marks no thread `awaiting: "operator"`, so under it the orchestrator finds none to answer.

## 1.0.105 - 2026-10-20

- S-0403 With accept_reviews on and the queue running, the orchestrator enqueues each story in review it has verified instead of accepting it, never lands or bisects by hand, and opens no gate thread on a story the queue will verify (patch).

## 1.0.104 - 2026-10-20

- S-0403 With accept_reviews on and the queue running, the orchestrator enqueues each story in review it has verified instead of accepting it, never lands or bisects by hand, and opens no gate thread on a story the queue will verify (patch).
- S-0403 While the merge queue runs, the orchestrator enqueues each story it has verified instead of accepting it, and the queue lands it as the orchestrator with its evidence (patch, ADR-0093, ADR-0173, ADR-0176): in `strategic-agents.md`, the section "As the orchestrator" says that under `accept_reviews`, while the merge queue runs for the project, with the `merge-queue` host action on, `accept_reviews` on, and acceptance local, it verifies each story as before, writes the evidence, and enqueues the story with the MCP tool `queue_add`, giving the commit its verifier checked and the evidence, in place of `flai accept --by orchestrator`. It logs each enqueue with `activity_log`, naming the story, its place in the queue, and the policy figure. It never lands, bisects, holds, resumes, or dequeues a story by hand, and opens no thread for a blocker the queue settles: a verify not at the branch's head, a dirty main checkout, or a rebase that stops inside the shared paths. `flai serve` says in its prompt whether the queue runs. The orchestrator's agent definition, `orchestrator.md`, gains the tool `queue_add`. It needs a flai that has it, the release that carries S-0403: `flai queue add --by orchestrator --verified --evidence` and `queue_add`, the refusal of `flai accept --by orchestrator` while the queue runs, and the guard's rules for the queue.

## 1.0.103 - 2026-10-19

- S-0405 With the merge queue on, a story's close-out and flai verify leave the test tiers the manifest marks for the queue to the batch, so a close-out main outruns no longer runs integration and smoke twice (patch).

## 1.0.102 - 2026-10-19

- S-0405 While the merge queue can batch, a story's close-out and flai verify leave the test tiers the manifest marks queue to the batch, which runs them (patch).
- S-0405 While the merge queue can batch, a story's close-out and flai verify leave the test tiers the manifest marks `queue: true` to the batch, which runs them (patch, ADR-0174): in `work-management.md`, the close-out rule says that while the merge queue can batch for the project, with the `merge-queue` host action on for it, `orchestration.permissions.accept_reviews` on, and acceptance local, `flai verify` lists each such tier as `queued`, left to the merge queue, and the close-out passes without it, and that `flai verify S-nnnn --all` runs it too. `scripts/close-out.sh` says in its header which tiers it leaves to the queue. A tier in `system-flow.yaml`'s `tests` may carry `queue: true`; the template's manifest marks none. The merge queue's batch runs every tier its paths select, those marked `queue` included. It needs a flai that has it, the release that carries S-0405; an older flai ignores the key and runs every tier, and its `flai manifest set tests=<JSON>` refuses a tier that carries it.

## 1.0.101 - 2026-10-19

- S-0399 flai serve builds a batch of the enqueued stories in a worktree of its own, rebased on main in order, and verifies it once with the tiers flai verify runs, behind the merge-queue host action (patch).
- S-0399 The template's `system-flow.yaml` shows the merge queue's batch size, commented out (patch, ADR-0173): a `merge_queue` block with `batch_max`, the most enqueued stories one batch verifies together, 4 when unset. A value that is not a whole number of one or more stops every command that reads the manifest, naming the key, and `flai manifest set merge_queue.batch_max=N` writes it. The queue runs in `flai serve` with no model, behind the `merge-queue` host action, off by default, while `orchestration.permissions.accept_reviews` is on, and under local acceptance only. `flai queue add`, `remove`, `hold`, and `resume` enqueue a story in review, take it out, and hold and resume the queue. Landing a verified batch is a later story's, so stories are still accepted by hand. The key, the commands, and the host action need a flai that has them, the release that carries S-0399; an older flai ignores the block.

## 1.0.100 - 2026-10-18

- S-0446 flai check finds `components.examples` outside the story at close-out (patch).
- S-0446 A close-out records no issue for the note `components.examples` gives when a story's worktree has no sub-project install (patch, ADR-0171): in `work-management.md`, the close-out rule says that the check scoped to the story also leaves out the note `components.examples` gives when it could not check a component's examples for want of `node` or a sub-project's svelte, unless the story changes a file under the folder it names, since only installing the tool clears it and the main checkout's check still reports it. A sub-project whose svelte is not installed now gets one such note on its examples folder rather than a warning on each examples file. It needs a flai that has it, the release that carries S-0446.

## 1.0.99 - 2026-10-18

- S-0397 Under pull-request acceptance, flai accept merges the story's pull request through the remote by the project's merge method, then fetches main and moves to done, archives, and commits as today (patch).
- S-0397 Under pull-request acceptance, flai accept merges the story's pull request through the remote by the project's merge method, then fetches main and moves to done, archives, and commits as today (patch, ADR-0170): `git.md`'s rule on accepting an item now covers both modes. Under local acceptance flai merges the story branch on the host. Under pull-request acceptance flai merges the story's pull request on the forge by `acceptance.merge_method`, through `flai serve` when the token is not at hand, deletes the story branch on `origin`, and brings main up to `origin`'s. Either way nothing is tagged and nothing else is pushed: the acceptance commit reaches the remote only when published. The merge needs a flai that has it, the release that carries S-0397; an older flai merges on the host under either mode.

## 1.0.98 - 2026-10-17

- S-0395 Under pull-request acceptance, flai accept and the orchestrator's acceptance refuse a story while a required check has not passed or a required review is outstanding, naming each (patch).
- S-0395 Under pull-request acceptance, flai accept and the orchestrator's acceptance refuse a story while a required check has not passed or a required review is outstanding, naming each (patch, ADR-0169): in `strategic-agents.md`, the orchestrator's dry run step says that under pull-request acceptance the blockers include the pull request's required checks that have not passed, its standing requested changes, and its missing approvals, which only CI and the team's reviewers clear. The orchestrator gains a rule that it never approves a pull request's review. The blockers need a flai that has them, the release that carries S-0395.

## 1.0.97 - 2026-10-17

- S-0393 Under pull-request acceptance, a story's move to review has flai serve push its branch and open or update one pull request from the project's pull request template (patch).
- S-0393 Under pull-request acceptance, flai serve pushes a story's branch when it moves to review and opens or updates its one pull request from the project's pull request template (patch, ADR-0166): `git.md` names the one exception to never force pushing, a story's own branch that `flai stream sync` rebased, which `flai serve`, never an agent, pushes with `--force-with-lease` on the head it last pushed. Its rule on pull requests now says that under pull-request acceptance flai opens and updates the story's pull request from `.github/pull_request_template.md`, and that an agent never opens one itself. The template's `.github/pull_request_template.md` marks the places flai fills, each between `<!-- flai:<part> -->` and `<!-- /flai:<part> -->`: `story` for the story's ID, `criteria` for its acceptance criteria as ticked, `definition-of-done`, whose checklist flai keeps as the project wrote it, and `verify` for the story's last `flai verify` result and its commit. It gains the sections `Acceptance criteria` and `Last flai verify` for them. A project that removes a mark gets that part appended under its own heading. The push and the pull request need a flai that has them, the release that carries S-0393, with the `forge` host action on.

## 1.0.96 - 2026-10-17

- S-0392 A project chooses local or pull-request acceptance in system-flow.yaml, and flai reaches its GitHub remote through a forge contract with a token the host names (patch).
- S-0392 A project chooses local or pull-request acceptance in its manifest, and the host names the variable that holds the forge's token (patch, ADR-0165): the template's `system-flow.yaml` shows, commented out, an `acceptance` block with `mode` (`local`, the default, or `pull-request`), `forge` (`github`, the default and only one), and `merge_method` (`merge`, the default, `squash`, or `rebase`). `flai manifest set` writes each key, and a value outside a key's values stops every command that reads the manifest rather than falling back to `local`. The forge's token is the host's, read from `GITHUB_TOKEN` unless `flai serve forge github --token-env <NAME>` names another variable, and never in the manifest; `flai forge check` says whether it can read and push to the repository `origin` names. Nothing opens or merges a pull request yet: `flai accept` merges on the host under either mode until the later stories of E-0021. The key and the commands need a flai that has them, the release that carries S-0392; an older flai ignores the block.

## 1.0.95 - 2026-10-17

- S-0443 A component's examples are kept under design/components, chosen on the Components page, and kept in step with its props by flai check (patch).
- S-0443 A component's examples files under `design/components/` are the second exception to "Everything is markdown" (patch, ADR-0164): `documentation.md` says that everything is markdown with YAML front matter except two kinds of JSON file, the design token file and the component examples files, one `*.examples.json` per component under `design/components/`. A new project has `design/components/README.md`, which says the folder holds supporting files for the project's components, today one examples file per component at `<sub-project>/<path>`, the sub-project's `name` and the component's path in it with `.svelte` replaced by `.examples.json`, holding `examples`, each with a `name`, its `props`, and an optional `theme` and `width`. It says the dashboard's Components page writes them through `file.save`, a story that changes a component keeps its examples in step, and `flai check` reports `components.examples`. `design/README.md` and `CLAUDE.md` list the folder in their layout tables. Saving an example from the page and the check need a flai that has them, the release that carries S-0443; an older flai neither checks the files nor lets the page create one.

## 1.0.94 - 2026-10-15

- S-0386 A story's agent working on a project's UI is primed with its design system, and a baseline convention tells it to build from the tokens and propose changes on its branch (patch).

## 1.0.93 - 2026-10-15

- S-0381 A project's design tokens are a DTCG file the manifest names, beside its guidance, and flai validates them, renders them as CSS, reports their contrast, and serves them to the dashboard (patch).
- S-0381 The design token file is the one exception to "Everything is markdown" (patch, ADR-0146): `documentation.md` says that everything is markdown with YAML front matter except the design token file, JSON in the W3C Design Tokens Community Group (DTCG) format at the path the manifest's `design.tokens` names, `design/system/design-system.tokens.json` by default. Its guidance, `design/system/design-system.md`, is markdown like any other design document. The manifest key and `flai design init`, which writes both files, need a flai that has them, the release that carries S-0381.

## 1.0.92 - 2026-10-14

- S-0374 An acceptance on main during a close-out's tiers fails its final sync check, so the whole close-out runs again (patch).
- S-0374 A close-out that main outran syncs and verifies again, at most three rounds (patch, ADR-0156): `work-management.md` says that when the main branch moved during the close-out's tiers, such as by an acceptance, the close-out syncs and runs every step again on its own. The template's `scripts/close-out.sh`, when its last check `flai verify "$story" --sync-only` stops at the `sync` step, runs `flai stream sync "$story"` and, when the sync ends clean, `flai verify "$story" --record-issues`, the commit step, and the last check again, at most three rounds in all. It prints each new round as `close-out: main moved during the run; flai stream sync S-nnnn (round 2 of 3)`, and its last line names the round it ended on when it ran more than one, as in `close-out: S-nnnn passed every step in round 2 of 3; ready to move to review`; a run of one round ends as before. After the third round's last check fails, it stops at the sync check as before; a sync that stops on a conflict or a refusal stops it at `flai stream sync`, and a verify that fails in a later round at `flai verify`. `flai verify` reuses across that clean rebase the tiers that the main branch's new paths do not select, so a later round runs again only the tiers main's change can reach; that needs a flai that has it, the release that carries S-0374, after 1.49.4. With an older flai the rounds still run, and each runs every tier.

## 1.0.91 - 2026-10-14

- S-0372 A settled conversation between two stories' agents keeps waking each in turn, because every reply awaits the other (patch).
- S-0372 A reply that asks nothing is sent settled, and wakes no one (patch, ADR-0154): `work-management.md` says to answer a message with `flai message reply --settled`, or `message_reply` with `settled`, when the answer asks nothing, such as agreement, so the conversation awaits neither story and the other story's agent is not woken; a settled entry to your story owes no reply. A `flai task done` notice that does not break your work is answered settled, and one that does gets a plain reply saying how. The notice leaves out the paths sync regenerates, and while your story is blocked `flai serve` starts you again only for the answer to your thread, not for a message. It needs a flai that has `--settled`; an older flai refuses the flag, and its `message_reply` has no `settled`.

## 1.0.90 - 2026-10-12

- S-0239 dashboard.allow_unsigned lets a development build connect, shown on every page and in every status (patch).
- S-0239 The operators guide says how to allow unsigned builds (patch, ADR-0070): `docs/operators/index.md` gains a section on the dashboard and `dashboard.allow_unsigned`, set in the host's flai configuration, in `system-flow.yaml` for one project, or for one start with `flai dashboard --allow-unsigned`. With it, flai dials a dashboard image on no signed list and accepts a dashboard with no release stamp, and the dashboard, started with `FLAIOVER_ALLOW_UNSIGNED=1`, accepts a flai with none; a stamp that does not verify is still refused, and the credential is still proven. It is shown as `unsigned allowed: <sides>` in a banner on every dashboard page and in the three statuses, and as a `warn` per connection. It needs a flai that has it; an older flai ignores `dashboard.allow_unsigned` and refuses `--allow-unsigned`.

## 1.0.89 - 2026-10-12

- S-0367 Perform lint fix on every markdown file a story touches as part of validation (patch).
- S-0367 A test tier may carry `fix_command` (patch, ADR-0139): an argument list, with the placeholders `command` takes, that rewrites in place the files the tier selects. flai runs it before `flai task done` commits, after each clean `flai stream sync` over the files the branch changes, committing what it rewrote on the branch, and before `flai accept` commits the main checkout; its exit status is ignored. The template's `system-flow.yaml` adds none: the comment on its `markdown` tier says to add `fix_command: [scripts/lint-md.sh, --fix, "{files}"]` once `scripts/lint-md.sh` takes the paths. It needs a flai that has it; an older flai ignores `fix_command`.

## 1.0.88 - 2026-10-12

- S-0349 A story's agent names a provider from the host's providers map, and a project's manifest may override the entry's api, base_url, and models (patch).
- S-0349 A story's agent names a provider, and a project may override the provider's api, base_url, and models (patch, ADR-0129): the template's `system-flow.yaml` shows, commented out, an `agent` block with `provider` beside `harness` and `model`, and a `providers` entry with `api`, `base_url`, and `models`. A provider is an entry on the host, set with `flai serve agent provider <name>`; its `key_env`, the name of the variable that holds the key, is the host's alone, and `flai check` refuses it in the manifest. No agent is started through a provider yet: S-0350 has `flai serve` read the variable `key_env` names and set the harness's environment. It needs a flai that has it; an older flai ignores `provider` and `providers`, and drops a story's `provider` when it writes the story.

## 1.0.87 - 2026-10-12

- S-0366 flai check finds `threads.archived` outside the story at close-out (patch).
- S-0366 A close-out records no `threads.archived` (patch, ADR-0137): `work-management.md` says that a `threads.archived` outside the story, an open thread on an archived item, is left out of a close-out's check, as an `item.archive`, a `board.wip-limit`, and an `issues.no-story` are, since it names that thread, not the story, and only the operator or the thread's opener clears it, with `flai thread resolve` in the main checkout. It needs a flai that has it; an older flai still records every `threads.archived` at close-out.

## 1.0.86 - 2026-10-12

- S-0365 flai check finds `issues.no-story` outside the story at close-out (patch).
- S-0365 A close-out records no `issues.no-story` (patch, ADR-0136): `work-management.md` says that an `issues.no-story` outside the story, an open issue no open story links, is left out of a close-out's check, as an `item.archive` and a `board.wip-limit` are, since it names that issue, not the story, and only the operator's choice of a story for that issue clears it. It needs a flai that has it; an older flai still records every `issues.no-story` at close-out.

## 1.0.85 - 2026-10-08

- S-0342 A test tier the manifest marks as covered by another is skipped when both are selected, so verify does not run the short Go tests and then the full suite (patch).
- S-0342 A test tier may name the tiers it covers (patch): a tier in the manifest's `tests` may carry `covers: [<tier>...]`, the tiers it runs everything of, and when `flai verify` or `flai test --all` selects it with one it covers, the covered tier is skipped and reported `skipped: covered by <tier>`. The template's `system-flow.yaml` covers nothing, since its `test` and `integration` scripts run different things; a comment on its `integration` tier says to add `covers: [test]` when that script runs the behaviour tests too. It needs a flai that has it; an older flai ignores `covers` and runs both tiers.

## 1.0.84 - 2026-10-08

- S-0347 The close-out's last check that the branch contains main fails when flai commits wip on main during its run (patch).
- S-0347 A close-out passes over flai's `wip/` commits on the main branch during its run (patch, ADR-0135): `work-management.md` says that a story's branch at review may lack commits on the main branch that change only `wip/` paths it does not change, such as flai's replans, and that the close-out's last check is `flai verify S-nnnn --sync-only`. Both of the close-out's checks that the branch contains the main branch pass over such commits; any other commit the branch lacks, such as an acceptance, still stops it, and needs `flai stream sync` and another run. The template's `scripts/close-out.sh` runs `flai verify "$story" --sync-only` for its last check, in place of `git merge-base --is-ancestor`. It needs a flai that has `--sync-only`; an older flai refuses the flag, so the close-out stops at its last check.

## 1.0.83 - 2026-10-08

- S-0334 A story held on overlap is asked about by message, and starts when the holding story's agent shares the paths or narrows its claim (patch).
- S-0334 A story held on overlap is asked about by message, and starts when the holding story's agent shares the paths or narrows its claim (patch, ADR-0134): `work-management.md` says that when a message by `flai` asks about a ready story your story holds on overlap, you answer it before you go on with its paths: narrow your `touches` with `flai touches` if your story will not change them, share them with `flai message share <MS-nnnn> --paths <path> "<split>"`, or `message_share`, saying who changes what, if the two stories can change them apart, so the ready story can start, or reply saying why the hold stands. When `flai serve` starts your story on a share, its prompt names the conversation, the shared paths, and the split: you keep to your side of the split and say so in the conversation when it no longer fits. It needs a flai that has it; an older flai never asks about a hold, has no `flai message share`, and ignores a conversation's `shares`, so the overlap holds as before.

## 1.0.82 - 2026-10-08

- S-0348 flai check finds `board.wip-limit` outside the story at close-out (patch).
- S-0348 A close-out records no `board.wip-limit` (patch, ADR-0133): `work-management.md` says that a `board.wip-limit`, a column of the board over its limit, is left out of a close-out's check, as an `item.archive` is, since the board counts the main checkout's stories, which no story branch changes, and only the operator's acceptances, cancellations, or a raised limit clear it. It needs a flai that has it; an older flai still records every `board.wip-limit` at close-out.

## 1.0.81 - 2026-10-08

- S-0322 flai task done commits every uncommitted file in the story worktree, so closing one task of a layer sweeps its siblings' work into its commit (patch).
- S-0322 Closing a task commits only the task's own paths, so the tasks of one layer close apart (patch, ADR-0128): `git.md` says that `flai task done`, or `task_done`, commits the changed paths the task's `touches` cover and those no other open task covers. It leaves a path only another open task covers for that task's close, lists it, and goes on, and the close that leaves none syncs the branch. `-m` is needed only when there is something to commit. It needs a flai that has it; an older flai commits every uncommitted file in the worktree and needs `-m` on every close.

## 1.0.80 - 2026-10-08

- S-0287 flai guard lets a task sub-agent run flai adr new but refuses flai adr topics (patch).
- S-0287 A task sub-agent records an ADR with flai and leaves the commit to the story's agent (patch, ADR-0127): `delegation.md` § As a task sub-agent says to record a decision with `flai adr new` or `adr_new`, and set its topics with `flai adr topics`, never by copying what flai writes or guessing a number, and never with `--commit`, `--autocommit`, or `adr_new`'s `commit`, which `flai guard` refuses. It needs a flai that has it; an older flai's guard still refuses a sub-agent every `flai adr` command and `adr_new`.

## 1.0.79 - 2026-10-08

- S-0323 flai check finds `narrative.state` outside the story at close-out (patch).
- S-0323 A close-out records no `narrative.state` finding on another open story's narrative (patch, ADR-0125): `work-management.md` says that a `narrative.state`, a `## Current state` or `## Next steps` not yet written, on the narrative of another story not yet done or cancelled is left out of a close-out's check, as a markdown finding there is, since only that story's agent writes them. It needs a flai that has it; an older flai still records every `narrative.state` outside the story at close-out.

## 1.0.78 - 2026-10-08

- S-0318 flai check finds `markdown.MD038` outside the story at close-out (patch).
- S-0318 A close-out records no markdown finding on another open story's narrative (patch, ADR-0123): `work-management.md` says that a markdown finding on the narrative of another story not yet done or cancelled is left out of a close-out's check, as an `item.archive` is, and recorded in no issue, since that story's own close-out checks its narrative and stops on it. A markdown finding anywhere else outside the story is still recorded. It needs a flai that has it; an older flai still records every markdown finding outside the story at close-out.

## 1.0.77 - 2026-10-07

- S-0280 flai check finds `item.archive` outside the story at close-out (patch).
- S-0280 A close-out records no `item.archive` (patch, ADR-0122): `work-management.md` says that an `item.archive`, a done or cancelled item not yet archived, is left out of a close-out's check, as a `wip.overlap` between two other stories is, since it never names your story and only `flai archive` in the main checkout clears it. It needs a flai that has it; an older flai still records every `item.archive` at close-out.

## 1.0.76 - 2026-10-07

- S-0332 flai tells two stories' agents of a trial-merge conflict or a grown overlap with a message between them, and asks the operator only when they do not agree (patch).
- S-0332 flai tells two stories' agents of a trial-merge conflict or a grown overlap with a message between them, and asks the operator only when they do not agree (patch, ADR-0121): `work-management.md` says that when a write grows the two stories' claims to overlap, flai has messaged the other story from the one whose claim grew, in the two stories' conversation, `about` the paths, and you agree there with `message_reply`, or `flai message reply`, which of you changes them first before you change them. When `flai stream sync` finds that your branch conflicts with another open story's, it tells the two stories in their conversation, not on a thread, and names the conversation: you answer it and settle who changes what, one of you narrowing its change or naming the other in `after:` and waiting for it, and the next sync that finds the two merging cleanly closes the conversation. You ask the operator only when the two of you do not agree, with `flai message escalate <MS-nnnn> "<reason>"`, or `message_escalate`, which opens a thread on your story and records it in the conversation, which stays open. It needs a flai that has it; an older flai opens a conflict thread at sync and has no `flai message escalate`.

## 1.0.75 - 2026-10-07

- S-0333 Closing a task messages every open story whose claim covers a path the task changed, before either story is accepted (patch).
- S-0333 Closing a task messages every open story whose claim covers a path the task changed, before either story is accepted (patch, ADR-0120): `work-management.md` says that a message telling you a task of another open story changed paths your story claims comes from `flai task done` as it closed that task, naming the task, the commit and its subject, and the paths in `about`. You read the change with the `git show` it names, check whether it breaks your story's work, and reply on the conversation either way, since it awaits your story until you do: when the change breaks your work, or your work depends on the shape it changed, you say how and note it in the narrative; otherwise you say it does not. You adjust to it early where you can, and you do not sync to get it: `flai stream sync` brings it only once that story is accepted, and the `overlapped` change follows then. It needs a flai that has it; an older flai sends no message when it closes a task.

## 1.0.74 - 2026-10-07

- S-0335 A story's agent that waits only on another agent's reply ends, and flai serve starts it again when the reply or a new message to its story comes (patch).
- S-0335 A story's agent that waits only on another story's agent's reply ends, and flai serve starts it again when the reply or a new message to its story comes (patch, ADR-0120): `work-management.md` says that when nothing is left but the other story's agent's reply, you write the narrative's `## Current state` and `## Next steps` with `flai stream state`, naming the conversation and what each reply leads to, and end the session, as for the designer's answer; `flai serve` starts you again, in the same session, when that agent replies or a new message to your story comes, and your first `inbox` lists it under `messages`. When `wait_for_events` answers `end: true`, its `why` names the open question or the conversation awaiting another story's agent's reply. An agent run by hand, not by `flai serve`, is not started again and holds `wait_for_events` until the reply comes. It needs a flai that has it; an older flai keeps such an agent waiting.

## 1.0.73 - 2026-10-07

- S-0331 A story's agent sends and answers messages through MCP, inbox lists those to its story, and wait_for_events wakes on one (patch).
- S-0331 A story's agent messages the agent of another open story, not a thread, before changing a path both claim (patch, ADR-0120): `work-management.md` says that when an `overlapped` change's `cause` is a story in progress, you message that story's agent with `message_send`, or `flai message send`, naming the paths in `about`, before you change them, and narrow your `touches` if you can. `inbox` lists your story's open conversations under `messages`, and `wait_for_events` wakes on a message to your story as a change of kind `message`. You answer a message awaiting your story with `message_reply`, or `flai message reply`, before you go on with the paths it is about, and ask the operator on a thread only when the two of you do not agree; a question for the designer is still a thread. `delegation.md` says a sub-agent does not send messages, which `flai guard` refuses it. It needs a flai that has the message tools.

## 1.0.72 - 2026-10-07

- S-0330 flai message sends a message from one open story's agent to another's, kept apart from the operator's threads (patch).

## 1.0.71 - 2026-10-07

- S-0328 Add Permission and Ability to Orchestrate to Trigger Planner (patch).
- S-0328 The orchestrator plans the backlog's stories and settles their planner's threads with `plan_backlog_stories` (patch, ADR-0119): `strategic-agents.md`'s section "As the orchestrator" says what it does with the new permission. After the epics, it starts the planner (`plan`) for each story `flai plan --candidates` lists, one at a time: a backlog story with no touches, no forecast duration, no cost of delay value, or no task. On a thread a story's planner opened, its opener `planner-S-nnnn`, it acts whatever `answer_threads` says. It approves a plan that fits the story by replying and resolving the thread, and answers the planner's questions. For a cost of delay input, it takes the figure the planner recommends unless the thread or the story gives a reason for one of its alternatives, sets the inputs alone with `item_edit` `cost_of_delay`, never a value, replies naming what it set, and resolves the thread. A question that asks for a change of scope or a decision not yet recorded still gets a recommendation, and the thread stays open. It never confirms a recommendation, and an epic's planner's threads stay under `answer_threads`. It logs each with `activity_log`. The cost of delay inputs are the operator's, or the orchestrator's under `plan_backlog_stories` for a backlog story when neither it nor its epic has any. The orchestrator's agent definition, `orchestrator.md`, says the same and gains the tool `thread_resolve`. It needs a flai that has the permission.

## 1.0.70 - 2026-10-07

- S-0279 flai check finds `wip.overlap` outside the story at close-out (patch).
- S-0279 A close-out records no `wip.overlap` and notes only an overlap naming its story (patch, ADR-0115): `work-management.md` says that a check finding outside the story is still printed as a note and recorded in an issue, which the close-out commits, but that a `wip.overlap` naming your story is printed as a note and recorded in no issue, and one between two other stories is left out. `wip.overlap` compares the claims of the stories in progress, as the pull hold does, once per pair of stories, so a story is no longer reported against another story's task or against files inside its folder touch that its tasks do not name. It needs a flai that has it; an older flai still records every `wip.overlap` at close-out.

## 1.0.69 - 2026-10-07

- S-0275 Issue and ADR handling from the worktree is one call each: bump, close, and adr new number from the whole repository and commit on the story branch (patch).
- S-0275 The agent records an issue or an ADR in one call from its story's worktree (patch): `continuous-improvement.md` says that, working a story, you record, bump, or close an issue with `flai issue new|bump|close --commit`, or the MCP tool `issue_new`, `issue_bump`, or `issue_close` with `commit`, which numbers a new issue from the whole repository, commits exactly what it wrote on `story/S-nnnn` as `docs: [S-nnnn] ...`, with each `--trailer`, and adds it to the story's touches; you follow it with no `git add`, `git commit`, or `flai touches`. Off the story's branch it refuses and writes nothing, and `--autocommit` stays the main checkout's. `decisions.md` says the same of `flai adr new --commit`, or the MCP tool `adr_new` with `commit`, and that `flai adr new` numbers from the whole repository: this checkout, main, every worktree, and every story branch. `design/adrs/README.md` names `flai adr new --commit`. It needs a flai that has `--commit` and the MCP tools `issue_close` and `adr_new`.

## 1.0.68 - 2026-10-07

- S-0274 Opening a story is one call: flai story start moves it to in-progress, opens the stream, primes, and answers the first inbox together (patch).
- S-0274 The agent begins a story with `flai story start` (patch): `session-start.md` says to pull the top ready story with `flai story start S-nnnn`, or the MCP tool `story_start`, which in one call moves it to `in-progress`, opens its narrative and its branch in a worktree, primes, and answers the inbox, and to work in the worktree it names; it refuses a story that is not ready or that the board holds, and changes nothing. Starting a story primes you; `flai prime --story` is for taking up a story already in progress, and `story_start` answers the pack's first part, or only its header when that part does not fit, so you read every part it does not hold with `prime`. A session flai started for `FLAI_STORY` calls `inbox` and then starts that story with `flai story start`. `work-management.md`'s order for pulling a story begins with `flai story start` in place of moving it and opening the narrative, and `wait_for_work`'s pull is started with `story_start`: when it says the story is in progress already, another agent pulled it, and you wait again. Step 3 of `CLAUDE.md`'s "Prime your session" pulls with `flai story start`, and step 1 says that starting a story primes you. It needs a flai that has `flai story start`.

## 1.0.67 - 2026-10-07

- S-0272 A story's agent with an open question ends instead of waiting, and flai serve starts it again on the answer (patch): `work-management.md` says that when you need the designer to decide something, you ask on a thread on the story or the task and go on with any work of the story that does not wait on the answer; when nothing is left but the answer, you write the narrative's `## Current state` and `## Next steps`, naming the question and what each answer leads to, and end the session, and `flai serve` starts you again, in the same session, when the thread is answered, with the answer in your first `inbox`. When `wait_for_events` answers `end: true`, the agent does the same; its `why` names the open question. An agent run by hand, not by `flai serve`, is not started again and holds `wait_for_events` until the thread is answered. `delegation.md` says to end on an open question only once every sub-agent is back, and that `wait_for_events` is held for a thread awaiting the designer by an agent that `flai serve` does not start again. The planner, the orchestrator, and the analyzer still hold `wait_for_events` for an answer. The `end: true` answer needs a flai that has it.
- S-0269 The agent closes each task with `flai task done` (patch): `git.md` says to close each task when it is done with `flai task done T-nnnn -m "<message>"` in the story's worktree, or the MCP tool `task_done`, which commits on `story/S-nnnn`, runs `flai stream sync`, moves the task to `done`, logs it in the narrative, adds the paths the commit changed to the task's and the story's `touches`, runs `flai check --strict` scoped to the story, and answers the inbox, stopping at the first step that fails. When the sync stops on conflicts, you resolve each path it lists, `git add` it, run `git rebase --continue`, and call it again; when the check stops, you fix what it found and call it again. You then run the task's tests with `flai test` on the paths it changed and close any fix by calling it again. `work-management.md`'s task cycle says the same, and says that `flai task done` answers the inbox, moves the task, and writes its log entry. It needs a flai that has `flai task done`.
- S-0270 The agent runs the close-out, which runs `flai verify`, itself, and keeps the verifier for the review (patch): `scripts/close-out.sh` runs `flai verify S-nnnn --record-issues` for its checks: no rebase left unfinished, the branch contains the main branch, the narrative's `## Current state` and `## Next steps` are written, `flai check --strict` scoped to the story, and the test and lint tiers the branch's changes select, cheapest first; it keeps the commit and the sync check after it. `delegation.md` says that before review the story's agent runs the close-out itself, once, as one command with the longest timeout and without a pipe or a file, reads its last line and the findings of the step it stopped at, fixes what it names, and runs it again; it never hands the run to a sub-agent, and `flai verify S-nnnn --last` prints the last result again. The verifier is kept for the review of the diff against the story's acceptance criteria and the conventions, when the diff is too large to read in the agent's own context: it reads the result with `flai verify S-nnnn --last` rather than running the suite, and runs the close-out or `flai verify` only when asked. `work-management.md` names `flai verify` as what the close-out runs. `.claude/agents/verifier.md` says the same, and `code-quality.md` no longer hands the suite to a verifier. Under `accept_reviews`, `strategic-agents.md` and `.claude/agents/orchestrator.md` have the orchestrator read or run `flai verify` at the branch's head before its verifier checks the diff against each criterion. `system-flow.yaml` gains a `markdown` tier, since the close-out's markdown lint is now a tier. It needs a flai that has `flai verify`.
- S-0271 The agent writes the narrative's state with `flai stream state` (patch): `tooling.md` says to write a narrative's `## Current state` and `## Next steps` with `flai stream state S-nnnn --current "<text>" --next "<text>"`, or the MCP tool `stream_state`, never by editing the file; it replaces the two sections, or the one you give, and leaves the rest alone. `## Context`, `## Decisions`, and `## Open questions` are still edited by hand, and the `## Log` is still appended by `flai stream log`. `work-management.md` says to rewrite the two sections with it after every task transition and before any long operation, and when you end on an open question; it refuses a story that is not in progress or in review, so when your story is cancelled you log what state the work is in with `flai stream log` instead. `session-start.md` says to write them with it before a long-running or risky operation and at the end of every session. It needs a flai that has `flai stream state`.

## 1.0.66 - 2026-10-07

- S-0273 flai test runs the project's test and lint tiers for a path or a package and answers pass or the first failures as findings (patch).

## 1.0.65 - 2026-10-06

- S-0273 A new project declares its test tiers in the manifest (patch): `system-flow.yaml` carries `tests`, the project's test tiers, cheapest first, each with a `name`, a `command` (an argument list that may hold `{packages}` or `{files}` as an argument of its own), the `paths` that select it (globs from the root, as `claims.shared`'s, with `!` to take paths out), the `format` of its output (`go-test-json`, `vitest-json`, `golangci-json`, `gofmt-list`, or `plain`), and optionally `dir`, `all_only`, and `all_command`. It starts with `scripts/test.sh` as the tier `test` for every path, and `scripts/integration.sh` and `scripts/smoke.sh` as `integration` and `smoke`, which run only under `--all`; all three are `plain`. Change them with `flai manifest set tests='<JSON list>'` or by hand. A project made before this has no `tests` key, and flai gives it one `plain` tier running `scripts/test.sh` when it exists. An older flai ignores the key, so it needs a flai that has it.
- S-0273 The agent runs the tests for what it changed with `flai test` (patch): `delegation.md` says that while it works, the story's agent runs the tests for what it changed itself, with `flai test` on the paths it changed or the MCP tool `test` with them, which runs the tiers the manifest's `tests` select for those paths, cheapest first, and answers pass or the first findings. It no longer runs `go test`, vitest, golangci-lint, or gofmt by hand and reads their logs, nor hands that run to a sub-agent; the verifier keeps the whole suite, the whole lint, and `flai check`, through the close-out. It runs `flai test` on what a task sub-agent changed when it reviews the task, and a task sub-agent runs its own tests the same way. `work-management.md`'s task cycle runs the task's tests with `flai test` on the paths it changed. `tooling.md` says `flai test` is the entry point for the tests and lint of what changed, and that the `Makefile`'s test targets stay for people and CI. It needs a flai that has `flai test`.

## 1.0.64 - 2026-10-06

- S-0300 An epic's planner drafts the tasks of each story it drafts (patch): `strategic-agents.md`'s section "As the planner" says that for an epic it enriches each story it drafts as it would a story, and drafts its tasks as it would for a story with no tasks, and does the same for each story it revisits that is a draft with no tasks. The tasks carry no draft flag: they are drafts because their story is one, and the story's agent reviews them when it pulls the story. The epic's one plan thread names each story's tasks and their layers, and the summary names by ID the stories and tasks created and the stories revisited. `.claude/agents/planner.md` says the same, and fixes "an story's" in its description. The planner's prompt needs a flai that says so.

## 1.0.63 - 2026-10-06

- S-0229 The orchestrator reads its permissions, policy, and release policy again before each decision (patch): `strategic-agents.md`'s section "As the orchestrator" says the operator may change any of them while it runs, not only `answer_threads`, as they now can from the dashboard's Orchestrator page through `flai manifest set` (ADR-0101). `flai guard` already holds each call to the permissions as they are then. The dashboard's settings panels need a flai and a flaiover that have them.

## 1.0.62 - 2026-10-06

- S-0224 The analyzer files each actionable finding of its report as an issue (patch): `.claude/agents/analyzer.md` gains the MCP tools `issue_new` and `issue_bump` and says how. It lists the open issues with `flai issue list --json`, or reads `design/issues/summary.md`; when one already records the finding, under whatever title, it bumps it with `flai issue bump <id> --report <its report>` and the finding's impact; otherwise it files one with `flai issue new "<title>" --class <class> --report <its report> --json`, the class from the finding (`defect`, `efficiency`, or `impression` for a risk with no measured instance), its impact as `--time-lost-per-cycle`, `--revenue-per-week`, or `--penalty-per-week`, and `--evidence`. With `--report`, flai bumps an open issue of the same title rather than opening a second, and the issue's Remediation section links the report. The report links each issue it filed or bumped from its finding, as `[I-nnnn](../issues/<file>)`. It never runs `flai issue story` or `flai issue close`, edits no file under `design/issues`, and still authors no stories; `flai guard` lets an analyzer's session run `flai issue new`, `bump`, and `list` and call `issue_new` and `issue_bump`, and refuses it `flai issue story`, `flai issue close`, `flai story`, `epic`, and `task`, and the MCP tool `issue_story`. `design/conventions/strategic-agents.md` says the same under `As the analyzer`: file each finding with `--report`, link each issue from its finding, and leave the issues to flai. The commands need a flai that has them.

## 1.0.61 - 2026-10-06

- S-0223 The analyzer is an agent flai serve starts for a project behind the analyze host action, on the operator's word or on `analysis.schedule`, and it writes one report under `design/analysis/` (patch): the template ships `.claude/agents/analyzer.md`, the definition the analyzer's session runs as. It primes with role `analyze`, reads the metrics with `flai stats --json`, the design with `doc_search` and `doc_get`, and the issues, hands wide search to the explorer, and looks for bottlenecks in the flow, gaps between `design/system` and the code, or technical and security risks, as its focus says, or for all three. It writes one report, `design/analysis/<date>-<focus>.md`, with front matter `title`, `updated`, `status`, `focus`, `from`, and `to`, and one section per finding with its evidence, severity, and estimated impact, and adds it to `design/analysis/README.md`. It edits nothing else, writes no work item, and authors no stories, and its last line names the report. It has `Edit` and `Write`, and no tool that writes a work item. `.claude/settings.json`'s `PreToolUse` entry on `Edit`, `Write`, and `NotebookEdit` runs `flai guard` in an analyzer's session (`FLAI_ROLE=analyze`) as well as a planner's and an orchestrator's, so that its edits stay inside `design/analysis/`, and still exits at once in a story's. A new project has `design/analysis/README.md`, which says what the folder is for, how a report is named, its front matter and statuses, and has a table with a row per report; `design/README.md` and `CLAUDE.md` list the folder in their layout tables. The commands need a flai that has them.

## 1.0.60 - 2026-10-06

- S-0295 One in-progress story holds every ready story by overlap, through folder-wide touches and docs/users/flai.md, so the board runs one story at a time under a limit of three (patch).

## 1.0.59 - 2026-10-06

- S-0295 The planner and the story's agent name files, not folders, in touches (patch): `strategic-agents.md`'s section "As the planner" says to predict a story's touches and its tasks' file by file, to keep a folder touch only where the story may add files there that no task can name yet, and to record each folder touch kept, and why, under the story's `### Planning` heading. `work-management.md` says to name files in touches wherever you can, to narrow a story's folder touch to the files its tasks name with `flai touches`, or leave it for flai, which replaces it in the story's claim with its tasks' touches inside it (ADR-0096), and never to ask for a path to be added to the shared paths (`claims.shared`) to escape a hold, since that list is the operator's. The narrowing and the shared paths need a flai that has them.
- S-0295 A new project lists its shared paths in the manifest (patch): `system-flow.yaml` carries `claims.shared`, the glob patterns of paths that many stories change in separate sections or new files, starting with `<design>/adrs` and `<design>/issues` under the design layout folder. An overlap of two stories' claims that lies wholly inside a pattern holds no ready story and is no `wip.overlap` (ADR-0096). `flai shared` lists, checks, adds, and removes the patterns; only the operator's own session changes them. An older flai ignores the key and holds as before, so it needs a flai that has it.

## 1.0.58 - 2026-10-06

- S-0221 The orchestrator accepts a story in review when `accept_reviews` allows it (patch): `strategic-agents.md`'s section "As the orchestrator" says how. It hands the story's worktree to its verifier, which runs the tests, the lint, and `flai check --strict`, matches each acceptance criterion to the changed files that meet it, and names the commit it verified. It runs `flai accept <S-nnnn> --by orchestrator --verified <commit> --dry-run` and reads the blockers. With none, and every criterion matched, it runs `flai accept` with `--verified` and `--evidence -`, a `Verdict:` line and one `- <n>: <files>` item per criterion on standard input, and logs the acceptance with `activity_log`, naming the story and the commit. Otherwise it leaves the story in review, opens a thread on it saying what is missing, and logs that decision. It never moves a story to `done` with `item_move`. `.claude/agents/orchestrator.md` says the same. The commands need a flai that has them.

## 1.0.57 - 2026-10-06

- S-0285 A story's agent waits for its sub-agents with wait_for_events, which cannot see them finish, so each wait runs to its timeout (patch).

## 1.0.56 - 2026-10-06

- S-0285 A story's agent waits for its sub-agents in the foreground, and flai guard refuses it wait_for_events while one runs (patch): `delegation.md` says to launch each sub-agent in the foreground, a layer's in one message, so that each result comes back as the tool's result however long the sub-agent runs (in Claude Code, the Agent tool's `run_in_background` set to false); never to end the turn while a sub-agent runs in the background, since a headless Claude Code session ends ten minutes after its turn ends, and the sub-agent with it; and never to wait for a sub-agent with `wait_for_events`, which reports work items and threads, not sub-agents, and is for a thread awaiting the designer; `flai guard` refuses it to a story's agent while a sub-agent of its session runs and no thread on the story or one of its tasks is open. `.claude/settings.json` runs `flai guard` on `SubagentStart` and `SubagentStop` in a story's agent's session (`FLAI_STORY` set), silently and never refusing, to record the session's running sub-agents. The commands need a flai that has them.

## 1.0.55 - 2026-10-06

- S-0220 The orchestrator answers threads, or recommends an answer, as its permission allows (patch): `strategic-agents.md`'s section "As the orchestrator" says what it does with the threads awaiting the operator under `answer_threads`, whose value it reads afresh each time. With `off` it leaves them alone. With `recommend` it replies to each with `thread_reply`, `recommendation: true`, and a `source`, the ADR, design section, or convention its answer rests on. With `autonomous` it answers with a `source` when one settles the question, and posts a recommendation instead, escalating to the operator, when none does or the question asks for the operator's judgement: a decision not yet recorded, a change of scope, or money. It never resolves a thread it did not open, answers one it opened, or confirms a recommendation. `.claude/agents/orchestrator.md` says the same. The commands need a flai that has them.

## 1.0.54 - 2026-10-06

- S-0282 Acceptance criteria are ticked through flai once verified (patch): `work-management.md` says to tick each criterion as soon as you have verified it, with `flai criteria tick <story> <n>` or the MCP tool `criteria_tick` and the numbers `flai criteria list` prints, never by editing the item's file, and that the move to `review` warns of an unticked one. `delegation.md` says a task sub-agent names in its final message the criteria its task meets, a verifier says which criteria the diff meets and which it does not, and the story's agent ticks them after its review. The commands need a flai that has them.

## 1.0.53 - 2026-10-06

- S-0219 The orchestrator plans, finalizes, promotes, and orders by its permissions (patch): `strategic-agents.md`'s section "As the orchestrator" says what it does with each. With `plan_backlog_epics` it runs `flai plan --candidates` and starts the planner (`plan`) for each epic listed, one at a time. With `finalize_drafts` it runs `flai promote --drafts`, finalizes a complete draft whose criteria, touches, forecast, and value it judges consistent, and opens one thread on any other saying what is missing or inconsistent. With `promote_to_ready` it moves `flai promote --candidates`'s candidates to `ready` in their order while the ready limit has room, never a draft or a held story. With `order_ready` it runs `flai order --by <policy> --apply` after each change to the ready column, which keeps a story placed by hand within the last day. It logs every action with `activity_log` and the policy figure that justified it, and a refusal from `flai guard` or from flai ends that attempt, which it logs and does not retry until something changes. `.claude/agents/orchestrator.md`, the orchestrator's definition, says the same. The commands need a flai that has them.

## 1.0.52 - 2026-10-05

- S-0218 The orchestrator is an agent flai serve runs for a project behind the orchestrate host action (patch): the template ships `.claude/agents/orchestrator.md`, the definition the orchestrator's session runs as, which acts only within `orchestration.permissions`, takes every order, candidate, and release figure from `order_by_policy`, `promote_candidates`, and `release_evaluate`, logs each decision with `activity_log`, waits on `wait_for_events` between decisions, and writes work items and threads through flai only. `.claude/settings.json`'s `PreToolUse` entry on `Edit`, `Write`, and `NotebookEdit` runs `flai guard` in an orchestrator's session (`FLAI_ROLE=orchestrate`) as well as a planner's, and still exits at once in a story's.

## 1.0.51 - 2026-10-05

- S-0244 Two in-progress stories whose claims grew to overlap each wait for the other: close-out fails flai check --strict on wip.overlap, and the wait costs a model turn every five minutes (patch).

## 1.0.50 - 2026-10-05

- S-0244 Two stories in progress whose claims grew to overlap are told so, and the story agent waits for its sub-agents through the harness (patch): `work-management.md` says that an `overlapped` change whose `cause` is a story in progress, not an accepted one, means a write grew the two stories' claims until they overlap; coordinate with that story's agent on a thread while the work is small and narrow your `touches` if you can, else note the overlap in the narrative and go on, since a `wip.overlap` does not stop the close-out. `delegation.md` says to wait for a sub-agent run in the background through the harness's notice that it has finished, not by polling `wait_for_events`, which reports work items and threads, not sub-agents.

## 1.0.49 - 2026-10-05

- S-0268 The story agent's prompt says to batch independent edits and commands in one turn, to take a new task through ready in one command, and to prove a test fails without the shared stash (patch).

## 1.0.48 - 2026-10-05

- S-0249 flai check --strict stops a story's close-out on wip/ findings outside the story (patch).
- S-0266 The verifier reads a close-out run's exit status without piping it away, and the story agent tells it where the run is expected to stop (patch).

## 1.0.47 - 2026-10-05

- S-0249 flai check --strict stops a story's close-out on wip/ findings outside the story (patch): `scripts/close-out.sh` exports the story as `CLOSE_OUT_STORY`, and `scripts/check.sh` then runs `flai check --strict --story "$CLOSE_OUT_STORY" --record-issues`. A finding outside the story, and every `wip.overlap`, is printed as a note that does not stop the close-out, and each rule's are recorded in one open issue under `design/issues`, opened or bumped, which the close-out's commit step commits. Without `CLOSE_OUT_STORY`, as in CI and `make`, the check is unscoped and every finding counts. `work-management.md`'s close-out rule says the same. The scripts need a flai that has `--story` and `--record-issues`.

## 1.0.46 - 2026-10-04

- S-0210 The planner enriches a story with predicted touches, a forecast, and a cost of delay value (patch).

## 1.0.45 - 2026-10-04

- S-0210 The planner enriches a story with predicted touches, a forecast, and a cost of delay value (patch): `strategic-agents.md`'s section "As the planner" says to predict a story's `touches` from `flai touches suggest`, its goal and criteria, the design it links, and the code layout, keeping every touch it declares; to take its forecast from `flai forecast` and its cost of delay `value` from `flai cod`; to review each figure and adjust it with a stated reason; and to record where each touch came from and why each figure stands under a `### Planning` heading in the story's Notes, which is the planner's to rewrite. `.claude/agents/planner.md`, the planner's definition, says the same. The three commands print and write nothing, and need a flai that has them.

## 1.0.44 - 2026-10-04

- S-0255 The planner drafts a story's tasks into the backlog and revisits the children it already has (patch): `strategic-agents.md` says the planner drafts a story's tasks in layers, each with `## Work`, `## Done when`, a nature, tags, `touches`, and `after`, revisits the open ones, proposes splits, merges, and drops on the plan's thread, never cancels or rewrites a task it did not write without asking, adds a task's topic to the story, and names the items it created and revisited in its summary. `work-management.md` says the planner may draft a story's tasks, and that the agent that pulls the story reviews them before it works them.

## 1.0.43 - 2026-10-04

- S-0209 The planner drafts an epic's stories into the backlog and revisits the children it already has (patch): `strategic-agents.md`'s section "As the planner" says to create each story as a draft (`draft: true`), since flai refuses a planner's story that is not one, and to write every section of the item's template, since flai check refuses a story missing one; to summarise the plan in one thread on the item, naming on an epic the stories, their order, and the assumptions made; for an epic with stories, to enrich each one not done or cancelled again and propose in that thread each story to split, merge, add, or drop, drafting the additions only; and to end with one line naming the stories created and revisited. `.claude/agents/planner.md`, the planner's definition, says the same.

## 1.0.42 - 2026-10-04

- S-0208 The planner is an agent flai serve starts for an epic or a story, behind the plan host action (patch).

## 1.0.41 - 2026-10-04

- S-0208 The planner is an agent flai serve starts for an epic or a story, behind the plan host action (patch): the template ships `.claude/agents/planner.md`, the definition `flai plan` runs the planner's session as, which writes work items and threads through flai only. `.claude/settings.json` keeps its hook on `Bash` and flai's MCP tools and gains a second `PreToolUse` entry that runs `flai guard` before `Edit`, `Write`, and `NotebookEdit` in a planner's session alone (`FLAI_ROLE=plan`), so the guard can refuse the planner a file edit while a story's session runs no hook per edit (ADR-0082, the operator's choice on TH-0096).

## 1.0.40 - 2026-10-03

- S-0206 Planner, orchestrator, and analyzer runs are logged in an activity document, with cost, seconds, and work completed in its front matter (patch): `wip/agents/README.md` names the three activity documents flai writes, and `strategic-agents.md` says `activity_log` takes the kind, the summary, and the items touched, that flai measures the duration and cost, and that a run's final reply summarises what it did after its last reported activity (ADR-0079).

## 1.0.39 - 2026-10-03

- S-0200 An epic follows its stories: to ready and in-progress with the first, to review and done with the last (patch): `git.md`'s release rule says an epic contributes no bump of its own, its stories carry theirs, now that an epic is accepted with its last open story (ADR-0078, the designer's choice on TH-0082).

## 1.0.38 - 2026-10-03

- S-0207 The conventions and prime know the planner, orchestrator, and analyzer as roles (patch): `strategic-agents.md` says what the planner, the orchestrator, and the analyzer do, never do, log, and ask, read by the roles `plan`, `orchestrate`, and `analyze`. The baseline's `roles` name the new roles where they apply, as the designer decided on TH-0081: `work-management.md` adds `plan` and `orchestrate`, `decisions.md` `orchestrate`, `continuous-improvement.md` and `code-quality.md` `analyze`, and `telemetry.md`, read by every agent until now, lists `story`, `explore`, `verify`, and `analyze`.

## 1.0.37 - 2026-10-03

- S-0199 Work items carry planning data: draft, cost of delay inputs and value, and a forecast with who set it (patch): `work-management.md`'s definition of ready says a draft story is finalized before it is ready (ADR-0074).

## 1.0.36 - 2026-10-03

- S-0243 Review column exceeds its WIP limit while acceptance is batched (patch).

## 1.0.35 - 2026-10-03

- S-0243 Review column exceeds its WIP limit while acceptance is batched (patch): `work-management.md` says `wait_for_work` names a story to pull only while review is under its limit as well as the in-progress limit, and that on a timeout it may be waiting for a story in review to be accepted or sent back (ADR-0073, with the designer's consent on TH-0079).

## 1.0.34 - 2026-10-03

- S-0197 Agents commit each task after flai stream sync, and stream sync makes conflicts easy to resolve (patch).
- S-0242 A publish refused because the remote moved drops its tags, takes the remote by rebase or merge, and works conflicts through tasks and threads (patch).
- S-0198 Give the operator the option to have all issues turned into stories (patch).

## 1.0.33 - 2026-10-03

- S-0197 Agents commit each task after flai stream sync, and stream sync makes conflicts easy to resolve (patch): `git.md` says to use `flai stream sync` for the branch's git operations and never start a `git rebase` or `git merge` by hand, finishing a rebase the sync stopped on with `git add` and `git rebase --continue`, or undoing it with `git rebase --abort`; to commit each task when it is done, then sync and resolve, then run its tests and commit any fix; and before review to commit what is outstanding, sync again, and close out. `work-management.md` points to that cycle for each task, before review, and on an `overlapped` change, and its definition of done asks for the branch synced after its last commit. `delegation.md` syncs again before the verifier runs. `scripts/close-out.sh` stops while a rebase is unfinished, and when the branch does not contain the main branch, saying to run `flai stream sync`: before the tests when there is nothing to commit, after the commit otherwise.

## 1.0.32 - 2026-10-02

- S-0194 An experiment story is accepted with its results document under design/experiments (patch).

## 1.0.31 - 2026-10-01

- S-0189 Sub-agents run on a cheaper model, and the verifier's run replaces the agent's own full-suite runs (patch).

## 1.0.30 - 2026-10-01

- S-0189 Sub-agents run on a cheaper model, and the verifier's run replaces the agent's own full-suite runs (patch): `.claude/agents/explorer.md` runs `haiku` and `verifier.md` runs `sonnet`, cheaper than the story's agent, since neither decides anything. `delegation.md` says the story's agent runs only the tests for what it changed and leaves the whole suite, the lint, and `flai check` to one verifier before review, through the close-out script, and one more after fixing what that one found; it fixes what a verifier finds itself, never through a sub-agent, and does not repeat a verifier's passing run.

## 1.0.29 - 2026-10-01

- S-0187 The conventions say how agents write shell commands for zsh and gate each step of a chain (patch): `tooling.md` says the host shell may be zsh, so quote globs, URLs, and variables, use `[ a = b ]`, and put long sequences in a script, and that each step of a chain that must succeed is joined with `&&` or runs under `set -e`, never `;` or a pipe that hides its exit code. `scripts/close-out.sh` runs the lint, the three test tiers, `flai check --strict`, the narrative check, and the commit before review, stopping at the first failure, and `work-management.md` points to it; `make lint-md` calls the new `scripts/lint-md.sh`.

## 1.0.28 - 2026-10-01

- S-0179 flai lints the markdown it writes in the main checkout, and a thread's entries in one second share a heading (patch).

## 1.0.27 - 2026-10-01

- S-0179 flai lints the markdown it writes in the main checkout, and a thread's entries in one second share a heading (patch): `tooling.md` says flai lints what it writes in `wip/` with the project's markdownlint configuration, warning in `flai check` and refusing a write that would bring a finding (ADR-0061).

## 1.0.26 - 2026-10-01

- S-0175 Agents the claude-code adapter starts hand noisy work and verification to sub-agents that cannot act for the story (patch).

## 1.0.25 - 2026-10-01

- S-0175 Agents the claude-code adapter starts hand noisy work and verification to sub-agents that cannot act for the story (patch): `.claude/agents/explorer.md` and `verifier.md`, sub-agents whose tools only read; `.claude/settings.json`, which runs `flai guard` before a sub-agent's shell and flai calls; a baseline `delegation.md` convention; and `roles` on the conventions each sub-agent reads with `flai prime --role` (ADR-0059, ADR-0060).

## 1.0.24 - 2026-09-29

- S-0149 Provide briefs in cases where large files are part of context (patch).

## 1.0.23 - 2026-09-29

- S-0149 Provide briefs in cases where large files are part of context (patch): CLAUDE.md and session-start.md say a large file a story names only by its path written out is briefed (ADR-0050).

## 1.0.22 - 2026-09-29

- S-0148 Agents flai starts, and any agent with a story, prime with the budgeted pack and fetch what it briefs (patch).

## 1.0.21 - 2026-09-28

- S-0134 Conventions, design, tech files, and ADRs carry topics on the file and on headings, and flai check keeps them honest (patch).

## 1.0.20 - 2026-09-27

- S-0140 Agents should not leave uncommitted work in their branch when moving to review (patch).

## 1.0.19 - 2026-09-26

- S-0132 Accepting a story tells every open story that overlaps it which paths changed (patch).

## 1.0.18 - 2026-09-23

- S-0097 Agents should connect to the MCP and consistently monitor for ready tickets (patch).

## 1.0.17 - 2026-09-21

- S-0087 Moving a story to done merges it; a publish button on the board tags and pushes everything accumulated since the last one (patch).

## 1.0.16 - 2026-09-20

- S-0079 A story moved to ready starts an agent on the host, with the command the operator configured (patch).

## 1.0.15 - 2026-09-20

- S-0076 flai serves MCP itself on the host, over HTTP as well as stdio, and the dashboard's /mcp endpoint goes (patch).

## 1.0.14 - 2026-09-20

- S-0070 Cancelling an epic cancels its open stories and their tasks, and cancelling a story cancels its open tasks (patch).

## 1.0.13 - 2026-09-19

- S-0060 Operators create ADRs from the dashboard (patch).

## 1.0.12 - 2026-09-19

- S-0063 An acceptance that is not pushed stays visible on the board and in inbox, and flai push --pending pushes it (patch).

## 1.0.11 - 2026-09-19

- S-0053 Research and experiment stories can be accepted: findings land on main and are pushed, with no release (patch).

## 1.0.10 - 2026-09-19

- S-0057 Cards can be dragged within a column to change the pull order (patch).

## 1.0.9 - 2026-09-19

- S-0058 An agent learns through MCP that the designer moved work to ready (patch).

## 1.0.8 - 2026-09-18

- S-0051 Accepting from the dashboard shows uncommitted changes outside wip and lets the designer include them (patch).

## 1.0.7 - 2026-09-18

- S-0049 A story is ready without tasks; the agent that pulls it writes them (patch).

## 1.0.6 - 2026-09-18

- S-0039 flai mcp: inbox, reply, read, and move tools with the template .mcp.json (patch).

## 1.0.5 - 2026-09-18

- S-0038 Comment threads and answers as files under wip (patch).

## 1.0.4 - 2026-09-18

- S-0037 Story branches with wip on main, stream sync, and the touches flag (patch).

## 1.0.3 - 2026-09-17

- S-0035 flai dashboard runs from a private registry or a local build (patch).

## 1.0.2 - 2026-09-17

- S-0033 Four-digit work item IDs (patch).

## 1.0.1 - 2026-09-17

- S-0021 flai template push publishes template changes to a remote (patch).

## 1.0.0 - 2026-09-16

Epic E-0005 (agent conventions) complete: twelve baseline conventions under
`design/conventions`, `design/issues` with `flai issue`, `scripts/` behind
the Makefile with three test tiers, and a `CLAUDE.md` that primes every
session from the conventions. First major release of the template.

## 0.4.0 - 2026-09-16

- `design/conventions/logging.md` and `telemetry.md` are active: five log levels including fatal, structured events, `/_health`, `/_ready`, `/metrics`, OpenTelemetry, golden signals (S-0030).

## 0.3.0 - 2026-09-16

Note: under the refined release rule (incidental additive touches are a patch) this would have been 0.2.1; the version stands as cut.

- `design/conventions/logging.md` and `telemetry.md` added as drafts, indexed at 110 and 120 (S-0025).
- Markdownlint excludes test fixtures and `bin/`.

## 0.2.0 - 2026-09-16

- `design/conventions/`: ten baseline agent norms with a project-additions marker (S-0023, S-0026).
- `design/issues/` skeleton and `scripts/` with test tier stubs and Makefile delegation (S-0026).
- `CLAUDE.md` opens with a priming section and is a map; norms live in the conventions (S-0024).
- Rendered projects are markdownlint-clean; lint config aligned with the item format.

## 0.1.0 - 2026-09-15

Initial prototype. Layout, work item schema, baseline CLAUDE.md, devex files.
