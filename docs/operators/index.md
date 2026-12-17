---
title: Operators guide
updated: 2026-12-17
status: active
---

# system-flow for operators

## Where things are

| For | Where |
|-----|-------|
| Every setting: configuration keys, manifest keys, environment variables, container settings, flags | [settings.md](settings.md) |
| Runbooks | [install](runbooks/install.md), [update](runbooks/update.md), [back up](runbooks/backup.md), [restore](runbooks/restore.md), [migrate](runbooks/migrate.md), [delete](runbooks/delete.md), [change the board](runbooks/change-the-board.md) ([index](runbooks/README.md)) |
| The dashboard | `http://<host>:4242` by default (`dashboard.port`); `flai dashboard token` prints the login link. What each page does is in the [users guide](../users/flaiover.md) |
| The dashboard's health and metrics | `/_health`, `/_ready`, and `/metrics` on the same address ([Telemetry](#telemetry)) |
| Whether everything runs | `flai dashboard status` (the container, whether it is running, not answering, port held, or gone, and its host flai), `flai host status` (the host, `flai serve`, each MCP server), `flai serve status` (the projects served and the dashboards connected), `flai mcp status` (a project's MCP server) |
| What the dashboard asked the host to do | `flai serve journal`; `flai serve actions` for what is enabled where |
| Logs | `flai dashboard logs` (the container); `~/.flai/serve/serve.log`, each agent's under `~/.flai/serve/agents/`; `~/.flai/host/host.log`; a project's MCP server in its `.flai-cache/mcp-http.log`, and each of its check runs under its `.flai-cache/checks/` ([where a run is kept](#the-checks-host-action-s-0082)) |
| State and secrets on the host | `~/.flai/config.json`, and the folders `serve` and `host` beside it; what each file is, in the [backup runbook](runbooks/backup.md#what-exists-and-what-is-worth-keeping) |
| Whether a provider or a login is out of budget, and how to clear its hold | `flai serve budget` (each hold, and the command that clears it), `flai serve status` (a `budget:` line per hold), the dashboard's banner, and `budget.json` in `~/.flai/serve/`; `flai serve budget clear <key>` clears one by hand ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)) |
| Every command and flag | [the flai command reference](../users/flai-reference.md) |

## What you still do in a shell

You work through flaiover. Anything that sends you to a shell on the host is friction to record and remove, except where a document gives the reason the step stays there ([ADR-0385](../../design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md)). This is the one list of those steps. Each row gives the reason and the decision behind it, or names the open issue that records the step as a gap. For a step that is not here, record an issue with `flai issue new`.

| Step | Why it stays, or the issue that records it |
|------|--------------------------------------------|
| Install flai, start it and the dashboard the first time (`flai dashboard`), set it up on a new machine, or remove it from the host | The dashboard reaches the host only through the flai that runs there, and its container holds nothing of the project, so it cannot put that flai there or work without it ([ADR-0029](../../design/adrs/0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md), [ADR-0031](../../design/adrs/0031-the-dashboard-s-container-holds-nothing-of-the-project-a-port-and-two-secrets.md)) |
| Install Docker, `kluster`, and `kubectl` | kluster's installer puts it in `/usr/local/bin`, `kluster setup` installs `kubectl` with `sudo`, which `flai serve` cannot answer, and Docker needs root and a daemon. The Klusters page shows which are missing and how to install each ([ADR-0259 § 7](../../design/adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md); your answer 2 on TH-0861) |
| Turn the `settings` host action on or off, with `flai serve enable settings` or `disable` in the project | It is your consent, given on the host, for the dashboard to change host actions and the manifest, whose commands run on your machine as you. A dashboard switch to turn it on would make the dashboard token alone worth a shell on the host, and only a shell turns it off, so that a stolen token cannot keep itself in ([ADR-0039](../../design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md), [ADR-0259 § 6](../../design/adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md); your answer 1 on TH-0861). With it on, the Features page turns the other host actions on and off, except the three below |
| Turn on `auto-approve` | With it on, an agent can change its own settings and hooks unattended ([ADR-0086](../../design/adrs/0086-flai-serve-gives-a-claude-code-agent-flai-s-permission-prompt-as-its-permission.md)) |
| Turn on `auto-upgrade` | It replaces the flai binary on your machine without asking ([ADR-0158 § 2](../../design/adrs/0158-flai-serve-checks-each-served-project-for-a-newer-flai-release-every-minute.md)) |
| Push without publishing, with `flai push --pending`, and turn on `auto-publish` | Both are kept outside the workflow. The board's **Publish** is how accepted work reaches the remote ([ADR-0067](../../design/adrs/0067-accepted-work-reaches-the-remote-only-when-it-is-published-and-agents-publish.md)) |
| Read the login link, with `flai dashboard token`, or the MCP token, with `flai mcp token` | The link is what lets you into the dashboard ([ADR-0018](../../design/adrs/0018-dashboard-token.md)), and the dashboard shows a token only once, as it rotates it ([ADR-0039](../../design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md)). The Projects page rotates both |
| Put a provider's or a forge's key in the environment `flai serve` runs in, and renew a login, such as with `claude /login`, `gh auth login`, or `docker login` | flai keeps the name of the variable and never the key ([ADR-0369](../../design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md), [ADR-0165](../../design/adrs/0165-a-project-chooses-local-or-pull-request-acceptance-in-its-manifest-flai-reaches.md)), and runs git, docker, and the harness with the logins you gave them ([ADR-0010](../../design/adrs/0010-shell-out-to-git-and-docker.md)) |
| Grant a harness's agents a folder outside the project, with `flai serve agent harness <name> --outside <folder>` | The folder is open to every agent of the project on that harness, for reading and writing, so it is your choice, made in a shell ([ADR-0289](../../design/adrs/0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md)) |
| Accept a story whose queue tiers did not run, with `--without-queue-tiers` | The dashboard has no override on purpose: passing over the batch's tests is a choice you make on the host ([ADR-0221](../../design/adrs/0221-while-the-merge-queue-can-batch-a-hand-acceptance-is-refused-until-the-queue.md)) |
| Allow unsigned builds, with `dashboard.allow_unsigned` | It lifts the check that flai and the dashboard are signed releases, for builds from source only ([ADR-0070](../../design/adrs/0070-releases-are-signed-with-a-cosign-key-pair-verified-before-they-are-installed.md)) |
| Put a tunnel or a proxy that terminates TLS in front of the dashboard | flaiover speaks plain HTTP and has no TLS of its own ([ADR-0018](../../design/adrs/0018-dashboard-token.md)). The Host page admits the host name the tunnel uses |
| Make or change the key that signs this repository's releases | The private key is in GitHub Actions' secrets alone, and flai and the dashboard never hold it ([ADR-0070](../../design/adrs/0070-releases-are-signed-with-a-cosign-key-pair-verified-before-they-are-installed.md)) |
| Start flai and the dashboard again after the machine restarts | Gap: [I-0492](../../design/issues/I-0492-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md) |
| Make a new project, with `flai new` | Gap: [I-0488](../../design/issues/I-0488-a-new-project-is-made-only-in-a-shell-with-flai-new.md) |
| Upgrade a project's template, with `flai upgrade`, and migrate its files and settings, with `flai migrate` and `flai serve checks move` | Gap: [I-0487](../../design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md) |
| Change a manifest setting that has no page, such as `acceptance.mode`, `merge_queue.batch_max`, or `threads.remind_after` | Gap: [I-0486](../../design/issues/I-0486-manifest-settings-with-no-page-are-changed-only-in-a-shell-or-by-hand-in-system.md) |
| Change a host setting that has no page, such as `mcp.bind`, `components.idle`, or a forge's `token_env` | Gap: [I-0489](../../design/issues/I-0489-host-settings-with-no-page-are-changed-only-in-a-shell-with-flai-config-set-or.md) |
| Change the dashboard's image, tag, port, or address | Gap: [I-0485](../../design/issues/I-0485-the-dashboard-s-own-image-tag-port-and-address-are-changed-only-in-a-shell-with.md) |
| Set a container harness's images, network, or login, and how its agent images are made | Gap: [I-0484](../../design/issues/I-0484-a-container-harness-s-images-network-and-login-and-the-image-job-s-switch-and.md) |
| Record an issue, or another occurrence of one, with `flai issue new` or `flai issue bump` | Gap: [I-0496](../../design/issues/I-0496-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md) |
| Set where reminders go, with `flai serve notify set` | Gap: [I-0482](../../design/issues/I-0482-the-reminder-channel-is-set-only-in-a-shell-with-flai-serve-notify.md) |
| Clear a budget or login hold before it ends, with `flai serve budget clear` | Gap: [I-0483](../../design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md) |
| Run a formula by hand, with `flai formula run` | Gap: [I-0494](../../design/issues/I-0494-a-formula-is-run-by-hand-only-in-a-shell-with-flai-formula-run.md) |
| Run the gateway checks, or put them on a schedule | Gap: [I-0493](../../design/issues/I-0493-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md) |
| Put git right in the main checkout when the remote has moved or uncommitted changes hold the merge queue | Gap: [I-0490](../../design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md) |
| Back up the host's state, change the credential between flai and the dashboard, or finish a story's start that a crash cut short | Gap: [I-0491](../../design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md) |
| Remove old images and agents' cache folders, or free a dashboard port another process holds | Gap: [I-0495](../../design/issues/I-0495-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md) |

## Running the dashboard

> **Do not expose the dashboard.** By default `flai dashboard` publishes it on every interface of the host, over plain HTTP, at port `4242`. Whoever holds its token can move, edit, create, and accept work in every project it serves, committed as you; with the push action on, publish with your credentials; with the agent action on, start agents on this host; with the settings action on for every project, run any command on this host as you. Never publish its port to the internet or an untrusted network. On a machine only you use, bind it to loopback (`flai dashboard --bind 127.0.0.1`, or `dashboard.bind: 127.0.0.1`). To reach it from elsewhere, keep it bound to loopback and put a tunnel or reverse proxy that terminates TLS in front of it. See [Security posture](#security-posture).

What each page of the dashboard does is in the [users guide](../users/flaiover.md).

`flai dashboard` makes sure one container, `flaiover`, is running and serves this project. If it is already running, for this project or another, this registers the project with it and starts nothing more; if not, it pulls (or, inside the monorepo with `--build`, builds from `flaiover/` as `flaiover:local`) and starts it, published on every interface at port `4242` by default (`--bind 127.0.0.1`, or `dashboard.bind`, restricts it to this host), and prints a login link; see Authentication below. The container is given that port and two secrets, each one file mounted read-only: the login token and the credential the host's flai proves itself with, both now per user, shared by every project on this host, not generated per project ([ADR-0033](../../design/adrs/0033-one-login-token-and-one-agent-credential-per-user-serve-every-project.md)). **No file of any project is mounted into it** ([ADR-0031](../../design/adrs/0031-the-dashboard-s-container-holds-nothing-of-the-project-a-port-and-two-secrets.md)). Everything the dashboard shows and everything it changes it asks of `flai serve` on this host. `flai dashboard` registers the project with it and starts `flai host`, which runs `flai serve`; see [flai host](#flai-host-the-process-that-runs-the-others-s-0106) and [The connection from flai on the host](#the-connection-from-flai-on-the-host). `flai dashboard status` lists every project it currently serves; `logs` and `stop` manage the container (`stop` only actually stops it once no project is left registered — see below). Change the image, tag, port, or bind address in `~/.flai/config.json` or per project in `system-flow.yaml` under `dashboard`; they matter only the first time, when they decide what the shared container is started with.

Run in a folder that is not a project, such as `~/git`, `flai dashboard` starts the same container and `flai serve`, registers every project it finds in the folder and up to three levels below it, and names the folder for import, so that the folder's other git repositories are offered on the board. `flai serve import remove .` undoes that naming ([ADR-0036](../../design/adrs/0036-a-folder-that-is-not-a-project-is-served-whole-by-flai-mcp-and-flai-dashboard.md)). Its other subcommands (`status`, `stop`, `token`, `restart`, `upgrade`, `check`, `logs`) work in such a folder too. There, `stop` stops the container only once no project is left registered. `flai serve` itself, started in a folder that is not a project (in the foreground, or with `flai serve start`), does the same for as long as it runs: it serves the projects below the folder, without writing them to its registry, and offers the folder's other git repositories for import, as though the folder were named (S-0102).

The container runs as you (`--user`), for one reason: the two secrets are files only you can read. There is nothing of yours within its reach to write.

Without `flai`, the container alone is (paths below are wherever your `flai serve` keeps its state — `flai dashboard status --json` or `flai serve status --json` names it):

```bash
docker run --detach --rm --name flaiover \
  --publish 0.0.0.0:4242:3000 \
  --mount type=bind,source="$HOME/.flai/serve/dashboard.token",target=/run/secrets/flaiover_token,readonly \
  --env FLAIOVER_TOKEN_FILE=/run/secrets/flaiover_token \
  --mount type=bind,source="$HOME/.flai/serve/dashboard.agent-key",target=/run/secrets/flaiover_agent_key,readonly \
  --env FLAIOVER_AGENT_KEY_FILE=/run/secrets/flaiover_agent_key \
  --user "$(id -u):$(id -g)" ghcr.io/bytepunx/flaiover:latest
```

It shows nothing until a `flai serve` that knows a project and holds the same credential connects to it, which is what `flai dashboard` arranges; started by hand, every page says that no flai is connected.

### Upgrading from a release that mounted the repository

Earlier releases mounted the repository read-write into the container, with `.git/hooks`, `.git/config`, and `.git/info` read-only over it, your git identity and global excludes passed in, and optionally an SSH key to push with. All of that is gone.

- **Restart the dashboard** with the new flai: `flai dashboard stop`, then `flai dashboard`. A container started by an older flai keeps its mounts until then, and `flai dashboard status` says so.
- **If you configured a push key** (`dashboard.push_key`, `--push-key`, `dashboard.push_known_hosts`): it is ignored, and `flai dashboard` says so at every start until you clear it with `flai config set dashboard.push_key ""` (and `dashboard.push_known_hosts` likewise). The container has no git or ssh to push with and no repository to push from. An acceptance from the board is committed on the host; it reaches the remote when you publish, from the host with your own credentials: `flai release --pending`, or **Publish** on the board once you enable the push action, both below. If the key was a deploy key made for this purpose, delete it from the repository's settings and from `~/.ssh`; nothing uses it any more. `.flai-cache/dashboard.known_hosts` and `.flai-cache/dashboard.passwd` can be deleted.
- **Nothing to do for git settings.** Commits from the board are made on the host with your git configuration of the moment; the advice to restart the dashboard after changing git settings no longer applies.
- **A Windows or otherwise unusual host path** no longer matters: git runs where `flai serve` runs, so a story with a branch can be accepted from the board anywhere.

### Upgrading from one container per project

Before this release, `flai dashboard` started a container per project, each with its own login token and its own agent credential under that project's `.flai-cache`. Since S-0080 ([ADR-0033](../../design/adrs/0033-one-login-token-and-one-agent-credential-per-user-serve-every-project.md)) one container, `flaiover`, serves every project registered with the same `flai serve`, with one shared login token and one shared agent credential kept beside `flai serve`'s own state.

- **Move each project over in turn.** In each project, `flai dashboard stop` then `flai dashboard`. The first one you do this in starts the shared container; every one after it just registers with the container the first one started, and starts nothing. Until you do this for a project, it keeps running its own old container and needs its own old login link.
- **Old logins stop working project by project, as you move each one over.** Once a project has moved to the shared container, its old per-project login link and token no longer apply: log in again with the link `flai dashboard` prints, which now opens every project on the host, not just the one it was run in.
- **The old per-project secret files become inert, not migrated.** A project's `.flai-cache/dashboard.token` and `.flai-cache/dashboard.agent-key` from before this release are simply no longer read once that project has moved over; nothing deletes or migrates them. Once every project on the host has moved, they can be deleted (they are already git-ignored, so leaving them costs nothing but disk).
- **The container's name changes.** It was `flaiover-<project>`; it is now `flaiover` for every project. `docker ps`, any firewall rule, reverse proxy, or systemd unit that names the old container by its project-specific name needs updating to the new fixed name.
- **One login for every project on the host** is the point: once every project has moved over, you and anyone you share a link with sign in once, and the project switcher in the header (once more than one project is connected) chooses between them.

### Who acts when the dashboard writes

The dashboard has one login token, shared by every project it serves, and so one holder. What it does for a given project is recorded as that project's manifest's `owner` (`system-flow.yaml`), or `designer` when there is none: thread entries, moves made on the board, and acceptances, which run `flai accept <id> --by <owner>`. All of it is done by `flai serve` on the host, as you: commits carry your git identity and the dashboard's `Co-Authored-By` trailer.

### Accepting releases nothing; publishing reaches the remote (S-0087, S-0195)

A story accepted from the board (or `flai accept`, or `flai move <story> done`) is merged, archived, and committed in your clone by `flai serve`, and that is all: nothing is tagged or pushed there. Under pull-request acceptance the merge is on the forge instead ([below](#local-or-pull-request-acceptance-s-0397)). Accepted work stays local until you publish it. Publishing is the one way it reaches the remote ([ADR-0067](../../design/adrs/0067-accepted-work-reaches-the-remote-only-when-it-is-published-and-agents-publish.md)). A release is cut when you publish, and covers everything merged since each component's last tag, not one release per story: three small stories against the same component become one release, not three. Agents publish only when you ask them to; turning on the orchestrator's `publish` permission is asking it to publish by the release policy (S-0222), with one `release_publish` call that makes no story ([ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md)). `flai board` and the agents' MCP `inbox` list what is accepted and not yet published, as information.

Research and experiment stories are accepted the same way and never count towards a release, whatever they touched: their code reaches the main branch unreleased, and the next story that delivers to the component releases it. An experiment story is accepted only once its results document, `design/experiments/<S-nnnn>-<slug>.md`, is committed on its branch; until then acceptance, from the board or the host, refuses it and names the document ([ADR-0066](../../design/adrs/0066-an-experiment-story-is-accepted-like-any-other-and-records-its-results-in-a.md)). A flai older than this rule refuses every experiment story, so upgrade the host's flai (`flai self-upgrade`) before accepting one.

**Publishing, when you choose.** On the host, run `git fetch`, then `flai release --pending`. It tags everything accumulated and unreleased for each component since its last tag (the highest delivery type among what is pending, not a sum), bumps and commits the version files, and pushes the branch and every tag together. Tags go three to a push, the branch last, because GitHub starts no tag-triggered workflow when one push carries more than three. `--dry-run` shows what it would do and changes nothing; run again after a partial failure and it does not redo what already succeeded. It never forces.

The orchestrator's `release_publish` runs the same steps on the host and weighs the release policy between them, so it publishes only what is still pending ([ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md)). Until S-0837 they were the steps of the template's `publish` formula, whose story a story's agent worked for each publish; the template no longer ships it, and `flai upgrade` removes your unchanged copy.

flai never fetches by itself. Before it plans anything, `flai release --pending` asks the remote for its release tags and for the head of the branch this clone tracks. It refuses (exit 3) before committing or tagging anything when this clone lacks a newer release tag the remote has, or lacks commits on the remote branch, and names what to run:

```bash
git fetch --tags origin                          # the remote has release tags this clone lacks
git fetch origin && git merge origin/main        # the remote branch has commits this clone lacks
git merge origin/main                            # the same, already fetched (or rebase onto it instead)
```

Then run `flai release --pending` again.

From the board, once you enable the push action (below), the done column shows a card as **published** or **waiting to publish**, and a banner at its top lists what publishing now would release (which components, which bump, which stories) with its own **Publish** button, which runs `flai release --pending` on the host. Off, the banner says what enables it and changes nothing; the dashboard cannot enable it itself. When the clone is behind its remote, the banner offers nothing to publish and shows the command to run on the host.

**Pushing outside the workflow.** `flai push --pending` and the `auto-publish` host action ([ADR-0048](../../design/adrs/0048-pushing-accepted-work-releases-nothing-unless-the-auto-publish-host-action-is-enabled.md)) are kept as your own shell tools. They are not part of the workflow: no agent is told to run them, and the dashboard neither offers a push nor shows or changes `auto-publish`. `flai push --pending`, on the host, pushes the branch, and any tag already made and not yet pushed, with your own credentials; `--dry-run` shows what it would push; it never forces and refuses when the remote has moved. `--publish` also publishes the template when its version moved. With `auto-publish` on for a project, it first tags the pending release, as `flai release --pending` would:

```bash
flai serve enable auto-publish     # flai push --pending in this project also releases; --all-projects for every project
flai serve disable auto-publish    # pushing releases nothing again
```

`flai push --pending` reads it from the flai configuration it runs with. Enabling `push` never turns it on. The dashboard's settings page does not list it, and it refuses to change it.

### The push host action

Publishing from the board is a *host action*: something `flai serve` does on your machine, as you and with your credentials, because the dashboard asked. It is off until you enable it by name, in a shell on the host:

```bash
flai serve actions          # what there is, what each means, where each is on
flai serve enable push      # for the project in the working directory; --all-projects for every project
flai serve journal          # every host action asked for, refused ones included
flai serve disable push     # --all-projects turns it off everywhere
```

Enabling and disabling take effect at once, with no restart. The setting is `host_actions` in your flai configuration (`~/.flai/config.json`); `flai config set` does not reach it, and nothing the dashboard can ask for reads or changes it or the journal.

**Understand what enabling it means.** The dashboard token becomes the power to publish: whoever holds it can publish any release accumulated so far, and what any story an agent has put in review adds once accepted, with your git credentials and with nobody at the keyboard. A compromised dashboard container could ask for the same. If that is more than you want a token to be worth, leave it off and publish by hand, or from a timer of your own.

With it on, the done column's **Publish** button works; its confirmation says what it will do before you click it. It is refused (HTTP 403) and journalled while the action is off, and says what enables it. It never forces a push, and when the remote has moved it is refused with the reason and the command to run by hand.

**The orchestrator publishes under it too** (S-0222). With `orchestration.permissions.publish` on, the orchestrator publishes when its release policy is met, with one call of the MCP tool `release_publish`, which makes no story ([ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md)). The tool fetches the remote's branch and tags, weighs the policy again, and runs what the **Publish** button runs, with `--require-pending`. When another publish, such as yours, already released the work, it changes nothing and names the release that covers each component. It needs the `push` action on for the project as well. While `push` is off, `release_publish` is refused, journalled as `disabled`, and the orchestrator asks you on a thread; `flai release --pending` refuses (exit 4) any other agent `flai serve` started, naming `flai serve enable push`. Your own shell is not held. Turning `push` on therefore lets the orchestrator publish with your credentials whenever its release policy allows, as well as the dashboard. Each `release_publish` run is in the journal with method `mcp.release_publish`, by `orchestrator`, and the policy and reason it published by ([When the orchestrator publishes](../users/flai.md#when-the-orchestrator-publishes)).

The journal is `journal.jsonl` beside `flai serve`'s state (the `serve` folder next to your flai configuration), mode 0600, one line per request: when, the action, the method, the project, for whom (the manifest's `owner`), the request, and the outcome (`done`, `failed`, or `disabled`) with what was pushed and published or why not.

Beside it, `requests.json` (mode 0600) records each write that can end the connection it came on, or the `flai serve` taking it: a restart or stop of serve, an upgrade of flai or the dashboard, a checks run, an import. The record is made before the write acts, and is forgotten ten minutes after it ends. When the dashboard sends the same request again, for example after a serve restart dropped its connection, flai answers from the record and does not do it again: with the outcome, or that it is still under way, or that the serve that took it ended before it could say (S-0109). If the record cannot be written, the write is refused. If the file is damaged, those writes are refused with its path until you remove it.

> **Correction, 2026-09-20.** From flai 1.5.3 to 1.6.1, an acceptance made from the board was pushed and published with your credentials although nothing had enabled it (I-0028). Acceptance had moved from the container, which held no credential, to `flai serve` on the host, which has yours, and the push was not turned off on the way. This page said during that time that nothing was pushed unasked and that the token was not the power to publish; both were wrong. If you accepted from the board with one of those releases, check what was pushed against what you meant to release. The release after 1.6.1 restores the default described above. Since S-0087, acceptance itself does not push at all, whatever this setting is; since S-0195 only publishing does.

### A forge token for pull-request acceptance (S-0392)

A project whose `system-flow.yaml` sets `acceptance.mode: pull-request` is to accept stories through a pull request on its forge, GitHub today ([ADR-0165](../../design/adrs/0165-a-project-chooses-local-or-pull-request-acceptance-in-its-manifest-flai-reaches.md)). With the `forge` host action on, `flai serve` opens a story's pull request when the story moves to review ([below](#the-forge-host-action-pull-requests-on-the-move-to-review-s-0393)). Accepting the story merges it on the forge ([below](#local-or-pull-request-acceptance-s-0397)). flai reaches the forge with a token that is your host's, never the project's:

```bash
export GITHUB_TOKEN=github_pat_...                     # where flai host or flai serve starts
flai serve forge github --token-env FLAI_GITHUB_TOKEN  # optional: read it from another variable
flai serve forge                                       # the variable, and whether it is set here
flai forge check                                       # in the project: can the token read and push to origin's repository?
```

- **The token** needs read and push access to the repository, and to open and update pull requests: `contents: write` and `pull requests: write` for a fine-grained token, the `repo` scope for a classic one.
- **Where it lives.** In the variable `forges.github.token_env` names in your flai configuration, `GITHUB_TOKEN` when unset ([settings](settings.md#flai-configuration)). flai reads it only when it calls the forge and never writes it anywhere. Export it where `flai host` is started, as a provider's key ([Starting an agent](#starting-an-agent-when-a-story-becomes-ready)): `flai serve` reads its own environment, so a variable set after the host started is not seen until the host starts again from an environment that has it.
- **Check it** with `flai forge check` in the project before you switch the mode. It names the repository and the variable, says `read` and `push`, and exits 1 with the reason and the fix when the token cannot do both.

### The forge host action: pull requests on the move to review (S-0393)

Under `acceptance.mode: pull-request`, the `forge` host action has `flai serve` push each story in review and open its pull request ([ADR-0166](../../design/adrs/0166-under-pull-request-acceptance-flai-serve-pushes-a-story-s-branch-and-opens-or.md)). It is off by default. Turn it on per project, in a shell on the host or from the dashboard's Settings page while `settings` is on:

```bash
flai forge check               # in the project: can the token read and push?
flai serve enable forge        # for the project in the working directory; --all-projects for every project
flai forge status S-0042       # what flai did for a story, and why nothing was pushed
flai forge push S-0042         # push one story and open its pull request now, on your word
flai serve disable forge       # nothing is pushed or opened again
```

**What turning it on lets `flai serve` do.** Once a minute, for each story in review, it does this on the host, as you:

- **Push the story's branch.** It pushes `story/S-nnnn` to `origin` with your git credentials when origin's branch is missing or is not the local head. Your credentials need push access to `origin`.
- **Open or update one pull request.** It opens one against the main branch, titled `[S-nnnn] <title>`, with the forge token from the variable `flai serve forge` names ([above](#a-forge-token-for-pull-request-acceptance-s-0392)). When the branch has one already, it updates its title, body, and base. The body comes from the project's `.github/pull_request_template.md` ([the users guide](../users/flai.md#the-pull-request-on-the-move-to-review)).
- **Force one kind of branch, with a lease.** After `flai stream sync` rebases a story branch it pushed, it pushes that branch with `--force-with-lease` on the head it last pushed. The lease refuses the push if anyone else pushed to the branch since. It never forces the main branch or any other branch. This is the one exception to never force pushing in `design/conventions/git.md`.
- **Read checks and reviews back, and send a story back.** After the push, it reads the pull request's required checks and its reviews with the same token ([ADR-0167](../../design/adrs/0167-flai-serve-reads-each-pull-request-s-required-checks-and-reviews-into-kept.md)). When a required check fails, or a reviewer requests changes, it opens one thread on the story, moves the story back to in-progress by `flai`, and, with the `agent` action on, starts the story's agent again, unless its agent runs elsewhere (harness none). The agent fixes the branch and moves the story to review, and the next look pushes the fix. The users guide has the details ([Checks, reviews, and the send back](../users/flai.md#checks-reviews-and-the-send-back)).

With it off, or with the mode `local`, nothing is pushed and nothing is opened. `flai forge push S-nnnn` still pushes a story on your word.

**Agents never get the token.** Every agent `flai serve` starts runs without the token's variable in its environment: story agents, their sub-agents, the planner, the orchestrator, the analyzer, and the curator. It removes each forge's default variable, such as `GITHUB_TOKEN`, and any you named with `flai serve forge`, whatever the project's mode. `flai guard` refuses `flai forge push` to every agent. It refuses `flai serve forge` with `--token-env` or `--reset`, and `flai serve enable` and `disable`, too, so no agent changes which variable holds the token or turns the action on ([ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)). An agent moves its story to review and leaves the push to `flai serve`.

**What it keeps.** `.flai-cache/forge/S-nnnn.json` in the project's main checkout records what flai last did for each story: the outcome and its reason, the local and remote heads, the head it last pushed, which the next lease names, and the pull request's number and URL. It never holds the token. `flai forge status` reads it. `.flai-cache/forge/status/S-nnnn.json` beside it keeps the pull request as `flai serve` last read it: its checks, its reviews, each change with its time, and each send back with its thread. `flai show`, the agents' `item_get`, and the dashboard read it, never the forge. Its pushes, its requests, each send back, and the first time it sees each failure are in the journal under the action `forge`, method `serve.forge`.

**When it fails.** A push or a request that fails opens one thread on the story, by `flai serve`, naming the reason and what clears it. Typical reasons are an unset token, a token the forge refuses, a push origin refuses, someone else's commits on the branch, or the forge being down. A changed reason adds an entry to the same thread. `flai serve` tries again at its next look and resolves the thread once the push and the request succeed, or once the story leaves review. `flai forge status S-nnnn` says why nothing was pushed: the mode, the host action, the token, or the failure.

**Understand what enabling it means.** The story branches in review reach the remote with your credentials, and anyone who can move a story to review, an agent included, decides what is pushed there. Accepting a story then merges its code into the remote's main branch; the acceptance commit and the archive reach it only when you publish.

`flai serve checks` names commands the host runs on a story in review ([the checks host action](#the-checks-host-action-s-0082)). They are not the forge's checks.

### Local or pull-request acceptance (S-0397)

A project chooses how a story is accepted in `system-flow.yaml`: `acceptance.mode` is `local`, the default, or `pull-request`, and `acceptance.merge_method` is `merge`, the default, `squash`, or `rebase`. Under `pull-request`, `flai accept` merges the story's pull request on the forge by that method ([ADR-0170](../../design/adrs/0170-under-pull-request-acceptance-flai-accept-merges-the-story-s-pull-request-on.md)).

| | `local` | `pull-request` |
|---|---|---|
| The move to review | Nothing reaches the remote | `flai serve` pushes the branch and opens its pull request |
| What acceptance waits for | The workflow's rules | Those, and the pull request's required checks and reviews |
| The merge | In your clone: rebase, then fast-forward | On the forge, by `merge_method`; `story/S-nnnn` is deleted on `origin` and your main is brought up to `origin`'s |
| What it needs | Nothing on the host | The token where `flai serve` runs, and the `forge` host action on |
| The story's code on `origin`'s main | When you publish | At the acceptance |
| The acceptance commit and the archive on `origin` | When you publish | When you publish |

**The token.** It is read from `GITHUB_TOKEN`, or from the variable `flai serve forge github --token-env <NAME>` names ([above](#a-forge-token-for-pull-request-acceptance-s-0392)). The merge needs it as the pull request does. In a shell where it is set, `flai accept` merges with it. Agents never hold it, so an agent's or the orchestrator's `flai accept` asks `flai serve` to merge and waits up to 5 minutes for the answer. Their acceptances go through only while `flai serve` runs with the token. The dashboard's acceptance runs in `flai serve` and merges there.

**The host action.** The merge is behind the `forge` host action (`flai serve enable forge`). While it is off, every acceptance under `pull-request` is refused, from the shell, the dashboard, and the orchestrator, and the refusal names the action.

**Unpublished code blocks the merge.** `flai accept` refuses while your main branch has commits not on `origin`'s main that change paths outside `wip/`, and names them. No pull request carried them. Publish them, or move them onto a story's branch.

**A protected main branch.** A main branch that takes changes only through pull requests is what `pull-request` is for: the story's code reaches it through the forge's merge. The acceptance commit and the archive are direct commits on your main, and reach `origin` only when you publish with `flai release --pending`, which pushes the branch. A main branch that refuses every direct push refuses that publish too. That is open: TH-0464 raised it, and a later epic is to settle it. Until it is settled, the account you publish with needs leave to push to main, such as a bypass in the branch's rules.

**Switching from `local` to `pull-request`:**

1. Export the token where `flai host` starts, and start the host again. `flai serve forge` says whether the variable is set, and `flai forge check` in the project whether the token can read and push.
2. Set the mode and the method, and commit `system-flow.yaml`: `flai manifest set acceptance.mode=pull-request acceptance.merge_method=squash`.
3. Bring `origin`'s main up to yours outside `wip/`: `git fetch`, `flai release --pending` for what is pending, then `git push origin main` for the rest. `git log origin/main..main -- . ':(exclude)wip'` then prints nothing.
4. Turn on the host action: `flai serve enable forge`. Within a minute `flai serve` pushes each story in review and opens its pull request.
5. Check a story in review: `flai forge status S-nnnn`, then `flai accept S-nnnn --dry-run`, which says `would merge pull request #<n> through the remote by squash`.
6. Protect main on the forge if you want to, knowing what that means for publishing (above).

**Switching back to `local`:**

1. Lift any rule that refuses direct pushes to main: under `local`, the story's code reaches `origin` only when you publish.
2. Set the mode and commit `system-flow.yaml`: `flai manifest set acceptance.mode=local`.
3. Turn off the host action if nothing else needs it: `flai serve disable forge`.
4. flai no longer reads or merges the open pull requests. Accept their stories here, then close the pull requests on the forge.
5. Check a story in review: `flai accept S-nnnn --dry-run` says nothing of the remote.

### The merge-queue host action: stories in review verified as one batch (S-0399)

The merge queue verifies the stories in review together, once, on the host, rather than one by one in an agent's turn, and lands those that pass ([ADR-0173](../../design/adrs/0173-a-merge-queue-in-flai-serve-with-no-model-runs-behind-the-merge-queue-host.md), [ADR-0176](../../design/adrs/0176-the-merge-queue-lands-each-story-of-a-passing-batch-through-flai-accept-batch.md)). With the `merge-queue` host action on, `flai serve` runs it for the project, with no model. It is off by default. Turn it on per project, in a shell on the host or from the dashboard's Settings page while `settings` is on:

```bash
flai manifest set orchestration.permissions.accept_reviews=true   # the queue runs only while this is on
flai serve enable merge-queue     # for the project in the working directory; --all-projects for every project
flai queue                        # what the queue would batch, the batch, its step, and its result
flai serve disable merge-queue    # no batch starts again
```

**What it needs.** The action on, `orchestration.permissions.accept_reviews` on, and `acceptance.mode: local`, all three. With the `orchestrate` action on too, `accept_reviews` also lets the orchestrator accept stories in review itself ([above](#the-orchestrate-host-action-the-orchestrator-s-0218)). While the permission is off, the mode is `pull-request`, or the queue is held, no batch starts. `flai serve` then logs `merge queue not run` once, with the reason: `accept_reviews_off`, `pull_request`, `held`, or `unreadable`.

**Local acceptance only.** Under `acceptance.mode: pull-request` the queue does not run. The forge's required checks gate each story, and a batch rebases each one, so every landing would stop. `flai queue add` refuses every story there and says the queue runs under local acceptance only. `flai queue`, `flai board`, and the dashboard say the queue does not run.

**Enqueueing.** A story enters the queue only when someone enqueues it. Eligibility alone enqueues nothing. `flai queue add S-nnnn` in a shell, or **Enqueue** on the story's review page, enqueues a story in review that is eligible ([The merge queue](../users/flai.md#the-merge-queue) says what that takes). It refuses any other story and names each reason. `flai queue remove S-nnnn`, or **Dequeue**, takes it out. The dashboard's writes need the action on, and are made as the project's `owner`.

**Holding it.** `flai queue hold`, or the **Hold** switch on the board's merge queue panel, holds the queue: no new batch starts, and a verified batch is neither landed nor bisected. A batch under verification when you hold it finishes, and is landed or bisected as it finishes. The enqueued stories keep their places. `flai queue resume`, or the switch again, lets it build batches again. Who held it and when is recorded, and `flai queue` and the panel show it.

**What runs on the host.** `flai serve` looks at the queue every 30 seconds, and at once when the project's work items or threads change. It takes up to `merge_queue.batch_max` eligible enqueued stories, 4 unless set, in the order they were enqueued ([settings](settings.md#project-manifest)). With fewer, it waits for the batch to fill, so that stories enqueued close together share one verification ([ADR-0226](../../design/adrs/0226-the-merge-queue-waits-merge-queue-coalesce-3-minutes-by-default-from-the.md)). The window opens when the earliest of them was enqueued and lasts `merge_queue.coalesce`, 3 minutes unless set; the batch is built within 30 seconds of its end, or at once when `merge_queue.batch_max` stories are enqueued. A story left enqueued after a batch was dropped or landed keeps when it was enqueued, so it opens no new window. Set the key with `flai manifest set merge_queue.coalesce=90s`; `0` builds each batch at once. `flai queue` says until when the batch fills, and the board's merge queue panel shows it. It builds one batch:

- in a worktree of its own, `.flai-cache/worktrees/merge-queue`, on a branch `merge-queue/<id>` from the main branch's head;
- with a copy of each story's verified head rebased onto the one before. The stories' own branches and worktrees never move;
- leaving out a story whose rebase stops. Its outcome is `left_out`, naming the paths in conflict. It stays enqueued, and is not taken again until main or its branch moves.

It then verifies the batch once, in `flai serve`'s process, with the tiers `flai verify` selects for the paths the batch changes against main, of them those of the suites your workflow file's `verify_at.batch` lists ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §6). It reads the main checkout's `design/workflows/board.md` when it builds the batch, not the batch's, so no story in the batch changes what the batch runs. With no file, or a file that gives none of `verify`, `runs`, and `verify_at`, it runs every suite, as before. A file that gives one of those keys but no `verify_at.batch` names no suite for the batch, and the batch runs no tier ([Suites a step needs and runs](../../design/system/workflow.md#suites-a-step-needs-and-runs-adr-0312)). Each bisection step runs the suites its batch recorded. One batch runs per project at a time. A story's own `flai verify` result is not changed. When `flai serve` stops mid-batch, the batch is stopped, and the next run builds it again.

**What it changes in a close-out.** While the queue can batch, with the action on, `orchestration.permissions.accept_reviews` on, and acceptance local, `flai verify`, and so a story's close-out, leaves each tier the manifest marks `queue: true` to the batch, which runs it, and lists it as `queued` ([ADR-0174](../../design/adrs/0174-while-the-merge-queue-can-batch-flai-verify-and-the-close-out-leave-the-test.md)). Once the project's workflow file names suites, it does so only for a `queue` tier that gives `when`, and leaves to the batch the suites the file's move to review leaves out ([ADR-0323](../../design/adrs/0323-a-tier-s-queue-and-when-are-read-as-the-workflow-file-s-suites-a-suite-all-of.md)). Once a transition's `verify` in the file gives `when`, flai ignores `queue` and `when` on every tier, and leaves to the batch a suite that `when` names for a story its patterns do not match ([ADR-0359](../../design/adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md)). `flai verify` reads the action from the configuration it runs with, so a flai run with a configuration of its own sees it only when that configuration turns it on.

**What it changes in your acceptance.** While the queue batches and is not held, your acceptance of a story in review, from `flai accept`, `flai move S-nnnn done`, or the board, enqueues the story and lands nothing ([ADR-0225](../../design/adrs/0225-while-the-merge-queue-batches-and-is-not-held-the-operator-s-acceptance-of-a.md)). The queue lands it as you once its batch passes, and your acceptance never drops a batch under way. So stories land only through the queue. To land a story by hand, hold the queue first, or accept it in a shell with `--without-queue-tiers`. A story you land by hand has not run the queue's tiers, so that landing is refused until the story's last `flai verify` ran them at its branch's head ([ADR-0221](../../design/adrs/0221-while-the-merge-queue-can-batch-a-hand-acceptance-is-refused-until-the-queue.md)). The refusal, `queue_tiers`, names the tiers. Run `flai verify S-nnnn --all`, which reuses the tiers the close-out passed and runs only those, or resume the queue and accept again. To land it without them, as for a documentation-only story, accept it in a shell with `--without-queue-tiers`; the story's Notes record which tiers did not run, who accepted, and when. The board and the dashboard have no such override ([Accepting by hand while the queue batches](../users/flai.md#accepting-by-hand-while-the-queue-batches)). Only the tiers of the suites the acceptance needs hold a story, here and in `verify_behind_main`: those the `verify` of the transition with the `accept` effect lists in your workflow file, every suite on the baseline ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §3). With a list, a story whose last `flai verify` did not run a listed suite is refused as `verify_suites`, and the queue holds it under the same reason. Run `flai verify S-nnnn --job` to clear it ([What the acceptance's gates read](../../design/system/workflow.md#what-the-acceptances-gates-read-s-0808)).

**Understand what enabling it means.** The batch runs the project's test commands on your machine, as you. Each command is the one in the batch's `system-flow.yaml`, so a story's branch, which its agent can change, decides what runs. Whoever holds the dashboard token can enqueue and dequeue a story in review and hold the queue, and so start a batch run. A batch that passes is merged into your main branch and committed with no one in between, so enqueueing a story is agreeing that it lands once its batch passes. While the queue batches, the board's accept enqueues too.

**Where to look.** The state is `.flai-cache/merge-queue/state.json` in the project's main checkout, on this host only, like `flai verify`'s results. It holds the stories enqueued, with who and when; your hold, and the preflight's with its findings and thread; the batch, with its step, its `suites`, `["all"]`, the list, or `[]` for none, its result, and the story its landing waits on main at; and each story's last outcome. The step is `building`, `rebasing S-nnnn`, `verifying`, `verifying <tier>`, `verified`, or `failed`, then `bisecting 2 of 4`, `bisecting 2 of 4, verifying <tier>`, `bisected`, or `landing S-nnnn`. The result says whether the batch passed, or the tier it stopped at and why, with that tier's findings in full and `log`, the folder of its tiers' whole output. Each tier the batch, or a step of its bisection, runs writes its output to `<tier>.log` in `.flai-cache/merge-queue/batches/<id>/`, the steps in `step-<n>/` below it (S-0457); the folders outlive the batch's worktree, and the queue keeps the newest 20 batches' folders. `flai queue` and the board's panel show all of it. `serve.log` has each batch run, its failures, each reason the queue does not run, and what each look landed, sent back, or dropped. The dashboard's writes are in `flai serve journal` under the action `merge-queue`, and so is each story the queue lands or sends back and each batch it drops, by `flai serve`, with each preflight hold and its clearing, each landing that waits on main, and its landing again.

**What it lands.** Once a batch passes, `flai serve` accepts each of its stories in queue order with `flai accept <story> --by <who enqueued it> --batch <id>`, run with its own flai in the main checkout. Each is an ordinary acceptance: merge, done, archive, commit. A story the orchestrator enqueued is accepted as the orchestrator. Nothing is published: publish as before.

**When your checkout has uncommitted files.** The landing goes ahead while your main checkout has uncommitted files outside `wip/`, and leaves them as they are: they are not linted or committed, and the acceptance commit holds only the acceptance ([ADR-0178](../../design/adrs/0178-the-merge-queue-lands-each-story-in-the-main-checkout-with-git-s-own-check.md)). The merge moves main and your checkout's files together, so your checkout is never left behind main and there is nothing to catch up. A story whose change would overwrite one of your uncommitted or untracked files is held back instead. It is not batched while the files are dirty, and a landing that finds such a file holds that story back and lands the rest. The story stays enqueued. You see it:

- in `flai queue`, as the reason `dirty_main` under the story, and in the batch a landing held it back from, as `held back: S-nnnn, by the main checkout's uncommitted <files>; free it: git stash push -- <files>`;
- in `flai board`, as `held back: S-nnnn by the main checkout's uncommitted <files>; free it: <command>` under the review column;
- on the board's merge queue panel, in a **Held back** section with the files and the command, which **Copy** puts on your clipboard, and as `held back` on the story in the batch.

To free it, commit the files, or set them aside with the command shown, `git stash push -- <files>`. The next batch takes the story once the files are clean. `serve.log` has `merge queue story held back` for each.

**What it does with a red batch.** It bisects the batch to the first story it fails with: it verifies main with the batch's first stories and halves again. `flai queue` and the board's panel show each step. The stories before the failing one land. Those after it stay enqueued. The failing story goes back to in-progress, by `flai`, with a thread by `flai serve` titled `Merge queue batch <id> fails with S-nnnn at <tier>`, which says what failed and at which commit: it quotes the failing tier's findings in full and names the folder under `.flai-cache/merge-queue/batches/` that holds each tier's whole output. With the `agent` action on, `flai serve` starts the story's agent again for the thread, unless its agent runs elsewhere (harness none). You need do nothing but read it. Once the story is back in review at a new commit, `flai serve` resolves the thread, and the story can be enqueued again.

**When main moves.** A commit to main while a verified batch waits, such as your landing of a story by hand, drops the batch. The next look builds it again from the new main. Landing a story by hand also takes it out of the queue.

**When your main checkout holds the queue.** Before it builds a batch, the queue runs the landing's preflight on your main checkout: the landing's lint over the uncommitted files a landing commits, after its fix, and `flai check`'s errors ([ADR-0234](../../design/adrs/0234-before-it-builds-a-batch-the-merge-queue-runs-the-landing-s-preflight-on-the.md)). It changes none of your files. On a finding, such as an uncommitted task note with a broken link, the queue holds itself: it builds no batch and runs no tier. `flai serve` opens one thread to you on `system-flow.yaml`, `The merge queue is held: the main checkout has files a landing would fail on`, naming each file, line, and rule. `flai queue` and the board's merge queue panel show the hold, its findings, and the thread, and the journal records it once. The **Hold** switch and `flai queue resume` do not clear it. To clear it, fix the named files in the main checkout, or commit or discard them. The queue goes on by itself: it looks again as the files change and as main's head moves, and the look that finds main clean resolves the thread and builds the batch ([When the main checkout holds the queue](../users/flai.md#when-the-main-checkout-holds-the-queue)).

**When the hold names the installed flai.** The installed flai can be older than main's flai sources and report files that are right. Then the preflight checks main again with the manifest's `flai.command`, a flai built from main, and holds only on what that finds ([ADR-0311](../../design/adrs/0311-the-merge-queue-s-preflight-checks-main-again-with-a-flai-built-from-main-when.md)). When that cannot settle it, the thread and `flai queue` say the findings may be the installed flai's rather than the files'. They name the installed flai's version and commit, how many of main's flai commits it lacks, the newest flai release, and why the second check did not settle it.

1. Leave the named files as they are, unless you see they are wrong.
2. Publish the release: `flai release --pending`.
3. Install it: `flai host upgrade`.
4. The first look after the install that finds main clean clears the hold and resolves the thread.

A hold that names no such cause is a hold on the files: fix them, or commit or discard them, as above.

**When a landing fails.** A landing `flai accept` refuses runs the preflight. When it finds something in your main checkout, the batch is kept and nothing lands: `flai queue` shows `landing waits on main at S-nnnn`, the queue holds itself as above, and you get the same thread. Fix the named files, or commit or discard them. Once a look finds main clean, the landing goes on from the commits the batch verified, with no tier run, and the journal says the batch landed again without a new verification. When the preflight finds nothing, the failure is the stories', and the batch is dropped: `serve.log` has `merge queue batch dropped` with `flai accept`'s last lines, and the next look builds a batch again from the stories not landed. While that cause stays, each look builds, verifies, and drops the batch again. Fix what the log names, or hold the queue until you have. A commit to main while the landing waits moves main, so it drops the batch, as under **When main moves** above: fixing or discarding the files keeps the batch, and committing them costs a new verification.

### Starting an agent when a story becomes ready

`flai serve` can start an agent for each story that becomes ready, so that a move to ready on the board starts work with no one at a keyboard. Each story names its agent: a harness, a model, and options (`flai agent set` gives new stories a default; `flai edit` or the dashboard changes one story's). flai starts a harness it knows through its adapter, with the program and the arguments you set for it on this host. It is a host action, off until you enable it ([ADR-0038](../../design/adrs/0038-flai-serve-starts-a-story-s-own-agent-through-an-adapter-with-what-the-operator.md)).

Every story has an agent to start ([ADR-0261](../../design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)). The first of these that names a harness wins:

1. the story's own agent;
2. the project's default, `agent` in `system-flow.yaml`, which the template ships as `harness: claude-code`;
3. the command you set for the project on this host, run on the `command` harness;
4. flai's built-in default, `claude-code` with no model, so Claude Code runs its own default model.

So a new project starts a story's agent once you enable the action, provided `claude` is on `PATH` or you set the `claude-code` program.

The host's settings below, the command, the agent's name, and each harness's program, arguments, and provider, are kept per project. They are `agent.projects` in `~/.flai/config.json`, by the project's main checkout. `flai serve agent set`, `clear`, and `harness` write the project in the working directory, or `--project <root>`. With `--all-projects` they write the host-wide values, which every project with none of its own reads. Setting one for one project changes no other. `agent.auto_restarts` stays host-wide ([settings](settings.md#flai-configuration)).

```bash
flai serve enable agent        # for this project; --all-projects for every project
flai serve agent harness       # each harness: the program and what its agent may do here
flai serve agent harness claude-code --program /opt/claude/bin/claude   # this project's; --all-projects for every project's
flai serve agent harness claude-code -- --permission-mode acceptEdits --allowedTools Bash,Monitor,mcp__flai
flai serve agent harness claude-code --outside ~/src/kluster --outside /tmp/scratch   # folders outside the project its agents may read and write
flai serve agent harness claude-code --outside ""   # no outside folders
flai serve agent harness claude-code --reset
flai serve agent harness container --login ~/.claude   # an agent in a container: your Claude login, mounted read-only
flai serve agent harness "Claude Code (Default)" --api anthropic-messages --base-url http://127.0.0.1:4000 --key-env LITELLM_API_KEY   # its agents' model calls go to a gateway
flai serve agent set --name builder -- /home/me/bin/start-agent {story} --model {model}
flai serve agent show          # each value, and whether it is this project's or every project's
flai serve journal             # every start and every failure
flai serve disable agent
```

**Understand what enabling it means.** Whoever can move a story to ready starts an agent on your machine, as you: you at the board, an agent with `flai move`, and anyone who holds the dashboard token. So can whoever can edit a story, because a story chooses its harness and its model. A compromised dashboard container could do both. What a story cannot choose is what runs or what the agent may do.

- **Harnesses.** `claude-code` runs `claude -p` headless, in the project's directory, with a prompt that tells it to work that story, and only that story, to review the way the project's conventions say. It gets the story's `--model` and flai's MCP server (this flai's `flai mcp --agent <name>`, so that the agent's name reaches the server whatever `FLAI_AGENT` your Claude Code settings put in its environment), and no other MCP server unless you add one with `--mcp-config` in its arguments. The only options a story may give it are `effort` (low, medium, high, xhigh, max), `max_budget_usd`, and `fallback_model`, and each is checked. Anything else refuses the start, and the story's card says why. By default an agent may edit files in the project, run any shell command (git, flai, your tests), wait on a shell command with Monitor, and use flai's tools: `--permission-mode acceptEdits --allowedTools Bash,Monitor,mcp__flai`. Monitor runs a shell command as Bash does, so it adds nothing Bash does not ([ADR-0289](../../design/adrs/0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md)). If you set your own `--allowedTools`, you keep it, and Monitor joins only the default. `flai serve agent harness claude-code -- ...` replaces those arguments, and `--program` names the binary. Both are stored in your flai configuration, for the project under `agent.projects` or for every project in `agent.harnesses` with `--all-projects`, in `~/.flai/config.json`, which `flai config set` does not reach. The prompt also tells the agent to hand search, and the review of a large diff against the criteria, to the sub-agents the template defines in `.claude/agents/` (an explorer and a verifier), which the session loads from the project as it loads `.claude/settings.json`; there the template runs `flai guard` before every shell command and flai tool call, which refuses a sub-agent's writes to work items, threads, and history ([Sub-agents](../users/flai.md#sub-agents)). The agent runs the close-out before review itself, which runs `flai verify` ([Verify a story before review](../users/flai.md#verify-a-story-before-review)). The prompt tells the agent to wait for each sub-agent by launching it in the foreground (the Agent tool's `run_in_background` set to false, a layer's in one message), so that its result comes back however long it runs, and never to end its turn with one in the background: Claude Code ends a headless agent ten minutes after its turn ends, sub-agent and all, and the story stays in progress with no agent (I-0084 stays open for whether `flai serve` should start it again). The template also runs `flai guard` as each sub-agent starts and stops, and it refuses a story's agent `wait_for_events` while a sub-agent of its session runs and no thread on its story is open, since that wait cannot see a sub-agent finish (S-0285, [ADR-0092](../../design/adrs/0092-a-story-s-agent-waits-for-a-sub-agent-by-launching-it-in-the-foreground-and.md)). It also tells the agent to make independent edits and commands in one turn rather than one call a turn, and to take a task it has just written through ready to in-progress in one command; the template's `git.md` tells it to show a new test fails without its change from a scratch copy of the main branch's files, never with `git stash`, which every worktree on the host shares. Edit or remove those files to change what sub-agents may do. The hook passes on only the guard's refusals, so with no `flai` on `PATH`, or one older than the guard, every call goes through without a word. Beside `claude-code` and `command`, a story may name `opencode` ([Harnesses](#harnesses)), `container` (**In a container**, below), or `none`, which no harness starts (**An agent that runs elsewhere**, below).
- **Folders outside the project** (S-0701, [ADR-0289](../../design/adrs/0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md)). By default an agent reaches nothing outside the project but through Bash: Claude Code refuses its Read, Grep, Glob, and Write there, and its sub-agents' too. A story that reads another repository, or keeps scratch files in `/tmp`, needs a folder granted. You grant it on this host, never a story: `flai serve agent harness <name> --outside <dir>`. Repeat `--outside` once per folder. The folders you give replace the list. `--outside ""` clears it, and so does `--reset`. Every harness takes it, and it is kept per project, or for every project with `--all-projects`, as `outside` beside the harness's other settings ([settings](settings.md#flai-configuration)).

  | What | Effect |
  |------|--------|
  | Accepted | An existing folder, given absolute or under `~/`, kept absolute; a folder given twice is kept once |
  | Refused | Your home folder itself; `~/.flai`, any folder under it, and any folder that holds it; any folder that holds the project, or that the project holds (with `--all-projects`, every project this host knows) |
  | `claude-code` | Passes each folder as `--add-dir`, after flai's permission handler and before your arguments; a sub-agent the session starts inherits them |
  | `container` | Mounts each folder read-write at its own path, and the inner `claude` gets each as `--add-dir` (**In a container**, below) |
  | `opencode`, `command` | Take the setting, but do not act on it: their agents reach no more than before |
  | Who gets them | Every agent of the project on that harness: a story's agent, the planner, the orchestrator, the analyzer, the curator, each role the project defines, and their sub-agents |
  | Start prompt | A story's prompt names the granted folders, or says none are granted, and tells the agent to do work on any other outside path itself, with Bash, keeping its files under the worktree's git-ignored `bin/<story>/` |

  A granted folder is open to every one of those agents for reading and writing, so grant only what their work needs. `flai serve agent harness`, `flai serve agent show --json`, and `flai serve settings` show the folders. `flai guard` treats `--outside` as a write of the host configuration, so no agent can set it.
- **In a container** (S-0508). `container` runs a story's agent in a Docker container from the agent images, with the inner harness its `config.inner` names, `claude-code` by default. It mounts the story's worktree and its cache folder, `.flai-cache/agents/<story>`, read-write, the main checkout's `.git`, `wip/`, and `system-flow.yaml` read-only, the story's registration under `.git/worktrees` and the main checkout's `.flai-cache/verify` read-write, each outside folder you grant it with `flai serve agent harness container --outside` read-write at its own path, which the inner `claude` gets as `--add-dir` (**Folders outside the project**, above), and your Claude login folder read-only; never the Docker socket, your home, `~/.flai`, or the rest of the main checkout, and it refuses an outside folder that is or holds one of them, or lies under the main checkout or `~/.flai` ([the container runbook](runbooks/agent-container.md#outside-folders)). The container runs as you and gets its variables by name, never their values in the command line. A Claude Code version in the image with no record in `claude-checks.json` is checked against `permission_prompt` inside the image, beside the start (S-0618, [the user guide](../users/flai.md#writes-to-protected-paths)). You set three things on this host, with `flai serve agent harness container`: `--login`, the folder holding your Claude login, such as `~/.claude`, which a `claude-code` agent cannot start without; `--image <inner>=<image>`, `flai-agent-claude-code:local` unless set, an image of your own when set, which flai never pulls, builds, or judges; and `--network`, Docker's default bridge unless set. Their keys are in the [settings index](settings.md#flai-configuration). `flai serve agent show` and `flai serve settings` show them. A project may name its own image, built over the harness's with the tools its test tiers need: a Dockerfile under `agent.image.layer` in its `system-flow.yaml` ([settings](settings.md#project-manifest)). Its image is `flai-agent-<key>-claude-code:local`. flai builds it in any project (S-0745): `flai image ensure` after the harness images, when it is missing or stale, and `flai image build --layer` alone, over the harness image already on this host, with `BASE` set to the harness image and each of `agent.image.args` as a build argument; an `ARG` the manifest does not name keeps its Dockerfile default ([the container runbook](runbooks/agent-container.md#build)). For that project's agents it wins over `--image`. `flai check` warns `agent.image` when the Dockerfile is missing or `agent.image.args` names an argument no `ARG` of it declares, and, without failing `--strict`, when its image is not built or `docker` cannot be asked. This repository's carries Go, golangci-lint, ShellCheck, pnpm, and, for the smoke tier's install test, curl, openssl, GoReleaser, and procps-ng's `ps`, about 1.75 GB; `scripts/agent-image.sh --check` checks a build of it by running the smoke tier inside it (S-0672) ([docker.md](../../design/tech/docker.md)). It is built on your machine only, unstamped and unsigned, so what it holds is the project's to trust. **Where the images come from** (E-0036, [ADR-0295](../../design/adrs/0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md)). flai makes them in any project. A released flai pulls `flai-agent-bedrock` and `flai-agent-claude-code` by the digests its release's signed lists name. When the pull fails, it builds them on this host from the Dockerfiles it carries. Labels tie each image to what it was built from: `dev.system-flow.flai`, the flai inside; `dev.system-flow.recipe`, its Dockerfile, target, and build arguments; and `dev.system-flow.base`, the image under it. An image whose labels differ from what flai would build now is stale, and `flai image status` says so. `flai serve`'s image job makes a missing or stale image before a start that needs it, and holds the start until it ends. `flai serve agent image auto off --project <root>` turns the job off; such a start then refuses, naming `flai image ensure`. `flai serve agent image command --project <root> -- <program> [args...]` names a build command of yours, which runs in place of the pull and the build; flai judges its images after ([the container runbook](runbooks/agent-container.md#your-own-images)). In system-flow's repository that command is `scripts/agent-image.sh`, and `make agent-images` runs it by hand ([In this repository](runbooks/agent-container.md#in-this-repository)). A start is refused, saying what to do, when `docker` is not on `PATH`, the image is not on this host, or no login is set. The agent reaches the project's MCP server over HTTP as `host.docker.internal`. A start made while that server is coming up, as after `flai host` restarts `flai serve` for an upgrade, waits for it, up to two minutes, and then fails, naming `flai mcp start`. On a native Docker engine the server's default `mcp.bind`, `auto`, listens on the network's gateway beside `127.0.0.1`, so you set nothing; after a switch between Docker Desktop and a native engine run `flai host restart mcp` ([MCP over HTTP](#mcp-over-http)). Git in the container reads the main checkout's `.git` read-only and does not commit; the host commits (ADR-0246). A layer's tools let `flai test` run there (S-0510).

  **What runs inside, and what still runs on your machine** (S-0628, [ADR-0274](../../design/adrs/0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)). The story's worktree is the container's to write, so flai runs nothing from it on your machine for such a story:

  | What | Where it runs |
  |------|---------------|
  | The agent, its shell, and its `flai test` | the agent's container |
  | The close-out job's `flai verify --record-issues`, with the worktree's scripts and the tiers they select | a container of its own, `flai-closeout-<story>-<stamp>`, from the same image, with the story's mounts and no login, cache folder, MCP variable, or key |
  | The close-out's commit, sync check, and sync | your machine, through git and `flai serve`'s own flai, with the main checkout's hooks only and no fsmonitor |
  | The operator's checks of the story ([The checks host action](#the-checks-host-action-s-0082)) | a container each, `flai-check-<story>-<stamp>-<n>` |

  When `docker` or the image is missing, the close-out fails and each check fails, naming the fix, and nothing runs on your machine in their place. When the worktree's `.git` file or its registration's `commondir` no longer points at your main checkout, the close-out is refused, naming `git worktree repair`: only the container could have changed them, so look at what it wrote first. What still runs a container story's code on your machine, by design: the merge queue's batch tiers and an acceptance's `fix_command`, in the main checkout after an acceptance decision, and `flai test` and `flai verify` when you run them by hand, the review page's test run among them. The planner, the orchestrator, the analyzer, and the curator can run on it too, with other mounts ([Strategic agents in a container](#strategic-agents-in-a-container-s-0509)). What it mounts, what it is passed, and every refusal are in [the user guide](../users/flai.md#in-a-container-the-container-harness); the [install runbook](runbooks/install.md#agents-in-containers) sets it up.
- **Your command.** A story that names `command`, or that names no harness in a project whose default names none, is started with the argument list you set with `flai serve agent set -- ...`, the project's or every project's. It is run as it stands, never through a shell. `{story}`, `{root}`, `{model}`, and `{harness}` in an argument are replaced, and the story's options are in `FLAI_AGENT_CONFIG` as a JSON object. With no command set, a story that names no harness starts on the built-in `claude-code`. One that names `command` is refused, and the refusal names the dashboard's Harnesses page, `/settings/harnesses`, which the board links, and `flai serve agent set`. A harness flai cannot start is refused naming the Agents page, `/settings/agents`, and `flai agent set --harness`.
- **An agent that runs elsewhere** ([ADR-0242](../../design/adrs/0242-a-story-s-agent-whose-harness-is-none-runs-elsewhere-and-flai-serve-starts.md)). A story whose harness is `none` says that its agent runs elsewhere, by hand or in a container you start yourself, and `flai serve` starts nothing for it: not when it enters ready, not as an automatic restart, not on a resume after an answer, and not when a pull request's checks or reviews, the merge queue, or the orchestrator's acceptance sends it back. `none` is no adapter. Set it with `flai edit <story> --harness none`, or `flai agent set --harness none` for every new story, and start its agent yourself with `flai story start <story>`.
- **The environment** is flai serve's, without `FLAI_HOST_URL`, `FLAI_HOST_TOKEN`, and `FLAI_CONFIG`: the agent cannot reach your flai host, and the flai it runs reads its own configuration (`~/.flai/config.json`, or what the agent's command sets), not the one flai serve was given. `flai guard` refuses the agent and its sub-agents the commands that would write that file: the `flai serve` sub-commands that change a host setting or turn a host action on or off, `flai config set`, and `flai template use` ([ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)). It carries `FLAI_AGENT` (your `--name`, default `agent`, and the story: `agent-S-0104`), `FLAI_STORY`, `FLAI_SESSION`, and `FLAI_STARTED_BY=flai-serve`, with `FLAI_MODEL` and `FLAI_HARNESS` for your command. Each agent has a name of its own, so its inbox and its place in `wait_for_work` are its own. The story's ID is flai's own reading of the project's files, checked to be a story's ID. Nothing the dashboard sends becomes part of a command.
- **A harness's provider** is where its agents' model calls go: a gateway such as a LiteLLM proxy or OpenRouter, which any harness may carry ([ADR-0369](../../design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)). Set it with `flai serve agent harness <name> --api <api> --base-url <url> --key-env <variable>`, and `--spend-key-env` and `--model alias=name` where you need them; `""` clears a field. Choosing the harness is the whole choice of where an agent's calls go: set it on the project's `Claude Code (Default)` to send every claude-code agent there, or keep a harness for the gateway, added with `--add --type claude-code` or copied with `--clone`, for the agents that name it. The `agent.providers` map, `flai serve agent provider`, and an agent's `provider` are retired; `flai check` warns of each one left, with the `flai serve agent harness` command that replaces it, and a start whose agent names a provider is refused ([Where its model's calls go](../users/flai.md#where-its-models-calls-go-a-provider)).
- **A harness's provider's key** is in the variable its `key_env` names, in the environment `flai host` or `flai serve` runs in, never in a file flai writes ([Where its model's calls go](../users/flai.md#where-its-models-calls-go-a-provider)). Export it where `flai host` is started, in the shell profile or service unit that runs `flai host start` or `flai dashboard`. `flai serve` inherits the host's environment and reads the variable at each start, so one set after the host started is not seen until you stop the host and start it again from an environment that has it; `flai host restart serve` is not enough. A start whose variable is unset or empty is refused, and the refusal names the variable.
- **A provider's spend key.** `flai serve` prices a story's run through its harness's provider by what the gateway charged, read from its spend log after the run ([ADR-0132](../../design/adrs/0132-a-story-s-cost-comes-from-its-provider-s-spend-log-when-it-has-a-provider-from.md)). It reads the log with the key in the variable `spend_key_env` names, or with the agent's own key when you name none ([settings](settings.md#flai-configuration)). A LiteLLM proxy's spend log is read only with its master key, and a virtual key is refused, so name the master key's variable: `flai serve agent harness LiteLLM --spend-key-env LITELLM_MASTER_KEY`. Export it where `flai host` starts, as the agent's key. The agents `flai serve` starts never get it in their environment, unless it is also the `key_env` of a provider one of the project's harnesses carries. The run is priced from the provider's values its start recorded, so a harness changed after the run still prices it from the gateway it ran on. OpenRouter's agent key reads its own usage, so it needs none; the run's cost is the rise in the key's usage over the run, so other runs on the same key in that time are counted too. Without the key, or when the gateway does not answer, the run keeps the harness's figure or an estimate, `flai serve` logs `spend not read` with why, and asks again at the next measurement. A story's `usage` says where its cost came from in `priced_by`. What the gateway charged is kept beside the run's log in `flai serve`'s agents folder, as `<log>.spend.json`, which never holds a key. `flai serve agent usage --json` lists the runs it could not price under `unread`.
- **A local LiteLLM proxy as a harness's provider.** Point the harness's provider at the proxy's root, its unified `/v1/messages`, never at its `/anthropic` pass-through, which reaches Anthropic alone. Give it a LiteLLM virtual key with a `max_budget`, not the master key, in the variable `key_env` names, and map each alias to a model the proxy serves. For an OpenRouter model, use a deployment that sends Anthropic's format on to OpenRouter's Anthropic API (`openrouter-messages/<slug>` in `scripts/litellm.sh`), not LiteLLM's `openrouter/` provider: Claude Code stalled behind that one ([agent-adapters.md § Checked against LiteLLM](../../design/system/agent-adapters.md#checked-against-litellm)).

  ```sh
  flai serve agent harness LiteLLM --add --type claude-code \
    --api anthropic-messages --base-url http://127.0.0.1:4000 --key-env LITELLM_API_KEY \
    --spend-key-env LITELLM_MASTER_KEY \
    --model haiku=openrouter-messages/nvidia/nemotron-3-ultra-550b-a55b:free
  flai serve agent harness LiteLLM   # its provider, and whether each key's variable is set
  ```

  To keep the program and arguments you gave `Claude Code (Default)`, copy it first with `flai serve agent harness "Claude Code (Default)" --clone LiteLLM`, then set the provider flags on `LiteLLM` without `--add`. Or set them on `Claude Code (Default)` itself to send every claude-code agent of the project through the proxy.

  The virtual key comes from the proxy's `POST /key/generate` with the master key, such as `{"max_budget": 5, "budget_duration": "30d"}`. In this repository, `scripts/litellm.sh up` runs the proxy in Docker and writes the key to `.flai-cache/litellm/litellm.env`.
- **When one starts.** One agent per ready story, in your pull order, while the in-progress limit leaves room and review is under its limit. A full review holds the pull until you accept or send back a story in it: no agent starts for a ready story, and the board says why (`review is full (5 of 5): accept or send back a story`); stories in progress and agents already started go on (S-0243, [ADR-0073](../../design/adrs/0073-a-full-review-holds-the-pull-and-flai-check-strict-passes-over-review-over-its.md)). An agent started for a story that is still in ready counts as a story in progress. A story is started once each time it enters ready, from the board, the CLI, or an agent: one whose agent failed waits until it is moved to ready again, until its agent (harness, model, or options) is changed while it is in ready, or until you restart it or start it. A story that has had no agent since it entered ready needs no **Start agent**, whenever it entered: one already in ready when you turn the `agent` action on, as after the board's Import, or when `flai serve` starts, gets its agent at the next look, within a minute ([ADR-0041](../../design/adrs/0041-a-story-in-ready-gets-its-agent-whether-it-entered-ready-before-or-after-flai.md), S-0589). One whose harness is `command`, with no command set, waits until it has one: its card and `flai serve`'s log say why, with the settings page, and `flai serve journal` shows nothing for it, since the journal records only starts and failures.
- **Nobody attending holds a story back** ([ADR-0043](../../design/adrs/0043-flai-serve-starts-a-ready-story-s-agent-whenever-the-in-progress-limit-has-room.md)). A story that becomes ready while the in-progress limit has room, and review is under its limit, gets its agent at once, even when you or another agent are connected. An agent holding `wait_for_work` may go for the same story. The second move to in-progress is refused, and the agent that lost the race pulls the next story. To have no agents started, turn the `agent` action off. `--attended-minutes` is retired: it is still accepted, and does nothing.
- **Restart** ([ADR-0043](../../design/adrs/0043-flai-serve-starts-a-ready-story-s-agent-whenever-the-in-progress-limit-has-room.md)). `flai serve agent restart <story>`, or **Retry** on the story's page, starts a new agent in a new session for a story in ready or in progress whose agent dropped or failed. The new agent is told how the last one ended and goes on from the story's narrative. A story that this host's `flai serve` has started no agent for gets one too ([ADR-0064](../../design/adrs/0064-a-story-in-ready-or-in-progress-with-no-agent-run-on-this-host-is-started-here.md)): one in progress, begun on another host whose agent is gone or that you cannot reach, gets an agent told who began it, when, and on which host, which of its threads were written to since, and to take up the branch and narrative and go on from what is committed. Only what the other host committed and pushed reaches it. Nothing stops two hosts from running agents for the same story, so check that the first has stopped. It refuses, saying why, while the `agent` action is off, when the story is in another state, while its agent runs or waits for an answer (an answer starts it again by itself), while one is already queued, when its agent runs elsewhere (harness none), and when nothing can start it. For a story in ready while the in-progress limit or review is full, it queues the agent instead ([ADR-0044](../../design/adrs/0044-a-retry-of-a-failed-agent-on-a-ready-story-with-the-in-progress-limit-full-is.md)). The story's dot turns yellow, and `flai serve` starts the agent at its first look with room. The button runs the command through the `agent.restart` write, gated by the `agent` action and journalled.
- **Automatic restart** ([ADR-0108](../../design/adrs/0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md)). `flai serve` restarts a story's agent on its own at its next look when the story is in progress and not blocked and its newest run started and failed: it did not end asking you something, you did not stop it, and it was not a start that failed. The new agent gets a new session and the same name, and is told how the last one ended and that `flai serve` restarted it on its own (`automatic restart 1 of 2`). The in-progress limit, review, and holds do not hold it back. It does so up to `agent.auto_restarts` times in a row per story, 2 when unset; `flai serve agent set --auto-restarts <n>` changes it, and 0 turns it off ([settings](settings.md#flai-configuration)). The count is kept on the story's runs in `serve/agents.json`. Any other start sets it back to 0: your restart or **Retry**, **Start agent**, or the story entering ready again. When a run ends that would be restarted but for the limit, or at the first failure with 0, `flai serve` opens one thread on the story. It says how many times the agent ended in a row, how the last run ended, that `flai serve agent restart <story>` or **Retry** starts it again with the count at 0, and that `--auto-restarts` changes the limit. From there you restart it as above. The journal records each automatic restart and the thread. A story whose agent runs elsewhere (harness none) is left alone: `flai serve` restarts nothing for it and opens no thread at the limit. A run that ended on the provider's usage limit is not one of them: it spends no restart, and `flai serve` starts the agent again once the limit resets ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)).
- **Start** (S-0115). `flai serve agent start <story>`, or **Start agent** on the story's page, starts the agent of a story in ready now, the way `flai serve` does when a story enters ready, whatever its own rules say about when: whether the story was ready before `flai serve` started, whether it has had an agent since it entered ready, and whoever is attending. `flai serve` tracks the run from then on: the dot, the outcome when it ends, the start again on an answer. It refuses, saying why, while the `agent` action is off, when the story is not in ready, while its agent runs or waits for an answer, when its agent runs elsewhere (harness none), and when nothing can start it: its harness is `command` and no command is set, or flai cannot start its harness, each refusal naming the settings page that fixes it. A full in-progress limit or a full review does not stop it: the agent starts past it, with a warning, as a move past the limit does. The story's page offers the button for a ready story that has had no agent, and says why `flai serve` has not started one. The button runs the command through the `agent.start` write, gated by the `agent` action and journalled.
- **Commit** (S-0140). A story goes to review only with everything in its worktree committed: `flai move` and the agents' `item_move` refuse it otherwise, and the prompt `flai serve` gives an agent says so. A story that reached review with work left uncommitted, under an older flai or by hand, cannot be accepted: acceptance merges the branch as it is committed and removes the worktree. The acceptance confirmation and the review page list the uncommitted paths, and `flai serve agent commit <story>`, or **Have an agent commit them** there, starts the story's agent in a new session to commit them on the story branch and nothing else. It is told to commit the way your conventions say, to discard only what plainly does not belong in the repository and say so in the narrative, and to leave the story in review. Your command gets `FLAI_COMMIT`, the worktree's path. It refuses, saying why, while the `agent` action is off, when the story is not in review, while its agent runs or waits for an answer, when the story has no worktree or nothing uncommitted, when its agent runs elsewhere (harness none), and when nothing can start it. The button runs the command through the `agent.commit` write, gated by the `agent` action and journalled.
- **Stop** (S-0170, [ADR-0058](../../design/adrs/0058-the-agent-host-action-lets-the-dashboard-stop-a-story-s-agent-and-a-stop.md)). `flai serve agent stop <story>`, or **Stop** on the dashboard's activity page after a confirmation, stops the agent `flai serve` started for a story. One that runs gets SIGTERM with every process it started (its process group), and SIGKILL if it has not ended ten seconds later. One that ended waiting for an answer is not started again when the answer comes. The run is recorded as `stopped`, and the dashboard shows it as failed, stopped by the operator. The story stays where it is, its worktree keeps what the agent left, committed or not, and it gets no agent until **Retry** or a move back to ready. A process is signalled only while it is still the agent: the leader of its own session, which on Linux started at the clock tick since boot recorded with the run. A PID another process has since, after a reboot, is left alone, and the run is only recorded as stopped; `flai serve` also settles such a run by itself at its next look. It refuses, saying why, when `flai serve` started no agent for the story and when its agent has ended. The command works whether or not the `agent` action is on; the button needs it, through the `agent.stop` write, and is journalled.
- **Across a restart.** A restart of `flai serve` (by `flai host` on an upgrade, a host restart, or a crash) forgets nothing that matters: each story's newest run is kept in `serve/agents.json`. The first look after a restart starts each ready story that has had no agent since it entered ready, including one that entered ready while no `flai serve` ran, and never one that has (S-0112, [ADR-0041](../../design/adrs/0041-a-story-in-ready-gets-its-agent-whether-it-entered-ready-before-or-after-flai.md)). An agent that outlived a restart is still watched, and is settled at the next look after it ends. Only projects `flai serve` serves start agents, that is, ones whose dashboard was started with `flai dashboard`.
- **Why a story waits.** A ready story that has no agent running and is not started is always named with the reason in `waiting` (`flai hostapi agent.status`, and the dashboard): its agent already ran since it entered ready, and how that ended; its harness is `command` and no command is set, or flai cannot start its harness, with the settings page that fixes it; its agent runs elsewhere (`S-nnnn's agent runs elsewhere (harness none): flai serve starts nothing for it`); the `agent` action is off; the in-progress limit is full; or review is full. `flai serve`'s log has an `agent not started` line with the story and the reason each time a story's reason changes in kind, not each time a detail in it moves.
- **How it ends.** An agent that ends with its story in review or done has worked. One that ends with its story anywhere else has failed: the story's card and page say where it left the story and whether it was blocked, and how it exited. An agent that asks you something opens a thread on its story and waits for the answer, which you give on the story's page or in the inbox.
- **Where to look.** Each story's card on the board has a dot while its agent runs: green at work, yellow waiting for you (it asked on the story, or the story is blocked), red when it failed. The story's page says which harness and model, since when, the question it waits on, or why it failed and where its log is. `flai serve journal` has every start and failure, and each agent's output is in a log under `serve/agents/` beside `flai serve`'s state: `flai serve agent stream <story>` prints it as entries (what the agent said, the tools it called and their answers, how its session ended), `--follow` until it ends, and the activity page in the dashboard shows the same on each story's card (S-0142). The same logs are what flai serve measures a story's tokens and cost from (S-0143): when an agent ends, and when one of its story's tasks enters done, it writes `usage` into the story's and its tasks' front matter in the main checkout, and sums the epic's. Removing a log removes what it can measure again; what it wrote stays. `flai serve agent usage --all --write` measures every story it has a log for. The stream shows the start of what each tool answered, so a file an agent read can appear there in part; it is read only by those who can log in to the dashboard or read the log on the host. The dashboard cannot configure an agent. Under the `agent` action it can ask for **Start agent**, **Retry**, **Have an agent commit them**, and **Stop**. A yellow dot can also mean a retry is queued for room, or that the story is held in ready because an open story touches the same paths ([ADR-0046](../../design/adrs/0046-a-ready-story-whose-claim-overlaps-an-open-story-s-is-held-yellow-and-with-its.md)); the story's page says which, and a held card says `held` and the story it waits for.

### Harnesses

A story's agent names its harness, the program that runs it. Set it on one story with `flai edit S-nnnn --harness <name>`, or for every new story with `flai agent set --harness <name>`, which writes `agent.harness` in `system-flow.yaml`. What that harness is on this host, its program, its arguments, and what flai may lift for it, is yours, with `flai serve agent harness <name>` ([settings](settings.md#flai-configuration)).

| Harness | What `flai serve` runs | What flai can count on it to do |
|---------|------------------------|---------------------------------|
| `claude-code` | `claude -p`, headless, in the project's directory | Everything: resume, `flai guard`, ask before a protected write, role models, the strategic agents, cost |
| `opencode` | `opencode run`, headless, in the project's directory (S-0406) | Resume and `flai guard`, below |
| `container` | Its inner harness, `claude-code`, in a Docker container | What the inner harness does (**In a container**, above) |
| `command`, or no harness | Your command, `flai serve agent set -- ...` | Nothing |
| `none` | Nothing: the agent runs elsewhere | Nothing |

**OpenCode** ([ADR-0260](../../design/adrs/0260-the-opencode-adapter-gives-a-story-s-opencode-its-configuration-through-the.md)). You install OpenCode on the host and log it in to the providers your models name, outside flai, or give its harness a provider, which flai hands OpenCode in its configuration. flai neither installs it nor holds its keys.

```bash
flai agent set --harness opencode --model anthropic/claude-opus-5-5 --config effort=high
flai edit S-0007 --harness opencode --model openrouter/moonshotai/kimi-k2
flai serve agent harness opencode --program /opt/opencode/bin/opencode -- --auto
flai serve agent harness opencode --deny-protected   # or: flai serve enable auto-approve
```

- **What it runs.** `opencode run`, your arguments, `--format json`, `--model` with the story's model, `--variant` with its effort, `--session` when it resumes, and the prompt last. flai adds no arguments of its own. `-- --auto` makes OpenCode approve each `ask` rather than refuse it; a `deny` rule still refuses.
- **What a story's agent names.** The model as `provider/model`, such as `anthropic/claude-opus-5-5`, split at the first `/`; on a harness that carries a provider, a model of that gateway, which flai sends as `flai-<harness>/<model>`. One option, `effort`, passed as `--variant`: `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, or `max`. A model without that variant keeps its default effort.
- **Its configuration.** flai writes no file into the project or the worktree. It gives OpenCode its configuration in the environment: `OPENCODE_CONFIG_CONTENT` holds flai's MCP server, `flai mcp --agent <name>`, with a 30-minute call timeout, and `OPENCODE_PERMISSION` holds the deny rules under `--deny-protected`. `OPENCODE_DISABLE_AUTOUPDATE=1` keeps a run from updating your binary. On a harness that carries a provider, `OPENCODE_CONFIG_CONTENT` also holds the gateway as OpenCode's provider `flai-<harness>`: the package its `api` takes, its base URL, its key read from the variable `key_env` names, and the harness's models. OpenCode merges the project's own `opencode.json` under these. The template ships one holding only `$schema`; put the project's own keys there.
- **Its map.** OpenCode reads `AGENTS.md` and falls back to `CLAUDE.md`, so the template's `CLAUDE.md` stays the map. `flai check` warns `instructions.missing` when the project's root has neither.
- **Resume.** `flai serve` reads OpenCode's session ID, `ses_…`, from the run's log, and starts the agent again in that session with `--session`, as after an answer.
- **The guard** (S-0407). The template's plugin `.opencode/plugins/flai-guard.js` runs `flai guard --harness opencode` before every tool call, and OpenCode refuses the call when the guard does, with the guard's reason. OpenCode runs a sub-agent in a child session of its caller's, and the plugin sends each call with its session's parent, so the guard tells a sub-agent's call from the story's agent's own. Sub-agents are held as on `claude-code`: no change to work items, threads, or history ([Sub-agents](../users/flai.md#sub-agents)). So a story on `opencode` may name roles. A project without the plugin cannot hold them: a story whose agent names roles is refused at start there, and `flai upgrade` brings the plugin in. `.opencode/` is a protected path, so that upgrade needs your approval. With `flai` not on `PATH`, the plugin passes every call and warns once, so a project opened by hand outside `flai serve` still works; in a session `flai serve` started, it refuses every call instead ([ADR-0235](../../design/adrs/0235-the-guard-hook-refuses-a-call-when-flai-guard-cannot-start-exit-126-or-127-and.md)).

What a story on `opencode` has and lacks today:

| What | On `opencode` | Lifted by |
|------|---------------|-----------|
| Resume | Yes | |
| flai's MCP server | Yes | |
| `flai guard` on each call | Yes, through the template's plugin. A story whose agent has roles is refused only in a project without it | `flai upgrade` brings the plugin |
| Ask before a protected write | No. A start is refused while `auto-approve` is off ([ADR-0131](../../design/adrs/0131-a-harness-without-a-guard-hook-runs-a-story-s-agent-but-none-of-its-roles.md)) | `flai serve enable auto-approve`, or `--deny-protected` |
| Role models | No | S-0409 |
| The planner, the orchestrator, the analyzer, the curator, a role you define | Refused: run them on `claude-code` | |
| Tokens and cost | Not measured | S-0410 |
| A harness's provider | Yes: OpenCode's provider `flai-<harness>`; the agent must name a model ([ADR-0369](../../design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)) | |
| In a container | Refused: the container runs no `opencode` inside | |
| A session OpenCode did not make | Refused: restart the agent in a new session | |

**Protected paths on OpenCode.** With `--deny-protected`, `OPENCODE_PERMISSION` holds an `edit` deny rule for each path on OpenCode's protected list: Claude Code's, plus `.opencode/`, `opencode.json`, `opencode.jsonc`, and `AGENTS.md` ([Writes to protected paths](../users/flai.md#writes-to-protected-paths)). When the project's own `opencode.json` or `opencode.jsonc` gives `permission` or `permission.edit` as one action, such as `"ask"`, that action is kept as the first rule. With `auto-approve` on and no `--deny-protected`, nothing stops the agent writing a protected path: OpenCode allows every edit by default. The deny rules have three limits:

- They do not cover a write through `bash`.
- A project's `agent.<name>.permission.edit` rules come after flai's and beat them.
- When the project's own `edit` object names a protected pattern before `"*": "allow"`, flai's deny takes that pattern's earlier place, so the later allow wins: OpenCode applies the last rule that matches.

The guard plugin closes them for sub-agents: it refuses a sub-agent's write to a protected path through `edit`, `write`, `multiedit`, or `apply_patch` while `auto-approve` is off. A write through `bash` is judged as on `claude-code`: refused for a read-only sub-agent outside the temporary folder ([ADR-0141](../../design/adrs/0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md)), not otherwise. The story's own agent is not asked yet; a later story of E-0023 (S-0408) brings that. Until then, for the story's own agent, `--deny-protected` is your word that the rest holds.

OpenCode's files are protected whatever the harness. On `claude-code` too, while `auto-approve` is off, a story's agent writes `AGENTS.md`, `opencode.json`, `opencode.jsonc`, or a file under `.opencode/` only with your approval on a thread, and a story whose branch changes one is accepted by you alone ([ADR-0106](../../design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md)).

**Tested on fixtures, and the guard on a live OpenCode.** The adapter and `flai serve`'s start, resume, and refusals for it are tested against a stub `opencode` that replays a `--format json` stream, written from OpenCode v1.19.5's source. The guard plugin is tested on a real `opencode` 1.19.5, when one is on `PATH`, against a scripted model: a sub-agent's `flai move` is refused, and the story's agent's own goes through (`TestFlaiGuardPluginOnOpenCode` in `flai/tests/integration`). The rest of what flai relies on was read from that release's source, not run: [agent-adapters.md § OpenCode](../../design/system/agent-adapters.md#opencode). A later OpenCode may differ.

### When a provider is out of budget (S-0534)

When an agent's run ends on its provider's usage limit, a 429 or Claude Code's `usage_limit_reached`, `flai serve` stops starting agents on that provider until the limit resets ([ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) §5). This holds on every project the host serves, for every role and every story's agent. Before S-0534 each project's orchestrator started again every minute, and each story's agent spent its automatic restarts, against an API that refused every call.

- **What it holds by.** The login the run went through, since S-0720: the provider of the agent's harness when it carries one, kept as `provider <harness name>`; else its harness and the program it runs, such as `claude-code meclod`, with the login folder you set for the `container` harness, such as `container docker login /home/alex/.claude-rmh`. The program's arguments are not part of it. So a limit on one Claude login holds no start on another: give each login its own program, or its own login folder. Agents on another provider or login go on.
- **A hold from before S-0720.** One set by an older flai is kept under the harness alone, such as `claude-code`. It holds every start on that harness, whatever its program and login, until it clears.
- **How long.** Until the reset time the API reported, or, when it reported none, for 5 minutes, doubling up to an hour each time the limit outlasts it.
- **What waits.** Stories stay where they are, and no automatic restart is spent. The planner's queue, the analysis and curate schedules, the curator's acceptances and its retry, and the orchestrator wait for the hold to end. Nothing is lost.
- **What you are refused.** A start you ask for: `flai serve agent start` or `restart`, `flai plan`, `flai analyze`, `flai curate`, `flai serve orchestrate start`, `flai role run`, and their buttons and MCP tools. Each records nothing and says:

  ```text
  held: claude-code meclod usage limit (usage_limit_reached) until 2026-10-29T08:00:00Z; flai serve starts it when the limit resets, or clear it by hand with flai serve budget clear 'claude-code meclod'
  ```

- **How it ends.** Once the hold has passed, the next start goes as a probe, and the others wait for it. A probe that ends on anything but the limit, or still runs after 10 minutes, ends the hold, and what waited starts. One that ends on the limit holds again. A story whose agent ended on the limit is started again on its own, told why.
- **A failed login.** A run that ends because the harness could not log in, such as Claude Code's `authentication_failed` on an expired login, holds every start on its login the same way, under the limit `authentication_failed` ([ADR-0332](../../design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md)). It names no reset time, so it holds for 5 minutes, doubling up to an hour, and then one start goes as a probe. What you see:
  - The dashboard's banner says the login failed and how to renew it.
  - A start you ask for is refused with `held: claude-code meclod login failed (authentication_failed) until 2026-10-29T08:05:00Z; renew the harness's login, such as with claude /login on the host, and flai serve starts it at the next probe, or clear it by hand with flai serve budget clear 'claude-code meclod'`.
  - The run's why says it ended on the harness's failed login, and the notice says the login failed.
  - `flai serve` opens one thread to you, by `flai serve`, on `system-flow.yaml` in each project it serves. It names the login, when the hold was set and by which run, how to renew the login, and the command that clears the hold. It is opened once, recorded in `budget-threads.json` in `~/.flai/serve/`, and `flai serve` resolves it itself once the hold clears, saying how.

  Waiting does not end it: only renewing the login on the host does, such as with `claude /login` for Claude Code, and then the next probe ends clean and clears the hold. That probe can come up to an hour later. `flai serve budget clear <key>` lifts the hold at once.
- **A change of the harness lifts it.** When you change a harness's program, its arguments, or its login with `flai serve agent harness`, or the command with `flai serve agent set -- <program> [args...]`, or either on the dashboard's Settings page, flai clears the hold of the old one, and one from before S-0720 on that harness. The command says what it cleared, the journal has it, and the channel below sends its notice. A change of anything else, such as a guard lift, clears nothing.
- **Clearing it by hand.** `flai serve budget` lists each hold: its key, until when it holds, the limit, the probe that runs, and the command that clears it. `flai serve budget clear <key>` clears one, so the next start on it goes; quote a key of more than one word. With no key it clears every hold. Use it when you know the limit has reset, or when the hold is on a login you no longer use. Only you can: `flai guard` refuses it to every agent `flai serve` starts and every sub-agent ([ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)). Do not edit or remove `budget.json` while `flai serve` runs; the command takes its lock.
- **Where to look.** `flai serve budget`, and `flai serve status`, which prints `budget: <key> held (<limit>) until <until>`, with `, probing` while the probe runs. The dashboard shows a banner on every page, naming the command that clears each hold. `flai serve journal` has each change under `agent`, method `serve.budget`, a clear with why. Agents see it in their `inbox` as `budget` and end their session rather than retry. The channel of [Reminding the operator](#reminding-the-operator-of-what-awaits-them) sends a notice when it is set, extended, and cleared.
- **The file.** `budget.json` in `~/.flai/serve/`, one entry per key. A file that does not parse holds nothing, and `flai serve budget clear` with no key replaces it. [The design](../../design/system/flai-cli.md#the-hosts-budget-state) has the rest.

### The dashboard host action (S-0081)

`flai serve` can restart, upgrade, or stop the dashboard container itself, on your machine, with Docker, because the dashboard's own page asked. It is a host action, off until you enable it:

```bash
flai serve enable dashboard      # for the project in the working directory; --all-projects for every project
flai serve journal                # every restart, upgrade, and stop, refused ones included
flai serve disable dashboard
```

**Understand what enabling it means.** Whoever holds the dashboard token can restart the container, pull and switch it to whatever image your configuration currently names, or stop it (for this project, or for every project it serves, if it was the last one registered). None of it reaches past Docker on this host: no git credential, no project file.

Since S-0298 it also lets the Updates page deploy a chosen published dashboard release, an earlier one included, from its Versions list. The dashboard names only a bare `X.Y.Z`, never an image, and flai refuses a tag that is not a published `flaiover/vX.Y.Z` release before anything is pulled ([ADR-0117](../../design/adrs/0117-the-host-api-installs-a-release-the-dashboard-names-only-when-flai-lists-it-as.md)). The chosen release keeps running through restarts until the next upgrade without a tag ([update runbook](runbooks/update.md#flaiover)).

**An upgrade never touches the running container until the new one has proven itself.** `flai dashboard upgrade` pulls the configured image and, if it differs from what is running, starts it as a second, temporary container of its own and waits for it to answer healthy; only then does it stop the running container and start the new image in its place. Between the stop and the start it waits for Docker to release the container's name, as `flai dashboard restart` does. If the new image still fails to start in its place, it starts the image you had again and fails, saying so. If the new image never answers healthy, the temporary container is removed and the one you already had keeps running, unchanged — the same command run by hand (`flai dashboard upgrade`, `flai dashboard check` to look without changing anything, `flai dashboard restart` to cycle the process without a pull) behaves identically, on or off the board.

### The checks host action (S-0082)

`flai serve` can run checks for a story in review, in the story's worktree, on your machine, because the review page asked. It is a host action, off until you enable it:

```bash
flai serve checks set --name flai -- scripts/flai-test.sh
flai serve checks set --name flaiover -- bash -c "cd flaiover && pnpm run check && pnpm run test:unit -- run && pnpm run lint"
flai serve checks show            # what applies to this project, and where each part came from
flai serve checks timeout 20      # minutes for one run of every command together
flai serve checks show --project ~/git/other   # another project, by its main checkout
flai serve enable checks          # for the project in the working directory; --all-projects for every project
flai serve journal                # every run and cancel, refused ones included
flai serve checks clear flaiover  # one name; with no name, the project's whole entry, its timeout too
```

In this repository a story's close-out runs `flai verify`, which runs the tiers of `system-flow.yaml`'s `tests` that the branch's changes select (S-0270): for a change to `flai/`, gofmt, vet, golangci-lint, the Go tests of the changed packages with `-short`, then the full Go tests (`scripts/integration.sh`) and the smoke tier, which the close-out leaves to the merge queue's batch while the queue can batch. The tests that skip under `-short` are the integration tier's own: those that need real git or the monorepo, among them `TestMonorepoIsClean`, `TestRepositoryLintsClean`, `TestPrimeOnThisRepository`, and `TestPrimeComesInPartsOnThisRepository`, which check, lint, and prime the whole monorepo and took minutes under the race detector in every close-out that touched their packages (S-0548). Since S-0722 the close-out's Go tests run on one core and without the race detector, so several close-outs at once do not saturate the host ([workflow](../../design/system/workflow.md#what-a-close-outs-go-tests-run-s-0722)). In a close-out or a batch the smoke tier's `scripts/check.sh` and `scripts/lint-md.sh` run the repository check and the markdown lint once: `TestMonorepoIsClean` skips there, and so does `TestRepositoryLintsClean` unless the stories change flai's markdown linter or its configuration. The gateway checks are no part of a close-out or a batch: they are the `gateway` tier, which runs only by name or on your schedule ([below](#the-gateway-checks-on-the-hosts-schedule-s-0548)). Nor is the race detector: it is the manual `race` tier, the whole Go suite under `-race` on every core, which runs only by name, `flai test race`, and in `make flai-test`; run it after a change to concurrent code and before a release. A change to `template/` selects `scripts/template-test.sh`; a change to `flaiover/`, vitest on the related files and `scripts/flaiover-test.sh`, which installs flaiover's dependencies first when they are missing or older than `pnpm-lock.yaml`, so no story worktree needs `make flaiover-install` by hand; and the markdown lint for changed markdown. `make flai-test` still runs the whole of `scripts/flai-test.sh`. Between tasks an agent runs `flai test` on the paths it changed instead, which runs the tiers `system-flow.yaml`'s `tests` declare for those paths ([Run the tests for what changed](../users/flai.md#run-the-tests-for-what-changed)).

A project's checks are its own ([ADR-0341](../../design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md)). Each `flai serve checks` command acts on the project in the working directory, or on the one `--project <root>` names by its main checkout. It reads and writes that project's entry alone, under `checks.projects` in the configuration ([settings](settings.md#flai-configuration)). Changing one project's checks changes nothing in another. The dashboard's checks settings write the entry of the project they are open on, and still need the `settings` action on for every project.

The project's own default is its manifest's `checks:`, committed and visible to everyone, and its `checks_timeout_minutes`. Naming any command here, on this host, runs this list for the project instead, never a merge of both. A timeout named here bounds the project's runs in place of the manifest's. Which applies:

- The commands: the project's own here, else the manifest's `checks:`, else none.
- The timeout: the project's own here, else the manifest's `checks_timeout_minutes`, else 15 minutes.

A story's checks run reads `system-flow.yaml` at the commit it checks, on the story's branch, not main's ([ADR-0353](../../design/adrs/0353-a-story-s-checks-run-takes-its-commands-and-timeout-from-the-host-s-override.md)). A run against the story's namespace checks the commit the namespace was deployed with. So a story that changes its `checks:` or its `checks_timeout_minutes` runs the new ones before acceptance, unless the project's own entry here names them. The commands and the timeout resolve one by one: an entry here with a timeout and no commands leaves the commands to the branch. A manifest at that commit that git cannot show or that does not parse refuses the run, naming the commit, and main's is never read in its place. The run's log names where its commands and its timeout came from.

`flai serve checks show` says which list and which timeout apply, and where each came from. It reads main's manifest: it describes the project, not a story, so a story whose branch changes `checks:` can run other checks than it shows.

**A host-wide list from an older flai.** Before ADR-0341, `checks.commands` and `checks.timeout_minutes` held one list and one timeout for every project. They reach no project now. An upgrade leaves the configuration as it is, so a host that held them still holds them. While it does, every checks run on the host is refused, for every project: `flai checks run`, the review page's run, and the kluster pass. The refusal names the list and both ways out. `flai serve checks show` prints it. `flai check` warns `checks.host-wide` on `system-flow.yaml` of each project with the checks action on, and `--strict` passes over it. `flai serve` logs one warning at its start and writes one journal entry. While the list is held, it also keeps one thread to you open on `system-flow.yaml` in each project it serves with the checks action on, quoting the refusal and the commands below. It reads the host configuration again at every look, so the thread opens within about a minute of the list appearing, and resolves on its own once the list is gone or you turn the checks action off for that project. Resolving it by hand while the list is held does not bring it back. Move the list into the projects it was written for, by their main checkouts, or remove it:

```bash
flai serve checks move --to ~/git/one --to ~/git/two   # each project's own checks; one it already has is kept
flai serve checks clear --host-wide                    # remove it, moving it nowhere
```

`move` copies the list and the timeout into each named project's own entry, keeps the entry of a project that already has one as it is, and removes the host-wide keys. It writes nothing when no `--to` is given, a `--to` is not a system-flow project's checkout, or the host holds no list ([`flai serve checks move`](../users/flai-reference.md#flai-serve-checks-move)).

**Understand what enabling it means.** Whoever holds the dashboard token can run every named check, in order, in a story's worktree, on your machine, as you, and cancel a run early. Each command is an argument list, run as it stands, never through a shell; `{story}` and `{root}` are replaced in an argument, nothing else is interpreted. The first command to fail stops the rest; a run is bounded by the timeout above, and cancelling it (terminate, then, after a short grace period, kill) reaches the whole process tree the command started, not only its direct child. One run per story at a time: a second while one is active is refused, not queued. The outcome and duration stay with the story (`flai checks status <id>`) until you accept it.

**Where a run is kept** (S-0884). A checks run is kept under the project it ran for, in `.flai-cache/checks/` of its main checkout. The story's state is `<story>.json`, which `flai checks status` reads. A cancel writes `<story>.cancel`, which the run reads to stop. Each run's log is `<story>-<UTC stamp>.log`, such as `S-0042-20261208T101500Z.log`. So two projects that `flai serve` serves, each with a story of the same ID, each run, read, cancel, and tail their own run. flai no longer writes `~/.flai/serve/checks/`, where older releases kept every run beside the configuration, and `flai checks` no longer reads it. A run there is history: the dashboard still shows its log, and you may delete the folder.

**A story whose agent runs in a container** (S-0628, [ADR-0274](../../design/adrs/0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)). Its checks run in its container, not on your machine: each check in a container of its own, `flai-check-<story>-<stamp>-<n>`, from the image its agent runs in, with the story's worktree as the working directory and the mounts the agent has but its login and cache folder. The check's argument list is the container's command, its first word the entrypoint, so that program must be in the image. The run's variables go in by name, their values never in the command line. A cancel or the timeout runs `docker stop` on the container's name before it ends the run. When `docker` or the image is missing, each check fails, naming the fix, and nothing runs on your machine in its place. `flai checks run` says `checks run in its agent's container`. A kluster check of such a story gets the namespace's `FLAI_KLUSTER_*` variables and `KUBECONFIG`, but the kubeconfig and the namespace's state are under the main checkout's `.flai-cache`, which the container does not mount, so the check cannot reach the cluster through them. A story on any other harness is checked on your machine as above.

The same action lets the dashboard run `flai test` (`test.run`, S-0273): the project's own test and lint tiers, the manifest's `tests`, for paths it names or for every tier, in a story's worktree or the main checkout, on your machine, as you. Each tier's command is the one in that checkout's `system-flow.yaml`, not one named on this host: in a story's worktree, the one on the story's branch, which its agent can change. A run has no time limit of its own; it is detached for at most two hours, as a checks run is. The same action lets it run `flai verify` for a story (`verify.run`, S-0270), whose last result the review page shows through `verify.status`, which needs no action. Both run on your machine for a story whose agent runs in a container too, and so run code its agent can change: ADR-0274 counts them with `flai test` and `flai verify` run by hand, as runs you choose.

It can reach its port, the network, and the two secrets. It cannot read or write any file of the project or of the host: no work tree, no `.git`, no `.flai-cache` beyond those two files, no flai configuration. So it cannot leave a git hook or setting that would run on your machine, change a tracked file or a branch, or plant an ignored file your tools execute, which were the routes open or guarded while the repository was mounted (I-0022, ADR-0027, superseded).

What a compromised container could still do is what the dashboard itself does: ask `flai serve` for the named methods it offers (reads of the three folders, moves, saves of Markdown under them, an acceptance of a story in review, a push if you enabled that host action, and, by moving a story to ready, a start of your agent command if you enabled that one), each of which flai checks and performs itself, and present the login token. Treat a dashboard you expose beyond your own network accordingly, and see the next section for how to turn the connection off.

| Setting | Where | Default | Effect |
|---------|-------|---------|--------|
| `dashboard.notify_url` | `system-flow.yaml`, per project | unset | A webhook for the designer's inbox. When it is an `http` or `https` URL, the dashboard's server POSTs `{ "project": "<name>", "entry": { "key", "kind", "title", "href", "at" } }` as JSON for each inbox entry that appears after the server started: `kind` is `thread`, `question`, `review`, `blocked`, or `overlap`, and `href` is a path in the dashboard. One attempt per entry, a five second timeout, no retry; a failure is a warning in the log naming the host only, since the URL may carry a secret. The project token, file contents, and anything else are never sent. Entries that existed at start are not posted, so a restart does not replay the inbox. Read once at start: restart the dashboard after changing it |
| `dashboard.autocommit` | `system-flow.yaml`, per project | `true` | Documents saved from the dashboard's editor are committed on the main checkout by `flai serve`, one path per commit, authored by your git identity, with a `Co-Authored-By: flaiover` trailer. `false` leaves them uncommitted: agents on story branches then do not see the edit until someone commits it, and an acceptance from the board lists it as an uncommitted change. Nothing is pushed ([ADR-0023](../../design/adrs/0023-documents-are-saved-through-flai.md)) |
| `worktrees.relative_paths` | `~/.flai/config.json`, per user (`flai config set`) | `false` | With git 2.48 or newer, `flai stream open` links new worktrees with relative paths, for clones that are moved or shared. The dashboard no longer has any use for it. Sets `extensions.relativeWorktrees` on the clone, after which git older than 2.48 refuses the repository. Never enabled automatically. How to turn it back off is in [the flai guide](../users/flai.md) |

### The gateway checks on the host's schedule (S-0548)

The gateway checks, `scripts/gateway-smoke.sh`, run `claude -p` through OpenRouter and through the local LiteLLM proxy with `flai guard` and `permission_prompt` on. They are the only check that the guard and `permission_prompt` hold through a gateway (S-0351, S-0356), and each run spends on the gateway's key and fails when the provider refuses, as OpenRouter's 402 did on 2026-10-31. So they are the `gateway` tier of `system-flow.yaml`, a manual tier: no path selects it, and neither `flai test --all`, a close-out, nor the merge queue's batch runs it. It runs when you name it, `flai test gateway`, and on a schedule you set in the host's own scheduler; flai keeps no schedule for it. A gateway whose variables are unset is skipped, with a line naming what is missing, so a run with no key spends nothing.

A key out of credit fails its check with one finding that names the refusal, `OpenRouter refused the run for want of credit: API Error: 402 This request requires more credits…`, and none of the findings that follow from it, such as no `flai-check.md` written (S-0685). When OpenRouter's key reads no credit left under its limit before the run, the check fails the same way without starting `claude`, naming the limit and what remains. Adding credit to the key, or raising its limit at OpenRouter, clears it; that spend is yours. To skip the check instead, take the key out of the environment the run gets, such as `gateway.env` below.

What a run spends: the OpenRouter check raised its key's usage by about 0.09 USD in the batches of 2026-10-29 and 2026-10-30, which Claude Code counts as about 0.33 USD; the LiteLLM check runs on a free OpenRouter model and spends nothing, though Claude Code counts about 0.32 USD for it. `FLAI_TEST_GATEWAY_BUDGET`, 1.00 by default, is each check's `--max-budget-usd`, held to Claude Code's count, so it stops a check at a quarter to a third of that in OpenRouter's money. Give the OpenRouter key a credit limit of its own as well ([contributors guide](../contributors/index.md#gateway-checks)). A weekly run comes to about 0.40 USD a month at OpenRouter.

Keep the keys in a file only you can read, one `KEY=value` a line, such as `~/.config/flai/gateway.env` with mode 600:

```sh
OPENROUTER_API_KEY=sk-or-...
FLAI_TEST_GATEWAY_BUDGET=0.50
```

The LiteLLM check needs no line there: `scripts/env.sh` reads the proxy's address and virtual key from `.flai-cache/litellm/litellm.env`, which `scripts/litellm.sh up` writes. The tier runs `go test` and `claude`, so the scheduler's `PATH` must hold both, with `flai`; the paths below are examples, so put yours. With cron, Mondays at 06:00, from the main checkout:

```cron
0 6 * * 1  cd "$HOME/git/bytepunx/system-flow" && set -a && . "$HOME/.config/flai/gateway.env" && set +a && export PATH="$HOME/.flai/bin:/usr/local/go/bin:$HOME/.local/bin:$PATH" && flai test gateway >> .flai-cache/gateway.log 2>&1
```

With a systemd user timer, `~/.config/systemd/user/flai-gateway.service`:

```ini
[Unit]
Description=flai's gateway checks for system-flow

[Service]
Type=oneshot
WorkingDirectory=%h/git/bytepunx/system-flow
EnvironmentFile=%h/.config/flai/gateway.env
Environment=PATH=%h/.flai/bin:/usr/local/go/bin:%h/.local/bin:/usr/bin:/bin
ExecStart=%h/.flai/bin/flai test gateway
```

and `~/.config/systemd/user/flai-gateway.timer`:

```ini
[Unit]
Description=Run flai's gateway checks weekly

[Timer]
OnCalendar=Mon *-*-* 06:00:00
Persistent=true

[Install]
WantedBy=timers.target
```

Then `systemctl --user daemon-reload && systemctl --user enable --now flai-gateway.timer`, and `journalctl --user -u flai-gateway.service` shows each run. A user timer runs only while you are logged in unless `loginctl enable-linger` is set for you. Either way `flai test gateway` exits 1 when a check fails and prints its first findings, not the whole test log; run `scripts/gateway-smoke.sh` by hand for that.

`flai test gateway` needs a flai with S-0548. An older flai has no `manual` and takes `gateway` for a path: run `scripts/gateway-smoke.sh` from the checkout instead. While the merge queue, `flai serve`, or the MCP server runs an older flai, the tier's paths, the script alone, keep it out of every close-out and batch but those of a story that changes `scripts/gateway-smoke.sh`, and that flai's `flai test --all` runs it.

### Close-out jobs (S-0546)

`flai serve` runs a story's close-out as a job when the story's agent asks for it, with the MCP tool `verify` or `flai verify S-nnnn --job`, in every project it serves; it needs no host action ([The close-out job](../users/flai.md#the-close-out-job), [ADR-0229](../../design/adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)). The job runs `scripts/close-out.sh` in the story's worktree, or `flai verify --record-issues` where it has none, with no model, for at most two hours. Without `flai serve`, the request is withdrawn after ten seconds and the agent runs the close-out itself.

```bash
flai serve journal          # each job's start, and its end with verdict and duration
flai verify S-nnnn --last   # the result of the story's last run
```

**Where to look.** A job's files are under `.flai-cache/verify/jobs/` in the project's main checkout, on this host only:

| File | What it holds |
|------|---------------|
| `S-nnnn.request.json` | The agent's request, until `flai serve` takes it by renaming it `S-nnnn.taken.json` |
| `S-nnnn.held.json` | A request `flai serve` holds while an auto-upgrade waits for the running jobs to end, until it puts it back as `S-nnnn.request.json` after the restart ([ADR-0320](../../design/adrs/0320-the-auto-upgrade-drains-the-verify-pass-s-jobs-before-it-restarts-holds-new.md)) |
| `S-nnnn.answer.json` | `flai serve`'s answer: the job's id, or the verdict from the record, or why it refused |
| `S-nnnn.job.json` | The job: its id, story, asker, and start, and once it ended, its end, exit code, verdict, and the head commit it ended at |
| `S-nnnn.log` | The close-out's output |

`flai verify` keeps its record of each story under `.flai-cache/verify/`: the newest run as before, and each run on a clean worktree under its commit in `.flai-cache/verify/S-nnnn/<commit>.json`. A request at a clean commit that holds a passing verdict is answered from it, and nothing runs.

**The journal.** Each job's start and end are entries with the action `close-out` and the method `verify.job`. The start has the outcome `started`; the end has `done` for a pass and `failed` otherwise, with `verdict` (`passed`, `stopped`, `failed`, or `interrupted`) and `duration_ms`. An answer from the record is one end entry whose `detail` begins `from the record`. `flai stats` counts these entries per week ([Flow metrics](../users/flai.md#flow-metrics)).

**When `flai serve` restarts.** Stopping `flai serve` stops a running job and everything it started. When `flai serve` starts again, it ends each job it left running `failed`, with the verdict `interrupted`, journals that, and tells the story's agent with a `verified` event. Since S-0846 it then asks again, once, for each close-out and each rebase and resolve of a story still in review, with the same message, `all`, and `fresh`, so the job runs again without its agent; the journal's `interrupted` entry ends `; asked again`, and the new job's start says it was asked again by `flai serve`. A job that was itself asked again is not asked again a second time, and a request the agent already made wins ([ADR-0320](../../design/adrs/0320-the-auto-upgrade-drains-the-verify-pass-s-jobs-before-it-restarts-holds-new.md)). An auto-upgrade restart rarely comes to this: it waits for the jobs first, as [Keeping the host's flai current](#keeping-the-hosts-flai-current) says.

**A job that waits on another (S-0923).** A state job, the one `flai serve` runs as a story enters a state such as review, waits at its cluster step for the kluster pass to record the story's deploy and checks at its head. Its record, `S-nnnn.state.json` beside the files above, names what it waits on as `waits_on`: the kind, the story, the commit, since when, and the release whose upgrade holds the kluster pass's jobs, if one does. What you see and can do ([ADR-0358](../../design/adrs/0358-the-upgrade-s-drain-starts-a-kluster-job-a-running-state-job-waits-on-a-state.md)):

- **The branch moved.** When the story's branch no longer points at the job's head, even by a fast-forward, the job ends `stopped` with the outcome `head moved`, sends nothing back, and opens no thread. The log line is `state job ended as its branch moved`. `flai serve` starts a new state job at the new head within a minute, which deploys and checks that head.
- **A long wait.** A state or close-out job that has waited on another job for 15 minutes gets a thread on its story by `flai serve`, for you alone, titled `S-nnnn's state job <id> waits on another job`. It says what the job waits on and since when, and why it may not end soon: the upgrade that holds the kluster pass's jobs, or no record yet. No agent is started on it. `flai serve` resolves it once the job waits on something else or nothing, or ends, and does not open again one you resolved.
- **What you can do.** Read `flai kluster deployments` and `flai checks status S-nnnn` for what the kluster pass did at which commit. A new commit on the story's branch ends the job, and a state job starts at the new head. Sending the story back with `flai move S-nnnn <state> --reason "<why>"` ends it too. Otherwise it ends at `flai serve`'s limit, its step failed. `flai accept S-nnnn --dry-run` names the chain of waits under the blockers.

### The components host action (S-0438)

`flai serve` can run a Svelte sub-project's own Vite dev server, with flai's component harness, on your machine, because the dashboard's Components page asked ([ADR-0163](../../design/adrs/0163-flai-runs-a-sub-project-s-own-vite-dev-server-on-127-0-0-1-behind-the.md)). It runs the sub-project's own `vite`, from its `node_modules`, in its folder, with its own config, plugins, and dependencies, as you. It is a host action, off until you enable it:

```bash
flai serve enable components        # for the project in the working directory; --all-projects for every project
flai serve components idle 45m      # stop a dev server nobody looks at after this long; 30m by default
flai serve components max-servers 4 # at most this many dev servers at once per project; 3 by default
flai serve components show          # the idle time, the limit, and whether the action is on here
flai serve journal                  # every start and stop, refused ones included
flai serve disable components
```

The dev server listens on 127.0.0.1, on a port flai picks, and nowhere else. The Components page frames it directly, cross-origin, so it renders only in a browser on this host, as yours is at 127.0.0.1:4242. The dashboard's container never reaches the port, and a dashboard opened from another machine lists the components but cannot render them.

`flai serve` runs one dev server per project and sub-project, and one more per story whose worktree the page shows. It stops one that had no `components.status`, which the page asks while it is open, for `components.idle`, and every one when it stops. `flai serve components idle` takes a Go duration, such as `45m` or `2h`, for every project on this host, and applies at once, with no restart ([settings](settings.md#flai-configuration)). Vite's own output is dropped: `flai serve`'s log has each start, stop, and exit, and `components.status` keeps why a dev server failed to start or exited on its own, with its last lines, until one starts again.

**A story's worktree (S-0442).** The Components page can also show a story in progress or in review from its worktree. `flai serve` then runs a second dev server there, on a port of its own, beside main's. A worktree has no `node_modules`, so before its first start flai installs the sub-project's dependencies by the lock file the branch carries, the first it finds in the sub-project's folder or a folder above it up to the worktree's root: `pnpm install --frozen-lockfile`, `npm ci`, or `yarn install --frozen-lockfile`, run as you, for at most ten minutes. A failed install is the start's error, with the package manager's last lines. `flai serve` stops a story's dev server when the story leaves review, to done, cancelled, or back to in-progress, looking every five seconds, as well as on the idle stop. `components.max_servers` caps the dev servers running at once per project, main's and every story's together: 3 by default, for every project on this host, applied at the next start ([settings](settings.md#flai-configuration)). A start beyond it is refused, naming the ones that run. `flai components serve --story S-nnnn` runs a story's dev server by hand.

**Understand what enabling it means.** Whoever holds the dashboard token can start and stop a Svelte sub-project's dev server on your machine, as you. That runs the sub-project's code and its dependencies, its Vite config and plugins included, as its own dev server does, from the main checkout or from a story's branch, which an agent may have changed. In the main checkout nothing is installed: a sub-project without `vite` in its `node_modules` is refused with the fix, `npm install` or `pnpm install` in its folder. In a story's worktree flai installs exactly what the branch's lock file pins, which runs the packages' install scripts as you. Reading whether one runs and listing the components needs no action.

To run the same dev server by hand, without the action or `flai serve`, run `flai components serve` in a shell in the project. It stays in the foreground until Ctrl-C ([Render a component live](../users/flai.md#render-a-component-live)).

### The kluster host action (S-0577)

A project that runs on Kubernetes can name a local cluster, made by bytepunx/kluster with k3d and Docker, in the `kluster:` block of its `system-flow.yaml` ([kluster.md](../../design/system/kluster.md), [ADR-0254](../../design/adrs/0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md), [ADR-0259](../../design/adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)). The `kluster` host action is your consent to `flai serve` running that cluster's jobs on your machine and to the dashboard bringing it up or down and deploying into it. It is off until you enable it.

Set it up from the dashboard's Klusters page ([Klusters](../users/flaiover.md#klusters)). Its steps check the host's tools, turn the action on, choose the cluster's profile, set the deploy commands, and bring the cluster up. The same from a shell:

```bash
flai serve enable kluster     # for the project in the working directory
flai serve actions            # what each action allows, and where it is on
flai serve disable kluster    # tears nothing down
```

- Enabling it for a project with no `kluster:` block writes one, naming only `config: kluster.yaml`, and writes `kluster.yaml` at the repository root when it is absent: the cluster named after the project with `-local`, the provider `k3d`, and the profile `spire`. It commits those two files alone, unless the project sets `dashboard.autocommit: false`. `--all-projects` writes no block.
- A block with no `deploy` is a cluster whose deploys are not set up yet. It comes up and goes down, and `flai serve` deploys and promotes nothing for it until `kluster.deploy` is set, from the Klusters page or with `flai manifest set`.
- The dashboard's Features page and the Klusters page turn it on and off, through `flai serve enable` while the `settings` host action is on.
- With the action on, `flai serve` runs the jobs below, and the dashboard's Ops pages bring the cluster up or down, deploy, tear down, or promote, and start or stop port-forwards.
- `flai kluster up`, `down`, `status`, `deploy`, `teardown`, `promote`, and `deployments` work from your shell whatever the action says ([Run a project's kluster](../users/flai.md#run-a-projects-kluster)). `flai guard` refuses every agent the ones that write.

**What stays outside the dashboard.** Two steps, both on the host: turning the `settings` host action on, and installing Docker, `kluster`, and `kubectl`. The list of [what you still do in a shell](#what-you-still-do-in-a-shell) says why each stays.

The project's build, deploy, and teardown scripts are the project's code. The Klusters page's **Write these with an agent** makes a backlog story for an agent to write them and name them in the block, for you to review and accept.

**Port-forwards.** The Deployments page starts and stops a port-forward per service port of a namespace. `flai serve` runs each as `kubectl port-forward`, bound to `0.0.0.0` on a free port of the host, so that a flai hosted elsewhere can reach it (your answer 3 on TH-0861). A running forward is reachable by anything that can reach the host's network, with no sign-in of its own. Forwards end when `flai serve` stops. A teardown from the dashboard stops its namespace's forwards first; a teardown by `flai serve`'s own pass ends them when `kubectl` exits.

**What `flai serve` runs while it is on.** It looks at the project once a minute, and at once when it starts serving it. It runs one job at a time per project, in the order their causes came, with no model:

| When | What it runs | From |
|------|--------------|------|
| A story enters a state whose `runs:` names `deploy`, review on the baseline | A deploy into the story's namespace, such as `s-0579`: `build`, the image load, `deploy`, then the checks when the state names them | The story's worktree, at the head the state's job left after it rebased the branch onto main |
| A story in such a state gets a new head | A deploy again, in place | The worktree, at the new head |
| A story enters a state whose `runs:` names `checks` and no `deploy` | A checks run against its namespace, when the namespace is deployed at the head | The worktree |
| A story is cancelled, or moved back to ready or backlog | A teardown: `teardown`, then the namespace deleted | The worktree, or the main checkout when it is gone |
| A story is accepted | A teardown of its namespace, then a promotion of main's head into the default namespace | The teardown as above; the promotion in `.flai-cache/kluster/main` |
| A deploy finds the cluster absent | `kluster up` first, its output to `.flai-cache/kluster/up.log` | The main checkout |

- The cluster runs only in a state whose `runs:` names its steps, as `runs: {kluster: [deploy, checks]}`, and in no other (S-0810). The baseline names them on review alone, so on the baseline a story is deployed on entering review, as before. The deploy and the checks are the last steps of the job `flai serve` runs on entering the state, which rebases the branch onto main and runs the state's suites first ([kluster.md](../../design/system/kluster.md#what-happens-when)). A state of your own gets them only when your workflow file names them there ([Change the board](runbooks/change-the-board.md#name-the-suites-a-step-runs)).
- The job skips a cluster step it cannot run, and records why: no `kluster:` block, no `deploy`, this action off, or no agent namespace free for a story in a state of the `active` kind; for the checks, also the `checks` action off or no checks named. A skip never holds the story. So turning the action off, or a project with no cluster, holds no story on entering review.
- A head is deployed once in a state. A deploy that failed at a head is not tried again in that state until the story's head changes, or the story comes back to the state after a send-back.
- A story never deployed is not torn down. Acceptances seen at one look promote once. An acceptance made while `flai serve` was stopped, or while the action was off, promotes nothing; run `flai kluster promote` then.
- A job that finds another holding kluster's lock, such as `flai kluster deploy` in your shell, waits for the next look.
- Before each deploy, teardown, promotion, and checks run, flai checks that the kept kubeconfig, `.flai-cache/kluster/kubeconfig`, still reaches the cluster (S-0891). That fails when the cluster's k3d containers restarted and its API port moved. flai then writes the kubeconfig again, with each story namespace's own, while the cluster runs, so you need not run `flai kluster up` for it. `flai serve` logs `kluster kubeconfig healed before a checks run` when a checks run heals it. A heal that fails ends the job, naming `flai kluster up` ([kluster.md](../../design/system/kluster.md#the-projects-cluster)).
- The host journal records each job's start and its end, done or failed, under the action `kluster`, with the story, the namespace, the commit, and the step that failed.
- `flai serve` never takes the cluster down. Turning the action off starts no job and tears nothing down.

**Checks against the namespace.** A checks run for a story whose namespace was deployed and passed at the story's head gets the namespace's variables in each check's environment: `KUBECONFIG`, `FLAI_KLUSTER_CONTEXT`, `FLAI_KLUSTER_NAMESPACE`, and the rest that [kluster.md](../../design/system/kluster.md#the-steps-and-their-variables) lists. This holds whether `flai checks run`, the review page, or `flai serve` starts the run. `flai checks run` then says so on standard error, and the run's log starts with the namespace. With the `checks` host action on and checks named, `flai serve` runs the story's checks itself after each deploy that passes, in the same job. A story's agent may also ask for its own story's checks run alone while the story is in progress, with `flai checks run S-nnnn --job` or the MCP tool `kluster_checks`: `flai serve` runs it in the same queue, after the jobs ahead of it, records who asked in the checks status, and opens no thread when it fails ([kluster.md](../../design/system/kluster.md#the-requests-s-0660-s-0661)). Any other run gets no variables and runs as before.

**When something fails.** A failed deploy or checks run sends the story back by the send-back transition out of its state, review to in-progress on the baseline, and starts its agent with the `agent` action on ([When a story's deploy or its checks fail](../users/flai.md#when-a-storys-deploy-or-its-checks-fail)). A failed teardown or promotion moves nothing. `flai serve` opens one thread, written by `flai serve`, and adds an entry to it when the next attempt fails too:

| What failed | The thread is on | It names | It is resolved when |
|-------------|------------------|----------|---------------------|
| A deploy | The story | The step, its exit code, the commit, and the step's log under `.flai-cache/kluster/logs/<namespace>/` | A later deploy of the story passes |
| The checks against the namespace | The story | The outcome, the check it ended at, the commit, and the checks log | A later checks run there passes |
| A teardown | The story, or `system-flow.yaml` once the story is archived | The step, its exit code, the commit, and the log | A later teardown passes. A failed teardown is tried again only once the story moves |
| A promotion | `system-flow.yaml` | Main's commit, the step, its exit code, and the log | A later promotion passes. The next acceptance promotes again |

`flai kluster deployments` lists every namespace's last job and outcome. The dashboard's Deployments page shows the same, with each build and step's log as it is written: the page reads it through the host method `kluster.log`, about once a second while the step runs, from `.flai-cache/kluster/logs/<namespace>/` ([kluster.md § The Deployments page](../../design/system/kluster.md#the-deployments-page)).

**Understand what enabling it means.** Whoever can change the project's `build`, `deploy`, and `teardown` commands, on main or on a story's branch, then runs them on your machine, as you, against a cluster that holds the project's shared services and their data.

### The host host action (S-0106)

`flai host` can restart `flai serve` or the MCP servers, and can install the newest flai and restart everything on it, because the dashboard asked. It is a host action, off until you enable it:

```bash
flai serve enable host      # for the project in the working directory; --all-projects for every project
flai serve journal          # every start, stop, restart, and upgrade asked for, refused ones included
flai serve disable host
```

**Understand what enabling it means.** Whoever holds the dashboard token can then stop, start, or restart `flai serve` and every project's MCP server on this host. A stopped `flai serve` cuts the dashboard off until someone starts it again in a shell (`flai serve start`). They can also have the host download the newest flai release with your GitHub credentials (`GITHUB_TOKEN`, `GH_TOKEN`, or `gh auth token`), install it over the flai on this host, and restart on it. It installs only a published release, checked against its checksum, never a binary the dashboard sends. Since S-0298 they can also choose which published release, an earlier one included, from the Updates page's Versions list; the host installs it and restarts exactly as for the newest ([update runbook](runbooks/update.md#flai)). Reading the host's status, whether a newer flai exists, and the list of published releases needs no action.

### The plan host action: the planner (S-0208)

`flai serve` can start the planner for an epic or a story, on your machine, as you, because you asked: `flai plan <id>` in a shell, **Plan** on the item's page, or the MCP tool `plan` from your own agent ([ADR-0082](../../design/adrs/0082-flai-serve-starts-the-planner-for-an-epic-or-a-story-behind-the-plan-host.md)). It is a host action, off until you enable it:

```bash
flai serve enable plan      # for the project in the working directory; --all-projects for every project
flai plan E-0016            # start the planner for an epic or a story
flai serve journal          # every planner started, or that could not be
flai serve disable plan
```

**Understand what enabling it means.** Whoever holds the dashboard token can start the planner for any epic or story that is open, on your machine, as you, with the planner's agent (`planning.agent` in `system-flow.yaml` over `agent`) and the harnesses and command you set with `flai serve agent`. One planner runs per item at a time, and it does not count against the in-progress limit, so each start spends what one agent session costs. A run on an epic drafts the stories and their tasks (S-0300), so one run on an epic now writes more, and costs more, than it did. The planner runs in the project's main checkout. It may write work items and threads through flai, and `flai guard` refuses it everything else: moves past backlog, finalizing a draft, acceptance, publishing, git's writes, and Claude Code's file edits. That holds only while `.claude/settings.json` runs the guard on `Edit|MultiEdit|Write|NotebookEdit` for a planner's session, as the template's does, and `flai` on `PATH` has the planner's rules. An agent `flai serve` started cannot start a planner through MCP.

**Where to look.** The run is kept in `serve/agents.json` under `plans`, its output in `serve/agents/<key>-planner-<time>.log`, and what it did and cost in `wip/agents/planner.md`. `flai hostapi agent.status` lists the runs as `plans`. A planner asks you in a thread on its item and waits for the answer. One that ended before you answered is recorded as `asked` and is not started again by the answer: ask for another run. While the planner's provider is out of budget, `flai plan` is refused and the queue waits ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)).

### The orchestrate host action: the orchestrator (S-0218)

With `orchestrate` on, `flai serve` runs the orchestrator for the project, on your machine, as you, one run at a time ([ADR-0087](../../design/adrs/0087-flai-serve-runs-one-orchestrator-per-project-behind-the-orchestrate-host-action.md)). Each run is for reasons and ends when it has acted on them ([ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md)). Turning the action on starts one run. After that, `flai serve` queues as reasons the events the orchestrator's role file names, such as a story moved to review or a thread that awaits it or you, and starts one run `orchestration.coalesce` (`30s`) after the first, with every reason queued. Reasons that arrive during a run start the next one when it ends. `orchestration.schedule`, unset by default, adds a periodic look every so often, such as `2h` or `1d`. `orchestration.quiet_hours`, unset by default, is a span of the day, such as `22:00-07:00` in this host's local time, in which only you start the orchestrator: what comes meanwhile waits for the span to end ([Quiet hours](../users/flai.md#quiet-hours)). A run still going after `orchestration.run_timeout` (`20m`) is stopped and logged. Turning the action off stops the run going. It is off until you enable it:

```bash
flai serve enable orchestrate    # for the project in the working directory; --all-projects for every project
flai serve journal               # every start, with its reasons, end, failure, and stop
flai serve disable orchestrate   # stops the run
flai serve orchestrate stop      # stops the run and holds it stopped while the action stays on
flai serve orchestrate start     # starts a run now, lifting a hold
```

With the action on, anyone with the dashboard's token can also Stop and Start the orchestrator on its Orchestrator page (S-0228). A stop holds it stopped: `flai serve` does not start it again until it is started, or the action is turned off and on. A start runs it at once, held or not, and is refused while a run is going ([Running the orchestrator](../users/flai.md#running-the-orchestrator)).

**Understand what enabling it means.** Each run is an agent session with the orchestrator's agent (`orchestration.agent` in `system-flow.yaml` over `agent`), so it spends on each run. An idle project starts none. It does not count against the in-progress limit. What it may do is what `orchestration.permissions` in `system-flow.yaml` turns on, each off by default, set with `flai manifest set` or, while `settings` is on, on the dashboard's Orchestrator page ([the settings host action](#the-settings-host-action-changing-the-hosts-settings-from-the-dashboard-s-0105)): with none on, it reads, logs, and asks you on threads. `flai guard` refuses it every call outside them, names the permission the call needs, and logs the refusal; that holds only while `.claude/settings.json` runs the guard, on `Edit|MultiEdit|Write|NotebookEdit` too for an orchestrator's session, as the template's does, and `flai` on `PATH` has the orchestrator's rules. On `claude-code`, flai generates its definition from its role file, `design/workflows/roles/orchestrator.md`, at every start, and needs nothing under `.claude/agents/` ([Defining a role](#defining-a-role-s-0414)). The permissions and what each allows are in [Running the orchestrator](../users/flai.md#running-the-orchestrator).

**Understand what each permission means** (S-0219, S-0328, S-0523). Six of them let it plan, move, order, and value work without you. Each but `set_cost_of_delay` acts on what one flai command prints, and flai, not only the guard, refuses the orchestrator what the permission does not cover:

| Permission | Turning it on lets the orchestrator | It never |
|------------|-------------------------------------|----------|
| `plan_backlog_epics` | Have `flai serve` start the planner, one at a time, for each epic `flai plan --candidates` lists: a backlog epic with no stories, or an open epic whose stories are all done or cancelled ([ADR-0366](../../design/adrs/0366-flai-serve-starts-the-planner-for-each-epic-and-story-that-lies-unplanned-in.md)). It does so within about a minute of the epic being left alone, with no orchestrator run. Each run is an agent session you pay for, recorded with the trigger `backlog`, or `orchestrator` when the orchestrator asked for it. The `plan` host action must be on too, and the orchestrator not held stopped | Plans a story, which is `plan_backlog_stories`'s, an epic the candidates do not list, or one whose planner runs or awaits your answer |
| `plan_backlog_stories` ([ADR-0119](../../design/adrs/0119-with-plan-backlog-stories-on-the-orchestrator-asks-the-planner-for-each-backlog.md)) | Have `flai serve` start the planner in the same way, after the epics, for each backlog story `flai plan --candidates` lists for lacking touches, a forecast duration, a cost of delay value, or a task. Settle the threads that story's planner opens, whatever `answer_threads` says: approve its plan, answer its questions, and resolve each. When it asks for a backlog story's first cost of delay input, while neither the story nor its epic has any, take the figure it recommends unless the thread or the story gives reason for another, and set it. That is a money decision made without you; each is logged in `wip/agents/orchestrator.md`. The `plan` host action must be on too | Plans a story the candidates do not list, or one whose planner runs, awaits an answer, or ended with nothing changed since. Sets a cost of delay value, removes an input, gives an epic or a story past the backlog inputs, changes inputs a story or its epic already has, which are `set_cost_of_delay`'s, or changes anything else of the story. Confirms a recommendation, or answers an epic's planner's threads beyond what `answer_threads` allows |
| `set_cost_of_delay` ([ADR-0224](../../design/adrs/0224-orchestration-permissions-set-cost-of-delay-off-by-default-lets-the.md)) | Add or change the cost of delay inputs, `revenue_per_week`, `penalty_per_week`, and `time_lost_per_cycle`, of any epic or story that is not done, cancelled, or archived, whether or not it or its epic has inputs already, for a figure you decided on a thread: your answer, or a recommendation you confirmed. flai cannot tell where a figure came from, so that is the convention's rule, and turning it on lets it change inputs you set; each is logged in `wip/agents/orchestrator.md` | Sets a cost of delay value, removes an input, changes anything else of the item, or sets inputs on a task or on an item done, cancelled, or archived |
| `finalize_drafts` | Finalize a draft story that `flai promote --drafts` finds complete and it judges consistent; the story's `finalized` block names the orchestrator | Changes anything else of an item, or finalizes a draft that lacks a section, a goal, a criterion, a touch, a forecast, or a cost of delay value. It opens one thread on such a draft instead |
| `promote_to_ready` | Move the stories `flai promote --candidates` lists to `ready`, in policy order, while the ready column is under its WIP limit. With the `agent` host action on, `flai serve` then starts their agents | Moves a draft, a held story, a story without a forecast or a cost of delay value, or any story while ready is full |
| `order_ready` | Rewrite the ready column's order by `orchestration.policy`, `flai order --by <policy> --apply`, after each change to it | Places a story by hand. A story you placed in the last day, by `flai order` or a drag, keeps its place ([ADR-0088](../../design/adrs/0088-board-md-records-who-placed-a-story-by-hand-and-when-and-a-policy-s-order-keeps.md)) |

**Letting it accept ends the board's wait on you** (S-0221, S-0296). A story in review holds no other story by overlap, but two waits remain on its acceptance: a ready story that names it in `after:`, and every ready story while review is full. While you alone accept, they last as long as you are away. To end them, turn on the `orchestrate` action and set `orchestration.permissions.accept_reviews` to `true` in `system-flow.yaml`, with `flai manifest set orchestration.permissions.accept_reviews=true` or on the Orchestrator page. The orchestrator then accepts a story in review once its verifier passed at the branch head and nothing blocks it ([When the orchestrator accepts](../users/flai.md#when-the-orchestrator-accepts)), and the stories waiting on it start without you. A story it cannot vouch for stays in review with a thread saying what is missing, and waits for you; so does one you keep to review by leaving a thread open on it ([What waits on an acceptance](../../design/system/workflow.md#what-waits-on-an-acceptance-s-0296)).

**No removal to keep** (S-0868, [ADR-0339](../../design/adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md)). flai does not check whether a story's rebased branch removes lines main added. No such story waits for you, and the orchestrator has no removal to keep. What the rebased branch holds is what is accepted, so read the diff of a story you accept. `orchestration.permissions.keep_removals` is retired: a manifest that still sets it reads with no error, and it grants nothing.

Whatever you turn on, it never edits a file, commits, works a story, or moves a story anywhere but `ready`, except to `done` when it accepts one under `accept_reviews`. It logs each action in `wip/agents/orchestrator.md` with the figure flai gave behind it. A refusal ends that attempt: it is logged and not retried until something changes, and it asks you on a thread when it needs you.

**Where to look.** The run is kept in `serve/agents.json` under `orchestrator`, its output in `serve/agents/<key>-orchestrator-<time>.log`, and its decisions and the guard's refusals in `wip/agents/orchestrator.md`. `flai hostapi agent.status` shows the run as `orchestrator`, and the dashboard's Activity page shows it with its stream. The journal names each run's reasons. A run stopped for `orchestration.run_timeout` is logged as `stopped: ran past orchestration.run_timeout (20m)`, and counts as stopped, not failed. A run that ended on the usage limit is not started again after a minute: `flai serve` waits for the provider's limit to reset, with the reasons kept queued, and `flai serve orchestrate start` is refused until then ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)).

### The analyze host action: the analyzer (S-0223)

`flai serve` can start the analyzer for the project, on your machine, as you: because you asked, with `flai analyze` in a shell or the MCP tool `analyze` from your own agent, and each time `analysis.schedule` in `system-flow.yaml` comes round, while its role file's `trigger` names it, as the baseline's does ([ADR-0099](../../design/adrs/0099-the-analyzer-runs-behind-the-analyze-host-action-and-writes-one-report-under.md)). The host API's `analyze.run` starts it for a dashboard too. It is a host action, off until you enable it:

```bash
flai serve enable analyze      # for the project in the working directory; --all-projects for every project
flai analyze --focus risk      # bottlenecks, intent, or risk; all three without --focus
flai serve journal             # every analyzer started, or that could not be
flai serve disable analyze     # no more runs, asked for or scheduled
```

**Understand what enabling it means.** Whoever holds the dashboard token can start the analyzer whenever none runs, on your machine, as you, with the analyzer's agent (`analysis.agent` in `system-flow.yaml` over `agent`) and the harnesses and command you set with `flai serve agent`. One analyzer runs per project at a time, and it does not count against the in-progress limit, so each start spends what one agent session costs. With `analysis.schedule` set, `flai serve` starts one each time the schedule comes round, without asking you; unset, it never does. Turning the action off starts no more runs; it does not stop one under way. The analyzer runs in the project's main checkout. It reads the metrics, the design, the code, and the issues, writes one report under `design/analysis/`, and adds it to the folder's README. It files each actionable finding as an issue, or bumps the open issue that records it, through `flai issue new` and `bump`. `flai guard` refuses it every other edit, any write to a work item, making a story from an issue or closing one, and git's writes. That holds only while `.claude/settings.json` runs the guard on `Edit|MultiEdit|Write|NotebookEdit` for an analyzer's session, as the template's does, and `flai` on `PATH` has the analyzer's rules; the analyzer's definition gives it `Edit` and `Write`, so a project that keeps older settings has nothing that keeps its edits to its folder. On `claude-code`, flai generates its definition from its role file, `design/workflows/roles/analyzer.md`, at every start, and needs nothing under `.claude/agents/`. An agent `flai serve` started cannot start the analyzer through MCP.

**Where to look.** The run is kept in `serve/agents.json` under `analyzer`, with its focus, what started it, and the report it wrote; its output is in `serve/agents/<key>-analyzer-<time>.log`, and what it did and cost in `wip/agents/analyzer.md`, whose entry names the report or says none was written. `flai hostapi agent.status` shows the run as `analyzer`. A run that wrote no report is recorded as `failed`. The reports are under `design/analysis/`, which the dashboard's Docs page shows. The analyzer asks you in a thread on its report when it needs an input of yours. While the analyzer's provider is out of budget, `flai analyze` is refused, and a scheduled run waits until the hold ends ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)).

**The schedule can start a formula instead (S-0424).** Set [`analysis.formula`](settings.md#project-manifest) with `flai manifest set analysis.formula=analysis-cadence`, or on the Analyzer page, and each time `analysis.schedule` comes round with `analyze` on, `flai serve` makes that formula's instance, in ready and committed, in place of starting the analyzer. The instance is a story: a story's agent works it within the in-progress limit, and you accept it. The template's `analysis-cadence` runs the analyzer, which still needs `analyze` on, then lists the open issues its report names, so you choose at its acceptance which become stories. The journal has each instance under `formula`, started by `analysis.schedule <spec>`. `flai manifest set` refuses, and `flai check` reports, a name no formula file defines, and a formula with an input that has no default.

### The curate host action: the curator (S-0431)

`flai serve` can start the curator for the project, on your machine, as you, because you asked: with `flai curate` in a shell or the MCP tool `curate` from your own agent ([ADR-0196](../../design/adrs/0196-the-curator-runs-behind-the-curate-host-action-and-takes-in-what-the-archive.md)). The host API's `curate.run` starts it for a dashboard too. While the action is on, `flai serve` also starts it on its own on what its role file's `trigger` names, which in the baseline is after each acceptance, once more after a run for the stories accepted during it, and each time `digest.schedule` comes round, if you set one (S-0432, [ADR-0199](../../design/adrs/0199-the-curator-runs-after-acceptances-coalesced-and-on-digest-schedule-marks.md)). It is a host action, off until you enable it:

```bash
flai serve enable curate         # for the project in the working directory; --all-projects for every project
flai curate                      # since its last run, or everything on its first
flai curate --since 2026-10-01   # since a day in UTC, or an RFC 3339 time
flai serve journal               # every curator started, or that could not be
flai serve disable curate        # no more runs
```

**Understand what enabling it means.** Whoever holds the dashboard token can start the curator whenever none runs, on your machine, as you, with the curator's agent (`digest.agent` in `system-flow.yaml` over `agent`) and the harnesses and command you set with `flai serve agent`. One curator runs per project at a time, and it does not count against the in-progress limit, so each start spends what one agent session costs: an acceptance costs one run, and a burst of acceptances two. A start refused, such as while a curator runs, is logged in flai serve's log and not tried again. A run that ends on the harness's usage limit is different: until the limit resets, `flai serve` starts no curator on its own and holds the acceptances that come meanwhile, then starts that run again once, with them ([ADR-0214](../../design/adrs/0214-a-curator-run-that-ends-on-the-harness-s-usage-limit-is-recorded-failed-with.md)). Acceptances while the action is off start nothing, then or later. Turning the action off starts no more runs; it does not stop one under way. The curator runs in the project's main checkout. It reads what the archive and the threads gained since its last run with `flai digest harvest`, and writes digest entries under `design/digest/` with `flai digest new` and `edit`. In every run it marks absorbed, with `flai digest absorb`, the entries a design document now records, and runs `flai digest compact`, which compacts to their title the entries no work item, narrative, or thread cited within `digest.compact_after`, 30 days unless you set it. It deletes nothing, and leaves what it wrote uncommitted ([Absorb and compact the digest](../users/flai.md#absorb-and-compact-the-digest)). `flai guard` refuses it every file edit, `flai digest seed`, any write to a work item or an issue, and git's writes. That holds for file edits only while `.claude/settings.json` runs the guard on `Edit|MultiEdit|Write|NotebookEdit` for a curator's session, as the template's does, and `flai` on `PATH` has the curator's rules; the curator's definition gives it no `Edit` or `Write`. On `claude-code`, flai generates its definition from its role file, `design/workflows/roles/curator.md`, at every start, and needs nothing under `.claude/agents/`. An agent `flai serve` started cannot start the curator through MCP.

**Where to look.** The run is kept in `serve/agents.json` under `curator`, with its since, what started it (`asked`, `accepted S-0042`, or `schedule daily`), and the entries it wrote or changed; its output is in `serve/agents/<key>-curator-<time>.log`, and what it did and cost in `wip/agents/curator.md`, whose entry names those entries. `flai hostapi agent.status` shows the run as `curator`. A run that exited with an error is recorded as `failed`; one that found nothing to take in has `worked`. A run that ended on the usage limit is `failed` too, its `why` naming the limit and its reset time, which is also its `resets_at`; it logs no activity. The run started again at the reset has `retry: true`. If that ends on the limit too, or the harness names no reset time, `flai serve` opens one thread to you on `system-flow.yaml`, recorded as the run's `limit_thread`, and retries no more: `flai curate`, the next acceptance, or `digest.schedule` starts it again. The hold and the retry are read from `serve/agents.json`, so they survive a restart of `flai serve`. The curator asks you in a thread on the item an entry's source comes from when the entry needs your judgement. While the curator's provider is out of budget, `flai curate` is refused, and the acceptances, the schedule, and the retry wait until the hold ends ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)).

### Strategic agents in a container (S-0509)

The planner, the orchestrator, the analyzer, the curator, and a role your project defines (S-0705) run in a container from the agent images when their agent's harness is `container`: `planning.agent`, `orchestration.agent`, `analysis.agent`, `digest.agent`, or `roles.<name>.agent` in `system-flow.yaml` ([The strategic agents in a container](../users/flai.md#the-strategic-agents-in-a-container)). They use the image, network, and login you set with `flai serve agent harness container`, as a story's agent does. The decision is [ADR-0247](../../design/adrs/0247-a-strategic-agent-s-container-mounts-the-main-checkout-read-write-at-its-host.md).

**Understand what it mounts.** A story's container sees its worktree. A strategic agent's sees the whole main checkout:

| Mounted | Mode |
|---------|------|
| The main checkout, at its host path, as the working directory | read-write |
| Its `.git/hooks`, which `flai serve` makes when missing | read-only |
| Its `.git/config`, without which `flai serve` refuses the start | read-only |
| The role's cache folder, `.flai-cache/agents/<role>`: `plan`, `orchestrate`, `analyze`, or `curate`, or a defined role's name | read-write |
| Your Claude login folder, at `/run/claude-login` | read-only |

Never your home, `~/.ssh`, `~/.flai`, or the Docker socket. So the container narrows the rest of your machine away, not the checkout. `flai guard` runs inside it from the checkout's `.claude/settings.json` and holds each role to what it holds it to on the host. In this repository that hook runs `scripts/flai.sh guard`, which builds flai with the project layer's `go`; when it has no `go` or the build fails, it runs an older `bin/flai` or the image's flai, and with neither it exits 127 and the hook refuses the call ([ADR-0280](../../design/adrs/0280-scripts-flai-sh-guard-runs-an-older-bin-flai-or-else-the-installed-flai-when.md)). A shell command the guard does not see can still write any file of the checkout, `.git` and every story's worktree under `.flai-cache` among them, but not `.git/hooks` or `.git/config`. `.git/config` can name commands git runs on your host, such as `core.fsmonitor`, so it is read-only, and a git command in the container that writes it fails ([ADR-0281](../../design/adrs/0281-a-strategic-agent-s-container-mounts-the-main-checkout-s-git-config-read-only.md)). If your checkout has no `.git/config` file, `flai serve` refuses the start and names the file: repair the checkout, or run the agent on another harness.

**Find or stop it.** The container is named `flai-agent-<role>-<session>`, a defined role's by its name, as its cache folder is; `docker ps --filter name=flai-agent-` lists them. `flai serve` stops the orchestrator's by name, `docker stop flai-agent-orchestrate-<session>`, when you turn `orchestrate` off, when a run passes `orchestration.run_timeout`, and on `flai serve orchestrate stop`. The journal says what happened to the container.

**Where a story's code runs.** The orchestrator verifies and accepts on your machine, through MCP, never in its container ([ADR-0278](../../design/adrs/0278-the-orchestrator-accepts-through-an-mcp-tool-that-runs-flai-accept-on-the-host.md)). It verifies with the MCP tool `verify` and reads the verdict with `flai verify S-nnnn --last`. It accepts with the MCP tool `accept`, which runs `flai accept --by orchestrator` in `flai serve`'s MCP server with your host configuration, so an acceptance's `fix_command` runs in the main checkout on your machine, as yours does. The close-out it asks for with `verify`, and the merge queue's batch, run in `flai serve` on your machine: the close-out by the story's own harness, so a container story's verify runs in that story's container ([ADR-0274](../../design/adrs/0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)), and the batch in the main checkout after an acceptance decision.

**What it cannot do there.** The container's flai has no host configuration of yours: its `FLAI_CONFIG` is in the cache folder, so it cannot tell whether the merge queue batches. So the orchestrator's shell `flai accept`, `--dry-run` included, and a `flai verify` that runs tiers refuse in its container, naming the MCP tools `accept` and `verify`; `flai verify --last` and `--job` still run ([strategic-agents.md § In a container](../../design/system/strategic-agents.md#in-a-container-s-0509)). A role your project defines whose name is `plan`, `orchestrate`, `analyze`, or `curate` is refused on `container`, since its cache folder would be that built-in role's: rename it, or run it on another harness.

### Defining a role (S-0414)

The planner, the orchestrator, the analyzer, and the curator are each written down as a role file, `design/workflows/roles/<name>.md`, which the template ships ([ADR-0207](../../design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). A role you define is a file of your own there, in a story you accept. Its front matter names the role, the host action that gates it, what starts it, the items a run takes, its topics, the calls `flai guard` allows it, the calls only your settings allow, each under the setting that allows it, and the fields flai generates its harness definition from; its body is the definition's prompt. ADR-0207 lists every field, condition, and gated call, and the folder's `README.md` lists the roles.

```bash
flai role list            # every role, its action, triggers, calls, and permissions
flai role show <name>     # one role, with its harness definition and its prompt
flai role definition <name>   # the Claude Code agent file flai generates for it
flai role definition --write  # every built-in role's, into .flai-cache/agents/, with the links to make
flai check                # roles.file, roles.grant, and roles.definition on a file that falls short; roles.baseline, advisory, on a built-in role's file you lack
```

**Understand what a role file means.** A defined role runs as you, as the built-in roles do: on your machine, as your user, with your git and forge credentials, the provider's key, and every file you can read ([Starting an agent when a story becomes ready](#starting-an-agent-when-a-story-becomes-ready) says what that environment holds). `flai guard` holds it to its file for flai's MCP tools, flai and git command lines, and file edits. It does not judge another program the session runs through `Bash`, so a role given `Bash` has your shell. A role file is code you run: review a change to one as you would a script's, and let it reach main only through a story you accept. No role may edit `design/workflows/`, so a role cannot widen itself. `flai check` refuses a file that grants an acceptance, a publish, a move past backlog, finalizing a draft, or cost of delay inputs outside the permission that gates it.

`flai guard` reads each role's rules from its file (S-0416), and `flai serve` starts a role you define when you ask for it (S-0417, below). Since S-0553 it generates each one's whole harness definition from its role file at every start: the description, the tools, the model, and as the prompt the body, with your additions below the marker; without the file it runs flai's baseline. So you change a built-in role's prompt or definition in its role file alone, never in `.claude/agents/` ([ADR-0236](../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md)). Since S-0418 it also starts one on the events and schedules its file's `trigger` names ([Giving a role you define a trigger](#giving-a-role-you-define-a-trigger-s-0418)).

**What a built-in role is told, and when it starts (S-0554).** Each run of a role is also told what this run is for: its start prompt. Since S-0554 that is the role file's `start` field, a template flai fills in with the run's item, its reasons, the analyzer's focus, and the like ([ADR-0250](../../design/adrs/0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md); the roles folder's `README.md` lists the fields). `flai serve` also starts the planner, the analyzer, and the curator only on the entries their files' `trigger` names, as it starts the orchestrator. The baseline files name what started each before: the planner on a stale story's edit, on an acceptance, a cancellation, or a reorder while `planning.replan` is `agent`, and on `planning.schedule`; the analyzer on `analysis.schedule`; the curator on an acceptance and on `digest.schedule`. Through a story you accept:

- **To tell a built-in role more on every run**, add a `### Start prompt` section under `## Project additions` in its file, below the marker. flai appends it to the start prompt, and `flai upgrade` keeps it.
- **To stop a built-in role starting on something**, take that entry out of its file's `trigger`. Without `{schedule: planning.schedule, when: each-ready-story}`, for one, the planner plans nothing when `planning.schedule` comes round. The forecasts are still replayed under `planning.replan`.
- **An edit of `start` or `trigger` itself** lasts only until the next `flai upgrade`, which brings the template's front matter back. To change either for good, turn the role's action off and define a role of your own.

`flai check` reports a start prompt that does not parse, or names a field flai does not fill in, and a trigger entry the role's launcher in `flai serve` does not serve.

**A session you start by hand.** `flai serve` passes a role's definition to the session it starts, but a Claude Code session you start yourself, with `claude --agent planner` or from your IDE, reads `.claude/agents/<name>.md`. The template ships none for the four built-in roles. Once per project, run `flai role definition --write`, which writes each built-in role's definition to `.flai-cache/agents/<name>.md`, git-ignored, and prints a command like this for each one whose `.claude/agents/<name>.md` is not yet a link to it:

```bash
ln -sf ../../.flai-cache/agents/planner.md .claude/agents/planner.md
```

Run each command it prints and commit the links: flai writes nothing under `.claude/`. A project made from the template before S-0553 has a copy of each of the four there. Replace each copy with its link the same way; until then `flai check` holds each copy to its role file and reports `roles.definition` on one that differs. After a role file changes, run `flai role definition --write` again so that a session you start by hand reads the new definition; `flai serve` needs no such step. In a checkout where it has not run, such as a fresh clone or a story's worktree, the links dangle and a session you start there has no planner, orchestrator, analyzer, or curator: Claude Code refuses `--agent` with `not found`.

### The host action a role names: running a role you define (S-0417)

`flai serve` can start a role you define in a role file, on your machine, as you, because you asked: `flai role run <name> [<item>]` in a shell, or the MCP tool `role_run` from your own agent ([ADR-0207](../../design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). The host API's `role.run` starts it for a dashboard too. It runs behind the host action its file names, such as `review`, off until you enable it:

```bash
flai role list                            # every role, each with its action
flai serve enable review                  # for the project in the working directory; --all-projects for every project
flai role run reviewer S-0042             # on an item, for a role whose file takes one
flai role run auditor --input focus=docs  # on none, with an input its prompt names
flai serve journal                        # every run started, ended, or that could not start
flai serve disable review                 # no more runs; works after the role's file is gone
```

`flai serve actions` lists each action your project's role files name beside flai's own, and the dashboard's Settings page turns it on and off while `settings` is on. `flai check` refuses a role file that names one of flai's own actions, or a built-in role's.

**Understand what enabling it means.** Whoever holds the dashboard token can start the role, on any item its file takes, or on none when it takes none, on your machine, as you, with the role's agent (`roles.<name>.agent` in `system-flow.yaml` over `agent`) and the harnesses and command you set with `flai serve agent`. One run of the role goes per item at a time, or one for the project when it takes no item, and it does not count against the in-progress limit, so each start spends what one agent session costs. Turning the action off starts no more runs; it does not stop one under way. The role runs in the project's main checkout, as its name, or `<name>-<item>` on an item, with `FLAI_ROLE` set to its file's `role`, so `flai guard` holds it to its file ([Defining a role](#defining-a-role-s-0414) says what that holds and what it does not). That holds for file edits only while `.claude/settings.json` runs the guard on `Edit|MultiEdit|Write|NotebookEdit` for any `FLAI_ROLE`, as the template's does since S-0416, and `flai` on `PATH` holds roles to their files, as releases from S-0416 on do. On `claude-code` it runs as a definition flai generates from its file and passes on the command line; nothing is written to `.claude/`. An agent `flai serve` started cannot start a role through MCP.

**Where to look.** The run is kept in `serve/agents.json` under `roles`, by the role's name and then its item, `""` for none, with its action and what started it: `asked`, `<event> <ID>`, or `schedule <spec>`. Its output is in `serve/agents/<key>-<name>-<time>.log`, and what it did and cost in `wip/agents/<name>.md`, its activity document, which `wip/agents/index.md` lists and `flai check` validates; its cost charges no item and stays in the role's project total. `flai hostapi agent.status` shows the runs as `roles`. Each start, end, and failure is in `flai serve journal` under the role's action. A run that exited with an error is recorded as `failed`. A role asks you in a thread on its item, or for a run on none on the item its question concerns, and waits for the answer; one that ended before you answered is recorded as `asked` and is not started again by the answer, unless its file names a `thread` event; otherwise ask for another run. While the role's provider is out of budget, `flai role run` is refused ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)).

### Giving a role you define a trigger (S-0418)

`flai serve` starts a role you define on each entry its file's `trigger` lists, only while the host action its file names is on ([What starts a role your project defines](../users/flai.md#what-starts-a-role-your-project-defines) has each entry and what its runs record):

| To start it | Its file lists | And you |
|-------------|----------------|---------|
| When you ask | `asked` | Run `flai role run`, or ask through `role_run` or `role.run` ([above](#the-host-action-a-role-names-running-a-role-you-define-s-0417)) |
| When something happens | `{event: <event>, when?: <condition>}`, such as `{event: moved, when: {to: review}}` | Enable its action |
| On a schedule | `{schedule: roles.<name>.schedule}`, or a built-in role's schedule to share it, such as `analysis.schedule` | Set the schedule, and enable its action |

A role file changes only through a story you accept ([Defining a role](#defining-a-role-s-0414)). The schedule is a setting ([`roles.<name>.schedule`](settings.md#project-manifest)):

```bash
flai serve enable audit                               # the action the role's file names
flai manifest set roles.auditor.schedule='0 6 * * 1'  # Mondays 06:00 UTC; daily is 00:00 UTC
flai serve journal                                    # each start says started by <trigger>
```

**Understand what a trigger means.** Each start on an event or a schedule spends what one agent session costs, without you asking. Events wait `orchestration.coalesce`, the orchestrator's window, and then start one run per item for a role that takes items, or one for the project for a role that takes none; those that come while it runs start the next run when it ends. The events waiting are kept in `serve/role-reasons.json`. Turning the action off empties them, and turned on again, what happened meanwhile starts nothing. A start flai refuses is logged in `serve.log` and not tried again. While the role's provider is out of budget, a start waits until the limit resets ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)).

### Writing and running a formula (S-0421)

A formula is a process you repeat, written down as one file, `design/workflows/formulas/<name>.md`, in a story you accept ([ADR-0238](../../design/adrs/0238-a-formula-is-a-markdown-file-under-design-workflows-formulas-whose-front-matter.md)). `flai formula run` makes from it an ordinary story with one task per step, which a story's agent works as any story. The template ships the folder's `README.md` and two formulas: `import`, which `flai import --formula`, and so the board's Import, starts in a project it has just imported and committed, to run `flai check --strict` and the tests ([Importing repositories from the board](#importing-repositories-from-the-board-s-0098)); and `analysis-cadence`, which runs the analyzer and lists the open issues its report names ([The analyze host action](#the-analyze-host-action-the-analyzer-s-0223)) (S-0424). It no longer ships a `publish` formula: the orchestrator publishes with `release_publish`, and flai refuses it every formula ([Publishing, when you choose](#accepting-releases-nothing-publishing-reaches-the-remote-s-0087-s-0195)).

```markdown
---
title: "Release check for {{version}}"
updated: 2026-11-13
status: active
name: release-check
description: "Check that main is ready to publish as {{version}}."
nature: improvement
inputs:
  - name: version
    description: The version to check, such as 1.4.0.
steps:
  - id: test
    title: The tests pass
    run: {script: scripts/test.sh}
  - id: evaluate
    title: The release evaluation agrees on {{version}}
    run: {flai: release --evaluate --require-met}
    after: [test]
    stop: [2]
  - id: risk
    title: The analyzer reports the risk of {{version}}
    run: {role: analyzer, prompt: "Report the risk before {{version}} is published."}
    after: [test]
---

# Release check

Run before a release is published.

<!-- system-flow:end-of-baseline -->

## Project additions
```

| Field | What it is |
|-------|------------|
| `name` | The formula's name, the file's stem, lowercase kebab-case |
| `title` | The story's title; quote it when it starts with `{` |
| `description` | The story's goal |
| `nature` | The story's nature, `improvement` by default |
| `inputs` | Each a `name`, a `description`, and optionally a `default`; one without a default is required. Use one as `{{name}}` in the title, a step's title, or a step's run |
| `steps` | Each an `id`, a `title`, a `run`, and optionally the step ids it is `after`, `in: main`, for a step that runs from the project's main checkout rather than the story's worktree, and `stop`, the exits that stop the run cleanly |
| `stop` | On a `flai` or `script` step only: a list of exits from 1 to 255, such as `[2]`, each of which stops the run rather than failing the step. The agent then runs `flai formula stop`, which closes the step's task, cancels the steps after it, and ticks their criteria as skipped, and takes the story to review without asking you ([ADR-0271](../../design/adrs/0271-a-formula-step-may-name-the-exits-that-stop-its-instance-cleanly-flai-formula.md)) |
| `run` | Exactly one of `flai: <command line after flai>`, `script: <path under scripts/ and its arguments>`, or `role: <name>` with `prompt: <text>` |

```bash
flai check                                         # formulas.file on a formula that could not run
flai formula show release-check                    # its inputs, its steps, and their layers
flai formula run release-check --input version=1.4.0  # the story and its tasks, in the backlog
```

**Understand what a formula means.** A formula file is code you run, as a role file is: review a change to one as you would a script's, and let it reach main only through a story you accept. No role may edit `design/workflows/`, and only a story's agent, you, and a role whose file names the formula may run `flai formula run`. An input's value fills a `flai` or `script` run line as one shell word that flai quotes itself, so a value with shell characters reaches the command as one argument and runs nothing ([ADR-0362](../../design/adrs/0362-a-formula-input-s-value-fills-a-flai-or-script-step-s-run-line-as-one-shell.md)). Write the use bare in a run line, never inside quotes or after a backslash: `flai check` reports one that is. `flai formula run` refuses a value with a newline, a tab, or another control character for an input a run line uses. A title and a role step's prompt take the value as written. `flai check` does not catch a flai command that does not exist; that step fails when its task is worked. Give `stop` only the exits that mean "nothing to do": every other exit still blocks the step and asks you. The example's `evaluate` step stops on exit 2, the release policy not met. To end a run by hand the same way, run `flai formula stop <S-nnnn> --step <id> --exit <n> --output <file>` yourself. [A story from a formula](../users/flai.md#a-story-from-a-formula) says what the story holds.

### The formula host action: a formula on its schedule (S-0422)

A formula's file may name a `schedule`, and `flai serve` then makes its instance each time the schedule comes round, while the `formula` host action is on for the project ([ADR-0239](../../design/adrs/0239-a-formula-s-instance-is-worked-by-its-story-s-agent-step-by-step-a-role-step.md)). The action is off until you enable it. The schedule is a front-matter field of the formula, so it changes only through a story you accept:

```yaml
# design/workflows/formulas/analysis-cadence.md, in its front matter
schedule: "0 6 * * 1"   # Mondays 06:00 UTC; daily is 00:00 UTC
```

```bash
flai check                    # formulas.file on a schedule that does not parse, or on a formula with an input that has no default
flai serve enable formula     # for the project in the working directory; --all-projects for every project
flai serve journal            # each instance made, under formula, saying started by schedule <spec>
flai serve disable formula    # no more scheduled instances
```

Each time the schedule comes round, `flai serve` runs `flai formula run <name> --ready --autocommit --json` in the project's main checkout, with no inputs, so a scheduled formula may declare inputs only when each has a default (S-0424). The instance is committed in ready, and `flai serve` starts its story's agent as for any ready story, within the in-progress limit. A run `flai formula run` refuses, such as for a formula `flai check` refuses, is logged in `serve.log` with what it said, and tried again at the schedule's next time. Times missed between two of its looks come round once; a time missed while `flai serve` was stopped makes nothing, as it keeps what it has seen in memory only. While the action is off the schedule makes nothing, and turning it on does not make what was missed. `flai formula run <name> --ready` does the same by hand, at any time.

**Understand what enabling it means.** Each scheduled instance spends what one story's agent costs to work it, without you asking, on your machine, as you. Whoever can change a formula's file on main decides what runs on this host, and when: review a change to a schedule as you would a cron job's. A formula with inputs cannot take a schedule, since nobody is there to give them.

**Reading a blocked instance.** When a step fails, the story's agent blocks that step's task, writes the step's exit and the last 40 lines of its output in the task's `## Notes`, opens a thread on the story naming the step, runs nothing after it, and ends. The board shows the task blocked, and the thread awaits you:

```bash
flai show T-0123              # the blocked task: its reason, and the exit and output in its Notes
flai thread show TH-0456      # the agent's question about the step
flai thread reply TH-0456 "Run it again; the registry is back."
```

Answer the thread, and `flai serve` starts the agent again: it unblocks the task, runs that step again as you said, and goes on with the steps after it. A role step that ended `failed` or `asked` fails the step the same way; its own run is under the role's name in `serve/agents.json` and its log under `serve/agents/` ([The host action a role names](#the-host-action-a-role-names-running-a-role-you-define-s-0417)).

### The settings host action: changing the host's settings from the dashboard (S-0105)

Everything above is changed in a shell on the host, and stays that way until you turn on `settings` ([ADR-0039](../../design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md)). With it on, the dashboard's **Settings** page changes the same things through flai:

```bash
flai serve enable settings                  # this project: its host actions, its default agent, its shared paths, its strategic agents' settings, its MCP token
flai serve enable settings --all-projects   # also what the host keeps for every project
flai serve disable settings                 # only a shell turns it off
```

- **This project**, with `settings` on here: turn push, agent, checks, dashboard, and host on and off; set the default agent new stories get (written to `system-flow.yaml` and committed); change the strategic agents' settings in `system-flow.yaml` (S-0229, [ADR-0101](../../design/adrs/0101-with-the-settings-host-action-on-the-dashboard-edits-the-strategic-agents.md)); rotate the project's MCP token. The strategic agents' settings are edited on the dashboard's Orchestrator, Planner, and Analyzer pages, each written with `flai manifest set` and committed: the orchestrator's permissions (`orchestration.permissions.*`), its policy (`orchestration.policy`), and its release policy (`orchestration.release.*`); the planner's agent, replan policy, schedule, hour rate, cycle, and default duration (`planning.*` but `currency`); and the analyzer's agent and schedule (`analysis.*`). `orchestration.agent` and `planning.currency` stay hand edits. A value flai refuses is said under its field, and nothing is written. While `settings` is off the pages show the settings read-only, with the command that turns it on.
- **Every project**, with `settings` on for all of them: the agent's name and command; each harness's program and the arguments that say what its agent may do; the checks and their time limit; the import folders; the dashboard token. These are kept in your flai configuration for every project, so one project's consent is not enough for them.
- **Understand what enabling it means.** With `settings` on for every project, the dashboard token is worth a shell on this host as you. Whoever holds it can set the agent command or a check to anything, and turn on the action that runs it. With it on for one project, the token can turn on that project's push, agent, and checks, and run what you already set. It can also give the orchestrator its permissions, `accept_reviews` and `publish` among them: with those and the `orchestrate` and `push` actions on, whoever holds it can have work merged and released without your review. Each permission's risk is in the table below and beside it on the Orchestrator page. Turn it on while you use it, and off again, if the dashboard is reachable by anyone but you.
- The page never shows a token. Rotating the dashboard token from it keeps your browser logged in, shows the new login link once, and shuts out every other session and every agent that used the old token. Rotating the MCP token shows the new one once, and every agent connected over HTTP needs it.
- `flai serve settings`, run in a shell in the project's folder, prints what the page is given for that project, and `--json` prints it whole: the host actions, the agent, the checks, the projects served, planning, and the MCP server, whether it runs, the addresses `flai host` starts it on, `mcp.bind` or `auto` by default (`binds`; `bind` is the first and `bind_set` says whether you set it), and, while it runs, the addresses it listens on (`listen`). It asks docker nothing: `flai serve mcp show` says what `auto` resolves to now. Like the page, it prints no token.
- Every change is a line in `flai serve journal`, as the flai command it ran, such as `flai serve enable push` or `flai serve import add -- /home/you/git`.

What each of the orchestrator's permissions lets it do, and what can go wrong while it is on, as the Orchestrator page says beside it. Each is off until set, and a change holds from the orchestrator's next call, without a restart:

| Permission | Lets the orchestrator | Risk |
|------------|-----------------------|------|
| `plan_backlog_epics` | Have the planner draft stories for each epic in the backlog that has none | The planner runs, and spends, on an epic you may not mean to start yet, and its drafts fill the backlog |
| `plan_backlog_stories` | Have the planner plan each story in the backlog that lacks touches, a forecast, a cost of delay value, or tasks, answer and resolve the threads that planner opens, and give such a story its first cost of delay inputs when neither it nor its epic has any | The planner runs, and spends, on every unplanned backlog story, and the orchestrator answers its questions and sets cost of delay inputs, money decisions, without you |
| `set_cost_of_delay` | Add or change the cost of delay inputs, revenue per week, penalty per week, and time lost per cycle, of any epic or story that is not done, cancelled, or archived, whether or not it or its epic has inputs already, and nothing else: no value, no removal | It changes money figures you set without you: the inputs an epic's or a story's cost of delay is worked out from |
| `finalize_drafts` | Finalize a draft story, as `flai edit --no-draft` does | A story the planner drafted becomes one that can be promoted without your having read it |
| `promote_to_ready` | Move a story to ready | Agents may pull, work, and spend on a story you have not chosen to start |
| `order_ready` | Write the order of the ready column by `orchestration.policy` | It replaces the order you set on the board, so the next story pulled is the policy's choice, not yours |
| `answer_threads` | Answer threads: `off` leaves them to you, `recommend` replies with a recommendation for you, and `autonomous` answers them itself | With `autonomous`, agents act on answers you did not give; with `recommend`, the decision stays yours |
| `accept_reviews` | Accept a story in review, as `flai accept` does | Work is merged to the main branch without your review, and a story accepted wrongly has to be undone by hand |
| `publish` | Publish accepted work by the release policy, with one `release_publish` call that makes no story | A release reaches everyone who pulls or installs the project, and a published release cannot be taken back |

## flai host: the process that runs the others (S-0106)

`flai host` is one process per machine. It runs `flai serve`, and for each project `flai serve` serves, that project's MCP server over HTTP. They are its children ([ADR-0040](../../design/adrs/0040-one-flai-host-per-machine-runs-flai-serve-and-each-project-s-mcp-server-as-its.md)). `flai dashboard` starts it when it is not running, so you rarely start it yourself.

```bash
flai host status            # the host, and each process it runs: state, PID, version, restarts
flai host start             # in the background; flai host alone runs it in the foreground
flai host restart serve     # serve, mcp, or all; also start and stop <process>
flai host check             # is a newer flai published?
flai host upgrade           # install it, then restart the host and everything it runs on it
flai host stop              # stops the host and every process it runs
```

- **It keeps them running.** A child that ends when nobody asked is started again after a second. The wait doubles while it keeps failing, up to thirty seconds. `flai host status` gives the last exit or error. `flai host stop serve` or `stop mcp` keeps that process stopped until `flai host start serve` (or `mcp`).
- **Nothing outlives it.** Stopping the host stops every child: a SIGTERM, then a kill after ten seconds. A host that is killed outright stops nothing itself, but each child watches it and ends within a few seconds.
- **One per machine.** The host listens on `127.0.0.1:4241`, which is how a second one knows to refuse. The second one names the first one's PID and config file. If another program holds that port, set `FLAI_HOST_ADDR` to another loopback address for every flai you run. The host runs `flai serve` for one flai configuration. `flai dashboard` with another configuration, `FLAI_CONFIG` or `--config`, is refused while it runs.
- **Its API.** `flai serve` and the `flai host` commands reach it on that address with a token. The host makes the token at start and hands it to its children, and it answers no request that carries a browser's `Origin`. Anyone on the machine can read `/_health`: the host's PID, version, config file, and start time.
- **Where its files are.** A folder named `host` beside flai's config file: `state.json` (rewritten every second while it runs), `token` (mode 0600), and `host.log`. `flai serve` still logs to `serve/serve.log`, and each MCP server to its project's `.flai-cache/mcp-http.log`.
- **A `flai serve` or MCP server it did not start.** If you started one by hand, or an older flai did, the host uses it and leaves it alone, and `flai host status` calls it `external`. Stop it (`flai serve stop`, `flai mcp stop`) and the host starts its own within fifteen seconds.
- **Upgrading.** `flai host upgrade` runs `flai self-upgrade`, and `flai host upgrade --version X.Y.Z` installs that published release instead, an earlier one included; `flai host versions` lists them. When that installs a release, the host stops everything and starts again on the new binary, with the same PID on Linux and macOS. On Windows it is a new process, which has not been tried.

### The dashboard's watch

flai host also looks after the dashboard container (S-0184, [ADR-0062](../../design/adrs/0062-flai-host-restarts-the-dashboard-container-flai-dashboard-recorded-when-it-is.md)). A stray signal, such as a `pkill` meant for something else, can stop the container's process, and the container is run `--rm`, so docker does not bring it back.

- **What it watches.** The container `flai dashboard` last started, as it recorded it in `serve/dashboard-container.json`: its name, image reference, the image ID it runs, and published address. `flai dashboard restart` and `flai dashboard upgrade` update the record. A container an older flai started is recorded the next time you run `flai dashboard`.
- **How it looks.** Every 15 seconds, the same probe as `flai dashboard status`. Does docker run the container, and does its published port answer `/_health`? The answer is running, not answering, port held, or gone. Port held is a container docker runs with no published port, while the recorded host port answers all the same: another process holds it ([ADR-0267](../../design/adrs/0267-flai-host-does-not-restart-a-dashboard-whose-published-port-another-process.md)).
- **When it restarts it.** When two looks in a row find it gone or not answering. Never while its port is held: a restart cannot win the port back. It removes what is left of the container and starts it again from the recorded image ID, never a fresh pull and never a newer image `flai dashboard check` pulled under the same tag (I-0116). The container still shows the recorded reference. When that image is no longer here, as after `docker image prune`, or the record has no ID, as one an older flai wrote, it starts the recorded reference instead, and logs the first case at warn. It logs `dashboard restarted` at warn in `host/host.log`, with `reason` saying which. A failed restart is logged at error with the error.
- **When another process holds the port.** This happens when a container docker no longer lists, even with `docker ps --all`, keeps running, and its `docker-proxy` keeps the port (I-0243). Every container flai starts then has an empty port map, and browsers reach the old one. The host logs `dashboard port held by another process` at error once, with `holder`, and does not restart. `flai dashboard status` says `flaiover port held at …: port 4242 is held by docker-proxy (pid 188220) for 172.17.0.2:3000, not by its container`, with the command to stop it. `flai host status` says `dashboard: port held by another process (docker-proxy (pid 188220) for 172.17.0.2:3000)`. When no `docker-proxy` names the port, they say a process other than its container holds it, and name `sudo ss -ltnp 'sport = :4242'` to find it. Free the port: stop that `docker-proxy` and the orphan's `containerd-shim` with `sudo kill`, or restart the Docker daemon. Two looks later the watch finds the dashboard gone or not answering, and starts it again on its own.
- **How often.** After a restart, the next waits 30 seconds, then 60, doubling to five minutes. It is back to 30 seconds once the dashboard has answered for a minute.
- **What it shows.** `flai host status` has a `dashboard:` line with the watch's state, its restarts, the last one's time and reason, and its last error. `--json` has the same under `dashboard`.
- **Turning it off.** `flai config set dashboard.no_restart true`. The host reads it at every look, so it needs no restart. `flai dashboard stop` that leaves no project registered also forgets the record, so a dashboard you stopped stays stopped. A `docker stop flaiover` by hand does not: the host starts it again within half a minute.

## Keeping the host's flai current

The flai on the host serves MCP and starts agents. When a flai release is accepted and you have not installed it, the host's flai is older than the project it serves, and it may lack rules the project relies on. An older flai once started stories that a newer one would hold (S-0181).

- **Where you are told.** `flai serve` logs `flai is older than the project it serves` at warn, with both versions, when it starts serving such a project. It looks again every minute, and with `auto-upgrade` off it asks you on a thread, as below. Agents see `flai_outdated` in their MCP inbox on every call, and are told to tell you. The dashboard's host badge reads `host flai: upgrade to X.Y.Z`, and its tooltip names both versions and the command. Older means older than the newest `flai/vX.Y.Z` tag reachable from the project's HEAD. A project with no such tag, or a flai built from source (`dev`), says nothing.
- **What it stops.** A host flai behind a release that changed how a task closes stops every story's agent at its next task close, until you run `flai host upgrade`. A release changes it when it raises the major version or flai's task-done rules number, which `flai version --json` prints as `task_done_rules` (S-0445, [ADR-0180](../../design/adrs/0180-flai-task-done-refuses-an-older-flai-only-when-the-newest-flai-release-raised.md)). The agent asks you on a thread. A patch or minor release that keeps the number stops no one: a host flai behind it only warns. A release from before the number stops agents when it is a minor or major version ahead (S-0363, [ADR-0142](../../design/adrs/0142-flai-task-done-refuses-to-close-a-task-while-the-running-flai-s-major-or-minor.md)).
- **Sessions that started before the upgrade.** A story session keeps the flai its MCP server started with until it ends. After `flai host upgrade`, a session whose MCP server is flai 1.51.1 or newer closes tasks with `task_done` through the flai now installed, so it goes on without a restart (S-0390, [ADR-0160](../../design/adrs/0160-an-outdated-mcp-server-s-task-done-closes-the-task-with-the-installed-flai-once.md)). A session whose MCP server is older keeps refusing `task_done`. Its agent closes tasks with `flai task done` in a shell, which runs the installed flai, or you start the session again. A session's other tools still run the old flai, and its inbox keeps `flai_outdated`, until the session ends. While the host is still behind, `task_done` refuses as before, names the installed flai's version, and tells the agent to call it again once the host is upgraded, so the agent asks you on a thread.
- **What to run.** `flai host upgrade` installs the newest release and restarts the host and everything it runs. Where no flai host runs, run `flai self-upgrade`, then restart what runs flai.
- **Letting flai serve upgrade it.** With the `auto-upgrade` host action on for a project, `flai serve` upgrades the host itself (S-0387, [ADR-0158](../../design/adrs/0158-flai-serve-checks-each-served-project-for-a-newer-flai-release-every-minute.md)). Every minute it compares its flai with the newest `flai/vX.Y.Z` tag in each served project's history. When the project is ahead, it asks `flai host` to install that release, as `flai host upgrade --version X.Y.Z` does, verified the same way, and the host restarts on it. Agents run on through the restart, and the new `flai serve` takes them up again. It asks no upgrade while a dashboard write, such as an acceptance, runs in `flai serve`, and asks again the next minute. Nor does it ask while a close-out, a rebase and resolve, a state job, or a kluster deploy, checks run, teardown, or promotion runs in any project it serves: it logs `flai upgrade waits for a close-out or kluster job`, with `jobs` and `kluster_jobs`, and starts no new job meanwhile, holding a request that would start one until after the restart, for at most 45 minutes, after which it asks with the jobs still running and logs `flai upgrade stops waiting for close-out and kluster jobs` at warn ([ADR-0320](../../design/adrs/0320-the-auto-upgrade-drains-the-verify-pass-s-jobs-before-it-restarts-holds-new.md), [ADR-0335](../../design/adrs/0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md)). Since S-0923 it still starts the one kluster job a running state job waits on, the deploy or checks run of the same story at the head the state job waits at, and logs `kluster job started during the upgrade's drain`. So a review's state job waiting on its deploy no longer holds the upgrade until the 45 minutes run out: the deploy runs, the state job ends, and the upgrade goes ahead ([ADR-0358](../../design/adrs/0358-the-upgrade-s-drain-starts-a-kluster-job-a-running-state-job-waits-on-a-state.md)). A close-out the restart still cuts is asked again when `flai serve` starts ([Close-out jobs](#close-out-jobs-s-0546)). A kluster job the restart still cuts ends `interrupted`, not failed, and sends no story back: `flai serve` runs a review's deploy or checks again at the same head, keeps a cut promotion of main owed in `.flai-cache/kluster/serve/promote.json` until it runs, and asks once again for a job a story's agent asked for. A release tagged but not yet published is refused; it asks again no sooner than 15 minutes later. When the release is still not installed an hour after the first ask, it opens the thread below, with the host's last answer. It is off by default and shell only, like `auto-approve`, because it replaces the flai on your machine:

  ```bash
  flai serve enable auto-upgrade    # for this project; --all-projects for every project
  flai serve disable auto-upgrade
  ```

- **The thread.** With `auto-upgrade` off, or with `flai serve` running outside `flai host`, `flai serve` opens a thread on the project's `system-flow.yaml`, as `flai serve`, naming both versions and the command to run. It names a release only once that release is published. A tag comes minutes before its binaries, and the host refuses a release that is not published, so until then it looks again each minute (S-0391, [ADR-0161](../../design/adrs/0161-flai-serve-s-upgrade-thread-names-a-flai-release-only-once-it-is-published-and.md)). It asks once per project and release, and records it in `upgrade-asks.json` in its `serve` folder, so a restart does not ask again. A newer release asks again.
- **A host older than flai 1.50.1.** Such a host has no minute check, so it never upgrades itself and never asks. Run `flai host upgrade` once by hand (I-0149). From then on the rest of this section holds.
- **What an agent sees.** `flai test`, `flai verify`, and the MCP tools `test` and `verify` refuse a manifest whose test tiers this flai cannot read. When the project's history has a newer flai, the refusal says the flai is older than the project and names the upgrade, rather than asking for the manifest to be fixed (I-0141).
- **Fields it does not know.** An older flai reads work items, threads, and issues that carry front-matter fields it does not know. It logs `front matter has fields this flai does not know`, with the file and the fields, and it keeps those fields when it writes the file. It does not act on them. `flai check` reports each one as an error.
- **The minimum.** `flai.minimum` in `system-flow.yaml` is the oldest flai release that may read the project. A flai below it stops before it reads any item, and names the version needed and the upgrade. `flai serve` then leaves the project unserved, and `flai serve status` gives that reason. It first lets the project's requests in flight finish, for up to five minutes, and refuses new ones, saying why. A publish raises the minimum when a flai release changed the front-matter fields flai reads, but never past the flai doing the publish, so the minimum only ever names a release `flai host upgrade` can already install (S-0321). When the release that changed the fields is newer than the host's flai, the raise waits: upgrade the host, and the next publish from it raises the minimum.

## Reminding the operator of what awaits them

A thread that awaits you, a recommendation the orchestrator left for you to confirm or a question an agent asked, shows in the dashboard's inbox and nowhere else. `flai serve` can remind you of it off the dashboard, on your phone or your desktop (S-0498, [ADR-0205](../../design/adrs/0205-flai-serve-reminds-the-operator-of-a-thread-that-awaits-them-past-threads.md)).

```bash
flai manifest set threads.remind_after=4h threads.remind_every=12h   # in the project; writes system-flow.yaml
flai serve notify set --command '<command>'                          # on the host, once for every project
flai serve notify show
flai serve notify clear                                              # flai serve then only logs reminders
```

- **When it reminds you.** `threads.remind_after` in `system-flow.yaml` is how long a thread may await you before you are reminded of it, a Go duration such as `4h`. Unset, the default, nothing is reminded. `threads.remind_every` is how often you are reminded again while it still awaits you, `24h` unless set. A new entry on the thread starts the count over, and an answer, a confirmation, or a resolution ends it. `flai serve` looks every minute and whenever a file changes, and reads the manifest each time, so a change holds without a restart. The [settings index](settings.md) has both keys.
- **Where it reminds you.** One channel for every project on this host, kept in `~/.flai/config.json` as `notify.url` and `notify.command`. Set it yourself in a shell on the host with `flai serve notify set`. No agent can: `flai guard` refuses `flai serve notify set` and `clear` to every sub-agent and every session `flai serve` starts, so none changes where you are reminded or names a command the host runs ([ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)). `--url` is a webhook each reminder's JSON is POSTed to; `--command` is a shell command run with the JSON on its standard input. Set either or both. What the JSON holds is in the [user guide](../users/flai.md#flai-serve-flai-on-the-host-for-the-dashboards).
- **A push to your phone through ntfy.** Subscribe to a topic in the ntfy app, then:

  ```bash
  flai serve notify set --command 'jq -r "if .kind == \"budget\" then .entry.title else \"\(.project): \(.title) (\(.thread), \(.awaiting_seconds / 3600 | floor) h)\" end" | curl -s -H "Title: flai" -d @- https://ntfy.sh/<your-topic>'
  ```

  Without `jq` on the host, `curl -s -H "Title: flai" -d @- https://ntfy.sh/<your-topic>` sends the JSON as it is. A topic on ntfy.sh is read by anyone who knows its name, and the reminder carries the thread's title: pick a long random name, or run your own ntfy server.
- **A webhook.** `flai serve notify set --url https://hooks.example.com/flai` POSTs the JSON to a receiver of yours: one attempt, a five second timeout, an answer other than 2xx a failure. The body carries the `entry` the dashboard posts to `dashboard.notify_url` as well, so one receiver can take both. A service that wants a body of its own shape, such as a chat webhook, needs a `--command` that reshapes the JSON instead. The URL may carry a secret, so `flai serve` logs its host alone.
- **When a provider is out of budget** (S-0534, [ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) §5). The same channel carries one notice when the hold on a provider is set, extended, and cleared ([When a provider is out of budget](#when-a-provider-is-out-of-budget-s-0534)). Its JSON has `kind` `budget`, which a thread's reminder lacks, so a receiver tells them apart by it:

  ```json
  {"kind":"budget","state":"set","provider":"claude-code claude","limit":"usage_limit_reached","status":429,"since":"2026-10-29T03:00:00Z","until":"2026-10-29T08:00:00Z","at":"2026-10-29T03:00:00Z","projects":["system-flow"],"href":"/","entry":{"key":"budget:claude-code claude","kind":"budget","title":"claude-code claude is out of budget: every start on it waits until 2026-10-29T08:00:00Z","href":"/","at":"2026-10-29T03:00:00Z"}}
  ```

  `provider` is the hold's key ([what it holds by](#when-a-provider-is-out-of-budget-s-0534)). `state` is `set`, `extended`, or `cleared`; a clear carries `why`, such as `cleared by hand with flai serve budget clear`, and the entry's title ends with it. `projects` names every project the host serves. It is sent once for the host, not per project. With no channel set, the change is logged and `flai serve` warns once that no channel is set.

  On a failed login `limit` is `authentication_failed`, and the entry's title says the login failed and how to renew it, such as `claude-code claude's login failed: every start on it waits until 2026-10-29T03:05:00Z; renew the harness's login, such as with claude /login on the host` ([A failed login](#when-a-provider-is-out-of-budget-s-0534)).
- **What it writes.** Nothing in the repository. A reminder is not a thread entry, so it ends no agent's wait and does not change what the thread awaits. `flai serve` keeps what it sent in `reminders.json` in each project's `serve` folder, beside `upgrade-asks.json`, so a restart repeats nothing. With no channel set, it logs each reminder in `serve/serve.log` and warns once per project that no channel is set. A send that failed is logged there too.
- **The block on an asked story.** When a story's agent ends its session on a question to you, `flai serve` blocks the story with the reason `awaiting the operator on TH-nnnn`, whether or not reminders are on. The board shows it blocked, and `flai stats` counts the wait as blocked time. Your answer starts the agent again, and `flai serve` closes the interval first. A block an agent or you wrote stays open. The story keeps its column and still counts to the in-progress limit ([Blocking](../users/flai.md#blocking)).

## The connection from flai on the host

`flai dashboard` starts a second thing beside the container: `flai serve`, run by `flai host`, which opens a WebSocket to the dashboard's `/agent` endpoint and keeps it open. Over it the dashboard asks flai for named things and flai answers. The direction is deliberate: the container is given no socket, pipe, or address of the host's, and cannot start a conversation with it. It is the only way the dashboard reaches the project: everything it reads and everything it changes goes over it, and the container holds no file of the project ([ADR-0031](../../design/adrs/0031-the-dashboard-s-container-holds-nothing-of-the-project-a-port-and-two-secrets.md)). The image holds no `flai`, no `git`, and no `ssh`; commits made from the board are made by `flai serve` on the host as you, with your git configuration, and carry the dashboard's trailer. The one file of its own the image carries beyond the server is `LICENSE.md`, the terms it is distributed under, shown under Host › License (S-0231).

- **The credential.** `flai dashboard` creates one agent credential per user, kept beside `flai serve`'s own state, not any one project's `.flai-cache` (S-0080, [ADR-0033](../../design/adrs/0033-one-login-token-and-one-agent-credential-per-user-serve-every-project.md)), and mounts it read-only into the shared container at `/run/secrets/flaiover_agent_key`. It is not the login token and opens nothing but `/agent`. It never travels: `flai serve` sends a nonce, the dashboard answers with its own nonce and an HMAC of both under the credential, and `flai serve` answers with the mirror HMAC. A flai that dials a port something else is listening on gives nothing away and says so in `flai serve status`; a client that cannot prove the credential is dropped before it is served anything. Sharing the credential across projects proves who `flai serve` is, not which project a given connection may answer for: every request still names its project, and flai refuses one that does not match what that connection's `hello` declared. Before either side proves the credential, each checks the other's release stamp, and refuses a build that is not a release with close code 4403 ([The stamp on the connection](#the-stamp-on-the-connection-s-0237)). Before it dials at all, `flai serve` asks Docker which image the container runs and does not dial one no signed digest list names ([The image flai dials](#the-image-flai-dials-s-0238)). `dashboard.allow_unsigned` lets a development build through on purpose, and says so wherever the connection is shown ([Allowing unsigned builds](#allowing-unsigned-builds-s-0239)).
- **Who can reach `/agent`.** Anyone who can reach the dashboard's port can open the socket, and gets nothing without the credential. A request with an `Origin` header is refused outright, so no page in a browser can try. One connection per project per credential. While the flai a project has answers, a newer flai for the same project is refused: the dashboard pings the one it has, and if that answers within two seconds it closes the newcomer with code 4409 (S-0184, [ADR-0063](../../design/adrs/0063-the-dashboard-refuses-a-second-flai-for-a-project-with-close-code-4409-while.md)). The refused flai waits a minute before it tries again. Its log says once that another flai holds the project, and `flai serve status` shows it as the last error. A flai refused with 4403, or that refused the dashboard with it, because a release stamp is missing or wrong, waits the same minute (S-0237). A holder that does not answer the ping is replaced, so a frozen `flai serve` loses the project at once. This is what keeps a `flai serve` you run by hand, or one with another configuration, from taking a project away from the host's. To move a project to another flai, stop the one that has it. A different project registered with the same `flai serve` opens its own connection alongside it.
- **What can be asked.** Only the methods `flai serve` offers (`flai hostapi` lists them), each checked against the project that connection's `hello` named. There is no method that takes a command line or a file path of the caller's choosing, and the dashboard cannot add one. What a holder of the dashboard token can do is what the dashboard's pages can do, as before; what a compromised container can do is call those same methods and nothing more: it has no file of any project, no `git`, and no credential. Whatever it sends is validated as data (an item ID, a state, a Markdown path under the project's three folders, text) and reaches a command only as `--flag=value` or after `--`. It cannot choose who a change is recorded as.
- **When it is not there.** Pings every 4 seconds in both directions; a `flai serve` that is frozen or gone is marked so within ten seconds, a restarted container is reconnected within a second, and requests in flight fail with a clear error. Tried on Linux under WSL2 with Docker Engine. On macOS and Windows with Docker Desktop nothing differs in principle, since flai dials the published port on the host as a browser does, but it has **not been tried** there; on Windows `flai serve` runs in its own process group and `flai serve stop` ends it without a graceful signal.
- **Which projects it serves.** `flai serve project add [folder]` registers one, `flai serve project remove <key|folder>` takes one out without touching its files or stopping the dashboard, and `flai serve project list` shows each with its dashboard address and whether it is connected, the last error, or why it cannot be served (its folder is gone, it has no `system-flow.yaml`, or no key). A project below a folder named for import, or below the folder `flai serve` was started in, is served from there whether registered or not; `remove` puts its folder on the list of removed projects (`removed.json`), which `flai serve` does not serve from below a folder, and `add` takes it off (S-0123). `flai serve import remove` stops every project below an import folder at once. A key another project already has is refused. A project that cannot be served is logged once in `serve.log`, not retried every second, and `flai serve status` names it too. `flai dashboard` in a project registers it the same way (S-0121). The dashboard's Settings page does the same without a shell, once `flai serve enable settings` is on for the project concerned: it lists what `flai serve project list` says, serves a project below an import folder that is not served, and removes a registered one (S-0122) or one served from below a folder, and serves it again (S-0123).
- **Where its files are.** A folder named `serve` beside flai's config file: `projects.json` (what it serves), `removed.json` (the projects removed from below a folder, S-0123), `state.json` (rewritten every second while it runs), `serve.log`, `claude-checks.json` (each Claude Code version checked against `permission_prompt`, the provider each check ran through, `anthropic` for none, its outcome, and `image`, the agent image a check ran in for an agent in a container, S-0286, S-0360, S-0618, [ADR-0106](../../design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md); a check refused on the usage limit records nothing and is made again after the reset, [ADR-0270](../../design/adrs/0270-a-permission-prompt-check-whose-claude-p-ends-on-the-harness-s-usage-limit.md)), and, since S-0080, the login token and the agent credential themselves — nothing in the folder is secret except those two files (mode 0600).
- **Turning it off.** `flai dashboard --no-serve` starts the container without registering the project. The dashboard then has no flai to ask for that project: its board, items, and threads answer 503, every page says why, and `/_ready` reports not ready (its `host_flai` check), which matters if you probe it. Use it when you run `flai serve` yourself in a terminal. `flai serve` run that way, outside `flai host`, keeps no MCP server.
- **What flai serve reads.** Each registered project's design, docs, and wip folders and its manifest, looked at every 300 ms for changes (a stat of each file; a few hundred files cost well under a millisecond of CPU a look), and, when the dashboard asks, Markdown files under those three folders and nothing else: a path that climbs out, a link that leads out, another folder, or another file type is refused by flai, whatever the dashboard sends. The search index is built from the same files and kept in `flai serve`'s memory.
- **Stopping the container.** On SIGTERM the image's server closes every page's live-events socket at once, and every other connection five seconds later (`SHUTDOWN_TIMEOUT`, in seconds), so a container asked to stop does stop, even with pages open; before, a server that had stopped listening could linger while its container showed as up.

### Importing repositories from the board (S-0098)

Name, on the host, a folder that holds git repositories which are not system-flow projects yet, and the board offers each of them for import ([ADR-0035](../../design/adrs/0035-repositories-under-folders-the-operator-names-can-be-imported-from-the-board.md)):

```bash
flai serve import add ~/git     # offer the repositories in it
flai serve import list          # the folders named, and what is found in them now
flai serve import remove ~/git
```

- **What is offered.** Every git repository in the folder, or up to three folders below it, with no `system-flow.yaml`. Nothing inside a repository, a hidden folder, or build output is looked at. `flai serve` looks again every 30 seconds, and `flai serve status` lists what it offers. A repository is offered to the dashboards the projects `flai serve` already serves connect to, so with no project served, nothing is offered.
- **What naming a folder allows.** Anyone who can use the board can import any repository offered. An import writes the standard's files into the repository and commits them. A story in the new project then runs the repository's own tests on this host as you (its own checks on this host, as `flai serve checks set` names them, if any, else the host-wide list, else what the repository has: its manifest's `checks:`, its Makefile's `test` target, `go test`, its package manager's test script, `cargo test`, pytest). Naming the folder is your say that this may happen to what is in it: no host action needs enabling as well. Name only folders whose repositories you would run tests from.
- **What an import does.** It is `flai import --yes --formula` in the repository (S-0424). A repository with uncommitted changes is refused, so the commit holds the import alone. The import is committed before any test runs. Then the template's `import` formula makes a story in the new project, in ready, whose tasks run `flai check --strict` and `flai import test`; the board names it. A story's agent works it as any ready story, so the tests run only once `flai serve` starts one: enable the `agent` host action for the new project ([Starting an agent when a story becomes ready](#starting-an-agent-when-a-story-becomes-ready)), or work it yourself. A failing check or test blocks that story's task and asks you on a thread; fixing the repository is a story of its own. When the story cannot be made, the import stays committed and the error names the command that makes it. Either way the repository is registered with `flai serve` and served as a project from then on, under a key made from its folder's name. Every import is in the journal (`flai serve journal`, action `import`), naming its commit and its story.
- **What is served.** A git repository in the folder that has a `system-flow.yaml` already, imported on the command line say, is served as a project whether or not it is registered, for as long as it is there ([ADR-0045](../../adrs/0045-a-system-flow-repository-under-a-folder-named-for-import-is-served-whether-or.md)). Naming the folder therefore also lets anyone who can use the board read those projects and change them through the host actions enabled for them. `flai serve status` lists what it serves from the folder, and each project there it does not serve with why: its manifest does not load or has no key, another project has its key, no dashboard is known yet, or `flai serve` is not running.

## MCP over HTTP

MCP is served by flai on the host, not by the dashboard ([ADR-0030](../../design/adrs/0030-mcp-is-served-by-flai-on-the-host-over-stdio-and-http-and-the-dashboard-s-api.md)). An agent on the host needs nothing from you: `.mcp.json` starts `flai mcp` on stdio. For an agent that cannot start a process there, the same server runs over HTTP, one per project.

`flai host` keeps it running for every project `flai serve` serves ([ADR-0040](../../design/adrs/0040-one-flai-host-per-machine-runs-flai-serve-and-each-project-s-mcp-server-as-its.md), superseding [ADR-0034](../../design/adrs/0034-flai-serve-keeps-each-served-project-s-http-mcp-server-running.md)). It starts one when `flai serve` starts serving a project and starts it again if it stops. It stops it when the project is no longer served, when the host stops, or within seconds of the host being killed. Restarting `flai serve` leaves it running. One you started yourself with `flai mcp start` is used as it is and never stopped by the host. `flai serve status` and `flai host status` show where each project's server listens. The first project gets `127.0.0.1:4243`, the next the next free port, and each keeps its port from then on. For a project `flai serve` does not serve, start it by hand:

```bash
flai mcp start      # in the background; flai mcp http runs it in the foreground
flai mcp status     # where it listens, and what an agent's configuration looks like
flai mcp token      # the project's bearer token; --rotate replaces it and restarts the server
flai mcp stop
```

| | |
|-|-|
| Address | `http://127.0.0.1:4243/mcp` unless `--addr` says otherwise. The address is remembered per project (`.flai-cache/mcp-http.addr`), so an agent's configuration survives a restart; a second project on the same machine needs another port, which `flai host` picks by itself (the next free one from 4243 that no other project remembers). When two projects remember the same port, the first the host starts keeps it and the other moves to a free one, which it remembers from then on. The host's log names the project and both ports (`mcp address moved`), and an agent given the old address over HTTP must be given the new one (S-0110). So does a project whose port another process took while its server was down: at the server's next start the host moves it to a free port, which it remembers from then on, and logs `mcp address moved: another process holds it` (S-0697). `flai host` starts each server on every address `mcp.bind` holds, `auto` unless you set others, all on the one port it keeps (below). `flai mcp http` and `flai mcp start` take `--addr` more than once, every address on the same port; the loopback one is remembered and named as the server's URL, and `.flai-cache/mcp-http.json` lists every address under `addrs` |
| Transport | MCP Streamable HTTP, answers as `application/json`. Clients on revisions up to 2025-11-25 get a session (`Mcp-Session-Id`), ended by `DELETE` or after `--idle` without a request (default 30 minutes), at most `--max-sessions` at once (default 16), after which `initialize` answers 503. Clients on 2026-07-28, which has no sessions, are served request by request at the same address |
| Authentication | `Authorization: Bearer <token>` only. The bearer is either the project's token, from `.flai-cache/mcp.token` (mode 0600, git-ignored, created when first needed), which a session you start by hand presents, or the credential `flai serve` made for one of its runs, which admits only while that run runs, checked on every request (**What a run is handed**, below; [ADR-0348](../../design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)). Any other bearer is refused with 401. The project's token is not the dashboard's token, and the dashboard's token does not open the server. A request with an `Origin` header, which is what a browser sends, is refused with 403. The bearer is the gate whatever `Host` a request names, so an agent in a container may dial `host.docker.internal` ([ADR-0216](../../design/adrs/0216-the-http-mcp-server-s-gates-are-the-bearer-token-and-the-origin-refusal.md)) |
| The agent's name | For a run's credential, the run's agent, whatever `X-Flai-Agent` or the client's name says. For the project's token, the `X-Flai-Agent` header, else the client's own name, made safe for a file name. It is who thread entries and transitions are attributed to, and whose cursor `inbox` keeps. A session answers only the kind of caller that opened it, and a run's session only that run's agent; any other request in it is refused with 403 |
| Long requests | `wait_for_events` and `wait_for_work` hold a request open until something changes, for at most 45 seconds here, and then answer `timed_out` for the agent to call again; over stdio they hold up to 30 minutes ([ADR-0244](../../design/adrs/0244-over-http-one-wait-for-events-or-wait-for-work-call-holds-at-most-the-45.md)). The server answers as JSON, so a progress notification reaches the client only when the call ends, not while it runs. Claude Code drops a call over HTTP after 60 seconds unless the server's entry in its MCP file names a `timeout`. The file flai writes for an agent in a container, and the configuration `flai mcp status` prints, name 1800000 milliseconds, 30 minutes, so a `task_done`, `story_start`, `test`, or `prime` slower than 60 seconds runs to its end ([ADR-0258](../../design/adrs/0258-the-mcp-file-flai-writes-for-its-http-server-names-a-per-server-timeout-of.md)). A hand-written file without the `timeout` stays at 60 seconds, and an agent image built before this change keeps that limit until `make agent-images` builds it again. `permission_prompt` holds a write at most 45 seconds here, then refuses it naming the open thread ([ADR-0215](../../design/adrs/0215-permission-prompt-holds-a-write-at-most-four-minutes-over-stdio-and-at-most-45.md)). A proxy or tunnel in front must allow a response that long with nothing sent before it, or agents see their wait cut short there too. At most 64 requests are in flight at once; more answer 503 |
| State and log | `.flai-cache/mcp-http.json` while it runs, `.flai-cache/mcp-http.log` for its events (`mcp server started`, `mcp session requested` with the agent and how many sessions are open, `mcp server stopped`), each request at `debug` and each refusal at `warn` (`mcp request refused`, with its status). A session's start and each request name the agent they are served under and `bound`, true for a run's credential; a refusal names the agent from `X-Flai-Agent`. None carries the token, a credential, its hash, or any other header |
| `auto-approve` | `permission_prompt` lets a protected write through unasked only for the agent `flai serve` runs for the story whose worktree holds the path, presenting that run's credential, while that run is live. It asks every other agent on a thread and logs why ([ADR-0243](../../design/adrs/0243-over-http-permission-prompt-honours-the-auto-approve-host-action-only-for-the.md), [ADR-0348](../../design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)). A session with the project's token is always asked, whatever name it claims, and never gets the orchestrator's role; it keeps every other tool. The dashboard token grants nothing here |
| What a run is handed | `flai serve` gives a run whose harness reaches flai over HTTP the server's URL as `FLAI_MCP_URL` and, as `FLAI_MCP_TOKEN`, a credential it makes for that start, not the project's token, in its environment only, never its arguments, a start request, or a log. It records only the credential's SHA-256 on the run in `agents.json`, as `mcp_credential_hash`. The credential admits the run's agent under the run's name while the run runs, and stops when the run ends; a run started again gets a new one. Every other run gets neither. The `container` harness asks for them, for a story's agent and a strategic agent alike; its docker client gets the URL with its host as `host.docker.internal`, unless its network is `host`, and passes both into the container by name. A strategic agent's container can still read the project's token through the main checkout it mounts; with it, it is served as a session started by hand is |
| What it serves | The main checkout, read when it starts: restart it after changing `system-flow.yaml` |
| Stopping | `flai mcp stop` ends held `wait_for_events` calls as waits that ran out, so a waiting agent gets an answer, not a broken connection, and simply starts a session again when the server is back. On a server `flai host` keeps, `flai mcp stop` lasts about a second, until the host starts it again. To stop it for good, stop serving the project (`flai dashboard stop`) or run `flai host stop mcp` |

Started by hand, it listens on this machine only. `--addr 0.0.0.0:4243` or another interface is allowed and logged as a warning, `listening beyond this machine`: the token travels in every request and flai does not encrypt it, so beyond the machine put an SSH forward, a tunnel, or a proxy that terminates TLS in front and give agents that address. A Docker network's gateway, which only the host and its containers reach, is logged at info instead.

For the servers `flai host` starts, `mcp.bind` sets the addresses once for every project on the host ([ADR-0293](../../design/adrs/0293-mcp-bind-holds-one-address-or-several-or-auto-the-default-which-flai-host.md)). It holds one address or several, each an IP address or a host name without a port, or `auto`, and is `auto` when unset. `flai serve mcp bind <address> [<address>...]` sets it, `flai serve mcp clear` goes back to `auto`, and `flai serve mcp show` prints it and what `auto` resolves to now. Only you set it: `flai guard` refuses `bind` and `clear` to agents ([ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)).

| `mcp.bind` | What each server listens on |
|-|-|
| unset or `auto`, Docker Desktop | `127.0.0.1` |
| unset or `auto`, a native engine | `127.0.0.1` and the gateway of the network the container harness runs on (`flai serve agent harness container --network`, the default bridge's `172.17.0.1` unless set) |
| unset or `auto`, no Docker, or `docker` cannot say | `127.0.0.1`, and the host log warns `mcp auto resolved to loopback alone` |
| `auto 10.0.0.5` | what `auto` gives, and `10.0.0.5` |
| `127.0.0.1 172.17.0.1` | those two, whatever the engine |

`flai host` resolves `auto` at each server start, asking `docker info` for the engine and `docker network inspect` for the gateway. Every address listens on the project's one port; the port moves only to one free on every address. An address this machine cannot listen on is dropped with a warning, `mcp address dropped`, while another remains. A server keeps the addresses it started on: after a switch between Docker Desktop and a native engine, run `flai host restart mcp`. On Docker Desktop, measured under WSL2, a container on the default bridge reaches `127.0.0.1` as `host.docker.internal`, and a bind to WSL's own `docker0` address was not reachable from its containers. On a native engine every container on the network can reach the gateway address; the token guards it. `0.0.0.0` reaches every container too, with the warning above.

`flai serve` refuses each container start whose agent could not reach the server: on an engine other than Docker Desktop, with the container off the host's network, when the server's URL is on loopback and it listens neither on the network's gateway nor on `0.0.0.0` or `::`. The refusal names, in order, `flai serve mcp bind auto` then `flai host restart mcp`, then `flai serve mcp bind 127.0.0.1 <gateway>`, then `--network host`. An engine `docker info` cannot name is warned of and the start goes on ([ADR-0269](../../design/adrs/0269-flai-serve-refuses-a-container-start-whose-http-mcp-server-listens-on-loopback.md)). The [user guide](../users/flai.md#serving-agents-over-mcp) has the commands.

**The dashboard's `/mcp` is gone.** Until flaiover 0.22 the dashboard served MCP itself (ADR-0024, superseded). Any request to `/mcp` now answers 410 with a message naming `flai mcp start`, so an agent configured for the old address is told what to do. `FLAIOVER_MCP_MAX_SESSIONS` and `FLAIOVER_MCP_IDLE_MINUTES` no longer mean anything.

### An agent in a container: pilot (S-0507)

An agent in one of flai's agent images reaches this server over HTTP. Each flai release publishes signed images to GHCR, which `flai image ensure` pulls, or builds on this host when it cannot, and over them it builds the project's layer ([docker.md](../../design/tech/docker.md)). Their entrypoint is pilot, a second program built from flai's source, which each flai release ships for Linux beside flai. pilot reads one start request on standard input, which names the story, the agent, the harness to run, and the variables that hold this server's URL, token, and Host, and runs that harness. How it works is in [flai-cli.md](../../design/system/flai-cli.md#pilot-the-agent-images-entrypoint-s-0507).

| | |
|-|-|
| What pilot reads | The start request and the environment variables the container is given. No file of yours |
| What pilot writes | Only in the cache folder mounted into the container: the harness's MCP file and a record of each session it started, so that a later run resumes it |
| The token | Never written to a file or a log. The MCP file names the variable that holds it, and the harness reads the variable. Pass it with `docker run -e NAME`, which copies it from your environment, not as an argument |
| Its own output | One line as it starts the harness and one as the harness ends, prefixed `pilot:`, on standard error. It never prints a value, the session, or the command it runs |

`flai serve` runs a story's agent this way on the `container` harness (**In a container**, in [Starting an agent when a story becomes ready](#starting-an-agent-when-a-story-becomes-ready)), and the strategic agents too ([Strategic agents in a container](#strategic-agents-in-a-container-s-0509)). In this repository, `scripts/agent-container.sh S-nnnn` runs one by hand. It asks the installed flai for the URL and token (`flai mcp status`, `flai mcp token`) and passes them by name. Run that way, the agent holds the project's token, so the server serves it as a session started by hand, with no orchestrator role and no auto-approve ([ADR-0348](../../design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)).

### The tunnel expectation

The dashboard speaks plain HTTP and the token travels in every request. On the machine itself or a network you trust that is acceptable. Anywhere else, put a tunnel or a reverse proxy that terminates TLS in front of it and use the `https` address; never publish the dashboard's port to the internet as it is. To keep it to the host and let only the tunnel reach it, bind it to loopback: `dashboard.bind: 127.0.0.1` in `system-flow.yaml`, or `flai dashboard --bind 127.0.0.1`. The same holds for `flai mcp` over HTTP, which has its own port and token.

Then admit the tunnel's or the domain's host name. The dashboard accepts a browser on the address the request comes to. A tunnel or proxy that rewrites `Host`, or serves the dashboard under another domain, needs that name in the host's configuration ([ADR-0193](../../design/adrs/0193-the-dashboard-accepts-a-browser-origin-naming-one-of-the-hosts-in-dashboard.md)):

```bash
flai config set dashboard.allowed_hosts flow.example.com
flai dashboard restart
```

The value is host names, each with an optional port, separated by commas, such as `flow.example.com, board.example.net:8443`. A name with no port means the scheme's default, 443 for `https`. `flai config set` refuses an entry that is not a host name: one with a scheme, a path, a space, a bad port, or an IPv6 address without brackets. The key is in your flai configuration, never in `system-flow.yaml` ([settings](settings.md#flai-configuration)). The Host page's Addresses area sets the same key once `flai serve enable settings --all-projects` is on. The running container keeps the list it was started with: `flai dashboard restart` or `upgrade`, or a restart by [the dashboard's watch](#the-dashboards-watch), applies a change. `flai dashboard status` says what list the container runs with and when the configuration names another.

Without the name, pages load but the live events socket, `/api/events`, answers 403 to the browser's `Origin`, and every page shows "Reconnecting…".

### How the dashboard knows whether it is served over HTTPS

It matters for one thing: the browser's session cookie is marked `Secure` exactly when the page is served over HTTPS, and a browser drops a `Secure` cookie it receives over plain HTTP from anywhere but `localhost`.

- **Directly, over plain HTTP** (by `localhost`, a LAN address, a VPN address): nothing to configure. The dashboard sees that the connection is plain and sets an ordinary cookie.
- **Behind a proxy or tunnel that terminates TLS**: it must tell the dashboard the original scheme in `X-Forwarded-Proto`. cloudflared, Caddy, and Traefik send it unasked; nginx needs `proxy_set_header X-Forwarded-Proto $scheme;`. The dashboard takes the first value of the header, accepts only `http` or `https`, and otherwise goes by the connection. Without the header the cookie is not `Secure` although the page is HTTPS, which works and is weaker than it should be.
- A client that sends `X-Forwarded-Proto: https` by itself over plain HTTP affects only its own session: its cookie is marked `Secure` and its browser drops it.

Until flaiover 0.22.3 the dashboard took every request for HTTPS, so logging in from any address but `localhost` over plain HTTP came straight back to the login page with no reason given (S-0083). The login page now checks that the session was kept and says so when it was not. Bearer tokens were never affected.

### Project identity

Every `/api/*` response of the dashboard, and every answer of `flai mcp` over HTTP, names the project it came from: the headers `X-Flai-Project-Key` and `X-Flai-Project-Name` (URI-encoded), and `project: { name, key }` in JSON object bodies. Both come from `name` and `key` in `system-flow.yaml`; `flai check` warns when `key` is missing. The dashboard's refusals for lack of a token carry neither; flai's MCP server sends the headers on refusals too, since its caller chose the project by choosing the address.

## Authentication

Every request except `/_health` and `/_ready` needs the token (ADR-0018), one per user since S-0080, shared by every project the dashboard serves (ADR-0033).

| Step | How |
|------|-----|
| Set | `flai dashboard` generates it once, on first use: 32 random bytes, base64url. `flai dashboard token` prints it; `--rotate` replaces it and restarts the shared container, ending every session for every project it serves |
| Stored | Beside `flai serve`'s own state (the `serve` folder next to your flai configuration), mode 0600, shared by every project registered with that `flai serve`. That folder must be outside version control; `flai check` still refuses a repository where any project's old `.flai-cache/` is not git-ignored |
| Handed to the container | Bind-mounted read-only at `/run/secrets/flaiover_token` with `FLAIOVER_TOKEN_FILE` pointing at it. Never an environment variable, so `docker inspect` does not show it |
| Browser | Open the login link (`http://host:4242/login#token=...`). The fragment never leaves the browser; the page exchanges it for an HttpOnly, SameSite=Lax cookie (Secure over HTTPS, which the dashboard knows as described under the tunnel expectation) and rewrites history. Pasting the token on `/login` also works |
| Agents and tools | `Authorization: Bearer <token>` on every request |
| Metrics | `/metrics` needs the token unless `FLAIOVER_METRICS_PUBLIC=true` |
| Development | `scripts/flaiover-dev.sh` points the dev server at the same file; `FLAIOVER_AUTH=off` disables authentication outside production only |

Exposure, plainly:

| Risk | Answer |
|------|--------|
| Sniffed on the network | flaiover speaks plain HTTP. Beyond a trusted LAN, terminate TLS in a tunnel or proxy; the cookie is then marked Secure |
| Token in logs | Request logs carry method, route, status, and duration only; never header or cookie values |
| Token in the image or repository | Never baked in, never committed; verified by `flai check` |
| Guessing | 256 bits of randomness |
| Stolen cookie | HttpOnly blocks script access; rotation invalidates every session |
| Docker socket access on the host | Can read the mounted file; that is host ownership, not something the token scheme addresses |

## Access to the image

`ghcr.io/bytepunx/flaiover` is a private package while the repository is private, so a plain `docker pull` is refused. Three ways in:

| Path | What to do |
|------|------------|
| Let `flai` log in | Have `GITHUB_TOKEN` or `GH_TOKEN` set, or be logged in with `gh`, and give the token the `read:packages` scope: `gh auth refresh -h github.com -s read:packages`. On a refused pull `flai dashboard` runs `docker login ghcr.io` with that token and retries once. The token never appears in arguments or logs |
| Log in yourself | `gh auth token \| docker login ghcr.io --username <github-user> --password-stdin`, then `flai dashboard` or the `docker run` above |
| Build locally | In the monorepo, `flai dashboard --build` (or `make flaiover-image` then `flai dashboard --image flaiover --tag local`) builds `flaiover:local` from `flaiover/Dockerfile` and runs it; no registry access needed |

Making the package public on GHCR removes the need for a token entirely; that is an organisation setting, not something `flai` changes.

## The image

`ghcr.io/bytepunx/flaiover` is built from `flaiover/Dockerfile` at the repository root: the SvelteKit build on `node:24.22.2-alpine3.24`, named by its digest, and nothing else (no `flai`, no `git`, no `ssh`; the label `dev.system-flow.flai` names the flai of the commit it was built and tested with), listening on `3000`, running as an unprivileged user by default and working under any `--user`. Tags: `latest` (main), `X.Y.Z` and `X` from `flaiover/vX.Y.Z` release tags, and `sha-<commit>`. While the repository is private the package is too: `docker login ghcr.io` with a token that has `read:packages` before `flai dashboard` can pull it. The container writes nothing that outlives it: it has no volume, and its only home is `/tmp`.

Build locally with `make flaiover-image` (tag `flaiover:local`) and run it with `flai dashboard --image flaiover --tag local`. A local build is on no signed list and has no release stamp, so `flai serve` dials it only with `dashboard.allow_unsigned` on ([Allowing unsigned builds](#allowing-unsigned-builds-s-0239)).

## Telemetry

flaiover follows the logging and telemetry conventions.

| Signal | Where | Notes |
|--------|-------|-------|
| Logs | stdout, one JSON event per line | `ts`, `level`, `service`, `component`, `msg`, and fields; one line per request with `trace_id` (or `request_id` when tracing is off), `method`, `route`, `path`, `status`, `duration_ms`; `LOG_LEVEL` (`debug`, `info`, `warn`, `error`), `LOG_FORMAT=text` for key-value text outside production |
| Liveness | `GET /_health` | Always 200 while the process runs; touches nothing |
| Readiness | `GET /_ready` | Checks that flai on the host is connected (`host_flai`) and, through it, the project's manifest (`project`), with a two second timeout each; 503 names the failing check. Since S-0162 it asks for nothing more than the manifest, so a probe costs flai under a millisecond |
| Metrics | `GET /metrics` | Prometheus format: `flaiover_http_requests_total{method,route,status}`, `flaiover_http_request_duration_seconds` (histogram), `flaiover_http_requests_in_flight`, `flaiover_build_info{version,commit,signed}` (the flaiover release tag and commit baked into the image, and `signed`, `true` when the image's [release stamp](#the-release-stamp) verified at start and `false` otherwise), plus Node process metrics prefixed `flaiover_`. Route labels are SvelteKit route ids, never paths with IDs |
| Traces | OTLP/HTTP | Exported only when `OTEL_EXPORTER_OTLP_ENDPOINT` is set; one server span per request named `<method> <path>` with W3C context taken from the incoming headers; standard `OTEL_*` variables apply (`OTEL_SERVICE_NAME`, `OTEL_TRACES_SAMPLER`, `OTEL_TRACES_SAMPLER_ARG`) |

Local stack: `docker compose -f flaiover/compose.yaml up --build` runs the dashboard on <http://localhost:4242>, given the login token's file from `~/.flai/serve/dashboard.token` (set `DASHBOARD_TOKEN_FILE` to the `file` that `flai dashboard token --json` names when flai runs with another config), next to `grafana/otel-lgtm` (collector, Tempo, Prometheus, Loki, Grafana on <http://localhost:3001>), with traces exported to it by default.

## Security posture

The dashboard is built for one person, or a small team on a network they trust. It is not built to face the internet: it speaks plain HTTP, and one token opens everything it serves.

| What | How it stands |
|------|---------------|
| Who can log in | Anyone with the dashboard token (above): one per user, shared by every project that user's `flai serve` holds ([ADR-0033](../../design/adrs/0033-one-login-token-and-one-agent-credential-per-user-serve-every-project.md)). There are no accounts and no roles; every holder acts as you |
| What the token can do | Through `flai serve`, change every project the dashboard serves: moves, edits, new items and ADRs, acceptances, thread entries, all committed with your git identity. With a host action on, what that action does: push and publish with your credentials (`push`), start an agent on this host for a story moved to ready (`agent`), run the review checks (`checks`), restart or upgrade the container (`dashboard`), start and stop flai's processes (`host`), change settings (`settings`), and with `settings --all-projects`, run any command on this host as you ([the settings host action](#the-settings-host-action-changing-the-hosts-settings-from-the-dashboard-s-0105)). Every host action is off until you enable it |
| Where it listens | Every interface of the host at port `4242` by default, so a team can reach it over a private network or VPN. `--bind 127.0.0.1` or `dashboard.bind: 127.0.0.1` keeps it to this machine |
| On the wire | Plain HTTP; the token or the session cookie travels in clear on every request. Beyond a trusted LAN, terminate TLS in a tunnel or proxy and use the `https` address ([the tunnel expectation](#the-tunnel-expectation)) |
| Allowed hosts | `dashboard.allowed_hosts` widens only which origins a browser may open the live events socket from. It does not change who may log in: every request still needs the token ([ADR-0193](../../design/adrs/0193-the-dashboard-accepts-a-browser-origin-naming-one-of-the-hosts-in-dashboard.md)) |
| What the container holds | No file of any project, no git, no credential but the two secret files; it can reach the projects only by asking `flai serve` ([ADR-0031](../../design/adrs/0031-the-dashboard-s-container-holds-nothing-of-the-project-a-port-and-two-secrets.md)) |

What to do:

- Never publish port `4242` to the internet or forward it through a router. A public address with this dashboard behind it is a public way to commit to your repositories, and with host actions on, to act on your machine.
- On a machine only you use, bind it to loopback. For access from elsewhere, keep it on loopback and put a tunnel you trust (cloudflared, Tailscale, an SSH forward, a TLS reverse proxy) in front of it.
- Enable host actions only when you want them from the board, and `settings --all-projects` only on a dashboard that nobody else can reach.
- Share the login link only with people you would let commit as you. Rotate the token (`flai dashboard token --rotate`, or from the Settings page) when someone should no longer have it, or when in doubt; rotation ends every other session.

### The release stamp

Every release of flai and of the dashboard carries a release stamp (S-0235). Before the build, CI signs one line, `<component> <version> <commit>`, with the release key. flai carries the line and its signature in the binary. The dashboard's image keeps them as the file `/app/release-stamp`. Only a release tag is stamped: `latest` and `sha-*` from `main`, an image from `flai dashboard --build` or `make flaiover-image`, and a flai built from source carry none. The key's fingerprint is under [Current key](runbooks/release-key.md#current-key) in the release key runbook.

Each component checks its own stamp at start. It verifies the signature with the release key it carries, and checks that the line names the component, version, and commit it reports. A build that reports a release version and has no valid stamp is warned about once, and runs on.

| Component | Where you see the stamp | The warning at start |
|-----------|-------------------------|----------------------|
| flai | The last line of `flai version`: `release: signed`, `release: development build, no stamp`, `release: missing stamp`, or `release: invalid stamp: <reason>`; `release` in `flai version --json` ([flai version](../users/flai.md#version)) | `flai serve` logs `release stamp not valid`, with the state and the reason |
| Dashboard | The `signed` label of `flaiover_build_info` on `/metrics` ([Telemetry](#telemetry)), and `release_stamp` on the `server started` log line | The server logs `release stamp not verified`, with the state, the reason, and the file |

A development build has no stamp and is not warned about at start: a flai whose version is `dev` or starts `0.0.0`, and a dashboard whose `FLAIOVER_VERSION` is unset or starts `0.0.0`. An image built from `main` or by `flai dashboard --build` reports the newest release tag as its version, so it warns once at start. That is expected for a dashboard you build yourself. On the connection, a build with no stamp is refused, whatever its version ([The stamp on the connection](#the-stamp-on-the-connection-s-0237)), unless you allow unsigned builds ([Allowing unsigned builds](#allowing-unsigned-builds-s-0239)).

What the stamp proves, and what it does not:

- **It names the peer's release and refuses builds that are not one.** A valid stamp is a statement the release key signed, naming the component and its version. flai and the dashboard exchange stamps on the connection, and each refuses a peer whose stamp is missing, does not verify, or names another component (S-0237).
- **It does not prove that the peer is that release, against anyone who holds a release binary and the credential.** A running process cannot prove which code it runs. Whoever holds the agent credential and can run code on the host or in the container can replay a real stamp from a build that is not that release. It does not defend against someone who holds the credential.
- **The credential stays the boundary of the channel.** The agent credential is what keeps the connection yours ([The connection from flai on the host](#the-connection-from-flai-on-the-host)), and signing does not move it.
- **What it stops is the honest mistake.** A flai built from a branch pointed at a production dashboard, a local image left running, or a release of one talking to a snapshot of the other, made visible by name.

The design is in [Signing releases and verifying the peer](../../design/system/release-signing.md#verifying-the-peer).

### The stamp on the connection (S-0237)

When `flai serve` connects for a project, flai sends its stamp in `hello`, and the dashboard sends its own in the answer. Each checks the other's before the credential proof: the dashboard checks flai's before it sends its nonce, and flai checks the dashboard's before it sends its own proof. Each verifies the signature with the release key it carries, and checks that the stamp names the component it expects: `flai` from flai, `flaiover` from the dashboard. Neither compares versions. A stamp that fails closes the connection with close code 4403 and the reason `unsigned peer: <fault>`.

| Fault | What it means |
|-------|---------------|
| `missing stamp` | No stamp: a development build, or a flai or dashboard older than this release, which sends none |
| `invalid signature` | The stamp is malformed, or the release key did not sign it |
| `wrong component <name>` | The stamp is signed, but for another component, such as a flai's stamp sent by a dashboard |

A refusal shows on both sides:

| Where | What it says |
|-------|--------------|
| flai's log, `serve.log` | One `error`, `connection refused as unsigned`, with `refused_by` (`dashboard` or `flai`), `reason`, and `peer_version`; once per refusal, not at every retry |
| The dashboard's log, `flai dashboard logs` | One `warn`, `host flai refused: unsigned peer`, with `project`, `flai`, and `reason` |
| `flai serve status` | `not connected: the dashboard refused this flai: unsigned (missing stamp)`, or `not connected: flai refused the dashboard: unsigned (wrong component flai, dashboard 1.2.3)`; in `--json`, `refused_by`, `refused_reason`, `peer_version`, and `peer_signed` beside `last_error` |
| `flai host status` | One line per refused project under `serve`, by its folder |
| `flai dashboard status` | `host flai: flai serve runs (pid N) but is not connected:` and the same words; `refused` under `host_flai` in `--json` |
| The dashboard | When it refused flai: the badge `host flai: refused (unsigned)`, a banner on every page of that project saying what to do, and `(refused: unsigned flai)` beside the project in the switcher ([users guide](../users/flaiover.md#host-flai)). When flai refused it: only that no flai is connected |

After a refusal from either side, flai waits a minute before it dials that project again, as after 4409.

What to do:

- **Run released builds of both, from the same release, and upgrade them together.** A flai or a dashboard older than this release sends no stamp, so the other refuses it as `missing stamp`, both ways.
- **The dashboard.** Pin a release tag with `flai config set dashboard.tag X.Y.Z`, then run `flai dashboard upgrade`, or run `flai dashboard upgrade --published --tag X.Y.Z`. Versions on the dashboard's Updates page deploys a release too, but only while flai is connected to it, since the page reaches the host through flai. The registry's `latest` and `sha-*` image tags are builds of `main` and carry no stamp, but `dashboard.tag: latest` is the newest flaiover release, run by the digest its signed list names (S-0236).
- **flai.** `flai host upgrade` installs the newest release and restarts everything it runs. Otherwise install with `install.sh` or `flai self-upgrade`, then run `flai serve stop` and `flai dashboard`.
- **A development build is refused by default.** A flai from `scripts/flai.sh` or `goreleaser --snapshot`, and an image from `flai dashboard --build`, `make flaiover-image`, or `main`, carry no stamp. To run one on purpose, allow unsigned builds ([Allowing unsigned builds](#allowing-unsigned-builds-s-0239)).
- **`invalid signature` or `wrong component` from a build you installed as a release** means the release key did not sign it for that component. Replace it with a release from the steps above.

### The image flai dials (S-0238)

Before `flai serve` dials a dashboard, it asks Docker which image the dashboard's container runs, and dials only an image a signed digest list names ([ADR-0070](../../design/adrs/0070-releases-are-signed-with-a-cosign-key-pair-verified-before-they-are-installed.md)). The stamp is what the peer says about itself. This is what Docker says about the peer.

- **What it measures.** `docker inspect --type container flaiover` gives the container's ID, its image ID, and its `FLAIOVER_VERSION`. `docker image inspect` of that image gives its `RepoDigests`, the registry digests it was pulled under. flai compares each with the verified digest lists kept in `dashboard-digests` beside `flai serve`'s state. When none of the container's version is kept, it fetches and verifies that version's list first. An image a list names is signed. An image no list names is unsigned, and so is a local build, which has no `RepoDigests`. Docker, not the peer, says what the container runs, so nothing the dashboard sends changes the verdict.
- **When it runs.** Before every dial and every reconnection, for each served project and for each connection that offers repositories for import. An unsigned image is not dialled. `serve.log` gets one `error`, `flai refused to dial the dashboard`, with the reason, once per refusal. flai looks again a minute later, and every minute after, so a container restarted from a signed image is dialled at the next look.
- **When it falls back to the stamp alone.** When it cannot measure: the dashboard URL's host is not `localhost` or a loopback address, so the dashboard runs on another host; `docker` is not on `PATH` where `flai serve` runs; no container `flaiover` is on this host; `docker inspect` fails; or `flai serve` cannot load the release keys it verifies the lists with. flai then dials, and [the stamp on the connection](#the-stamp-on-the-connection-s-0237) alone admits or refuses the dashboard.

| Where | What it says |
|-------|--------------|
| `flai serve status` | Under each project: `image: signed, flaiover <release>, <digest>`, `image: the dashboard runs an unsigned image <image ID> (<RepoDigests>); flai does not dial it`, `image: the dashboard runs an unsigned image <image ID> (<RepoDigests>); dialled, as unsigned is allowed` ([Allowing unsigned builds](#allowing-unsigned-builds-s-0239)), or `image: not measured: <reason>; the release stamp alone is checked`. A refused project's line reads `not connected: flai refused the dashboard: the dashboard runs an unsigned image …`, with the reason. `images` by project folder in `--json` |
| `flai host status` | The same image line under `serve`, after the project's folder; `images` in `--json` |
| `flai dashboard status` | Below the digest line: `flai serve: dials it, signed`, `flai serve: refused it: the dashboard runs an unsigned image …; it does not dial it`, `flai serve: dials it as unsigned is allowed: the dashboard runs an unsigned image …`, or `flai serve: image not measured: <reason>; the release stamp alone is checked`; `serve_image` in `--json` |

What to do with an unsigned image: run a signed release with `flai dashboard upgrade`, or pin one with `flai config set dashboard.tag X.Y.Z` and then `flai dashboard upgrade`. If nobody meant to change the image, find out who restarted the container from another one, or moved its tag, before you run it again. `flai dashboard --build` and `make flaiover-image` build an image with no `RepoDigests`, so flai does not dial it unless you allow unsigned builds ([Allowing unsigned builds](#allowing-unsigned-builds-s-0239)). The [flai guide](../users/flai.md#flai-serve-flai-on-the-host-for-the-dashboards) has each line and what it means.

### Allowing unsigned builds (S-0239)

A development build carries no release stamp, and a dashboard image you build is on no signed digest list. By default both are refused: [The stamp on the connection](#the-stamp-on-the-connection-s-0237) and [The image flai dials](#the-image-flai-dials-s-0238) say how. `dashboard.allow_unsigned` lets them through on purpose ([ADR-0070](../../design/adrs/0070-releases-are-signed-with-a-cosign-key-pair-verified-before-they-are-installed.md)). It is for development builds only: a flai you build from source, and a dashboard image from `flai dashboard --build`. A release of flai with the published dashboard image needs no allowance. The settings are in [settings.md](settings.md).

| Where you set it | How | What it covers |
|------------------|-----|----------------|
| The host's flai configuration | `flai config set dashboard.allow_unsigned true`, with the configuration of the `flai serve` that dials the dashboard | Every project that flai serves |
| The project's `system-flow.yaml` | `dashboard.allow_unsigned: true`, or `false` | That project, over the host's setting |
| One start of the container | `flai dashboard --allow-unsigned` | That start only; it writes nothing to the configuration |

What it lets through:

| Who | Without the allowance | With it |
|-----|-----------------------|---------|
| `flai serve`, before it dials | Does not dial an image no signed list names | Dials it. `serve.log` says so once, at `info`: `dashboard image is on no verified digest list; dialled as unsigned is allowed`. `flai serve status` says `image: the dashboard runs an unsigned image <image ID> (<RepoDigests>); dialled, as unsigned is allowed`, and `flai dashboard status` says `flai serve: dials it as unsigned is allowed: the dashboard runs an unsigned image <image ID> (<RepoDigests>)`; `allowed` in the verdict in `--json` |
| `flai serve`, on the connection | Refuses a dashboard that sends no stamp | Accepts it |
| The dashboard, on the connection | Refuses a flai that sends no stamp | Accepts it, when its container was started with `FLAIOVER_ALLOW_UNSIGNED=1` |

What it does not let through:

- **A bad stamp.** A stamp that does not verify, or names another component, is refused with close code 4403 either way, as `invalid signature` or `wrong component <name>`. The allowance admits a missing stamp only.
- **A peer without the credential.** Both sides prove the agent credential either way. The allowance changes nothing about who can connect.

How each side learns it:

- **flai serve** reads the allowance again before each dial, the project's manifest over the host's configuration. Turning it on takes effect at the next dial, within a minute of a refusal. Nothing needs a restart.
- **The dashboard** learns it only when its container starts. `flai dashboard` starts the container with `--env FLAIOVER_ALLOW_UNSIGNED=1` when the allowance is in force for the project, with `--build`, or with `--allow-unsigned`, and prints:

  ```text
    unsigned allowed: started with FLAIOVER_ALLOW_UNSIGNED=1, it serves a flai with no release stamp
  ```

- **Restarts keep it.** The container's record keeps it, so `flai dashboard restart`, `flai dashboard upgrade`, and the host's watch start the container again the same way. `restart` and `upgrade` also add it when the setting is on now. They never remove it: only a fresh start does, `flai dashboard stop` once no other project is registered, then `flai dashboard` with the allowance off.
- **A running container is not changed.** When the container already runs without it, `flai dashboard` says so and starts nothing:

  ```text
    unsigned not allowed: flaiover already runs, started without FLAIOVER_ALLOW_UNSIGNED=1, which only a start gives; set dashboard.allow_unsigned and run flai dashboard restart
  ```

Allowed is never silent. Each connection it lets through names its unsigned sides: `flai`, when the flai on the host has no release stamp, and `dashboard`, when the dashboard sent none. Both can be unsigned at once: `flai and dashboard`. A side without a stamp names itself whether or not its own allowance is on, since the other side's let it through; it names the other side only when its own allowance admitted it. So flai and the dashboard name the same sides. A signed pair shows nothing, with the setting on or off: the allowance permits, it does not downgrade.

| Where | What it says |
|-------|--------------|
| flai's log, `serve.log` | One `warn` per connection, `connection allowed unsigned`, with `url`, `project`, and `unsigned`, the sides |
| The dashboard's log, `flai dashboard logs` | One `warn` per connection, `host flai connected unsigned`, with `project`, `flai`, and `unsigned` |
| `flai serve status` | Under the project: `unsigned allowed: flai`, `unsigned allowed: dashboard`, or `unsigned allowed: flai and dashboard`; `unsigned` in the project's connection in `--json` |
| `flai host status` | Under `serve`: `<folder>: unsigned allowed: <sides>`; `unsigned`, by folder, in `--json` |
| `flai dashboard status` | `unsigned allowed: <sides>` under the `host flai` line. The container's line, `unsigned allowed: started with FLAIOVER_ALLOW_UNSIGNED=1, it serves a flai with no release stamp`, unless this project's flai is connected as a signed pair. `allow_unsigned` and `host_flai.unsigned` in `--json` |
| The dashboard | A banner on every page of the project, which cannot be dismissed, headed `unsigned allowed: <sides>`, and `(unsigned allowed: <sides>)` beside the project in the switcher ([users guide](../users/flaiover.md#unsigned-builds)) |

## Requirements

- Docker Engine 24 or newer on `PATH`
- `git` on `PATH` for template cloning
