---
title: "Runbook: back up"
updated: 2027-01-01
status: active
---

# Back up

What there is to keep, and how. A project's work is in git; flai keeps a little on the host beside it; the dashboard keeps nothing.

## What exists, and what is worth keeping

| Where | What | Keep? |
|-------|------|-------|
| The project's git repository | Every committed work item, narrative, decision, and document, and each story's branch `story/<story>` | Yes: it is the project |
| Uncommitted files in the main checkout | flai writes `wip/` there and commits it at acceptance, so work items and narratives of stories in progress are often uncommitted | Yes |
| `.flai-cache/worktrees/<story>` in a project | Each story in progress's worktree, with what its agent has not committed | Yes, what is uncommitted |
| `~/.flai/config.json` | Your settings, host actions, agent and check commands, import folders ([settings](../settings.md#flai-configuration)) | Yes |
| `~/.flai/serve/dashboard.token`, `dashboard.agent-key` | The dashboard's login token and the credential `flai serve` proves itself with; secrets, mode 0600 | Yes, to keep logins working; otherwise they are made again |
| `~/.flai/serve/journal.jsonl` | Every host action asked for, and what became of it | Yes, as a record |
| `~/.flai/serve/agents.json`, `agents/` | Each story's newest agent run and the newest turn of each conversation with the assistant, and agents' logs, whose assistant's turns' logs hold what it answered | Yes, on the same machine; see [restore](restore.md) |
| `~/.flai/serve/assistant/` | Your conversations with each project's assistant, one folder per project key and one file per conversation, mode 0600 in folders of mode 0700; they hold what you wrote and what it answered, and are nowhere else (S-0953, [ADR-0373](../../../design/adrs/0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md)) | Yes, to keep your conversations, on the same machine; the archive in step 1 holds them, so keep it as private as they are |
| `~/.flai/serve/checks/` | Old check results and logs, kept there by older releases; flai no longer writes it, and `flai checks` no longer reads it | No: history; delete it freely |
| `~/.flai/serve/dashboard-container.json` | The dashboard container `flai dashboard` last started (name, image, published address), which flai host restarts it from ([the dashboard's watch](../index.md#the-dashboards-watch)) | On the same machine only; without it nothing is restarted until the next `flai dashboard` |
| `~/.flai/serve/projects.json`, `removed.json`, `dashboards.json` | Which projects `flai serve` serves, which it does not serve from below a folder because you removed them, and where their dashboards are, by absolute path | On the same machine only |
| `~/.flai/serve/claude-checks.json` | Each Claude Code version checked against `permission_prompt`, and its outcome (S-0286) | Optional; without it each version is checked again |
| `~/.flai/serve/orchestrate-reasons.json`, `role-reasons.json` | The reasons queued for the orchestrator and for each role a project defines, waiting for their next run (ADR-0209, S-0418) | Optional; without them the reasons queued are lost, and the next events queue again |
| `~/.flai/serve/delegate-threads.json` | The threads that await the operator, as the delegate has them: queued, in its run, done, or given back (ADR-0433) | Optional; without it, one run of the delegate takes every thread that awaits the operator, those an earlier run read included |
| `~/.flai/serve/budget.json` | Each provider, or harness program and login (S-0720), `flai serve` holds every agent start on after a run ended on its usage limit, until when, and the probe running (S-0534, [what it holds](../index.md#when-a-provider-is-out-of-budget-s-0534)) | Optional; without it starts go again, and the next run on the limit sets it again |
| `~/.flai/serve/release-waits.json` | The flai releases tagged in each project's history that `flai serve` found not published, and since when (S-1098, [the thread on one](../index.md#keeping-the-hosts-flai-current)) | Optional; without it each wait counts its hour again, and a release a thread already names is not told of twice |
| `~/.flai/serve/state.json`, `requests.json`, `requests.json.lock`, `serve.log`, `~/.flai/host/` | What runs now, recent requests and the lock file for them, logs, and the host's token, remade at every start | No |
| `~/.flai/cache`, `~/.flai/bin` | Template clones, the release lists' signature verdicts (`releases/verdicts.json`), and the binary | No: fetched again |
| A project's `.flai-cache/checks/` | Each story's last checks run's state, `<story>.json`, its cancel file, `<story>.cancel`, and each run's log, `<story>-<UTC stamp>.log` (S-0884) | No: like the rest of `.flai-cache`, the steps below do not copy it; without it `flai checks status` shows no run until the story's next |
| A project's `.flai-cache/merge-queue/batches/` | Each merge queue batch's and bisection step's tier output, a `<tier>.log` per tier (S-0457) | No: diagnostic, and the queue keeps only the newest 20 batches |
| A project's `.flai-cache/items-<folder>.jsonl` and `lint-findings-<hash>.json` | The work items each flai process parsed, one file per item folder, and each `wip` file's markdown findings, keyed by each file's size and modification time (S-0600, S-0676) | No: a cache, rebuilt from `wip` on the next run; deleting them costs one cold run. An `items-<folder>.json` beside them was written by a flai older than S-0676 and is never read by a newer one: delete it freely. An older flai still on the host, such as an installed MCP server, writes it again |
| A project's `.flai-cache/digest-problems-<hash>.json` and `conflict-markers-<hash>.json` | The digest rule's per-entry problems and the conflict-marker rule's per-file marker lines, each kept by the file's size and modification time (S-0677) | No: a cache, rebuilt on the next `flai check`; deleting them costs one cold run |
| A project's `.flai-cache/stories-commits.json` | Each story's committed files as `flai stats` last read them from `git log`, with the branch tips they were read at (S-0531) | No: a cache, read from git again when missing |
| A project's `.flai-cache/` apart from worktrees | The MCP server's token, address, state, and log, agents' read markers, edit notices, the components' resolved prop skeletons (`component-props/`, S-0478) | No: made again; agents over HTTP are given a new token |
| The flaiover container and image | Nothing of yours: no volume, no project file | No |

With `FLAI_CONFIG` set, the configuration and the `serve` and `host` folders are beside the file it names instead of in `~/.flai`.

## flai

1. The host's state. It can be copied while flai runs; for a copy in which the journal and the agents' record agree to the second, `flai host stop` first and `flai host start` after.

   ```bash
   umask 077
   tar -C ~/.flai -czf ~/flai-host-$(date +%F).tar.gz config.json serve
   ```

   The archive holds the dashboard's token and credential. Keep it where only you can read it, as you would an SSH key; if it is lost, rotate the token ([restore](restore.md#if-a-backup-with-secrets-is-lost)).
2. Each project's history, every branch included, without publishing anything:

   ```bash
   cd my-project
   git bundle create ~/my-project-$(date +%F).bundle --all
   ```

   Pushing to your remote also keeps it; a story branch is pushed only when you choose to (`git push origin story/S-0042`).
3. What is not committed, in the main checkout and in each story's worktree:

   ```bash
   git ls-files -z --modified --others --exclude-standard | tar --null -T - -czf ~/my-project-uncommitted-$(date +%F).tar.gz
   git -C .flai-cache/worktrees/S-0042 ls-files -z --modified --others --exclude-standard \
     | tar -C .flai-cache/worktrees/S-0042 --null -T - -czf ~/my-project-S-0042-uncommitted-$(date +%F).tar.gz
   ```

   `git worktree list` names the worktrees. A deleted file is not in these archives; `git status` before and after says whether one matters.
4. Check each archive lists what you expect: `tar -tzf <archive>`, `git bundle verify <bundle>`.

## flaiover

Nothing to back up. The container has no volume and holds no file of any project: everything it shows it asks of `flai serve`. Its settings are in `~/.flai/config.json` and the project's `system-flow.yaml`, and its two secrets are the files in `~/.flai/serve` above.
