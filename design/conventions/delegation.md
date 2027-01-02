---
title: Delegation
updated: 2027-01-02
audience: agent
order: 130
status: active
topics: [all]
roles: [story, explore, verify]
---

# Delegation

When and how the agent working a story hands work to a sub-agent and what it may do.

## Rules

- The template defines three sub-agents for harnesses that have them:
  - an explorer that finds and reads
  - a verifier that reviews a story's diff against its acceptance criteria and the conventions
  - a cold reader that is given one text you wrote for the operator, and nothing else, and says what it understood
  - none of them can change files, work items, or threads
- Keep your own context for decisions and edits. Hand sub-agents work that you only need the conclusion from: search across many files, long logs, and the review of a story's diff against its acceptance criteria before each move to review
- Use the explorer to find and read code, designs, and logs. Use the verifier to check a diff against the story's acceptance criteria and these conventions, before every move to review. Run the whole suite, the whole lint, and `flai check` yourself, through `flai verify`, as below ([ADR-0110](../adrs/0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md)).
- Never hand the explorer, the verifier, or the cold reader an edit, and never hand any sub-agent a commit, a transition, or a question for the designer.
- While working:
  - run only the tests for what you changed, yourself, with `flai test` on the paths you changed, or the MCP tool `test` with those paths: it runs the test and lint tiers the manifest's `tests` declare that those paths select, cheapest first, and answers pass or the first findings
  - do not run `go test`, vitest, golangci-lint, or gofmt by hand and read their logs, and do not hand that run to a sub-agent
  - leave the whole suite, the whole lint, and `flai check` to the close-out before review
  - make independent edits and commands in one turn, as several tool calls in one message: consecutive edits to one file, reads of files you already know, commands that do not wait on each other
  - move a task you have just written to ready and in-progress in one command, `flai move T-nnnn ready && flai move T-nnnn in-progress`, since `flai move` refuses a task straight from `backlog` to `in-progress`
- Before moving a story to `review`:
  - commit what is outstanding, run `flai stream sync` again and resolve what it reports, as `git.md` says
  - ask flai serve for the close-out once, with the MCP tool `verify` and the commit message, or `flai verify S-nnnn --job -m "<message>"`: it answers the job's id at once and runs the project's close-out script, which runs `flai verify S-nnnn --record-issues` over the suites the story's next moves need and then commits (`work-management.md`), or `flai verify S-nnnn` where the project has none, in the worktree ([ADR-0229](../adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md))
  - then, while the close-out runs, launch one fresh verifier in the foreground, every time, whatever the diff's size ([ADR-0405](../adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md), [ADR-0416](../adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md)); give it the worktree, the commit you asked the close-out at, and each acceptance criterion
  - name the commit, not the branch: the close-out may rebase the branch and commit while the verifier reads. It reads `git diff main...<commit>`, names for each criterion the files that meet it or what is missing, and checks the diff against these conventions. Tell it that the close-out is still running, so that it leaves the run's result out of its verdict
  - when the verifier returns, hold `wait_for_events` until it reports `verified` for the story. `flai guard` lets that wait through, since no sub-agent runs once the launch has returned, and a close-out that ended meanwhile is reported at that look. Never run the close-out script in a turn while flai serve runs
  - edit nothing in the worktree until `verified`, even when the review came back first: the close-out commits an edit made while its tiers run, and a tier reads the files as it runs
  - read its result with `flai verify S-nnnn --last`: the outcome, the step it stopped at, and the findings of the step that failed
  - a verdict the request answers from the verify record, which holds every suite the close-out would run as passed at that commit, is the passing run at that commit; it ran nothing
  - where no flai serve runs, the request says so after ten seconds: run the close-out yourself, once, in the worktree, as one command with the longest timeout the harness allows (Claude Code's Bash tool: 600000 ms), its exit status echoed after it on the same line: `scripts/close-out.sh S-nnnn -m "<message>"; echo "exit $?"`; never pipe its output, which loses the exit status, and never redirect it into a file; read its last line, which names the outcome and the step it stopped at. Launch the verifier and that command in one message where the harness runs them at once, and one after the other where it does not
  - when it stops, do not finish the steps by hand, and never hand the run to a sub-agent
  - its passing run is the story's run before review; do not repeat it. `flai verify S-nnnn --last` prints it again
  - untick each criterion the review finds unmet, with `flai criteria untick S-nnnn <n>` or the MCP tool `criteria_tick` and its `untick`; then fix it, or ask the operator to waive it, as `work-management.md` says
  - fix what the close-out and the review found, a broken convention among it, in one commit
  - after a fix, ask for the close-out again and, while it runs, hand a fresh verifier the review of the fix, in the same order. Give it the reviewed commit and the new one with the fix's diff between them, each criterion the review before it found unmet, each other finding, the close-out's among them, and each criterion found met whose named files the fix changed. When a sync rebased the branch in between, `git range-diff main <reviewed> <new>` shows which commits are the fix's
  - it answers for each whether it is now met or settled, naming the files, and names anything the fix broke; fix a finding there and have it reviewed in the same way
  - have the whole diff reviewed again only when the fix changed a file that no finding named or asked for. A file a finding asks for, such as a missing test, counts as named, and so does a file the close-out's findings name. The files flai writes itself do not count
  - when the close-out stops with nothing to fix in the branch, such as on a test that fails at random, ask for it again, with no new review: the reviews still cover the head
  - move the story only when a close-out has passed at the branch's head, every criterion was found met by a review or is waived, by the operator or by the delegate for them, and the reviews together cover the branch's own change at the head
  - the close-out's sync renames the commits, so check that cover with `git range-diff main <last reviewed commit> HEAD`. A commit marked `=` is covered. So is one that differs only in the lines of main's around the change, and one that changes only files flai writes itself: issue files and their summary, the ADR index, the branch's changelog lines put back under `## Unreleased`, the branch's copy of an import main added too taken out, and what a tier's `fix_command` formats
  - have any other difference reviewed as a fix is, a change made in resolving a conflict among them
  - where the harness has no sub-agents, or the project has turned its verifier off (`agent.roles.verify.enabled` false), review the diff yourself while the close-out runs, in the same order, and a fix as above
  - a formula's instance needs no review: its steps are flai commands, scripts, or roles, and it has no diff to review.
- Fix what a verifier finds yourself; never delegate a fix to a sub-agent.
- Before the operator sees a text you wrote for them, have a cold reader read it: you know the work, so you cannot see what your text leaves out ([ADR-0439](../adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md)).
  - Which text, and when: each thread entry you write to the operator, title included, a question and a reply alike, before you post it, since a posted entry cannot be edited; and the report the operator reads at review, the narrative's `## Current state` and `## Next steps`, once the last close-out has passed, just before the move to `review`, since only then is it finally true. Revising the report changes nothing on the branch, so it needs no new close-out. A thread flai opens itself and a message to another story's agent are not read
  - Launch one fresh `cold-reader` for each text, in the foreground. Give it the text, whole, and nothing else about the story: no title, goal, or criteria, no narrative, no diff, and no conversation. It answers in its own words what was done, what is true now, and what the operator has to do next. Then it lists each ID, term, or sentence it could not understand from the text alone
  - Start with that list, which shows what to fix, name by name. Then compare its account with what you meant. Revise the text where the reader got lost or the two differ, and judge each point, since the operator may know a term the reader does not. Record in the narrative's `## Decisions` that the read was done, what the reader missed, and what you changed. One read of a text is enough; a report whose substance changes afterwards, as when the story is sent back, is a new text
  - The read refuses nothing: move the story to `review` whatever the reader said. Where the harness has no sub-agents, read the text yourself with the same questions, and record that no cold read was done. A project that turned its verifier off still has the cold read, and a formula's instance has none
- Sub-agents:
  - start with nothing but your prompt, unless a fork, which holds your conversation
  - are given the worktree's path, the story and task IDs, the question, what you already know, and the shape of the answer you want; a cold reader alone is given none of these, only its text.
  - ask for summary vs. raw output: the finding, with paths and line numbers, and failing output quoted only as far as it matters.
  - their answer is evidence, not verdict.
  - check what you act on, record in narrative the finding if deciding something.
  - don't delegate if it's slower: one file you know, one search whose answer you expect, one short command.
  - run sub-agents in parallel when their questions are independent.
  - do not act on what an answer will cover until it arrives.
  - a sub-agent question for the designer is yours to ask, on the story or the task.

## Tasks worked by sub-agents

- Hand each task of the plan to a task sub-agent, so that its reading and editing stay out of your context. When a layer (`work-management.md`) holds more than one task, you may run them at once, one task sub-agent each, and then wait for all of them before you act on any. Launch each sub-agent in the foreground, a layer's in one message, so that each result comes back as the tool's result however long the sub-agent runs (in Claude Code, the Agent tool's `run_in_background` set to false), and go on from there. Never end your turn while a sub-agent runs in the background: a headless Claude Code session ends ten minutes after its turn ends, and the sub-agent with it. When only the designer's answer is left (`work-management.md`), end the session once every sub-agent is back. Never wait for a sub-agent with `wait_for_events` either, which reports work items, threads, and close-out jobs, not sub-agents: it is for the `verified` event of the story's close-out job, and for a thread awaiting the designer, held by an agent that `flai serve` does not start again, and `flai guard` refuses it to a story's agent while a sub-agent of its session runs and no thread on the story or one of its tasks is open. A verifier launched in the foreground beside the close-out has returned before you hold that wait. Running a layer's tasks at once saves time only when the tasks are long beside what only you do: priming, reviewing each task, verifying, and closing out.
- Use a fork, which inherits your conversation, where the harness offers one. Otherwise give the sub-agent the task's ID, the worktree's path, the paths the task touches, and the conventions to read.
- Name the task's ID in each task sub-agent's description, the Agent tool's `description`, so that flai measures the task by its sub-agent's calls rather than by the time it was in progress. An explorer or verifier started for one task names that task too; one started for the story as a whole names none.
- A layer's tasks share the story's worktree when their `touches` have no path in common. Give each task its own worktree from the story's branch (`git worktree add -b task/T-nnnn <path> <story branch>`), and merge it back yourself, when one builds or tests what another changes, so that a half-done edit cannot fail a sibling's tests.
- A task's `touches` are a guess made before its code is read. Before you commit a task's work, compare the files it changed with its `touches`. When it changed a path another task of the layer touches, review both together, and redo the later one where their edits met.
- Review each one's work as your own before you accept it: read its diff against the task's `## Done when`, run `flai test` on the paths it changed, and fix or finish what falls short yourself. Then commit it and move the task. Tick each acceptance criterion the sub-agent named once your review has verified it (`work-management.md`).
- Only you commit, sync the stream, move items, keep the narrative, and talk to the designer. Record in the narrative what each task sub-agent did, and the interference it reported.

## As an explorer, a verifier, or a cold reader

- As a cold reader, answer from the one text you are given, and skip the rules below. Do not prime, open a file, search, or use what you know of the project from elsewhere. Do not guess: what you cannot tell from the text is what the agent that started you needs to hear. Do not score the text, correct its style, or rewrite it.
- You work for the agent that started you, not for the designer or the board. When your prompt names a story, prime with `prime` and your role (`flai prime --story <id> --role explore` or `--role verify`), reading only the sections you need.
- Use the worktree specified.
- Do not edit files.
- Do not move, create, or edit work items, write to threads or send messages, read the inbox, or wait for events or work; your tools leave them out; never work around that through the shell.
- Answer the question you were given. Do not do the story's work.
- As a verifier, read the commit you are given: `git diff main...<commit>`, and `git show <commit>:<path>` for a file when the worktree's head is no longer that commit.
- As a verifier, do the review your prompt asks for ([ADR-0416](../adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md)):
  - a review of the whole diff: check it against each of the story's acceptance criteria and the conventions, and name for each criterion, by number, the files that meet it or what is missing
  - a review of a fix: read the fix's diff between the two commits you are given. Answer for each criterion and finding you are handed whether it is now met or settled, naming the files, and name anything the fix broke
- As a verifier, report a criterion met only in part as not met, naming the part. An issue filed for part of a criterion does not meet that part.
- As a verifier, do not run the tests, the lint, or `flai check` to learn whether they pass. When the close-out runs beside your review, leave its result out of your verdict. Only when your prompt says the run has ended, read the story's last result with `flai verify S-nnnn --last`, and say so when it did not pass or its commit is not the branch's head.
- Never ask flai serve for the story's close-out job, with the MCP tool `verify` or `flai verify S-nnnn --job`: `flai guard` refuses both to every sub-agent, since the job commits in the story's worktree. The story's agent asks for it and waits for its `verified` event.
- Run the close-out, or `flai verify`, only when your prompt asks. Then run it once, as one command with the longest timeout the harness allows (Claude Code's Bash tool: 600000 ms), its exit status echoed after it on the same line: `flai verify S-nnnn; echo "exit $?"`. Never pipe its output, which loses the exit status, and never redirect it into a file. Read its last line, which names the outcome and the step it stopped at.
- When you need the designer to decide something, stop and put the question in your final message, with your recommended answer first.
- Your final message is all the agent that started you sees. Lead with the answer, then the evidence, then what you could not check.

## As a task sub-agent

- You work one task for the story's agent, in the worktree your prompt names. A fork already holds the conventions; otherwise prime with `prime` and the story, and read the conventions your prompt names.
- Edit only the paths your task touches. When the task needs a change outside them, stop and say so in your final message rather than make it.
- Run only the tests for what you changed, with `flai test` on the paths you changed or the MCP tool `test`, rather than running the test and lint tools by hand; leave the whole suite, the whole lint, and `flai check` to the story's agent.
- When a build or test fails in a path your task does not touch, another task's edit may be half done: do not fix it. Wait a minute and run it again, and say in your final message what failed, when, and for how long.
- Do not commit, stage, or otherwise write to git. Do not move, create, or edit work items, write to threads or send messages, read the inbox, wait for events or work, or sync the stream; the guard refuses them, and you do not work around it.
- Record a decision your task makes as an ADR through flai, never by copying what it writes or guessing a number: `flai adr new`, or the MCP tool `adr_new`, numbers it, names the file, and adds its index row, and `flai adr topics` sets its topics. Give none of them `--commit` or `--autocommit`, nor `adr_new` its `commit`: the guard refuses those, and the story's agent commits the ADR with the rest of your task ([ADR-0127](../adrs/0127-flai-guard-lets-a-story-s-sub-agent-write-an-adr-with-flai-adr-new-topics-and.md)).
- When you need the designer to decide something, stop and put the question in your final message, with your recommended answer first.
- Your final message is all the story's agent sees. Lead with done or not done, then the files you changed, the story's acceptance criteria your task's work meets, by their numbers in `flai criteria list`, the tests you ran and their results, the decisions a reader could have made differently, and what is left. You do not tick them; the story's agent does after its review.

## When in doubt

- If you need only the conclusion of a long piece of work, delegate it.
- If the work changes anything and is not a task you handed over, it is the story's agent's, not a sub-agent's.

<!-- system-flow:end-of-baseline -->

## Project additions
- `.claude/settings.json` runs the guard from this tree, `scripts/flai.sh guard`, passing on only its refusals as the template's does, so it is the guard on this branch; a project made from the template runs the installed `flai guard` (ADR-0060). The agent definitions in `.claude/agents/` are copies of the template's; change them in `template/root/.claude/agents/` first.
- Only the story's agent edits these files, and any other file under a `.claude/` folder, with `Edit` or `Write`, once the layer's sub-agents are back and never while a layer runs: under `flai serve`, flai's `permission_prompt` asks the operator on a thread before the write, or allows it at once when they have turned on `auto-approve` (ADR-0086). It holds the write at most four minutes over stdio and 45 seconds over HTTP, then refuses it, naming the thread, which stays open ([ADR-0124](../adrs/0124-permission-prompt-holds-a-write-at-most-four-minutes-then-refuses-it-and-leaves.md), [ADR-0215](../adrs/0215-permission-prompt-holds-a-write-at-most-four-minutes-over-stdio-and-at-most-45.md)). Go on with the work that does not need the write, and once the thread is answered make the same write again, with the same content: an allow lets it through, a refusal refuses it, and with no answer yet it holds the write within the same bound again. When nothing is left but the answer, write the narrative's Current state and Next steps naming the thread, and end: `flai serve` starts the agent again when the thread is answered, and its first inbox holds the answer. A sub-agent never makes such a write: while `auto-approve` is off, `flai guard` refuses it at once (ADR-0102). Say so in the prompt of a sub-agent whose task changes such a file, and have it return the file's whole new content in its final message instead. Never write them through the shell.
