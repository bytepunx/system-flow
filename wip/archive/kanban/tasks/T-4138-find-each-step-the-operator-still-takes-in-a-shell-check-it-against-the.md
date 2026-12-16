---
id: T-4138
type: task
nature: research
title: Find each step the operator still takes in a shell, check it against the dashboard, and file each gap as an issue
status: done
parent: S-0977
owner: alex
created: 2026-12-16T16:05:01Z
updated: 2026-12-16T16:28:05Z
transitions:
  - to: ready
    at: 2026-12-16T16:15:42Z
    by: agent-S-0977
  - to: in-progress
    at: 2026-12-16T16:15:42Z
    by: agent-S-0977
  - to: done
    at: 2026-12-16T16:28:05Z
    by: agent-S-0977
stream: S-0977
tags: [docs]
touches: [design/issues/summary.md]
usage:
  source: log
  seconds: 743
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 238
      output: 114839
      cache_read: 20785745
      cache_write: 521581
      cost: 1.5212
    - model: claude-opus-5-5
      input: 1004
      output: 18307
      cache_read: 2367848
      cache_write: 201868
      cost: 2.4579
---
# T-4138 Find each step the operator still takes in a shell, check it against the dashboard, and file each gap as an issue

## Work

Waits for nothing: it reads the documents and the dashboard as they are, and runs beside T-4137.

Find each step an operator takes on the host in a shell, for criterion 5. Hand the wide search to the explorer. Look in:

- `docs/operators/index.md`, its runbooks under `docs/operators/runbooks/`, and `docs/operators/settings.md`. Search for `in a shell`, `flai serve enable`, `flai serve notify set`, `flai serve import add`, and each command a section tells the operator to run.
- First install, `flai serve notify set`, and the strategic agents' settings, which the story's `### For the planner` names.
- The kluster table under `What stays outside the dashboard` in `docs/operators/index.md`, the pattern the list follows.

Check each step against the dashboard before you count it: `design/system/flaiover-dashboard.md` and the pages under `flaiover/src/routes/`. Some steps are named as shell steps in one guide and have a dashboard page in another. Leave out a step the dashboard already does, and note the guide that still sends the operator to a shell for it.

For each step that remains, find the reason a document gives for it, with the decision behind it, such as ADR-0039 for turning `settings` on. For each step no document gives a reason for, file an issue with `flai issue new`, class `efficiency`, or bump the open issue that records it already. Open no story: the operator chooses which issues become stories.

Record the result in this task's `## Notes` as one table: the step, where it is documented, the dashboard page if any, and the reason with its decision or the issue's ID. T-4139 writes the list from it.

## Done when

- Every shell step in the operator guide, its runbooks, and its settings index is in the table, or left out with the dashboard page that does it.
- Each step in the table names a documented reason with its decision, or an open issue.
- Each issue filed or bumped is under `design/issues/`, and `design/issues/summary.md` lists it.

## Notes

No open issue recorded any gap before this task, so each has a new one: I-0482 to I-0495.

| Step | Documented in | Reason and decision, or issue |
|------|---------------|-------------------------------|
| Install flai, start it and the dashboard the first time (`flai dashboard`), set it up on a new machine, or remove it from the host | `docs/operators/`: runbooks/install.md, restore.md, migrate.md, delete.md | The dashboard reaches the host only through the flai that runs there, and its container holds nothing of the project, so it cannot put that flai there or work without it (ADR-0029, ADR-0031) |
| Install Docker, `kluster`, and `kubectl` | `docs/operators/`: index.md, The kluster host action | kluster's installer puts it in `/usr/local/bin`, `kluster setup` installs `kubectl` with `sudo`, which `flai serve` cannot answer, and Docker needs root and a daemon. The Klusters page shows which are missing and how to install each (ADR-0259 § 7; your answer 2 on TH-0861) |
| Turn the `settings` host action on or off, with `flai serve enable settings` or `disable` in the project | `docs/operators/`: index.md, The settings host action | It is your consent, given on the host, for the dashboard to change host actions and the manifest, whose commands run on your machine as you. A dashboard switch to turn it on would make the dashboard token alone worth a shell on the host, and only a shell turns it off, so that a stolen token cannot keep itself in (ADR-0039, ADR-0259 § 6; your answer 1 on TH-0861). With it on, the Features page turns the other host actions on and off, except the three below |
| Turn on `auto-approve` | `docs/operators/`: settings.md, host_actions | With it on, an agent can change its own settings and hooks unattended (ADR-0086) |
| Turn on `auto-upgrade` | `docs/operators/`: index.md, Keeping the host's flai current | It replaces the flai binary on your machine without asking (ADR-0158 § 2) |
| Push without publishing, with `flai push --pending`, and turn on `auto-publish` | `docs/operators/`: index.md, Pushing outside the workflow | Both are kept outside the workflow. The board's **Publish** is how accepted work reaches the remote (ADR-0067) |
| Read the login link, with `flai dashboard token`, or the MCP token, with `flai mcp token` | `docs/operators/`: index.md, Authentication; MCP over HTTP | The link is what lets you into the dashboard (ADR-0018), and the dashboard shows a token only once, as it rotates it (ADR-0039). The Projects page rotates both |
| Put a provider's or a forge's key in the environment `flai serve` runs in, and renew a login, such as with `claude /login`, `gh auth login`, or `docker login` | `docs/operators/`: index.md, Harnesses; A forge token | flai keeps the name of the variable and never the key (ADR-0369, ADR-0165), and runs git, docker, and the harness with the logins you gave them (ADR-0010) |
| Grant a harness's agents a folder outside the project, with `flai serve agent harness <name> --outside <folder>` | `docs/operators/`: index.md, Harnesses; settings.md | The folder is open to every agent of the project on that harness, for reading and writing, so it is your choice, made in a shell (ADR-0289) |
| Accept a story whose queue tiers did not run, with `--without-queue-tiers` | `docs/operators/`: index.md, The merge-queue host action | The dashboard has no override on purpose: passing over the batch's tests is a choice you make on the host (ADR-0221) |
| Allow unsigned builds, with `dashboard.allow_unsigned` | `docs/operators/`: index.md, Allowing unsigned builds | It lifts the check that flai and the dashboard are signed releases, for builds from source only (ADR-0070) |
| Put a tunnel or a proxy that terminates TLS in front of the dashboard | `docs/operators/`: index.md, The tunnel expectation | flaiover speaks plain HTTP and has no TLS of its own (ADR-0018). The Host page admits the host name the tunnel uses |
| Make or change the key that signs this repository's releases | `docs/operators/`: runbooks/release-key.md | The private key is in GitHub Actions' secrets alone, and flai and the dashboard never hold it (ADR-0070) |
| Start flai and the dashboard again after the machine restarts | `docs/operators/`: nowhere | Gap: I-0492 |
| Make a new project, with `flai new` | `docs/operators/`: runbooks/install.md | Gap: I-0488 |
| Upgrade a project's template, with `flai upgrade`, and migrate its files and settings, with `flai migrate` and `flai serve checks move` | `docs/operators/`: runbooks/update.md; index.md, The checks host action | Gap: I-0487 |
| Change a manifest setting that has no page, such as `acceptance.mode`, `merge_queue.batch_max`, or `threads.remind_after` | `docs/operators/`: settings.md, Project manifest | Gap: I-0486 |
| Change a host setting that has no page, such as `mcp.bind`, `components.idle`, or a forge's `token_env` | `docs/operators/`: settings.md, flai configuration | Gap: I-0489 |
| Change the dashboard's image, tag, port, or address | `docs/operators/`: settings.md; runbooks/update.md | Gap: I-0485 |
| Set a container harness's images, network, or login, and how its agent images are made | `docs/operators/`: settings.md; runbooks/agent-container.md | Gap: I-0484 |
| Set where reminders go, with `flai serve notify set` | `docs/operators/`: index.md, Reminding the operator | Gap: I-0482 |
| Clear a budget or login hold before it ends, with `flai serve budget clear` | `docs/operators/`: index.md, When a provider is out of budget | Gap: I-0483 |
| Run a formula by hand, with `flai formula run` | `docs/operators/`: index.md, Writing and running a formula | Gap: I-0494 |
| Run the gateway checks, or put them on a schedule | `docs/operators/`: index.md, The gateway checks | Gap: I-0493 |
| Put git right in the main checkout when the remote has moved or uncommitted changes hold the merge queue | `docs/operators/`: index.md, Accepting releases nothing; The merge-queue host action | Gap: I-0490 |
| Back up the host's state, change the credential between flai and the dashboard, or finish a story's start that a crash cut short | `docs/operators/`: runbooks/backup.md, restore.md | Gap: I-0491 |
| Remove old images and agents' cache folders, or free a dashboard port another process holds | `docs/operators/`: runbooks/delete.md, agent-container.md; index.md, The dashboard's watch | Gap: I-0495 |

Left out, since the dashboard does it though a guide names the command: publishing (board); the other host actions and the checks' commands and timeout (Features); a harness's program, arguments, guard, and provider, and the agent's name and command (Harnesses, Agents); folders to import from (File System); serving a project and rotating its tokens (Projects); the allowed hosts, the dashboard's and the host processes' start, stop, restart, and upgrade (Host); the strategic agents' settings and runs (their pages); the kluster's work (Klusters, Deployments); the queue (board); sub-projects, shared paths, and WIP limits (Settings, Workflow); making the agent images (Images).

Two slips seen in `docs/operators/settings.md`: it says the Harnesses page sets a container harness's login, network, and images, where the page shows the command only; and that no page changes the `digest` keys, where the Curator page does.
