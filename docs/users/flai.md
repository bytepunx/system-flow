---
title: flai CLI
updated: 2027-01-02
status: active
---

# flai

The system-flow command line tool. This guide says how the commands fit together; [flai-reference.md](flai-reference.md) lists every command and flag, generated from `flai --help`. The design is in [design/system/flai-cli.md](../../design/system/flai-cli.md).

## Install

One line on macOS or Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/bytepunx/system-flow/main/install.sh | sh
```

The script detects the OS and architecture, resolves the newest `flai/v*` release, and downloads the archive, `checksums.txt`, and the signature over it, `checksums.txt.sig`. It verifies the signature with `openssl` and the release key it carries, then the archive's SHA-256 against `checksums.txt`, and prints `Signature verified` on the way. A release it cannot verify is not installed ([What an upgrade verifies](#what-an-upgrade-verifies)). It then installs `flai` into `$HOME/.flai/bin`, a directory you already own, alongside flai's own config and cache under `~/.flai`. No `sudo` is ever used. It ends by printing where it installed and, if `$HOME/.flai/bin` is not already on your `PATH`, a line to add to your shell profile.

| Variable | Effect |
|----------|--------|
| `FLAI_INSTALL_DIR` | Install somewhere else, for example `/usr/local/bin` (needs write access there already; the script does not use `sudo`) |
| `FLAI_VERSION` | Pin a release, for example `1.0.3` |
| `GITHUB_TOKEN` or `GH_TOKEN` | Authenticate against the GitHub API. While the repository is private one of these, or a `gh auth login` session, is required; the script borrows `gh auth token` when it can |
| `FLAI_API` | Another source of releases that answers as GitHub's releases API does, such as a mirror (default `https://api.github.com`) |
| `FLAI_REPO` | The repository whose releases to install (default `bytepunx/system-flow`) |

### Upgrade

```bash
flai self-upgrade --check      # installed and latest versions
flai self-upgrade --list       # the published releases, newest first; installs nothing
flai self-upgrade              # replace this binary with the latest release
flai self-upgrade --version 1.0.3
flai self-upgrade --dir /some/other/directory
```

`self-upgrade` performs the same steps as the script from inside the binary: resolve, verify the signature, download, verify the checksum, and replace the running executable atomically ([What an upgrade verifies](#what-an-upgrade-verifies)). It uses the same token sources. Both try a call again when the connection to GitHub drops, up to three attempts in all, while a 401 or 404 still fails at once. Without `--version` it does nothing when the installed version is already the latest. With no `--dir` it replaces whichever binary is running, so once installed under `~/.flai/bin` an agent or a scheduled job can run `flai self-upgrade` itself, with no `sudo` and no extra configuration. The exception is a flai that runs from inside a system-flow project, such as a checkout's own `bin/flai`. It installs the release where `install.sh` would (`$FLAI_INSTALL_DIR`, else `~/.flai/bin`), leaves the checkout alone, and says to put that folder on your PATH ahead of the checkout's. A build there is replaced by the next build, and that folder exists on no other machine.

`--list` prints the published releases, newest first, with their dates (S-0298). It marks the installed one, the newest, any below the `flai.minimum` of the project in this folder or of a project `flai serve` serves, and any this flai cannot verify, which it will not install ([What an upgrade verifies](#what-an-upgrade-verifies)); `--json` gives the same as a list. `--version` installs any published release, an earlier one included, the way the newest is installed. A version that is not published is refused, naming the published ones, before anything is downloaded. One below a project's `flai.minimum` is installed with a warning: a flai below it will not read that project. Through the host, `flai host versions` and `flai host upgrade --version` do the same ([flai host](#flai-host-the-process-that-runs-flai-serve-and-the-mcp-servers)).

`FLAI_RELEASES_API` points it at another source of releases that answers as GitHub's releases API does, such as a mirror. `flai host check`, `versions`, and `upgrade`, `flai dashboard versions`, the MCP tool `versions`, and the dashboard's Check for upgrade, Versions, and Upgrade buttons, which ask the host, follow it too.

To test the installer or `self-upgrade` against a mirror or a build of your own, point both at it: `install.sh` with `FLAI_API` and `FLAI_REPO`, and `flai self-upgrade` with `FLAI_RELEASES_API` and `--repo`. In a checkout of this repository, `scripts/flai-snapshot.sh --local X.Y.Z` builds a release of the tree for this machine, and `scripts/release-server.sh` serves it on `127.0.0.1` as GitHub's releases API does:

```bash
scripts/flai-snapshot.sh --local 9.9.9
URL=$(scripts/release-server.sh --owner $$ --repo local/flai flai/dist)
FLAI_API="$URL" FLAI_REPO=local/flai FLAI_INSTALL_DIR=/tmp/flai sh install.sh
FLAI_RELEASES_API="$URL" flai self-upgrade --check --repo local/flai
```

The server stops when the shell that started it exits. `make install-test` does all of this and checks every install and upgrade, with no token and no request to GitHub. `make install-published-test` installs the latest published release from GitHub the same way, and needs a token.

#### What an upgrade verifies

Every flai release from 1.42.0 on is signed in CI with the release key ([ADR-0070](../../design/adrs/0070-releases-are-signed-with-a-cosign-key-pair-verified-before-they-are-installed.md)). The signature, `checksums.txt.sig`, covers `checksums.txt`, which holds the SHA-256 of every archive. So a release whose signature verifies is one the key's holder published, archive and all.

`flai self-upgrade` verifies the signature with the public key built into the flai that runs. It does so before it downloads the archive, then checks the archive against `checksums.txt`. `flai host upgrade` runs `flai self-upgrade` on the host, so the host's flai verifies with its own key. `install.sh` verifies with `openssl` and the key it carries. The key's fingerprint is under [Current key](../operators/runbooks/release-key.md#current-key) in the release key runbook.

A release that cannot be verified is refused. The refusal names the release and why. Nothing is replaced, and through the host nothing restarts.

| The refusal says | It means | Do |
|------------------|----------|----|
| it publishes no `checksums.txt.sig` | The release has no signature. Releases before flai 1.42.0, the first signed one, have none. | Install a signed release, such as the latest. `--version` cannot go back past 1.42.0. |
| the signature does not verify | The release may have been altered since it was signed. | Do not install it by other means. Report it to the repository's maintainers. |
| signed by a key this flai does not trust | The release key has changed since this flai was built. | Install the release the refusal names first, the newest this flai can verify: `flai self-upgrade --version X.Y.Z`, or `flai host upgrade --version X.Y.Z`. Then upgrade again. If it names none, install with `install.sh` and compare the key's fingerprint with [Current key](../operators/runbooks/release-key.md#current-key). |

`install.sh` refuses in the same cases, in its own words:

| The script says | Do |
|-----------------|----|
| `openssl is required` | Install `openssl` with your package manager (`apt install openssl`, `dnf install openssl`, `apk add openssl`, or `brew install openssl`) and run it again. |
| the release has no `checksums.txt.sig` | `FLAI_VERSION` names a release from before signing. Leave it unset for the newest, or name 1.42.0 or later. |
| the signature does not verify with the release key this `install.sh` carries | The release may have been altered, or signed by a newer key. Get the newest `install.sh`, as the one line above does, and run it again. |

The lists say beforehand what would be refused. `flai self-upgrade --list` and `flai host versions` mark each release this flai cannot verify `not installable:` with the reason. With `--json` such a release has `unverifiable: true`, `signature` (`missing`, `bad`, or `unknown-key`), and `reason`. To check, the list downloads `checksums.txt` and its signature for each release that publishes one, the first time; a release with none costs nothing. It keeps the verdict in `releases/verdicts.json` under `cache_dir` and reuses it until the release's assets or the keys this flai trusts change, so a second listing downloads nothing for a release it has checked. A download that fails fails the list and keeps nothing. Deleting the file is safe: the next listing only downloads again. Installing never reads it, and verifies every release from the network. `flai self-upgrade --check` says when the upgrade it reports is not installable. The dashboard's Updates page shows such a release as not installable and offers no way to install it ([flaiover guide](flaiover.md#host)).

flai 1.42.0 is the first signed release, but the check came in a later flai. A flai without the check installs any release unchecked, the one that brings the check included. From then on, every upgrade is verified.

To check a release by hand, follow [Check a release by hand](../operators/runbooks/release-key.md#check-a-release-by-hand).

### Other ways

With Go 1.26 or newer, `go install github.com/bytepunx/system-flow/flai@latest`. Or download an archive from the [releases page](https://github.com/bytepunx/system-flow/releases): releases named `flai vX.Y.Z` carry `flai_X.Y.Z_<os>_<arch>.tar.gz` (a zip on Windows) for Linux, macOS, and Windows on amd64 and arm64, plus `checksums.txt`. On Windows unpack the zip and put `flai.exe` on your `PATH`.

```bash
flai version
```

## Global flags

| Flag | Effect |
|------|--------|
| `--config <path>` | Use this config file. Falls back to `$FLAI_CONFIG`, then `~/.flai/config.json`. |
| `--json` | Structured output for scripts and agents. |
| `--yes`, `-y` | Answer yes to confirmations. |
| `--verbose`, `-v` | Debug-level log events on stderr. |

## Logging

Command output goes to stdout. Everything else is a structured log event on stderr, one per line, with `ts`, `level`, `component`, `msg`, and named fields. On a terminal events are key-value text; when stderr is redirected they are JSON. Levels are `DEBUG`, `INFO`, `WARN`, `ERROR`, and `FATAL`; a failed command logs one `FATAL` event with an `err` field and exits non-zero.

| Control | Effect |
|---------|--------|
| `--verbose` | Debug level, overrides `LOG_LEVEL` |
| `LOG_LEVEL` | `debug`, `info` (default), `warn`, `error`, `fatal` |
| `LOG_FORMAT` | `text` or `json`; default text on a terminal, json otherwise |
| `FLAI_SLOW_REQUEST` | How long a request to `flai serve` or `flai mcp` may take before its `request answered` event is logged at `INFO` rather than `DEBUG`; a Go duration, default `500ms` |

```bash
flai board 2>/dev/null                 # output only
LOG_FORMAT=json flai check 2>events.jsonl
```

### Request timing (S-0152)

`flai serve` and `flai mcp` log one `request answered` event, component `perf`, for every request they answer: a dashboard's method over the channel, or an MCP request, named by its tool for a tool call. It is measured inside flai, from when the request was read to when its answer is ready to write. Over the channel, writing the answer is timed apart and the event is logged after the write (S-0611). That time includes encoding the message and waiting for the connection's one write lock, which a large answer to another request may hold. So a request's duration in the dashboard's own log, less `duration_ms` and `send_ms`, is the network.

| Field | Holds |
|-------|-------|
| `transport` | `channel` (the dashboard) or `mcp` |
| `method` | The method, or the MCP tool |
| `project` | The project's key, over the channel |
| `duration_ms` | The time flai took to answer, until the answer was ready to write |
| `send_ms` | Over the channel only: the time to write the answer, the wait for the connection's write lock included. MCP answers are written by the MCP library, which flai does not time, so they have none |
| `bytes` | The answer's size: the JSON result over the channel, a tool's text over MCP |
| `phases` | Where the time went, longest first, as `name=milliseconds`, with `xN` for a step taken N times; phases nest and overlap, so they need not add up |
| `err` | The error answered, if any |

A request whose `duration_ms` and `send_ms` together come to `FLAI_SLOW_REQUEST` or more is logged at `INFO`, so a small request stuck behind a large answer's write shows; the rest at `DEBUG`. `wait_for_work` and `wait_for_events` wait by design and are logged at `DEBUG` however long they take.

Phases are named for what the time went to: `repo.open`, `repo.list` (every work item, the archive included when the method asks for it), `repo.get`, `board.load`, `board.view`, `merge.queue` (the merge queue beside the board), `release.pending`, `threads.read`, `threads.view`, `narratives.read`, `check.overlap` (the designer's inbox's overlapping touches), `docs.walk`, `doc.read`, `adrs.read`, `search.index`, `search.query`, `items.match`, `agent.state`, `agent.stream`, `manifest.load`, `changes.read`, `item.show`, `cancel.preview`, `accept.preview`, `stream.diff`, `stats.compute`, `order.by`, `promote.candidates`, `release.evaluate`, `encode`; and `exec.<program>.<command>` for each process flai started to answer, such as `exec.git.log`, or `exec.flai.move` for a write, which runs the flai command. Since S-0159 no read starts flai.

To time one method with no transport at all, ask it of `flai hostapi` with `--timing`; its event goes to stderr at `INFO` whatever it took:

```bash
flai hostapi --timing board.get '{"all":true}' >/dev/null
```

A story's sub-agents, read-only ones among them, and the strategic agents' own calls may run `flai hostapi` alone and with a read method, `--timing` included. The read methods are those on `HostAPIReads` in `flai/internal/guard/guard_tables.go`. `flai guard` refuses them every other method and names it: the host API's write methods are the story's agent's (S-0612, I-0307).

To see where `flai serve` spends its CPU, start it with `FLAI_PPROF_ADDR` set to a loopback address and read a profile with `go tool pprof`:

```bash
FLAI_PPROF_ADDR=127.0.0.1:6060 flai serve
go tool pprof 'http://127.0.0.1:6060/debug/pprof/profile?seconds=30'
```

## Configuration

`flai` keeps its settings in one JSON file per user: `~/.flai/config.json`, or the path in `--config`, or else `FLAI_CONFIG`. The first command that needs it creates it with these defaults:

```json
{
  "template": {
    "repo": "https://github.com/bytepunx/system-flow-template",
    "ref": "main"
  },
  "dashboard": {
    "image": "ghcr.io/bytepunx/flaiover",
    "tag": "latest",
    "port": 4242,
    "bind": "0.0.0.0",
    "push_key": "",
    "push_known_hosts": ""
  },
  "cache_dir": "~/.flai/cache",
  "author": "<your username>",
  "worktrees": {
    "relative_paths": false
  }
}
```

A key flai does not know is refused when the file is read, so a typo is an error rather than a silent default. flai writes the file with mode 0600, readable by you alone, since a notify channel's URL in it may carry a secret. A file an older flai wrote readable by others is narrowed to 0600 the next time flai reads it; when flai cannot change it, it warns and reads it as it is. `flai host` and `flai serve` keep their state, tokens, and logs in the folders `host` and `serve` beside this file, so a different `FLAI_CONFIG` gives them a separate home too. An agent container's flai gets `FLAI_CONFIG` and `FLAI_CACHE_DIR`, both pointing into the story's agent folder, so it writes nothing under the container's home ([Run a story's agent in a container](../operators/runbooks/agent-container.md#what-it-mounts)).

Read and change it by dotted key:

```bash
flai config get
flai config get template.repo
flai config set template.repo git@github.com:me/system-flow-template.git
flai config set template.ref my-branch
flai config set dashboard.port 8080
flai config set worktrees.relative_paths true   # opt in to relative worktree links, git 2.48 or newer
flai config path
```

| Key | Default | Meaning |
|-----|---------|---------|
| `template.repo` | `https://github.com/bytepunx/system-flow-template` | Where `flai new`, `flai import`, and `flai upgrade` take the template from when `--template` is not given: a git URL or a local directory |
| `template.ref` | `main` | The template's branch, tag, or commit, when `--ref` is not given. `main`, the template's default branch, follows releases: `flai new` and `flai import` take the newest version tag (`vX.Y.Z`), as does an empty ref or a release tag. Another branch or a commit is used as given ([Which template version](#which-template-version)) |
| `dashboard.image` | `ghcr.io/bytepunx/flaiover` | The image `flai dashboard` runs; another repository runs `dashboard.tag` as given, unsigned |
| `dashboard.tag` | `latest` | For `ghcr.io/bytepunx/flaiover`, the flaiover release: `latest` for the newest, `X.Y.Z` for that one, run by digest from its signed digest list ([What the dashboard verifies](#what-the-dashboard-verifies)). For another image, its tag |
| `dashboard.port` | `4242` | The host port the dashboard is published on |
| `dashboard.bind` | `0.0.0.0` | The host address it is published on; `127.0.0.1` keeps it to this machine |
| `dashboard.allow_unsigned` | `false` | `true` lets development builds of flai and the dashboard connect, and says so wherever the connection is shown ([Unsigned builds](#unsigned-builds)). A project's `system-flow.yaml` may set it over this |
| `dashboard.allowed_hosts` | empty | Host names, each with an optional port, separated by commas, that the dashboard also accepts requests for, such as a tunnel's or a domain's: `flai config set dashboard.allowed_hosts "flow.example.com, board.example.net:8443"`. The container gets the list on its next start, by `flai dashboard`, `flai dashboard restart`, or `flai dashboard upgrade`, and `flai dashboard status` says which list it runs with. Only this configuration sets it, never a project's `system-flow.yaml` |
| `dashboard.push_key`, `dashboard.push_known_hosts` | empty | Retired and ignored ([ADR-0031](../../design/adrs/0031-the-dashboard-s-container-holds-nothing-of-the-project-a-port-and-two-secrets.md)). They still load so an old file works, and `flai dashboard` names them when set; clear them with `flai config set dashboard.push_key ""` |
| `cache_dir` | `~/.flai/cache`, or `FLAI_CACHE_DIR` when the file is created | Where git templates are cloned, and where the release lists keep each release's signature verdict ([What an upgrade verifies](#what-an-upgrade-verifies)) |
| `author` | your login name | The default owner of new items and the default `--by` of transitions and acceptances |
| `worktrees.relative_paths` | `false` | Create story worktrees with relative links (git 2.48 or newer); see [Relative worktree links](#relative-worktree-links-opt-in) |

Point `template.repo` at any fork and `template.ref` at any branch, tag, or commit to use your own template. A local directory path also works, which is how the system-flow repo develops against its own `./template`. Git templates are cloned under `cache_dir`, and a clone of a branch is fetched again each time it is used; set `FLAI_CACHE_DIR` before the first run to choose where that default lands (for example inside a repository or a CI workspace). For the dashboard, flags come first, then the `dashboard` section of the project's `system-flow.yaml`, then these keys.

The same file holds what `flai serve` may do on this host. These keys are not reachable with `flai config set`, and nothing a dashboard can ask for writes them unless you enable the `settings` host action; each has its own command, run in a shell on the host:

| Key | Set with | Meaning |
|-----|----------|---------|
| `host_actions` | `flai serve enable <action>`, `flai serve disable <action>` | For each host action (`push`, `forge`, `auto-publish`, `agent`, `dashboard`, `checks`, `components`, `settings`, `host`, `plan`, `orchestrate`, `analyze`, `curate`, `assistant`, `template-upgrade`, `rebase-merge`, `delegate`, `merge-queue`, `formula`, `manual-tests`, `auto-approve`, `auto-upgrade`), the projects it is on for: main checkout paths, or `*` for every project. Absent means none. `flai serve actions` says what each lets a dashboard do; `auto-publish`, `auto-approve`, and `auto-upgrade` are shell only, and the dashboard neither shows nor changes them |
| `agent.projects.<root>` | `flai serve agent set`, `flai serve agent clear`, and `flai serve agent harness`, in the project or with `--project <root>` | One project's own `command`, `name`, and `harnesses`, read over the host-wide keys below, which `--all-projects` writes and every project with none of its own reads ([ADR-0261](../../design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)) |
| `agent.command` | `flai serve agent set -- <program> [args...]`, `flai serve agent clear`, with `--all-projects` for this key; without it, the project's own | What is started for a ready story that names no harness, when the project's default names none either, ahead of flai's built-in default, `claude-code`: an argument list, never run through a shell, with `{story}`, `{root}`, `{model}`, `{harness}`, and `{provider}` replaced |
| `agent.name` | `flai serve agent set --name`, with `--all-projects` for this key | The `FLAI_AGENT` prefix of the agents it starts, `agent` when empty; the story is appended, as in `agent-S-0104` |
| `agent.auto_restarts` | `flai serve agent set --auto-restarts <n>` | The host's fallback: how many times in a row `flai serve` restarts a story's agent on its own after it fails with its story in progress, 2 when unset, 0 never. A project's own `agent.auto_restarts`, set with `flai manifest set agent.auto_restarts=<n>`, wins over it ([ADR-0368](../../design/adrs/0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md)), and `flai migrate settings agent.auto_restarts` copies the host's value into each served project that sets none ([Host settings a project now holds](#host-settings-a-project-now-holds)); past it, `flai serve` opens a thread on the story for you ([ADR-0108](../../design/adrs/0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md)); since S-0532 the thread lists the story's `agent` events from the start of the first run it counted, oldest first, each with its time, `to`, and `why` |
| `agent.attended_minutes` | none | Retired ([ADR-0043](../../design/adrs/0043-flai-serve-starts-a-ready-story-s-agent-whenever-the-in-progress-limit-has-room.md)): a configuration that sets it still loads, and nothing reads it. `flai serve agent set --attended-minutes` is accepted and does nothing |
| `agent.harnesses.<name>.type`, `agent.harnesses.<name>.enabled` | `flai serve agent harness <name> --add --type <type>`, `--clone <new name>`, `--enable`, `--disable`, `--remove`, for the project's own entries only | A harness's name keys its entry; `type` is the adapter it runs, the one its name names when absent, and `enabled` `false` marks it off ([Named harnesses](#named-harnesses-the-projects-list)) |
| `agent.harnesses.<name>.program`, `agent.harnesses.<name>.args` | `flai serve agent harness <name> --program <path> -- [args...]`, `--reset`, with `--all-projects` for these keys; without it, the project's own | The program a harness is on this host, and the arguments that replace its adapter's defaults and say what the agent may do. A change of either clears the old one's budget hold ([flai serve](#flai-serve-flai-on-the-host-for-the-dashboards)) |
| `agent.harnesses.container.images`, `agent.harnesses.container.network`, `agent.harnesses.container.login` | `flai serve agent harness container --image <inner>=<image> --network <name> --login <path>`, `--reset` | The `container` harness's image for each inner harness, the Docker network its agents join, and the folder of your Claude login it mounts read-only ([In a container](#in-a-container-the-container-harness)) |
| `agent.harnesses.<name>.api`, `.base_url`, `.key_env`, `.spend_key_env`, `.models` | `flai serve agent harness <name> --api <api> --base-url <url> --key-env <variable> [--spend-key-env <variable>] [--model alias=name]...`, `""` clearing one, `--reset`, with `--all-projects` for these keys; without it, the project's own | The harness's provider, where the model calls of its agents go: the API, the URL, the name of the variable that holds the key, the name of the one that holds a key that reads the gateway's spend, and model aliases. See [Where its model's calls go](#where-its-models-calls-go-a-provider) |
| `agent.providers.<name>` | none | Retired ([ADR-0369](../../design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)): a configuration that holds it still loads, nothing reads it, and `flai check` warns `host.providers` with the `flai serve agent harness` command that sets its values on a harness |
| `forges.<name>.token_env` | `flai serve forge <name> --token-env <NAME>`, `--reset` | The name of the environment variable on this host that holds the forge's token, for a project that accepts through a pull request; `GITHUB_TOKEN` for `github` when unset. Never the token. See [Accepting through a pull request](#accepting-through-a-pull-request) |
| `checks.projects.<root>` | `flai serve checks set --name <name> -- <program> [args...]`, `flai serve checks timeout <minutes>`, `flai serve checks clear [name]`, in the project or with `--project <root>`; `flai serve checks move --to <root>` | One project's own checks on this host: `commands`, the named commands a story in review is checked with, in order, in its worktree, and `timeout_minutes`, the bound on one run of them together. Its commands run in place of the manifest's `checks:`, never merged with them, and its timeout in place of the manifest's `checks_timeout_minutes`. No other project reads it. `clear` with no name removes the whole entry ([ADR-0341](../../design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md)) |
| `checks.commands` | `flai serve checks move --to <root> [--to <root>...]` moves it into each named project's own checks and removes it; `flai serve checks clear --host-wide` removes it | Retired: the host-wide list a configuration may hold from an older flai. It still parses and reaches no project. While the configuration holds it, every checks run on this host is refused, for every project ([The checks host action](../operators/index.md#the-checks-host-action-s-0082), [ADR-0341](../../design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md)) |
| `checks.timeout_minutes` | as `checks.commands`; `move` copies it into each named project's own `timeout_minutes` | Retired: the host-wide bound from an older flai. It bounds no project's run, and while the configuration holds it every checks run on this host is refused, as for `checks.commands` |
| `import_roots` | `flai serve import add <folder>`, `flai serve import remove <folder>` | The folders whose git repositories the board offers to import, and whose repositories with a `system-flow.yaml` `flai serve` serves |
| `notify.url`, `notify.command` | `flai serve notify set --url <url> --command <command>`, `flai serve notify clear`, or the dashboard's Reminders section on Configuration › Features (`settings.notify`, [Features](flaiover.md#features)) | Where `flai serve` reminds you of a thread that has awaited you past a project's `threads.remind_after`: a webhook each reminder's JSON is POSTed to, and a shell command run with it on standard input. The dashboard shows only whether each is set, the webhook's scheme and host, and the command's program, never their values. See [flai serve](#flai-serve-flai-on-the-host-for-the-dashboards) |
| `mcp.bind` | `flai serve mcp bind <address> [<address>...]`, `flai serve mcp clear` | The addresses `flai host` starts each project's MCP server over HTTP on, one or several, or `auto`, all on each project's one port; `auto` when unset, which is `127.0.0.1` and, under a native Docker engine, the container network's gateway. Each server takes a change at its next start ([Serving agents over MCP](#serving-agents-over-mcp)) |

`flai serve agent show`, `flai serve agent harness <name>`, `flai serve forge`, `flai serve notify show`, `flai serve checks show`, `flai serve import list`, `flai serve mcp`, and `flai serve actions` print them. The [operator guide](../operators/index.md) says what enabling each host action gives a dashboard.

These keys are yours. `flai guard` refuses the commands that set them, and `flai config set` and `flai template use`, to every sub-agent and every session `flai serve` starts, whatever its role or permissions ([ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)). An agent asks you on a thread instead ([Sub-agents](#sub-agents)).

Environment variables flai reads:

| Variable | Effect |
|----------|--------|
| `FLAI_CONFIG` | The config file, when `--config` is not given |
| `FLAI_CACHE_DIR` | The `cache_dir` written when the config file is created |
| `FLAI_AGENT`, `FLAI_SESSION` | Who writes narrative entries, thread entries, and transitions, and in which session; `FLAI_AGENT` is also the MCP server's agent unless `flai mcp --agent` names one |
| `LOG_LEVEL`, `LOG_FORMAT` | See [Logging](#logging) |
| `FLAI_HOST_ADDR` | Where `flai host` listens, `127.0.0.1:4241` by default |
| `FLAI_RELEASES_API` | Another source of releases for `flai self-upgrade` and `flai host check` and `upgrade` |
| `FLAI_INSTALL_DIR` | Where `flai self-upgrade` from a checkout installs (`~/.flai/bin` by default) |
| `GITHUB_TOKEN`, `GH_TOKEN` | GitHub API and registry authentication for `flai self-upgrade` and `flai dashboard`; `gh auth token` is borrowed when neither is set |
| The variable `forges.<name>.token_env` names, `GITHUB_TOKEN` for `github` by default | The forge's token, read only when flai calls the forge, such as `flai forge check`, `flai forge push`, and `flai serve`'s push of a story in review; nothing is borrowed when it is unset, and no agent `flai serve` starts gets it ([Accepting through a pull request](#accepting-through-a-pull-request)) |

`flai host` sets `FLAI_HOST_URL` and `FLAI_HOST_TOKEN` for the processes it runs, and `flai serve` sets `FLAI_MCP_URL` and `FLAI_MCP_TOKEN` for a run that reaches its MCP server over HTTP ([Serving agents over MCP](#serving-agents-over-mcp)); do not set them yourself.

## Version

```bash
flai version
flai version --json
```

Prints the version, commit, build date, and Go version, and whether the build is a signed release.

A build from a tree by `scripts/flai.sh` prints that tree's commit and its commit time as the build date, a story's worktree included: `scripts/flai-build.sh` links them from git run in the tree (I-0348). Where git cannot answer, both print `unknown`.

A release of flai carries a release stamp: the line `flai <version> <commit>`, signed with the release key in CI before the build (S-0235). flai checks it against the release key it carries and its own version and commit. The last line of `flai version` says what it found:

| Line | Meaning |
|------|---------|
| `release: signed` | The stamp is valid: this build is the release it names |
| `release: development build, no stamp` | A build with no release version (`dev`, empty, or starting `0.0.0`), such as one from `scripts/flai.sh` or `goreleaser --snapshot`. It has no stamp, and nothing warns about it |
| `release: missing stamp` | A build that claims a release version and has no stamp |
| `release: invalid stamp: <reason>` | The stamp does not verify against the release key, or names another component, version, or commit |

`flai version --json` adds `release`: `statement` and `signature` as built in (empty when there are none), `state` (`signed`, `missing`, or `invalid`), `reason` when it is invalid, and `development`. It also carries `task_done_rules`, the number `flai task done` compares with the newest release's (S-0445, [Closing a task](#closing-a-task)). `flai serve` checks the same stamp at start: a build with a release version and no valid stamp logs one warning, `release stamp not valid`, with the state and the reason, and runs on. What the stamp proves and what it does not is in [The release stamp](../operators/index.md#the-release-stamp) of the operators guide.

## License

```bash
flai license
flai license --json
```

Prints the Bytepunx Shield License, the terms flai, flaiover, and the system-flow repository are distributed under. The text is built into the binary, so what prints is the license of the very flai that prints it, and a copy travels with every copy of flai, as the license requires. It is the same text as `LICENSE.md` at the root of the repository and the dashboard's Host › License page. `--json` prints `{"name", "text"}`.

In short: use is free for 501(c)(3) nonprofits, for educators and students at state-funded educational institutions, for security research on the software, for start-ups under the revenue and funding limits the license states, and for individuals whose work with it grosses under one million US dollars a year; any other commercial use needs a paid license from the licensor (<alex@robsonandmilligan.com>); and nobody, paid or free, may offer system-flow or a fork of it as a hosted service or license it to others. The license text is what binds; this paragraph only points at it.

## Create a project

```bash
flai new my-project
```

In a terminal this asks for the project name, key, description, and owner, with defaults pre-filled. In scripts use `--defaults` and `--var`:

```bash
flai new my-project --defaults --var "description=Billing platform" --var owner=core
```

| Flag | Effect |
|------|--------|
| `--template <url or dir>` | Use this template instead of the configured one. A local directory works. |
| `--ref <branch, tag, or commit>` | Template version to use, as given. A release's version finds its tag: `--ref 1.0.60` uses `v1.0.60`. |
| `--var name=value` | Set a variable. Repeatable. A required variable given empty is refused before anything is written. |
| `--layout key=name` | Rename a documentation folder, for example `--layout design=architecture`. |
| `--defaults` | Never prompt. Use defaults for anything not given with `--var`. |
| `--force` | Overwrite files that already exist. Otherwise they are kept and reported. |
| `--no-git` | Do not run `git init`. |

The result has a `system-flow.yaml` recording the template and version, a `CLAUDE.md` for agents, and the `design`, `docs`, and `wip` folders ready to use.

### Which template version

Without `--ref`, a new project is made at the template's newest release: its newest `vX.Y.Z` tag. flai says so, `at v1.0.60, the template's newest release`, and `--json` has `newest_release: true`. This holds while `template.ref` in your config follows releases: while it is empty, the template's default branch (`main`, the default), or a release tag. The template version is recorded as `template.ref` and `template.version` in `system-flow.yaml` and in `system-flow.lock.yaml`, and [`flai upgrade`](#upgrade-to-a-newer-template) starts from it.

The newest release is not always what you get:

- `--ref` is used as given, whether a branch, a tag, or a commit.
- A `template.ref` naming another branch, or a commit, is used as given, for unreleased template work. Set it with `flai template use <repo> --ref <branch>`.
- A template with no version tags is used at `template.ref`.
- A local template directory is used as it is.
- When flai cannot list the template's tags, as offline, it warns and uses `template.ref` as given.

The design is in [Which version is applied](../../design/system/template.md#which-version-is-applied).

## Convert an existing repository

```bash
cd existing-repo
flai import --dry-run     # the proposal, nothing changes
flai import               # interactive: folder names, moves, where each markdown file goes
flai import --yes         # accept every default, leave loose markdown in place
flai import --yes --commit  # then run its tests, and commit the import if they pass
flai import --yes --formula # or commit it untested, and start a story that checks it and runs its tests
flai import test            # run the tests --commit runs, here
```

`import` chooses the template version as [`flai new`](#which-template-version) does: the newest release unless `--ref` or your config's `template.ref` names a branch or commit. The proposal says `template version: v1.0.60, the newest release` when it is, and `--json` has `template`, with `repo`, `ref`, `version`, and `newest_release`. The version is recorded as `template.ref` and `template.version` in `system-flow.yaml`, and `import` writes `system-flow.lock.yaml` beside it as `flai new` does (I-0302), so `flai check --strict` finds no `layout.lock`. A file the import kept, because your repository already had it, counts in the lock as yours wherever it differs from the template: the next `flai upgrade` reports it as a conflict and does not replace it.

`import` scans the tree and proposes: the three documentation folders (reusing `docs/`, `design/`, or `wip/` if they exist, or names you choose with `--layout`), whole-folder moves for `adr/`, `adrs/`, `architecture/`, `doc/`, and `documentation/`, a list of loose markdown files to place, and the code sub-projects it found by their build files (`go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`). Applying it creates the structure, renders every template file that does not already exist, performs the moves with `git mv` when the file is tracked, writes `system-flow.yaml` with the sub-projects, and runs `flai check`. Existing files are never overwritten; a conflicting move is reported and the source left in place. A repository that already has `system-flow.yaml` is refused unless `--force`.

`--commit` makes the import end in a commit. The repository must be a git repository with no uncommitted changes, so that the commit holds the import and nothing of yours. After importing, it runs the repository's tests: the project's own checks on this host (`flai serve checks set` in it), if any, else what the repository has (its manifest's `checks:`, else its own Makefile's `test` target, `go test ./...`, the package manager's test script, `cargo test`, or pytest). When they pass, or none are found, it commits exactly what the import wrote and moved, `system-flow.yaml` and `system-flow.lock.yaml` among them. When one fails it commits nothing, shows what failed, and exits with code 5; the imported files stay in the working tree for you to fix and commit.

`--formula` (S-0424) commits the import first and has a story run the tests. It needs a git repository with no uncommitted changes, as `--commit` does, and cannot be given with it. It commits exactly what the import wrote and moved, the lock among them, with your `--trailer` lines, and runs no test. It then starts the template's `import` formula in the new project, as `flai formula run import --input path=<root> --ready --autocommit` would: a story in ready whose tasks run `flai check --strict`, then `flai import test`, in its worktree ([A story from a formula](#a-story-from-a-formula)). A failing step blocks its task and asks you on a thread. A template version without `design/workflows/formulas/import.md` is refused before anything changes. When the story cannot be made, the import stays committed, flai says why and the command that makes it, and exits with code 1. `--json` adds `formula`, the story as `flai formula run --json` gives it. The dashboard runs `--formula` when you import a repository from the board (see the dashboard guide).

`flai import test [path]` runs the tests `--commit` runs, in the project at `path` or the one you are in: its own checks on this host, else what the repository has. One run of them together is bounded by the project's checks timeout. The template's Makefile, or one the import's commit added, does not count as the repository's own. It prints each outcome and exits with code 5 when one fails; none found passes. A folder named `test` is reached as `flai import ./test`.

An imported project shows in the dashboard's project switcher without another step when `flai host` runs: once `system-flow.yaml` is written, with or without `--commit` or `--formula`, `import` registers the project with `flai serve`, as `flai dashboard` would, and says the address the dashboard shows it at. When no host runs it registers nothing and says so: `flai dashboard` in the project serves it, starting the dashboard and the host if they are not running. `--json` has the same as `serve`: `served`, `dashboard`, and, when it is not served, `reason` and `next`.

The template's `repo_url` is offered as the repository's `origin` remote made a web address (`git@github.com:owner/repo.git` becomes `https://github.com/owner/repo`). `import` and `new` refuse a `repo_url` that is not an http or https address with a host and a path, at the prompt or given with `--var`, before anything is changed, and say why: `https://github.com:owner/repo` is refused.

## Manage the template source

```bash
flai template show                       # where the template comes from and what it asks for
flai template update                     # clone the git template into the cache again
flai template use git@github.com:me/system-flow-template.git --ref my-branch
flai template use ./template             # a local directory, no fetching
```

Git templates are cloned into `~/.flai/cache/templates`, one clone per repository and ref. A clone of a branch is fetched again each time flai uses it, so it is current; offline, flai warns and uses the clone it has. A clone of a tag or a commit is reused. `flai template update` is needed only to replace a broken clone. Private repositories work with whatever git credentials you already have.

## Work items

All of these run inside a conforming repository (anywhere below `system-flow.yaml`).

```bash
flai epic new "Billing v2" --nature feature
flai story new "Invoice PDF export" --epic E-0001
flai task new "Render invoice template" --story S-0001 --tag pdf
flai show S-0001
```

Items are created from the template's item bodies with the next free ID and linked into their parent's Stories or Tasks list. The file is `<ID>-<slug>.md`, the slug made from the title, and again from a new one by `flai edit`, and cut at 80 bytes on a word, so the name and a tool's temporary file beside it stay under the 255-byte file name limit ([I-0231](../../design/issues/I-0231-claude-code-s-edit-tool-cannot-write-a-work-item-whose-file-name-is-near-the-255-byte-limit-since-its-temporary-file-name-adds-about-25-bytes.md)). Issues, threads, conversations, ADRs, and digest entries cut theirs the same way. A file named before keeps its name. Natures: `feature`, `improvement`, `remediation`, `research`, `experiment`. `--epic` is optional for a story: not every story fits an active epic, and an epic made only to hold one is not wanted (S-0092); `--story` is still required for a task.

To create an item with its body already written, give the body on standard input. This is what the dashboard's "new" form does, and it is one step that happens or does not:

```bash
flai story new --print-body > story.md          # the sections your project's template gives a story
$EDITOR story.md                                # write the goal, criteria as - [ ] lines, notes
flai story new "Invoice PDF export" --epic E-0001 --body-stdin --autocommit < story.md
```

The heading (`# S-0007 Invoice PDF export`) and the front matter are flai's; the body is everything below the heading. The rules of `flai check` a work item write can affect run before and after, with the new item in place, scoped to the new item's story as `flai check --story` scopes it ([ADR-0213](../../design/adrs/0213-a-checked-creation-of-a-work-item-refuses-only-a-new-finding-inside-the-new.md), [ADR-0264](../../design/adrs/0264-a-checked-write-of-a-work-item-runs-only-the-rules-the-write-can-affect-before.md)). These are the item rules on the new item and its parent, the `after`, overlap, and touches rules, the board, the story's narrative, and the markdown lint and conflict markers of the files written. Rules a write cannot affect, such as the documentation, the digest, or the component examples, do not run; `flai check` still runs them all. If the rules a write runs report anything new inside that story, nothing is created, the parent is left as it was, the findings are printed, and the exit code is 4. A new finding outside the story does not refuse the item: `--json` lists it in `warnings`. So the first item made in a project with no `.gitignore` is created, though making it creates `.flai-cache`; `layout.gitignore` is not a rule a write runs, so only `flai check` reports it. A new epic has no story, so it refuses only a new finding on its own file or its parent's. A `wip.overlap` is advisory too: a task whose touches reach the claim of another story in progress is created, and the overlap is told as below (S-0451). `--autocommit` commits the new item and its parent on their own (`chore: [S-0007] create story: ...`) unless the project sets `dashboard.autocommit: false`; `--trailer` adds trailer lines. Nothing is pushed.

### A story from a formula

A formula is a repeatable process written down as one file, `design/workflows/formulas/<name>.md` (S-0421, [ADR-0238](../../design/adrs/0238-a-formula-is-a-markdown-file-under-design-workflows-formulas-whose-front-matter.md)). Its steps each run a flai command, a script under `scripts/`, or a role with a prompt. `flai formula run` makes from it one ordinary story in the backlog, with one task per step:

```bash
flai formula list                                           # each formula: its nature, step count, file, and title
flai formula show release-check                             # its inputs, its steps and what each runs, and the steps' layers
flai formula run release-check --input version=1.4.0        # a backlog story and its tasks; prints the story's ID
flai formula run release-check --input version=1.4.0 --epic E-0007 --autocommit --json
flai formula run release-check --input version=1.4.0 --ready --autocommit   # the story in ready, so flai serve starts its agent
```

| Part of the story | From the formula |
|-------------------|------------------|
| Title | Its `title`, each `{{name}}` filled with the input |
| Nature | Its `nature`, `improvement` by default |
| `formula` in the front matter | Its `name`; only `flai formula run` writes it |
| Goal | Its `description` |
| Acceptance criteria | One per step |
| Notes | The formula's file and the inputs the run took |
| Touches | The story's own file, so that no story in progress holds it as a story that declares no touches (S-0620) |
| Tasks | One per step: the step's title, `## Work` naming what it runs, and for a step `in: main` the main checkout's path to run it from, `## Done when` its exit (the command or script exits 0, or the role's run ends with its work done), and the step's `after` as the task's. Where the manifest names `flai.command`, a flai step's task names that command in place of `flai`, such as `scripts/flai.sh release --evaluate`, so the flai the tree builds runs it rather than an older installed one (S-0681) |

`--input name=value` gives one input; give it once per input. An input you leave out takes its default. A flai or script step's run line, which its task tells the story's agent to run, takes the value as one shell word: as written when it is only letters, digits, and `_ . / : @ % + , -`, and otherwise in single quotes, so the command gets it as one argument whatever it holds ([ADR-0362](../../design/adrs/0362-a-formula-input-s-value-fills-a-flai-or-script-step-s-run-line-as-one-shell.md)). A title and a role step's prompt take the value as written. `run` refuses, before it writes anything, a formula `flai check` reports a problem in, an input the formula does not declare, an input given twice or not as `name=value`, a required input you did not give, and a value with a newline, a tab, or another control character for an input a flai or script step's run line uses. Each item is checked as `flai story new --body-stdin` checks one; if one is refused, the story and the tasks made before it are removed (exit 4). `--ready` then moves the story to ready as `flai move` does, so that `flai serve` starts its agent; a move the workflow rules refuse removes what the run made too. `--autocommit` commits them, and the move, in one commit; nothing is pushed.

The story is ordered, pulled, worked, and accepted as any story. A story's agent, you, and a role whose file names the formula may run `flai formula run`, but never the orchestrator, which publishes with `release_publish` ([ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md)); every agent may run `list` and `show`. You may also run one from the dashboard's Formulas page, with a field per input, an optional epic, and **Make it ready** for `--ready` ([Formulas](flaiover.md#formulas)). `flai check` reports `formulas.file` on a formula that could not run, and on a flai or script run line that writes an input's use inside quotes: write `{{name}}` bare, since flai quotes the value itself. [Writing a formula](../operators/index.md#writing-and-running-a-formula-s-0421) says how to write one.

**How its agent works it** (S-0422, [ADR-0239](../../design/adrs/0239-a-formula-s-instance-is-worked-by-its-story-s-agent-step-by-step-a-role-step.md)). The story's agent is told the story is the formula's instance. It works the tasks as the steps, layer by layer, each as its `## Work` names it, and runs each step itself: a flai command or a script from the root of the story's worktree, or of the project's main checkout for a step with `in: main` (S-0423), a role step with `role_run` (or `flai role run`) on the story, with the step's prompt and inputs. It adds, rewrites, and cancels no task. When a step exits 0, or its role run ends `worked`, it writes the exit in the task's Notes and closes the task. When every task is done, it moves the story to review.

- **A role step.** An agent `flai serve` started may not start a role, save this one: the agent of a formula's instance, on its instance, for a role a role step of its formula names. The role's host action must be on. The run's trigger is `formula <name> <S-nnnn>`, and its end wakes the agent. Under the `item` rule, its cost is charged to the instance and the items above it (S-0425, [ADR-0249](../../design/adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md)).
- **A role step naming the analyzer** (S-0424). It starts the built-in analyzer through the analyzer's own start, with its checks and the `analyze` host action, with the instance's `focus` input, empty for all three, and the instance as the run's item, so its end wakes the agent as a defined role's does. You still start the analyzer yourself with `flai analyze`, not `flai role run analyzer`. A role step cannot start the planner, the orchestrator, or the curator: `flai check` reports one that names them.
- **A step that stops the run** (S-0621, [ADR-0271](../../design/adrs/0271-a-formula-step-may-name-the-exits-that-stop-its-instance-cleanly-flai-formula.md)). A `flai` or `script` step may name `stop`, the exits other than 0 that end the run cleanly, such as `stop: [2]`; its task's Done when names them. When the step exits with one, the agent runs nothing after it and runs `flai formula stop <S-nnnn> --step <id> --exit <n>`, with the step's output on standard input or `--output <file>`. That closes the step's task with the exit and the output's last 40 lines in its Notes, cancels every step task after it with the reason `step <id> stopped the run with exit <n>`, and ticks their criteria, each marked `(skipped: ...)`. Last, it resolves each thread still open or answered on a step task it cancelled, with `Resolved: T-nnnn was cancelled`, and names them in a `resolved` line and in `--json`'s `resolved_threads` ([ADR-0377](../../design/adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md)). The agent then closes the story out and moves it to review, asking nothing. `flai formula stop` refuses, writing nothing, a story that is no instance or not in progress, an exit the step's `stop` does not list, a step task not in progress or waiting on another, and a later step task already done. Only the instance's agent and you may run it.
- **A step that fails.** Its command or script exits other than 0 and with no exit its `stop` lists, or its role run ends `failed` or `asked`. The agent runs nothing after it: it blocks the task, writes the exit and the last 40 lines of the output in the task's Notes, opens a thread on the story naming the step, and ends. Answer the thread; `flai serve` starts the agent again, and it unblocks the task, runs that step again as you said, and goes on.
- **Its acceptance.** An instance is accepted even when its branch changes nothing, or when its branch is gone and the verified commit is on the main branch. The orchestrator's evidence names each step's task in place of files, and a step a stop skipped as `- <n>: T-nnnn skipped` ([When the orchestrator accepts](#when-the-orchestrator-accepts)).

**On a schedule.** A formula's file may name a `schedule`: a five-field cron expression in UTC, such as `0 6 * * 1`, or `daily` for 00:00 UTC. While the `formula` host action is on for the project, `flai serve` runs `flai formula run <name> --ready --autocommit` in the main checkout each time it comes round, with no inputs, so the instance is committed in ready and its agent starts. `flai check` refuses a schedule that does not parse, and one on a formula with an input that has no default. [The formula host action](../operators/index.md#the-formula-host-action-a-formula-on-its-schedule-s-0422) says how to turn it on.

**From a role.** A role file whose `commands` list `flai formula run <name>` lets the role run that formula alone, with no flag but `--ready`, `--input`, `--autocommit`, and `--json`. flai refuses the orchestrator every formula, naming `release_publish` ([When the orchestrator publishes](#when-the-orchestrator-publishes)).

**No publish formula.** The template shipped a `publish` formula from S-0423 until S-0837 retired it: the orchestrator now publishes with one `release_publish` call, which makes no story ([When the orchestrator publishes](#when-the-orchestrator-publishes), [ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md)). `flai upgrade` removes your copy of `design/workflows/formulas/publish.md` if you have not changed it ([What an upgrade changes](#what-an-upgrade-changes)).

**The import and analysis-cadence formulas** (S-0424). The template ships these two:

| Formula | Input | Steps | Started by |
|---------|-------|-------|------------|
| `import` ([import.md](../../design/workflows/formulas/import.md)) | `path`, the imported repository's root | `flai check --strict`, then `flai import test`, from the story's worktree | `flai import --formula`, and so the board's Import, in the project it has just imported and committed ([Convert an existing repository](#convert-an-existing-repository)) |
| `analysis-cadence` ([analysis-cadence.md](../../design/workflows/formulas/analysis-cadence.md)) | `focus`, empty for all three | the analyzer with the focus, then `flai issue list --report latest --json` in the main checkout | `analysis.formula` on the analysis schedule ([Running the analyzer](#running-the-analyzer)), or `flai formula run analysis-cadence --input focus=risk --ready` |

### Who works a story: its agent

```bash
flai agent                                                   # the project's default, if any
flai agent set --harness claude-code --model claude-opus-5-5 --config effort=high
flai agent set --model claude-sonnet-5 --unset effort        # change only what you give
flai story new "Invoice PDF export" --model claude-haiku-4-5 --agent-config max_budget_usd=20
flai edit S-0007 --model claude-opus-5-5 --agent-config max_budget_usd=   # key= removes a key
flai edit S-0007 --clear-agent                               # the story has none
flai agent set --role-model explore=haiku --role-model verify=sonnet   # what its sub-agents run
flai edit S-0007 --role-model verify=claude-opus-5-5 --role-config verify.effort= --unset-role explore
flai agent clear
```

A story's agent says what will work it: the harness that runs the agent (such as `claude-code` or `opencode`), the model, and options for that harness as `key=value` ([ADR-0037](../../design/adrs/0037-a-story-carries-its-agent-copied-from-the-project-s-default-when-it-is-made.md)). The harness is one of the project's harnesses by its name, such as `Claude Code (Default)` ([Named harnesses](#named-harnesses-the-projects-list), [ADR-0372](../../design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md)), or `none`, for an agent that runs elsewhere (below). `flai agent set`, `flai story new`, `flai edit`, `flai manifest set`, and the dashboard refuse a name that is not one when they save it, for a story, the project's default, a role, or a strategic agent: one with a control character, a space at either end, or a leading `-`. `flai check` reports one already written in `system-flow.yaml` or a story. The project's default lives in `system-flow.yaml` under `agent`. Every story created while it is set gets a copy in its front matter, with whatever `--harness`, `--model`, or `--agent-config` you give on `flai story new` laid over it. The copy belongs to the story. A story whose agent names no harness, such as one made before the default was set, needs no edit: `flai serve` starts it with the default as it is then, with whatever the story's agent does say laid over it, and writes nothing to the story ([ADR-0251](../../design/adrs/0251-a-story-whose-agent-names-no-harness-is-started-with-the-project-s-default.md)). When the project's default names no harness either, the host's command for the project starts it, if one is set, and otherwise flai's built-in default, `claude-code` with no model, so Claude Code runs its own default model ([ADR-0261](../../design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)). The template ships `agent: { harness: Claude Code (Default) }`, so a new project has a default from the start. Changing the default later does not reach a story whose agent names a harness; to move such a story to another model, edit it. `flai show` and `flai edit --show` print a story's agent. Epics and tasks have none.

**An option the harness refuses.** Each harness takes some options. `claude-code` takes `effort`, `max_budget_usd`, and `fallback_model` for the agent, and only a model for a sub-agent role; `opencode` takes `effort`; your own command takes any. `flai agent set`, `flai manifest set`, `flai edit`, `flai story new`, `item_new`, `item_edit`, and the dashboard refuse any other option when you save it, and write nothing ([ADR-0417](../../design/adrs/0417-flai-refuses-an-agent-s-option-where-it-is-set-in-its-harness-s-own-words-and.md)):

```text
$ flai agent set --role-config explore.effort=medium
rule: agent role explore config effort: claude-code takes no config for role explore; it takes a model (leave it out, or remove it with --role-config explore.effort=)
```

An agent that already holds such an option cannot start. Until you remove the option, every other change of that agent is refused too, except turning it off. The project's default agent is judged even while it, or the sub-agent role, is turned off: that stops the stories' agents or their sub-agent alone, and the planner and the other strategic agents still start with the option.

- **Find them.** `flai check` warns `agent.refused` of each one in `system-flow.yaml` and in each open story, with how to remove it. `flai serve` also keeps [one thread](../operators/index.md#the-thread-on-agents-that-cannot-be-started-s-1091) open to you while there is one.
- **The default agent.** `flai agent set --unset <key>` removes an option of its own, and `flai agent set --role-config <role>.<key>=` one of a role.
- **A story.** A story keeps the agent it was made with, so putting the default right does not reach it. `flai edit S-0007 --role-config explore.effort=` removes a role's option, `--unset-role <role>` a role its harness cannot run, and `--agent-config <key>=` an option of its own. The story's [editor](flaiover.md#editing-a-story-or-an-epic) removes any of them.
- **A story made with a refused default.** It is made all the same, by `flai story new`, `flai issue story`, `flai formula run`, `item_new`, or `issue_story`, with a warning, so that a scheduled story is not lost. Remove the option from the default and from the story.

flai judges an option by the harness on this host. Where it does not know the harness's name, or cannot read the host's configuration, the save is taken, and the start says what is wrong.

The harness `none` says that the story's agent runs elsewhere, by hand or in a container you start yourself, and `flai serve` starts nothing for it ([ADR-0242](../../design/adrs/0242-a-story-s-agent-whose-harness-is-none-runs-elsewhere-and-flai-serve-starts.md)). Set it with `flai edit S-0007 --harness none`, or with `flai agent set --harness none` for every new story. `flai serve` names such a story in `waiting` and starts no agent for it when it enters ready, when its agent ends with it in progress, on an answer, or when it is sent back; `flai serve agent start`, `restart`, and `commit` refuse it. Start its agent yourself, where it runs, with `flai story start S-0007`, which works as it does for any story.

The harness `opencode` runs the story's agent on OpenCode, `opencode run` headless, with flai's MCP server (S-0406, [ADR-0260](../../design/adrs/0260-the-opencode-adapter-gives-a-story-s-opencode-its-configuration-through-the.md)). Name its model as `provider/model`, such as `flai edit S-0007 --harness opencode --model anthropic/claude-opus-5-5`; its one option is `effort`. It resumes a session, and `flai guard` holds its calls through the template's plugin `.opencode/plugins/flai-guard.js`, so its sub-agents are held as on Claude Code and a story on it may name roles (S-0407, [On OpenCode](#on-opencode)). It does nothing else Claude Code does for flai: no ask before a protected write, no role models, no strategic agents, no measured cost, and no container. So `flai serve` refuses any start on it while `auto-approve` is off, unless the operator lifts it for the harness, and a story whose agent has roles in a project without the plugin ([ADR-0131](../../design/adrs/0131-a-harness-without-a-guard-hook-runs-a-story-s-agent-but-none-of-its-roles.md)). The operator installs OpenCode and logs it in to its provider, or gives its harness a provider ([Where its model's calls go](#where-its-models-calls-go-a-provider)). What it has and lacks, and how to set it up, are in the [operator guide](../operators/index.md#harnesses).

A project with no default and no story with an agent has no `agent` keys at all, and an older flai reads it as before. Once a story has one, use a flai that knows about agents (`flai self-upgrade`).

#### Named harnesses: the project's list

```bash
flai serve agent harness                                                  # the settings and the project's harnesses
flai serve agent harness "Claude Code (fast)" --add --type claude-code --program /opt/claude/bin/claude
flai serve agent harness "Claude Code (Default)" --clone "Claude Code (careful)"
flai serve agent harness "Claude Code (careful)" -- --permission-mode default
flai serve agent harness "Claude Code (careful)" --disable
flai serve agent harness "Claude Code (careful)" --enable
flai serve agent harness "Claude Code (careful)" --remove
flai serve agent harness Sandbox --add --type container --network flai-agents
flai serve agent harness "Claude Code (Default)" --all-projects --program /usr/local/bin/claude
```

A harness is a named entry a project keeps on this host ([ADR-0367](../../design/adrs/0367-a-harness-is-a-named-entry-a-project-keeps-on-the-host-with-a-type-an-enabled.md)). It has a name you give, a type, whether it is on, and the settings its type takes. The type is the adapter it runs: `claude-code`, `command`, `container`, or `opencode`. A name is 1 to 64 characters, with no control character, no leading or trailing space, and no leading `-`. Spaces and capitals are taken, so quote such a name in the shell. Your flai configuration keeps the entries by name: the project's under `agent.projects.<root>.harnesses`, every project's under `agent.harnesses`. An entry with no `type` runs the adapter its name names. So a configuration an older flai wrote, keyed by type, reads as harnesses of those names and types, and nothing is migrated. Every key is in the [settings index](../operators/settings.md#flai-configuration).

Every project lists `Claude Code (Default)` first, of type `claude-code`, on, without any command run. Its settings are every project's `claude-code` entry until the project sets its own; then the project's replaces it whole. `flai serve agent harness "Claude Code (Default)" --all-projects` writes every project's `claude-code` entry, as `flai serve agent harness claude-code --all-projects` does. After the default come every project's other entries and the project's own, by name, the project's replacing every project's entry of the same name. `flai serve agent harness` with no name prints the list, each with its type, whether it is on, and where its settings come from: this project, every project, or the adapter's defaults. `flai serve agent --json` gives it as `named_harnesses`.

Every agent names its harness by its name in `system-flow.yaml` or a story ([ADR-0372](../../design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md)): the project's default agent and its `explore` and `verify` roles, the planner, the orchestrator, the analyzer, the curator, the delegate, and each role a role file defines. `flai serve` resolves the name at each start:

- A harness the project lists starts the agent on its type, with its settings and its provider.
- A name the project does not list that is an adapter type starts as it did before named harnesses, so a manifest written earlier needs no edit. `claude-code` starts on the project's entry named `claude-code` where it sets one, else on the project's `Claude Code (Default)`, else on every project's `claude-code` entry; `command`, `container`, and `opencode` start on their adapters.
- Any other name is refused, naming the Harnesses page and `flai serve agent harness "<name>" --add --type <type>`. `flai check` warns `agent.harness` of such a name before any start, a finding `--strict` passes over.
- A harness you turned off with `--disable` refuses the start, naming the harness and `--enable`.

An agent that names no harness counts where it lands: on the default agent's harness, else on the host's command, else on `Claude Code (Default)` ([ADR-0261](../../design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)).

`enabled: false` on an agent block turns that agent off, for this project alone. Under `agent`, `flai serve` starts no story's agent: a ready story stays ready, `flai serve agent start`, `restart`, and `commit` refuse it, and the automatic restarts pass it over. Under `agent.roles.explore` or `agent.roles.verify`, each story's session runs without that sub-agent. Under `planning.agent`, `orchestration.agent`, `analysis.agent`, `digest.agent`, or `roles.<name>.agent`, no run of that agent starts. Each says so in its reason, such as `the planner's agent is turned off: planning.agent.enabled is false in system-flow.yaml`, and opens no thread. Set it with `flai manifest set planning.agent.enabled=false`, or the same for any of those keys, and remove it with `--unset`. A story's own agent is refused `enabled`, and a story never gets a copy of it.

These flags change the project's list:

| Flag | What it does | Refused when |
|------|--------------|--------------|
| `--add --type <type>` | Adds a harness of that name and type to the project. The setting flags and arguments after `--` may come with it | `--type` is missing or names no adapter, or the project lists the name already |
| `--clone <new name>` | Copies the harness under the new name: every setting, its type, and whether it is on | The project lists no harness of the name, or lists the new name already |
| `--enable`, `--disable` | Turns the harness on or off and keeps its settings. The project's entry is written, starting from the one it reads | The project lists no harness of the name |
| `--remove` | Deletes the project's entry of the harness | An agent of the project uses it, listing each by its key, such as `agent` or `planning.agent`, to point at another harness first; the harness is `Claude Code (Default)`, which `--disable` turns off and `--reset` takes back to every project's `claude-code` entry; the project only reads it from every project's settings; or it lists none of the name |

Each is the project's own, for the project in the working directory or `--project <root>`, so `--all-projects` is refused with them. They take one at a time and never go with `--reset`. Only `--add` takes setting flags. `--type` goes only with `--add`, since a harness's type does not change once added.

The setting flags change a harness the project lists, or one named by its type, and are checked by its type. Only a harness of type `container` takes `--image`, `--network`, and `--login`, and one of type `command` takes no `--program` or arguments, which `flai serve agent set` sets. A name the project does not list and no adapter has is refused, naming `--add`. `--reset` on a harness added under a name of its own keeps its type and whether it is on.

With the `settings` host action on, the host API gives the dashboard the same list and changes: `settings.get` lists each harness with its name, type, whether it is on, its settings, and `used_by`, the keys of the project's agents that resolve to it, beside `agents_count`, the count of the project's agents, so the dashboard shows `3/5`, and `settings.harness` takes `add` with `type`, `clone`, `enabled`, and `remove`, and the provider's `api`, `base_url`, `key_env`, `spend_key_env`, and `models` ([the design](../../design/system/flai-cli.md#named-harnesses-adr-0367)).

#### Where its model's calls go: a provider

```bash
flai serve agent harness "Claude Code (Default)" --api anthropic-messages --base-url http://127.0.0.1:4000 --key-env LITELLM_API_KEY
flai serve agent harness LiteLLM --add --type claude-code --api anthropic-messages --base-url https://litellm.example.com --key-env LITELLM_API_KEY
flai serve agent harness LiteLLM --model opus=anthropic/claude-opus-5-5 --model sonnet=anthropic/claude-sonnet-5
flai serve agent harness LiteLLM --spend-key-env LITELLM_MASTER_KEY
flai serve agent harness LiteLLM                             # the harness, its provider, and whether its key's variable is set
flai serve agent harness LiteLLM --model ""                  # clear the model aliases
flai edit S-0007 --provider ""                               # remove a provider an older story still names
```

A harness carries its provider: the gateway its agents' model calls go to, such as a LiteLLM proxy or OpenRouter ([ADR-0369](../../design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)). A harness of any type may carry one, the project's or every project's, and choosing the harness for an agent is the whole choice of where its calls go. A harness with no provider uses its adapter's own default, as before. To send the claude-code agents of a project to a gateway, set it on the project's `Claude Code (Default)`, or add or clone a harness of type `claude-code` with the gateway's values and name it in the agents. To use two gateways, keep two harnesses. You set the provider with `flai serve agent harness <name>`:

| Flag | Field | What it is |
|------|-------|------------|
| `--api` | `api` | What the gateway speaks: `anthropic-messages`, `openai-chat`, or `openai-responses` |
| `--base-url` | `base_url` | Where it answers: an absolute `http` or `https` URL with no user or password in it |
| `--key-env` | `key_env` | The name of the environment variable on this host that holds the gateway's key, such as `LITELLM_API_KEY`. It is never the key: no flag takes a key, and flai never writes one to the configuration. A value that is not a variable's name is refused, and the error does not repeat it |
| `--spend-key-env` | `spend_key_env` | Optional: the name of the variable that holds a key that can read the gateway's spend log where the agent's own key cannot, such as LiteLLM's master key, `LITELLM_MASTER_KEY`. The agents never get it |
| `--model alias=name` | `models` | Optional, repeated: a model alias of the harness, such as `opus`, and the model's name on the gateway. Given at all, it replaces the harness's aliases; `--model ""` clears them |

`--api`, `--base-url`, and `--key-env` are set together or not at all. The flags you give change those fields and leave the rest; `""` clears one, and `--reset` clears them with the harness's other settings. With a name and no flag, the harness is printed with a `provider:` line: what the gateway speaks, where, the variable that holds its key and whether it is set in this environment, never its value, then the spend key's variable and each model alias. `--json` gives the same fields, with `key_set` and `spend_key_set`. The fields are kept on the harness's entry, under `agent.projects.<root>.harnesses.<name>` for the project and under `agent.harnesses.<name>` with `--all-projects`. Every key is in the [settings index](../operators/settings.md#flai-configuration).

A provider is no longer named anywhere else. The host's `agent.providers` map, `flai serve agent provider`, the `providers` block of `system-flow.yaml`, and an agent's `provider`, in the manifest's agents or a story's front matter, are retired. A file that still has them loads, and nothing reads them. `flai check` warns of each, `host.providers`, `manifest.providers`, `manifest.provider`, or `item.agent-provider`, naming the `flai serve agent harness <name> --api <api> --base-url <url> --key-env <variable>` command that sets the same gateway on a harness, with the entry's own values where it has them. `--strict` passes over these warnings: only moving the values to a harness and removing the old key clears them. `--provider` on `flai agent set`, `flai story new`, and `flai edit` takes only `""`, which removes the key, and refuses any other value with the same advice.

`flai serve` starts every agent on its harness's provider: a story's agent, the planner, the orchestrator, the analyzer, the curator, the delegate, and each role a role file defines. At each start it reads the provider of the harness the agent starts on and sets the agent's environment from it:

| Harness | What the agent's process gets |
|---------|-------------------------------|
| `claude-code` | `ANTHROPIC_BASE_URL`, the provider's `base_url`. `ANTHROPIC_AUTH_TOKEN`, the key, copied from the variable `key_env` names. `ANTHROPIC_API_KEY` set empty, so a key in `flai serve`'s own environment is not sent to the gateway. `ANTHROPIC_DEFAULT_OPUS_MODEL`, `ANTHROPIC_DEFAULT_SONNET_MODEL`, and `ANTHROPIC_DEFAULT_HAIKU_MODEL`, each only when the harness's `models` name `opus`, `sonnet`, or `haiku`. The `api` must be `anthropic-messages` |
| `opencode` | The gateway as a provider of OpenCode's own configuration, named `flai-` and the harness's name, in `OPENCODE_CONFIG_CONTENT`: its package by `api`, its base URL, its key read from the variable `key_env` names, which `flai serve` copies into the process, and the harness's models. The agent's model is a model of that provider, so the agent must name one |
| `container` | The variable `key_env` names, passed into the container by name, and the provider passed on to the inner harness, which sets its own variables as above |
| your command | `FLAI_PROVIDER`, the harness's name, which also replaces `{provider}` in the program and arguments. `FLAI_PROVIDER_API`, `FLAI_PROVIDER_BASE_URL`, and `FLAI_PROVIDER_KEY_ENV`, the name of the variable that holds the key, never the key. The command inherits `flai serve`'s environment and reads the key from that variable itself. Any `api` |

The key reaches the agent's process alone. `flai serve` reads it when it starts the process and puts it in that process's environment. Its record of the run, in `serve/agents.json`, keeps the harness's name and the provider's `api`, `base_url`, and the names of its key variables, so the run is priced from the gateway it started on even when the harness changes later. No log, journal entry, work item, or thread holds the key.

The start is refused when one of these holds. The refusal is recorded as a start that failed, as an unknown harness is, and says the fix:

| Refused when | Fix |
|--------------|-----|
| The agent names a `provider` | Set the gateway on the harness the agent runs on with `flai serve agent harness <name> --api <api> --base-url <url> --key-env <variable>`, then remove the key: `flai edit <id> --provider ""` for a story, or remove `provider` from the agent in `system-flow.yaml` |
| The harness is `claude-code` and the `api` is not `anthropic-messages` | `flai serve agent harness <name> --api anthropic-messages` if the gateway speaks it, or run the agent on another harness |
| The harness is `opencode` and the agent names no model | Name the model in the agent, such as one of the harness's aliases |
| The variable `key_env` names is unset or empty in `flai serve`'s environment | Set it in the environment `flai host` or `flai serve` runs in ([operator guide](../operators/index.md#starting-an-agent-when-a-story-becomes-ready)), or name the variable that holds the key in `key_env` on the harness's page under Harnesses, or with `flai serve agent harness <name> --key-env`. The refusal names the page and carries no action: no button can know which variable holds the key (S-1056). It carries why the key stays in a shell instead, which the dashboard shows with **Why**, a link to [what you still do in a shell](../operators/index.md#what-you-still-do-in-a-shell) (S-1071) |

An agent on a harness with no provider is started as before: the harness uses its own default. `CLAUDE_CODE_SUBAGENT_MODEL` is not set, and the `fallback_model` option is not checked against the provider's models.

#### Testing a harness before an agent starts on it

```bash
flai serve agent harness test "Claude Code (Default)"
flai serve agent harness test LiteLLM --json
flai serve agent harness test Sandbox --project /home/me/src/other
```

A typo in a harness's program, arguments, image, or provider otherwise shows only when an agent fails to start on it. `flai serve agent harness test <name>` checks a harness the project lists, as the project reads it, without starting an agent. It makes no model call, so it costs nothing. Whether a login is still valid is left to the start, which [the budget state](../../design/system/flai-cli.md#the-hosts-budget-state) already handles. It runs these checks, in this order:

| Check | What it checks | Skipped when |
|-------|----------------|--------------|
| `program` | The program is found on `PATH`: the harness's `--program`, else its type's default (`claude`, `opencode`, or `docker`), or the host's command for a harness of type `command` | Never |
| `version` | The program answers `--version` | The program was not found; type `command`, whose program flai cannot ask |
| `args` | Each flag the harness passes, yours or the adapter's default ones, is a flag the program's help lists: `claude --help`, or `opencode run --help` | Types `container` and `command`, whose programs cannot say; the program was not found, or its help lists no flags |
| `guard` | For `claude-code`, a hook in the project's `.claude/settings.json` runs `flai guard`, and the flai it runs is found: on `PATH` for `flai guard`, or as an executable file for a script path such as `scripts/flai.sh`. For `opencode`, the project has `.opencode/plugins/flai-guard.js` and `flai` is on `PATH` | `--guard none`; type `command`, which runs no guard; type `container`, whose guard is the image's own flai |
| `image` | Each image the container harness runs is on this host (`docker image inspect`): flai's default image for each inner harness, or the one `--image` names | Any type but `container`; `docker` was not found |
| `provider_key` | The variable `key_env` names is set. The check never prints its value | The harness carries no provider |
| `base_url` | The provider's `base_url` is an absolute `http` or `https` URL with no user or password in it | The harness carries no provider |

Each check answers passed, failed, or skipped. A failed check says what is wrong and the setting or command that fixes it, such as `flai serve agent harness "Claude Code (fast)" --program <path>`, `flai image ensure`, or setting the key's variable in `flai serve`'s environment. A skipped check says why. A harness whose type flai has no adapter for answers one failed check, `type`. The command prints one line per check, and each fix on the line after its check. With `--json` it prints `harness`, `type`, `passed`, and `checks`, each check with its `name`, `state`, `detail`, and, when it failed, `fix`. It exits 0 when no check failed and 1 when one did, after printing every check. A name the project does not list is refused, naming those it does, with exit 1 and nothing on standard output. Run by hand, the command reads your shell's `PATH` and environment. Run through the dashboard, it reads `flai serve`'s, which is the environment an agent starts with. Since `test` is the subcommand, a harness named `test` cannot be shown or changed with `flai serve agent harness test`.

The host API gives the dashboard the same test: `settings.harness_test` with `{"name": "<harness>"}` answers the same result, a failed check included. It is a read, so it needs no host action ([the design](../../design/system/flai-cli.md#named-harnesses-adr-0367)).

#### In a container: the container harness

```bash
flai image ensure                                       # pull, else build, each harness image that is missing or stale, then the project's layer
flai image build                                        # build them on this host, without the pull, then the layer
flai image build --layer                                # build only the project's layer, over the harness image already here
make agent-images                                       # in system-flow's repository: its build command by hand, all three images
flai serve agent harness container --login ~/.claude    # the folder of your Claude login, mounted read-only
flai serve agent harness container --image claude-code=flai-agent-claude-code:local --network flai-agents
flai agent set --harness container --config inner=claude-code
flai edit S-0007 --harness container
flai image status                                       # the images the project's agents need, and whether each is current
flai serve agent image command -- scripts/agent-image.sh  # your build command, in place of flai's pull and build
flai serve agent image auto off                         # flai serve makes no image for the project; a start refuses a missing or stale one
```

The harness `container` runs a story's agent in a Docker container from flai's agent images (S-0508, [ADR-0203](../../design/adrs/0203-flai-may-run-a-story-s-agent-in-a-container-from-a-baseline-image-it-builds.md), [ADR-0212](../../design/adrs/0212-the-agent-images-are-layered-a-bedrock-layer-and-one-layer-per-inner-harness.md)). The image's entrypoint, pilot, runs the inner harness the agent's `config.inner` names: `claude-code` when it names none, and the only one today. An `inner` of `container`, `command`, or a harness flai has no adapter for is refused before the start. The agent's model and options are the inner harness's, checked as for it on the host. The inner harness also says what the agent can do, and pilot relays its log unchanged, so `flai serve agent stream` and the usage read it as they read Claude Code's on the host. The image, the network, and the login are set on the host; their keys are in the [settings index](../operators/settings.md#flai-configuration).

`flai serve` starts the container as you, `docker run --rm -i --name flai-agent-<story>-<session> --user <uid>:<gid>`, on Docker's default bridge unless you set `--network`, with `host.docker.internal` mapped to the host's gateway. It mounts nine things:

| Host path | In the container | Mode | For |
|-----------|------------------|------|-----|
| `.flai-cache/worktrees/<story>` | the same path, the working directory | read-write | the story's worktree |
| `.git` of the main checkout | the same path | read-only | git in the worktree reads the objects, refs, and `config` from it |
| `.git/worktrees/<story>`, the story's registration | the same path, over the read-only `.git` | read-write | the worktree's own `index`, `HEAD`, logs, and locks, which its `.git` file names |
| `wip/` of the main checkout, as `layout.wip` names it | the same path | read-only | the narrative, the board, the items, the threads, and the messages `flai verify` checks |
| `system-flow.yaml` of the main checkout | the same path | read-only | by it flai knows the main checkout is there |
| `.flai-cache/verify` of the main checkout, made on the host first | the same path | read-write | the report `flai verify` writes, which `flai verify --last` reads on the host |
| `.flai-cache/items-checked.lock` of the main checkout, made on the host first | the same path | read-write | the checked-write lock, so `--record-issues` in the container waits for a checked write of a work item on the host ([ADR-0283](../../design/adrs/0283-a-close-out-s-record-step-confirms-each-finding-outside-the-story-on-a-work.md)) |
| `.flai-cache/agents/<story>` | the same path | read-write | the inner harness's configuration and sessions in `claude/`, the container's flai's configuration and cache in `flai/`, pilot's record of its sessions, and the copy of the story's kluster namespace in `kluster/` ([ADR-0319](../../design/adrs/0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md)) |
| the folder `--login` names | `/run/claude-login` | read-only | your Claude login |

Nothing else is mounted: never the Docker socket, your home, `~/.flai`, the rest of `.flai-cache`, or the main checkout's other files. The variables go by name, `-e NAME`, so no value is in the command line: `FLAI_AGENT`, `FLAI_SESSION`, `FLAI_STORY`, `FLAI_STARTED_BY`, `FLAI_MCP_URL`, `FLAI_MCP_TOKEN`, `FLAI_CONFIG`, `FLAI_CACHE_DIR`, `GIT_CONFIG_COUNT`, `GIT_CONFIG_KEY_0`, and `GIT_CONFIG_VALUE_0`, which tell git the main checkout's folder is safe, since Docker makes it as root as the parent of its mounts, `FLAI_KLUSTER_API_HOST`, `host.docker.internal`, on every network but `host`, the host at which `flai kluster env` and `exec` name the kluster's API server ([A story's agent works in its namespace](#a-storys-agent-works-in-its-namespace)), and the variable the `key_env` of the harness's provider names. pilot's start request goes on the container's standard input. The container is removed when it ends.

The two git mounts are [ADR-0246](../../design/adrs/0246-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-git-read-only.md)'s. Git in the worktree reads its history and reads and refreshes its index, so `git status`, `diff`, `log`, and `show` work. Every commit is the host's: `task_done` commits each task, and the close-out job `flai serve` runs makes the close-out's commit on the host. A `git commit`, `stash`, or new branch inside the container is refused by git on the read-only objects and refs. Every sync is the host's too: in a story's container, where `FLAI_STORY` is set and the container's flai reads its configuration from the story's cache folder, `flai stream sync` and the shell's `flai task done` refuse before any git call, since no rebase or trial merge can be written there. The refusal names the MCP tool `task_done`, which closes a task and syncs on the host, and the MCP tool `verify`, whose close-out syncs on the host.

The main checkout's `wip/`, `system-flow.yaml`, and `.flai-cache/verify` are [ADR-0253](../../design/adrs/0253-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-wip-and-system.md)'s. With them, `flai verify` and the close-out run inside the container against the same narrative, board, and branch as on the host, and write the report `flai verify --last` reads there ([I-0218](../../design/issues/I-0218-scripts-close-out-sh-stops-at-its-first-step-inside-the-agent-container-since-scripts-flai-sh-builds-flai-with-go-which-the-image-lacks.md)). Three things differ from the host. The markdown lint of `wip/` takes the worktree's markdownlint configuration, since the main checkout's root holds only what is mounted. The `queue` tiers run inside, since the container's flai configuration turns on no merge-queue host action. And the close-out's commit step stops inside whenever anything is uncommitted, such as an issue `--record-issues` recorded: commit with `task_done`, and ask for the close-out with the MCP tool `verify`. The tiers need the project's image layer for their tools (S-0510).

Claude Code in the container runs on your login. `flai serve` makes the cache folder yours alone (mode 0700) and links its `claude/.credentials.json` to `/run/claude-login/.credentials.json`; nothing of the login is copied. The agent reaches the project's MCP server over HTTP ([Serving agents over MCP](#serving-agents-over-mcp)): the URL's host is `host.docker.internal` unless the network is `host`. A native Docker engine on Linux routes that name to the network's gateway, which the default `mcp.bind`, `auto`, listens on beside `127.0.0.1` ([operator guide](../operators/index.md#mcp-over-http)).

Before the start, `flai serve` opens the story's worktree when it has none, then reads its git to mount it, and makes the cache folder. It reads Claude Code's version from the image with `docker run --rm --network none --entrypoint claude <image> --version` and records it on the run as `harness_version`. The run's entry in `agents.json` also names the image the container ran, the project's layer image when the manifest names one, as `image`, the container's name as `container`, and its mounts as `mounts`, each with its host path, its path in the container, and `read_only`. The journal's start entry names the image and the container, such as `started docker (container, image flai-agent-sf-claude-code:local, container flai-agent-S-0042-<session>)`. So a run can be shown afterwards to have used the layer image, though `--rm` removed its container when it ended. When `claude-checks.json` holds no record of that version through the agent's provider, flai serve runs its `permission_prompt` check inside the image, beside the start, and the agent starts without waiting for it (S-0618, [Writes to protected paths](#writes-to-protected-paths)). A version whose check there failed is warned of at each start, as `container claude code version failed its check`. A start outside flai serve's run, such as one by hand, makes no check, and the log warns `container claude code version unchecked` when no provider has a passed check of the version. `flai serve agent stop`, or **Stop** on the dashboard, signals the docker client and runs `docker stop flai-agent-<story>-<session>`. A resume after you answer a thread starts a container on the same session and cache folder, and the inner harness resumes its session.

The start is refused, as a start that failed, when one of these holds:

| Refused when | Fix |
|--------------|-----|
| `docker` is not on `flai serve`'s `PATH` | Install Docker, or name its client with `flai serve agent harness container --program <path>` |
| The image you named with `--image` is not on this host | Pull or build it yourself, or name another with `flai serve agent harness container --image <inner>=<image>`; flai never makes or judges your own image |
| An image of flai's, the inner harness's or the project's layer, is not on this host, and no image job can make it: a start outside `flai serve`'s run, such as one by hand | `flai image ensure` in the project, or the dashboard's **Make the image**; `flai image status` says which images are missing |
| An image of flai's is missing or stale under `flai serve`, and you turned the project's image job off with `flai serve agent image auto off` | `flai image ensure` in the project, the dashboard's **Make the image**, or `flai serve agent image auto on` so that the job makes it |
| `system-flow.yaml` cannot be read | Mend it; `flai check` says what is wrong |
| No login is set, for `claude-code` | `flai serve agent harness container --login ~/.claude` |
| The login is not an absolute path, or is or holds your home, `~/.flai`, the project, or the Docker socket | `--login` with the folder of your login alone |
| `config.inner` names `container`, `command`, or no harness flai has | `flai edit <story> --agent-config inner=claude-code` |
| Arguments are set for the harness after `--` | `flai serve agent harness container --`, which clears them; its mounts and variables are fixed |
| The start names neither a story nor a role, or both | Start it for one |
| The agent is a role your project defines whose name is `plan`, `orchestrate`, `analyze`, or `curate`, a built-in role's | Rename the role, or run it on another harness |
| The project is not a git repository, so the story has no worktree | Run its agent on another harness |
| The worktree's `.git` file, its registration `.git/worktrees/<story>`, or the registration's `commondir` is missing; the message names the path | `git worktree repair <worktree>` from the main checkout, or `git worktree prune` and `flai stream open <story>` to make it again |

An image of flai's that is missing or stale does not refuse a start in `flai serve`: it holds the start and makes the image (S-0751, [ADR-0295](../../design/adrs/0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md)), unless you turned the job off for the project ([Your own images](#your-own-images-and-the-automatic-job), below):

| When | What happens |
|------|--------------|
| The inner harness's image is missing or stale | `flai serve` holds the start, and its image job pulls or builds the image on the host, as `flai image ensure` does. The start goes on once the job passes. |
| The project's layer image, which `agent.image.layer` names, is missing or stale | The job builds the layer over the harness image, pulling or building that first when it is missing or stale. The start goes on once the job passes. |
| The job fails | Each start held for it fails once, with the job's error, below. The next start that needs the image asks for a new job; a failed job is never reused. |

The job is `flai serve`'s, on the host, one at a time across every project it serves. A start whose images a running or queued job of the project makes joins that job; any other waits its turn behind it. Each job keeps its record, `<id>.job.json`, and its log, `<id>.log`, in `~/.flai/serve/image-jobs/`. The log holds every docker step's output and, at its end, the images' status as `flai image status` prints it. A step that writes nothing for 10 minutes is stopped and fails the job, and a step that fails on the network is tried twice more, after 30 seconds and then 2 minutes. The journal records the job's start and its end, as action `image`: the end says `passed` or `failed`, how long it took, which way each image took, and the log's path. No consent is asked. An upgrade of flai makes the images stale, and the first start after it renews them the same way.

While it waits, the run's entry in `agents.json` has `image_held: true` and `image_job`, the job's id, and its `why` names the images missing or stale, the job, and its log. A held story counts as started against the in-progress limit. The activity shows the run as waiting. Held starts go on in the order they were held. `flai serve agent stop` drops the hold, and the agent is not started when the job ends. `flai serve agent restart` of a held run is refused, naming the job and its log. A run still held when `flai serve` stops fails at the next look after it starts again: start the agent again.

A failed job fails each held start with its error, the job's id a UTC stamp and a counter, `at <step>` left out when no docker step failed:

```text
the image job <id>, which makes <images> for <project root>, failed at <step>: <cause>; its log is ~/.flai/serve/image-jobs/<id>.log, and Ops › Images shows it: mend what it names, and run the job again with **Make the image**
```

Read the log, mend what it names, then run `flai image ensure` in the project to see the failure again or to make the images by hand. The next start asks for a new job.

The error names the dashboard's **Make the image**, which runs a new image job for the project, and Ops › Images, and gives the operator no command to type ([ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). A job `flai serve` stopped before it ended says so, and names the same button. A start refused for a missing image, with the job turned off or outside `flai serve`'s run, names **Make the image** and Ops › Images too. The error carries the button as an action, but no thread, run record, or refusal passes it on to the dashboard yet ([I-0530](../../design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md)).

Outside `flai serve`'s run there is no job. A missing image refuses, as above. A stale one does not: the log warns `container agent image stale`, with why, and the agent starts.

A start in `flai serve` made while the project's HTTP MCP server is not running yet, as in the seconds after an auto-upgrade restarts `flai serve`, is held too, for a story's agent and a strategic agent alike. The run's entry in `agents.json` has `mcp_held: true`, and its `why` says it waits for the server. `flai serve` looks at the server every second and makes the start once it runs. When the server is still not running after two minutes, the start fails:

```text
harness <name> reaches flai's MCP server over HTTP, and the project's is not running: flai host starts it for every project flai serve serves, and **Start the MCP server** starts it now; start the agent again once it runs
```

On the dashboard the refusal carries **Start the MCP server** and, for a story's agent, the step after it for where the story is: **Start its agent** for a story in ready, **Restart the agent** for one in progress, and nothing more for a commit, which you ask for again with its own button ([ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)).

`flai serve agent stop` drops this hold too, and `flai serve agent restart` of such a run is refused. Outside `flai serve`'s run, and for a turn of your assistant, the start is refused at once with those words.

`flai image status` lists the images the project's agents need and says whether each is on this host and current (S-0735, [ADR-0295](../../design/adrs/0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md)). It takes the harness image of each inner harness that an agent on the `container` harness runs: the project's default agent, the strategic agents, the roles your project defines, and the agents of its stories in ready, in progress, and review. It adds the layer's image, and claude-code's harness image under it, when `agent.image.layer` names one. Each line names the inner harness, the kind (`harness` or `layer`), the image, where its name came from (`default`, `host` for `--image`, or `layer`), and its state:

| State | Means |
|-------|-------|
| `missing` | The image is not on this host |
| `current` | Its labels say it holds the project's flai and, for the layer, was built from its Dockerfile over the harness image now on this host |
| `stale` | A label says otherwise: another flai version, another Dockerfile, or another base; the line says which |
| `own` | You named it with `--image`; flai does not judge it |

The project's flai is the version `flai.command` prints when the manifest names one, else the running flai's. `--json` prints `{"flai": ..., "images": [...], "ok": ...}`. The command exits non-zero when an image is missing or stale. The labels and what is not compared yet are in [flai-cli.md](../../design/system/flai-cli.md#where-the-agent-images-come-from-adr-0295).

`flai image ensure` makes each harness image of flai's default that `flai image status` lists as missing or stale (S-0740), then the project's layer (S-0745, below). It leaves a current image as it is. For a harness image it takes one of three ways, and says which:

| Way | When | How |
|-----|------|-----|
| `pulled` | A released flai | By the index digest the signed digest list of the project's flai release names: the asset `flai-agent-<inner>_<version>.digests` of the release `flai/v<version>`, verified with the release key as `flai dashboard` verifies flaiover's list. Each verified list is kept under `flai serve`'s state folder, in `agent-image-digests/<image>/`, and a pull uses it when the release cannot be reached. |
| `built` | The release has no list, the release or the registry cannot be reached with no list kept, or `docker pull` fails | On this host, from the Dockerfiles flai carries in its binary and the release's Linux `flai` and `pilot` for the engine's architecture, checked against the release's signed `checksums.txt` |
| `tree` | A development flai (version `dev`, empty, or `0.0.0-…`) | From the tree's own `flai/images/bedrock/Dockerfile`, `flai/images/<inner>/Dockerfile`, and source, when the main checkout holds them; never pulled for. Outside such a tree it refuses. |

A list that does not verify, is malformed, or is for another version or repository is refused, and so is a pulled image whose `RepoDigests` the list does not name. Nothing is built in place of a refused pull, since a build would hide tampering. Each harness image is tagged with the name the start runs it by, `flai-agent-claude-code:local` today, and with `flai-agent-<inner>:<version>`; bedrock, built under it, is tagged `flai-agent-bedrock:<version>`.

`flai image build` builds the harness images on this host, without the pull, current or not: those of flai's default the project's agents need, else the default image of each inner harness you name no `--image` for, then the project's layer, current or not. A released flai builds from the Dockerfiles it carries and its release's checked binaries; a development flai builds from its tree. `flai image build --layer` builds only the layer, current or not, over the harness image already on this host, and pulls or builds no harness image. It refuses when that harness image is missing, naming it and `flai image ensure`, and when the manifest names no `agent.image.layer`.

Neither command touches your own image (`--image`). Each docker step's output goes to standard output and to a log, `.flai-cache/agent-images/<UTC stamp>.log` in the main checkout, which the first and last lines name. A step that writes nothing for 10 minutes is stopped and reported. A step that fails on the network, with a connection reset, a timeout, a DNS or TLS handshake failure, or a registry 5xx, is tried twice more, after 30 seconds and then 2 minutes. Afterwards both print the images' status as `flai image status` does, and exit non-zero when an image flai makes, a harness image or the layer, is still missing or stale.

The agent images hold flai, git, and the inner harness, not your project's tools. To give your agents the tools your test tiers run, name a Dockerfile under `agent.image.layer` in `system-flow.yaml`, relative to the root ([settings](../operators/settings.md#project-manifest)). It builds over the harness's image, `FROM ${BASE}`, as `flai-agent-<key>-claude-code:local`, the manifest's `key` in lower case. flai builds it (S-0745): `flai image ensure` when it is missing or stale or its harness image was just pulled or built, and `flai image build --layer` whenever you ask. The build is `docker build -f <layer> --build-arg BASE=<harness image> --build-arg <name>=<value>… -t flai-agent-<key>-claude-code:local .`, run from the project's root.

The Dockerfile's `ARG` defaults are its pins. To override one, name it under `agent.image.args` beside `layer`, with a literal one-line value ([settings](../operators/settings.md#project-manifest)):

```yaml
agent:
  image:
    layer: images/agent/Dockerfile
    args:
      GO_VERSION: "1.26.0"   # quote a value YAML would read as a number
```

`flai manifest set` writes both keys, quoting a value YAML would read as a number, and `--unset` removes them (S-0839). Removing the layer is refused while `args` remain. An unset that leaves `args` or `image` empty removes it too:

```bash
flai manifest set agent.image.layer=flai/images/system-flow/Dockerfile agent.image.args.GO_VERSION=1.26.0
flai manifest set --unset agent.image.args.GO_VERSION
```

An argument you do not name keeps its default. flai sets `BASE` itself, to the harness image, so `args` refuses it, as it refuses a name that is not an `ARG` name, a value over lines, and `args` with no `layer`. The layer image is labelled with its recipe, over the Dockerfile and the arguments, and with the ID of the harness image under it, so `flai image status` says it is stale when you change the Dockerfile or an argument, or the harness image under it changes. In system-flow's repository, its build command, `scripts/agent-image.sh`, builds it with the same `agent.image.args`, and `make agent-images` runs that by hand ([the container runbook](../operators/runbooks/agent-container.md#in-this-repository)). For your project's story agents on the `container` harness, that image wins over the one `--image` names. The key stays in the manifest: it is never copied into a story's agent, and naming one under the planner's, the orchestrator's, the analyzer's, the curator's, or a role's agent is refused. This repository's layer, `flai/images/system-flow/Dockerfile`, carries Go, golangci-lint, ShellCheck, pnpm, and, for the smoke tier's install test, curl, openssl, GoReleaser, and procps-ng's `ps` ([docker.md](../../design/tech/docker.md)); `scripts/agent-image.sh --check` fails on a build of it that lacks one, and then runs the smoke tier inside it (S-0672). The layer is yours: flai builds it on your machine only, and does not stamp or sign it ([ADR-0203](../../design/adrs/0203-flai-may-run-a-story-s-agent-in-a-container-from-a-baseline-image-it-builds.md)).

`flai check` reports `agent.image` on the manifest's `layer` line ([Check the repository](#check-the-repository)):

| When | Finding |
|------|---------|
| The Dockerfile is not a file | A warning, which fails `--strict` |
| `agent.image.args` names an argument no `ARG` of the layer's Dockerfile declares | A warning on the argument's line, which fails `--strict` |
| An image the project's agents need, the layer's or a harness image, is not built on this host | A warning `--strict` passes over, saying that `flai serve` makes it itself at the next start that needs it, and naming `flai image ensure` and `flai image status` |
| Such an image is stale | A warning `--strict` passes over, saying why, that `flai serve` renews it at the next start that needs it, and naming `flai image ensure` and `flai image status` |
| `docker` is not on `PATH` or cannot say, or the project's flai cannot say its version | A warning `--strict` passes over, saying the images went unchecked |
| The manifest names no layer | Nothing |

A check scoped to a story, as a close-out's is, leaves out the image and docker findings unless the story changes `system-flow.yaml` or the layer's Dockerfile ([ADR-0255](../../design/adrs/0255-a-check-scoped-to-a-story-leaves-out-the-agent-image-findings-only-the-host.md)).

What it does not do yet:

- Git does not commit or rebase in the container, as above. Use the MCP tools `task_done` and `verify`, which run on the host ([Story branches](#story-branches)). `verify` also continues a rebase that stopped while the story was in review ([A stopped rebase and the close-out](#a-stopped-rebase-and-the-close-out)).
- The close-out does not commit in the agent's container. The agent asks `flai serve` for it with the MCP tool `verify`, and the job runs the verify in a container of its own and commits on the host ([below](#a-container-storys-close-out-and-checks)). A layer such as this repository's gives the image the tiers' tools, so `flai test` runs there (S-0510).
- Claude Code's version in the image is not checked against `permission_prompt`, as above.

[Run a story's agent in a container](../operators/runbooks/agent-container.md) runs one by hand with `scripts/agent-container.sh`.

##### Your own images and the automatic job

Two settings of the host, each for one project, change how its images are made (S-0759, [ADR-0295](../../design/adrs/0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md) point 7). Both are kept in the host's configuration under `agent.projects.<root>.image`, never in the manifest, and no agent `flai serve` starts may change them ([settings](../operators/settings.md#flai-configuration)).

| Setting | What it does |
|---------|--------------|
| `flai serve agent image command [--project <root>] -- <program> [args...]`, `--clear` to remove it | Names your build command. `flai image ensure`, `flai image build`, and `flai serve`'s image job run it in place of flai's pull and build: as you, in the main checkout, with no shell, once per inner harness with an image to make. It gets the `FLAI_IMAGE_*` variables: the flai version, the inner harness, the tags and recipe labels the images must have, and in `FLAI_IMAGE_STALE` the images to make. Its output is logged as a docker step's is, and a command silent for 10 minutes is stopped. It is never run again on a failure. A non-zero exit fails the run, and so does an image still missing or with other labels after it |
| `flai serve agent image auto on\|off [--project <root>]` | Off, `flai serve` makes no image for the project. A story's agent, a strategic agent, the close-out's container, and the checks' containers refuse a missing or stale image, naming it, the dashboard's **Make the image**, and `flai serve agent image auto on`. `flai image ensure` by hand still runs. On is the default |

Bare, each prints its setting; `flai serve agent image` prints both. Your command never makes an image you set with `--image`, which flai never pulls, builds, or judges. The variables, the labels flai checks after, and what each failure does are in the runbook's [Your own images](../operators/runbooks/agent-container.md#your-own-images).

##### A container story's close-out and checks

The story's worktree is its container's to write, so `flai serve` runs nothing from it on the host for a story whose agent runs on a harness of type `container`, whatever its name (S-0628, [ADR-0274](../../design/adrs/0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)). flai resolves the agent's harness name as its start does ([ADR-0372](../../design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md)), so a story on a harness named `Sandbox` of type `container` counts, and its containers take `Sandbox`'s image, network, and login. The close-out job and the operator's checks of such a story run in containers of their own, from the image the agent's start would use, with the first seven mounts of the table above, in a container named for what it runs:

| What | Container | Runs |
|------|-----------|------|
| The close-out's verify | `flai-closeout-<story>-<stamp>`, then `-r2` and `-r3` when main moved | `flai verify <story> --record-issues`, with `--all` and `--fresh` as asked, and `FLAI_AGENT` passed by name |
| Each of the operator's checks ([The checks host action](../operators/index.md#the-checks-host-action-s-0082)) | `flai-check-<story>-<stamp>-<n>` | the check's argument list, its first word the entrypoint, with the run's variables passed by name |

Neither mounts the login or the cache folder, nor gets the MCP server's URL or token or a provider's key. The close-out's other steps run on the host, through git and `flai serve`'s own flai, as `scripts/close-out.sh` runs them, at most three rounds: the commit with the message you gave, `flai verify <story> --sync-only`, and `flai stream sync <story>` when main moved. Each git and flai there runs with the main checkout's `.git/hooks` as `core.hooksPath` and no `core.fsmonitor`, and git takes the git dir and the common dir from the main checkout, not from the worktree's files. A hook or a setting the container wrote runs nothing on the host.

| When | What happens |
|------|--------------|
| `docker` is not on `PATH` | The close-out ends `failed`, and each check fails, naming the fix the start's refusal names; nothing runs on the host instead |
| The image is missing or stale, under `flai serve` | The close-out and each check ask for the image job, as a start does, and join the one running for the project. Their output says they wait for it, naming the job and its log. The close-out's verdict comes after the job. A failed job fails the close-out at its container check, and each check, with the job's error |
| The image is missing or stale, under `flai serve`, with `flai serve agent image auto off` | The close-out and each check ask for no job and fail, naming the image, **Make the image**, and `flai serve agent image auto on` |
| The image is not on this host, outside `flai serve`, as for `flai checks` in your shell | Each check fails, naming **Make the image**; nothing runs on the host instead |
| The worktree's `.git` file, or its registration's `gitdir` or `commondir`, no longer points at the main checkout | `flai serve` puts them right before the close-out's first step, or a rebase and resolve's sync, and the job's log names what each named and what it wrote. While a container of the story runs, its agent's or one Docker lists with the story's worktree mounted, such as a close-out's or a check's, the request is refused, naming it: ask again once it has stopped. When Docker cannot list its containers, the request is refused too, and nothing is written. A pointer changed during the job is refused, and the next close-out or rebase and resolve puts it right |
| The check is cancelled or runs out of time | `docker stop` on its container's name, then the run ends |
| A kluster check | It gets the `FLAI_KLUSTER_*` variables and `KUBECONFIG`, but not the kubeconfig or the state under the main checkout's `.flai-cache`, which is not mounted, so it cannot reach the cluster through them |

What still runs a container story's code on the host, by design: the merge queue's batch tiers and an acceptance's `fix_command`, in the main checkout after an acceptance decision, and `flai test` and `flai verify` when you run them by hand, the dashboard's test and verify runs among them. A story on any other harness keeps `scripts/close-out.sh` and its checks on the host.

##### The strategic agents in a container

The assistant, the merger, and the delegate run on the host alone. The planner, the orchestrator, the analyzer, the curator, and a role your project defines run in a container too when their agent's harness is `container` (S-0509, S-0705, [ADR-0247](../../design/adrs/0247-a-strategic-agent-s-container-mounts-the-main-checkout-read-write-at-its-host.md)):

```bash
flai manifest set planning.agent='{"harness":"container","config":{"inner":"claude-code"}}'
```

`analysis.agent`, `digest.agent`, and `roles.<name>.agent` take the same; `orchestration.agent` is set by hand in `system-flow.yaml`, with `harness: container` under it. The host's settings are the same as a story's: image, network, and login. These agents run on the harness image, never the project's layer, and a start waits only for that image's job ([ADR-0295](../../design/adrs/0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md)). These agents work in the main checkout, not a worktree, so their container mounts other things:

| Host path | In the container | Mode | For |
|-----------|------------------|------|-----|
| the main checkout | the same path, the working directory | read-write | the work items, reports, and digest entries the role writes, as on the host |
| `.git/hooks` of the main checkout | the same path, over the checkout | read-only | a hook written there would run on your host |
| `.git/config` of the main checkout | the same path, over the checkout | read-only | a command named there would run on your host ([ADR-0281](../../design/adrs/0281-a-strategic-agent-s-container-mounts-the-main-checkout-s-git-config-read-only.md)) |
| `/dev/null` | `.flai-cache/mcp.token` of the main checkout | read-only | hides the project's MCP token, which would admit the agent as your own session ([ADR-0413](../../design/adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md)) |
| `.flai-cache/agents/<role>`, `<role>` one of `plan`, `orchestrate`, `analyze`, `curate`, or the name of a role your project defines | the same path | read-write | as a story's cache folder |
| the folder `--login` names | `/run/claude-login` | read-only | your Claude login |

The container is named `flai-agent-<role>-<session>`. It gets `FLAI_ROLE` in place of `FLAI_STORY`. pilot reads the role's file from the mounted checkout, so the agent starts as the same definition it runs as on the host, and `flai guard` holds it to the same rules. A role your project defines is named by its name, not its verb, in its container and cache folder, `flai-agent-<name>-<session>` and `.flai-cache/agents/<name>`; pilot reads its file from the mounted checkout and gets the run's inputs in its start request. A defined role named `plan`, `orchestrate`, `analyze`, or `curate` is refused on `container`, since its cache folder would be that built-in role's. What the roles may write in it is in [strategic-agents.md](../../design/system/strategic-agents.md#in-a-container-s-0509).

The container's flai has no host configuration of yours: it sees none of your host actions, such as whether the merge queue batches, and lacks the test tiers' tools. So an orchestrator in a container verifies and accepts on the host ([ADR-0278](../../design/adrs/0278-the-orchestrator-accepts-through-an-mcp-tool-that-runs-flai-accept-on-the-host.md)): it asks for the close-out with the MCP tool `verify`, reads the verdict with `flai verify S-nnnn --last`, and accepts with the MCP tool `accept`, which runs `flai accept --by orchestrator` on your host with your configuration ([When the orchestrator accepts](#when-the-orchestrator-accepts)). In its shell there, `flai accept`, its `--dry-run` included, and a `flai verify` that runs tiers refuse: they say your host's actions cannot be read in a role's container and name those tools. `flai verify --last` and `--job` still run.

### Moving work

```bash
flai move S-0001 ready          # needs acceptance criteria; tasks are not required
flai move S-0001 in-progress    # warns if the WIP limit is exceeded; an agent starts a story with flai story start
flai move T-0001 in-progress    # warns while a task of its after is open
flai move T-0001 done           # tasks may skip review; an agent closes one with flai task done
flai move S-0001 review         # needs at least one task, every thread on it resolved, nothing uncommitted in the story's worktree, and its branch rebased onto main
flai move S-0001 done --by alex # needs every task closed and every criterion ticked or waived
flai move S-0001 in-progress --reason "tests missing"     # from review
flai move S-0002 cancelled --reason "superseded by S-0005"
flai move E-0003 cancelled --reason "a different route" --dry-run   # what would go with it
flai move S-0003 backlog        # back from ready, or reopened from cancelled
flai move S-0004 ready          # back from in-progress; it goes last in the ready order
flai move S-0005 ready --yes    # a draft: finalizes it as it moves
```

The move to review refuses a story whose branch lacks a commit of main that changes paths outside flai's folders (`wip/`, and the design folder's `digest/`, `analysis/`, and `issues/`), or under them that the branch changes too, and one whose worktree holds an unfinished rebase, by the rule `rebased` ([Transitions and who makes them](../../design/system/workflow.md#transitions-and-who-makes-them)). Run `flai stream sync S-0001`, resolve what it lists, and move it again.

The move to review also resolves each answered thread the story's agent opened on it ([ADR-0403](../../design/adrs/0403-a-story-s-move-to-review-resolves-each-answered-thread-its-agent-opened-on-it.md)): a thread whose newest entry, flai's notices aside, is someone else's answer or a confirmed recommendation, the operator's or flai serve's by timeout, with nothing from the agent since. Each gets the entry `Resolved: answered by <who> at <time> and carried out; resolved at S-0001's move to review`, and the move prints `resolved TH-0001, answered threads its agent opened on it`; `--json` and the MCP tool `item_move` name them in `resolved_threads`. Threads a planner, you, or another story's agent opened stay open, and so do one with a recommendation still pending and one whose newest entry is the agent's own. The threads and the move go together or not at all: when a thread cannot be resolved, those already resolved are put back and the move is refused, `S-0001 stays in-progress: …`, naming the thread. flai serve's own moves resolve none.

The move to review is refused while a thread on the story, on one of its tasks, or on its narrative is open, or answered and not resolved, by the rule `no-open-question` ([ADR-0410](../../design/adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md)). The rule still reads the narrative's own `## Open questions` too. It passes over each thread the move resolves itself: the answered threads above, and flai's send-backs below. The refusal names each thread, its title, and whom it awaits, such as `TH-0001 "…" awaits the operator`. A thread file flai cannot read refuses the move too, naming the file and the error. The agent answers each thread that awaits it and resolves each whose answer it has carried out. A thread that awaits you keeps the story in progress until you resolve it ([Blocking](#blocking)).

The move back to review also resolves each of flai's send-back threads that asks the agent for a fix, with an entry naming the move:

- the acceptance's, the rebase and resolve job's, the validating lane's state job's, and yours by hand;
- the forge's failed push or pull request, and the kluster's failed deploy or checks run, at a new head or the same one;
- the forge's failed required check or requested change, and the merge queue's failing batch, only once the branch's head is not the head that failed; at that head the thread stays open and refuses the move;
- the thread that asks you to restart an agent past its automatic restarts, since the move shows that an agent went on.

The thread of a send-back that repeats the last one over the same conflict is not resolved by the move. It awaits you, so it refuses the move, and the story stays in progress until you resolve it ([Accept and release](#accept-and-release)).

An item moves back one column from ready, in-progress, review, or cancelled, and never out of done ([ADR-0055](../../design/adrs/0055-a-story-moves-back-one-column-from-ready-in-progress-review-or-cancelled-and.md)). A reopened item is refused while its parent is cancelled; move the parent back first. What its cancellation cancelled under it stays cancelled. Until it closes again it has no completed time, lead time, or cycle time in `flai stats`.

Sending a story back from review to in-progress yourself, with `flai move S-0001 in-progress --reason "…"` or from the dashboard, opens a thread on the story, `Acceptance sent back: <you> sent S-0001 back from review to in-progress by hand`, whose text is your reason ([I-0397](../../design/issues/I-0397-a-story-the-operator-moves-from-review-to-in-progress-by-hand-gets-no-agent-and.md)). `flai serve` starts the story's agent on it, when it has run one for the story before, told who sent it back and to ask you on the thread when it needs to. The story's move back to review resolves the thread. A send back the story's own agent makes opens none.

Your reply on a thread sends a story back too, and so does a thread you open. When you, the operator, reply on an open thread on a story in review or in the validating lane, on one of its tasks, or on its narrative, from the dashboard or with `flai thread reply TH-0001 "…"`, or open a thread on one of them, `flai serve` sends the story back to in-progress at its next look, about a minute later, whether or not the `agent` host action is on. A reply counts from when the story came to wait for its acceptance, so one written in review still counts once the story is in the validating lane, and one held while the story is blocked sends it back once the block is lifted. `flai` makes the move, and its reason names the thread and quotes your reply's first line, such as `the operator alex replied on TH-0001: "…"`. A [decision of the delegate's](#the-delegates-decision-on-a-thread) on such a thread sends the story back too, and the reason says it is the delegate's. One that leaves you an act does so once you reply or the thread is resolved. [Your overrule](#overruling-a-decision) of a decision sends the story back as your reply does, with a reason such as `the operator alex overruled the delegate's decision on TH-0001: "…"`. Each of these withdraws the story's approval for the validating lane, so the story lands only once it is approved again. `flai serve` then starts the story's agent once on that thread, in its last session or in a new one when it has none, and spends none of the story's automatic restarts on it. The agent works what you asked, a question you raised on a thread you opened included, and replies on the thread with what it changed and the commit. Then it resolves the thread, with a reason naming the fix and the commit, and moves the story to review again: the move refuses while the thread is open ([ADR-0410](../../design/adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md)). A thread a planner opened it leaves to the orchestrator or you, and asks there when it holds the move. A thread you opened it leaves to you, replying there with the fix and the commit: it keeps the story in progress, awaiting you on it ([Blocking](#blocking)), until you resolve it. Once the story is back in review, the orchestrator checks its finding at the new head, and opens a new thread if it still stands.

- **A blocked story** is not sent back. flai writes once on the thread why, the thread stays open, and the story goes back once the block is lifted.
- **An agent turned off**, by the `agent` host action, on the Agents page, or in the manifest, does not keep the story in review: the story is sent back, no agent starts, and `flai serve` logs it.
- **What sends nothing back**: resolving a thread with no reply, waiving a criterion, and accepting the story. The one resolve that does is of a thread where [the delegate left you an act](#the-delegates-decision-on-a-thread): it says that the act is done. Accept the story without resolving such a thread, and the acceptance resolves it. To accept a story with a finding on it, resolve the thread rather than reply on it. A reply on a story in another state, such as in progress, moves nothing.

`flai move` follows the project's workflow ([ADR-0301](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)), not the six state names. A move along the transition with the `accept` effect is the story's acceptance, a move to a state of the `cancelled` kind is a cancellation, and the transition's `by` says who may make it. A move the mover may not make is refused, naming the transition, who may make it, and the command that does, such as `rule: S-0001: only the operator may move a story from testing to acceptance-review: ask the operator to make it (flai move S-0001 acceptance-review)`. The mover is a role when `FLAI_ROLE` is set, a story's agent when `FLAI_STORY` is set or flai serve started the session, and the operator otherwise. On the baseline every move but the acceptance and the cascade's is anyone's, so nothing is refused that was not before.

An epic follows its stories (S-0200, [ADR-0076](../../design/adrs/0076-an-epic-follows-its-stories-to-ready-and-in-progress-with-the-first-to-review.md)). You do not move it by hand: it goes to ready with its first ready story, to in-progress with its first started one, and to review with its last open one, and it goes back only when no other story holds it. Cancelled stories do not count. Each step is recorded on the epic with the story's actor and time and a note such as `follows S-0001, which moved to ready`. `flai move` says so under the item's line, and `--json` returns it as `followed`:

```text
S-0001 → in-progress
  E-0001 → in-progress, following S-0001
```

An epic reaches done only when you accept its last open story (see [Accept and release](#accept-and-release)). You can still move an epic yourself; a story moving forward never pulls it back. The full rule is in [the workflow](../../design/system/workflow.md#an-epic-follows-its-stories). Agents see the epic's move in their MCP `inbox` as `E-0001 <title> moved to in-progress by <who>, following S-0001`, and `item_move` returns it as `followed`.

### Drafts, cost of delay, and forecasts

Stories and epics carry planning data, each part saying who set it and when ([ADR-0074](../../design/adrs/0074-work-items-carry-planning-data-a-story-s-draft-flag-an-epic-s-or-story-s-cost.md)).

A draft is a story an agent wrote, such as one the planner drafted or one made from an issue, that you have not read yet. It cannot go to ready until you finalize it:

```bash
flai story new "Export to CSV" --epic E-0001 --draft   # make a story as a draft
flai edit S-0005 --draft                               # mark a backlog story as a draft
flai edit S-0005 --no-draft                            # finalize it where it is
flai move S-0005 ready --yes                           # or finalize it as it moves to ready
```

`flai move S-0005 ready` without `--yes` is refused with "finalize it first". Agents cannot finalize: over MCP, `item_move` refuses a draft to ready and `item_edit` refuses `draft: false`, so an agent tells you in a thread or its narrative that a story is ready to be finalized. The orchestrator is the one exception, and only while you give it `finalize_drafts` ([Running the orchestrator](#running-the-orchestrator)). `flai check` warns (`story.draft`) on a draft that reached ready some other way.

Finalizing records who did it and when, in the story's `finalized` block, so the story still says it was a draft once the flag is gone ([ADR-0077](../../design/adrs/0077-a-story-that-was-a-draft-records-who-finalized-it-and-when-and-the-dashboard.md)). `flai edit --no-draft` records you (`--by`, else `FLAI_AGENT`, else your config author); a finalizing move records the move's `--by` and time. `flai show` prints `finalized by alex at 2026-10-03T10:00:00Z`. `flai edit --draft` makes the story a draft again and removes the block. The dashboard's **Finalize** button, on a draft story's page and in its edit form, does the same as `flai edit --no-draft` ([The item page](flaiover.md#the-item-page)).

The cost of delay says what each week of waiting for a story or an epic costs. Its inputs are yours to give, each optional: the revenue it brings each week once done, the penalty each week it is not done, and the work lost each cycle it is not done. Its value, the cost of delay per week, is the planner's, and you can set it too:

```bash
flai edit E-0001 --revenue-per-week 1200 --penalty-per-week 300 --time-lost-per-cycle 6h
flai edit E-0001 --penalty-per-week ""                 # an empty value removes one input
flai edit S-0005 --cost-of-delay-value 400
flai edit S-0005 --clear-cost-of-delay                 # remove it all
```

You can give the inputs when you make a story or an epic, with the same flags. The inputs are recorded as set by its owner (`--owner`, else your config author) at the time it is made. Without them the item has no cost of delay. The dashboard's new-item form passes its cost of delay panel this way, as you:

```bash
flai story new "Export to CSV" --epic E-0001 --revenue-per-week 1200 --time-lost-per-cycle 2h
flai epic new "Billing v2" --penalty-per-week 300
```

An amount that is not a number, or a duration that is not a Go duration, is refused and nothing is made. The value is not given at creation: it is the planner's, or yours with `flai edit`.

A story made from an issue is a draft and carries the cost of delay inputs the issue gives, set by flai ([Record recurring friction](#record-recurring-friction)).

A forecast says how long a story is expected to take in agent time, when it is expected done, and what that rests on. It sits beside `estimate`, which stays yours:

```bash
flai edit S-0005 --forecast-duration 6h --forecast-delivery 2026-10-09T17:00:00Z --forecast-basis "three tasks like S-0185's"
flai edit S-0005 --clear-forecast
```

Amounts are plain numbers in the project's currency. Durations are Go durations such as `6h` or `90m`, and the delivery is a UTC timestamp. Each edit changes only what you give, and the forecast it changes records you (`--by`, else `FLAI_AGENT`, else your config author) and the time. A cost of delay records who set its inputs and who set its value apart, each when it changes ([ADR-0080](../../design/adrs/0080-a-cost-of-delay-stamps-its-inputs-and-its-value-apart.md)), so changing an input keeps the planner's name on the value. The value is stale when the inputs changed after it: the planner should work it out again. `flai show` prints all three, with `stale: the inputs changed after the value` when it is. The project manifest sets the currency, what an hour of work costs, and the cycle time lost is counted over: `planning.currency` (default `USD`), `planning.hour_rate` (unset), and `planning.cycle` (default `168h`), and the duration a forecast falls back on, `planning.default_duration` (default `1h`), listed in the [settings index](../operators/settings.md#project-manifest).

flai works the touches, the forecast, and the cost of delay value out for you. These commands only print; the planner, or you, records what they print with `flai touches` and the `flai edit` flags above. The model behind each is in [Enriching a story](../../design/system/strategic-agents.md#enriching-a-story-s-0210).

```bash
flai touches suggest S-0005                               # files often changed with its touches
flai touches suggest S-0005 flai/cmd --min 3 --limit 10   # start from more paths, keep fewer files
flai touches suggest S-0005 --refs providers              # also the files that name what it removes
flai forecast S-0005                                      # how long, when done, and why
flai cod E-0001                                           # an epic's cost of delay from its inputs
flai cod S-0005 --json                                    # a story's, or its share of its epic's
```

`flai touches suggest` takes the main branch's commits that changed the story's touches, its tasks', or the paths you give, and counts the other files each changed. It leaves out the wip folder and flai's own commits, such as acceptances and releases. It lists the files changed in at least `--min` of those commits (default 2), most first, at most `--limit` of them (default 20, 0 for all). Each line gives the file, the commits, and their share. On S-0212 with `--limit 3`:

```text
S-0212 from flaiover/src/routes/charts, flaiover/src/lib/charts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/viz, flaiover/src/lib/sitemenu.ts: 150 of 778 commits changed them
design/system/flai-cli.md  67   45%
docs/users/flai.md         61   41%
docs/operators/index.md    53   35%
```

A file that only names what a story removes never changes with it, so co-change misses it. Give `--refs` each key, field, flag, command, type, or function the story removes or renames, once per word. After the co-change list, flai lists every tracked file that names the word as a whole word, leaving out the wip folder and the design folder's digest, analysis, and issues. Each may be a caller the story must change: keep it among the story's touches, or say in the story's Notes why not. With `--refs`, a story with no touches yet is not refused, and `--json` adds `refs`, each word with its files.

`flai forecast` sizes the story by its acceptance criteria and touches, and takes the median agent time per unit of size of the done stories most like it: the same nature, model, and size band, falling back to fewer of them until three stories match. For the delivery it plays out the board's pull order and in-progress limit from now. With fewer than three done stories to go on, it gives `planning.default_duration` and says so:

```text
S-0210 forecast 1h6m, delivery 2026-10-04T21:27:00Z
Median 151 s per unit of size over 12 done feature stories on claude-opus-5-5 in the large band, times size 26 (5 criteria, 21 touches); in progress since it started at 2026-10-04T19:35:00Z, so delivery counts from then.
```

`flai cod` adds the revenue and the penalty per week to the hours lost per cycle, priced at `planning.hour_rate`, times the cycles in a week. A story without inputs gets a share of its epic's value, by its forecast duration among the epic's open stories without inputs. It refuses an epic without inputs, and time lost without an hour rate: those are yours to give. A story in progress or in review with no inputs and nothing to share from its epic needs none: a cost of delay orders only the stories that wait in the backlog and ready, so `flai cod` says the story needs no cost of delay input now and to leave its cost of delay unset. A started story with inputs, or whose epic has inputs or a value, still gets its value.

```text
E-0016 cost of delay 1500.00 USD a week
10h of time lost per 168h cycle at 150 USD an hour, 1.00 cycles a week: 1500.00 USD a week.
```

A flai older than the one that brought these fields reads past them with a warning and does not act on them, so it would let a draft go to ready. Upgrade the flai on your host (`flai self-upgrade`) to that release: the first publish from it, or from a newer flai, raises `flai.minimum` to it, so an older flai then stops before it reads any item. A publish never raises the minimum past the flai that publishes.

### Tokens and cost

An item may carry `usage`: the tokens each model read and wrote on it, what they cost in US dollars, and how long agents worked ([ADR-0051](../../design/adrs/0051-work-items-record-the-tokens-and-cost-their-agents-spent-measured-from-the.md)). You never type it. `flai serve` measures a story, and each of its tasks, from the logs of the agents it started for the story (see [flai serve agent usage](#flai-serve-flai-on-the-host-for-the-dashboards)). A task gets the calls of the sub-agents started for it, known by the task ID their description, or else their prompt, names, and an even share of the story's agent's own calls while it was in progress, split among the tasks in progress at the time ([ADR-0071](../../design/adrs/0071-a-task-s-usage-is-the-calls-of-the-sub-agents-started-for-it-and-an-even-share.md)). Whenever an item enters done, whether by `flai move`, the MCP `item_move`, or `flai accept`, each item above it that was not measured gets the sum of its children's, up to its epic: an epic always sums its stories. `flai show` prints it:

```text
  usage: 20.1M tokens · $8.13 · 18m3s of agent work · measured from its agents' logs
    claude-opus-5-5  input 256 · output 89.3K · cache read 19.7M · cache write 327.6K · $8.1258
```

The mark after the cost says where it came from, the item's `usage.priced_by` ([ADR-0132](../../design/adrs/0132-a-story-s-cost-comes-from-its-provider-s-spend-log-when-it-has-a-provider-from.md)):

| Mark | `priced_by` | Which runs get it |
|------|-------------|-------------------|
| `(gateway)` | `gateway` | A story whose agent ran through a [provider](#where-its-models-calls-go-a-provider) whose spend log answered when `flai serve` measured the run: the cost is what the gateway charged for the run's calls |
| `(harness)` | `harness` | A run with no provider, or one whose gateway's spend log could not be read then: the cost is what Claude Code reported. flai asks the gateway again at the next measurement |
| `(estimated)` | `estimate` | Some of the cost was not reported by the harness: a run that ended without its totals, priced at the rate the logs report for the model |

A gateway's figure can differ from Claude Code's. Claude Code prices each call from its own price table; the gateway charges what it billed, at the price of the upstream it routed the call to, with its own caching discounts and fees. Where the two differ, the gateway's is what you pay. A task's share of its story's session is priced as its story was, and an item summed from its children shows the least certain source among them: `(estimated)` when any child's cost was estimated, then `(harness)`, and `(gateway)` only when every child's was the gateway's. An item measured before S-0357 has no `priced_by` and shows as it did: `(estimated)` when some of its cost was estimated, and no mark otherwise. `flai show --json` returns it under `item.usage`, and `flai stats` charts it ([Flow metrics](#flow-metrics)). A flai older than the one that brought `usage` refuses an item that carries it: upgrade the flai on your host first.

Since S-0225 what the planner spent planning an item is charged to it under `usage.strategic`, apart from what its agents spent ([ADR-0083](../../design/adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)). `flai show` prints it on a line of its own per kind of agent, with its models below, and without an agents' line when no agent has worked the item yet. An item with a forecast duration, or else an estimate, also gets its expected cost below its planning: that duration priced at the project's cost per agent hour, always an estimate. It is absent until a story has been measured from its logs. `flai show --json` returns it as `expected_cost`, beside `item`, with `cost`, `from` (`forecast` or `estimate`), and `estimated`.

```text
  forecast: duration 3h · set by planner at 2026-10-04T09:30:00Z
  expected cost: $12.12 (estimated, from the forecast of 3h at $4.04 per agent hour)
  planner, strategic: 812.0K tokens · $0.81 (estimated) · 6m52s, apart from the agents' usage
    claude-opus-5-5  input 12.0K · output 0 · cache read 800.0K · cache write 0 · $0.8100
```

### Cancelling

Cancelling an epic cancels every story under it that is still open and their open tasks; cancelling a story cancels its open tasks. Items that are done or already cancelled are left alone. `flai move` lists what will be cancelled first and, on a terminal, asks before doing it (`--yes` skips the question, `--dry-run` only lists). Each cancelled item records its own transition and a note that names the cause, such as `E-0003 cancelled: a different route`, so an archived task still says why it ended.

```text
Cancelling E-0003 also cancels 3 items:
  story S-0009  in-progress Berths
    task  T-0031  backlog     Dredge
  story S-0010  review      Cranes  (in review: its work stays on its branch, unmerged)
```

A story in review cannot be cancelled directly: accept it or send it back. It is cancelled only with its epic, and the list says so; accept it first if you want the work. An epic in review cannot be cancelled directly either: move it back to in-progress first. Cancelling a story moves its epic forward when the story was what held it back, to review at most: when its other stories are all done, accept the epic with `flai accept E-nnnn`. The list, `--json`, and `--dry-run` say so. Cancelled is final. Every thread still open or answered on a cancelled item is resolved, with the entry `Resolved: S-0002 was cancelled` by whoever cancels it, and so is one on a task of it that was done already; the command, `--json` (`resolved_threads`), and `--dry-run` name them ([ADR-0365](../../design/adrs/0365-no-thread-stays-open-on-a-finished-item-and-none-opens-on-one.md)). These include a thread on a cancelled story's narrative and one whose `story` field names it ([Threads](#threads), [ADR-0377](../../design/adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md)). Nothing of git is touched: the command names each cancelled story's narrative, branch, and worktree and leaves them for you to keep or remove (`flai archive` moves the narratives). If a tree was cancelled by an older flai or edited by hand, `flai check` reports each open item under a cancelled parent as `item.parent-cancelled`.

Every move appends to the item's `transitions` with a timestamp and who made it (`--by`, default the config author). Reasons land under the item's Notes.

A story is ready once its goal and acceptance criteria are written. The agent that pulls it starts it with `flai story start`, which moves it to `in-progress` ([Starting a story](#starting-a-story)), and then writes its tasks; a story with no tasks is refused at `review`, and `flai check` reports `story.tasks` for a `review` or `done` story that has none.

### Blocking

```bash
flai block T-0001 --reason "waiting on API keys"
flai unblock T-0001
```

Blocked items keep their column; the interval is recorded so blocked time shows in the charts.

A story that waits for a date takes `--until`, and gives up its lane ([ADR-0418](../../design/adrs/0418-a-story-blocked-until-a-date-gives-up-its-lane-and-waits-in-ready-and-flai.md)):

```bash
flai block S-0004 --until 2027-01-04 --reason "the weeks to measure end then"
# S-0004 blocked until 2027-01-04T00:00:00Z: the weeks to measure end then
#   S-0004 → ready: its lane is free
#   flai serve clears the block at that time; flai unblock S-0004 ends the wait early
```

The date is a UTC date, read as its midnight, or an RFC 3339 time such as `2027-01-04T09:00:00Z`. A story in progress moves back to ready with the block, and keeps its branch, worktree, narrative, and tasks. A story in any other open state stays where it is. On the date `flai serve` clears the block, and the story starts in pull order once a lane is free and nothing holds it. While it waits in ready no agent starts on it by itself, `wait_for_work` does not offer it, and an answer on one of its threads starts nothing. Where `flai serve` does not run, run `flai unblock` yourself.

The command refuses, and changes nothing, for a task or an epic, a date that has come already, and a story blocked already. The block `flai serve` writes while a thread awaits you is replaced instead, and the thread stays open.

Moving an item to `done` or `cancelled`, by `flai move` or `flai accept`, closes its open blocked interval at the move and warns that it did (S-0723). An item closed with its interval still open, by a flai older than that, is reported by `flai check` as `item.blocked-closed`. Run `flai unblock` on it, archived or not: on a done or cancelled item it closes the interval at the item's close rather than now, so `flai stats` counts no blocked time after it.

```bash
flai unblock S-0678   # S-0678 unblocked at its close, 2026-11-11T06:15:07Z
```

`flai serve` blocks a story in progress itself while a thread on it, on one of its tasks, or on its narrative awaits you, whoever opened it (S-0498, [ADR-0205](../../design/adrs/0205-flai-serve-reminds-the-operator-of-a-thread-that-awaits-them-past-threads.md), [ADR-0410](../../design/adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md)). It does so whether the story's agent runs, ended asking, or ended any other way. The reason is `awaiting the operator on TH-nnnn`, naming the thread, so `flai board` shows which stories wait on you and on what, and `flai stats` counts the wait as blocked time. `flai board` prints `blocked: awaiting the operator on TH-nnnn` under the card, its `--json` card carries `blocked_reason` and `awaiting_thread`, and the MCP tool `inbox` lists the story under `awaiting_operator` with its ID, title, and thread. When the thread no longer awaits you and another does, `flai serve` closes the interval and opens one naming the other. When none does, it closes the interval. flai's send-back threads that ask the agent for a fix do not count while flai wrote their newest entry: the move back to review settles them. Once the agent writes on one, it awaits you and counts like any other. This block stops no start `flai serve` makes: an automatic restart, a send-back's start, and a start on a reply each go on. A block the agent or you wrote with `flai block` stays open until `flai unblock`, stops those starts, and `flai serve` writes no awaiting block beside it. A story you sent back to ready or backlog is unblocked at the next look. An agent that ended waiting only on another story's reply blocks nothing. The story keeps its column and still counts to the in-progress limit.

### The board

```bash
flai board          # stories by column, each headed by its kind and WIP count, with age, nature, blocked flag
flai board --all    # epics and tasks too
flai board --epic E-0012   # only the epic, its stories, and their tasks
flai board --json
flai board limit in-progress 3   # the column's WIP limit; 0 for none
```

The columns are the states of the project's workflow file, `design/workflows/board.md`, with the moves between them and the rules each passes ([ADR-0301](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)). A project with no file runs the baseline flai carries: `backlog`, `ready`, `in-progress`, `review`, `done`, and `cancelled`. flai reads the file of the checkout it runs in: in a story's worktree, the story branch's file, so a story that changes the board runs it there first; in the main checkout, and for `flai serve` and the dashboard, main's. The MCP server reads the file again at a call when it changed since it last read it ([ADR-0307](../../design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)).

`flai board` heads each column with its state, its kind in brackets, and, where the column has a WIP limit, its count of stories against it. The kind is the one the workflow file gives the state: `queue`, `active`, `waiting`, `accepted`, or `cancelled`. On the baseline the headers read:

```text
backlog [queue]
ready [queue] (0/5)
in-progress [active] (0/2)
review [waiting] (0/3)
done [accepted]
cancelled [cancelled]
```

A state your workflow adds reads the same way, such as `testing [active] (0/2)`. `flai board --json` and the MCP `board` tool give the kind as each lane's `kind`.

A file flai cannot run stops everything but `flai check`: one that does not parse, or has an error under a `workflow.` code but `workflow.rule` and `workflow.suite` ([Check the repository](#check-the-repository)). Every command and `flai serve` refuse to open the project with `open the project at <root>: its workflow file cannot be run:`, then the finding's path and line, code, and message. The MCP server still starts, and refuses each tool call with the finding until the file is fixed; it reads the file again at the next call. Nothing falls back to the baseline. `flai serve` logs a refused open once per finding. A warning, `workflow.unreachable`, and `workflow.item`, an item naming a state the file lacks, stop nothing. How to change the file is the [change the board runbook](../operators/runbooks/change-the-board.md).

A rule your flai does not have stops nothing either ([ADR-0427](../../design/adrs/0427-flai-runs-a-workflow-file-that-names-a-rule-it-does-not-implement-without-that.md)). A newer flai may have it, or its name is misspelled. flai runs the board without the rule, and each move that skips it is made with a warning, whatever severity the file gives the rule:

```text
S-0031 goes to review without rule signed-off, which this flai does not implement (design/workflows/board.md:17, ADR-0427): upgrade flai to have it checked, or correct the rule's name
```

`flai check` still reports it as an error, `workflow.rule`.

`flai board limit` sets the WIP limit of a state with `limit: true` in the workflow, a state your project adds included, in `wip/kanban/board.md`, the one place flai, `flai serve`, `flai check`, and the dashboard read it from; on the baseline those are `ready`, `in-progress`, and `review`, and the template's board adds `validate`, the validating lane, and it refuses any other state. The lane's limit is 1 where `wip/kanban/board.md` sets none, as the template's does; `flai board limit validate 2` lets two stories into the lane at once ([Run stories onto main through the validating lane](../operators/runbooks/change-the-board.md#run-stories-onto-main-through-the-validating-lane)). A move past a limit warns and is made. `flai serve` starts an agent for a ready story only while `in-progress` has room and `review` is under its limit, so raising the in-progress limit lets it start the next one. A full review holds the pull until you accept or send back a story in it; stories already in progress go on (S-0243, [ADR-0073](../../design/adrs/0073-a-full-review-holds-the-pull-and-flai-check-strict-passes-over-review-over-its.md)). The board's lane menu in the dashboard does the same.

`flai board --json` gives a held ready story's card `held`, with `code` and `reason` ([Touches](#touches)). Since S-0338, on a hold on overlap alone, `held` adds `asked`: for each story holding it whose agent `flai serve` asked about the hold since the story last entered ready ([Asked about a hold](#asked-about-a-hold)), `by`, the holding story, `conversation`, the conversation's ID, and `at`, when it asked. A holder not asked is left out. A story in ready, in progress, or in review that a share freed carries `shared`: each share in force on which it is the held story, with `holder`, `held`, `paths`, `split`, `by`, `at`, and `conversation`. The text board prints neither. The MCP `board` tool gives the same, and the dashboard's board shows both on the card ([flaiover.md](flaiover.md#board)).

`flai board --json` gives each story's card `epic`, the epic it belongs to, and each task's card its story's epic. An epic's card, a story with no epic, and a task whose story flai cannot find carry none. With `--all`, an epic's card gives `stories`, its stories counted by the kind of each one's state, archived ones included: `total`, every story but a cancelled one; `ready`, those in the pull's source; `in_progress`, those in an active or waiting state; and `done`, those accepted. An epic with no story carries none. `flai board --epic E-nnnn` shows only that epic's card and the cards of its stories and their tasks, in the text and in `--json`; add `--all` to see the epic and the tasks. The ID may take any zero padding, as `E-12`. The WIP counts, the limit warnings, and the pull order stay the whole board's. An ID that is not an epic's is refused.

Under the review column `flai board` adds one line with the merge queue's order and batch, and `flai board --json` carries the queue as `queue` ([The merge queue](#the-merge-queue)).

The `backlog` and `ready` columns are listed in pull order: the stories named in `order` in `wip/kanban/board.md`, in that order, then the rest by ID. Agents pull the first ready story, so this is how you say what comes next.

```bash
flai order S-0061 --top                # first in its column
flai order S-0059 --before S-0061      # just above another story of the same column
flai order S-0047 --after S-0053
flai order S-0056 --bottom
flai order S-0056 --top --placed-by alex   # record the placement as alex's
```

Only ready and backlog stories can be placed, and only relative to a story in the same column; `flai move` changes the column. A story you move to `ready` joins the end of the ready stories. Backlog stories you have never placed stay out of the list and come last, by ID. The dashboard's board does the same thing when you drag a card up or down within a column.

Each placement is recorded in `board.md`, under `placed`, with who made it and when ([ADR-0088](../../design/adrs/0088-board-md-records-who-placed-a-story-by-hand-and-when-and-a-policy-s-order-keeps.md)). Who is `--placed-by`, else `FLAI_AGENT`, else your config author; a drag on the dashboard is recorded as `flaiover`. The record goes when the story leaves its column. A policy's order keeps a story placed by anyone but the orchestrator in the last day where it was put ([Ordering by a policy](#ordering-by-a-policy)), so a story you drag holds against the orchestrator for a day.

#### Ordering by a policy

flai can work out the ready column's order from the stories' planning data ([Drafts, cost of delay, and forecasts](#drafts-cost-of-delay-and-forecasts)), and say which backlog stories could go to ready:

```bash
flai order --by wsjf                   # the ready column by a policy, with each story's figure; writes nothing
flai order --by cod --apply            # the same, written to board.md
flai order --by cod --keep-placed 2h   # keep only the stories placed by hand in the last two hours
flai promote --candidates              # backlog stories that could go to ready, and why the others cannot
flai promote --candidates --limit 3
flai promote --drafts                  # draft stories, and what each lacks to be finalized
flai plan --candidates                 # epics and stories the planner should plan, and why
```

These, and `flai release --evaluate` ([Accept and release](#accept-and-release)), are the orchestrator's arithmetic. They live in flai so that you and the dashboard get the same answer the orchestrator does, with no agent running; the orchestrator itself makes only the judgement calls.

`flai order --by` takes one of four policies, the names `orchestration.policy` takes in `system-flow.yaml` ([settings](../operators/settings.md)):

| Policy | Orders by | First |
|--------|-----------|-------|
| `cod` | The cost of delay value per week | Highest |
| `wsjf` | That value divided by the forecast duration in hours | Highest |
| `throughput` | The forecast duration | Shortest |
| `fifo` | When the story was created | Oldest |

A story without the figure its policy needs, such as a story with no forecast under `throughput`, goes after the stories that have it, in its current order, and the listing says what it lacks. Stories whose figures tie keep their current order. Without `--apply` nothing is written. With it, the order becomes `board.md`'s ready order, as if you had dragged each story into place, but records no placement; nothing is committed. `--by` orders the whole column, so it takes no story and none of `--before`, `--after`, `--top`, `--bottom`, or `--placed-by`.

A ready story placed by hand, by anyone but the orchestrator, within `--keep-placed` keeps its position, and the policy orders the other stories around it. The window is a day unless you give one; `--keep-placed 0` keeps none. The listing marks each kept story `(kept: placed by alex at 2026-10-06T09:00:00Z)`.

`flai promote --candidates` lists the backlog stories that could go to ready, ordered by the project's `orchestration.policy` (`fifo` when it is not set), each with its figure. A backlog story is a candidate when:

- it is not a draft;
- it meets the definition of ready: a goal, acceptance criteria with a checkbox, and an epic that is not cancelled;
- it would not be held if it were ready ([Touches](#touches), [Waiting for another story](#waiting-for-another-story)): it declares touches whenever a story is in progress, where its claim overlaps the claim of a story in progress outside the shared paths a trial merge of that story's branch at its base is clean, and every story it names in `after:` is done;
- it has a forecast duration and a cost of delay value.

Every other backlog story is listed with each reason it is not a candidate. `--limit` caps the candidates listed; those beyond it are left out. It writes nothing: move a candidate to ready with `flai move`.

`flai promote --drafts` lists each draft story in the backlog, in the same policy order, as `complete` or `incomplete` with each thing it lacks. A draft is complete when it has every section of the project's story template, a goal, acceptance criteria with a checkbox, at least one touch, a forecast duration and delivery, a cost of delay value, and an epic that is open, or none. Whether its criteria, touches, and forecast describe the same work is for whoever finalizes it. It writes nothing.

`flai plan --candidates` lists, in ID order, the epics the planner should plan, each with why: an epic in the backlog with no stories, for the planner to draft them, and an epic not done or cancelled whose stories are all done or cancelled with at least one done, for the planner to draft what its outcome still lacks. After the epics it lists the stories (S-0328): each story in the backlog, draft or not, with no touches, no forecast duration, no cost of delay value, or no task that is not cancelled, naming what it lacks, such as `in the backlog without a plan: no touches; no tasks`. After the stories it lists the items planned before and asked again (S-0524): an epic not done or cancelled, or a story in the backlog or ready, that the other kinds do not list, whose last planner run has ended, and on which you have written since. You are the manifest's owner, the story's owner, or `designer`. Your entry counts on a thread on the item or on an item under it: an epic's stories and their tasks, a story's tasks. The reason names your newest such entry, such as `planned before; alex wrote on TH-0579 (S-0419) at <time>, after its planner ran until <time>`, and `--json` gives its thread as `thread`. It lists apart, under `left out`, an epic or a story whose planner runs now, or whose planner asked a question not yet answered. It also lists apart a story whose epic's planner runs now, and an epic or a story whose last planner run ended and which has not changed, and on which you have not written, since, so that a planner that could not finish is not started again until something changes. A change to a story under an epic counts as the epic's. A run that failed lists its item apart for an hour only. The list begins `to plan:`, or says `nothing to plan`. Its `--json` gives each item's `type`, `epic` or `story`. It starts nothing.

Each has a `--json` form. The dashboard reads the same answers through `flai serve` (`order.by`, `promote.candidates`), and agents through the MCP tools `order_by_policy` and `promote_candidates` ([Serving agents over MCP](#serving-agents-over-mcp)). `flai promote --drafts` and `flai plan --candidates` have no MCP tool or `flai serve` read; the orchestrator runs them in its shell. A sub-agent, the planner, and the orchestrator may run `flai order --by` without `--apply`, `flai promote --candidates` and `--drafts`, and `flai plan --candidates`, as reads.

### Story branches

```bash
flai story start S-0037        # start a ready story: move it, open its stream, prime, and read the inbox
flai stream open S-0037        # narrative, plus branch story/S-0037 in .flai-cache/worktrees/S-0037; a ready story moves to in-progress
flai stream sync S-0037        # rebase the branch onto main, then check it against the other open branches
flai stream open S-0037 --no-branch
flai task done T-0121 -m "feat: [S-0037] T-0121 the parser reads tables"   # close a task: commit, tell, sync, move, log, touches, check, inbox
```

Each story is worked on its own branch, checked out in a worktree under `.flai-cache/worktrees/`. Code, design, and docs changes land there; `wip/` is always written in the main checkout, so the board and the dashboard stay current whatever branches exist. `flai stream sync` rebases the branch onto the main branch, and is the only way a story's agent rebases it: agents never start a `git rebase` or `git merge` by hand. `flai accept` rebases, fast-forwards the branch into main, and removes the worktree and branch, a branch pushed to a remote included, whose upstream the rebase left behind. An acceptance that stopped after the fast-forward finishes when you run it again.

Run in a worktree, flai finds the main checkout from the worktree's `.git` file, and keeps `wip/` and `.flai-cache` there. When that main checkout is not there, as in an agent container started without ADR-0253's mounts of its `wip/` and `system-flow.yaml`, `flai verify`, `flai stream sync`, `flai task done`, and `flai check` refuse in one line that names it ([I-0219](../../design/issues/I-0219-flai-verify-inside-the-agent-container-takes-the-story-s-worktree-for-the-project-root-since-the-main-checkout-is-not-mounted-and-writes-a-config-under-the-container-s-home.md)). Run them on the host, or call the MCP tools `verify` and `task_done`, which run there; `flai check` has no tool of its own, and `verify` runs it. With those mounts, `flai stream sync` and `flai task done` still refuse in a story's container ([In a container](#in-a-container-the-container-harness)). Other commands work as before.

A story's agent starts a ready story with `flai story start`, which moves it to in-progress, opens its narrative and its branch in its worktree, primes it, and reads the inbox in one call ([Starting a story](#starting-a-story)). `flai stream open` on a ready story starts it the same way, short of the prime and the inbox: it moves the story to in-progress as `FLAI_AGENT`, its epic following, or refuses it with exit 4 and changes nothing when the board holds it, and says `S-0037 → in-progress` before the narrative (`--json`: `moved`). A story in any other state it opens unmoved ([ADR-0153](../../design/adrs/0153-flai-stream-open-starts-a-ready-story-as-flai-story-start-does-moving-it-to-in.md)). The dashboard's **Open the narrative** runs `flai stream open` in the main checkout through the host method `stream.open`, for a story in progress or in review only, and refuses a story in any other state. It shows on the item page of such a story whose narrative is missing, and under each refusal of a story with no worktree ([The item page](flaiover.md#the-item-page)). It works through its tasks one at a time, and keeps the branch close to main as it goes. When a task is done, it closes it with `flai task done`, from the story's worktree ([Closing a task](#closing-a-task)). That commits the task's changes on `story/S-0037`, syncs, and checks. Then it runs the tests for what the task changed with `flai test` on the paths it changed ([Run the tests for what changed](#run-the-tests-for-what-changed)), and closes any fix they need by calling `flai task done` again.

Before it moves the story to review, it commits whatever is outstanding, syncs again, and closes out. While flai serve runs, it asks flai serve for the close-out with the MCP tool `verify` or `flai verify S-0037 --job -m "<message>"`, and flai serve runs `scripts/close-out.sh S-0037 -m "<message>"` in the story's worktree as a job while the agent waits for its `verified` event ([The close-out job](#the-close-out-job), [ADR-0229](../../design/adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)). Without flai serve, the agent runs `scripts/close-out.sh S-0037 -m "<message>"` in the story's worktree itself ([ADR-0110](../../design/adrs/0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md)). The close-out runs `flai verify S-0037 --record-issues` for every check ([Verify a story before review](#verify-a-story-before-review)), so it stops at the `sync` step on a branch that does not yet contain the main branch. The close-out then syncs the branch itself: it commits what is outstanding, runs `flai stream sync S-0037`, prints `close-out: the branch is behind main; flai stream sync S-0037 (round 2 of 3)`, and verifies again within the three rounds below ([ADR-0310](../../design/adrs/0310-a-close-out-whose-first-flai-verify-stops-at-sync-syncs-and-verifies-again.md)). Once verify passes, it commits what is outstanding, checks again with `flai verify S-0037 --sync-only` that the branch contains the main branch, and checks that the worktree is clean. When that check stops at the `sync` step because the main branch moved while the tiers ran, as an acceptance moves it, the close-out runs `flai stream sync S-0037` itself and, when the sync ends clean, runs `flai verify`, the commit, and the check again, at most three rounds in all. It prints each new round as `close-out: main moved during the run; flai stream sync S-0037 (round 2 of 3)`, and the `flai verify` of that round reuses the tiers the main branch's new paths do not select ([Resuming across a clean rebase](#resuming-across-a-clean-rebase), [ADR-0156](../../design/adrs/0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md)). A sync that stops on a conflict stops the close-out at `flai stream sync`: resolve each path it lists, `git add` it, run `flai stream sync S-0037` again, and run the close-out again. So does a check that still fails after the third round.

Every run of `scripts/close-out.sh` ends with one line naming the story, the outcome, and the step it stopped at, such as `close-out: S-0037 passed every step; ready to move to review`, or `close-out: S-0037 stopped at flai verify (exit 1)` under flai verify's own last line, `verify: S-0037 stopped at markdown (exit 1)`, and the findings of the step that failed. When flai verify reused tiers, a pass or a stop at flai verify ends with the same note as verify's last line, such as `close-out: S-0037 passed every step; ready to move to review (reused 2 tiers from 2026-10-08T09:12:40Z)`. When the close-out ran more than one round, its last line names the round it ended on, such as `close-out: S-0037 passed every step in round 2 of 3; ready to move to review`. A run that stops never needs running again to learn why. A job keeps these lines in its log, and `flai verify S-0037 --last` prints the result. The agent asks for the job once, reads the result when `verified` comes, fixes what it names, commits, and asks again. Without flai serve it runs the script once, as one command without a pipe or a file, reads those lines, fixes what they name, commits, and runs it again. It never hands the run to a sub-agent. A project with no close-out script runs `flai verify S-0037` instead.

Sync never stashes, so it never has your work in hand when something goes wrong:

- **Uncommitted changes.** A worktree with uncommitted changes is refused before anything is touched. Sync names each path; commit them on the story branch (or stash them yourself) and sync again. A worktree where a rebase is already in progress is refused too, unless it is the story branch's own rebase waiting on a stop you resolved and staged (below).
- **A job of the story that runs.** While flai serve runs a close-out, a rebase and resolve, or a state job of the story in its worktree, sync is refused before anything is touched, and so is `flai task done`, before it commits ([ADR-0344](../../design/adrs/0344-flai-stream-sync-and-flai-task-done-refuse-while-another-close-out-rebase-and.md)). A rebase then would change the files the job's tiers are testing, and the run would be lost. The refusal names the job, its kind, and its log. Wait for the job's `verified` event, then sync again and ask for the close-out again. The job's own syncs are not refused. Neither is a sync beside a job whose flai serve has stopped, or one started by a flai serve older than the release that brought this refusal ([ADR-0346](../../design/adrs/0346-a-job-file-that-names-no-flai-serve-refuses-no-sync-for-the-older-flai-serve.md)).
- **Conflicts.** When the rebase stops on conflicts, it stays stopped in the worktree. Sync prints each conflicting path on a line of its own, then how to continue (in the worktree, resolve each path, `git add` it, then run `flai stream sync` again) and how to abort (`git rebase --abort`, which puts the branch back as it was before the sync). It exits non-zero; `--json` reports `ok: false` with `worktree`, `uncommitted`, `conflicts`, `rebase_in_progress`, `continue`, and `abort`. Each such stop, at sync, `flai task done`, or `flai accept`, appends a line to the conflict log, `.flai-cache/conflicts.jsonl`, which `flai stats` counts ([Flow metrics](#flow-metrics)).
- **A stop the merger takes.** While the merger can run, with the `rebase-merge` host action on and `flai serve` serving the project, a stop on conflicts goes to the merger instead, and the rebase continues once every file of its merge is approved ([When the merger has a rebase's conflicts](#when-the-merger-has-a-rebases-conflicts)).
- **A resolved stop.** Once you have resolved each path a stop lists and `git add`ed it, run `flai stream sync` again: it continues that rebase itself, rather than you running `git rebase --continue`. It settles each later stop on `summary.md`, the ADR index, an issue file, or a shared document as its own rebase does (below), and once the rebase is clean runs every step that follows one, the generated files at the head, the changelogs, the doubled imports, the fold, and the lint fix, against the commit the rebase was onto, read from git's rebase state ([ADR-0294](../../design/adrs/0294-flai-stream-sync-continues-a-rebase-whose-stop-the-agent-resolved-and-staged.md)). `--json` then says `resumed: true`. A later stop it cannot settle stops the sync as above. When main moved on while the rebase waited, the branch does not contain that yet, and the next sync takes it. A stop not yet resolved is refused, touching nothing: sync names each path still unmerged, still holding a conflict marker, or changed and not staged. So is a rebase that is not of the story's own branch, or whose rebase state lacks what it was onto; `git rebase --abort` and a fresh sync are the way back. `flai accept` still refuses a rebase in progress: it takes the branch as committed.
- **A stop with no conflict.** When git stops the rebase with no path in conflict, as when it cannot write the main checkout's `.git`, the rebase stays stopped too. Sync says `the rebase onto main stopped with no path in conflict; git said: …`, with git's own words. There is nothing to resolve: its continue step says to run `flai stream sync` again once what git said is cleared. `--json` gives git's words as `rebase_error`, and the error of `flai task done` and of the MCP tool `task_done` says them too.
- **An abort that cannot put the branch back.** Before it offers `git rebase --abort` at any stop, sync asks git to update the branch's ref to its own head, which changes nothing. When git cannot, as where the main checkout's `.git` is read-only, the abort alone would leave HEAD detached. So the abort step says to run `git rebase --abort` and then `git symbolic-ref HEAD refs/heads/story/S-0037`, with the branch left at its head, and `--json` says why in `abort_unsafe`.
- **The issue summary.** `design/issues/summary.md` is generated from the issue files, so two stories that each record or close an issue both change it. When the rebase stops with `summary.md` the only conflicting path, sync does not stop: it writes the file again from the issue files in the worktree, `git add`s it, and continues, at each stop, until the rebase finishes or stops on another path ([ADR-0098](../../design/adrs/0098-flai-stream-sync-and-flai-accept-regenerate-design-issues-summary-md-when-a.md)). The file's `updated:` line is then the time of the sync. A later commit of yours that adds an issue or ADR file replays cleanly over a file written at a stop, so once that rebase finishes, sync writes the summary and the ADR index again from the files at the branch's head and commits those that changed as `docs: [S-nnnn] write the generated files again at the branch's head`; `--json` lists them in `regenerated_at_head` ([ADR-0286](../../design/adrs/0286-a-rebase-that-wrote-a-generated-file-again-at-a-stop-writes-every-generated.md)). When other paths conflict too, sync stops and lists them all, `summary.md` among them: resolve the others, run `flai issue summary` in the worktree, `git add` the file, and continue as above. `flai accept` syncs the same way, so acceptance does not stop on it either.
- **Issue files.** Two stories can change the same issue, or open the same one twice, since `flai issue new` and `bump` look only in the story's own checkout. Sync settles both ([ADR-0126](../../design/adrs/0126-a-rebase-of-a-story-branch-merges-an-issue-file-both-sides-changed-by-its.md)). When the rebase stops on an issue file both sides changed, sync merges it: it keeps every instance from both sides, in time order, adds up the counts, averages the cost over every occurrence, and takes the later `last_reported` and `updated`. When both sides moved `first_reported`, it takes the earlier ([ADR-0336](../../design/adrs/0336-an-issue-merge-takes-the-earlier-first-reported-when-both-sides-moved-it-and.md)). It writes `summary.md` again and continues. Any other field comes from the side that changed it, and so does the rest of the body, which, when both sides changed it, is merged by sections, main's added lines first ([ADR-0356](../../design/adrs/0356-an-issue-merge-merges-the-body-before-or-after-an-issue-s-instances-by-sections.md)). When both sides changed a field differently, or the same words of the body, it merges nothing and stops as above. Once the rebase is clean, each open issue the branch added that has the same title as an open issue on the main branch is folded into that one: its instances, count, and cost move in, its own file is deleted, and sync commits the fold on the branch as `docs: [S-0037] fold I-0112 into I-0111`. A closed issue is never folded into. Sync prints a line for each issue it merged and each it folded, with the issue it went into; `--json` lists them as `merged` (the issue files) and `folded` (each `from` and `into`). `flai task done` and `flai accept` sync the same way.
- **The ADR index.** `design/adrs/README.md` is generated from the ADR files, as the issue summary is from the issue files ([Record a decision](#record-a-decision)). When the rebase stops with the index the only conflicting path, sync writes it again from the ADR files in the worktree, `git add`s it, and continues ([ADR-0228](../../design/adrs/0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md)). When the file holds a stop's markers, it renders it from the stop's three versions, so text one side changed above or below the table is kept. When other paths conflict too, sync stops and lists them all, the index among them: resolve the others, run `flai adr index` in the worktree, `git add` the file, and continue. Two stories that each supersede the same ADR still stop on that ADR's `superseded_by`. The trial merge does not count the index as a conflict. `flai task done` and `flai accept` sync the same way.
- **Shared documents.** Many stories change the markdown files inside the manifest's `claims.shared`, such as `docs/users/flai.md` or `design/system/flai-cli.md` in this repository, and the other markdown files under its design and docs folders. When the rebase stops on such a file, and on nothing sync cannot settle, sync merges it by sections and continues ([ADR-0175](../../design/adrs/0175-a-rebase-that-stops-on-a-markdown-file-inside-the-manifest-s-shared-paths.md), [ADR-0276](../../design/adrs/0276-a-rebase-that-stops-on-a-markdown-file-under-the-manifest-s-design-or-docs.md)). The issue files and the generated files keep their own steps, above. A section only one side changed takes that side's text. A section both sides added appears twice, main's first. A section both changed keeps both changes when they touch different lines, and lines both inserted at one place come main's first, then yours. `updated` in the front matter takes the later date, and a block scalar both changed under the same key line, such as a role file's `start: |` prompt, is merged by its lines as a section's are ([ADR-0333](../../design/adrs/0333-a-section-merge-merges-a-front-matter-block-scalar-both-sides-change-by-its.md)). Where both changed the same lines of prose or list items, such as one paragraph, sync merges those lines by their sentences and keeps both changes when they touch different sentences ([ADR-0287](../../design/adrs/0287-a-section-merge-merges-a-paragraph-both-sides-change-by-its-sentences-keeping.md)). Where that leaves them unsettled, or where both changed one table row, it merges those lines by their words and keeps both changes when they touch different words ([ADR-0314](../../design/adrs/0314-a-section-merge-merges-a-line-both-sides-change-by-its-words-keeping-both.md)). When both sides changed or removed the same word, inserted words at the same point, or changed the same heading or line in a fenced code block, one side removed a section the other changed, or both changed another front matter key differently, it merges nothing and stops as above. A file that is not markdown is never merged by sections, and neither is markdown under the wip folder. Markdown in a sub-project or at the root is merged by sections only when both main's and your version carry `title`, `updated`, and `status` in their front matter, as the template's copies of the conventions do. A stop on a `.go` file is merged by its top-level declarations instead, when each side only adds whole declarations: its package clause and imports unchanged, and the declarations both sides started from unchanged and in order ([ADR-0326](../../design/adrs/0326-a-rebase-that-stops-on-a-go-file-merges-it-by-top-level-declarations-when-each.md)). Sync keeps those declarations and, at each place, main's additions first, then yours, and an addition both made the same once. It merges nothing and stops when a side changed the imports or changed, moved, or removed a declaration, when both added a declaration of one name, when a version or the result does not parse, when a comment or other text sits between declarations, or when the result is not gofmt-clean. The trial merge still counts these files as a conflict, since a section merge or a Go merge can fail. `flai task done` and `flai accept` sync the same way, and so does the merge queue's batch ([The batch](#the-batch)).
- **Changelogs.** `CHANGELOG.md` merges by union, which keeps both sides' lines and never stops ([git.md](../../design/conventions/git.md)). Across a release, union alone brings the old `## Unreleased` heading back with the lines the release moved, or puts your line inside the version's section. So once the rebase is clean, sync writes each `CHANGELOG.md` the branch changed as main has it, with the lines the branch added under main's top `## Unreleased`, and commits that on the branch as `docs: [S-0037] put the changelog lines under ## Unreleased` ([ADR-0257](../../design/adrs/0257-a-rebase-of-a-story-branch-puts-the-branch-s-own-changelog-lines-back-under-the.md)). The branch's lines are those it added since its old merge base with main, less blank lines, headings, and lines main's top `## Unreleased` already has. A released line is never changed by a story. Sync prints a line for each changelog it put back, and `--json` lists them as `changelogs`. `flai task done` and `flai accept` sync the same way, and so does the merge queue's batch ([The batch](#the-batch)).
- **Doubled imports.** When main and your branch both added the same import to a file on different lines, the rebase is clean and the file imports it twice. So once the rebase is clean, sync takes your branch's copy out, keeps main's where main has it, and commits that on the branch as `fix: [S-0037] take out the import main added too` ([ADR-0437](../../design/adrs/0437-after-a-clean-rebase-flai-takes-out-the-branch-s-copy-of-an-import-that-main.md)). It does so in `.ts`, `.js`, and `.svelte` files, for an import each side added once, with the same text, in the same `<script>`. Two imports of one module with different text are still yours to merge. An import stays twice, with a warning, when sync cannot read the file's script, or when your branch's copy shares its line with other text or stands under a comment of its own. Sync prints a line for each file it changed, and `--json` lists them as `imports`. `flai task done` and `flai accept` sync the same way, and so does the merge queue's batch ([The batch](#the-batch)).
- **The lint fix.** Once the rebase is clean, sync runs each test tier's `fix_command` over every file the branch changes against main (S-0367, [ADR-0139](../../design/adrs/0139-a-test-tier-s-fix-command-rewrites-the-files-a-story-changes-before-flai-task.md)). This repository's `markdown` tier runs `scripts/lint-md.sh --fix` there, so a bad line main brought into a file you changed is fixed too. Sync commits what it rewrote on the branch as `chore: [S-0037] fix the lint of the files the branch changes, after the sync`, and `--json` lists the files as `fixed`. A fix that fails is a warning: the sync stands, and the tier's own check still reports what is left. `flai task done` and `flai accept` sync the same way.
- **The install.** After the lint fix and before the trial merge, sync brings the worktree's dependencies up to date when the rebase brought in a change to them ([ADR-0354](../../design/adrs/0354-flai-stream-sync-and-flai-task-done-s-sync-run-a-sub-project-s-install-command.md)). It runs the `install` command of each sub-project whose `install.paths` match a path main brought in, the paths between the branch's old merge base with main and the commit the rebase was onto ([Accept and release](#accept-and-release)). Each runs once, in the order of `projects`, in its folder under the worktree, as the manifest in the rebased worktree has it, with its output on standard error. A rebase that brings in none of those paths runs nothing, and so does a project with no `install`. An install that fails, or cannot start, is a warning: the sync stands, and sync prints the command to run by hand and the folder to run it in. `--json` lists each run in `installs`, with `project`, `command`, `ok`, and `error`. `flai task done` syncs the same way, and so do the close-out and the rebase and resolve job, which run `flai stream sync`. `flai accept`'s own rebase and the merge queue's batch run no install in the worktree: the acceptance installs in the main checkout.

```text
story/S-0037 was not synced: the rebase onto main stopped on conflicts in 2 paths:
  flai/cmd/edit.go
  docs/users/flai.md
To continue: in .flai-cache/worktrees/S-0037, resolve each conflicting path, git add it, then run flai stream sync S-0037 again
To abort: in .flai-cache/worktrees/S-0037, run git rebase --abort, which puts story/S-0037 back as it was before the sync
```

A story begun on another host reaches your clone with its narrative and tasks, but not its branch or worktree. `flai stream open` on it keeps the narrative and records your host, agent, and session in it. It then checks out `story/<id>`: your clone's branch if you have one, otherwise the remote's, fetched from `origin`, otherwise a new branch from main. It says which (`reopened wip/agents/S-0037.md`, `branch story/S-0037 (fetched from origin) checked out at …`). Only what the other host pushed comes with it. A story that already has its worktree here is refused, as before.

After a clean rebase, sync checks the branch against the other stories in progress or in review, so that two stories that change the same lines find out while both are still open, not when the second is accepted:

```text
story/S-0131 is rebased onto main
story/S-0131 conflicts with story/S-0130 (in progress) in flai/cmd/edit.go; see MS-0007
story/S-0131 merges cleanly with story/S-0129 (in review)
story/S-0131 changed 1 path outside S-0131's touches: flai/internal/threads/threads.go
widen them so that stories that overlap wait: flai touches S-0131 --add flai/internal/threads/threads.go
```

- **Conflicts.** Sync merges the two branches in git's object store only (`git merge-tree --write-tree`, git 2.38 or newer; an older git skips it with a warning), so nothing changes in either worktree. A trial merge that does not run to its end, as when git cannot write a temporary file, does not read clean; sync says `the trial merge with the other open story branches did not run to its end: …; a conflict with a branch it did not merge goes unfound until a sync runs it`. It reports only the conflicting paths both stories changed since they left main. A branch that has not synced for a while still has main's older files, so a plain merge of the two would also stop where main has since changed what that story changed. That conflict is with main, not between the two stories, and the story behind settles it when it next rebases. It leaves the generated files, `design/issues/summary.md` and the ADR index, out of a pair's conflicts, since sync and acceptance regenerate them, and the issue files both stories changed, since sync and acceptance merge them, so a pair whose only conflicts are those files is reported clean and gets no message. For each pair that conflicts, flai tells the two stories in their conversation, not on a thread (S-0332, [ADR-0121](../../design/adrs/0121-flai-tells-two-stories-of-a-trial-merge-conflict-or-a-grown-overlap-with-a.md)): a message from the story that synced to the other, by `flai`, `about` the conflicting paths, naming both branches and the paths, on the pair's open conversation or a new one ([Messages between stories](#messages-between-stories)). Sync names the conversation (`see MS-0007`). It shows under `messages` in both stories' agents' MCP `inbox`, not in the designer's inbox. The two agents settle it there: one narrows its change, or leaves the paths to the other until it is accepted. They ask you with `flai message escalate` only when they do not agree. A later sync with the same paths adds nothing, and new paths add a message. Each message sent or changed appends a line to the conflict log too, as a conflict found early ([Flow metrics](#flow-metrics)). A sync that finds the two merging cleanly, or the other story no longer open, closes the conversation. A conflict thread an older flai opened is only resolved, the same way, and sync then ends the clean pair's line with `; resolved TH-0024`.
- **Outside the touches.** Sync lists the files the branch changed since main that the story's claim does not cover: its touches, each folder among them narrowed to the files its tasks name inside it, and its open tasks' touches (see [Touches](#touches)). It prints the `flai touches --add` command that widens them, adding those paths and keeping the rest; when a task changed a file it did not name, widen that task's touches. `flai task done` adds the paths its own commit changed for you, those the branch still changes against main ([Closing a task](#closing-a-task)). Touches that are too narrow let a story that overlaps start beside it.
- **Lines main added.** Sync does not check whether the rebased branch removes lines main added since the branch left it. What the rebased branch holds is what is accepted (S-0868, [ADR-0339](../../design/adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md)). To see whether a story keeps what main added, read its diff against main.
- None of these checks fails the sync. `--json` adds `branches` (each with `story`, `status`, `branch`, `clean`, `conflicts`, `conversation` on a pair that conflicts, and `thread` only when sync resolved an old conflict thread), `outside_touches`, `trial_merge_skipped` when git is too old, and `trial_merge_failed`, with why, when the trial merge did not run to its end.

#### When the merger has a rebase's conflicts

With the `rebase-merge` host action on and `flai serve` serving the project, a rebase that stops on conflicts sync cannot settle goes to the merger, not to you ([ADR-0400](../../design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md), [The rebase-merge host action](../operators/index.md#the-rebase-merge-host-action-the-merger-on-a-storys-rebase-s-1027)). Sync records the stop as the story's rebase merge and leaves the rebase waiting in the worktree, and `flai serve` starts the merger to settle the conflicting paths there. Sync says so:

```text
story/S-0037 was not synced: the rebase onto main stopped on conflicts in 1 path, which the merger has:
  flai/cmd/edit.go
The merger has it: S-0037's rebase merge, round 1, 1 of 1 files wait: flai/cmd/edit.go; flai upgrade status --story S-0037 shows them
To continue: the merger settles the conflicts in .flai-cache/worktrees/S-0037 and records each block with flai upgrade resolve --story S-0037, and the operator settles a block it leaves open with flai upgrade block --story S-0037; flai upgrade status --story S-0037 shows what waits; once every file is approved, flai stages them, and flai stream sync S-0037 continues the rebase; until then leave the conflicting paths alone and do not stage them
To abort: in .flai-cache/worktrees/S-0037, run git rebase --abort, which puts story/S-0037 back as it was before the sync
```

- **While it waits.** Leave the conflicting paths alone, and do not stage them. A file is approved as soon as none of its blocks is open, so a file the merger settles whole needs no one, and the operator settles a block it leaves open ([A story's rebase merge](#a-storys-rebase-merge)). `flai upgrade status --story S-0037` shows each file and what waits. Sync run meanwhile refuses, touching nothing, and names the files not yet approved.
- **How the rebase resumes.** Once every file is approved, flai stages them in the worktree. Run `flai stream sync S-0037` again: it continues the rebase as it continues a stop you resolved and staged, and prints `story/S-0037 is rebased onto main: the sync continued the rebase whose rebase merge was approved, and finished the merge (ADR-0400)`. A later stop it cannot settle goes to the merger again, as the merge's next round. Then close out again.
- **Giving it up.** `git rebase --abort` in the worktree still puts the branch back. The next sync finds no rebase waiting, finishes the merge as aborted, and rebases afresh. A sync that finds the merge waiting while the merger can no longer run, because `flai serve` stopped or the host action was turned off, says so, with `merger_off` in `--json`, and names this way back: after the abort, the fresh rebase's stop is yours while the merger cannot run. For a story in review nobody needs to do this: `flai serve` hands the merge to the story's agent ([Accept and release](#accept-and-release)).
- **`--json`.** The result carries `merge`, with `story`, `round`, `recorded` (false when the sync found the merge open rather than recorded it), `files`, `pending`, and `status`, the command that shows it; and `merge_finished`, `completed` or `aborted`, on the sync that finished it.
- **When the merger cannot take it.** With no `flai serve` for the project, the action off, or the merger's agent disabled (`roles.merger.agent`), the stop is yours as above, and sync adds the line `The merger does not have it: <why>`, which ends with what turns it on; `--json` gives it as `merger_off`.

`flai task done`'s sync and the MCP tool `task_done` hand a stop to the merger the same way: their sync step stops with the merger's line and what waits, and while the merge is open the commit step commits nothing. When the close-out's sync stops, its last line names the merger's state. While the merger has the conflicts, it repeats the merger's line and says to leave the conflicting paths alone, and once every file is approved to run `flai stream sync S-0037`, which continues the rebase, and the close-out again. While the merger cannot take them, it says how to resolve them, as before, and adds `(the merger does not have them: <why>)`.

#### Starting a story

```bash
flai story start S-0037
flai story start S-0037 --budget 120KB
flai story start S-0037 --json
```

`flai story start` starts a ready story in one call (S-0274). It replaces the four calls an agent made at the start of a story: `flai move S-0037 in-progress`, `flai stream open S-0037`, `flai prime --story S-0037`, and the MCP tool `inbox`. It runs these steps, in this order:

1. **Move.** The story to `in-progress`, under `flai move`'s rules. Its epic moves to in-progress with it when this is the epic's first started story. A warning, such as a WIP limit passed, is printed and the move goes on.
2. **Stream.** The story's narrative is opened, or taken up when it was begun before. In a git repository, `story/S-0037` is checked out in its worktree under `.flai-cache/worktrees/S-0037`, as `flai stream open` does ([Story branches](#story-branches)).
3. **Prime.** The story's context pack, fitted to `--budget`, as `flai prime --story` prints it ([Prime a session](#prime-a-session)).
4. **Inbox.** The agent's inbox, as the MCP tool `inbox` answers it, save that it lists only the open threads on the story and its tasks, and `awaiting_you` counts those ([ADR-0179](../../design/adrs/0179-task-done-and-story-start-carry-an-inbox-that-lists-the-story-s-threads-and.md)). The others awaiting the agent, those on other items it takes part in, are counted in `threads_omitted`; the threads awaiting the operator are neither listed nor counted ([ADR-0181](../../design/adrs/0181-a-thread-awaits-an-agent-only-when-the-agent-takes-part-in-it-or-it-is-on-the.md)), and the MCP tool `inbox` or `flai thread list` lists them. The text form says so in a line such as `inbox: 32 threads on other items: flai thread list lists them`.

It refuses, and changes nothing, when the story cannot start:

| Refused | What to do |
|---------|------------|
| Not a story | Give the ID of a ready story. |
| In progress already | Take it up with `flai stream open` and `flai prime --story`. Over MCP, another agent pulled it first: call `wait_for_work` again. |
| Not ready | Pull the first ready story the inbox lists. |
| Held: its touches overlap a story in progress and a trial merge of that story's branch at its base conflicts or cannot run, or it names in `after` a story not done | Pull the first ready story the inbox lists that is not held ([Touches](#touches), [Waiting for another story](#waiting-for-another-story)). |

The agent is `FLAI_AGENT` and the session `FLAI_SESSION`. The output is the move, the narrative, the branch and its worktree, the pack, and then the inbox. `--json` prints one object with `story` (`id`, `title`, `status`, `warnings`), `followed` (the epic that moved with it, or null), `worktree`, `branch`, `from` (where the branch came from: `local`, the remote's name, or `main`), `pack`, and `inbox`. The three git keys are empty when the project is not a git repository. The object is at most 40,000 bytes of JSON, measured as `--json` prints it, fitted as the MCP tool's answer is, below. A refusal with `--json` prints `{"refused": {...}}` with `story`, `status`, `hold`, and `reason`.

The exit status is 0 when the story started, 4 when it was refused, and 1 when the start could not run. It is 3 when the story moved to in-progress and a later step failed: what ran is printed, and the error names the command that finishes the step, such as `flai prime --story S-0037`. The story stays in progress.

A host crash during a start can leave the story in progress with an empty narrative, a `story/S-0037` that names no commit, and a worktree folder git no longer knows, its files all empty (S-0375). Finish the start with `flai stream open S-0037`. It writes an empty narrative afresh from the template, removes the broken branch, which git itself refuses to, and makes the branch and the worktree again. A narrative with any content is kept. When the branch holds commits and the folder holds a file with content, the folder may hold work, and flai refuses, naming it: check that it holds nothing you need, remove it with `rm -rf .flai-cache/worktrees/S-0037`, and run `flai stream open S-0037` again ([design](../../design/system/flai-cli.md#commands)). On the dashboard, **Open the narrative** runs the same command: the item page of a story whose narrative is missing draws it, and so does each refusal of a story with no worktree.

Over MCP the same call is the tool `story_start`, with `story` and `budget`. It answers the keys `--json` prints, kept to 40,000 bytes ([Reading the pack in parts](#reading-the-pack-in-parts)). `pack` is part 1 of the pack when the answer fits with it; the inbox's oldest changes are left out to make it fit, counted in `changes_omitted`. When part 1 does not fit even then, `pack` is only the pack's header, with `parts`: read every part with `prime`. When the answer is still over, each listed thread's last entry and pending recommendation is shortened to 500 bytes with an ellipsis, counted in `entries_shortened`: read them whole with `thread_get`. A refusal and a failed step are tool errors. A dashboard asks for it through the host method `story.start`, with `story` and `budget`, which runs `flai story start --json`. A refusal is its refused error, with the refusal as data. A failed step is an error in flai's words, with what the steps before it did as data.

#### Closing a task

```bash
flai task done T-0121 -m "feat: [S-0037] T-0121 the parser reads tables"
flai task done T-0121 -m "fix: [S-0037] what the tests found" --log "fixed the empty table case"
flai task done T-0121 -m "docs: [S-0037] the guide" --json
```

`flai task done` closes a task in one call (S-0269, [ADR-0107](../../design/adrs/0107-flai-task-done-closes-a-task-in-one-call-commit-sync-move-log-widen-touches.md)). It finds the task's story and works in the story's worktree. It refuses the close, changing nothing, while the running flai is older than the newest flai release in the project's history and that release changed how a task closes (S-0445, [ADR-0180](../../design/adrs/0180-flai-task-done-refuses-an-older-flai-only-when-the-newest-flai-release-raised.md)). A release changes it when it raises the task-done rules number, which `flai version --json` prints as `task_done_rules`, or the major version. A release from before that number keeps the older rule: a minor or major version behind refuses (S-0363, [ADR-0142](../../design/adrs/0142-flai-task-done-refuses-to-close-a-task-while-the-running-flai-s-major-or-minor.md)). The refusal names both versions, both numbers when the rules were raised, and the upgrade command: `flai host upgrade`, or `flai self-upgrade` where no flai host runs. A story's agent asks the operator on a thread to upgrade. A patch or minor release that keeps the number closes the task, and the inbox warns with `flai_outdated`. It runs these steps, in this order:

1. **Commit.** The paths changed in the worktree that are the task's own, committed with the message `-m` gives (S-0322, [ADR-0128](../../design/adrs/0128-flai-task-done-commits-the-paths-the-closing-task-covers-and-those-no-other.md)). A task's own paths are those its `touches` cover, and the changed paths that no other open task of the story covers, so a file the task added without naming it goes with it. An open task is one not `done` or `cancelled`. A path that both the task and another open task cover goes with the task that closes first. A path that only another open task covers is left uncommitted, for that task's close, and the answer lists it. So the tasks of one layer, worked together in one worktree, close apart, each with its own commit. `-m` is needed only when there is something to commit. Nothing to commit is not a failure: there is no commit, and the run goes on. Before it commits, it runs each test tier's `fix_command` over the paths it is about to commit, so the commit holds them fixed (S-0367, [ADR-0139](../../design/adrs/0139-a-test-tier-s-fix-command-rewrites-the-files-a-story-changes-before-flai-task.md)). A fix that fails is a warning, and the commit goes on.
2. **Tell.** A message to each other story in progress or in review whose claim covers a path the commit changed, the shared paths included (S-0333), which the notice at acceptance leaves out ([Shared paths](#shared-paths)). A story with no touches is told of every path. The message comes from the task's story, on the conversation open between the two stories or a new one, `about` those paths ([Messages between stories](#messages-between-stories)). It names the task and its title, the commit's short hash, the story branch, the commit's subject, and the paths, and says the change reaches main when your story is accepted and `git show <hash>` shows it until then. A commit that changes nothing another open story claims sends nothing, and neither does one that changes only the paths sync regenerates, such as `design/issues/summary.md` (S-0372), or only issue files under the design folder's `issues` folder, as recording or bumping an issue does ([ADR-0334](../../design/adrs/0334-flai-adds-a-built-in-shared-set-the-design-folder-s-issues-folder-and-the-adr.md)). A message that cannot be written is logged as a warning, and the run goes on.
3. **Sync.** `flai stream sync` for the story: the rebase onto main, the check against the other open branches, and the paths outside the story's touches, as above. Sync refuses a worktree with uncommitted changes. When those changes are only the paths left for other tasks, the refusal does not stop the run, and the close that leaves none syncs the branch.
4. **Move.** The task to `done`, under `flai move`'s rules, with any story or epic that moves with it. A task already done is not moved again, so the call can be repeated after a stop.
5. **Log.** An entry in the story's narrative: `--log` when given, or else the message's subject line, or else `Closed T-0121: <title>` when there is no message.
6. **Touches.** The paths the commit changed that the task's touches, or the story's, do not cover are added to each, as `flai touches --add` adds them ([Touches](#touches)). A path left is never added. Since S-0370, only the committed paths the story's branch still changes against main are added ([ADR-0144](../../design/adrs/0144-flai-task-done-widens-touches-only-with-the-committed-paths-the-story-s-branch.md)): after the sync, it reads them with `git diff --name-only --no-renames <main>...HEAD` in the worktree. A file the commit put back to main's version is not added, and the step prints `touches: not added, unchanged against main: <paths>`. A diff that cannot be read stops the run. Since S-0674 the step also narrows, with a commit or without ([ADR-0284](../../design/adrs/0284-the-touches-drift-leaves-out-the-folders-flai-writes-wip-and-the-design-folder.md)): each of the task's touches that names a file the branch does not change against main, nor holds a file it changes, is removed from the task's touches, and from the story's when the story names it and no other open task does. A sub-project's name or tag, a folder in the worktree, and a path under `wip/` are kept. The step prints `touches: removed from T-nnnn, not changed by the branch: <paths>` and `touches: removed from S-nnnn, no other open task names them: <paths>`, and `--json` lists them as `touches.narrowed` with `task` and `story`. A story touch the closing task did not name is left alone.
7. **Check.** `flai check --strict` scoped to the story, as the close-out scopes it ([Check the repository](#check-the-repository)). A finding in the story stops the run; a finding outside it is a note. Since S-0495, when the worktree's manifest names `flai.command` ([Project manifest](../operators/settings.md#project-manifest)), the flai the tree builds runs the check: `<command> check --strict --story <S-nnnn> --json` in the worktree, passing on exit 0 ([ADR-0201](../../design/adrs/0201-when-the-manifest-names-flai-command-task-done-s-check-step-runs-that-command-s.md)). So a branch that widens a format the check reads is checked by its own rules, not by an installed flai that does not know them yet.
8. **Inbox.** The agent's inbox, as the MCP tool `inbox` answers it, but listing only the open threads on the story and its tasks, as `flai story start` reads it ([Starting a story](#starting-a-story)). The others are counted in `inbox.threads_omitted`, and the MCP tool `inbox` or `flai thread list` lists them. When you are the story's agent, it also lists in `inbox.answered` each thread you opened on the story that is answered and not resolved, as the MCP tool `inbox` does ([Serving agents over MCP](#serving-agents-over-mcp)), and prints a line for each, such as `inbox: TH-0001 is answered by alex at <time>: once you have carried the answer out, resolve it with thread_resolve and a reason naming the answer and what you did; the move to review resolves it otherwise`.

The agent is `FLAI_AGENT` and the session `FLAI_SESSION`. The first step that fails stops the run, and the steps after it are not done. It prints a line for each step that ran, with the paths left for other tasks and `told: S-0040 (MS-0007) of <paths>` for each story told, then the inbox. `--json` prints the result instead: `commit`, `left` (the paths left for other open tasks), `told` (each story told, with `story`, `title`, `paths`, and `conversation`), `sync`, `move`, `log`, `touches` (the paths added, and in `unchanged` those left out as unchanged against main), `check` (every finding in the story, and the first 10 notes outside it, the rest counted in `notes_omitted`; `flai check --story` lists them all, [ADR-0198](../../design/adrs/0198-task-done-s-answer-lists-at-most-ten-of-the-check-s-notes-outside-the-story-and.md); and `checked_by` when the tree's flai checked, naming the command and the version it prints, such as `scripts/flai.sh (flai 1.70.0)`), `inbox`, and `stopped`, the step it stopped at, empty when every step ran. The result is at most 40,000 bytes of JSON, measured as `--json` prints it ([ADR-0179](../../design/adrs/0179-task-done-and-story-start-carry-an-inbox-that-lists-the-story-s-threads-and.md)): the inbox's oldest changes are left out first, counted in `changes_omitted`, and then each listed thread's last entry and pending recommendation is shortened to 500 bytes with an ellipsis, counted in `entries_shortened`; `flai thread show` or the MCP tool `thread_get` reads them whole. `inbox.answered` is never cut. The exit status is 0 when every step ran, 3 when the sync stopped the run, 4 when the check did, and 1 when another step did or the run could not start.

- **A stopped sync.** The commit is made, and the rebase stays stopped in the worktree. Resolve each path it lists there, `git add` it, and call `flai task done` again: the commit step commits nothing while the rebase waits, and the sync step continues the resolved rebase, as `flai stream sync` run again does ([Story branches](#story-branches)). `git rebase --abort` undoes the rebase instead. While a path is still unresolved or unstaged, the sync refuses and names it.
- **A stop the merger has.** While the merger can run, the sync step hands a stop it cannot settle to the merger, and the commit step commits nothing while the merge is open. Leave the conflicting paths alone, and call `flai task done` again once every file is approved, which continues the rebase ([When the merger has a rebase's conflicts](#when-the-merger-has-a-rebases-conflicts)).
- **A failed check.** The task is already done and logged. Fix what the check found and call `flai task done` again: it commits the fix, syncs, and checks, and does not move the task again. Where the manifest names `flai.command`, a tree whose flai does not build, or that prints no check result, stops the check the same way, with the command's output in the error.

Running the task's tests with `flai test`, fixing what they find, and ticking criteria with `flai criteria tick` stay the agent's ([Ticking acceptance criteria](#ticking-acceptance-criteria)). A story or an epic is refused: a story goes to review with `flai move S-0037 review` after its close-out, and an epic follows its stories.

Over MCP the same call is the tool `task_done`, with `task`, `message`, and `log`. It answers what `--json` prints; a stop is an answer, not a tool error. A story's MCP server keeps the flai it started with until its session ends, so after the host is upgraded it can still be behind (S-0390, [ADR-0160](../../design/adrs/0160-an-outdated-mcp-server-s-task-done-closes-the-task-with-the-installed-flai-once.md)). Where the refusal above would stop it, `task_done` closes the task with the flai installed at the server's own path, once that flai has caught up: its `task_done_rules` and major version are not below the release's, or, when either has no number, its major and minor versions are not (ADR-0180). It runs `flai task done --json` there and answers its result, a stop included, with `closed_by` naming that flai, such as `flai 1.50.1 at /home/u/.flai/bin/flai`. When the installed flai is behind too, or its version cannot be read, `task_done` refuses as above, changing nothing, names the installed flai's version or why it could not be read, and says to call `task_done` again once the host is upgraded. In a project whose manifest names `flai.command`, `task_done` checks with the flai the tree builds, as the check step above says, whichever flai serves it, and `check.checked_by` names that flai. A dashboard asks for it through the host method `task.done`, with `id`, `message`, and `log`, which runs `flai task done --json`. Both need `message` only when there is something to commit, and `task.done` passes it on only when it is given. A stop at the sync is its conflict error, a stop at the check its refused error, and a stop at another step an error in flai's words, each with the result as data.

#### Relative worktree links (opt-in)

`worktrees.relative_paths` is off by default, and flai never turns it on for you, whatever git you have. Set it when you move the clone around or share it between machines; the dashboard, which once needed it for clones it could not mount at their own path, no longer mounts anything. With it on and git 2.48 or newer, `flai stream open` creates the worktree with `git worktree add --relative-paths`, so the links work wherever the repository lies. With it on and an older git, flai warns, naming your git version and the setting, and creates an ordinary worktree.

Turning it on changes the clone, not just the worktree: the first relative worktree sets `extensions.relativeWorktrees` in `.git/config`, and any git older than 2.48 then refuses the whole repository with `unknown repository extension found: relativeworktrees`. That includes other tools on your machine that bundle their own git. `flai check` warns with `git.relative-worktrees` when it finds the extension and an older git on your `PATH`.

To go back, with git 2.48 or newer:

```bash
git worktree repair --no-relative-paths .flai-cache/worktrees/S-0001   # once per worktree; the path is required
git config --unset extensions.relativeWorktrees
flai config set worktrees.relative_paths false
```

With only an older git: delete the `relativeWorktrees = true` line from `.git/config`, then run `git worktree repair .flai-cache/worktrees/S-0001` for each worktree before anything prunes them, and set the key to false.

### Touches

```bash
flai story new --epic E-0006 "Title" --touches flaiover/src/lib,docs/users
flai touches T-0121 flai/internal/workitem          # replace the list with these
flai touches T-0121 --add docs/users/flai.md       # add to the list
flai touches T-0121 --remove flai/internal/workitem   # take out of the list
flai touches T-0121 --clear
```

`touches` is the list of paths or components a story or task is changing. Paths given to `flai touches` alone replace the list, so name every one it keeps; `--add` adds the paths given and keeps the rest, and `--remove` takes them out and keeps the rest, refusing one the item does not touch. `flai edit --touches` and MCP's `item_edit` replace the list too. Write each path from the repository's root; one that starts with a dot, such as `.claude/agents` or `.github/workflows`, is taken like any other. flai drops a trailing slash and a repeat, and refuses an entry with a comma, a leading dash, a leading slash, a `..` segment, or a control character, writing nothing, whichever way you set it: `flai touches`, `--touches` on `new` and `flai edit`, MCP's `item_new` and `item_edit`, or the dashboard. `flai check` warns (`wip.overlap`) when the claims of two stories in progress, worked out as below, cover the same path outside the [shared paths](#shared-paths), once for each pair of stories, the board prints it under each card, and the dashboard shows a "being worked on" notice on those documents.

It is also a claim that decides what starts ([ADR-0046](../../design/adrs/0046-a-ready-story-whose-claim-overlaps-an-open-story-s-is-held-yellow-and-with-its.md), refined by [ADR-0096](../../design/adrs/0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md)). A sub-project's name or tag (`cli`, `flai`) means its path. A story's claim is worked out from its touches and its tasks':

- A story touch that is a folder holding touches of the story's tasks is replaced by those touches. Done tasks count, because the branch changed their files; cancelled tasks do not. So `flai/internal/mcpserver` on the story narrows to `flai/internal/mcpserver/permission.go` once a task names that file.
- A story touch that no task names inside stays whole.
- A touch of an open task outside every story touch is added.

A ready story's claim *overlaps* the claim of a story in progress when they name the same path, or one inside the other (`flai/cmd` and `flai/cmd/serve`, not `flai` and `flaiover`). An overlap that lies wholly inside a shared path does not hold ([Shared paths](#shared-paths)), nor one inside a path the holding story's agent shared with the held story ([Asked about a hold](#asked-about-a-hold)). A story in review holds nothing: its branch is finished and synced, and when it is accepted, the notice tells each overlapping story what changed. A story with no touches may change anything, so it is held while any story is in progress, and while it is in progress itself it holds every ready story. Declare touches when you create a story, a file where you can name one and a folder only where files no task can name yet may be added; the agent that pulls it may widen them, or narrow a folder to the files its tasks name. `flai touches` leaves an edit notice when it changes them, as `flai edit` does, so agents connected over MCP hear of it and `flai serve` may plan the story again ([Running the planner](#running-the-planner)).

An overlap with a story in progress holds the ready story only when the two changes would conflict (S-0551, [ADR-0230](../../design/adrs/0230-a-ready-story-whose-claim-overlaps-a-story-in-progress-is-held-only-when-a.md)). For each overlap left once the shared paths and the shares are taken out, flai trial-merges the in-progress story's branch at the ready story's base with `git merge-tree --write-tree`, which changes no worktree. The base is the ready story's own branch when it has one, as a story sent back has, and the main branch otherwise. The generated and merged files that sync settles itself, such as `design/issues/summary.md`, the issue files, and the ADR index, are left out of the conflicts, as at sync ([Story branches](#story-branches)).

- **Clean.** The overlap holds nothing, and the story can start beside the one in progress.
- **A conflict.** The story is held (`overlap`), and the reason names the conflicting paths: `…, and a trial merge of story/S-0128 at S-0130's base conflicts in flai/cmd/serve/board.go`.
- **No trial.** When the trial cannot run, the story is held as the overlap alone holds it, and the reason says why: `…; the trial merge could not run: S-0128 has no branch story/S-0128 yet to trial-merge at S-0130's base`, or a git older than 2.38. A story `flai serve` started in the same look has no branch yet, so one look never starts two stories that overlap.
- **No git.** Outside a git checkout no story has a branch, there is no trial, and an overlap holds as it did before S-0551.

`flai serve`'s start, restart, and journal, `wait_for_work`, `flai story start` and `story_start`, `flai board`, `inbox`, and `flai promote --candidates` all judge an overlap this way, so they agree. A clean trial says only that the in-progress story's change lands cleanly on the ready story's base. Where the two stories' own changes meet later, the trial merge at sync, the message at a task's close, and the notice at acceptance tell them, as before.

Since S-0468 ([ADR-0188](../../design/adrs/0188-a-task-takes-no-folder-touch-the-planner-s-folder-touch-on-a-story-needs-the.md)) flai holds a task to files. An entry is a folder touch when, read as a path, it names a folder of the repository that holds at least one file. A path not in the tree is a file to be made, and a folder wholly inside the [shared paths](#shared-paths) does not count. A task takes no folder touch: `flai task new --touches`, `flai edit --touches`, `flai touches`, and MCP's `item_new` and `item_edit` refuse one that the write adds, and write nothing:

```text
T-0012's touch flai/cmd is a folder holding 42 files: a task takes no folder touch (ADR-0188); name the files the task changes, or leave the folder to the story's touches with a ### Planning note
```

A folder the task already had stays, and `flai task done` still widens a task's touches with the files its commit changed. The planner's folder touch on a story, written under `FLAI_ROLE=plan` or by an author named `planner-…`, is refused the same way, through `flai edit --touches`, `flai touches`, `item_new`, and `item_edit`, unless the story's Notes name the folder under `### Planning`:

```text
S-0001's touch flai/cmd is a folder holding 2 files: the planner's folder touch on a story needs the story's Planning note to name it (ADR-0188); name the files the story changes, or name flai/cmd under ### Planning in the story's Notes with why files may be added there
```

The note is read as the body will be after the write, so one `item_edit` may carry the note and the touch. Your folder touches on a story, and the story's agent's, are not refused. `flai check` warns with `touches.folder` on a story in progress whose claim still keeps a folder ([Check the repository](#check-the-repository)).

A claim grows after its story starts, as its tasks are written. When `flai task new`, `flai edit --touches`, `flai touches`, or MCP's `item_new` and `item_edit` add paths to the claim of a story in progress that another story in progress claims, flai says so (S-0244): `overlaps S-0198 <title> (in progress) on docs/users/flai.md: both stories are told, and its agent is messaged in the two stories' conversation: agree there who changes them first`. Since S-0332 ([ADR-0121](../../design/adrs/0121-flai-tells-two-stories-of-a-trial-merge-conflict-or-a-grown-overlap-with-a.md)) the story whose claim grew messages the other, by the writer, `about` the paths gained, in the pair's open conversation or a new one, asking which of the two changes them first. Agree there with `flai message reply` before you change them ([Messages between stories](#messages-between-stories)). `--json` and the MCP result list them in `overlaps`, and both stories' agents are told as an `overlapped` change. An overlap inside the shared paths is not told. The write stands, and `flai check` still only warns.

A held story is not started by `flai serve` and not offered by `wait_for_work`. The next ready story that is not held goes ahead of it, and it keeps its place and goes first once it is clear. The board says why:

```text
ready
  S-0130 Serve the board faster                         feature          2m HELD
         touches flai/cmd/serve
         held (overlap): touches flai/cmd/serve, inside flai/cmd which S-0128 (in progress) touches, and a trial merge of story/S-0128 at S-0130's base conflicts in flai/cmd/serve/board.go; starts when S-0128 moves to review, is cancelled, or is sent back
```

A hold on overlap is judged afresh at each reading of the board, so once the holding story's branch moves and its trial comes out clean, the story is no longer held, and `flai serve` starts it at its next look.

A hold on `after` lasts until each story it names is done. Since S-0673 ([ADR-0279](../../design/adrs/0279-ready-empty-counts-only-the-ready-stories-not-held-on-after-and-a-move-of-a.md)), `flai move S-0130 ready`, `item_move`, and the dashboard warn when you move a story to ready while a story it names in `after` is not done, and move it. The warning gives the hold's reason, such as `S-0130 goes to ready held (after): waits for S-0128 (in progress); starts when S-0128 is done; flai serve starts no agent for it until then`. A story held on `after` does not count toward the ready column for `ready-empty`, so the orchestrator is started to promote a story that can start while held stories wait in ready.

You can still start it yourself: `flai move S-0130 in-progress` and `flai serve agent start S-0130` (**Start agent** on its page) warn and go ahead. An agent you start this way is told that you started it and what it went past, the hold, a full in-progress limit, or a full review, and the journal says the same.

An agent that ended asking you a question is started again when you answer, in its own session, while its story is in progress or in review. When the orchestrator recommends an answer, the agent waits on: it starts again when you confirm the recommendation (`flai thread confirm`) or answer otherwise, or when `flai serve` confirms it after `orchestration.permissions.confirm_after` ([Threads](#threads)), or when the delegate decides the thread. If you send the story back to ready before answering, it waits for its hold and the limit like any other ready story once you answer. Since S-1063 ([ADR-0407](../../design/adrs/0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md)) a reply on any thread on its story, on one of its tasks, or on its narrative starts it again too, whoever opened the thread and whoever wrote the reply, while its story is in progress: `flai serve` starts it once per reply, told the thread and who replied, spending no automatic restart. You need not wait for the agent to end before you reply: an agent that is running reads the reply when it next looks at its inbox, and one whose run ends without looking again is started for it ([ADR-0412](../../design/adrs/0412-a-run-has-read-a-reply-on-a-thread-its-agent-owns-when-the-agent-s-last-look-at.md)). A resolve, a pending recommendation, and flai's notices are no reply, save a resolve of a thread whose act you were to carry out ([The delegate's decision on a thread](#the-delegates-decision-on-a-thread)). While the story is in review or validate, only your reply sends it back to its agent; a reply by another waits until the story is back in progress. A story you or an agent blocked, and an agent you stopped, is not started on a reply. And an agent that ends with no question of its own while a recommendation awaits you on a thread on its story waits for your confirmation rather than being counted as failed and restarted.

Since S-0272 such an agent does not sit waiting for you. It asks on a thread, goes on with whatever does not need the answer, then writes its narrative's `## Current state` and `## Next steps` with `flai stream state` and ends. When you answer, `flai serve` starts it again in the same session, and the first `inbox` it calls holds your answer. Since S-0317 that holds when you answer before `flai serve` notices the agent ended, up to a minute later: it is started again at once, told the thread was answered, rather than counted as failed. If it calls `wait_for_events` while its question is all that is left, the tool tells it to end at once (`end: true`, with `why` naming the thread) rather than wait. An agent you run by hand is not started again, so it keeps waiting on `wait_for_events` until you answer.

Since S-0335 an agent ends the same way when all it waits on is the reply of another story's agent to a message it sent ([Messages between stories](#messages-between-stories)). `wait_for_events` tells it to end, with `why` naming the conversation and the story it waits on, but not while a message to its own story awaits its reply. `flai serve` starts it again in its session when that agent replies or a new message to its story comes, even while a question to you is still open, and its first `inbox` lists the conversation under `messages`. Until then the story's agent reads as waiting, such as `waiting for S-0004's agent to reply on MS-0002: <title>`, and `flai serve agent start`, `restart`, and `commit` refuse it, saying it starts again when the reply comes. Since S-0372 ([ADR-0154](../../design/adrs/0154-a-reply-may-settle-a-conversation-which-then-awaits-neither-story-and-flai.md)) a settled reply counts as the reply: the agent waiting on it is started once, and a settled entry to a story starts no other run. While a story is blocked, `flai serve` starts its agent again only for the answer to the thread it asked, not for a message or a conversation that closed; its first `inbox` lists those. Since S-0545 ([ADR-0252](../../design/adrs/0252-a-task-done-notice-is-marked-a-notice-and-flai-serve-does-not-start-an-agent.md)) the same holds for `flai task done`'s notices while an agent has ended on its own question to you: `flai serve` does not start it again for notices alone, and your answer starts it with the notices in its first `inbox`. Since S-0895 ([ADR-0347](../../design/adrs/0347-a-story-s-own-task-done-notice-makes-its-conversation-await-no-reply-on-that.md)) a notice a story sent keeps its own agent waiting on no one: the told story still owes the reply, but the sender's agent is neither held nor ended on it, and an agent `flai serve` recorded waiting on its own notice is started again. And an agent that exits with an error while no question of its own is open to you is counted as failed, whatever conversations are open, so `flai serve` restarts it up to `agent.auto_restarts` times. An agent you run by hand holds `wait_for_events` until the reply comes.

### Shared paths

```bash
flai shared list                                  # the patterns, one a line
flai shared check docs/users/flai.md flai/cmd     # whether each lies inside a pattern, and which
flai shared check S-0295                          # each entry of a story's claim, as its hold reads it
flai shared add 'docs/users/*.md' --autocommit    # commits system-flow.yaml on its own
flai shared remove design/adrs
```

A few paths are changed by almost every story, each in a section of its own or in a new file, such as the users' guide or the ADR folder. An overlap there is seldom a conflict, so it should not hold a story. `claims.shared` in `system-flow.yaml` lists them as glob patterns ([ADR-0096](../../design/adrs/0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md)):

```yaml
claims:
  shared:
    - docs/users/flai.md
    - design/adrs
```

A pattern is a path from the repository's root, separated by `/`. `*` matches any characters within one segment, `**` zero or more whole segments, and `?` one character. A path with none of them covers itself and everything below it, so `design/adrs` and `design/adrs/**` mean the same. A project made from the template starts with `design/adrs` and `design/issues`, under its design folder.

When two claims overlap, flai takes the narrower entry of the pair, the deeper one. The pair does not hold when that entry lies wholly inside a pattern. A file lies inside a pattern that matches it. A folder lies inside only when all of it does: `docs/users` lies inside `docs/users/**`, but not inside `docs/users/*.md`, since the folder may hold other files. Such an overlap holds no ready story, is not a `wip.overlap`, and is not told as a grown claim. Since S-0550 the notice at acceptance leaves out the shared paths too: it names only the changed paths outside every pattern, and a story whose covered paths are all shared is not told ([ADR-0228](../../design/adrs/0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md)). The trial merge at `flai stream sync` and `flai task done`'s message still report shared paths, so a real conflict on a shared path is caught, after both stories have started. flai reads the list again each time it needs it, so a change takes effect at once in a running `flai mcp` or `flai serve`.

flai always adds two patterns of its own after yours: the design folder's `issues` folder and the ADR index, `design/issues` and `design/adrs/README.md` by default ([ADR-0334](../../design/adrs/0334-flai-adds-a-built-in-shared-set-the-design-folder-s-issues-folder-and-the-adr.md)). flai writes the issues summary and the ADR index from their folders, and merges an issue file two stories bump by its instances, so an overlap there is never a real conflict. You need not list them, and you cannot remove them. `flai shared list`, `shared_paths`, and the settings page show only your patterns. `flai shared check`, and the entries `shared_paths` checks, judge by them too and name the built-in pattern an entry lies inside.

`flai shared check` changes nothing and exits 0 whether or not an entry is shared. It reads a component's name or tag as its path. An entry whose last segment has an extension, such as `flai.md`, is a file; any other is a folder. Given a story's ID, it reports each entry of the story's claim, which tells you what a pattern would free before you add it:

```text
S-0295 docs/users/flai.md: shared, inside docs/users/flai.md
S-0295 flai/internal/workitem/hold.go: not shared
```

`flai shared add` and `remove` rewrite only `claims.shared` and keep the file's other keys and comments. A pattern that is not valid (empty, absolute, with a `..` segment, or a malformed glob), one to add that is listed already, or one to remove that is not listed is refused with the reason, and nothing is written. Each prints what it changed. Nothing is committed unless you give `--autocommit` and the project leaves `dashboard.autocommit` on; `--trailer` adds lines to the commit. `flai check` reports a pattern that is not valid as `manifest.claims` on its line, and the pattern frees nothing until it is fixed.

With `--json`, `list` prints an array of patterns; `add` and `remove` print `{"added": [...], "shared": [...]}` or `{"removed": [...], "shared": [...]}`, `shared` being the list after the change; and `check` prints an array of `{entry, path, shared, pattern, story}`, with `pattern` only when the entry is shared and `story` only for a story's claim.

The dashboard's settings page ([flaiover.md](flaiover.md#settings)) and the MCP tools `shared_paths` and `shared_paths_edit` ([Serving agents over MCP](#serving-agents-over-mcp)) read and change the same list.

The list decides what holds, so an agent that could add to it could free its own story. Only your own session changes it. `flai guard` refuses `flai shared add` and `remove`, and `shared_paths_edit`, to every sub-agent and to every session `flai serve` starts: a story's agent, the planner, the orchestrator, the analyzer, the curator, the delegate, and a role your project defines. The refusal tells the agent to ask you on a thread. The dashboard changes it while you have the `settings` host action on. Listing and checking are open to every agent.

### Waiting for another story

```bash
flai edit S-0131 --after S-0129,S-0130     # S-0131 starts once both are done
flai edit S-0131 --clear-after
```

Some stories read what another story writes: they build on its API, its schema, a command it adds, or what its research found. Name those stories in `after` and the story is held in ready until every one of them is done, however little they touch in common:

```text
         held (after): waits for S-0129 (in progress) and S-0130 (ready); starts when S-0129 and S-0130 are done
```

Name a story in `after` only when the story reads its output on main: a file, a command, a schema, or a decision the named story writes and this one builds on (S-0551, [ADR-0230](../../design/adrs/0230-a-ready-story-whose-claim-overlaps-a-story-in-progress-is-held-only-when-a.md)). Never name one to say which should go first, which the pull order says ([ADR-0188](../../design/adrs/0188-a-task-takes-no-folder-touch-the-planner-s-folder-touch-on-a-story-needs-the.md)), nor to keep two stories from conflicting, which the trial merge judges ([Touches](#touches)). Say why in the story's `## Notes`, naming the story by its ID, such as `S-0131 reads the schema S-0129 adds`. A story waits until each one it names is accepted, not when it reaches review.

`flai check` gives two advisory warnings on `after`, which `--strict` passes over ([Check the repository](#check-the-repository)). `wip.after-reason` is on a story not done or cancelled whose `after` names a story its Notes do not name, on its `after` line: `S-0131 names S-0129 in after with no reason in its Notes: say there what S-0131 reads from S-0129, or drop it from after (the after rule)`. A task's `after` is left out, since a task says why it waits in its `## Work`. `wip.after-hub` is on a story that three or more open stories name. A story made or edited with an `after` its Notes give no reason for is made or edited all the same, with the warning in `warnings`. A story named that is cancelled keeps the hold, and the reason says so: drop it from `after` if the story no longer needs it. `flai check` refuses an `after` that names a story that does not exist, the story itself, or a cycle (`S-0131` waits for `S-0132`, which waits for `S-0131`). The dashboard's story editor and the MCP `item_edit` tool set it too.

A flai older than the one that brought `after` refuses to read a story that carries it, so upgrade the flai on your host (`flai self-upgrade`) before you use it. `flai story new --after` and the MCP `item_new` tool set it when the story is made.

### Planning a story's tasks

```bash
flai task new "Store the plan" --story S-0176
flai task new "Show the plan" --story S-0176 --after T-0677          # starts once T-0677 is done
flai edit T-0679 --after T-0677,T-0678                                 # replaces them
flai edit T-0679 --clear-after
```

A task's `after` names the tasks of the same story it waits for: the plan the story's agent writes with the tasks. Tasks that wait for nothing undone, and whose `touches` do not overlap, can be worked at the same time.

`flai show` prints a story's plan below its children: each task's state, and the layers of tasks that can run at once.

```text
  plan:
    T-0677  done
    T-0678  done
    T-0679  in-progress  after T-0677
    T-0680  ready        after T-0677
    T-0681  waiting      for T-0679, T-0680
  layers:
    1  T-0677, T-0678
    2  T-0679, T-0680
    3  T-0681
```

A task is `ready` to start when it has not started and every task of its `after` is done or cancelled, `waiting` while one of them is open (`for` names those), `in-progress` while it is in progress or in review, then `done` or `cancelled`. A layer is the tasks with the same longest chain of `after` steps before them: layer 1 waits for none, and each layer can run at once when the ones before it are done. A cancelled task is in no layer and holds no one up; neither is a task on a cycle, or one that waits on a cycle, which `flai check` reports. An `after` entry that names no task of the story is left out, for `flai check` to report. `flai show --json`, the MCP `item_get` tool, and the dashboard's `item.get` give the same as `plan` beside `item` and `children`, for a story with tasks: `tasks`, each with `id`, `state`, and, when they are not empty, `after` and `waiting_for`; and `layers`, lists of task IDs in ID order, the first waiting for none.

`flai board` counts a story's tasks under its card, while the story is open, and `--json` gives every story with tasks `tasks`: `ready`, `waiting`, `in_progress`, `done`, and `layers`, the number of layers.

```text
         tasks 1 ready, 1 waiting, 1 in progress, 2 done; 3 layers
```

flai does not hold a task the way it holds a story. `flai move T-0681 in-progress` while a task of its `after` is open warns, and moves it:

```text
T-0681 is waiting (after): waits for T-0679 (in progress) and T-0680 (ready); ready to start when T-0679 and T-0680 are done or cancelled
```

`flai task new --after` and `flai edit --after` run the rules of `flai check` a write can affect with the change in place ([ADR-0264](../../design/adrs/0264-a-checked-write-of-a-work-item-runs-only-the-rules-the-write-can-affect-before.md)), and a finding refuses the change and leaves nothing written (exit 4). `flai check` reports (`task.after`) an entry that names no task, a task of another story, the task itself, or a story, and every cycle among a story's tasks (`T-0677` waits for `T-0678`, which waits for `T-0677`), once. The MCP `item_new` and `item_edit` tools set it too.

A flai older than the one that brought a task's `after` reports every task that carries one as an error, so upgrade the flai on your host first. The first publish from that release, or a newer one, raises `flai.minimum` to it, so an older flai then stops before it reads any item.

### A story's topics

```bash
flai story new "Structured request logs" --epic E-0004 --topics logging
flai epic new "Release automation" --topics release
flai edit S-0131 --topics logging,release    # replaces them; --clear-topics removes them
flai show S-0131                              # the story's topics and where each came from
```

`topics` say what a story or epic is about beyond the components it reaches, in words such as `logging` or `release` ([ADR-0047](../../design/adrs/0047-an-agent-is-primed-with-what-its-story-s-topics-claim-and-links-select.md)). They choose what an agent working the story is primed with, as the topics on documents do (below); `tags` still say which component a story delivers to and so which release it cuts. Each topic is one word of letters, digits, dot, dash, or underscore. A task carries none.

You rarely need to write many. flai works out a story's topics from its own and its epic's, from the name, tags, and kind of every sub-project in `system-flow.yaml` that one of its tags names or its touches (and its open tasks' touches) reach, `code` when one of those is not the template, and `all`. `flai show` lists them:

```text
  topics:
    logging    own
    flai       flai by tag cli and touches flai/internal/logx (S-0131)
    cli        flai by tag cli and touches flai/internal/logx (S-0131)
    go         flai by tag cli and touches flai/internal/logx (S-0131)
    code       flai is code
    all        every story
```

`flai show --json` returns the same under `topics`, with every source: its `kind` (`own`, `epic`, `tag`, `claim`, `code`, `all`), the `item` that says it, the sub-project (`project`) it reached, and the tag or touch (`via`) that reached it. A touch outside every sub-project, such as `design/system`, adds nothing. The dashboard's story and epic editors, and the MCP `item_new` and `item_edit` tools, set topics too. As with `after`, a flai older than the one that brought `topics` refuses to read an item that carries them: upgrade the flai on your host first.

### Threads

```bash
flai thread new --on design/system/flaiover-dashboard.md --heading "Workbench (E-0006)" "Title" "Question"
flai thread new --on S-0038 "Title" "Question"        # anchored to an item
flai thread new --on S-0038 --operator-only "Title" "Question"   # an act only you can carry out
flai thread new --on S-0038 --needs-credential "Title" "What is needed"   # only you answer it
flai thread new --on S-0038 --ask-waiver 2,3 "Title" "Why"       # asks you to waive criteria 2 and 3
flai thread list                                       # unresolved threads
flai thread list --on S-0038 --all
flai thread show TH-0001
flai thread reply TH-0001 "Answer"
flai thread reply TH-0001 --source "design/system/overview.md#Principles" "Answer"   # cite what it rests on
flai thread reply TH-0001 --recommend --source design/system/overview.md "Answer"
flai thread reply TH-0001 --recommend --operator-only "Answer"   # flai serve never confirms it for you
flai thread confirm TH-0001                            # make the recommendation the answer
flai thread decide TH-0001 --confirm --verdict "…" --class scope --reason "…"   # the delegate's alone
flai thread decide TH-0001 --needs-credential "…"       # the delegate leaves the thread to you
flai ledger                                            # what needs you, and what the delegate decided for you
flai thread overrule TH-0001 "Answer"                  # reverse the delegate's decision
flai thread resolve TH-0001 --reason "settled in ADR-0021"
flai thread resolve --finished --dry-run               # threads left open on finished items
flai thread resolve --finished
```

A thread is one file under `wip/threads/`, anchored to a document, a heading in it, or a work item, with dated entries by author. A work item that is done, cancelled, or archived, named by its ID or its file's path, is refused, from the command line, the dashboard, and an agent's `thread_open` alike, since nobody works it and nobody would read the thread: open it on a document or an open story instead ([ADR-0365](../../design/adrs/0365-no-thread-stays-open-on-a-finished-item-and-none-opens-on-one.md)). A reply that would reopen a resolved thread on one is refused too. The one entry such a thread takes is [your overrule of a decision](#overruling-a-decision), which leaves it resolved. The author is `--by`, else `FLAI_AGENT`, else the config author, so your own shell, with `FLAI_AGENT` unset, writes as you. An agent `flai serve` starts writes as itself only: `flai guard` refuses it a `--by` naming another, and an `FLAI_AGENT` set to anything but its own name ([Sub-agents](#sub-agents), [ADR-0143](../../design/adrs/0143-flai-guard-refuses-a-story-s-agent-the-planner-and-the-analyzer-a-call-that.md)). A reply from anyone but the opener marks the thread `answered`; the opener's follow-up makes it `open` again; `resolve` closes it. Unresolved threads on a story or its tasks are mirrored into the story narrative under `## Open questions`, so an agent sees them without the dashboard. `flai check` validates threads: the anchor must exist, a named heading must still be in the document, and a thread still open or answered on a finished item is flagged (`threads.archived`) with the `flai thread resolve` that closes it and `flai thread resolve --finished`. Accepting, cancelling, or archiving an item resolves the threads still open on it ([ADR-0109](../../design/adrs/0109-archiving-an-item-resolves-the-threads-still-open-on-it.md)), so such a thread is one a hand edit, an older flai, or a failed resolve left.

A thread is on a story when it is anchored on the story, on one of its tasks, or on its narrative, `wip/agents/S-nnnn.md` or the archived `wip/archive/agents/S-nnnn.md` ([ADR-0377](../../design/adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md)). A thread on a narrative keeps its path anchor, so a heading in it is checked against the narrative. A thread on the narrative of a finished story is refused, as one on the story is. When flai opens a thread of its own on `system-flow.yaml` because its story had finished, the thread names that story in its `story` front matter field. A thread with that field is on the story too. Both kinds are mirrored into the story's narrative, listed in the inbox as the story's, and resolved when the story is accepted, cancelled, or archived.

`flai thread resolve --finished` resolves every thread still open or answered on a finished item, found by its anchor, its narrative, or its `story` field. An epic or a story is finished when it is done, cancelled, or archived. A task is finished when it is cancelled or archived, or when its story is finished. A done task of an open story is not: the story's acceptance resolves its threads. Each thread gets the entry `Resolved: S-0002 was accepted`, `was cancelled`, or `was archived`, as an acceptance, a cancellation, or an archive gives it. On a task whose story finished, the entry names the story. `--dry-run` lists the threads, each with its item and reason, and writes nothing. `--json` gives `resolved_threads`, each thread's item, state, and reason under `threads`, and `dry_run`. It takes no thread ID and no `--reason`.

`flai thread new --ask-waiver 2,3`, with `--on` a story, opens a thread that asks you to waive those acceptance criteria ([Waiving a criterion](#waiving-a-criterion)). A story's agent does it with `ask_waiver` of `thread_open`. You answer it, or the [delegate](flaiover.md#delegate) does for you while it is on. A number that names no criterion, a ticked one, or one already waived is refused.

`flai thread new --ask-acceptance`, with `--on` a story in review, is the orchestrator's alone. It asks the delegate to agree to the acceptance of a story whose branch changes a [protected path](#writes-to-protected-paths) ([Accept and release](#accept-and-release)). `flai thread show` says what became of it: not decided yet, agreed to and for which files, or why an agreement no longer stands.

`flai thread new --needs-credential`, or `needs_credential` of `thread_open`, marks a thread whose question needs a credential ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). A question needs one when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login. Using one the project already has is no such question. The first entry ends with the paragraph `Needs a credential: the operator answers this thread, and the credential itself is never written on it.` Only you answer such a thread: the delegate does not, and `flai serve` confirms no recommendation on it. The flag is refused with `--ask-waiver`. Never write the credential on the thread, since a thread is a file in the repository. Put it where it is used, and reply that it is there.

A reply can cite a source with `--source <path>` or `--source <path>#<heading>`: a file in the repository, or an item ID, and a heading in it. Both must exist, or the reply is refused. The source is the entry's last line, `Source: <path> § <heading>`. A reply with `--recommend` is a recommendation (ADR-0090). Its heading ends `(recommendation)`, and the thread keeps its status, so it still awaits you. `flai thread show` marks it and says it awaits you. `flai thread confirm` makes it the answer: it adds an entry by you that names the recommendation and cites its source, and marks the thread `answered`. To answer otherwise, reply as usual. Confirm is refused when no recommendation is pending, and to the one who made it. On a thread that asks to allow a protected write, a recommendation begins with `allow` or `refuse`, and any other is refused ([Writes to protected paths](#writes-to-protected-paths)). The orchestrator replies this way when `orchestration.permissions.answer_threads` lets it.

An entry flai writes can carry actions beside its words (S-1031, [ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). An action is a step for you written as data: a host API write, its parameters, the label of the button that takes it, and the read that follows its run. `flai thread show` prints each under its entry's text as `action: <label> (<method>)`, and `--json` gives the entry's `actions`. The MCP tool `thread_get` and the host API's `threads.list` carry them too, and `threads.list` adds to each `host_action`, the host action its method needs, and `enabled`, whether you have that on for the project. The entry's text stays the words a story's agent acts on, its commands included. In the thread's file the actions are a fenced block with the info string `flai-actions`, holding a JSON array, after the words and before a `Source:` line. flai reads the block only on an entry by `flai` or `flai serve`: on anyone else's entry it is text, and only flai writes one. The first thread to carry one is the send-back of a story whose rebase stopped, which carries **Rebase and resolve** ([Accept and release](#accept-and-release)).

Your answer on a thread someone else opened becomes a digest entry at once, so the next story's agent is primed with it rather than asking again. You are the manifest's `owner`, and an answer is a reply or a confirm; a reply over a pending recommendation records what it overruled. So does [your overrule](#overruling-a-decision) of a decision by the delegate. The entry is the one `flai digest seed` would write ([Harvest and seed the digest](#harvest-and-seed-the-digest)), in the main checkout, uncommitted. A later answer on the same thread is added to the entry that cites it. The output names the entry on a line of its own, `digest: wrote D-nnnn (<path>)` or `digest: updated D-nnnn (<path>)`, and `--json` adds `digest`, with `id`, `path`, and `action` (`written` or `updated`). When no entry can be written, such as when the answer has a secret's shape, your answer is saved all the same: flai logs a warning, `digest` holds only `warning`, the exit code is 0, and the next `flai digest seed` or curator run takes the answer in. Recommendations, agents' replies, resolutions, and replies on your own threads write none. The full rule is in [strategic-agents.md](../../design/system/strategic-agents.md#answers-written-at-once-s-0433).

When the manifest sets `threads.remind_after`, `flai serve` reminds you of each thread that has awaited you longer than that, a pending recommendation or a question, on the host's channel, and again every `threads.remind_every`, 24 hours unless set, until you answer, confirm, or resolve it ([ADR-0205](../../design/adrs/0205-flai-serve-reminds-the-operator-of-a-thread-that-awaits-them-past-threads.md)). A new entry on the thread starts the count over. The reminder is not an entry: nothing is written on the thread or anywhere in the repository, so it ends no agent's wait and does not change what the thread awaits. You set the channel with `flai serve notify` ([flai serve](#flai-serve-flai-on-the-host-for-the-dashboards)); with none set, `flai serve` only logs the reminder. Both keys are set with `flai manifest set`, and the [settings index](../operators/settings.md) lists them.

When the board has stayed starved for 15 minutes, `flai serve` asks you on a thread of its own, "The board is starved: nothing in ready can start and no backlog story can be promoted", on `wip/kanban/board.md` ([ADR-0285](../../design/adrs/0285-when-nothing-can-be-made-ready-flai-serve-opens-one-thread-to-the-operator-on.md), [ADR-0321](../../design/adrs/0321-flai-serve-opens-writes-to-and-resolves-the-starved-board-s-thread-only-once.md)). The board is starved when no story in ready can start, an in-progress lane is free, and `flai promote --candidates` lists no candidate. The thread lists each backlog story in the pull order, with the decision it waits on. That is a draft to finalize, with the open threads on it that await you; the story at the root of an `after` chain; a block's reason; or what else keeps the story from being promoted. When the host has no reminder channel, the thread says so. `flai serve` adds an entry only when the list changes, and at most once every 15 minutes, with the newest list. It resolves the thread itself once a story has been able to start or be promoted for 15 minutes. A board that flips between starved and not faster than that opens no thread, and one that starves again within the 15 minutes keeps the thread it has. The times are kept in `.flai-cache/starved.json`, so a restart does not start the 15 minutes over. If you resolve the thread while the board stays starved, it does not open again until the list changes. The orchestrator does not answer it, and an entry `flai serve` writes on it starts no orchestrator run ([ADR-0350](../../design/adrs/0350-the-condition-awaits-orchestrator-holds-for-a-thread-that-awaits-the-operator.md)). The reminder covers it like any thread that awaits you.

When the manifest sets `orchestration.permissions.confirm_after`, such as `48h`, `flai serve` confirms a recommendation of the orchestrator's for you once it has waited that long ([ADR-0206](../../design/adrs/0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md)). It does so only while the `orchestrate` host action is on and the `delegate` one is off, and only on an open thread a story's agent or a planner opened. While the delegate's is on, the delegate answers those threads instead, and `flai check` says that `confirm_after` does nothing ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). It never confirms a permission prompt's thread, a thread that needs a credential, one where an act of yours waits, a thread you wrote on after the recommendation, a recommendation marked for you alone, or any recommendation on a thread its opener marked for you alone ([ADR-0345](../../design/adrs/0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md)). The orchestrator marks a recommendation so when it is about money, a change to the host, or an act only you can carry out, with `--operator-only`, which needs `--recommend`: the entry gains the paragraph `For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.` An agent marks a thread so when it opens it, with `flai thread new --operator-only`, when the answer is an act only you can carry out, such as your setting in `system-flow.yaml`, a settings page, or anything outside the repository. The first entry gains the paragraph `For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.` A question that asks for a decision an agent then carries out is not marked. The confirmation is an entry by `flai serve` that says it came after `confirm_after` with no answer from you. It marks the thread `answered`, so the agent that asked starts again, and it writes no digest entry. Each one is logged in `wip/agents/orchestrator.md`. To overrule it, answer on the thread. Unset, or `0`, nothing is confirmed.

#### The delegate's decision on a thread

The [delegate](flaiover.md#delegate) answers a thread in your place with `flai thread decide`, or the MCP tool `thread_decide` (S-1136, [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). Only a session `flai serve` started as the delegate may run it. Your own shell is refused, and told to use `flai thread reply` or `flai thread confirm`. The delegate gives `--confirm` to make the pending recommendation the answer, or `--answer` with its own, and with either a verdict, the classes, and a reason. [Three kinds of thread](#what-the-delegate-allows-waives-and-agrees-to) take a form of their own. The entry says it is the delegate's and never yours:

```text
### 2027-01-01T12:00:00Z delegate (decision)

Verdict: Build the CLI first.

Class: scope

Choice: the recommendation of 2027-01-01T11:30:00Z orchestrator, confirmed.

Passed over:

- Build the dashboard first

Reason: The dashboard reads what the CLI writes.

Source: design/system/overview.md § Delivery sequence
```

- **It answers the thread,** unless it leaves you an act. The thread is `answered`, and the agent that asked goes on with it, as on your own answer. On a story in review, the decision [sends the story back](#moving-work) as your reply does.
- **It may cite a preference of yours.** With `--source P-03` the last line reads `Source: design/system/operator-preferences.md § P-03` ([Your standing preferences](#your-standing-preferences)).
- **It may cite nothing.** The last line then reads `No source: this decision rests on none.`
- **It writes no digest entry.** The digest holds what you answered.
- **To reverse it,** [overrule it](#overruling-a-decision). That also undoes what the decision took effect on, and names it as overruled in [the ledger](#the-decision-ledger).
- **A plain reply** is your answer too. The agent goes on with it, and the delegate decides nothing there until the agent that asked writes on it again. On a thread you opened that no agent owns, any agent's entry counts.
- **It is refused** in a [class you turned off](#the-delegates-classes-of-decision), on a thread you answered since the agent that asked last wrote on it, on a permission prompt to write what defines the delegate, with a source that does not exist, a preference that is unknown or struck, and with text that has the shape of a secret. `flai thread decide --help` has the whole list.
- **Its text is short, and stands on its own.** You read the verdict as one line, without the thread: at most 25 words, with no ID in it. The reason has at most 120 words. flai refuses a decision that breaks one of these, naming every one it breaks, and the delegate shortens the text and decides again:

  ```text
  the decision on TH-0001: it breaks 3 of the rules for a summary:
  the verdict has 31 words, 6 over the limit of 25
  the verdict names TH-1836 and S-1136: say in words what they are, and leave the IDs to the reason or the source
  the reason has 140 words, 20 over the limit of 120
  ```

  An ID with no words beside it that say what it is, in any other field, is written. `flai check` then reports it as `threads.decision-summary` ([Check the repository](#check-the-repository)).

##### What the delegate allows, waives, and agrees to

| The thread | The command | What it does |
|------------|-------------|--------------|
| A permission prompt | `--allow` or `--deny` | Answers the agent that waits, for that one path and call ([Writes to protected paths](#writes-to-protected-paths)) |
| One that asks for a waiver | `--waive 2`, once for each criterion | Waives those criteria on the story, by `delegate`, with the reason and the thread ([Waiving a criterion](#waiving-a-criterion)) |
| The orchestrator's request for an acceptance | `--accept --commit <hash>` | Agrees to the change of each protected file as that commit has it, so that the orchestrator may accept the story ([Accept and release](#accept-and-release)) |

flai sets the class itself: `waivers` for the second, `protected_paths` for the other two. To keep one for yourself, turn its [class](#the-delegates-classes-of-decision) off. The thread then waits for you.

**An act that is yours.** When only you can carry the decision out, such as a purchase, a login, a settings page, or an install on the host, the delegate names the act with `--act`. The entry has it in a paragraph `Act:`, and the thread stays `open` and awaits you. `flai thread show` marks the entry `(decision), whose act waits for the operator`. The agent that asked waits. Once you have done the act, say so: reply on the thread, or resolve it. Either starts the agent, and sends a story in review back to it ([ADR-0436](../../design/adrs/0436-a-resolve-that-ends-the-wait-for-an-act-the-delegate-s-decision-left-the.md)). To answer otherwise, reply with your answer instead. On a thread or a recommendation marked for you alone, the delegate has to say which it is, `--act` or `--no-act`, and the second writes `No act: nothing is left for the operator to carry out.` A thread that asks for a waiver needs neither.

**A thread it leaves to you.** The delegate decides nothing on it, and writes why in an entry headed `delegate (left)`:

```text
### 2027-01-01T12:00:00Z delegate (left)

Left to the operator: this thread needs a credential, which the delegate neither gives nor decides on.

Needs a credential: A token that may push images to the registry.
```

| Why | The command |
|-----|-------------|
| The thread needs a credential | `--needs-credential "<what>"`, alone |
| It is about the delegate itself: its role file, its settings, or its powers | `--leave --reason "<why>"` |
| It is of a [class you turned off](#the-delegates-classes-of-decision) | `--leave --class <class> --reason "<why>"` |

The thread stays as it was, with its recommendation if it has one, and waits for your answer. No agent starts, and the delegate does not take the thread again until you have answered it and an agent asks there again. One it left for a class it takes once more when you have turned the class on.

#### The decision ledger

`flai ledger` lists what needs you, what the delegate decided for you, and what of that is done, so that you need not read threads (S-1140, [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) § 10):

```text
Needs you (1)
  2027-01-02T09:01:00Z · It needs a credential: A token for the registry. · Push the image from CI?, on Publish the image · TH-0003

Decided for you (2)
  2027-01-02T09:03:00Z · routine · Once a day. (no preference covers this) · How often, on Refresh the figures · TH-0002
  2027-01-01 · Preference P-01, inferred: Build the tool first · from: Which first, on Show the figures · TH-0001
    to strike it: flai preference strike P-01

Done (1)
  2027-01-02T09:04:00Z · scope · The dashboard first. (rests on no source) Overruled by alex: The CLI, after all. · Which first, on Show the figures · TH-0001

The delegate is on, and is still to take 1 thread.
To read one in full, with the command that answers it or overrules it: flai ledger <thread>
```

- **Needs you** has the threads only you can answer, and the acts only you can carry out, each with why.
- **Decided for you** has the decisions that stand on work that is not finished, and each preference the delegate inferred in the last 30 days, with the command that strikes it.
- **Done** has the decisions whose item was done or cancelled in the last 30 days, or whose thread on a document was resolved then, and those you overruled in that time.
- **A mark in brackets** says what a decision lacks: `rests on no source`, or `no preference covers this`. Read those first.
- **The last lines** say how many threads the delegate is still to take. While it is off, everything that awaits you is under `Needs you`, with no reason beside it. In an agent's container flai cannot tell whether it is on, and says so.

`flai ledger TH-0002` prints one in full, its card: the question, the options with the one chosen, the reason, the source, what was built on it since, what an overrule would do and what it cannot undo, and the command that overrules it. For a thread that asks what nobody has decided, it prints the commands that answer it, and names the decision made there before, if any. A thread that has no decision and does not need you is refused.

`--json` gives `at`, `delegate` (`on`, `off`, or `unknown`), `needs_you_count`, `to_take`, the lists `needs_you`, `decided`, and `done`, each line with its `card`, and `problems`, which says what could not be read. With a thread's ID it gives that line alone.

flai works the ledger out each time from the threads, the items, and your preferences. It writes nothing, and every agent may read it. What to do with each line is in [the operators guide](../operators/index.md#reading-the-ledger-s-1140).

#### Overruling a decision

`flai thread overrule` reverses the delegate's newest decision on a thread with your answer (S-1140, [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) § 10):

```bash
flai ledger TH-0002                                          # the decision, and what an overrule would do
flai thread overrule TH-0002 --dry-run "Once an hour."       # the same for your answer, writing nothing
flai thread overrule TH-0002 --decision 2027-01-02T09:03:00Z "Once an hour." \
  --preference "Show fresh figures" --applies "A page reads them"
```

It prints what it did, and what happens next:

```text
TH-0002 How often
  on S-0001 Refresh the figures, in the state review

The decision of 2027-01-02T09:03:00Z is overruled:
  - The overrule is written on TH-0002, which is answered by it.
  - flai serve starts agent-S-0001 again, unless it runs and finds the overrule in its inbox.
  - S-0001 is in review, and flai serve sends it back to its agent.
  - The preference is kept as P-02, stated by the operator. It applies to: A page reads them.

Written beside the thread:
  - the preference P-02: Show fresh figures (committed 1a2b3c4)
  - the digest entry D-0002 with your answer, in design/digest/D-0002-how-often-once-an-hour.md
```

What follows goes by the work the thread is on:

| The work is | What follows |
|-------------|--------------|
| Waiting, or in progress | The thread is open again. `flai serve` starts the agent of a story in progress, which undoes what it built on the decision. A block you or an agent wrote holds it until the block is lifted |
| In review or validating | The same, and `flai serve` [sends the story back](#moving-work) |
| Done | The thread stays resolved. A draft remediation story quotes the decision and your answer |
| Cancelled | The thread stays resolved, and nothing more follows |
| None: the thread is on a document | The thread is open again. A draft story is made for the change |

- **A waiver the decision gave** is taken back, unless the story is done or cancelled.
- **A write it allowed** is named on the thread, with the commits that changed the file since, for the agent to revert. When the agent makes the same write again, the first word of your answer decides it, so begin it with `allow` to let the write through. Until the agent has made it, a later reply of yours changes that when it begins with a word that allows, `allow`, `yes`, `ok`, `approve`, or `approved`, or one that refuses, `refuse`, `deny`, or `no`.
- **An agreement to an acceptance** ends.
- **`--decision`** is the time of the decision you read. The overrule is refused when the delegate decided again since.
- **`--preference`** keeps a rule in one sentence among [your standing preferences](#your-standing-preferences), as `stated`. `--applies` says when it applies. Without it, flai writes the decision's classes, with the thread as the example.
- **Without `--preference`** the delegate, while it is on, works a preference out from your answer. It applies at once, and `flai ledger` lists it with the command that strikes it.
- **When it stops part way,** the error says what was written. Run the same command again, and it does the rest and writes nothing twice. When the error says that the overrule stands, make the story for the change yourself.
- **What is refused:** a thread with no decision, a decision overruled already, an answer with the shape of a secret, and a preference `flai preference add` would refuse. Nothing is written then. A draft story that `flai check` refuses exits 4 with the findings.
- **Who may.** You alone. Every session `flai serve` started is refused, `--dry-run` included, and so is a shell with `FLAI_ROLE` or `FLAI_STORY` set.

The thread has the entry marked `(overrule)`:

```text
### 2027-01-02T09:04:00Z alex (overrule)

Overrules: the decision of 2027-01-02T09:03:00Z delegate: Once a day.

Answer: Once an hour.

Preference: P-02

For the agent: undo what was built on that decision, and go by the answer above.
```

#### Your standing preferences

```bash
flai preference list                # those that apply; --all prints the struck ones too
flai preference add "Prefer a library we already use" --applies "An option would add a dependency" --thread TH-0003
flai preference strike P-02 --reason "That was for one story"
```

Your standing preferences are numbered rules for the choices you would otherwise make yourself (S-1139, [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). The delegate reads every one that applies on each run, and a decision cites one by its number. They are one document in the main checkout, `design/system/operator-preferences.md`, which flai makes with the first entry. `flai preference list --all` prints each with its kind, its day, when it applies, and its threads:

```text
P-01 (stated, 2027-01-01) Prefer a library we already use
  applies: An option would add a dependency
  threads: TH-0003
P-02 (inferred, 2027-01-01; struck 2027-01-01 by alex: That was for one story) Build the dashboard first
  applies: Both would do
  threads: TH-0001
```

- **`stated` or `inferred`.** What you add is `stated`. So is a rule you give with [an overrule](#overruling-a-decision). What the delegate adds is `inferred`: a rule it drew from an answer of yours that reversed a decision of its own. Both apply at once.
- **Which one wins.** When two disagree, a stated one wins over an inferred one, then the narrower wins, then the newer.
- **`add`** needs the rule, `--applies`, and at least one `--thread` that exists. It refuses a rule that an entry that applies holds word for word, and text with the shape of a secret.
- **`strike`** moves the entry below the heading Struck, with your name, the day, and the reason. No decision may cite it after that. Its number is never used again.
- **The commit.** Each commits the document on its own, unless you give `--no-commit` or the project sets `dashboard.autocommit: false`.
- **Who may.** Only you and the delegate add, and only you strike. flai and `flai guard` refuse every other agent, and a shell with `FLAI_ROLE` or `FLAI_STORY` set is taken for one. Every agent may list them.

You can also edit the document by hand, or on the dashboard. `flai check` reports `preferences.entry` on an entry with a field missing, a number used twice, or a thread the project does not have, and `preferences.secret` on text with the shape of a secret. While an entry has a problem it cannot be cited, and `add` and `strike` write nothing.

### Messages between stories

When your story and another one in progress or in review are about to change the same thing, ask the other story's agent directly with a message rather than opening a thread for the designer ([ADR-0120](../../design/adrs/0120-agents-of-two-open-stories-message-each-other-in-conversations-kept-under-wip.md)). A message goes from one story to another, and the messages between the two make a conversation.

```bash
flai message send S-0331 "I am changing flai/cmd/root.go. Will you leave it to me until I push?" --from S-0330
flai message send S-0331 "Who adds the docs row?" --about docs/operators/settings.md
flai message list --story S-0331          # the open conversations S-0331 is one of the two of
flai message show MS-0004
flai message reply MS-0004 "Yes, it is yours until you push." --from S-0331
flai message reply MS-0004 "Agreed; nothing to change here." --settled
flai message list --all                   # every conversation, the closed ones with why
flai message escalate MS-0004 "We both need flai/cmd/root.go this week." --from S-0331
flai message share MS-0009 --paths docs/users/flai.md "S-0330 changes Touches; S-0334 adds a section after it." --from S-0330
```

A conversation is one file under `wip/messages/`, `MS-0004-<slug>.md`, written in the main checkout. Its title is the first line of the first message, and the slug is made from it and cut as a work item's is ([Work items](#work-items)). The story a message comes from is `--from`, else `FLAI_STORY`, else the story in a `FLAI_AGENT` of the form `agent-S-0330`, else the story branch checked out, so in a story's worktree you can leave `--from` out. Both stories must be in progress or in review: a message to or from a story in any other state is refused with its state, and nothing is written. `--about` names a file or folder the conversation is about, relative to the repository root; give it once per path. The author is `--by`, else `FLAI_AGENT`, else the config author.

A reply comes from one of the two stories, and the conversation then awaits the other. `flai message list` shows, for each open conversation, the story it awaits.

Since S-0372 a reply that asks nothing, such as agreement or "the change does not break this story", is sent with `--settled` ([ADR-0154](../../design/adrs/0154-a-reply-may-settle-a-conversation-which-then-awaits-neither-story-and-flai.md)). The conversation then awaits neither story, so the other story's agent is not woken to answer it, and `flai serve` starts neither story's agent for it. The reply prints `MS-0004 is settled and awaits no one (2 entries)`. `flai message list` shows `settled` where it shows the story awaited, `flai message show` reads `open · settled` and ends the entry's heading with `(settled)`, and `--json` gives an empty `awaiting` and `settled` on each entry. The conversation stays open: the next message from either story, a `flai task done` notice among them, makes it await the other story again. Only a reply can be settled. When the answer asks something, or says the change breaks your work, send a plain reply. A conversation reads as closed once either story is done, cancelled, or archived, and a closed one takes no reply: send a new message to start another. Accepting or archiving a story closes its open conversations with the entry `Closed: S-0330 was accepted` or `was archived`.

When the two agents do not agree, either asks you with `flai message escalate MS-0004 "<reason>"`, saying what they could not agree (S-0332, [ADR-0121](../../design/adrs/0121-flai-tells-two-stories-of-a-trial-merge-conflict-or-a-grown-overlap-with-a.md)). It opens a thread on the escalating story that names both stories, gives the conversation's path, and quotes the reason, and you answer there. The conversation gets a message naming the thread, awaits the other story, and stays open. An escalation is refused from a story that is not one of the two, from a story no longer in progress or in review, on a closed conversation, and with an empty reason.

Messages are not threads. None appears in `flai thread list`, among the threads awaiting you in the MCP `inbox` or the dashboard's inbox, or in a narrative's `## Open questions`. Read them with `flai message list --all` and `flai message show`. A question for the designer is still a thread. Each command takes `--json`.

An agent works its story's conversations through MCP (S-0331): `message_send`, `message_reply`, and `message_get`, with `inbox` listing them under `messages` and `wait_for_events` waking on one ([Serving agents over MCP](#serving-agents-over-mcp)). It answers a message awaiting its story before it goes on with the paths the message is about, settled when the answer asks nothing (`message_reply` with `settled`), and asks you with `message_escalate` only when the two agents do not agree.

flai sends four messages itself. `flai serve` asks about a hold ([Asked about a hold](#asked-about-a-hold), below). A trial-merge conflict at sync and a claim grown into another story's are told in the pair's conversation (S-0332, above and [Touches](#touches)). When `flai task done` closes a task (S-0333), it messages each other open story whose claim covers a path the task's commit changed, naming the task, the commit, and the paths ([Closing a task](#closing-a-task)). The notice leaves out the paths sync regenerates, such as `design/issues/summary.md`, so a commit that changes only those tells no one. Its entry's heading ends in `(notice)`, which `flai message show` prints and `--json` gives as `notice` on the entry (S-0545). The told story's agent checks whether the change breaks its work, replies on the conversation, settled when it does not, and adjusts early where it can. It does not sync to get the change: the change is on the other story's branch, so `flai stream sync` brings it only once that story is accepted, and an `overlapped` change follows then.

`flai check` validates conversations. Its errors are `messages.front-matter` for front matter that does not parse or is not valid, `messages.duplicate-id`, `messages.filename` for a file name that does not start with its ID, `messages.story` for a story that does not exist, and `messages.unknown-field`. It warns `messages.closed` on a conversation stored open while one of its stories is archived, which a hand edit or an older flai left, and `messages.entries` on one with no dated entries. A story's close-out counts its own conversations as inside the story. The dashboard does not show messages yet; it follows in a later story.

#### Asked about a hold

A ready story held on overlap has no agent until it starts, so it cannot ask for itself. Since S-0334 `flai serve` asks for it ([ADR-0134](../../design/adrs/0134-flai-serve-asks-the-agent-of-a-story-in-progress-about-each-ready-story-it.md)). At each look, for each ready story held on overlap alone, not on `after` and not for having no touches, it messages each story in progress that holds it: by `flai`, from the held story, `about` the overlapping paths, with the held story's title and goal. It asks once per pair while the held story stays in ready. Since S-0551 a story is held on overlap only when the trial merge of the holding story's branch conflicts or cannot run ([Touches](#touches)), so flai asks only about those, and a clean trial needs no answer. The holding story's agent answers in one of three ways:

- **Narrow.** `flai touches S-0330 --remove <path>`, when its story will not change the path. The hold clears when the claims no longer overlap.
- **Share.** `flai message share MS-0009 --paths <path> "<split>"`, or the MCP tool `message_share`, when the two stories can change the paths apart. The split says who changes what. The overlap on those paths no longer holds, so the ready story can start.
- **Reply.** `message_reply`, or `flai message reply`, saying why the hold stands. The ready story waits until the holding story moves to review, is cancelled, or is sent back, or until a trial merge of its branch comes out clean. Nobody answers for the ready story until it starts, so the reply awaits no one.

`--paths` is repeatable or comma separated, each path from the repository's root, and each must overlap both stories' claims. Only the holding story's agent, writing for it, or you, as the holding story's owner, may share; `flai guard` refuses a sub-agent. A share on a closed conversation, with an empty split, or with no path is refused, and nothing is written. The share is kept in the conversation's front matter under `shares`, with who shared and when, and the conversation gets an entry with the split. `flai message show --json` and `message_get` show it. `--json` prints the conversation as `flai message show --json` does.

A share holds while both stories stay in ready, in progress, or in review. It ends when either story leaves them, or when the held story goes back to backlog before it starts. `flai board`, `inbox`, `wait_for_work`, `flai story start`, and `flai serve` all read it the same way, and a hold that a share clears in part names only the paths still held ([Touches](#touches)). When `flai serve` starts the held story on a share, its prompt names the conversation, the shared paths, and the split, and its first `inbox` lists the conversation under `messages`. A share changes no claim: the trial merge at sync and the notice at acceptance still report the overlap, so a split that does not hold is still caught.

### Changing an item after it was made

```bash
flai edit S-0085 --show                         # the fields, the body below the heading, and the hash
flai edit S-0085 --title "A better name" --autocommit
flai edit S-0085 --nature improvement --tag dashboard --tag cli --touches flaiover/src
flai edit S-0085 --parent E-0004                # an open epic for a story, an open story for a task
flai edit S-0085 --body-stdin --hash <hash> < body.md
flai edit S-0085 --clear-tags --clear-touches
flai edit S-0085 --after S-0084                 # hold it until S-0084 is done; --clear-after lets it go
flai edit T-0679 --after T-0677                 # a task's plan: the tasks of its story it waits for
flai edit S-0085 --topics logging               # what it is about; --clear-topics removes them
flai edit S-0085 --harness claude-code --model claude-sonnet-5 --agent-config effort=high
flai edit S-0085 --no-draft --revenue-per-week 800   # finalize a draft and give a cost of delay input
```

`flai edit` changes what an item says about itself: title, nature, tags, touches, parent, a story's or epic's `topics`, a story's or a task's `after`, a story's agent, a story's draft flag and forecast, a story's or epic's cost of delay (see [Drafts, cost of delay, and forecasts](#drafts-cost-of-delay-and-forecasts)), and the body below its heading, any of them together. What is the item's state stays with its own commands: the status with `flai move`, blocking with `flai block`. A closed or archived item is refused.

A story given another epic with `--parent` moves the epic it joined as though the story had just entered it from backlog, and the epic it left as though the story had been cancelled out of it: either goes forward, never back, and never to done. `flai edit` prints each move, indented, as `E-0004 → in-progress, following S-0085`, and `--json` lists them in `followed`.

A title lives in several places, and a retitle keeps them in step: the front matter, the heading, the file's name, the line in the parent's list, the story's narrative, and links to the old file name under design, docs, and wip (from a story's worktree only under wip, because design and docs there are another branch's). With `--hash`, the one `--show` printed, a change someone made meanwhile is a conflict (exit 3) and nothing is written. The rules of `flai check` a work item write can affect run before and after, with the change in place, scoped to the item's story as `flai check --story` scopes it ([ADR-0197](../../design/adrs/0197-a-checked-edit-of-a-work-item-refuses-only-a-new-finding-inside-its-story-s.md), [ADR-0264](../../design/adrs/0264-a-checked-write-of-a-work-item-runs-only-the-rules-the-write-can-affect-before.md)). They lint the files the edit writes and the story's own item, task, and narrative files. A finding the change introduces inside the story, or an error on the item, refuses it, every file is put back, and the findings are printed (exit 4). A checked edit holds a lock while its check runs, so another checked write waits for it, and a lock it cannot take within 30 seconds refuses the edit with nothing changed ([ADR-0275](../../design/adrs/0275-a-checked-edit-of-a-work-item-holds-the-checked-write-lock-from-its-first-save.md)). A new finding outside the story does not refuse the edit: `--json` lists it in `warnings`. A finding on a file the edit neither writes nor reads, such as another story's task that another agent is writing, is not found at all; `flai check` reports it. One the scoped check leaves out, such as on another open story's narrative, is neither. An epic has no story, so its edit refuses only a new finding on a file it wrote. What is simply not allowed, a nature there is not, an epic as a task's parent, is said as a `rule:`. `--autocommit` commits every file the edit touched in one commit; nothing is pushed.

Agents connected over MCP are told of an edit someone else made, as a change of kind `edited` that names what changed. That comes from a small log under `.flai-cache`, outside git, like an agent's read marker: hand edits of a file are not reported, as before.

They are also told when an accepted story changed paths their own story claims, outside the shared paths, as a change of kind `overlapped` on their story. `cause` is the accepted story and `to` lists the paths. The agent syncs its story and runs its tests again before it goes on. See acceptance, below. The agent of a story in review does nothing with it: `flai serve` rebases the story itself ([Accept and release](#accept-and-release)).

When main moves by paths a story in progress changes, `flai serve` syncs the story itself, with `flai stream sync` in its worktree as `flai`, once per head of main, while the worktree has no uncommitted changes, no job of the story runs or is asked for, and no rebase waits there ([ADR-0401](../../design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md)). A story with a passing `flai verify` is synced when main's paths overlap its change set, as the acceptance judges them. A sync that stops on conflicts is aborted, so the branch is as it was and no rebase waits under the agent; its next `task_done` or `flai stream sync` meets the same stop, and hands it to the merger or keeps it. An edit the agent made to a tracked file while the sync ran is kept across the abort ([ADR-0428](../../design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md) §5): flai puts it back, not staged, or, when it does not apply, keeps it as a patch under `.flai-cache/agents/S-nnnn/sync-edits/`. An edit to a path in conflict, or one the agent staged, is lost. When flai cannot keep the edits, it aborts nothing, and the rebase waits in the worktree. A sync git stops with no path in conflict, as when it cannot sign a commit, is aborted too. The summary then says that git stopped it with no path in conflict, and what git said, or that git gave no reason. The agent's next sync meets the same stop until what stops git is cleared. Its agent is told by a change of kind `synced`, beside `overlapped`: `cause` is main's new head, `to` the paths, and the summary says what landed and whether the sync rebased the branch onto a commit, stopped on paths and was aborted, or did not run, and why. After a stop, the summary also names each file put back, each patch kept, and a rebase left waiting: look at each of those files before going on. On a stopped sync the agent runs `flai stream sync` at once. `flai serve journal` lists each sync, and each story it left alone, under `stream.synced`, and `.flai-cache/syncs.jsonl` keeps them. Since S-0244 an `overlapped` change whose `cause` is a story in progress, not an accepted one, means a write grew the two stories' claims to overlap on `to` ([Touches](#touches)): the story whose claim grew has messaged the other in their conversation, and the agent agrees there with `message_reply` which of the two changes those paths first, before it changes them, and narrows its touches if it can (S-0332).

### Ticking acceptance criteria

```bash
flai criteria list S-0282                     # the criteria, numbered, ticked or not
flai criteria tick S-0282 1 3                 # tick the first and the third
flai criteria tick S-0282 1,3 --autocommit    # the same, committed
flai criteria tick S-0282 2 --commit HEAD --file flai/cmd/criteria.go --test "TestCriteriaList"   # an agent's tick, with its evidence
flai criteria tick S-0585 2 --task T-2001     # a formula's instance: the step's task
flai criteria untick S-0282 2
flai criteria waive S-0282 3 --reason "only the real cluster shows it"   # yours alone
flai criteria unwaive S-0282 3
```

A story's acceptance criteria are the checkboxes under its `## Acceptance criteria` heading. `flai criteria` names them by number, from 1, in the order they appear, as `list` prints them. `tick` and `untick` change those boxes and nothing else in the file, with the checks `flai edit` makes: a closed or archived item is refused (exit 4), as is a finding the change introduces inside the story ([Changing an item after it was made](#changing-an-item-after-it-was-made)), a change made meanwhile is a conflict with `--hash` (exit 3), and a number with no box is refused and nothing is written. Agents connected over MCP are told the criteria changed.

The story's agent ticks a criterion once it has verified it, never by editing the file. A task sub-agent says which criteria its task meets; the story's agent ticks them after its review. `flai move` to review refuses a story with a criterion neither ticked nor waived, and names each ([ADR-0379](../../design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md)); the move to done refuses one too ([ADR-0406](../../design/adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md)). In a project with a kluster, the refusal at review also says whether the story's namespace was deployed and checked at its head ([What flai says of the namespace before review](#what-flai-says-of-the-namespace-before-review)). The MCP tool `criteria_tick` and the dashboard's `POST /api/items/<id>/criteria` make the same change.

#### The evidence a tick carries

An agent's tick carries its evidence: what shows the criterion met ([ADR-0404](../../design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md)). `flai criteria tick` takes it as flags, and gives the same evidence to every criterion the command names:

- `--commit <rev>`, the commit that meets it, a hash or a revision such as `HEAD`. flai keeps it as its full hash in the story's worktree, and refuses a commit that worktree's git does not know.
- `--file <path>`, each changed file that meets it, as a path from the repository root. Give it once for each file.
- `--test "<what>"`, the test or check that shows it, on one line.
- `--task <T-nnnn>`, for a formula's instance alone, a story with `formula:`, in place of the other three: the task of the criterion's step, once it is done or cancelled.

An agent's session, one `flai serve` started or one with `FLAI_ROLE` or `FLAI_STORY` set, needs the three, or `--task`; a tick without them is refused, naming the criteria, and nothing is written. The MCP tool `criteria_tick` needs the same, as an `evidence` entry for each criterion it ticks. Your own tick, in your shell or with the dashboard, needs none, but evidence you give is kept. Ticking a ticked criterion again with evidence replaces its evidence. Unticking a criterion, or changing its words, drops it.

flai keeps the evidence in the story's front matter, under `evidence`, with who ticked and when. `flai criteria list` prints it under each ticked criterion, its `--json` gives it as each criterion's `evidence`, `flai show` prints a line for each, and the MCP `item_get` returns it. The dashboard's review page shows it.

An agent ticks through `flai criteria tick` or `criteria_tick` alone: an agent's `flai edit --body-stdin`, or `item_edit`, that leaves a criterion ticked whose words were not ticked before is refused, naming the criteria, and nothing is changed. Unticking in the body is not refused, and neither is your own edit.

`flai move` to review also refuses a story whose ticked criterion's evidence no longer holds at its branch's head: a commit that is not the head or an ancestor of it, a file the branch no longer changes against the main branch, or a task that is not one of the story's or is not done or cancelled. It names each criterion and why. A sync rebases the branch and renames its commits, so this is what follows a close-out: check each criterion again at the head, and tick it again with evidence from the head, such as `--commit HEAD`. A check git cannot answer warns, and the story moves. A ticked criterion with no evidence, such as yours, is not refused for it, and the move to done does not judge the evidence. `flai formula stop` records the step's task as the evidence of each criterion it ticks.

#### Waiving a criterion

Some criteria cannot be verified where the agent works. The agent then leaves the criterion unticked, says why in the story's notes, and asks you on a thread, which waits for you in the inbox. The story stays in progress until you decide.

- **To let the story pass without it**, run `flai criteria waive <story> <n>... --reason "<why>"`, or use **Waive** on the story's page in the dashboard, then resolve the thread or answer it. The waiver records the criterion, your reason, your name, and the time in the story's front matter. On the thread itself, the dashboard's **Waive criteria 2, 3** waives everything the thread asks for in one click.
- **While the delegate is on**, it may waive the criterion for you, on that thread alone, or answer with what the agent is to do ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) §5). The waiver says `by delegate` and names the thread. If you disagree, [overrule the decision](#overruling-a-decision), which ends the waiver and gives the agent your answer, or end it alone with `flai criteria unwaive`. To keep waivers for yourself, turn the class off: `flai manifest set roles.delegate.permissions.waivers=false`.
- **To refuse**, answer the thread with what the agent should do instead, or resolve it with that as the reason: `flai thread resolve TH-nnnn --reason "<what to do>"`.

Resolving a thread never waives. A thread that asks for a waiver names its criteria, and `flai thread show` prints what became of each. While one is neither ticked nor waived and nobody has answered the agent, `flai thread resolve` without `--reason` is refused, since the story would stay held and the agent would have to ask you again ([ADR-0408](../../design/adrs/0408-a-thread-names-the-criteria-it-asks-the-operator-to-waive-and-resolving-it.md)). The entry that resolves the thread says which criteria are waived and which are not.

A waived criterion holds neither the review nor the acceptance: the story is approved, validated, landed, and published as if it were ticked ([ADR-0406](../../design/adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md)). Its box stays unticked and the waiver stays beside it, in the archive too, and `flai check` reports no `story.unchecked` for it on a done story. A criterion neither ticked nor waived still holds the story. `flai criteria list` and `flai show` print each waiver, after the criterion is ticked too, and the MCP `item_get` gives the story's agent the same under `waivers`. `flai criteria unwaive` ends one, and so does changing the criterion's words: the story is then held again until you waive the criterion or it is ticked.

Only you run `flai criteria waive`. `flai guard` and the command itself refuse every agent `flai serve` starts, the orchestrator and the delegate included. A project that wants a warning in place of the refusal gives the rule `{rule: criteria-ticked, severity: warn}` in its workflow file ([Change the board](../operators/runbooks/change-the-board.md)).

### Serving agents over MCP

```bash
flai mcp          # an MCP server on stdio; agents start it, you do not
flai mcp start    # the same server over HTTP, for an agent that cannot start a process here
```

`flai mcp` gives an agent session a typed, low-latency view of the repository. Register it once per project in `.mcp.json` (new projects get this from the template):

```json
{ "mcpServers": { "flai": { "command": "flai", "args": ["mcp"] } } }
```

The server works as the agent `FLAI_AGENT` names, or as `--agent` names when given: `flai mcp --agent agent-S-0104`. `flai serve` starts the agents it starts that way, so a `FLAI_AGENT` that an agent's own settings put into the server's environment (Claude Code's `env` in `.claude/settings.json` does that) cannot make every agent one name.

Started in a folder that is not itself a project, such as `~/git`, `flai mcp` serves every system-flow project in that folder and up to three levels below it ([ADR-0036](../../design/adrs/0036-a-folder-that-is-not-a-project-is-served-whole-by-flai-mcp-and-flai-dashboard.md)). One agent started there works across all of them. `inbox`, `wait_for_work`, and `wait_for_events` cover every project and say which one each thing is in, and every other tool takes `project`: a key `inbox` lists, or the project's folder. A project created or imported below the folder joins within a few seconds. Started in a folder with no project below it at all, the server still starts and says there is none yet. Over HTTP (`flai mcp start` and the rest) it still serves one project, so run those in the project.

| Tool | What it does |
|------|--------------|
| `inbox` | (Since S-0181 `flai_outdated`, on every call while it is true: the flai serving the agent is older than the newest flai release in the project's history, with `running`, `newest`, and the `upgrade` command.) (Since S-0534, [ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) §5, `budget`, on every call while it holds one: each provider, or harness program and login (S-0720), this host is out of budget on, with `provider` (its key), `limit`, `status`, `since`, `until`, the reset time, and `probing` while a probe runs to learn whether the limit has reset. It is read from the host's `budget.json` beside flai's configuration, the same for every project; the folder form carries it once, and the inboxes `story_start` and `task_done` carry it too. While yours is listed, do not retry or start work that calls the model in a loop: write your narrative's Current state and Next steps with `stream_state` and end, and `flai serve` starts you again once the limit resets.) (Since S-0085 `changes` also reports `edited`: someone changed an item's title, fields, or body with `flai edit` or from the dashboard, and `to` names what. Since S-0132 it reports `overlapped`: a story was accepted, `cause`, that changed paths this story claims, `to`. Since S-0244 `cause` may be a story in progress whose claim and this story's grew to overlap on `to`: the story whose claim grew has messaged the other in their conversation, so agree with its agent there (`message_reply`) who changes them first, before you change them, S-0332.) (Since S-0535, [ADR-0211](../../design/adrs/0211-the-orchestrator-s-trigger-vocabulary-gains-the-events-moved-thread-planned.md), four kinds more. `planned`: a planner's run on `id` wrote the items `to` names. `ready-empty`: the count of ready stories not held on `after`, `to`, fell below the in-progress room, with `fields.room` and `fields.limit` (since S-0673, [ADR-0279](../../design/adrs/0279-ready-empty-counts-only-the-ready-stories-not-held-on-after-and-a-move-of-a.md): a story held on overlap alone still counts, since a trial merge may clear it at the next look); once per draining, and never with no in-progress limit. `release-due`: accepting the story `id` changed what `flai release --evaluate` answers, with `fields.before` and `fields.after`. Since S-0532, [ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) §6, `agent`: the run of an agent `flai serve` runs came to `to`, `started`, `ended` (on its own, its work done or waiting for an answer), `failed` (it could not be started, ended without its work done, or ended on the usage limit), or `stopped` (by the operator); `id` and `title` are the item the run is on, or, for the orchestrator, the analyzer, the curator, the delegate, or a project role, the role's name with `type` `role`; `by` is the agent; `fields` hold `role`, the run's kind, and `why`, in the serve journal's words; you are not told of your own runs. `flai serve` and `flai accept` log these four in `.flai-cache/events.jsonl`, and a story's agent may let them pass. `thread`: a thread now awaits you, or, in the orchestrator's role, the operator, a reply on a thread you own among them (S-1063); `to` says whom, `by` wrote its newest entry, `cause` is its story or path, and `fields` hold `awaits` and `on`. Read it with `thread_get` and answer with `thread_reply`.) (Since S-0331 `messages`: your story's open conversations with other stories' agents, each with `id`, `title`, `with` (the other story), `about`, `updated`, `entries`, `last` (the newest entry: `at`, `author`, `story`, `text`), and `awaiting`, `you` when it awaits your story, else `other`. Absent when the session has no story of its own or no open conversation; `awaiting_you` counts threads only.) (Since S-1062 `answered`: each thread you, as your story's agent, opened on the story, a task of it, or its narrative that is answered and not resolved: its newest entry, flai's notices aside, is someone else's answer, or a confirmation of a recommendation by the operator or by flai serve's timeout, and you have written nothing since. Each has `id`, `on`, and `line`, which says who answered and when, and to resolve it with `thread_resolve` and a reason naming the answer and what you did once you have carried the answer out, and that the move to review resolves it otherwise ([Moving work](#moving-work)). Absent when there are none, or the session is not that story's agent; `story_start` and `task_done` carry it too.) Threads awaiting the agent (since S-0453, [ADR-0181](../../design/adrs/0181-a-thread-awaits-an-agent-only-when-the-agent-takes-part-in-it-or-it-is-on-the.md), `awaiting: you` only when the agent is among the thread's participants, or the thread is on the agent's own story or one of its tasks, or, since S-1063 ([ADR-0407](../../design/adrs/0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md)), the agent owns it, and the last entry is not the agent's; a thread on a started story is its story's agent's, and any other is its opener's when that is the orchestrator, a planner, or a project role's run, so the owner sees each reply on its threads; a recommendation that awaits your confirmation awaits you, not the agent that opened the thread, nor the agent of the story it is on, whoever opened it; any other open thread reads `operator` when it awaits you, the operator, a recommendation pending or its last entry by neither the project's nor its story's `owner`, else `other`; `awaiting_you` counts `you` only; `story` filters, `all` includes the rest, and the orchestrator's `inbox` lists the `operator` ones without it), `ready`: the stories ready to pull, in pull order, with `can_pull`, false while the in-progress limit is full or review is at or over its limit, and `pull_hold` saying which, and `held` with why on a story the claim of a story in progress holds, and `changes`: what others did to work items since this agent last looked (moved, blocked, unblocked, pull order changed), each reported once. `unpublished`: the IDs of accepted items no release has covered yet, as information; publishing them is the operator's, or an agent's the operator asks (S-0195, ADR-0067). `inbox` itself counts no thread in place of listing it and shortens no entry: `threads_omitted` and `entries_shortened` appear only in the inbox `story_start` and `task_done` carry (S-0450, ADR-0179) |
| `board` | The board as `flai board --json` prints it, a held ready story with `held` and why, a story with tasks with their counts in `tasks`; `all` adds epics and tasks |
| `thread_get`, `thread_open`, `thread_reply`, `thread_resolve` | Read, start, answer, and close threads as the agent (`FLAI_AGENT`). `thread_open` takes `operator_only`, `ask_waiver`, `needs_credential`, and, from the orchestrator, `ask_acceptance`, as `flai thread new` does, and `thread_get` gives `needs_credential`, `left`, `waiting_act`, and `acceptance_ask` |
| `thread_decide` | The delegate's decision on a thread in your place: `id`, `confirm` or `answer`, `verdict`, `classes`, `passed_over`, `reason`, `source`, and `act` or `no_act`, as `flai thread decide`. Or its leave of the thread to you: `needs_credential`, or `leave` with `classes` and `reason`. Every other caller is refused ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)) |
| `message_send`, `message_reply`, `message_get`, `message_escalate`, `message_share` | Start a conversation with another open story's agent (`to`, `text`, `about`), answer one (`id`, `text`, and `settled` for a reply that asks nothing, S-0372), read one (`id`), and ask the operator on a thread when the two do not agree (`id`, `reason`, S-0332, [ADR-0121](../../design/adrs/0121-flai-tells-two-stories-of-a-trial-merge-conflict-or-a-grown-overlap-with-a.md)), as `flai message send`, `reply`, `show`, and `escalate` do; `message_share` shares paths with a ready story your story holds (`id`, `paths`, `split`, S-0334, [ADR-0134](../../design/adrs/0134-flai-serve-asks-the-agent-of-a-story-in-progress-about-each-ready-story-it.md)), as `flai message share` does; `message_escalate` answers `thread` and `conversation`, and the others answer the conversation as `flai message show --json` prints it (S-0331, [ADR-0120](../../design/adrs/0120-agents-of-two-open-stories-message-each-other-in-conversations-kept-under-wip.md)). Send, reply, escalate, and share write as the session's own story, `FLAI_STORY`, else the story in an `agent-S-nnnn` name, else the story branch checked out; no argument names another, and a session with none is refused with nothing written. `message_get` needs no story. `flai guard` refuses a sub-agent `message_send`, `message_reply`, `message_escalate`, and `message_share` ([Messages between stories](#messages-between-stories)) |
| `item_get`, `item_move` | Read an item with its children, a story's agent and the project's default, a story's task `plan` when it has tasks (see [Planning a story's tasks](#planning-a-storys-tasks)), and the hash of its file, and its `draft`, `cost_of_delay`, and `forecast` with the `currency`, and a story's `waivers`, the criteria you [waived](#waiving-a-criterion), and `evidence`, and a story's `pull_request` once `flai serve` has read it (see [Checks, reviews, and the send back](#checks-reviews-and-the-send-back)), and, in a project with a kluster, a story's `kluster`, what its namespace shows at its head, with `kluster_error` when that cannot be read (see [What flai says of the namespace before review](#what-flai-says-of-the-namespace-before-review)); transition it with the workflow rules, and, in such a project, a move to review warns as `flai move` does. Moving a story or epic to done is refused: acceptance is yours. So is moving a draft to ready: finalizing is yours |
| `item_new`, `item_edit` | Create an epic, a story (with an `agent` over the project's default), or a task; change an item's own words, as `flai edit` does: `agent` replaces a story's agent whole and `clear_agent` removes it, `after` sets what an item waits for, a story's stories or a task's tasks of the same story (a creation that sets it, or that gives a `body`, is checked as `flai story new --body-stdin` is: a finding the item introduces, such as a missing section or a markdown lint rule, refuses it and leaves nothing), on an edit replacing them, and an empty list removes them, and the `hash` from `item_get` refuses a change made meanwhile. `draft` makes a story a draft, and `draft: false` is refused. `cost_of_delay` and `forecast` set the keys given; `clear_cost_of_delay` and `clear_forecast` remove them, and to remove one amount the agent clears the cost of delay and gives the keys to keep. Neither commits: the agent commits with its work |
| `criteria_tick` | Tick and untick a story's acceptance criteria by number, `tick` and `untick` naming them as `flai criteria list` does, with the `hash` from `item_get` and an `evidence` entry for each criterion it ticks, `n` with its `commit`, `files`, and `test`, or a formula step's `task`; returns the criteria after, each ticked one with its evidence. Nothing is committed. Sub-agents, the planner, and the orchestrator are refused it ([Ticking acceptance criteria](#ticking-acceptance-criteria)) |
| `stream_state` | Write a story's narrative's `## Current state`, `## Next steps`, and `## Context`, and append to its `## Decisions` and `## Open questions`, as `flai stream state` does: `story`, with at least one of `current`, `next`, `context`, `decisions`, and `questions`; an empty one leaves its section as it is. `decisions` and `questions` are lists, each entry one bullet, a question dated today and placed above the threads block. This is how an agent in a container, whose `wip/` is read-only, records them. Nothing else in the narrative changes, and nothing is logged or committed. Returns `story`, `path`, `written`, `updated`, and `changed`. A story not in progress or in review, one with no narrative, and text the markdown lint rejects are tool errors ([Agent narratives](#agent-narratives)) |
| `story_start` | Start a ready story in one call, as `flai story start --json` does: `story`, and `budget` for the pack's size. Moves it to in-progress as you, opens its narrative and its branch in its worktree, primes it, and reads your inbox, listing only the threads on the story and its tasks and counting the others in `threads_omitted`, which `inbox` lists. Answers `story`, `followed`, `worktree`, `branch`, `from`, `pack`, and `inbox` in at most 40,000 bytes: `pack` is part 1 of the pack, or only its header when part 1 does not fit, and the rest is read with `prime`; a thread's entry shortened to fit is counted in `entries_shortened` and read whole with `thread_get`. A story that is not ready, or is held, an overlap holding it only when a trial merge conflicts or cannot run ([Touches](#touches)), is refused and nothing changes; one in progress already was pulled by another agent: call `wait_for_work` again. A refusal and a failed step are tool errors ([Starting a story](#starting-a-story)) |
| `task_done` | Close a task in one call, as `flai task done --json` does: `task`, the commit `message`, needed only when there is something to commit, and `log` for an entry other than its subject line. Commits the task's own paths and lists in `left` those it leaves for other open tasks, messages each other open story whose claim covers a path the commit changed (`told`), syncs, moves the task to done, logs, widens touches, checks the story, and reads the inbox, stopping at the first step that fails; the answer says which in `stopped`, and a stop is an answer, not a tool error. The inbox lists only the threads on the story and its tasks and counts the others in `threads_omitted`, which `inbox` lists, and the answer is at most 40,000 bytes, its oldest changes left out first and then its threads' last entries shortened, counted in `entries_shortened` and read whole with `thread_get`; `answered`, as `inbox` gives it, is never cut ([Closing a task](#closing-a-task)) |
| `verify` | Since S-0546, ask flai serve for a story's close-out job, as `flai verify --job` does: `story`, `message`, the commit message the close-out commits with, `all`, and `fresh`. It runs nothing in the server and answers at once: the job's id (`started`, or `running` when a job of the story was running already), or, at a clean commit the verify record holds a passing verdict for, that verdict with `recorded` true, its `commit`, and `ran_at`. Hold `wait_for_events` until it reports `verified` for the story, then read the result with `flai verify S-nnnn --last`. A request flai serve does not take within ten seconds fails the call. When the answer says flai serve is not running, run the close-out script, or `flai verify`, yourself; when it says flai serve runs, naming its process, call `verify` again ([The close-out job](#the-close-out-job)). For a story in review whose rebase waits for its agent, the call also continues the rebase ([A stopped rebase and the close-out](#a-stopped-rebase-and-the-close-out)) |
| `kluster_deploy`, `kluster_teardown` | Since S-0660, ask flai serve to deploy your own story at its branch's head into its kluster namespace, or tear the namespace down, as `flai kluster deploy S-nnnn --job` and `flai kluster teardown S-nnnn --job` do: `story`, optional, your own story, and `wait_seconds`, 0 to 45. It runs nothing in the server and answers at once: `answer`, with the job's id, the jobs `ahead`, `started`, and the log folder; with `wait_seconds`, `job`, its state, and `ended`. A refusal is the call's error, saying why and what to do. Hold `wait_for_events` for the `kluster` event of your story. A sub-agent cannot call them ([A story's agent deploys its story before review](#a-storys-agent-deploys-its-story-before-review)) |
| `kluster_checks` | Since S-0661, ask flai serve to run the project's checks against your own story's kluster namespace as it is deployed, as `flai checks run S-nnnn --job` does: `story`, optional, your own story, and `wait_seconds`, 0 to 45. It answers at once, as `kluster_deploy` does; with `wait_seconds`, the run's outcome, each check's name, outcome, exit code, and log, and the check it failed at. It is refused while the namespace is not deployed at your branch's head with a deploy that passed: deploy first with `kluster_deploy`. A sub-agent cannot call it ([A story's agent checks its story before review](#a-storys-agent-checks-its-story-before-review)) |
| `issue_story` | Make a backlog story from an open issue, as `flai issue story` does: a draft carrying the issue's cost of delay inputs, and linking the analysis reports the issue names, named in the issue's Remediation section. `id` is the issue, `epic` puts the story under an epic, and `story` reads the issue from that story's worktree and commits it, naming the new story, on that story's branch, with `trailers` ending the commit's message. Returns the story's `id`, `title`, `nature`, `path`, `draft`, and the `issue`, and with `story` the `issue_commit`, the `touches_added`, or an `issue_commit_error`. A closed issue, or one an open story already links, is refused, naming that story. The new story is not committed, nor, without `story`, is the issue ([Record recurring friction](#record-recurring-friction)) |
| `issue_new`, `issue_bump` | Record an issue, or another occurrence of one, as `flai issue new` and `flai issue bump` do (S-0224): `title` and `class`, or the issue's `id`, with `cost`, `note`, and `story`; `revenue_per_week`, `penalty_per_week`, `time_lost_per_cycle`, and `evidence` for its `## Impact`; and `report`, the analysis report under `design/analysis/` that found it. With `report`, `issue_new` bumps an open issue of the same title, or leaves one that already names the report. The issue is written in the recording story's worktree when it has one, else in the project, and `summary.md` is regenerated. Returns `id`, `title`, `count`, `path`, `story`, and `outcome` (`opened`, `bumped`, or `already recorded`). Text the project's markdown lint rejects is refused, naming each finding's line and rule, and nothing is written: put a pattern, a URL, or an address in backticks ([Record recurring friction](#record-recurring-friction)). Without `commit`, nothing is committed; with it, see `commit` below. The analyzer files its findings with them ([Running the analyzer](#running-the-analyzer)) |
| `issue_close` | Close an open issue, as `flai issue close` does (S-0275): `id` and `reason`, what closed it, with `story`, the story closing it. The issue is closed in that story's worktree when it has one, else in the project, and `summary.md` is regenerated. Returns `id`, `title`, `count`, `path`, `story`, and `outcome` `closed`. A closed or missing issue is refused and nothing is written, and so is a `reason` the project's markdown lint rejects, as for `issue_new` ([Record recurring friction](#record-recurring-friction)) |
| `adr_new` | Record an architecture decision, as `flai adr new` does (S-0275): `decision`, the decision as one sentence, with `status`, `supersedes`, `refines`, `body`, and `story`. Numbered from the whole repository, written in the story's worktree when it has one, else in the project. Returns `id`, `title`, `status`, `path`, `changed`, every file written, and `story`. A sub-agent may call it without `commit` ([Record a decision](#record-a-decision), [Sub-agents](#sub-agents)) |
| `commit` on `issue_new`, `issue_bump`, `issue_close`, and `adr_new` | Record from a story in one call, as `--commit` does (S-0275): the files the tool wrote, and only those, are committed on `story/S-nnnn` in the story's worktree as `docs: [S-nnnn] ...`, with `trailers` (such as `Co-Authored-By:` lines) ending the message, and added to the story's touches. The answer gains `commit` (`hash`, `subject`, `paths`) and `touches_added`. Refused, with nothing written, when no story resolves, the story has no worktree, its worktree is not on its branch, or a rebase is unfinished there |
| `doc_get` | A markdown document under the design, docs, or wip folders; nothing else in the repository is served. With `heading`, only that section and the sections below it, with its heading path and line ([Read design on demand](#read-design-on-demand)) |
| `doc_search` | The sections of the design and docs folders, the conventions among them, that rank highest against `query`: at most 20 (`limit` for fewer), each with its path, the document's title, its heading path, line, first lines, and size ([Read design on demand](#read-design-on-demand)) |
| `prime` | A story's context pack, as `flai prime --story <id> --json` prints it, in parts of at most 40,000 bytes, `part` choosing one (default 1) and each result giving `part` and `parts` ([Reading the pack in parts](#reading-the-pack-in-parts)), fitted to `budget` (default the project's `prime.budget`, else 80 KB): its topics, the conventions with the sections those topics leave out taken out, what the story names whole (a large document it names only by a path written out as a brief), briefs of the design and tech files and the ADRs its topics and one link step select, ranked sections to fill the budget, each with its reason and size, and a catalog of the rest, to read with `doc_get` and a `heading` when needed; with `role` (`explore` or `verify`), the smaller pack for a sub-agent ([Sub-agents](#sub-agents)); with `role` `plan` and `epic` or `story`, or `role` `orchestrate` or `analyze`, a strategic agent's pack ([The planner, the orchestrator, and the analyzer](#the-planner-the-orchestrator-and-the-analyzer)); with `role` `orchestrate` and `reasons`, the orchestrator's pack for its run's reasons ([Primed for its reasons](#primed-for-its-reasons)) ([Prime a session](#prime-a-session)) |
| `who_touches` | In-progress and in-review items whose `touches` cover a path |
| `shared_paths` | The shared paths, `claims.shared` in `system-flow.yaml`, as `shared`, and as `invalid` each pattern that is not valid, with the reason. Given `paths` (paths or touches entries) or `story` (a story's ID, whose claim is checked entry by entry), `entries` says of each whether it lies inside a pattern and which, as `flai shared check` does. A read, open to every agent ([Shared paths](#shared-paths)) |
| `shared_paths_edit` | Remove the patterns in `remove`, then add those in `add`, as `flai shared remove` and `add` do, and return `added`, `removed`, and `shared`, the list after the change. Nothing is committed. Yours alone: `flai guard` refuses it to every sub-agent and every session `flai serve` starts, and tells the agent to ask you on a thread ([Shared paths](#shared-paths)) |
| `subprojects` | The sub-projects, `projects` in `system-flow.yaml`, as `flai subproject list --json` prints them: each one's `name`, `path`, `kind`, `tags`, whether its `folder` is there, and its `components` and `install`. It reads the calling session's story's worktree when the story has one, else the main checkout, and `story` names the story. A read, open to every agent ([Manage sub-projects](#manage-sub-projects)) |
| `subproject_edit` | Add, change, or remove a sub-project: `op` is `add`, `set`, or `remove`, with `name` and, as the op takes them, `new_name`, `path`, `kind`, and `tags` (on `set`, an empty list removes the tags). It runs `flai subproject <op> --json` in the calling session's story's worktree when the story has one, else in the main checkout, so a missing folder is created with its `README.md` as the command creates it, and returns what the command prints, the files written from the project root, and `story`. A refusal writes nothing. Nothing is committed. A story's agent calls it; `flai guard` refuses it to every sub-agent, the planner, the analyzer, and the orchestrator while `orchestration.permissions.edit_subprojects` is off ([Manage sub-projects](#manage-sub-projects)) |
| `order_by_policy` | The ready column's order by `policy` (`cod`, `wsjf`, `throughput`, or `fifo`; the project's `orchestration.policy` when left out), as `flai order --by <policy> --json` prints it, with each story's figure. It never writes the order ([Ordering by a policy](#ordering-by-a-policy)) |
| `promote_candidates` | The backlog stories that could go to ready and why each other one cannot, as `flai promote --candidates --json` prints them; `limit` caps the candidates. It writes nothing ([Ordering by a policy](#ordering-by-a-policy)) |
| `versions` | The published releases of flai and of the dashboard, each newest first (S-0298). flai's mark the one the server runs, the newest, and any below the project's `flai.minimum`; the dashboard's mark the newest. It installs and deploys nothing: that is yours, with `flai host upgrade --version` or `flai dashboard upgrade --published --tag` on the host, or the dashboard's Updates page ([Upgrade](#upgrade)) |
| `release_evaluate` | Whether the release policy is met, with its figures, as `flai release --evaluate --json` prints it. It releases nothing ([Whether a release is due](#whether-a-release-is-due)) |
| `release_publish` | For the orchestrator, while you give it `publish`, and for your assistant, while you give it `publish_repos`: publish what is accepted and not yet released, as the board's Publish does, when the release policy allows it, with a one-sentence `reason`. It refuses, changing nothing, when the policy is not met, when `whole_epics` holds the batch back, under `judgement` without a reason, and while the `push` host action is off. Returns the versions, tags, and items released ([When the orchestrator publishes](#when-the-orchestrator-publishes)) |
| `accept` | For the orchestrator alone, while you give it `accept_reviews`: accept a story in review with `story`, `verified`, the commit its verifier checked, and `evidence`, or preview the acceptance and its blockers with `dry_run`. It runs `flai accept --by orchestrator` on your host with your host configuration, wherever the orchestrator runs, and answers its result; a refusal comes back as the tool's error ([When the orchestrator accepts](#when-the-orchestrator-accepts), [ADR-0278](../../design/adrs/0278-the-orchestrator-accepts-through-an-mcp-tool-that-runs-flai-accept-on-the-host.md)) |
| `queue_add` | For the orchestrator alone, while you give it `accept_reviews`: enqueue a story in review it has verified in the merge queue, with `story`, `verified`, the commit its verifier checked, and `evidence`, as `flai queue add --by orchestrator` does. The queue lands it as the orchestrator with that evidence. It refuses, changing nothing, on anything that would refuse the orchestrator's acceptance ([When the orchestrator accepts](#when-the-orchestrator-accepts)) |
| `resolve` | For the orchestrator alone, while you give it `accept_reviews`: ask `flai serve` for a rebase and resolve of a story in review, with `story`, as `flai accept --resolve --by orchestrator` does on your host. It answers the job, or the refusal of a story held by anything but its verify ([Accept and release](#accept-and-release), [ADR-0331](../../design/adrs/0331-under-accept-reviews-the-orchestrator-asks-flai-serve-for-rebase-and-resolve-of.md)) |
| `agent_start`, `agent_restart` | Start a story's agent on the host, as `flai serve agent start` and `restart` do, so that your own agent can give a story begun on another host an agent here ([ADR-0064](../../design/adrs/0064-a-story-in-ready-or-in-progress-with-no-agent-run-on-this-host-is-started-here.md)). Only while the operator has turned on the `agent` host action for the project, as for the dashboard's buttons; otherwise, and whenever flai would refuse the command, the tool's error says why. Each call is journalled with the agent that made it. A sub-agent cannot call them, and nor can an agent `flai serve` started: starting agents is your word, not a story's agent's |
| `plan` | Start the planner for an epic or a story on the host, as `flai plan` does ([Running the planner](#running-the-planner)). Only while the operator has turned on the `plan` host action for the project; otherwise, and whenever flai would refuse the command, the tool's error says why. Returns the run: its agent, PID, log, session, and the trigger it recorded. Each call is journalled with the agent that made it. A sub-agent, the planner, and an agent `flai serve` started cannot call it: planning is the operator's to ask for. The orchestrator alone may, for an epic `flai plan --candidates` lists while you give it `plan_backlog_epics`, and for a story it lists while you give it `plan_backlog_stories` ([Running the orchestrator](#running-the-orchestrator)) |
| `analyze` | Start the analyzer for the project on the host, as `flai analyze` does ([Running the analyzer](#running-the-analyzer)), with `focus` `bottlenecks`, `intent`, or `risk`, or none for all three. Only while the operator has turned on the `analyze` host action for the project; otherwise, and whenever flai would refuse the command, the tool's error says why. Returns the run: its focus, agent, PID, log, and session. Each call is journalled with the agent that made it. A sub-agent, the planner, the orchestrator, the analyzer, and any agent `flai serve` started cannot call it: an analysis is the operator's to ask for, or the schedule's |
| `curate` | Start the curator for the project on the host, as `flai curate` does ([Running the curator](#running-the-curator)), with `since`, a `YYYY-MM-DD` day in UTC or an RFC 3339 time, or none for since its last run. Only while the operator has turned on the `curate` host action for the project; otherwise, and whenever flai would refuse the command, the tool's error says why. Returns the run: its since, agent, PID, log, and session. Each call is journalled with the agent that made it. A sub-agent, the curator, and any agent `flai serve` started cannot call it: a curation is the operator's to ask for |
| `role_run` | Start a role your project defines for the project on the host, as `flai role run` does ([Running a role your project defines](#running-a-role-your-project-defines)), with `name`, the role's name, `item` when its file takes one, and `inputs`, each a `name` and a `value`, in order. Only while the operator has turned on the host action the role's file names for the project; otherwise, and whenever flai would refuse the command, the tool's error says why. Returns the run: its role, item, action, agent, PID, log, and session. Each call is journalled with the agent that made it. A sub-agent, a role whose file does not list it, and any agent `flai serve` started cannot call it: running a role is the operator's to ask for |
| `activity_log` | For the planner, the orchestrator, the analyzer, the curator, the delegate, and a role your project defines, whose kind is its name: log an activity that just ended, with `kind`, a one-line `summary`, and the `items` it touched. flai measures its seconds and cost from the agent's run log and appends it to `wip/agents/<kind>.md`. Charges its cost under `usage.strategic`, under the kind's name, by the rule its role file names in `charge` ([ADR-0249](../../design/adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md)): `item` to the item its run was started for, `named` split evenly between the epics, stories, and tasks named, each summed up to its epic, `issues` split evenly between the issues named, `none` to nothing. The planner's rule is `item`, the orchestrator's and the delegate's `named`, the analyzer's `issues`, and the curator's `none`; what no item or issue takes is left in the kind's project strategic total. Returns the entry, the document's totals, and what the cost was charged to (`charged_to`, `charge`). A sub-agent cannot call it. Nothing is committed ([What they did: activity documents](#what-they-did-activity-documents)) |
| `permission_prompt` | Not for the agent to call: Claude Code calls it, in a session `flai serve` starts, when a call would ask a person. It allows an `Edit`, `Write`, `MultiEdit`, or `NotebookEdit` of a path Claude Code protects, such as a `.claude/` file or `.mcp.json`, but never one in `.git`, in an in-progress story's worktree once the story's owner or the project's owner answers `allow` on a thread or confirms a recommendation there that begins with it, or the delegate allows it, or at once under `auto-approve` (over HTTP only for the agent `flai serve` runs for the story, [ADR-0243](../../design/adrs/0243-over-http-permission-prompt-honours-the-auto-approve-host-action-only-for-the.md)), and refuses everything else. It refuses at once, under `auto-approve` too, an `Edit`, or an edit of a `MultiEdit`, whose old string ends in a space or a tab and whose new string does not, since Claude Code drops that space from the new string. It holds the write at most four minutes over stdio (`flai mcp`) and at most 45 seconds over HTTP (`flai mcp start`), below Claude Code's tool-call timeout on each ([ADR-0215](../../design/adrs/0215-permission-prompt-holds-a-write-at-most-four-minutes-over-stdio-and-at-most-45.md)). Unanswered by then, it refuses the write, naming the thread, and leaves the thread open, and takes the answer when the agent makes the same write again. It is flai's hold-and-ask in Claude Code's form, and these are Claude Code's bounds. A story's sub-agent's write reaches it only under `auto-approve`, since `flai guard` refuses it first otherwise ([Writes to protected paths](#writes-to-protected-paths)) |
| `wait_for_work` | What to do when you have nothing to work on. Answers at once with `resume` and your own story if one is still in progress, `thread` and the threads awaiting you, `awaiting: you` as `inbox` reads them (ADR-0181), that were written to since it last answered, never one awaiting the operator, or `pull` and the first ready story that is neither held nor blocked when the in-progress limit leaves room (a story that overlaps one in progress is not held when a trial merge of that story's branch at its base is clean, [Touches](#touches)) and review is under its limit, which the agent starts with `story_start`. Otherwise it waits until one of those is true, up to `timeout_seconds` (300, 5 minutes, by default; at most 1800, 30 minutes, or 45 seconds over HTTP), and then says whether it was waiting for room (`room`), for a story in review to be accepted or sent back (`review`), for a held or blocked story to be clear (`held`: each ready story says why), or for a story to be ready: call it again. Hold it whenever you are idle, and you pull the next story as soon as there is one |
| `wait_for_events` | Returns at once when something changed since this agent last looked, otherwise blocks until a thread, item, narrative, or conversation changes, or `timeout_seconds` passes (60 by default; at most 1800, 30 minutes, or 45 seconds over HTTP). Returns `events` in the same shape as `changes`, and the changed paths. A message to your story from the other story of a conversation is an event of kind `message`, reported once, with `id` and `title` the conversation's, `cause` the sender's story, `by` its agent, and `to` the paths it is about; your own messages are not reported back (S-0331). It reports the kinds `changes` does, `planned`, `ready-empty`, `release-due`, and `thread` among them (S-0535), and `agent`, an agent's run started, ended, failed, or stopped, with `fields.role` and `fields.why` (S-0532). Since S-0546 it reports `verified`, the end of a story's close-out job or an answer from the verify record, to that story's agent and to readers with no story of their own ([The close-out job](#the-close-out-job)). Hold it to wait for the designer's answer on a thread, or for the `verified` event of your close-out. A story's agent that `flai serve` started gets `end: true` and `why` at once instead, after any events already there, when its only pending work is its own question on the story and no task is in progress: it writes its narrative's state and ends, and `flai serve` starts it again on the answer (S-0272). Since S-0335 the same holds when it waits on another story's agent's reply in a conversation of its story and owes no reply itself: `flai serve` starts it again on the reply or a new message to its story. It never answers `end` while a close-out job of the story runs, or, since S-0660, while a kluster job of the story waits or runs. Since S-0660 it reports `kluster`, the end of a kluster job a story's agent asked for, to that story's agent and to readers with no story of their own ([A story's agent deploys its story before review](#a-storys-agent-deploys-its-story-before-review)). The orchestrator `flai serve` started for reasons gets `end: true` and `why: reasons done` at once, and ends; one you run by hand, with no reasons, holds (S-0536). It does not see a sub-agent finish: a story's agent waits for one by launching it with the Agent tool's `run_in_background` set to false, and `flai guard` refuses a story's agent this call while a sub-agent of its session runs and no thread on its story is open ([ADR-0092](../../design/adrs/0092-a-story-s-agent-waits-for-a-sub-agent-by-launching-it-in-the-foreground-and.md)) |

An agent that cannot start a process on the host reaches the same server over HTTP. flai serves it itself, one server per project, on the host ([ADR-0030](../../design/adrs/0030-mcp-is-served-by-flai-on-the-host-over-stdio-and-http-and-the-dashboard-s-api.md)); the dashboard is not involved and need not run. When `flai serve` serves the project (which `flai dashboard` arranges), `flai host` keeps that server running for you ([ADR-0040](../../design/adrs/0040-one-flai-host-per-machine-runs-flai-serve-and-each-project-s-mcp-server-as-its.md)). `flai host status` or `flai mcp status` says where it listens. Otherwise start it yourself:

```bash
flai mcp start      # in the background, at http://127.0.0.1:4243/mcp unless --addr says otherwise
flai mcp status     # where it listens, and an agent's configuration to copy
flai mcp token      # the project's bearer token (.flai-cache/mcp.token); --rotate replaces it
flai mcp stop
flai mcp http       # the same server in the foreground; Ctrl-C stops it
```

`--addr` may be given more than once, every address on the same port, such as `--addr 127.0.0.1:4243 --addr 172.17.0.1:4243`. The loopback one is remembered and is the server's URL.

The configuration of a session you start by hand names that address and sends the project's token as a bearer; `X-Flai-Agent` is the name it works under, as `FLAI_AGENT` is locally (without it, the client's own name is used):

```json
{
  "mcpServers": {
    "flai": {
      "type": "http",
      "url": "http://127.0.0.1:4243/mcp",
      "headers": { "Authorization": "Bearer ${FLAI_MCP_TOKEN}", "X-Flai-Agent": "claude@laptop" },
      "timeout": 1800000
    }
  }
}
```

The tools and their behaviour are the same, because it is the same server, and a test holds the two to the same tools for one agent. Two things differ. One is how long a call is held: Claude Code drops a call over HTTP after 60 seconds, so `permission_prompt`, `wait_for_events`, and `wait_for_work` hold one at most 45 seconds there, and a wait then answers `timed_out` for the agent to call again ([ADR-0244](../../design/adrs/0244-over-http-one-wait-for-events-or-wait-for-work-call-holds-at-most-the-45.md)). A call that does work, such as `task_done`, `story_start`, or `test`, runs past the 60 seconds when the server's entry names a `timeout`, as the configuration above does, 1800000 milliseconds; without it Claude Code still drops the call at 60 seconds ([ADR-0258](../../design/adrs/0258-the-mcp-file-flai-writes-for-its-http-server-names-a-per-server-timeout-of.md)). The other is `auto-approve`: over HTTP, `permission_prompt` lets a write through unasked only for the agent `flai serve` runs for the story, known by its run's credential, and asks every other agent ([Writes to protected paths](#writes-to-protected-paths)). Keep the token out of the file: Claude Code expands `${VAR}` in `.mcp.json`, as above; for another client, check how it takes a secret. This token is the MCP server's own, not the dashboard's. It, or a run's credential (below), is the gate, with the refusal of any request from a browser: a request is served whatever `Host` it names, so an agent in a container may dial the host as `host.docker.internal` ([ADR-0216](../../design/adrs/0216-the-http-mcp-server-s-gates-are-the-bearer-token-and-the-origin-refusal.md)). The server listens on this machine, and under a native Docker engine on its containers' gateway, unless you set other addresses, below; from another machine, reach it through an SSH forward or a tunnel that terminates TLS, as the operator guide describes. It serves the main checkout, and a second project on the same host needs another port (`--addr`, remembered per project). Until flaiover 0.22 the dashboard served MCP at its `/mcp`; that address now answers 410 and says to use this instead.

`flai host` starts each project's server on every address `mcp.bind` holds, for every project on the host, all on the project's one port. Unset, it is `auto` ([ADR-0293](../../design/adrs/0293-mcp-bind-holds-one-address-or-several-or-auto-the-default-which-flai-host.md)):

```bash
flai serve mcp                              # the addresses, whether you set them, and what auto resolves to now
flai serve mcp bind auto                    # the default: 127.0.0.1, and on a native engine the network's gateway
flai serve mcp bind 127.0.0.1 172.17.0.1    # one address or several, each an IP address or a host name, without a port
flai serve mcp bind auto 10.0.0.5           # what auto gives, and 10.0.0.5
flai host restart mcp                       # each server takes it at its next start; this starts them now
flai serve mcp clear                        # back to auto
```

`auto` is resolved at each server start. On Docker Desktop, or with no Docker, it is `127.0.0.1`: measured under WSL2, a container on the default bridge reaches it as `host.docker.internal` (`docker run --add-host host.docker.internal:host-gateway`). On an engine whose host gateway is not the host's loopback, such as a native engine on Linux, it adds the gateway of the network the container harness runs on, `docker0`'s `172.17.0.1` for the default bridge, unless that network is `host`. A server keeps the addresses it started on, so after a switch between Docker Desktop and a native engine run `flai host restart mcp`. Until a server listens where a container reaches it, `flai serve` refuses each container start, saying the agent could not reach the server and naming `flai serve mcp bind auto` and `flai host restart mcp` first, then the network's gateway beside `127.0.0.1`, then `--network host` ([ADR-0269](../../design/adrs/0269-flai-serve-refuses-a-container-start-whose-http-mcp-server-listens-on-loopback.md)). Beyond loopback the server warns in its log, because flai does not encrypt the token: with `0.0.0.0` it travels in the clear to anything that reaches the port. A Docker network's gateway is logged at info instead: only the host and its containers reach it. Wherever it listens, the token and the `Origin` refusal above still guard it. `flai serve settings` shows the addresses too, and what a running server listens on. No agent changes them: `flai guard` refuses `bind` and `clear` to every sub-agent and every session `flai serve` starts ([ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)).

`flai serve` hands a run whose harness reaches flai over HTTP, such as an agent in a container, the project's server's URL as `FLAI_MCP_URL` and, as `FLAI_MCP_TOKEN`, a credential it makes for that start, not the project's token ([ADR-0348](../../design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)). They are in the run's environment only, never in its arguments, a start request, or a log. `flai serve` records only the credential's hash on the run, in `agents.json` in its own folder. Every other run, Claude Code on the host among them, gets neither. A start that needs them while the project's server is not running waits for it in `flai serve`, up to two minutes, and then fails, saying to run `flai mcp start`; outside `flai serve` it fails at once. The `container` harness asks for them, for a story's agent and a strategic agent alike, and its docker client gets the URL with its host as `host.docker.internal` ([In a container](#in-a-container-the-container-harness)). While `FLAI_MCP_TOKEN` is set, `flai mcp token` prints it, the run's credential, and reads no file; `--rotate` still replaces the project's token file.

A run's credential admits only while its run runs, and the server checks it on every request, so it stops in an open session too when the run ends; a run started again gets a new one. The server names a caller with a run's credential by its run, whatever `X-Flai-Agent` or the client's name says. Only such a caller gets what its run is owed: the orchestrator's role, with `accept`, `resolve`, `queue_add`, and `release_publish`, for the orchestrator's run, the assistant's role, with `release_publish`, for a turn of your assistant, and `auto-approve` for the story's agent's run. A session that presents the project's token, such as one you start by hand, is served under the name it claims, keeps every other tool, gets no orchestrator role whatever name it claims, and is asked on a thread by `permission_prompt` even under `auto-approve`. A session answers only the kind of caller that opened it, and a run's session only that run's agent; any other request in it is refused with 403.

The server also holds a run to its role (S-1086, [ADR-0413](../../design/adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md)). Before a tool runs, it judges the call by the rules `flai guard` holds the run's own session to, so a call the agent's shell sends with the credential gets no tool the agent itself would be refused:

| Caller | Served |
|--------|--------|
| A strategic agent, or a role your project defines | The tools its role file lists, under the file's conditions and while the permission each needs is on |
| A turn of your assistant | The same, with what you allowed for that message |
| A story's agent | The tools `flai guard` leaves it |
| A session with the project's token | Every tool but the orchestrator's; its calls are not judged |

The server reads the run, the role file, and the permissions at each call, so a permission you turn off holds at the next one. A refused call answers an error with the guard's reason, such as `the planner cannot call story_start: ...`, and is logged as `tool call refused`. If the server cannot read the run or the project, it answers only reads such as `item_get` and `doc_get`, and logs why.

`flai guard` refuses sub-agents and every agent with a role a shell line that takes either token: one that expands `FLAI_MCP_TOKEN`, reads `.flai-cache/mcp.token`, or prints the whole environment with `env`, `printenv`, `set`, `export`, or `ps e`. It reads the usual ways to write such a line, not every one, and does not see what a program's own code reads, such as `jq -n env` or a script `python3` runs. An agent with a role that runs on your host, not in a container, can still read `.flai-cache/mcp.token` with its harness's Read tool, which no hook sees ([I-0590](../../design/issues/I-0590-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md)).

The server logs each session it opens at `info` and each request at `debug`, with the agent it is served under and `bound`, true for a run's credential; and each refusal at `warn`, with the agent named in `X-Flai-Agent`. It never logs the token, a credential, its hash, or any other header. Its log is the project's `.flai-cache/mcp-http.log`.

"Since this agent last looked" is a marker per agent name (`--agent`, else `FLAI_AGENT`) under `.flai-cache/mcp/`, outside git. It only decides which changes are news; ready work and open threads are listed on every call, so nothing depends on it. One look reports at most 50 changes, the newest, and says in `changes_omitted` (`events_omitted` for `wait_for_events`) how many older ones it left out; those are not reported later. The first look under a new name covers the last 24 hours and tells of stories and epics only, not task transitions: to an agent that has just arrived, a day of task moves is history, and `board` and `item_get` show how things stand. An agent that ends its turn between your messages calls `inbox` when it starts again and hears what you did in between; one that stays running holds `wait_for_events` and hears within a second. A wait is held for the `timeout_seconds` asked, up to 30 minutes (S-0244): every return is a model turn that reads the agent's whole context again, about 0.05 USD at 150k cached tokens, so a long wait is a cheap one. While it waits, the server sends a progress notification every minute, because Claude Code drops a tool call over stdio that sends nothing for 30 minutes. Over HTTP the server answers as JSON, so a notification reaches the client only when the call ends, and Claude Code drops a call after 60 seconds, so the server over HTTP holds a wait at most 45 seconds ([ADR-0244](../../design/adrs/0244-over-http-one-wait-for-events-or-wait-for-work-call-holds-at-most-the-45.md), [I-0228](../../design/issues/I-0228-claude-code-drops-any-call-to-flai-s-http-mcp-server-that-answers-after-60-seconds-so-wait-for-events-wait-for-work-verify-and-a-slow-task-done-fail-for-an-agent-in-a-container.md)). `flai move` records `FLAI_AGENT` as who moved an item when it is set, so an agent is not told about its own moves; a move on the dashboard's board is recorded as the project's `owner`.

Design and docs files are also exposed as resources (`flai://design/...`, `flai://docs/...`). Everything the server writes goes through the same code as the CLI, so files stay the record and the dashboard shows agent replies as they land.

### Agent narratives

```bash
export FLAI_AGENT=claude FLAI_SESSION=abc123
flai stream open S-0001
flai stream log S-0001 "T-0001 done, starting T-0002"
flai stream state S-0001 --current "T-0001 is done; T-0002 is half done." --next "1. Finish T-0002."
flai stream state S-0001 --next - < next-steps.md
```

An agent writes its narrative's `## Current state` and `## Next steps` with `flai stream state`, never by editing the file (S-0271). `--current` replaces what is under `## Current state` and `--next` what is under `## Next steps`. Give any of the five flags; one you leave out leaves its section as it is. `-` reads that text from standard input, so several lines need no quoting. Every other section stays as it was, and nothing is added to the log: that is `flai stream log`'s. The same `--current`, `--next`, or `--context` text again writes nothing. It refuses a story that is not in progress or in review, a story with no narrative, and text the markdown lint rejects, and exits 4; a text holding a `#` or `##` heading is an error. `--json` prints the narrative's `path`, the sections `written`, its `updated` stamp, and whether it `changed`. `--context` replaces what is under `## Context`, and `-` reads it from standard input too; only one flag may be `-`. Each `--decision` appends a bullet under `## Decisions`, and each `--question` a bullet dated today under `## Open questions`, above the threads block, which stays as it is. Both may be given more than once, and append again whatever the section holds. A question so written holds the move to review until it is answered, as a hand-written one does. Over MCP the same call is the tool `stream_state`, and over the host channel it is `stream.state`, with `context`, `decisions`, and `questions`. An agent in a container, whose `wip/` is read-only, records these sections this way (S-0668). Where `wip/` is writable they may still be edited by hand.

`flai check` warns with `narrative.state` when the narrative of a story in progress or in review has an empty `## Current state` or `## Next steps`, or still holds the template's placeholder, or has a `## Next steps` that is not a list. The warning names `flai stream state`. `--strict` passes over it, since a narrative is unwritten from `flai stream open` until its agent first writes it; `flai verify` stops such a story before review.

`wip/agents/index.md` is regenerated after every open, log, state, move, and archive. A narrative that does not parse, such as an empty file, is listed there as unreadable rather than making the command fail, so it breaks no other story's commands. `flai check` reports it as `narrative.front-matter`; its own story's `flai stream log` still fails on it until it is fixed.

### Archiving

```bash
flai archive --dry-run
flai archive               # everything done or cancelled that is safe to move
flai archive S-0001         # one story with its tasks and narrative
```

Archiving resolves every thread still open or answered on an item it moves, with the entry `Resolved: S-0001 was archived` by you, since nothing acts on a question about an archived item ([ADR-0109](../../design/adrs/0109-archiving-an-item-resolves-the-threads-still-open-on-it.md)). These include a thread on an archived story's narrative and one whose `story` field names it ([Threads](#threads), [ADR-0377](../../design/adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md)). A narrative is archived with each run of blank lines outside fenced code collapsed to one, so no archived narrative keeps a markdownlint MD012 finding that no story could clear. `flai archive` commits nothing, the threads included. `--dry-run` names the threads it would resolve, and `--json` lists them in `resolved_threads`.

Archiving a story also closes each of its open conversations with another story ([Messages between stories](#messages-between-stories)), with the entry `Closed: S-0001 was archived`, and prints `closed MS-0004, open with S-0002`. `--dry-run` says `would close` for the same, and `--json` lists them in `closed_messages`.

### Item IDs

New items and issues get four-digit IDs (`S-0034`, `I-0012`), the same width as ADRs. Commands accept an ID with any zero padding or none, so `flai show` and `flai issue bump` find the item whether you type the number with two, three, or four digits. A repository created with three-digit IDs keeps working as it is; to widen it in one step:

```bash
flai migrate ids --dry-run   # list every rename and rewrite
flai migrate ids             # git mv the files, rewrite references, refresh the index
```

The migration touches `design/`, `docs/`, `wip/`, the root markdown and yaml files, and each project's root markdown files. Fixtures under `testdata/`, `node_modules`, and hidden folders are left alone. Commit the result as a `chore:` on its own.

### Host settings a project now holds

Some settings that were the host's are now each project's own, in its `system-flow.yaml`, with the host's value as the fallback; `agent.auto_restarts` is the first. `flai migrate settings` carries the host's value into each project the host serves ([ADR-0371](../../design/adrs/0371-flai-migrate-settings-copies-a-host-setting-that-a-project-now-holds-into-each.md)). The steps are in [the migrate runbook](../operators/runbooks/migrate.md#host-settings-a-project-now-holds-into-each-projects-manifest).

```bash
flai migrate settings                                   # each setting: the host's value and each served project's
flai migrate settings agent.auto_restarts --dry-run     # each write and commit it would make
flai migrate settings agent.auto_restarts               # write and commit it in each project that sets none
```

With no key, it lists each such setting: the host's value, or unset, and each served project's root with its own value, or unset, or why its manifest cannot be read. The served projects are those registered with `flai serve` and those under the host's import folders, each once. When the host sets the key and some project leaves it unset, the last line names the command that migrates it.

With a key, it writes the host's value into the `system-flow.yaml` of each served project that does not set the key, as `flai manifest set` writes it, and commits that file alone in the project's main checkout, whatever the manifest's `autocommit` says. The message is `chore: set <key> to <value> from the host configuration (flai migrate settings)`. A project that sets its own value is left as it is and named. When the host does not set the key, nothing is written, since every project falls back to the same default without it. The host's value is never changed: precedence stays the project's value, then the host's, then 2.

A project whose `system-flow.yaml` has uncommitted changes, that is not a git repository, or whose manifest does not parse or holds an invalid value is refused and named, with nothing written there, and the other projects go on. A commit that fails undoes its write. A last line counts the projects written, left, with nothing to do, and refused.

`--dry-run` names each write and commit it would make, checks each as the run would, and changes nothing. `--json` prints `{key, host, host_set, dry_run, projects}` with a key, each project with its `root`, `outcome` (`write`, `keep`, `nothing`, or `refused`), `host`, `project`, `reason`, `message`, and `commit`; without a key it prints `{settings}`, each with its `key`, `host`, `host_set`, and `projects`, each with `root`, `value`, `set`, and `error`.

It exits 1 when any project was refused, after naming every project, and for an unknown key, whose refusal names the keys there are.

`flai guard` refuses `flai migrate settings <key>` without `--dry-run`, in any shell form, to every sub-agent and every session `flai serve` started, since it writes and commits every served project's manifest outside any one story. A served session is told to ask you on a thread; it may run the listing and `--dry-run`. A sub-agent runs no `flai migrate` form, like any flai command its reads do not list ([Sub-agents](#sub-agents)). Run the migration in your own shell, then review each project's commit and publish it as that project publishes.

## Record a decision

```bash
flai adr new "The dashboard authenticates every request with a project token" --refines 16
flai adr new --print-body > decision.md         # the sections of your design/adrs/0000-template.md
flai adr new "Replace the SPA with server rendering" --status accepted --supersedes 7 --body-stdin --autocommit < decision.md
flai adr new "Issues are committed on the story's branch" --body-stdin --commit < decision.md   # from a story's worktree
flai adr accept 27                               # a proposed ADR becomes accepted, dated today
flai adr index                                   # write design/adrs/README.md from the ADR files
flai adr topics 27 cli template                  # the stories it is for, on an ADR of any status
```

`flai adr new` numbers the ADR one past the highest in `design/adrs` that it finds where the command runs, in the main checkout, in every story's worktree, even before it is committed, on the main branch, and on every `story/S-nnnn` branch, so two stories worked at once never take the same number; gaps are not filled. It names the file `NNNN-slug.md`, writes `id`, `title`, `status` (`proposed` unless you say `--status accepted`), `date`, `supersedes`, `superseded_by`, and `refines`, sets `superseded_by` on each ADR it supersedes, one of the two edits allowed to an accepted ADR (the other is `flai adr topics`), and writes the index again. The body is your template's sections, or standard input with `--body-stdin`. `flai check` runs with everything in place: if it reports anything the ADR introduces, every file is put back, the findings are printed, and the exit code is 4. `--autocommit` makes one `docs: ADR-NNNN <title>` commit of what was written, unless the project sets `dashboard.autocommit: false`; nothing is pushed. The index in that commit has the rows the committed ADR files give: an ADR file you left uncommitted, accepted from the dashboard or edited by hand, keeps its new row in your working tree's index, and the commit has the row its committed version gives, or none for a file never committed, until you commit it.

From a story's worktree, record the decision in one call with `--commit`, or the MCP tool `adr_new` with `commit` (S-0275). It commits exactly what was written, the new file, the index, and any ADR it supersedes, on the story's branch as `docs: [S-nnnn] ADR-nnnn <title>`, with each `--trailer` line, and adds those files to the story's touches. Nothing else in the worktree is committed, and you need no `git add`, `git commit`, or `flai touches` after it. The story and the refusals are those of `flai issue`'s `--commit` ([Record recurring friction](#record-recurring-friction)). `--commit` and `--autocommit` cannot be given together.

`flai adr topics` sets which stories an ADR is for: it writes `topics: [cli, template]` into the front matter, in place of the key when it is there and at the end otherwise, and changes nothing else. It works on an ADR of any status, since `topics`, with `superseded_by`, is the one key an accepted ADR may gain. Topics are separate arguments or comma separated. Each is a word, and `flai check` must know it: `all` (every story), `code`, a sub-project's name, tag, or kind in `system-flow.yaml`, or a topic a story or epic declares. A topic it does not know is refused, the file is put back, and the exit code is 4. `--autocommit` and `--trailer` work as for `flai adr new`.

An ADR's status is one of `proposed`, `accepted`, `superseded`, `deprecated`, or `rejected` ([ADR-0223](../../design/adrs/0223-an-adr-s-status-is-one-of-proposed-accepted-superseded-deprecated-or-rejected-a.md)). A rejected ADR is a proposed decision you declined in favour of another: write `rejected` on the proposed ADR by hand. A proposed ADR is a draft. Every other status makes it immutable but for its `topics`: `flai doc save` refuses any other change, and the dashboard's editor shows it read-only.

The index, `design/adrs/README.md`, is generated from the ADR files ([ADR-0228](../../design/adrs/0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md)). Never edit its table by hand. `flai adr index` writes it, and `flai adr new` and `flai adr accept` write it again each time. It has one row per ADR file, `0000-template.md` left out, in number order, with the file's link, its title, and a status cell. The cell is the status word, then `supersedes`, `refines`, and `superseded by` with the numbers the front matter lists, each when there are any, such as `accepted, supersedes 0024, refines 0020 and 0029`. It never says "in part": the newer ADR says how much of the older one it replaces. The text above and below the table is kept as you wrote it. `flai adr index` prints `wrote <path>` or `<path> is current`, and `--json` prints `path` and `changed`.

`flai check` warns with `adr.index` when the index differs from what the ADR files render, naming the rows that differ, are missing, or link no file, and `flai check --fix` rewrites it ([Check the repository](#check-the-repository)). It warns with `adr.status` when an ADR's status is not one of the five.

### Topics on documents

Conventions, `design/system` and `design/tech` files, and ADRs say which stories they are for with `topics: [...]` in their front matter, and any heading can narrow that with a comment at the end of its line ([ADR-0047](../../design/adrs/0047-an-agent-is-primed-with-what-its-story-s-topics-claim-and-links-select.md)):

```markdown
## Go <!-- topics: cli, go -->
```

A heading's topics cover everything down to the next heading at its level or higher; a heading without them takes its parent's, and the top headings take the file's. `all` is every story, and a convention without `topics` is read as `[all]`. A convention's `roles` list every agent that reads it: `story` for the agent working a story; `explore` and `verify` for its sub-agents ([Sub-agents](#sub-agents)); and `plan`, `orchestrate`, `analyze`, and `curate` for the planner, the orchestrator, the analyzer, and the curator ([The planner, the orchestrator, and the analyzer](#the-planner-the-orchestrator-and-the-analyzer)). A convention without `roles` is read by every agent. `flai prime --story` prints the conventions whose roles are empty or list `story`, `flai prime --role` those whose roles are empty or list the role, and `flai prime --cat` prints them all. `flai check` accepts these seven roles, and each your project's role files define, the delegate's `decide` among them, and warns with `conventions.roles` on any other. `flai check` warns with `doc.topics` on a `design/system` or `design/tech` file without topics, and with `doc.topic` on a topic that is not `all`, `code`, a sub-project's name, tag, or kind, or one that a story or epic declares ([A story's topics](#a-storys-topics)). `flai prime --story` selects conventions, design, tech files, and ADRs by them ([Prime a session](#prime-a-session)). A design, tech, or ADR file without topics comes into a pack only when something names or links it, or it ranks.

## Record what a story learned

```bash
flai digest new "Story worktrees install with the project's pnpm store" --kind cause --source I-0177 --source S-0481 --topic flaiover --path scripts/flaiover-install.sh
flai digest new "The digest lives under design/digest" --kind answer --source TH-0476 --body-file answer.md --json
flai digest edit D-0007 --topic cli --topic go          # replaces the entry's topics
flai digest edit D-0007 --asked-again TH-0512           # a thread that asked what it already answered
flai digest edit D-0007 --body-file - < body.md         # the body from standard input
flai digest list --status active --topic cli            # the index: every entry, or those you keep
flai digest show D-7 --json                             # one entry; D-7 is D-0007
```

The digest is what past stories learned, one fact per file in `design/digest/`, so that a later story's agent is primed with it rather than asking again ([ADR-0191](../../design/adrs/0191-the-digest-is-one-markdown-file-per-entry-under-the-design-folder-s-digest.md)). Each entry is one of four kinds:

| Kind | The fact |
|------|----------|
| `decision` | A decision from a narrative's `## Decisions` or an ADR |
| `answer` | The operator's answer on a thread |
| `recommendation` | A recommendation the operator confirmed or overruled, and why |
| `cause` | An issue's cause and fix |

`flai digest new` records one. It numbers the entry one past the highest `D-nnnn` it finds where the command runs, in the main checkout, in every story's worktree, on the main branch, and on every `story/S-nnnn` branch, so two stories never take the same number; gaps are not filled. It writes `D-nnnn-<slug>.md` in the checkout it runs in, with `id`, `title`, `kind`, `sources`, `topics`, `paths`, today's `date`, and `status: active`, and the body below `# D-nnnn <title>`. `--kind` and at least one `--source` are required: a work item (`E-`, `S-`, `T-`), thread (`TH-`), or issue (`I-`) in the project or its archive. `--source`, `--topic`, and `--path` are repeatable or comma separated. Give the body, a few sentences on what was asked or decided, the answer and its reason, with `--body`, or with `--body-file`, a file or `-` for standard input.

`flai digest edit` changes an entry's body, topics, paths, sources, or `asked_again`. Each flag you give replaces that field and leaves the rest of the file as it was; an empty value, such as `--topic=`, empties a list.

Both run `flai check`'s digest rules, and the project's markdown lint with its markdownlint configuration, on what they wrote. If they report anything, `new` removes the file, and `edit` puts the file back unless the problem was there before your edit; the problems are printed, a markdown finding as `markdown.MDnnn`, and the exit code is 4. An entry is written in the checkout the command runs in, the main checkout for the curator, where no story's lint runs, so a finding the lint did not refuse would reach main (I-0363). An entry says where a secret lives, never its value: text with the shape of a key or token is refused. Each prints the entry's ID, title, kind, status, and path; `--json` gives the entry.

The folder has no index: `flai digest list` is one. It prints each entry's ID, status, kind, date, and title, with its sources, topics, and paths below, and `absorbed_by` when it is absorbed. `--status` (`active`, `absorbed`, or `compacted`) and `--topic` keep the entries that match; `--json` gives them with their bodies. `flai digest show` prints one entry whole. Nothing in the folder is deleted: an entry that a document now records is `absorbed`, with `absorbed_by` naming the document, and one no story cited for a while is `compacted` ([Absorb and compact the digest](#absorb-and-compact-the-digest)).

`flai check` reports `digest.entry` on an entry whose name or front matter is wrong, or whose sources or `absorbed_by` name nothing, and `digest.secret` on text with the shape of a key or token. Every agent may run `list` and `show`. `flai guard` refuses `new`, `edit`, `absorb`, `cited`, and `compact` to every sub-agent and to the planner, the orchestrator, and the analyzer. The curator writes entries with them alone ([Running the curator](#running-the-curator)).

### Harvest and seed the digest

```bash
flai digest harvest                                   # every candidate, all kinds
flai digest harvest --since 2026-10-01 --kind answer,cause --json
flai digest seed --dry-run                            # what a seed would write
flai digest seed                                      # write the answers and causes no entry records yet
```

`flai digest harvest` lists what the digest could record, learned on or after `--since` (a day in UTC or an RFC 3339 time; with none, everything), and writes nothing, so the same files always give the same list:

| Kind | Where it comes from |
|------|---------------------|
| `decision` | Each bullet under `## Decisions` of a done story's narrative |
| `answer` | Each entry by the manifest's `owner` on a thread someone else opened, or their confirmation of a recommendation, which answers with the recommendation's text |
| `recommendation` | An owner's reply that follows a pending recommendation without confirming it, or their overrule of a decision by the delegate: it carries both texts |
| `cause` | Each closed issue's description, with the reason it was closed, or its remediation, as the fix |

A resolution (`Resolved.`) is not an answer, and neither is a reply to a permission prompt (`Allow <tool> <path>?`). Each candidate names its source, a story, thread, or issue, with the thread entry's time or the narrative's path, and carries the topics and paths of the item it comes from, its date, its text, and the entries that already cite its source. `--kind` keeps the kinds you name.

`flai digest seed` writes an entry for each `answer`, `recommendation`, and `cause` the harvest lists, through the same path as `flai digest new`. An entry's date is the day the fact was learned, and its body quotes the question, the answer, and any recommendation it overruled, or the cause and the fix. It skips what an entry already records, so a second run writes nothing, and an entry the check refuses, such as one with a secret's shape, which it names by the rule and goes on. It never seeds decisions, which the curator judges. `--dry-run` writes nothing and lists what a seed would write. Both commands take `--json`.

### Absorb and compact the digest

```bash
flai digest absorb D-0007 --by design/system/flai-cli.md                    # the document now records the fact
flai digest absorb D-0007 --by design/conventions/git.md --heading "Rules"  # or one of its sections
flai digest cited                                                           # who cites each entry, and when last
flai digest compact --dry-run                                               # what a compaction would do
flai digest compact --json
```

A story's pack loads an `active` entry whole, a `compacted` one as its title, and an `absorbed` one not at all, so these keep the digest small ([ADR-0199](../../design/adrs/0199-the-curator-runs-after-acceptances-coalesced-and-on-digest-schedule-marks.md)). The curator runs them in every run ([Running the curator](#running-the-curator)); you may run them yourself.

`flai digest absorb` marks an entry `absorbed` and sets its `absorbed_by` to the design document, convention, or ADR that now records its fact, as a path from the project root. With `--heading`, which `flai doc show --heading` reads the same way, it names the section, as `<path>#<anchor>`. The body is kept. A path that names no file, or a heading the document lacks, is refused with exit code 4, and nothing is written. Absorbing an entry again names the newer document.

`flai digest cited` lists each entry with what cites it and its latest citation, and writes the entry's `cited` list where that changed. A citation is the entry's ID, such as `D-0007` or `D-7`, in a work item, a narrative, which counts as its story, or a thread, on the board or in the archive. Its date is the citing file's `updated`. Entries citing one another do not count. Cite an entry in a narrative's `## Decisions` or on a thread to keep it whole.

`absorb`, `cited`, and `compact` lint the entry they rewrite, as `new` and `edit` do, and refuse a rewrite that brings a markdown finding, putting the file back ([ADR-0328](../../design/adrs/0328-an-acceptance-leaves-uncommitted-and-names-a-file-of-the-main-checkout-s-shared.md)).

`flai digest compact` runs `cited`, then compacts each active entry whose latest citation, or its own date when that is later or it has none, is older than `digest.compact_after`: 30 days (`720h`) unless you set it, and `0` turns compaction off. A compacted entry keeps its front matter and its `# D-nnnn <title>` heading; its body is emptied. Absorbed and compacted entries are left as they are, and a compacted entry stays compacted when it is cited later. Nothing is deleted: git keeps every earlier text, so you can put a body back with `flai digest edit`. `--dry-run` lists what it would compact and writes nothing.

## Read design on demand

A context pack briefs most of what it selects ([ADR-0049](../../design/adrs/0049-a-story-s-context-pack-fits-a-size-budget-what-the-story-names-loads-whole-what.md)). Find the sections that bear on a question, then fetch one by its heading rather than the whole file:

```bash
flai doc search context pack budget                 # the 20 best sections of design and docs
flai doc search --limit 5 --json worktree           # fewer, as data
flai doc show design/system/flai-cli.md --heading "Configuration"
flai doc show design/adrs/0049-a-story-s-context-pack-fits-a-size-budget-what-the-story-names-loads-whole-what.md --heading "Decision › On demand"
```

`flai doc search` ranks every section of the design and docs folders, the conventions among them, by BM25 against the words given, with the index the pack's ranked step uses: each section runs from its heading to the next heading of any level. Folder READMEs and the ADR template are left out, and so are words such as "the" and single letters. It prints at most 20, best first: the path and heading path, the size in bytes, the line, and the first lines. `--json` gives `query` and `hits`, each with `path`, `title`, `heading`, `line`, `lines`, `size`, and `score`. The MCP tool `doc_search` returns the same.

`flai doc show <path> --heading "<heading>"` prints that section and the sections below it, down to the next heading at its level or higher. A heading is its text (`Configuration`), a heading path joined by `›` or `>` that matches at the end (`Commands › flai prime`), or its anchor slug (`#flai-prime`), compared without case or punctuation. A heading that names more than one section is refused with each one's heading path and line, and one that names none is refused with every heading the document has. `--json` gives `path`, `heading`, `line`, `size`, and `text`, and no hash: a section is for reading, and `flai doc save` saves whole documents. The MCP `doc_get` takes the same `heading` and returns the section as `body`, with `heading` and `line`. Without a heading both return the whole document, as before.

## Edit a document through flai

```bash
flai doc show design/system/overview.md --json      # content, its sha256, and the edit mode
flai doc save design/system/overview.md --hash "$h" --message "clarify the overview" < new.md
flai doc save wip/kanban/stories/S-0001-x.md --hash "$h" --no-commit < new.md
flai doc save design/system/new-part.md --message "describe the new part" < new.md   # no --hash: create a document that is absent
flai doc show design/system/overview.md --story S-0042 --json                # as it is on story/S-0042
flai doc save design/system/overview.md --story S-0042 --hash "$h" < new.md  # committed on story/S-0042
flai doc lint docs/users/index.md --stdin --json < edited.md                  # lint content before it is saved
```

This is the save path of the dashboard's editor, usable from a script too. `show` reports the mode: `full` for design and docs files, `body` for work items, narratives, and `board.md`, whose front matter flai owns, and `none`, with the reason, for generated files, threads, issues, and the archive. `save` reads the new content on standard input and takes the hash `show` gave for the content you started from. If the file has changed since, it stops as a conflict (exit code 3) and prints a diff of the current file against yours; with `--json` the current content and its hash come too, and saving over it means saving again with that hash. If the content changes front matter flai owns, or the check finds anything your change introduced, the save is refused (exit code 4), the findings are printed, and the file is left as it was. A saved file is committed on its own, `docs:` for design and docs and `chore:` for wip with the item's ID in brackets, authored by your git identity; `--message` sets the subject, `--trailer` adds lines, `--no-commit` or `dashboard.autocommit: false` in `system-flow.yaml` skips the commit. Nothing is pushed. For design and docs files the `updated` date is set to today unless you changed it.

Without `--hash`, `save` creates a document that is not there yet, with any folders it needs; if the check refuses it, the document and those folders are removed again. On a document that exists it stops as a conflict, so nothing is overwritten ([ADR-0434](../../design/adrs/0434-the-operator-s-assistant-writes-documents-under-the-design-and-docs-folders.md)). It creates under the design and docs folders only. Where another command makes the files, it refuses with exit code 4 and names the command: under the wip folder, and under `design/adrs` (`flai adr new`), `design/issues` (`flai issue new`), and `design/digest` (`flai digest new`). A document under `design/system` or `design/tech` needs `topics` in its front matter for the check to pass.

With `--story S-nnnn`, `show` and `save` work in that story's worktree, on its branch: the hash, the edit mode, and the check are the branch's, and the save commits the one file on `story/S-nnnn` as `docs: [S-nnnn] <message>`. Your main checkout is left as it was. This is how the dashboard fixes a file that blocks a story's acceptance ([Accept and release](#accept-and-release), [ADR-0145](../../design/adrs/0145-a-dashboard-save-may-name-a-story-and-is-then-committed-on-that-story-s-branch.md)). The workflow file, `design/workflows/board.md`, is saved only this way: without `--story`, `show` gives it mode `none` and `save` refuses it with exit code 4, `design/workflows/board.md cannot be edited here: the workflow file changes only on a story's branch (ADR-0301 §7); name a story (--story S-nnnn) to save it on that story's branch in its worktree`. flai refuses, with exit code 1, a path under the wip folder, which lives on the main checkout; a story without a worktree; a worktree that is not on `story/S-nnnn`, such as in the middle of a rebase; and an item that is not a story.

flai reaches a document by where it really is, with every link followed. A document that is a link, or sits in a linked folder, leading out of the checkout or worktree it is in is refused with exit code 1, by `show`, `save`, and the MCP tool `doc_get`, and the message does not name the link's target. A link that stays inside the checkout is followed.

`flai doc lint <path> --stdin` lints the content on standard input as the markdown file at that path under design, docs, or wip. The file need not exist. It uses the project's markdownlint configuration and the subset of its rules flai checks itself ([Check the repository](#check-the-repository)), and prints each finding as `path:line rule/alias message`; `--json` gives `{path, findings: [{line, rule, alias, message}]}`. It exits 0 when the content is clean, 1 with findings, and 2 when it cannot lint. The dashboard's editor shows the same findings as you type. Your markdown tier, such as `scripts/lint-md.sh`, still decides at acceptance.

## Edit a file that is not markdown through flai

```bash
flai file show design/system/design-system.tokens.json --json   # content and its sha256
flai file show web/src/theme.css > theme.css                     # the content to stdout, the path and hash to stderr
flai file save design/system/design-system.tokens.json --hash "$h" --message "darker primary" < tokens.json
flai file save design/system/palette.json --story S-0042 --hash "$h" < palette.json   # committed on story/S-0042
flai file save design/components/web/src/lib/Card.examples.json < card.json   # no --hash: create a file that is absent
```

`flai file` does for a text file that is not markdown what `flai doc` does for a document ([Edit a document through flai](#edit-a-document-through-flai)). The dashboard saves the design token file this way ([ADR-0147](../../design/adrs/0147-the-dashboard-reads-and-saves-a-text-file-that-is-not-markdown-through-file-get.md)).

| | |
|-|-|
| Reaches | A file under the design or docs folder, and the design token file and design stylesheet the manifest names, wherever they are ([Settings](../operators/settings.md)) |
| Refuses, exit code 1 | Any other path, a path under the wip folder, a markdown file (use `flai doc show` and `flai doc save`), a binary file (a NUL byte in its first 8 KB), a file over 1 MiB, and a file whose links lead out of the checkout or worktree, or that a save would create in a linked folder outside it; a token save whose stylesheet is such a link writes nothing. A link that stays inside is followed |
| Conflict, exit code 3 | The file changed since `show` gave you its hash, or you gave no `--hash` and the file exists; the diff is printed, and `--json` gives the current content and its hash |
| Refused, exit code 4 | Binary content, content over 1 MiB, a token file flai cannot turn into a stylesheet, or content the check finds anything new in; the file is left as it was |

`show` prints the content as it is on standard output, and the path and its hash on standard error, so you can redirect the content to a file, edit it, and save it. `--json` gives `{path, content, hash}`. `save` reads the new content on standard input and saves it as it is, with the hash `show` gave. Without `--hash`, `save` creates a file that is not there yet, with any folders it needs; if the check refuses it, the file and those folders are removed again. This is how the dashboard saves a component's first example ([Component examples](#component-examples)). It runs the check before and after writing, and commits the file on its own as `docs:`, as `flai doc save` does: `--message` sets the subject, `--trailer` adds lines, and `--no-commit` or `dashboard.autocommit: false` skips the commit. Nothing is pushed. `--story S-nnnn` reads and saves in that story's worktree and commits on its branch, with the same refusals as `flai doc`.

A save of the design token file, when the manifest names a design stylesheet, writes the stylesheet from the new tokens too ([The generated stylesheet](#the-generated-stylesheet)). The check runs with both in place, a finding puts both back, and both are committed in one commit ([ADR-0150](../../design/adrs/0150-a-token-save-from-the-design-page-lands-on-main-and-flai-writes-the-stylesheet.md)). `--json` names the stylesheet in `stylesheet`.

## Keep a design system

A project's design system is its tokens, the values its UI uses, and its guidance, the words that say when to use which ([ADR-0146](../../design/adrs/0146-a-project-s-design-tokens-are-a-dtcg-file-the-manifest-names-beside-its.md)). A project has one. The tokens are one DTCG 2025.10 JSON file at the path the manifest's `design.tokens` names, `design/system/design-system.tokens.json` when it is unset ([Settings](../operators/settings.md)). The guidance is `design/system/design-system.md`.

```bash
flai design init --topics flaiover      # write the token file and the guidance from flai's starters
flai design init --project flaiover     # the same, its topics the sub-project the design system governs
flai check                              # report each problem in the token file as design.tokens
flai design show                        # the token file, the guidance, the problems, and each role pair's contrast
flai design css                         # the tokens as CSS custom properties, light and dark
flai design css --tailwind              # the tokens as a Tailwind v4 stylesheet
flai design css --write                 # write that stylesheet to the file design.stylesheet names
flai design proposals                   # the open stories whose branches change the design system
flai design show --story S-0042         # the design system S-0042 proposes, read from its worktree
```

`flai design init` writes both files. It commits nothing unless you give `--autocommit`, which commits the token file, the guidance, and the stylesheet when it writes one, and nothing else, in one commit with each `--trailer`, unless the manifest sets `dashboard.autocommit: false`; `--json` then names the commit in `commit`. The dashboard's design page starts a design system through the host API's `design.init`, which runs it so. The token file holds every token flai requires, with light and dark values, and every colour pair passes its contrast threshold. The guidance has the headings its words go under, each saying what to write there. `--topics` sets the guidance's topics, `all` by default, and they choose the stories `flai prime` gives it to: name your UI sub-project, as in the example. A topic the project does not use makes `flai check --strict` warn `doc.topic`. `--project` names a sub-project from the manifest's `projects` that the design system governs; repeat it or separate names with commas. Each is written into the guidance's topics, the only record of the stories the design system reaches ([ADR-0152](../../design/adrs/0152-agents-build-ui-from-a-tailwind-v4-stylesheet-flai-generates-from-the-tokens.md)). With `--project` alone the topics are the sub-projects, without `all`; with `--topics` too, they are the `--topics` values, then each sub-project not among them. A name the manifest does not list is refused before anything is written. When either file is there already, `init` writes neither, says which, and exits 1.

Every story whose topics the guidance's topics reach gets the design system in its pack: the guidance and the token file, and the `design-system` convention, which says to build UI from the tokens ([Prime a session](#prime-a-session)).

Edit the token file by hand. It is a plain token file, one value per token for both themes, or, as `init` writes it, a resolver document whose `theme` modifier gives the dark values. flai reads the groups `color`, `font`, `text`, `spacing`, `radius`, and `shadow`, and requires the colour roles, the `sans` and `mono` fonts, the type scale `xs` to `4xl`, one spacing step, and the radii and shadows `sm`, `md`, and `lg`. A colour is in `srgb` with its `hex`, or in `oklch` ([ADR-0148](../../design/adrs/0148-a-design-token-s-colour-is-in-the-srgb-colour-space-with-its-hex-or-in-oklch.md)). The whole rule set is in [flai-cli.md § Design system](../../design/system/flai-cli.md#design-system).

`flai check` reports each problem as an error, `design.tokens`, at the token's line, with its token path and what to do:

```text
design/system/design-system.tokens.json:11: error: design.tokens: color.background: hex is a six-digit #rrggbb such as #1a2b3c; correct it
```

A project without a token file has nothing checked.

`flai design show` prints the token file's path and layout, the guidance's headings, each theme's token count, the problems, and a contrast table per theme. Each row is a role pair, its ratio, its threshold, pass or `FAIL`, and whether an `oklch` colour had to be clipped to sRGB to measure it. Text and state colours need 4.5:1, and borders and focus rings 3:1. Contrast is a report, never a check finding, so `show` exits 0 whatever it finds. `--json` gives everything, the tokens of each theme and both renderings included, and `stylesheet` when the manifest names one; the dashboard reads the same answer through the host method `design.get`.

`flai design css` prints a `:root` block of the light values and a `[data-theme='dark']` block of the dark values, with Tailwind v4's names, such as `--color-primary` and `--text-sm`. `--tailwind` prints a Tailwind v4 stylesheet: a rule that makes Tailwind's `dark:` variant follow `[data-theme='dark']`, an `@theme` block of the light values, then the dark values that differ ([ADR-0159](../../design/adrs/0159-the-generated-design-stylesheet-puts-the-dark-values-under-data-theme-dark-and.md)). With no token file, or one with problems, `css` prints nothing, lists the problems, and exits 1.

### The generated stylesheet

To build a UI from the tokens, name a stylesheet for flai to write in the manifest, under your UI sub-project ([Settings](../operators/settings.md)):

```yaml
design:
  stylesheet: web/src/theme.css
```

`flai design css --write` writes it: a header saying it is generated from the token file and not to be edited, then what `--tailwind` prints. It creates the folders, replaces what is there, and prints `wrote web/src/theme.css`. It writes nothing and exits 1 when the manifest names no stylesheet or the token file is missing or has problems. `flai design init` writes it too when the manifest names one. Commit it with the token file. A save of the token file through `flai file save` or the dashboard writes the stylesheet and commits both in one commit ([Edit a file that is not markdown through flai](#edit-a-file-that-is-not-markdown-through-flai)).

Import it from the UI's own stylesheet, after Tailwind:

```css
@import "tailwindcss";
@import "./theme.css";
```

Utilities such as `bg-primary` and `text-sm` then come from the tokens. To switch to the dark theme, set `data-theme="dark"` on the root element, or on any element whose subtree should be dark; the dark values and the `dark:` variant both follow it.

Do not edit the stylesheet. Change the token file and run `flai design css --write` again. Until you do, `flai check` warns `design.stale` on both the stylesheet and the token file, naming the command, so a story that changed only the tokens stops at its close-out. `flai check` reports `design.stylesheet` as an error when the path lies outside every sub-project.

### Proposals

A change to the design system is proposed on a story's branch, like any other change ([ADR-0151](../../design/adrs/0151-the-operator-and-agents-change-a-design-system-by-edits-on-the-design-page.md)). A proposal is an open story whose branch, or uncommitted worktree, changes the token file, the guidance, or both.

`flai design proposals` lists them: ID, state, title, and the paths each changes. Each branch is compared with where it left main, as `flai stream diff` compares it, so the list is the same from the main checkout and from any worktree. With none, it says so, naming both paths. `--json` gives `[{id, title, status, paths}]`, and `[]` for none.

`flai design show --story S-nnnn` reads the design system that story proposes from its worktree and names the story and the worktree first. `--json` gives what `show --json` gives. It exits 1 for an ID that is no story, for a story that is done or cancelled, which proposes nothing, and for a story with no worktree: open one with `flai stream open S-nnnn`.

A proposal needs no step of its own. Accepting the story merges its branch, and the project's design system becomes the proposal's. The dashboard's Design page lists the proposals, compares one with main's, and makes a story from a request ([flaiover.md § Proposals](flaiover.md#proposals)).

## Manage sub-projects

`projects` in `system-flow.yaml` lists the repository's sub-projects: each one's name, folder, kind, and tags. `flai subproject` reads and changes that list, so you or an agent never edit the file by hand. It keeps every other line, the order of the keys, and the comments.

```bash
flai subproject list                                   # each sub-project, and whether its folder is there
flai subproject add web --kind sveltekit               # path defaults to the name; creates web/ when missing
flai subproject add api --path services/api --kind go --tags backend,http
flai subproject set web --tags ui,app                  # changes the keys given, keeps the rest
flai subproject set web --name site --path apps/site   # renames and moves the entry, not the files
flai subproject remove site                            # the folder stays
```

```text
NAME  PATH  KIND       TAGS  FOLDER   COMPONENTS  INSTALL
web   web   sveltekit  -     present  -           -
```

`add` and `set` create the sub-project's folder when it is missing. They write a `README.md` in it, naming the sub-project and its kind, so that git carries the folder, and print each path they wrote. A folder that is there already gets no `README.md`. `set` leaves the folder an entry named before as it is, and `remove` leaves the sub-project's folder alone.

The manifest is checked as it would be after the change, as `flai check` checks it. A name that is empty or another sub-project's, a path that leaves the repository, is the root, is another's, or names a file, and an empty kind are refused with the field and the reason. Nothing is written, neither the manifest nor a folder, and the exit status is 1. An add or set is also refused while another entry's folder is missing; set that entry's path, or remove it, first.

Nothing is committed unless you give `--autocommit` and the project leaves `dashboard.autocommit` on. The commit holds `system-flow.yaml` and the `README.md` written, and nothing else; `--trailer` adds lines to it.

With `--json`, `list` prints `{"projects": [{name, path, kind, tags, folder, components, install}]}`. `add`, `set`, and `remove` print `{action, project, from, created, written, commit}`: the entry, the old name after a rename, the folder created, the files written, and the commit. A refusal prints `{"refused": [{field, reason}]}`.

The MCP tools `subprojects` and `subproject_edit` ([Serving agents over MCP](#serving-agents-over-mcp)) list and change the same list. A story's agent changes it on its story's branch, in its worktree, and commits it with its task. `flai guard` refuses `flai subproject add`, `set`, and `remove`, and `subproject_edit`, to every sub-agent, to the planner, to the analyzer, to the curator, and to the orchestrator while `orchestration.permissions.edit_subprojects` is off. With it on, the orchestrator makes a change a story or a thread asks for with `flai subproject ... --autocommit` in the main checkout ([Running the orchestrator](#running-the-orchestrator)). Listing is open to every agent.

The command writes an entry's name, path, kind, and tags. `flai components config` writes a Svelte sub-project's `components` key ([Where flai finds them](#where-flai-finds-them)), and you write the `install` key by hand ([Accept and release](#accept-and-release)).

## List a project's components

The component library is the components of your Svelte sub-projects and the props each takes ([ADR-0162](../../design/adrs/0162-the-component-library-reaches-sub-projects-of-kind-sveltekit-or-svelte-finds.md)). A sub-project is in it when its `kind` in `system-flow.yaml` is `sveltekit` or `svelte`. Its components are its `.svelte` files under `src/lib`, unless its `components` key says otherwise ([Where flai finds them](#where-flai-finds-them)). The design is in [component-library.md](../../design/system/component-library.md#the-catalogue-s-0437).

```bash
flai components list                       # every sub-project, in the manifest's order
flai components list --project flaiover    # only flaiover
flai components list --json                # the same as JSON
```

```text
flaiover (flaiover, sveltekit): 63 components
  src/lib/components/Chart.svelte (2 examples)
    option  object   Record<string, unknown>  required
    theme   unknown  Theme                    required
    height  number   number                   = 360
```

The first line names the sub-project, its path, its kind, its setup module when it has one, and how many components it has. A component's path is followed by how many examples it has, when it has any ([Component examples](#component-examples)). Under each component's path is a line per prop:

| Column | What it holds |
|--------|---------------|
| Name | The prop's name |
| Kind | `string`, `number`, `boolean`, `union` followed by its literals (such as `union "sm"\|"lg"`), `array`, `object`, `function`, `snippet`, or `unknown` |
| Type | The type as the source writes it. A type imported from another module is not followed, so its kind is `unknown` with its text kept, as `Theme` above |
| Default | The default after `=`, as the source writes it |
| Required | `required` when the prop has no default and its type is not optional |

A component with no props says `no props`. A component flai cannot read, such as one that does not parse, is listed with `error:` and the reason; the rest are listed as usual. A sub-project of any other kind is listed as `flai (flai): unsupported kind go`.

`--json` gives `{"projects": [...]}`: each sub-project's `name`, `path`, `kind`, `supported`, `setup`, and `components`, and each component's `project`, `path`, `name`, `props`, `error`, `examples`, and `examples_path`. `examples` is `[]` when the component has none; `examples_path` is where its examples file is, or would be. Each prop has `name`, `kind`, `type`, `default`, `required`, and `literals` for a union. A prop of kind `array`, `object`, or `unknown` also has `skeleton`: an empty value of its type, which the Components page's JSON editor starts with. flai builds it with the sub-project's own `typescript`, so it follows imported types and `$lib`, even where the Type column cannot. For `stories: Story[]`, it is one story with each field empty, such as `[{"id": "", "title": ""}]`. When the type cannot be resolved, or the sub-project has no `typescript`, the skeleton is `[]` for an array, `{}` for an object, and `null` for `unknown`. The text output does not show it. `--project` with a name the manifest does not have exits 1 and names the sub-projects it does have.

flai reads props with each Svelte sub-project's own `svelte/compiler` and never runs a component. So it needs `node` on `PATH` and Svelte 5 or later installed in the sub-project. When either is missing, the whole command exits 1 and says what to install: Node.js, or the sub-project's dependencies with `npm install` or its package manager's install. A sub-project of another kind needs neither.

### Where flai finds them

A Svelte sub-project's `components` key in `system-flow.yaml` says which files are components and what the harness loads first ([project-manifest.md](../../design/system/project-manifest.md), [Settings](../operators/settings.md)). Write it with `flai components config`; `flai manifest set` does not reach it.

```bash
flai components config flaiover --setup src/routes/layout.css
flai components config ui --include 'src/lib/**/*.svelte' --include 'src/widgets/*.svelte'
flai components config ui --exclude 'src/lib/internal/**'
flai components config ui --setup ""      # remove the setup, keep the globs
flai components config ui --unset         # remove the key, so the defaults apply
```

Each flag you give replaces its field, and the fields you leave out keep their values. `--include` and `--exclude` repeat, and the globs you give replace the whole list. A glob is relative to the sub-project's folder: `*` matches within one folder, and `**` alone matches any number of folders. `--setup` names a module of the sub-project, such as its stylesheet. `--unset` removes the key and takes no other flag. flai keeps the rest of the manifest, its order, and its comments, those inside `components` with their fields, and prints the key it wrote:

```text
set sub-project ui's components
  include  src/lib/**/*.svelte, src/widgets/*.svelte
  exclude  none
  setup    src/app.css
```

flai checks the manifest as it would be after the change, as `flai check` does. It refuses a glob that does not parse, a setup that names no file in the sub-project, and the key on a sub-project that is not `sveltekit` or `svelte`, each with its field and the reason. It also refuses an unknown sub-project and a call with no flag. Nothing is written, and the exit status is 1. With `--json` a refusal is `{"refused": [{"field": ..., "reason": ...}]}`, and a change `{"project": ..., "components": ...}`, with `components` null after `--unset`. `flai check` reports the same problems in a key you edit by hand as `manifest.components` errors.

### Component examples

An example is a named set of a component's props, so a component that renders only with data can be shown without typing its props each time ([ADR-0164](../../design/adrs/0164-a-component-s-examples-are-named-sets-of-props-in-one-json-file-per-component.md)). A component's examples are one JSON file under `design/components/`: the sub-project's `name`, then the component's path with `.svelte` replaced by `.examples.json`. So the examples of `src/lib/components/Card.svelte` in the sub-project `flaiover` are `design/components/flaiover/src/lib/components/Card.examples.json`. [design/components/README.md](../../design/components/README.md) describes the folder, and [component-library.md § The file](../../design/system/component-library.md#the-file) the format.

```json
{
  "examples": [
    { "name": "A long title", "props": { "title": "Quarterly report for the north region" }, "theme": "dark", "width": 375 }
  ]
}
```

The dashboard's Components page lists them, loads one into its props panel, and saves new ones ([flaiover.md § Examples](flaiover.md#examples)). You can also write the file by hand. When you rename, move, or remove a component, or change its props, change its examples in the same story.

An example may also carry `answers`: what the component harness answers the component's requests to the app's own server with, in place of its 501, so that a component that asks the server for its data shows answered ([ADR-0187](../../design/adrs/0187-an-example-may-carry-the-answers-the-component-harness-gives-a-framed-component.md)). Each answer has a `path`, starting with `/`, with its query when it answers that query alone, and optionally a `method` (any when left out), a `status` (200 when left out), `headers`, and a `body`, a string sent as text or any other JSON value sent as JSON. An answer with `events`, a list of `{"event", "data", "id"}` of which only `data` is needed, answers an `EventSource` instead, and takes no `status`, `headers`, or `body`. The first answer whose method matches and whose path is the request's, with its query, wins, then the first whose path is the request's without its query; a request none matches still gets 501, and a `WebSocket` is never answered. [component-library.md § Answers](../../design/system/component-library.md#answers) has the whole format.

```json
{
  "name": "No threads, and a resolve refused",
  "props": { "on": "S-0001" },
  "answers": [
    { "path": "/api/threads?on=S-0001", "body": [] },
    { "path": "/api/threads/TH-0002/resolve", "method": "POST", "status": 409, "body": { "error": "TH-0002 is resolved already" } },
    { "path": "/api/stream", "events": [{ "event": "change", "data": { "kind": "edited" } }] }
  ]
}
```

Answers are fixtures: nothing checks them against the app's routes. When you change what a route answers, change the examples' answers that copy it in the same story.

`flai check` warns `components.examples`, which fails `--strict`, at the line of the problem:

- a file that is not JSON, or does not fit the format: a key it does not know, an empty or repeated `name`, `props` that is not an object, a `theme` that is not `light` or `dark`, a `width` that is not a whole number of 1 or more;
- `answers` that do not fit their format: not a list, an answer that is not an object or has a key it does not know, no `path` or one not starting with `/`, a `method` that is not an HTTP method, a `status` that is not a whole number from 200 to 599, `headers` that are not strings, a `body` with status 204, 205, or 304, `events` that are not objects with `data`, or `events` with a `status`, `headers`, `body`, or a `method` other than `GET`;
- an example that names a prop the component does not have, leaves out a required prop, or gives a value that does not fit the prop's kind;
- a file whose component does not exist, at line 1: move it with its component, or remove it.

For the example above with `titel` written for `title`:

```text
design/components/flaiover/src/lib/components/Card.examples.json:3: warning: components.examples: example "A long title": prop "titel" is not one its component takes; it takes title, open
```

To check props, flai reads them with `node`, as `flai components list` does. Without `node` on `PATH`, or with no `sveltekit` or `svelte` sub-project in the manifest, `flai check` gives one note saying what it did not check, and `--strict` passes over it. So does a sub-project whose svelte is not installed: one note on its folder under `design/components`, saying to run `npm install` in it. Its files' format and components are still checked. A project without examples files is not checked at all.

## Render a component live

`flai components serve` runs a Svelte sub-project's own Vite dev server with flai's harness, which renders one component by its path ([ADR-0163](../../design/adrs/0163-flai-runs-a-sub-project-s-own-vite-dev-server-on-127-0-0-1-behind-the.md)). It uses the sub-project's own `vite`, config, plugins, and dependencies, so the component renders as it does in the app. The design is in [component-library.md](../../design/system/component-library.md#the-dev-server-and-its-harness-s-0438).

```bash
flai components serve                           # the one sub-project of kind sveltekit or svelte
flai components serve --project flaiover        # needed when the manifest has more than one
flai components serve --project flaiover --json
```

It stays in the foreground. Once the harness answers, it prints its URL, then the sub-project, Vite's process ID, and how to stop it:

```text
http://127.0.0.1:41537/__flai/components/
  sub-project flaiover (flaiover), Vite pid 50412; Ctrl-C stops it
```

`--json` prints `{"project", "url", "port", "pid"}` instead. Vite's own output goes to standard error.

Open the URL with `?c=` and a component's path as `flai components list` prints it, such as `http://127.0.0.1:41537/__flai/components/?c=src/lib/components/Chart.svelte`. The harness imports the sub-project's `setup` module first ([Where flai finds them](#where-flai-finds-them)), then renders the component with no props, 10px from each edge of the page. A component that fails to import or render shows nothing, and its error is in the browser's console.

A change you save to a component or to the stylesheet reaches the page as a hot update, without a reload. A component added or removed while it runs reloads the page.

When the dashboard's Components page frames the harness, the harness renders only the component the page picks, never the one the frame's URL first named, even after a reload. Picking another component removes everything the one before rendered, a portal in the page's body among it. The harness tells the page the size of everything the component draws, a dialog centred in a fixed backdrop among it, with the 10px margin on each side, so the frame holds it whole ([component-library.md § The harness](../../design/system/component-library.md#the-harness)).

Framed, the harness also answers the component's requests to the app's own server, such as a `fetch` of `/api/...`, so that none reaches the app's server code, which answers 500 there. A `fetch` gets 501 Not Implemented, with a JSON `error` naming the request, and an `EventSource` or a `WebSocket` fails without connecting, the socket closing with code 1006. The page's event log lists each ([ADR-0172](../../design/adrs/0172-the-component-harness-answers-a-framed-component-s-requests-to-the-app-s-own.md), [ADR-0182](../../design/adrs/0182-the-dashboard-s-live-events-reach-the-browser-over-a-websocket.md)). Modules, static assets, Vite's and flai's own requests, Vite's hot-update socket, and requests to other origins go through.

Ctrl-C, or SIGTERM, stops Vite and everything it started. If Vite exits on its own, the command exits 1 with Vite's last lines of output.

flai writes the harness and a Vite config under `.flai-cache/components/<project>/<sub-project>/`, again at each start; edit the sub-project's own config, not that one. It refuses, exit 1:

- a manifest with no sub-project of kind `sveltekit` or `svelte`, or more than one with no `--project`;
- a `--project` the manifest does not have, or one of another kind;
- a sub-project without `vite` in its `node_modules`, naming the sub-project and the fix: install its dependencies, such as `npm install` or `pnpm install` in its folder.

`--story S-nnnn` serves the sub-project from that story's worktree instead, with the worktree's own manifest, so you see a component as the story's branch has it ([component-library.md § Sources](../../design/system/component-library.md#sources)). The story must be in progress or in review and have a worktree. A worktree has no `node_modules`, so when the sub-project's `vite` is missing there, flai first installs its dependencies by the lock file it finds in the sub-project's folder or a folder above it: `pnpm install --frozen-lockfile`, `npm ci`, or `yarn install --frozen-lockfile`. A failed install exits 1 with the package manager's last lines. The harness goes under the worktree's `.flai-cache/components/`, and `--json` adds `story`.

```bash
flai components serve --story S-0442 --project flaiover
```

The dev server listens on 127.0.0.1 only, so only a browser on this machine reaches it. It runs the sub-project's code and dependencies as you, as its own dev server does. The dashboard's Components page has `flai serve` run the same dev server, once the operator enables the `components` host action ([The components host action](../operators/index.md#the-components-host-action-s-0438)).

## Run a project's kluster

A project that runs on Kubernetes can name a local cluster, made by [bytepunx/kluster](../../design/tech/kluster.md), in the `kluster:` block of its `system-flow.yaml` ([kluster.md](../../design/system/kluster.md#the-kluster-block), [ADR-0254](../../design/adrs/0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md), [ADR-0259](../../design/adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)). The dashboard's Klusters page sets it up step by step ([Klusters](flaiover.md#klusters)). From a shell:

```bash
flai serve enable kluster --trailer "Co-Authored-By: ..."   # writes the block and kluster.yaml when there is none, and commits them
flai manifest set 'kluster.deploy=["scripts/kluster-deploy.sh","--wait"]'
flai manifest set 'kluster.teardown=[]'                       # [] unsets a command
flai manifest set 'kluster.build=[]' 'kluster.components=[{"name":"api","build":["scripts/build.sh","api"]}]'  # one build per component
flai manifest set kluster.namespace=app kluster.timeout=45m
```

`flai serve enable kluster` on a project with no block writes one naming only `config: kluster.yaml`, and `kluster.yaml` at the repository root when it is absent: the cluster named after the project with `-local`, the provider `k3d`, and the profile `spire`, kluster's default, since kluster has no empty cluster. It commits the two files alone, with each `--trailer`, unless the project sets `dashboard.autocommit: false`. The block names no `deploy`: the cluster comes up and goes down, and nothing is deployed until `kluster.deploy` is set. `flai manifest set` writes the block's eight keys, `kluster.config`, `namespace`, `build`, `components`, `deploy`, `teardown`, `timeout`, and `agent_namespaces` ([A story's agent deploys its story before review](#a-storys-agent-deploys-its-story-before-review)), each command as a JSON argument list, the program first, and `components` as a JSON list of `{name, build}`, and refuses a bad value naming the key. `components` is for a project that builds several images: each component's build runs as its own step, `build-<name>`, with its own log, in place of `build` ([ADR-0263](../../design/adrs/0263-a-kluster-block-may-list-components-each-built-as-its-own-step-with-its-own-log.md)). A block takes one of the two.

`flai kluster` brings that cluster up, takes it down, and reports it:

```bash
flai kluster up                # kluster up with the block's config; takes minutes
flai kluster status            # name, profile, provider, context, whether it runs, its age
flai kluster status --json
flai kluster down              # asks first; --yes takes it down without asking
```

Each runs `kluster` in the project's main checkout, with the config the block names, so a story's worktree acts on main's cluster.

- `up` shows kluster's output as it comes. Once the cluster is up, it writes the cluster's kubeconfig to `.flai-cache/kluster/kubeconfig` and prints it with the kube context, `k3d-<name>`. flai never merges it into `~/.kube/config`; point `KUBECONFIG` at it to use `kubectl`.
- `up` reads `kluster status` first. For a cluster that runs already, it runs no `kluster up`, says the cluster was up already, and writes its kubeconfig again. You rarely need it for a stale kubeconfig. A stale one names a port the cluster left, after its k3d containers restarted and its API port moved, and every kluster job heals it first, as the paragraph after the job lock, below, says. A cluster that is stopped is refused: start its k3d node containers with `docker start` and run `up` again, or run `down` and then `up` to make it anew.
- `down` deletes the cluster, every namespace in it, and the shared services' data. kluster's own prompt never appears: flai asks first on a terminal, and `--yes` answers. Without a terminal, such as in a script, it refuses unless you pass `--yes`.
- `status` reads `kluster status` and exits 0 whether the cluster runs, is stopped, or was never created:

```text
authstar-integration: running
  profile   authstar
  provider  k3d
  context   k3d-authstar-integration
  age       2h50m39s
```

`--json` prints one object with `name`, `profile`, `provider`, `context`, `exists`, `running`, `age`, and `age_seconds`.

flai refuses, exit 1, with a sentence that says what to do:

- a project with no `kluster:` block, saying to turn the `kluster` host action on, which writes one;
- a host with no `kluster` on `PATH`, naming kluster's `install.sh` and `go install github.com/bytepunx/kluster/kluster@latest`.

`flai check` reports a block it cannot use as `manifest.kluster`, naming the key and the reason: an unknown key, a config file that does not exist or names no cluster or a provider other than `k3d`, a default namespace that is not a DNS label, a `timeout` that is not a duration, `build` and `components` both set, or a component with no name, a repeated name, or no build command. A block with no `deploy` is valid; `deploy` and `promote` refuse it until `kluster.deploy` is set.

### Deploy a story, tear it down, and promote main

Once the cluster is up, `flai kluster` deploys a story's change into a namespace of its own, and main into the default namespace:

```bash
flai kluster deploy S-0578          # build, load, and deploy the story into s-0578
flai kluster deployments            # what each namespace holds, main's first
flai kluster teardown S-0578 --yes  # remove the story's namespace
flai kluster promote                # build, load, and deploy main's head into the default namespace
```

`deploy` works on a story in progress or in review that has a worktree. It runs in the worktree, at its head, in three steps:

1. **build**: the block's `build` command, which builds the images and lists them in the file `FLAI_KLUSTER_IMAGES` names. A block with no `build` skips build and load.
2. **load**: flai loads each listed image into every node of the cluster with `docker save` and `docker exec ... ctr images import`.
3. **deploy**: the block's `deploy` command, into the story's namespace, its ID in lower case.

Each command gets the namespace's variables, such as `FLAI_KLUSTER_NAMESPACE`, `FLAI_KLUSTER_TAG`, and `KUBECONFIG` ([kluster.md](../../design/system/kluster.md#the-steps-and-their-variables)). flai prints each step as it starts, then the record:

```text
s-0578: build, log /home/you/project/.flai-cache/kluster/logs/s-0578/build.log
s-0578: load, log /home/you/project/.flai-cache/kluster/logs/s-0578/load.log
s-0578: deploy, log /home/you/project/.flai-cache/kluster/logs/s-0578/deploy.log
S-0578 in s-0578: passed
  commit  3f2a9c0d41b7e8a6c5d4f3e2a1b0c9d8e7f6a5b4
  tag     s-0578-3f2a9c0d41b7
  images  authstar/tower:s-0578-3f2a9c0d41b7
  build    passed, log /home/you/project/.flai-cache/kluster/logs/s-0578/build.log
  load     passed, log /home/you/project/.flai-cache/kluster/logs/s-0578/load.log
  deploy   passed, log /home/you/project/.flai-cache/kluster/logs/s-0578/deploy.log
```

A step that fails stops the deploy. flai prints the record and exits 1:

```text
S-0578 in s-0578: failed
  ...
  deploy   failed, exit code 3, log /home/you/project/.flai-cache/kluster/logs/s-0578/deploy.log
```

The error it logs on standard error names the step, its exit code, and its log:

```text
the deploy step for the namespace s-0578 failed with exit code 3: exit status 3; read its log /home/you/project/.flai-cache/kluster/logs/s-0578/deploy.log, fix the cause, and run it again
```

Deploy again at a new commit to update the namespace in place.

A story's namespace runs with its branch's `kluster:` block, whole (S-0890, [kluster.md](../../design/system/kluster.md#the-steps-and-their-variables)). The CLI, the dashboard, and flai serve's job behave alike:

- **A deploy.** It reads `system-flow.yaml` at the commit it deploys, the worktree's head. It runs with that block's `build` or `components`, `deploy`, and `timeout`, and with the cluster that commit's `config` file names. A story that adds a component, or changes how it deploys, can deploy it before acceptance.
- **A refusal.** flai refuses the deploy before it starts when the manifest at that commit has no `kluster:` block, has a block `flai check` reports under `manifest.kluster`, or names a config file it cannot read. The error names the commit and each fault. Nothing is recorded. Main's block must still be there, and its cluster must have a kubeconfig.
- **A teardown.** It runs with the block of the commit its namespace was deployed at. When flai cannot read that block, it tears down with main's block and says so.
- **A checks run.** Its commands are the host's override for the project when it names any, else the `checks:` of `system-flow.yaml` at the commit the run checks, else none. Its timeout is the override's, else that commit's `checks_timeout_minutes`, else 15 minutes. A run against the namespace checks the commit the namespace was deployed with, and gets `FLAI_KLUSTER_NAME` and the rest from that commit's `kluster:` block. A manifest at that commit that git cannot show or that does not parse refuses the run, naming the commit. Main's manifest is never read in its place. The run's log names where its commands and its timeout came from. This holds for `flai checks run S-nnnn`, its `--job`, `kluster_checks`, the run after a deploy, and the review's run ([ADR-0353](../../design/adrs/0353-a-story-s-checks-run-takes-its-commands-and-timeout-from-the-host-s-override.md)).
- **What stays main's.** `promote`, and so the default namespace, runs with main's block, and so do the checks run against it. `kluster.agent_namespaces` is read from main's manifest. `flai serve checks show` and the dashboard's checks settings show the project's answer with main's manifest, so they can differ from what a story's run takes.

- Each step's output is in `.flai-cache/kluster/logs/<namespace>/<step>.log`, cleared at each deploy; a component's build is the step `build-<name>`. The record of each namespace's last job is `.flai-cache/kluster/deployments/<namespace>.json`: its commit, tag, images, outcome, and each step's outcome, times, and log. It lists every step the job will run as `pending` before the first starts, so it says which steps passed, which runs, and which wait; the steps after a failure are `skipped`.
- `teardown` runs the block's `teardown` command, when it names one, then deletes the namespace with `kubectl delete namespace`. It runs in the story's worktree, or in the main checkout once the worktree is gone. It asks first on a terminal; `--yes` answers, and is needed without a terminal. When it passes, flai removes the namespace's record, state folder, logs, and own kubeconfig. A story never deployed has nothing to tear down: flai says so and exits 0.
- `promote` puts a worktree of the main branch's head at `.flai-cache/kluster/main` and deploys it, as `deploy` does a story, into the default namespace, `kluster.namespace` or the project's name. The images are tagged `main-` and the commit's first 12 digits.
- `deployments` lists the records, the default namespace's first, then the stories' by number, and ends with a line that counts the story namespaces against the limit:

```text
NAMESPACE  STORY   COLUMN       COMMIT        HEAD  OUTCOME         CHECKS                BY            ENDED
authstar   (main)  -            9b1e4f7a2c3d  -     passed          -                     -             2026-11-07T01:12:40Z
s-0578     S-0578  in-progress  3f2a9c0d41b7  yes   deploy running  -                     agent-S-0578  -
s-0581     S-0581  review       0c7d2e9f1a4b  no    passed          passed by flai serve  flai serve    2026-11-07T00:58:02Z
story namespaces live: 1 of 2, kluster.agent_namespaces (S-0578); no request refused for the limit
```

Each row gives the story's column on the board, and whether the commit deployed is the story branch's head: `yes`, `no`, or `-` when it is not known, as for main. `CHECKS` is the last checks run's outcome and who asked for it. `BY` is who asked for the namespace's last job: the story's agent, flai serve for the review, the project's owner for one asked from the Deployments page, or `-` for a shell. A namespace a job acts on now shows that job. A record left `running` by a job that ended without its outcome shows `interrupted`.

The last line counts the stories in progress that hold a namespace, by a record or by a deploy their agent asked for that waits or runs, against `kluster.agent_namespaces`, and names them. Stories in review do not count, and neither does a namespace kept from review ([The limit](#a-storys-agent-deploys-its-story-before-review)): the line names those stories apart after the count, such as `story namespaces live: 1 of 2, kluster.agent_namespaces (S-0092); kept from review, not counted: S-0093, S-0097`. The command reads each story's state by the project's workflow, as flai serve does. When the limit is 0 it adds that deploys before review are off. When flai serve refused a deploy for the limit, the line ends with the newest refusal instead, such as `; last refused: S-0590's deploy, asked by agent-S-0590 at 2026-11-07T01:20:00Z`. flai serve keeps the 10 newest refusals in `.flai-cache/kluster/refusals.json`.

With `--json`, `deploy`, `teardown`, and `promote` print the record, and the step lines go to standard error; `deployments` prints an array of records, each with `default`, `log`, `column`, `head`, `head_error`, `at_head`, `checks_asked_by`, and, while a job runs on it, `job`. `--json --with-limit` prints one object instead: `deployments`, that array; `live` and `holding`, the count and the stories that count; `kept`, the stories whose namespaces are kept from review and not counted, an empty list with none; `limit`; and `refusals`, the refusals kept, newest first, each with `story`, `by`, `at`, `limit`, and `reason`. `--with-limit` without `--json` is refused, since the table always ends with the count.

One job runs at a time per project. A second `deploy`, `teardown`, or `promote` while one runs is refused, naming the job that runs. flai also refuses a story not in progress or in review, a story with no worktree, and a cluster with no kubeconfig: bring it up with `flai kluster up` first.

Each `deploy`, `teardown`, and `promote` checks the kept kubeconfig first, once it holds the job's lock, and so does each checks run `flai serve` makes against a namespace (S-0891, [kluster.md](../../design/system/kluster.md#the-projects-cluster)):

- **The check.** flai opens a TLS connection to the server the kubeconfig names, within 5 seconds, and trusts only the kubeconfig's own certificate authority. When that works, nothing changes.
- **When it fails** and `kluster status` says the cluster runs, flai writes the kubeconfig again, as `flai kluster up` does, and says so before the first step. It fails when the cluster's API port moved, so that the old port refuses the connection or another cluster's API server holds it. Then it writes each story namespace's own kubeconfig again with the new server, keeping its token, so `flai kluster env` and `exec` work again without a new deploy.
- **When the cluster is stopped,** flai writes nothing, and the job goes on as before.
- **When flai cannot write it again,** the job fails before its first step, naming `flai kluster up`.

These commands work from your shell whatever the `kluster` host action says. `flai guard` refuses agents `up`, `down`, `deploy`, `teardown`, and `promote`, which change shared infrastructure on your machine; any agent may run `status` and `deployments`. A story's agent asks flai serve for its own story's deploy and teardown instead, with `--job` ([A story's agent deploys its story before review](#a-storys-agent-deploys-its-story-before-review)), and for a checks run against it with `flai checks run S-nnnn --job` ([A story's agent checks its story before review](#a-storys-agent-checks-its-story-before-review)), and runs `env`, `exec`, and `log` against its own namespace ([A story's agent works in its namespace](#a-storys-agent-works-in-its-namespace)). `flai serve enable kluster` turns the host action on, and writes the block first for a project with none ([The kluster host action](../operators/index.md#the-kluster-host-action-s-0577)).

### A story's agent deploys its story before review

A story's agent asks flai serve to deploy its own story, or tear its namespace down, while the story is in progress (S-0660, [ADR-0292](../../design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md)). It runs nothing itself: flai serve runs the job.

```bash
flai kluster deploy S-0660 --job              # ask, and answer at once
flai kluster deploy S-0660 --job --wait 10m   # ask, and wait up to 10m for the outcome
flai kluster teardown S-0660 --job            # needs no --yes
```

The MCP tools `kluster_deploy` and `kluster_teardown` ask the same, with `wait_seconds`, 0 to 45, in place of `--wait`.

- **Your own story only.** The story is the session's: `FLAI_STORY`, else the story in an agent name `agent-S-nnnn`. Another is refused before anything is asked. In your own shell, with neither set, you name the story.
- **The answer at once.** It names the job's id, the jobs ahead of it, and where its output goes. A request while a job of the story runs is answered with that job, and queues nothing. So is one while a job of the story that an agent asked for waits and fits the request: a teardown fits only a teardown, and a deploy a checks run, a teardown, or a deploy at the same head. Otherwise the request takes the waiting job's place, so a deploy at a newer head takes the place of the deploy waiting. A job the review queued for your story before it was sent back gives its place to your request ([ADR-0389](../../design/adrs/0389-a-kluster-request-of-a-story-s-agent-is-answered-with-a-waiting-job-only-when.md)).
- **Waiting.** With `--wait` or `wait_seconds`, it also says how the job ended: `passed`, `failed`, `refused`, or `interrupted`, the commit, each step with its exit code and log, and the error. A job still queued or running when the wait ends is said to be so. Read it later with `flai kluster deployments`, or hold `wait_for_events` for the `kluster` event. That event names the job, its kind, the commit, the outcome, the failed step, its exit code, and the log. `wait_for_events` does not end the session while the job waits or runs.
- **The job.** A deploy builds, loads, and deploys the worktree's committed head into `s-nnnn`, as a review deploy does. The checks run after it while the `checks` host action is on. It waits its turn in the project's one kluster queue. A failure opens no thread: the step's log is yours to read, and you fix, commit, and ask again.
- **A story in review.** A deploy request is answered from the namespace's record when its deploy passed at its head; otherwise the review deploys it. A teardown request is refused.

flai serve refuses a request at once, with the reason and what to do, and queues nothing:

- the `kluster` host action is off, or the manifest has no `kluster:` block: turning it on is the operator's;
- for a deploy, the block names no `deploy`, or `kluster.agent_namespaces` is 0;
- the story is not in progress or in review, or has no worktree;
- the worktree has uncommitted changes to tracked files, which it names: commit first;
- a teardown for a namespace with no record;
- a deploy for a story with no namespace while `kluster.agent_namespaces` stories in progress hold one that counts already. It names each of them, with its commit and time, and no story whose namespace is kept from review. It is not queued: carry on with the work that needs no namespace, ask again later, or say in the story's Notes which criteria you could not verify.

A refusal for the `kluster` host action off, or for no `kluster:` block, carries **Turn on kluster** for the operator, as an action in the answer's `actions` ([ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). Its words keep `flai serve enable kluster` for you and name the button as the operator's. A job you asked for that ends refused keeps the operator's buttons in its state, `S-nnnn.job.json`, as `actions`: **Turn on kluster** when the action went off, or the block went, while it waited.

Without flai serve, the request is withdrawn after ten seconds, and flai says flai serve is not running. `flai guard` lets a story's agent run the request for its own story, written plainly, with no `$`, backtick, brace, glob, `~`, or backslash on the line. It refuses every sub-agent the request, by command and by tool.

**The limit.** `kluster.agent_namespaces`, default 2, is the most stories in progress that hold a namespace at once. Stories in review do not count. Nor does a namespace kept from review ([ADR-0349](../../design/adrs/0349-a-story-s-kluster-namespace-kept-from-review-whose-record-was-first-made-before.md)): the story was sent back from review to in-progress, by flai serve or by anyone, and its namespace was first made before that move. It stays uncounted while the story holds it, deploys in place included, so a send-back does not take the place of a story pulled within the limit. A teardown after the send-back, and a new deploy, make a new namespace, which counts as any. The namespace's record keeps `held_since`, when its first deploy started, to judge this; a record without it reads its `started_at`. `flai kluster deployments` and the dashboard's Deployments page show how many are live, which stories hold them, which are kept from review, and the newest deploy refused for the limit ([Deployments](flaiover.md#deployments)). Set it with `flai manifest set kluster.agent_namespaces=3`, or in the dashboard's setup form ([settings](../operators/settings.md#project-manifest)).

**How long a namespace lives.** From its first deploy until the story is accepted, cancelled, or moved back to ready or backlog, or its agent or you tear it down. It stays while the story is in progress and in review, whoever moves it between them. A story that enters review with its deploy, and its checks while `checks` is on, passed at its head is not deployed again there. At its head includes a deploy followed only by commits under `design/`, `docs/`, and `wip/`, such as the issues the close-out commits, or by a rebase over such commits of main ([What flai says of the namespace before review](#what-flai-says-of-the-namespace-before-review)).

### A story's agent checks its story before review

A deploy the agent asks for runs the checks once it passes, while the `checks` host action is on. To run the checks again against the namespace as it is deployed, with no new build or deploy, the agent asks flai serve for a checks run (S-0661, [ADR-0292](../../design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md)):

```bash
flai checks run S-0661 --job              # ask, and answer at once
flai checks run S-0661 --job --wait 10m   # ask, and wait up to 10m for the outcome
```

The MCP tool `kluster_checks` asks the same, with `wait_seconds`, 0 to 45. Without `--job`, `flai checks run` runs the checks in your shell, as before.

- **What runs.** The project's checks, as the review runs them, with the namespace's variables and flai's whole kubeconfig, in the one kluster queue after the jobs ahead. Its outcome and log go in the namespace's record, as the review's do ([kluster.md](../../design/system/kluster.md#what-the-agent-runs-against-its-namespace-s-0660-s-0661-s-0763)).
- **The answer and the wait** are those of a deploy request. The wait also names each check, its outcome, exit code, and log, and the check it failed at. Read a run later with `flai checks status S-nnnn`, or hold `wait_for_events` for the `kluster` event, of kind `checks`, which names the failed check and its exit code.
- **Where a run is kept.** Every checks run, from a request or your shell, is kept under its project, in `.flai-cache/checks/` of the main checkout: the story's state `<story>.json`, its cancel file `<story>.cancel`, and each run's log `<story>-<UTC stamp>.log`. flai no longer writes `~/.flai/serve/checks/`; an old run there may be deleted.
- **A failure is yours.** It opens no thread and sends nothing back: read the check's log, fix, commit, and deploy again. A run that passes resolves the story's open checks thread.
- **A story in review.** A request is answered from the record when the deploy and the checks passed at its head; otherwise the review deploys and checks it.
- **One job per story.** A request while a job of the story runs, or one its agent asked for waits, is answered with that job. A checks run does not count against `kluster.agent_namespaces`.

flai serve refuses a checks request at once, with the reason, and queues nothing, when:

- the namespace is not deployed at the story branch's head with a deploy that passed: never deployed, its last deploy failed, or a commit came after it. Deploy first with `flai kluster deploy S-nnnn --job` or `kluster_deploy`;
- the `checks` host action is off, or no checks are named;
- the `kluster` host action is off, the manifest has no `kluster:` block, or the block names no `deploy`;
- the worktree has uncommitted changes, or the story is not in progress or in review.

A refusal carries the operator's buttons for the steps that are theirs, in the answer's `actions`: **Turn on checks** for the `checks` host action off, **Turn on kluster** for the `kluster` host action off or no block, and **Deploy S-nnnn** then **Run the checks** for a namespace not deployed at the head. Its words keep your commands and name the buttons. A checks job that ends refused keeps them in its state, `S-nnnn.job.json`: **Deploy S-nnnn** and **Run the checks** when nothing passed at the head, and **Start the cluster** when flai could not heal the cluster's kubeconfig before the checks, beside the words that say to run `flai kluster up`. No checks named carries no button.

`flai guard` lets a story's agent run `flai checks run S-nnnn --job` for its own story, written plainly, and call `kluster_checks`. It refuses every sub-agent both, a request for another story, and `--job` set false.

### A story's agent works in its namespace

Each deploy of a story gives its namespace a kubeconfig of its own, and the story's agent runs commands and reads logs there with it (S-0763, [ADR-0292](../../design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §2):

```bash
flai kluster exec S-0763 -- kubectl get pods                 # run a command against the namespace
flai kluster exec S-0763 -- make integration-test            # the project's own tests, with the namespace's variables
flai kluster log S-0763 --step deploy                        # a step's whole log
flai kluster log S-0763 --step build-api --json
flai kluster env S-0763                                      # the namespace's variables, as export lines
flai kluster env S-0763 > /tmp/s-0763.env && . /tmp/s-0763.env && kubectl get svc  # your own command with them
```

- **The namespace's kubeconfig.** Once the deploy step of a story's deploy passes, flai makes a ServiceAccount `flai-agent` in the namespace, bound to the cluster's `edit` ClusterRole, and writes `.flai-cache/kluster/agents/s-nnnn.kubeconfig` with a token valid for 24 hours, readable by you alone. It reads and changes what is in the namespace, and the cluster refuses it anything else. Every deploy writes a new one, the default namespace gets none, and the teardown removes it. A failure to write it fails the deploy step, in its log.
- **`exec`** runs the command in the story's worktree with the namespace's variables, as its deploy gets them at the commit it was deployed at, but `FLAI_KLUSTER_IMAGES` and `FLAI_KLUSTER_COMPONENT`, and with `KUBECONFIG` the namespace's own kubeconfig in place of flai's. The variables name the cluster the namespace was deployed to, from the `kluster:` block your branch had at that commit, even where it names another cluster than main's. When that block cannot be read there, `exec` names the commit and runs nothing. Your shell's own `KUBECONFIG` and `FLAI_KLUSTER_*` are replaced. flai exits with the command's exit code. It runs while the namespace has a record, a failed deploy's included, so that you can look at what failed; with no record it says to deploy the story first with `flai kluster deploy S-nnnn --job`.
- **`log`** prints a step's log of the namespace's last job, `build`, `build-<name>`, `load`, `deploy`, or `teardown`, read as the Deployments page's live feed reads it. A log that is not there exits 1.
- **`env`** (S-0661) prints the variables `exec` runs a command with, of the same cluster, one `export NAME='value'` line each, sorted and quoted for sh and zsh; `--json` prints one object. It refuses a block it cannot read as `exec` does. It needs no worktree, and runs while the namespace has a record, saying on standard error when it has no kubeconfig yet. In your own shell, `eval "$(flai kluster env S-nnnn)"` sets them. The guard refuses a story's agent a line with `$`, so the agent writes them to a file and sources it on the same line, as above, or uses `exec`.
- **Your own story only.** All three act for the session's story alone, as `--job` does, and need neither flai serve nor the `kluster` host action.
- **In a container** (S-0834, [ADR-0319](../../design/adrs/0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md)). All three work for a story's agent in its container too. Each time flai writes the namespace's record, it copies the record, the step logs, the state folder, and the kubeconfig into the story's cache folder, `.flai-cache/agents/S-nnnn/kluster/`, which the container mounts; a teardown that passes removes the copy. Where the main checkout's `.flai-cache/kluster` is not there, as in the container, the commands read that copy. `KUBECONFIG` and `FLAI_KLUSTER_STATE` then name the copy's kubeconfig and state folder. Off the host's network the container has `FLAI_KLUSTER_API_HOST=host.docker.internal`, and `env` and `exec` give `KUBECONFIG` as `agents/s-nnnn.container.kubeconfig` in the copy, written again on each call: the API server at that host, its port kept, and the certificate still checked against the name it was issued for. The copy does not follow a step's log while the step runs: wait for the job's `kluster` event, then read the log. From the container, `flai kluster deploy --job`, `flai kluster teardown --job`, and `flai checks run --job`, with `--wait`, work as on the host, as do the MCP tools `kluster_deploy`, `kluster_checks`, and `kluster_teardown`. Where the main checkout's `.flai-cache/kluster` is not there, the commands write the request in the story's cache folder, `.flai-cache/agents/S-nnnn/kluster-requests/`, beside the copy; flai serve takes it there, answers there, and writes the job's state there too, so `--wait` reads it ([ADR-0327](../../design/adrs/0327-a-story-s-container-asks-flai-serve-for-its-kluster-jobs-through-a-requests.md)). [kluster.md § The agent's copy](../../design/system/kluster.md#the-agents-copy-s-0834) has the details.

`flai guard` lets a story's agent and its sub-agents run `env`, `exec`, and `log` for their own story, written plainly, with no `$`, backtick, brace, glob, `~`, or backslash before the `--`; the command after it may use the shell freely. It refuses them for another story's namespace or the default one, and every session with no story of its own, such as the planner, the orchestrator, and your own sub-agents. It refuses every agent and sub-agent the `kluster` program but `kluster status`, and any shell line that names flai's kubeconfig for the cluster, `.flai-cache/kluster/kubeconfig`. Your own shell runs them all.

### What flai says of the namespace before review

In a project whose `kluster:` block names a `deploy`, a story's agent deploys the story at its branch's head, runs the checks against its namespace, and ticks each criterion it verified there before the close-out and the move to review. It leaves unticked only what it could not verify, with the reason in the story's Notes, and asks you to [waive it](#waiving-a-criterion) (S-0662, [ADR-0292](../../design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §6). flai reads the namespace's record at each step after, and refuses nothing for it until the acceptance.

**At the head.** A deploy or checks run stands at the story's head when its commit is the head, or when every file that differs between them is under `design/`, `docs/`, or `wip/` (the folders your manifest's layout names for them). So the issues the close-out commits do not undo a deploy, and neither does a rebase over commits of main that changed only those folders ([ADR-0423](../../design/adrs/0423-a-kluster-namespace-s-record-is-at-a-story-s-head-when-no-path-outside-the.md)). A difference in any other file, whether the story's commits or a rebase brought it, puts the deploy behind the head, and flai says which files.

**The pack.** A story's pack names its namespace and the commands for it, in its header and in the MCP `prime` answer, while `kluster.agent_namespaces` is not 0:

```text
kluster: the story's namespace is s-0662
  deploy  flai kluster deploy S-0662 --job, or the MCP tool kluster_deploy
  checks  flai checks run S-0662 --job, or the MCP tool kluster_checks
  exec    flai kluster exec S-0662 -- <command>
  env     flai kluster env S-0662
  log     flai kluster log S-0662 --step <step>
```

and a line saying to deploy and check before review. It comes from the manifest alone; the `kluster` host action still gates the requests.

**The move to review.** `flai move` and the MCP `item_move` read the record on a move whose transition names the rule `kluster-verified`, at the severity the transition gives it ([Transitions and who makes them](../../design/system/workflow.md#transitions-and-who-makes-them)). The baseline names it at `warn` on in-progress to review. The rule says nothing when the block names no `deploy`, the `kluster` host action is off, or `kluster.agent_namespaces` is 0. Otherwise:

- When the namespace is not deployed at the head, or its checks did not pass there while `checks` is on, the move warns, saying what stands and naming `flai kluster deploy S-nnnn --job` and `kluster_deploy`, and `flai checks run S-nnnn --job` and `kluster_checks` with `checks` on. The move is made all the same: the review deploys what has not passed at the head. A workflow file that sets the rule to `refuse` refuses the move instead, with the same words and `then move it again`.
- The refusal of a criterion neither ticked nor waived adds whether the namespace was deployed and checked at the head.
- A record or host configuration flai cannot read is a warning, whatever the rule's severity.

**The close-out.** `flai verify` runs a step `kluster` after `check`, in a project with a `kluster:` block. It runs nothing on the cluster:

| The step | When |
|----------|------|
| Passes with a note, and records nothing | The `kluster` host action is off, the block names no `deploy`, `kluster.agent_namespaces` is 0, or the record cannot be read here, as in a close-out in the story's container, which does not mount the main checkout's `.flai-cache/kluster` |
| Records the deploy and checks run and passes | Otherwise, with a note saying what stands at the head and, when something has not passed there, the command to run. Not deploying, a deploy behind the head, and a cancelled checks run are no failure |
| Fails | The deploy failed at the head, or, while `checks` is on, the checks run failed or timed out there. It names the error, `flai kluster log S-nnnn --step <step>` or the checks log, and the deploy command |

`flai verify S-nnnn --last` prints what the step recorded after the verdict, and `--json` carries it as `kluster`:

```text
kluster: S-0662's namespace s-0662 is deployed and checked at the head 4f1c2a9e0b7d
    deploy at 4f1c2a9: passed, asked by agent-S-0662, ended 2026-11-13T07:51:46Z, at the head
    checks at 4f1c2a9: passed, log /home/you/system-flow/.flai-cache/checks/S-0662-20261113T074902Z.log, at the head
```

A deploy line names its exit code and the failed step's log when it failed, and `asked in a shell` when no agent asked. A record behind the head says `not at the head:` and why. A checks line says `checks: none ended since the deploy` when none has.

**What the agent and you read.** The MCP `item_get` gives a story `kluster`: the namespace, its head, the last deploy with its commit, outcome, failed step, who asked, its times, and its steps' logs, the last checks run with its commit, outcome, and log, whether each passed at the head, `passed`, and the commands. It reads the record live, on the host, beside `pull_request`, and `kluster_error` says why it could not. The dashboard's review page shows the same under the acceptance criteria ([Reviewing a story](flaiover.md#reviewing-a-story)). The record keeps no asker or end time for a checks run; `flai checks status S-nnnn` has who asked.

**The orchestrator's acceptance.** The orchestrator may name the record as a criterion's evidence in place of files ([When the orchestrator accepts](#when-the-orchestrator-accepts)).

### When a story's deploy or its checks fail

While the `kluster` host action is on and the block names a `deploy`, `flai serve` deploys each story that enters a state whose `runs:` names `deploy` into its namespace, and deploys it again in place at each new head. The baseline names it on review alone, so on the baseline a story is deployed when it enters review. With the `checks` host action on, and the state's `runs:` naming `checks`, it then runs the checks against that namespace. A story whose namespace's deploy already passed at its head, such as one its agent asked for, is not deployed again: when only its checks have not passed there, they run alone against the namespace as deployed (S-0835). A state whose `runs:` names no cluster step deploys nothing ([kluster.md](../../design/system/kluster.md#what-happens-when), S-0810).

The deploy and the checks are the last steps of the job flai serve runs on entering the state. The job first rebases the story's branch onto main and runs the suites the state names ([What a state's runs starts](../../design/system/workflow.md#what-a-states-runs-starts-s-0810)). So with a cluster set up, a story entering review on the baseline is rebased first. A cluster step the project cannot run is skipped, and the job's record says why: no `kluster:` block, no `deploy`, the `kluster` host action off, or, for a state of the `active` kind, no agent namespace free. The checks are skipped too when the `checks` host action is off or no checks are named. A skip never holds the story. In a project with no cluster the job runs nothing on entering review.

A deploy that fails, or a checks run that does not pass, sends the story back (S-0694, [ADR-0254](../../design/adrs/0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md)):

- `flai serve` opens one thread on the story, `flai serve could not deploy S-nnnn into its kluster namespace` or `flai serve's checks against S-nnnn's kluster namespace failed`, naming the job, the step, the commit, and the log. A later failure adds to it.
- It moves the story back as `flai` by the send-back transition out of its state, review to in-progress on the baseline, with a reason naming the job, the step, and the commit. A story no longer in that state at that commit, one whose action you turned off meanwhile, or one in a state the workflow gives no send-back transition out of, is not moved, and the thread says why.
- It keeps the story's namespace as the failure left it, so that you and the story's agent can look at what failed: `flai kluster deployments` and the Deployments page show it. Nothing tears it down while the story is in progress, as for every story in progress since S-0660.
- With the `agent` host action on, it starts the story's agent once on the thread. The agent fixes the change, or says on the thread that the cause is outside the story, such as the cluster's shared services.
- Once the story is back in the state, at a new commit or the same one, it is deployed again in place, unless its deploy passed at its head, such as one its agent asked for. Then, while `checks` is on, its checks run alone against the namespace as deployed when they have not passed at the head, and nothing runs when they have (S-0835). The story's move back to review resolves either thread, at a new commit or the same one. A deploy that passes resolves the deploy's thread still open, and a checks run that passes the checks', whether the agent or the review asked for them. A deploy or checks run in review that fails opens a new thread. Cancelling or accepting the story tears its namespace down and resolves its threads.

These threads carry the operator's steps as buttons, beside their words ([ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). A deploy's thread carries **Deploy S-nnnn**. The checks' thread carries **Run the checks**, which runs them again against the namespace as deployed, and **Deploy S-nnnn**. The thread on a failed teardown carries **Tear down S-nnnn's namespace**, and the thread on a failed promotion **Promote main**. The dashboard asks before either. The words name each button and where its run shows, Ops › Deployments or the Checks section of the review page. Where the story's agent acts on the thread, the words keep its commands, such as `flai kluster deploy S-nnnn --job` and `flai kluster deployments`, beside the buttons. The thread on a state job that waits on its deploy for 15 minutes carries **Deploy S-nnnn** too ([Close-out jobs](../operators/index.md#close-out-jobs-s-0546)).

A deploy, checks run, teardown, or promotion that a stop of `flai serve` cuts, such as an auto-upgrade's restart, is no failure ([ADR-0335](../../design/adrs/0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md)). It ends `interrupted` in the namespace's record and in `flai checks status`, opens no thread, and sends nothing back. The next `flai serve` deploys or checks the story again at the same head, and promotes main again when the stop cut its promotion. A job the story's agent asked for is asked for again once, and its `kluster` event with the outcome `interrupted` is followed by the new job's. An operator's `flai checks cancel` and a run past its timeout still count as a failure and send the story back. While an auto-upgrade waits for the kluster job that runs, `flai serve` starts no other: `kluster_deploy`, `kluster_checks`, `kluster_teardown`, and their `--job` commands answer `held`, with the release they wait for, and exit 0, and the job is queued once `flai serve` has restarted.

While the action is on, the story's acceptance waits for this. Every acceptance of a story, yours, the dashboard's, the orchestrator's, and the merge queue's, is refused with the blocker `kluster` until its namespace was deployed at its branch's head and, while `checks` is on, the checks run against it passed there, at its head as [What flai says of the namespace before review](#what-flai-says-of-the-namespace-before-review) says. The blocker names the namespace's last job, its commit, and its outcome. `flai accept --dry-run` lists it, and with `--json` it is in `kluster_blocker`, with `kluster_why`. The merge queue lists such a story as not eligible, with the reason `kluster`, and does not batch it; the orchestrator may still enqueue it, and the queue waits for the deploy.

When the cause is outside the story, land it anyway:

```bash
flai accept S-0042 --by alex --without-kluster    # or flai move S-0042 done --without-kluster
```

`--without-kluster` lands the story by hand, outside the merge queue, and writes, with its commit, an `### Accepted without the kluster gate` section in the story's `## Notes`: why the gate held it, who accepted, and when. It is yours alone: it is refused with `--by orchestrator` and with `--batch`, and the board and the dashboard do not take it. While the action is off, or once the gate passes, it changes nothing.

## Check the repository

```bash
flai check            # errors exit 1
flai check --strict   # warnings exit 1 too, save review over its limit, an epic behind its stories, and an unwritten narrative; use this in CI
flai check ../other-repo --json
flai check --strict --story S-0249                   # findings outside S-0249 are notes that do not fail the run
flai check --strict --story S-0249 --record-issues   # and each rule's are recorded in an issue
flai check --strict --story S-0249,S-0250           # findings outside both are notes, as a merge queue batch runs it
flai check --fix      # rewrite the generated files it reports, then check again
```

Every finding is one line, `path:line: level: rule: message`, so editors and CI annotate it. Rules cover the manifest and layout, every work item in `kanban/` and `archive/` (front matter, IDs and file names, parents and children, state history, acceptance criteria, required sections), narratives and their index, the board's WIP limits and pull order, front matter on `design/` and `docs/` files including ADR numbering, the design token file ([Keep a design system](#keep-a-design-system)), component examples ([Component examples](#component-examples)), and role files ([Role files](#role-files)). `README.md` files are exempt from front matter.

Two files are generated from others: the issues summary, `design/issues/summary.md`, from the issue files, and the ADR index, `design/adrs/README.md`, from the ADR files ([ADR-0228](../../design/adrs/0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md)). `flai check` warns with `issues.summary` or `adr.index` when one differs from what its folder renders. `--fix` rewrites each generated file a finding names, as `flai issue summary` and `flai adr index` do, then checks again. It prints `rewrote <path> (<rule>)` for each file, or `rewrote nothing`, before what remains, and `--json` adds `fixed`, each a `rule` and a `path`. It rewrites no hand-written file and fixes no other finding. With `--story`, it passes over a finding outside the story.

`--strict` fails on every warning but sixteen. One is `board.wip-limit` for review over its limit: only you clear it, by accepting or sending back a story (S-0243, [ADR-0073](../../design/adrs/0073-a-full-review-holds-the-pull-and-flai-check-strict-passes-over-review-over-its.md)). Another is `epic.lags-stories`, an open epic that its stories put further on than its status, because it was moved before S-0200 or moved back by hand: the message names the `flai move`s that catch it up, or `flai accept E-nnnn` when its stories are all done, and only you move an epic ([ADR-0076](../../design/adrs/0076-an-epic-follows-its-stories-to-ready-and-in-progress-with-the-first-to-review.md)). Neither must stop an agent's close-out of another story. The third is `narrative.state`, a story in progress or in review whose narrative's `## Current state` or `## Next steps` is not written (see [Agent narratives](#agent-narratives)): a narrative is unwritten from `flai stream open` until its agent first writes it, and `flai verify` stops the story before review. The fourth is the note `components.examples` gives when it cannot check examples, with no `node`, no Svelte sub-project, or a sub-project whose svelte is not installed ([Component examples](#component-examples)). The fifth is `touches.folder`, a story in progress whose claim, narrowed by its tasks' touches, keeps a folder touch ([Touches](#touches)): the finding names the folder, how many files it holds, and the ready stories it holds through it. The sixth is `wip.after-hub`, a story not done or cancelled that three or more stories in backlog, ready, or in progress name in `after`, naming them ([Waiting for another story](#waiting-for-another-story)). A story keeps its folder until its tasks name files, and only the stories that name a hub can drop it from their `after`, so neither stops a close-out ([ADR-0188](../../design/adrs/0188-a-task-takes-no-folder-touch-the-planner-s-folder-touch-on-a-story-needs-the.md)). The seventh is `wip.after-reason`, a story not done or cancelled whose `after` names a story its `## Notes` do not name, once for each such story, on its `after` line ([Waiting for another story](#waiting-for-another-story), [ADR-0230](../../design/adrs/0230-a-ready-story-whose-claim-overlaps-a-story-in-progress-is-held-only-when-a.md)): it asks for a reason without stopping a close-out or an edit, as `wip.after-hub` does. The eighth is `roles.baseline`, a built-in role file your project lacks: flai runs its baseline in the file's place, and only your `flai upgrade` adds the file ([Role files](#role-files)). The ninth is `wip.overlap`, two stories in progress whose claims overlap outside the shared paths: since S-0551 a ready story that overlaps a story in progress starts when a trial merge of that story's branch is clean, so the overlap is the state of the board, and the trial merge at sync settles what conflicts between the two ([Touches](#touches), [ADR-0230](../../design/adrs/0230-a-ready-story-whose-claim-overlaps-a-story-in-progress-is-held-only-when-a.md)). The tenth is `agent.image` when an image the project's agents need is not built on this host or is stale, or `docker` is not on `PATH` or cannot say: only building it clears it, which no story branch does ([In a container](#in-a-container-the-container-harness)). A layer whose Dockerfile is not a file still fails `--strict`. The eleventh is `docs.unstarted-story`, a line of a design or docs file, outside code, that names a story in backlog or ready: a living document says what is true now and leaves a story's plan to the board, since a list of stories still to come is the line each later story rewrites ([ADR-0324](../../design/adrs/0324-flai-check-advises-docs-unstarted-story-on-a-living-design-or-docs-line-that.md)); ADRs and `README.md` indexes are left out, and a check scoped to a story leaves out the warnings on files the story does not change. The twelfth is `checks.host-wide`, on `system-flow.yaml` of a project with the checks host action on, when the host's configuration still holds a host-wide checks list from an older flai: every checks run on the host is refused until you move or clear it, which no story branch does ([The checks host action](../operators/index.md#the-checks-host-action-s-0082)). `flai check` reads the host configuration from `FLAI_CONFIG`, else `~/.flai/config.json`, and never writes it. The thirteenth is `agent.refused`, an option of an agent in `system-flow.yaml` or in an open story that its harness on this host refuses, so that no agent starts with it ([Who works a story](#who-works-a-story-its-agent)). The fourteenth is `item.unknown-field` on a work item's field that the project's own flai knows and yours does not, described below. The fifteenth is `host.confirm-after`, on the `orchestration` block of `system-flow.yaml`, when `orchestration.permissions.confirm_after` is set and your host has the `delegate` action on for the project: nothing is confirmed by timeout then ([Threads](#threads)). Remove the key with `flai manifest set --unset orchestration.permissions.confirm_after`, or keep it for when the action is off. The sixteenth is `threads.decision-summary`, a [decision of the delegate's](#the-delegates-decision-on-a-thread) whose summary breaks a rule, on the line of its entry's heading: an entry on a thread is not rewritten, so nobody clears it. All sixteen are still printed, the summary line ends `(N that --strict passes over: review over its limit, an epic behind its stories, and a built-in role file the project lacks, which only the operator clears, or a narrative not yet written, which flai stream state writes, or component examples left unchecked for want of node, a Svelte sub-project, or a sub-project's svelte, or the project's image layer not built or left unchecked for want of docker, which only building it clears, or a host-wide checks list the host configuration still holds, which only the operator moves or clears, or a retired provider the host configuration, the manifest, or an open story still names, which only moving its values to a harness clears (ADR-0369), or a story in progress keeping a folder touch or a story three or more open stories name in after, which only their stories clear, or two stories in progress whose claims overlap, which the trial merge judged (ADR-0230), or a work item's field that this flai does not know and the project's own does, which its story's landing or a newer flai clears (ADR-0424))`, its count taking in `wip.after-reason`, `docs.unstarted-story`, `checks.host-wide`, `agent.refused`, `host.confirm-after`, and `threads.decision-summary` too, and `--json` counts them in `advisory` as well as `warnings`. Ready or in-progress over its limit still fails `--strict`.

`--story S-nnnn` scopes the run to one story, as a story's close-out does (S-0249, [ADR-0085](../../design/adrs/0085-a-close-out-s-flai-check-reports-findings-outside-the-story-as-notes-and.md)). A finding is inside the story when it is on the story's or one of its tasks' files, its narrative, a thread anchored on the story or one of its tasks, a conversation the story is one of the two of, a path its branch changes against the main branch, or a path uncommitted in its worktree. Every other finding is outside it: a markdown finding in a thread, or an error on the main branch no longer stops the close-out of a story that did not cause it. A `wip.overlap` between the story and another story in progress is outside it too, since the pull hold and the other story's agent clear it, and one between two other stories is left out ([ADR-0115](../../design/adrs/0115-a-close-out-records-no-wip-overlap-and-notes-only-an-overlap-naming-its-story.md)). An `item.archive`, a done or cancelled item that waits to be archived, is left out when it is outside the story: it never names a story in progress, and only `flai archive` in the main checkout clears it, where `flai check` without `--story` still warns on it ([ADR-0122](../../design/adrs/0122-a-close-out-records-no-item-archive-and-a-check-scoped-to-a-story-leaves-out.md)). So is a `board.wip-limit`, a column of the board over its limit: the board counts the main checkout's stories, which no story branch changes, and only your acceptances, cancellations, or a raised limit clear it, while `flai check` without `--story` still reports it and `--strict` still fails on ready or in-progress over its limit (S-0348, [ADR-0133](../../design/adrs/0133-a-close-out-records-no-board-wip-limit-and-a-check-scoped-to-a-story-leaves-out.md)). So is a `board.wip-state`, unless the story changes `wip/kanban/board.md`, when it is inside, or the workflow file, when it stays as a note outside, so that a story that takes `limit: true` off a state sees the limit the board's next write drops (S-0844). So is an `issues.no-story`, an open issue no open story links, outside the story: it names that issue, not the story, and only your choice of a story for it clears it, on a story's review page when you accept or with `flai issue story`. One on an issue file the story changes stays inside, and `flai check` without `--story` still warns on every one (S-0365, [ADR-0136](../../design/adrs/0136-a-close-out-records-no-issues-no-story-and-a-check-scoped-to-a-story-leaves-out.md)). So is a `threads.archived`, an open or answered thread on a finished item, outside the story: it names that thread, not the story, and only you or the thread's opener clear it, with `flai thread resolve` or `flai thread resolve --finished` in the main checkout. One on a thread anchored on the story or one of its tasks stays inside, and `flai check` without `--story` still warns on every one (S-0366, [ADR-0137](../../design/adrs/0137-a-close-out-records-no-threads-archived-and-a-check-scoped-to-a-story-leaves.md)). So is a `threads.decision-summary`, a decision of the delegate's whose summary breaks a rule, on another story's thread: nobody clears it, and `flai check` without `--story` still prints it. So is a `touches.folder`, a `wip.after-hub`, or a `wip.after-reason` on another story: the story's own are kept, advisory, and `flai check` without `--story` still warns on every one (S-0468, [ADR-0188](../../design/adrs/0188-a-task-takes-no-folder-touch-the-planner-s-folder-touch-on-a-story-needs-the.md); S-0551). So is the note `components.examples` gives when it could not check examples for want of `node` or a sub-project's svelte, as in a story's worktree with no `node_modules`, unless the story changes a file under the folder it names: only installing the tool clears it, and `flai check` without `--story` still reports it (S-0446, [ADR-0171](../../design/adrs/0171-a-sub-project-whose-svelte-is-not-installed-gets-one-components-examples-note.md)). So are the three `agent.image` findings only the host clears, `docker` not on `PATH`, `docker` unable to say, and the layer's image not built, as in a close-out inside an agent container, unless the story changes `system-flow.yaml` or the layer's Dockerfile: only the host's Docker and a built image clear them, and `flai check` without `--story` still reports them. A layer that is not a file stays a finding, inside or outside the story, since a story can fix it (S-0582, [ADR-0255](../../design/adrs/0255-a-check-scoped-to-a-story-leaves-out-the-agent-image-findings-only-the-host.md)). So is a `checks.host-wide`, unless the story changes `system-flow.yaml`: only your `flai serve checks move` or `flai serve checks clear --host-wide` clears it, and `flai check` without `--story` still reports it ([ADR-0341](../../design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md)). So is a `host.confirm-after`, by the same rule. A markdown finding on the narrative of another story that is neither done nor cancelled is left out too: that story's agent edits its narrative by hand, and that story's own close-out checks the narrative and stops on the finding ([ADR-0123](../../design/adrs/0123-a-close-out-records-no-markdown-finding-on-another-open-story-s-narrative-and-a.md)). So is a `narrative.state` finding there, a `## Current state` or `## Next steps` that story's agent has not yet written: only it can write them, and its own close-out stops on them ([ADR-0125](../../design/adrs/0125-a-close-out-records-no-narrative-state-finding-on-another-open-story-s.md)). So is a `narrative.missing` on another story, one in progress or in review with no narrative: only that story's agent or you can open it, with `flai stream open` on that story, and the check without `--story` still reports it ([ADR-0256](../../design/adrs/0256-a-close-out-records-no-narrative-missing-and-a-check-scoped-to-a-story-leaves.md)). So is an `item.blocked-closed` on another item, a done or cancelled item, archived ones included, whose blocked interval was left open at its close: only `flai unblock` on that item, in the main checkout, closes it, and the check without `--story` still reports it. One on the story's own item or one of its tasks stays inside ([ADR-0296](../../design/adrs/0296-a-close-out-records-no-item-blocked-closed-and-a-check-scoped-to-a-story-leaves.md)). So is a `story.unaccepted` on another story, a done story never accepted or one whose `story/S-nnnn` branch was never merged: only `flai accept`, or merging or deleting the branch, in the main checkout, clears it, and the check without `--story` still reports it ([ADR-0299](../../design/adrs/0299-a-close-out-records-no-story-unaccepted-and-a-check-scoped-to-a-story-leaves.md)). So is an `item.unknown-field` that `--strict` passes over, on another story's item: that story's landing or a newer flai clears it ([ADR-0424](../../design/adrs/0424-flai-check-passes-over-a-work-item-s-unknown-field-that-main-or-the-item-s-own.md)). A markdown finding on any other file outside the story, such as a thread, a task, or the narrative of a done or cancelled story, stays outside. A finding outside keeps its level and is printed with `(outside S-nnnn)`, but neither an error nor `--strict` fails on it. The summary line counts them, and `--json` marks each `outside` and counts them in `outside`.

`--record-issues`, with `--story`, records each rule's findings outside the story in `design/issues`, so you can see where they occur. It records no `wip.overlap`: an overlap is the state of the board, not a defect, and the pull hold, the `overlapped` change, and the trial merge at sync report it to the agents who can act. Nor does it record an `item.archive`, a `board.wip-limit`, an `issues.no-story`, a `threads.archived`, a `threads.decision-summary`, a `touches.folder`, `wip.after-hub`, or `wip.after-reason` on another story, the `components.examples` note for examples left unchecked, the `agent.image` findings only the host clears, a `checks.host-wide`, a markdown or `narrative.state` finding on another open story's narrative, a `narrative.missing` on another story, an `item.blocked-closed` on another item, a `story.unaccepted` on another story, or an `item.unknown-field` that `--strict` passes over on another story's item, which the scoped run has left out. Each rule has one open issue, titled ``flai check finds `<rule>` outside the story at close-out``: the first finding opens it with class `efficiency`, and each later story that meets the rule bumps its count, with an instance naming the story and the findings. Running the check again for the same story and findings records nothing new. A finding on a work item is recorded only when it still holds once the checked writes in flight have finished: the record step takes the checked-write lock, checks those items again, and passes over, with a warning, a finding a refused creation or edit left for a moment ([ADR-0283](../../design/adrs/0283-a-close-out-s-record-step-confirms-each-finding-outside-the-story-on-a-work.md)). When it cannot take the lock it warns and records them as before. The issue is written in the checkout the run reads, which at close-out is the story's worktree, and `summary.md` is regenerated:

```text
$ flai check --strict --story S-0249 --record-issues
wip/threads/TH-0120-<slug>.md:23: warning: markdown.MD012: MD012/no-multiple-blanks Multiple consecutive blank lines [Expected: 1; Actual: 2] (outside S-0249)
1139 items checked, 0 errors, 1 warnings; 1 outside S-0249, notes the run passes over
recorded markdown.MD012 outside S-0249 in I-0070 (opened)
```

`scripts/close-out.sh` passes both flags to the check through `scripts/check.sh`, and commits the issues it records. Run without `--story`, as CI and `make` do, the check counts every finding.

`--story` takes several stories, comma-separated or repeated (`--story S-0249 --story S-0250`), as the merge queue's batch names the stories it verifies (S-0464, [ADR-0183](../../design/adrs/0183-the-merge-queue-s-batch-and-each-bisection-step-run-their-tiers-with-merge.md)). A finding is inside when it is inside any of them, and outside only when it is outside every one, printed with `(outside S-0249, S-0250)`. `--record-issues` is refused with more than one story: it records a close-out's findings, and a batch records none.

When the project has a markdownlint configuration at its root, `flai check` also lints every markdown file under the wip folder with it and warns on each finding, `markdown.MD024` and the like, with markdownlint's own message: work items, threads, conversations, and narratives are written in the main checkout, where a story's own lint never runs, and would otherwise reach CI unlinted. flai checks the markdownlint rules what it writes can break (headings, blank lines, trailing spaces, lists, emphasis, code spans, fences, bare URLs and email addresses, and a table row whose unescaped pipes, those in a code span among them, give it more or fewer cells than its header); your CI's markdownlint still checks the rest. Without a configuration nothing is linted.

flai takes the rules from the file markdownlint-cli2 takes them from, the first of these at the root:

| File at the root | What flai lints with |
|------------------|----------------------|
| `.markdownlint.jsonc`, `.json`, `.yaml`, or `.yml`, in that order | Its rules, even when a `.markdownlint-cli2` file beside it has a `config` key |
| `.markdownlint.cjs` or `.mjs` | Nothing: it is a script, which flai does not run |
| `.markdownlint-cli2.jsonc` or `.yaml`, in that order | The rules under its `config` key, or markdownlint's defaults when it has no such key |

So a `.markdownlint-cli2.yaml` that only ignores paths can stand beside `.markdownlint.yaml`, whose rules flai then uses. flai follows `extends` from file to file. Each path is relative to the file that names it, absolute, or below your home folder with `~/`. A key both files have takes the naming file's value, whole. An `extends` that leads to a missing file, to one that cannot be read or parsed, or round in a cycle is an error that names the files, as a malformed configuration is: `flai check` warns `markdown.config` and lints nothing, and flai refuses what it would lint before writing. flai does not look up an npm package named in `extends`, which markdownlint does: name a file's path instead.

The same lint guards what flai writes there. `flai story new`, `flai task new`, `flai epic new`, `flai edit`, `flai thread new`, `reply`, and `resolve`, `flai message send` and `reply`, `flai stream log`, `flai stream state`, and the MCP tools that do the same refuse a body or entry that would bring a finding, name the rule and the line, and write nothing. A title loses a trailing `.`, `,`, `;`, `:`, or `!`, which a heading may not end with. A reply and a resolution by one author in the same second share one entry heading.

Whether or not the project has a markdownlint configuration, `flai check` reports an error, `markdown.conflict-marker`, on each line of a markdown file under the design, docs, and wip folders, or at the root, that opens or closes a merge conflict: one that begins with `<<<<<<<`, `|||||||`, or `>>>>>>>` followed by a space or the line's end. Such a line means a conflict was added to git unresolved. Resolve it, keeping what both sides meant, and remove the markers. A line of `=======` alone is not reported, since markdown uses it to underline a heading.

`flai check` warns `instructions.missing`, on `CLAUDE.md`, when the project's root has neither `AGENTS.md` nor `CLAUDE.md`, the map a harness reads first: Claude Code reads `CLAUDE.md`, and OpenCode reads `AGENTS.md`, else `CLAUDE.md` (S-0406). Add one at the root. A project made from the template has `CLAUDE.md`. Scoped to a story, the warning is outside it unless the story changes that file.

`flai check` reports a front-matter field it does not know, on a work item, a thread, a conversation, or an issue, on the field's line: `item.unknown-field`, `threads.unknown-field`, `messages.unknown-field`, or `issues.unknown-field`. A newer flai wrote it, or it is misspelled. It is an error, with one exception for a work item, which matters only in a project that builds flai itself. There `item.unknown-field` is a warning `--strict` passes over in these cases ([ADR-0424](../../design/adrs/0424-flai-check-passes-over-a-work-item-s-unknown-field-that-main-or-the-item-s-own.md), [A story uses the field it adds](../../design/system/work-hierarchy.md#a-story-uses-the-field-it-adds)):

- main's flai knows the field
- the flai of the item's own story branch knows it
- the clone has no such branch, and the story is in progress or waiting
- the story is cancelled

Everything else reads past an unknown field: the board, `flai serve`, and the MCP tools list the item, log a warning naming the file and the field, and keep the field when they write the file. When the flai on your host is older than the project, upgrade it ([Keeping the host's flai current](../operators/index.md#keeping-the-hosts-flai-current)).

A work item file that does not parse, or cannot be read, is one error, `item.unreadable`, on its path, line 1: `does not parse: <error>; flai leaves it out of every list of items until it parses: fix its front matter or remove it`, or `cannot be read: …; … make it readable or remove it` (S-0716, I-0344). flai lists and checks every other item. The check leaves out what follows only from the file's absence: `item.parent-missing`, a `story.after` or `task.after` entry that does not exist, `narrative.orphan`, `board.order` on its ID, and the markdown lint's findings on the file. `markdown.conflict-marker` stays. Scoped to a story, the file is the story's when its branch changes the file, or the file is named for the story or a task its body lists. Otherwise it is outside, a note that does not stop the close-out, and `--record-issues` checks it again under the checked-write lock and records it only if it still does not parse ([Work item hierarchy and schema](../../design/system/work-hierarchy.md#front-matter-schema)).

`flai check` checks the board's workflow too (S-0741): the `design/workflows/board.md` of the checkout it runs in when it has one, else the baseline flai carries, which passes every check. A project with no file gets no advisory: the baseline is a complete board, and `flai upgrade` adds the file. Each finding names the state, transition, timer, or item and says what to change in the file.

| Code | Means | What clears it |
|------|-------|----------------|
| `workflow.file` | The file has no front matter, misses a required field, or gives a value outside the allowed ones | Fix the field the finding names, such as `states[2].kind` |
| `workflow.rule` | A transition names a rule flai does not implement; commands still run, and each move skips the rule with a warning | Name one of the rules the finding lists, upgrade flai when a newer one has the rule, or ask for a story that adds yours |
| `workflow.timer` | A timer names a state the file lacks | Name a state of the file, or add the state |
| `workflow.state` | The file lacks exactly one initial state, one `accepted` state, or one `cancelled` state, or a transition leaves the accepted state | Mark one queue state `initial: true`, give one state each of the two closing kinds, and take the accepted state out of every `from` |
| `workflow.unreachable` | No chain of moves from the initial state reaches a state (a warning) | Add a transition into it, or remove it and list its name in the `aliases` of the state its items go to |
| `workflow.dead-end` | No chain of moves leads from a state to the accepted or the cancelled state, so an item there can never close | Add a transition out of it that leads there |
| `workflow.no-pull` | No transition, or more than one, gives stories the `pull` effect, or it does not go from a queue state to an active one | Give exactly one story move from a queue state to an active one `effects: [pull]` |
| `workflow.no-accept` | No transition, or more than one, gives stories the `accept` effect, or it does not go from a waiting state to the accepted one by `[acceptance]` | Give exactly one story move from a waiting state to the accepted one `by: [acceptance]` and `effects: [accept]` |
| `workflow.item` | An item's `status`, or a state in its history, is neither a state of the workflow nor an alias of one | Add the state back, or add its name to the `aliases` of the state its items go to |
| `workflow.suite` | The file names a suite, in a transition's `verify`, a state's `runs`, or `verify_at`, that no tier in `system-flow.yaml`'s `tests` has | Name a suite a tier gives, add `suite: <name>` to the tier it belongs to, or give `all` for every suite |
| `workflow.suite-unnamed` | A suite with a tier that is not `manual` is named by no transition's `verify`, state's `runs`, or point of `verify_at`, so no step runs it (a warning); none when the file gives `all` anywhere, or gives none of `verify`, `runs`, and `verify_at` and so reads as the baseline's | Name it in one of them, give `all`, or mark its tiers `manual: true` |

Every finding is an error but `workflow.unreachable` and `workflow.suite-unnamed`, which are warnings; `--strict` fails on both. The two suite findings hold the suites the file names against the tiers ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §9). They are reported only for a project's own file that flai can run, and neither stops a command: they are not among the errors that refuse to open the project. The rules on items read what kind of state an item is in, not its name: a story in a state of kind `waiting` needs tasks as one in review does, and the WIP limits and the pull order follow the states that take them ([Workflow and board policies](../../design/system/workflow.md)).

An error here but `workflow.rule`, `workflow.item`, and `workflow.suite` stops every other command, the MCP server, and `flai serve` ([The board](#the-board)); `flai check` alone still opens the project, to say what to fix ([ADR-0307](../../design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)). While the file cannot be run, it reports the file's findings, runs its other rules on the baseline, and leaves out the judgments of each item, and of the board's order and limits, against the workflow's states and moves, `workflow.item` and `item.sequence` among them: they would judge the items against a board the project does not run.

`flai check` also warns `board.wip-state` at a key's line under `wip_limits` in `wip/kanban/board.md` when the key names no state with `limit: true`: a state without it, an alias of one, or a name the workflow lacks. The board's next write drops such a limit. Give the state `limit: true` in the workflow file, or remove the line (S-0844, ADR-0301 §6). A limit keyed by an alias of a limited state counts as that state's, and the next write names the state.

`flai check` advises `workflow.lane-merge-queue` at the line of `merge_queue.batch_max` and of `merge_queue.coalesce` in `system-flow.yaml` while the workflow has the validating lane: the lane lands one story at a time within its own limit, and the merge queue builds no batch, so neither key does anything. Remove them, or keep them for a workflow without the lane; `--strict` passes over the advice ([ADR-0394](../../design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md) choice 5).

`item.sequence` passes over an archived item's acceptance from a waiting state the workflow's acceptance no longer leaves, such as review on a board that gained the validating lane: the archive is not edited ([Add a state](../operators/runbooks/change-the-board.md#add-a-state)).

## Run the tests for what changed

`flai test` runs the project's test and lint tiers for the files and folders you give it, and answers pass or the first findings (S-0273). It runs in the checkout of the working directory: a story's worktree or the main checkout. A Go package is given as its folder.

```bash
flai test flai/internal/verify          # the tiers that path selects
flai test docs/users/flai.md --json     # the result as JSON
flai test                               # what this checkout changed against the main branch, committed or not
flai test --all --max 10                # every tier but the manual ones, all_only ones too, for the whole checkout
flai test gateway                       # the tier named gateway, alone, for the whole checkout
flai test --suite static flai/internal/verify  # only the static suite's tiers that the path selects
flai test --suite integration --all     # every tier of the integration suite but a manual one
```

The tiers are the manifest's `tests` ([Project manifest](../../design/system/project-manifest.md), [settings](../operators/settings.md)). A tier runs when one of its `paths` selects a path you gave, in the manifest's order, cheapest first, and the run stops at the first tier that fails; the tiers after it are `not-reached`. A tier marked `all_only`, such as integration or smoke tests, does not run for paths alone: it runs under `--all`, by its name, and in a close-out that runs its suite. One that gives `paths` and whose command holds a placeholder also runs for the paths you give when you name its suite, `flai test --suite <suite> <path>...` (S-1078). A tier marked `manual` runs only when you name it: no path selects it, and neither `--all`, `flai verify`, nor the merge queue's batch runs it, so a tier that spends money or depends on an outside service, such as live gateway sessions, runs when you ask for it (S-0548). A tier's command names what it runs on: `{packages}`, the Go packages that hold the paths; `{importers}`, those packages and every package of the module that imports one of them; or `{files}`, the files. In this repository `vet` runs on `{importers}`, so a change that breaks a package importing yours fails `flai test`, not only the integration tier (S-0364). Its `go-test` runs the tests of the changed packages alone, with `-short`, on two cores, skipping the paid gateway tests and the tests that read the whole monorepo (S-0548). `integration-changed` runs the tests of the changed packages and of every package that imports them, without `-short`, so with those that need real git: name it, `flai test --suite integration-changed flai/internal/taskdone`, to run them before the close-out, which runs `go-test` and no integration tier ([ADR-0411](../../design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md)). `integration` runs the whole Go suite, only once a story that changes `flai/` or `template/` enters the validating lane ([ADR-0409](../../design/adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md)). `go-test` passes `-timeout 10m`: `flai check` warns, as `manifest.tests-timeout`, of each tier whose `command` or `all_command` runs `go test` with no `-timeout`, naming the tier, since go's 10-minute default panics naming only the package and not the test that was slow, and `--strict` fails on it. Add `-timeout` with a duration above your slowest package's (S-0548). A tier that runs a script, such as the template's, is not inspected. A tier may name in `covers` the tiers whose tests it runs too (S-0342). When the run selects both, the covered tier is not run: it is listed in its place as `skipped go-test: covered by integration`, with no duration, and it never fails the run. In this repository `integration` covers `go-test` and `integration-changed`, which covers `go-test` too, and `flaiover` covers `flaiover-lint` and `vitest`. All three are `all_only`, so `flai test` on a few paths still runs `go-test`, and `--all` runs `integration` in its place. A manifest without `tests` has one tier, `scripts/test.sh`, for every path. Each tier runs with `FLAI_ROLE=verify`, whatever role ran `flai test`, so a test that runs flai's writes is not refused as the orchestrator (S-0311).

The answer is never a tier's whole log. Each tier is a line with its state and duration. The tier that failed lists its first findings, each as `path:line name: message`: a failure a Go test printed, a lint finding, a file gofmt would change, a failing vitest test. A Go test that failed more than once, such as a table test with several wrong rows, gives a finding for each failure it printed, so one run names every wrong row. A tier whose output flai does not read, a `plain` one, fails with one finding: its last lines and exit status, after the `go test` failure lines the last lines left out (`--- FAIL:`, `FAIL<tab><package>`, `panic:`), so the failing test is named even when the run went on long after it. `--max` caps them across the run, 5 by default, and a last line counts those left out:

```text
passed gofmt (310ms)
passed vet (2.1s)
failed go-test (14.8s)
flai/internal/verify/run_test.go:42 TestRunStopsAtTheFirstFailure: want 1 tier, got 2
not-reached markdown
```

A lone argument that names a tier runs that tier alone for the whole checkout, as `--all` runs it, with its `all_command` when it has one, whether it is `all_only`, `manual`, or neither: `flai test gateway` runs the tier named `gateway`. A name is read as the tier even where a file or folder has the same name; give `./docs` for the folder. A tier's name given with paths, with another tier's name, or with `--all` is refused, and so is a lone argument that is neither a tier nor a file or folder, naming the tiers (S-0548). The answer is the same as for paths, with no `paths`.

A manual tier may also run on its `test_schedules` entry, which `flai serve` keeps while the `manual-tests` host action is on ([The manual-tests host action](../operators/index.md#the-manual-tests-host-action-the-gateway-checks-on-a-schedule-s-0548-s-0985)). When a scheduled run fails, `flai serve` opens a thread to the operator that carries **Run the tier**, a button that runs the tier again in the main checkout and shows the run on Ops › Tests ([ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). The thread names the button, and no command.

A tier belongs to a suite: its `suite`, a kebab-case label, or, when it gives none, its own name ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md)). Several tiers may share a suite, and flai gives none a meaning. `--suite <name>` runs only that suite's tiers: those the paths select, an `all_only` one with `paths` and a placeholder in its command included, or with `--all` every one of it but a `manual` one, which still runs only when you name it. A tier of the suite that a tier of another suite covers runs, since the covering tier does not. A suite no tier is in is refused, naming the suites there are, and so is `--suite` beside a tier's name. A project made from the template has four suites:

| Suite | Tiers |
|-------|-------|
| `static` | `markdown` |
| `behavior` | `test` |
| `integration` | `integration` |
| `smoke` | `smoke` |

This repository puts its formatters and linters in `static`, its unit and render tests in `behavior`, `integration` and `race` in `integration`, `smoke` and `gateway` in `smoke`, and `integration-changed` in a suite of its own name, which runs only when you name it. The workflow file names the suites each step needs and runs, in `verify`, `runs`, and `verify_at` ([change the board](../operators/runbooks/change-the-board.md#name-the-suites-a-step-runs)), and `flai check` holds those names against the tiers. Since S-0807 the close-out runs the suites the story's next moves need ([Verify a story before review](#verify-a-story-before-review)); otherwise `--suite` is the way to run one suite, with `flai test` or `flai verify`. Since S-0810 a state's `runs` decides what flai serve runs when a story enters it. `flai test --at` runs the suites `verify_at` names for a point ([Run a project's suites in CI](#run-a-projects-suites-in-ci)).

With `--json` the answer is `{"passed": ..., "paths": [...], "tiers": [...]}`, each tier with its `name`, `command`, `state` (`passed`, `failed`, `not-reached`, or `skipped`), `exit_code`, `duration_ms`, and `findings`, each a `name`, `path`, `line`, and `message`, with `omitted` counting those left out. A skipped tier has `covered_by`, the tier that runs in its place.

The exit status is 0 on pass and 1 when a tier failed. It is 2 when `flai test` could not answer: an argument outside the checkout, one that is neither a tier nor a file or folder, a tier's name given with other arguments, `--all`, or `--suite`, a suite no tier is in, a refused `--at` ([Run a project's suites in CI](#run-a-projects-suites-in-ci)), a manifest whose `tests` are not valid (`flai check` names what is wrong), a main branch it cannot find with no paths given, or a run stopped before it finished.

A story's agent runs it between tasks, on the paths the task changed, instead of running `go test`, vitest, golangci-lint, or gofmt itself and reading their logs, and instead of handing that run to a sub-agent ([Sub-agents](#sub-agents)). The whole suite, the whole lint, and `flai check` are left to the close-out, which runs `flai verify` ([Verify a story before review](#verify-a-story-before-review)). Sub-agents may run `flai test`: `flai guard` lets them. Over MCP, the tool `test` takes `story` (the tiers run in its worktree; without it, in the main checkout), `paths`, `all`, `suite`, and `max`, and answers what `flai test --json` prints, cut to fit Claude Code's tool-result limit: only the tier that failed lists its `command`, every other tier gives `args`, the number of arguments its command ran with, and the whole answer fits 40,000 bytes of JSON, with `paths`, then the failed command, cut to their first entries and `paths_omitted` and `command_omitted` counting the rest ([ADR-0288](../../design/adrs/0288-the-mcp-tool-test-answers-a-tier-s-command-only-for-the-tier-that-failed-gives.md)). Run `flai test --json` for every command and path whole. A failing tier is an answer, not an error. A dashboard runs it through the host method `test.run` while you have the `checks` host action on ([The checks host action](../operators/index.md#the-checks-host-action-s-0082)).

### Run a project's suites in CI

`flai test --at <point>` runs the suites the workflow file's `verify_at` names for a point: `ci`, `batch`, or `publish` (S-0812, [ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §6). It runs every tier of those suites over all paths, as `--all` does: `all_only` tiers too, but never a `manual` one. A point given `all` runs every tier but the manual ones. A workflow file that gives none of `verify`, `runs`, and `verify_at` reads as the baseline's, which gives `batch` and `ci` `all` and `publish` nothing. So in a project that never changed its file, `flai test --at ci` runs what `flai test --all` runs.

```bash
flai test --at ci                  # the suites verify_at names for ci
flai test --at ci --suite static   # only the static suite of them
flai test --at batch --json        # the batch's suites, as JSON
```

The template's CI workflow, `.github/workflows/system-flow-check.yml`, installs flai and runs `flai test --at ci`. A project made from the template runs its suites in CI with no command of its own. To change what CI runs, change `ci` in `verify_at` in `design/workflows/board.md`, in a story ([change the board](../operators/runbooks/change-the-board.md#name-the-suites-a-step-runs)). For example, `verify_at: {batch: all, ci: [static, behavior]}` keeps CI to the fast suites.

`--suite` splits a point across jobs. `flai test --at ci --suite static` runs only the `static` tiers, and only when `ci` names `static` or `all`. Give each CI job one suite of the point to run the suites side by side.

The answer is `flai test`'s, after a first line that names the point and the suites that ran: `at ci: suites static, behavior`, or `at ci: suites all`. With `--json` it adds `at`, the point, and `suites`, the suites that ran, or `["all"]`. The exit status is 0 on pass and 1 when a tier failed. It is 2, and no tier runs, for each of these:

- a point that is not `ci`, `batch`, or `publish`;
- a point the workflow gives no suites, such as the baseline's `publish`;
- a suite the point names that no tier is in;
- a `--suite` the point does not name;
- `--at` with paths, with `--all`, or with a tier's name, since it runs over all paths already.

Run `flai test --at batch` and `flai test --at publish` by hand the same way, to run the suites the workflow names for the merge queue's batch or the release's publish.

## Verify a story before review

`flai verify` runs a story's checks in its worktree and answers one result: each step's state and duration, and the findings of the step that failed (S-0270). It is what the close-out runs, and it runs from any checkout of the project.

```bash
flai verify S-0037                   # run every step, cheapest first
flai verify S-0037 --json            # the result as JSON
flai verify S-0037 --last            # the stored result of the last run; runs nothing
flai verify S-0037 --record-issues   # also record the notes outside the story as issues, as the close-out does
flai verify S-0037 --fresh           # run every tier, reusing none from the last run
flai verify S-0037 --all             # run every suite, and leave no tier to the merge queue
flai verify S-0037 --sync-only       # only the rebase and sync steps; stores nothing
flai verify S-0037 --suite behavior --suite smoke   # only those suites' tiers; stores nothing
flai verify S-0037 --job -m "feat: [S-0037] what it did"   # ask flai serve for the close-out job; prints its id
```

The steps run in this order, and the run stops at the first that fails. The steps after it are `not-reached`.

| Step | Passes when |
|------|-------------|
| `rebase` | No rebase is left unfinished in the worktree |
| `sync` | The story's branch contains the main branch, but for commits that change only paths under flai's folders that the branch does not change; otherwise run `flai stream sync`. Then the branch merges cleanly onto main with the main checkout's uncommitted files under `wip/`, `design/`, and the shared paths laid over it, as the next acceptance commits them before it rebases ([ADR-0360](../../design/adrs/0360-a-rebase-settles-a-work-item-file-one-side-changes-only-by-flai-s-move-notes-a.md)). A conflict names the paths: run `flai stream sync` once those files are committed, or move your change off them. With nothing uncommitted there, no trial runs. A git older than 2.38, or a story's container, skips the trial with a note |
| `narrative` | The narrative's `## Current state` and `## Next steps` are written; otherwise write them with `flai stream state` |
| `check` | `flai check --strict`, scoped to the story, finds nothing in it ([Check the repository](#check-the-repository)) |
| `kluster` | Only in a project whose `system-flow.yaml` has a `kluster:` block. It runs nothing, and passes unless the story's namespace's deploy, or its checks run, failed at the story's head ([What flai says of the namespace before review](#what-flai-says-of-the-namespace-before-review)) |
| each tier | A test or lint tier that what the branch changed against the main branch selects passes |

The tiers are those `flai test` would run for the files the branch changed, and each `all_only` tier whose `paths` select one of those files, or that has no `paths` ([Run the tests for what changed](#run-the-tests-for-what-changed)). An `all_only` tier runs whole there, unless it gives `paths` and its command holds a placeholder: then it runs for the changed files that select it, and not at all when they give the placeholder nothing. A `manual` tier never runs here, nor in the merge queue's batch: run it with `flai test <tier>` (S-0548). In this repository a change under `flai/` runs the Go tests of the changed packages alone, with `-short` (`go-test`), a change under `template/` the template's render and check, and a change under `flaiover/` its lint, type check, and unit tests. A story that changes only documents runs the markdown lint. A tier that another selected tier covers is not run, as in `flai test`: a change to flaiover's code selects `vitest` and `flaiover`, which runs the whole vitest suite, so the step reads `skipped tier vitest: covered by flaiover`. No close-out runs an integration tier ([ADR-0411](../../design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md)). The whole `integration` and `smoke` suites run once the story enters the validating lane, so a test the story broke that needs real git, or that is in a package importing a changed one, fails there and sends the story back. A skipped tier never fails the run, and it stays `skipped` after a step before it failed. The tiers run with `CLOSE_OUT_STORY` set to the story, so the checks inside them count only what is the story's. They run with `FLAI_ROLE=verify` too, whatever role ran `flai verify`, so the orchestrator verifying a story in review does not have the story's tests refused as the orchestrator (S-0311).

Only the tiers of the suites the story's next moves need run (S-0807, [ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md)). Those are the suites listed by the `verify` of each move the workflow file, `design/workflows/board.md`, lets a story take out of the state it is in. When one of those moves gives `all`, or none gives `verify`, every suite runs. The baseline's move to review gives `all`, so a project that names no suites runs every tier its paths select, as before. `--all` runs every suite. When the suites are not every suite, a line before the outcome names them, and `--json` gives them as `suites`:

```text
suites static, behavior: those the moves out of the story's state need
```

The tiers run one after another unless the manifest marks them `parallel: true` ([ADR-0266](../../design/adrs/0266-a-test-tier-marked-parallel-starts-once-the-unmarked-tiers-before-it-have-ended.md)). A marked tier starts once the unmarked tiers before it have passed, beside the marked ones; an unmarked tier waits for every tier before it. When a tier fails, a running tier after it is stopped, and every tier after it reads `not-reached`, so the result is the one a serial run gives. Each tier runs with `FLAI_VERIFY_PASSED` naming what passed before it that it may rely on: `step:check` for the check step, each reused tier, and each tier it waited for, as `<tier>`, or `<tier>:all` when it ran its whole command. In this repository `smoke` reads it (S-0610). It skips the template's render and check when `template` passed. It skips the repository check when `step:check` passed and the branch changes nothing under `flai/`, since the check step runs the running flai while `smoke` runs the tree's. It skips the markdown lint when `markdown` passed and the branch changes neither the markdownlint configuration nor `scripts/lint-md.sh`. It prints a line for each step it skips. Under `make smoke` and `flai test smoke` the variable is unset, and every step runs.

flai commits to its own folders on the main branch all the time. Those folders are `wip/` and the design folder's `digest/`, `analysis/`, and `issues/`, as your manifest's layout names them. In `wip/` flai commits replans, edits of work items, and the moves of other stories. In the design folder it commits the curator's digest entries, the analyzer's reports, and issues. A story's branch rarely changes those paths, and acceptance merges those commits like any other, so the `sync` step passes over them ([ADR-0135](../../design/adrs/0135-the-sync-step-of-flai-verify-and-the-close-out-s-last-check-pass-over-commits.md), [ADR-0342](../../design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md)). It looks at what the main branch changed since the branch left it. When every path is under flai's folders and the branch changes none of them, the step passes with a note under it that names how many commits it passed over and their short hashes. Any other change fails the step: an acceptance, a release, or a commit under flai's folders to a path the branch changes too, such as its narrative or an issue it records. The note is not a check note, and `--record-issues` records nothing for it.

The answer is a line per step, a passing step's note and the failing step's findings under it, at most `--max` across the run (5 by default), then the check's findings outside the story, which are notes and do not fail it. The last line names the outcome:

```text
passed rebase (8ms)
passed sync (21ms)
    passed over 2 commits of main that change only paths under flai's folders (wip/, design/digest/, design/analysis/, design/issues/) the branch does not change: 305964d, 764e155
passed narrative (2ms)
passed check (1.4s)
passed tier gofmt (190ms)
failed tier go-test (14.8s)
    flai/internal/verify/run_test.go:42 TestRunStopsAtTheFirstFailure: want 1 tier, got 2
not-reached tier markdown
verify: S-0037 stopped at go-test (exit 1)
```

With `--json` the answer is the report: `story`, the `commit` and `base` it verified, the `base_commit` the main branch had, the `merge_base` where the branch left it and the `patch` id of the branch's own change, the `fingerprint` of its tiers, `ran_at`, `duration_ms`, `passed`, `stopped_at`, the `paths` the branch changed, `suites` when not every suite ran, `suite_runs` (what the run recorded of each suite: its tiers and how each ended, whether it passed, and the commit, base, merge base, patch, fingerprint, and hash of the declared tiers it ran at), `steps` (each with `name`, `tier`, `state`, `duration_ms`, `findings`, and `omitted`, a passing step's `note`, a tier's `command` and `exit_code`, a reused tier's `reused_from` and `carried`, and a skipped tier's `covered_by`; a tier left to the merge queue has `state` `queued`, and a `queue` tier that ran has `ran_for`), and `notes`. With `--record-issues` it adds `recorded`: the issues the notes were recorded in, in the story's worktree, as `flai check --record-issues` records them.

Every run stores its report, passed or not, in the project's `.flai-cache/verify/`. `--last` prints the story's stored report and runs nothing; with `--json` it prints `null` when there is none. It reads the report against the head of the story's branch. After the verdict, a line `from before the head moved: this report is at <commit>, the head of story/S-nnnn is <commit>` says the report is not at the head, and a line `close-out running: job <id> at <commit>, at its step <step>, since <time>` names a close-out job running at another commit ([The close-out job](#the-close-out-job)). `--json` carries them as `moved` and `running`. With no report but a job running, it prints `verify: S-nnnn has no stored result yet` and the close-out line, and `--json` gives `story` and `running` alone. In a project with a kluster, `--last` ends with what the `kluster` step read of the story's namespace, and `--json` carries it as `kluster`. The story's review page on the dashboard shows the same report ([Reviewing a story](flaiover.md#reviewing-a-story)).

`--sync-only` runs the `rebase` and `sync` steps and nothing else. It prints them and exits as a full run does, and it stores no report, so the stored one stays the last full run's. The close-out's last check, after its commit, is `flai verify S-0037 --sync-only`, so the close-out and `flai verify` agree on whether the branch contains the main branch. `--sync-only` is refused with `--last`, which runs nothing, and with `--record-issues`, since it runs no check.

`--suite <suite>` runs only the tiers of that suite that the branch's changes select, after the same steps before the tiers (S-0810). Give it more than once for more suites. A tier's suite is its `suite`, or its name when it gives none ([Run the tests for what changed](#run-the-tests-for-what-changed)). A tier of a named suite that only a tier of another suite covers runs itself, and no tier is left to the merge queue. `--suite all` runs every suite, as no `--suite` does. A suite no tier is in is refused, naming the suites there are. A run of some suites stores no report and no record, so it never stands for a whole close-out, and `--last` still prints the last run of every suite. `--suite` is refused with `--job`, `--last`, and `--sync-only`. flai serve's job for a state whose `runs:` names suites runs `flai verify S-nnnn --all --suite <suite>` once per suite ([What a state's runs starts](../../design/system/workflow.md#what-a-states-runs-starts-s-0810)).

`--over <commit>` judges the story's branch over that commit of the main branch, in place of the main branch's head (S-1104). The branch must contain the commit. A note under the `sync` step says how many commits the main branch has after it, and leaves them to you to judge. While there are any, the result is not stored, so it never stands for a close-out. You rarely need it: flai serve's job in the validating lane passes the commit it rebased the story over, and restarts the story itself when a later commit of the main branch overlaps it ([Which moves of main restart the job](../../design/system/workflow.md#how-flai-serve-runs-the-lane)). Your story still has to contain the main branch before it goes to review. The commit must be one the main branch contains. `--over` is refused with `--job`, `--last`, `--sync-only`, and `--as-acceptance`.

A run resumes from the stored report when nothing that decides the tiers has changed since (S-0341). A plain resume needs all three of these to match the run before. When one differs, a run may still reuse tiers [after a new commit](#resuming-after-a-new-commit) or [across a clean rebase](#resuming-across-a-clean-rebase):

| The report's | Is | Differs after |
|--------------|----|---------------|
| `commit` | The branch's head | A commit on the branch, or a rebase |
| `base_commit` | The main branch's commit | A commit on main, or a `flai stream sync` that takes one |
| `fingerprint` | A hash of the manifest's `tests` and of the selected tiers' names, directories, and commands, those left to the merge queue included | An edit to `tests`, which makes the run full, or a change that selects other tiers or files |

The four steps before the tiers always run. Each tier the last run showed `passed` or `reused` does not: it is `reused`, with the command, exit code, and duration of the run that ran it, wherever it stands in the order. The run runs the tiers the last run showed `failed`, `not-reached`, or `queued`, in the order `tests` lists them. The answer lists every tier in that order, reused or run. A tier reused after one that fails stays `reused`, since its pass at the same patch stands ([ADR-0342](../../design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md)). A last run that stopped before the tiers leaves what the run before it recorded, and the next run is judged by that; one that passed every tier reuses them all. A report from an older flai, with no `fingerprint` or `base_commit`, gives a full run. `--fresh` forces a full run. `flai test` never resumes.

A reused tier's line gives, in place of its duration, when the run that ran it began. The last line counts the reused tiers and gives the earliest such time:

```text
passed rebase (7ms)
passed sync (19ms)
passed narrative (2ms)
passed check (1.3s)
reused tier gofmt (from 2026-10-08T09:12:40Z)
passed tier go-test (15.1s)
passed tier markdown (2.2s)
verify: S-0037 passed every step (reused 1 tier from 2026-10-08T09:12:40Z)
```

In `--json` a reused tier has `state` `reused` and `reused_from`, that time in UTC. A tier reused a second time keeps the time of the run that ran it. The report a resumed run stores holds every step, the reused ones too.

### The move needs the suites passed at the head

A move by a transition with `verify` runs the rule `verified` ([Workflow and board policies](../../design/system/workflow.md#what-the-move-and-the-close-out-read-s-0807)). It reads the verify record at the head of the story's branch, and needs each suite `verify` lists to have passed there in a clean run: each tier passed, was reused, was skipped for a tier that did, or was left to the merge queue. `all` is every suite the record holds there. No worktree, or no run recorded at the head, fails the rule. Its severity is `verify`'s: `refuse` unless the file says `warn`. The baseline's move to review gives `{suites: all, severity: warn}`, so the move warns, and goes through, until every suite passed at the head:

```text
moving S-0037 to review needs its last flai verify to have passed every suite at its branch's head, but flai verify recorded no run of it at its head 9f8e7d6; run flai verify S-0037, then move it again
```

A project names the suites a move needs on the transition: `verify: [static, behavior]`, `verify: all`, or `verify: {suites: [static, behavior], severity: warn}` ([Name the suites a step runs](../operators/runbooks/change-the-board.md#name-the-suites-a-step-runs)). The mapping form may give `when`, path patterns per suite: `verify: {suites: all, severity: warn, when: {e2e: ["src/**"]}}`. While the merge queue can batch, that move needs `e2e` only for a story whose claim or changed paths match `src/**`, and for the rest counts the suite's tiers left to the batch as passed ([Tiers left to the merge queue](#tiers-left-to-the-merge-queue)). The acceptance runs no `verified`: its own gates judge it.

### Tiers left to the merge queue

A tier's `queue` and `when` are retired ([ADR-0323](../../design/adrs/0323-a-tier-s-queue-and-when-are-read-as-the-workflow-file-s-suites-a-suite-all-of.md), [ADR-0359](../../design/adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md), [What stands in place of queue and when](../../design/system/workflow.md#what-stands-in-place-of-queue-and-when-s-0813)). To leave a suite to the merge queue's batch, leave it out of the `verify` on the move to review in `design/workflows/board.md`, and keep it in `verify_at.batch`. Here the close-out runs `static` and `behavior` and leaves `e2e` to the batch, which runs every suite:

```yaml
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, rebased, criteria-ticked, kluster-verified]
    verify: {suites: [static, behavior], severity: warn}
verify_at: {batch: all, ci: all}
```

A suite is the unit: to leave one tier to the batch, give it a suite of its own.

To have the close-out run a suite for a story that touches some paths, and leave it to the batch for the rest, give the suite those paths in the `when` of that `verify`, and in the acceptance's, so that a hand acceptance waits for it as below:

```yaml
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, rebased, criteria-ticked, kluster-verified]
    verify: {suites: all, severity: warn, when: {e2e: ["src/**"]}}
  - {from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: {suites: all, when: {e2e: ["src/**"]}}}
```

`flai check` advises each tier that sets `queue`, with or without `when`, with `manifest.tests-retired`, which `--strict` passes over. While flai honours the tier's keys, it gives the lines to write, `when` included. When the tiers of one suite give different `when` lists, it gives their union and says so. A suite that mixes a `queue` tier with `when` and a tier without `queue` gets no lines: the check advises giving the `queue` tier a suite of its own. `flai upgrade`, when it adds the template's workflow file to a project that has none, writes the lines for you and says so in its plan. Then remove `queue` and `when` from the tests in `system-flow.yaml`.

flai reads the keys in three steps:

- While there is no workflow file, or it gives none of `verify`, `runs`, and `verify_at`, flai honours every tier's `queue` and `when`.
- Once the file gives any of them, and no transition's `verify` gives `when`, flai ignores `queue` on a tier without `when` and honours a `queue` tier that gives `when`. The acceptance's `queue_tiers` judges only the tiers that give `when`.
- Once any transition's `verify` gives `when`, flai ignores `queue` and `when` on every tier. It reads each tier but a `manual` one of a suite in that `when` as a `queue` tier with the suite's patterns as its `when`. The acceptance's `queue_tiers` judges the tiers of the suites the acceptance's `when` names, and nothing when it names none.

The `queue` tiers, those flai honours and those a `verify`'s `when` makes, work as the rest of this section says.

While the merge queue can batch for the project, `flai verify` leaves each selected `queue` tier to the queue's batch, which runs it ([ADR-0174](../../design/adrs/0174-while-the-merge-queue-can-batch-flai-verify-and-the-close-out-leave-the-test.md), [settings](../operators/settings.md#project-manifest)). The queue can batch when all of these hold:

- the `merge-queue` host action is on for the project, in the configuration the running flai reads;
- `orchestration.permissions.accept_reviews` is on;
- acceptance is local.

The batch runs such a tier only when its suite is one the workflow file's `verify_at.batch` names, as every suite is with `all` and with no file ([The batch](#the-batch)). A held queue still counts. Each tier left out is a step of its own, in the state `queued`, listed after the rest, and the run passes without it. A tier that only a `queue` tier covers runs, since the covering tier does not.

A `queue` tier may carry `when`, path patterns like its `paths`: its suite's in a `verify`'s `when`, or, while flai honours the keys, its own ([Project manifest](../../design/system/project-manifest.md)). `flai verify` runs such a tier all the same when one of its patterns matches one of the story's touches, or its open tasks' touches, or a path the branch changed ([ADR-0233](../../design/adrs/0233-while-the-merge-queue-can-batch-the-close-out-runs-a-queue-tier-whose-when.md)). Its line says why, `ran here, its when <pattern> matches <touch or path>`, and `--json` gives that as the step's `ran_for`. The batch runs the tier again, on the merge of the batch. A tier with no `when` is left to the batch.

Say a project gives `integration` and `smoke` both `["flai/**", "template/**"]` in the move to review's `when`, or, while flai honours the keys, marks both tiers `queue` with that `when`. A story that touches or changes `flai/` or `template/` runs both in its close-out, and `integration` covers `go-test`:

```text
skipped tier go-test: covered by integration
passed tier markdown (2.2s)
passed tier integration (9m12s): ran here, its when flai/** matches flai/internal/verify
passed tier smoke (2m41s): ran here, its when flai/** matches flai/internal/verify
verify: S-0037 passed every step
```

A story that touches and changes only `scripts/close-out.sh` selects `smoke`, which its `when` does not match, so it leaves it:

```text
passed tier shellcheck (1.1s)
queued tier smoke: left to the merge queue
verify: S-0037 passed every step, smoke left to the merge queue
```

`--all` leaves no tier to the queue: every tier the branch selects runs. Whether a run leaves tiers to the queue does not change its fingerprint, so `--all` after a close-out at the same patch reuses each tier the close-out passed, a `queue` tier its `when` ran included, and runs only those it left `queued`, here `smoke` ([ADR-0221](../../design/adrs/0221-while-the-merge-queue-can-batch-a-hand-acceptance-is-refused-until-the-queue.md)). A `queue` tier listed before others does not make those run again. While the queue batches and is not held, your acceptance enqueues the story, and its batch runs them; an acceptance that lands the story by hand waits for such a run ([Accepting by hand while the queue batches](#accepting-by-hand-while-the-queue-batches)). The close-out runs `flai verify` without `--all`, so it leaves the same tiers. `flai test --all` ignores the key and runs every tier.

### Resuming across a clean rebase

After `flai stream sync` rebases the branch onto a newer main branch, its `commit` and `base_commit` differ from the stored report's, but the run can still reuse that report's tiers ([ADR-0156](../../design/adrs/0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md)). It does so when all of these hold:

- The branch's own change is the same: its `patch`, the `git patch-id --stable` of its diff from the merge base with the main branch, matches the report's. The diff leaves out `design/issues/summary.md`, which a sync writes again from the issue files, so a rebase that rewrote it does not change the `patch` ([ADR-0192](../../design/adrs/0192-flai-verify-s-patch-id-leaves-out-the-files-a-sync-s-rebase-writes-again-so-a.md)). A run records its `patch` only when the worktree has nothing uncommitted.
- The `fingerprint` and the list of tiers match, as for a resume.
- `--fresh` is not given.

The paths the main branch brought in between the report's `merge_base` and this run's select tiers as the branch's own paths do, `{importers}` included. Paths under flai's folders that the branch does not change are left out, since no tier's result reads them ([ADR-0342](../../design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md)). The run runs again each tier those paths select, and each tier that covers one they select. It reuses every other tier the report passed or reused, wherever it stands in the order: a tier after one they send back is reused when they do not select it. A note under the first reused tier says the tiers were reused across the rebase and why, and a note under the first tier run again names the tiers main's paths select and the first of those paths:

```text
reused tier go-test (from 2026-10-14T21:50:02Z)
    reused across the rebase onto main: the branch's own change is the same as at 4997ac6, and the 1 path main brought in selects none of the tiers reused
passed tier integration (4m51s)
    run again: the 1 path main brought in since the last run selects integration, smoke: flai/go.sum
```

A tier run again can stand between reused ones. Here main brought in two documents, which select the `markdown` tier alone, so the slower tiers after it are reused:

```text
passed tier markdown (2.4s)
    run again: the 2 paths main brought in since the last run select markdown: README.md, docs/users/flai.md
reused tier integration (from 2026-12-05T10:12:40Z)
    reused across the rebase onto main: the branch's own change is the same as at 4997ac6, and the 2 paths main brought in select none of the tiers reused
reused tier smoke (from 2026-12-05T10:12:40Z)
```

When main brought in only paths under flai's folders, every tier the report passed is reused, and the note under the first says `main brought in only paths under flai's folders (wip/, design/digest/, design/analysis/, design/issues/) the branch does not change`.

A branch whose own change differs after the rebase, such as one with a commit added too, reuses nothing.

### Resuming after a new commit

When you commit a fix and close the story out again, only the tiers the fix can reach run ([ADR-0415](../../design/adrs/0415-at-a-head-that-descends-from-the-reported-commit-on-the-same-base-commit-flai.md)). flai lists the paths changed between the last run's commit and the branch's head, a deleted file and both names of a renamed one among them. Each tier whose `paths` match one of them runs again, with the command it has in a full run, and so does a tier that gives no `paths`. Every other tier the report passed or reused is reused, with the time of the run that ran it, however many commits ago that was. The steps before the tiers run every time.

Here a commit after a review changed one guide on a branch that also changes `flai/`:

```text
passed check (1.4s)
reused tier gofmt (from 2026-12-30T09:12:40Z)
    reused from 4997ac6: the 1 path the branch's new commits since changed selects none of the tiers reused
passed tier markdown (2.4s)
    run again: 1 path the branch's new commits since 4997ac6 changed selects it: docs/users/flai.md
reused tier go-test (from 2026-12-30T09:12:40Z)
verify: S-0037 passed every step (reused 2 tiers from 2026-12-30T09:12:40Z)
```

When the commit selects a tier that another covers, and not the one that covers it, the covered tier runs by itself and the covering one is reused. In this repository a change to `design/system/flaiover-dashboard.md` runs `design-routes`, one test file, and not the whole `flaiover` tier.

Every tier still runs, or the rules of a rebase above decide, when one of these holds:

- The branch was rebased or amended, so its head does not descend from the last run's commit, or the main branch's commit differs.
- Something was uncommitted in the last run, or is now. Commit first, then close out.
- The manifest's `tests` changed.
- The last report is from a flai before this rule.
- `--fresh` is given.

A tier that failed, was not reached, or was left to the merge queue runs whatever the commit changed. In a state whose entry runs something, such as a validating lane, flai takes no tier reused this way: a run there that selects one runs it. A tier that passed on the same change before a clean rebase is still reused. With `--json` a tier reused this way has `carried` `true`.

A tier's `paths` are what flai goes by. If one of your tests reads a file its tier's `paths` do not name, add the file to them, or a commit that changes only that file reuses the tier.

### What the close-out reuses

The close-out runs `flai verify --record-issues` without `--fresh` unless asked. So a second close-out at the same head resumes, a round after a clean sync reuses what the main branch's new paths do not reach, and the last line ends with the same `(reused N tiers from <time>)`. A close-out that ran tiers with something uncommitted verified more than the commit its report names, so once you commit, the next one reuses none of them: commit before you ask for the close-out, and the next one runs only what your next commit reaches. To check a commit the record already passed, such as a second close-out inside the agent's container, run `scripts/close-out.sh --fresh S-0037 -m "<message>"`, or set `CLOSE_OUT_FRESH=1`: the first round's `flai verify` runs every step, and a later round reuses what that round passed. `--all`, or `CLOSE_OUT_ALL=1`, has every round run every suite and the tiers left to the merge queue. Both go before the story, since what follows it is `git commit`'s (S-0671, I-0280).

A rebase and resolve job runs no round for main's new paths that send back no tier the acceptance needs: its last check passes over them, and the acceptance judges them ([The close-out job](#the-close-out-job), [ADR-0330](../../design/adrs/0330-a-rebase-and-resolve-job-s-close-out-passes-its-last-check-over-a-main-that.md)). Every other close-out's round reuses tiers as above.

flai verify commits nothing. The exit status is 0 when every step passed and 1 when a step failed. It is 2 when flai verify could not answer: the story has no worktree, the manifest's `tests` are not valid, the notes could not be recorded, or the run was stopped before it finished.

Since S-0546 the MCP tool `verify` asks flai serve for the close-out job, as `--job` does ([The close-out job](#the-close-out-job)); it no longer runs `flai verify` in the server. A dashboard runs `flai verify` through the host method `verify.run` while you have the `checks` host action on, and reads the stored report with `verify.status`, which needs no host action. `verify.run` resumes as `flai verify` does and cannot force a full run. Sub-agents and the orchestrator may run `flai verify`: `flai guard` lets them, but not with `--record-issues`, which writes issues. It refuses a sub-agent, and every strategic agent but the orchestrator, the close-out job, with the MCP tool `verify` or `--job`, since the job commits in the story's worktree: the story's agent asks for it, and the orchestrator holds the tool (S-0556).

### Answered from the record

Each run on a worktree with nothing uncommitted is kept under its commit as well as newest, in `.flai-cache/verify/S-nnnn/<commit>.json`. Unless `--fresh`, a run at a commit the record holds a passing verdict for, with the worktree clean and the main branch at the record's `base_commit` or ahead of it only by commits the `sync` step passes over, answers that verdict and runs nothing, when it holds a passing entry at that commit for every suite whose tiers the run selects. A run of fewer suites at a commit adds to the verdict kept there: each suite another run recorded there, and this one did not run, stays. Its last line ends `(answered from the record of <time> at <commit>; ran nothing)`, and `--record-issues` records nothing for it. A verdict that did not pass is never answered from the record: run it again. A close-out whose script committed after a passing run keeps that verdict under the commit it made, so the close-out asked again there answers at once ([ADR-0229](../../design/adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md) §5).

### The close-out job

While flai serve runs, a story's agent asks it for the close-out instead of running the close-out in a tool call, which the harness ends after ten minutes ([ADR-0229](../../design/adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)):

```bash
flai verify S-0037 --job -m "feat: [S-0037] what it did"   # prints the job's id at once
flai verify S-0037 --last                                    # the result, once the job ended
```

The MCP tool `verify`, with `story` and `message`, asks the same way. `-m`/`--message` is the commit message the close-out commits with; `--all` and `--fresh` go to the job. flai serve runs `scripts/close-out.sh S-0037 -m "<message>"` in the story's worktree, with `CLOSE_OUT_FRESH=1` and `CLOSE_OUT_ALL=1` in its environment when the request asks for `fresh` and `all`, or `flai verify S-0037 --record-issues`, with `--all` and `--fresh` as asked, where the worktree has no close-out script, with no model, for at most two hours. For a story whose agent runs on `container`, it runs the verify in a container from the story's image and the commit and the sync on the host, and runs nothing from the worktree there ([A container story's close-out and checks](#a-container-storys-close-out-and-checks), ADR-0274). The request answers the job's id as soon as flai serve takes it. A job already running for the story is answered with its id, and a commit the record holds a passing verdict for, for every suite the job would run, is answered from the record at once, starting no job.

When the job ends, flai serve adds a `verified` event for the story, with the job, the commit, the verdict (`passed`, `stopped` with `stopped_at`, `failed`, or `interrupted` when flai serve stopped while it ran), the duration, and `recorded` when it came from the record. The story's agent holds `wait_for_events` until it comes, then reads the result with `flai verify S-0037 --last`. `flai serve journal` shows each job's start and end, with the end's verdict and duration ([Close-out jobs](../operators/index.md#close-out-jobs-s-0546)).

The job's file, `.flai-cache/verify/jobs/S-nnnn.job.json`, records `head`, the story's head when the job's run began, before the close-out starts, and `commit`, its head at the end. So while a job runs after a sync moved the head, `flai verify S-0037 --last` tells the old report from the run under way:

```text
from before the head moved: this report is at 1a2b3c4, the head of story/S-0037 is 9f8e7d6
close-out running: job S-0037-20261116T020000Z at 9f8e7d6, at its step flai verify, since 2026-11-16T02:00:00Z
```

The step is the close-out script's, as its log shows it: `flai verify`, `commit`, `the sync check`, or `flai stream sync`. `flai verify` prints its own steps only once it ends, so the step stays `flai verify` until then. `flai queue`, the acceptance preview, and the story's review page name the job the same way ([The merge queue](#the-merge-queue), [Reviewing a story](flaiover.md#reviewing-a-story)).

**A rebase and resolve job's last check.** A rebase and resolve job, which `flai accept S-0037 --resolve` asks for, does not run another round just because main moved while its tiers ran ([ADR-0330](../../design/adrs/0330-a-rebase-and-resolve-job-s-close-out-passes-its-last-check-over-a-main-that.md)). flai serve sets `CLOSE_OUT_RESOLVE=1` for that job alone. The close-out then runs each round's last check as `flai verify S-0037 --sync-only --as-acceptance`. That check judges main's new paths as the acceptance's `verify_behind_main` does, against the story's last passing report at the head:

- **No tier sent back.** The sync step passes with a note such as `main moved by 36 paths since 1a2b3c4, none of which sends back a tier its last flai verify ran (ADR-0330)`. The job ends passing in the round it verified, and the story stays in review. Your acceptance judges what main brings in after.
- **Tiers sent back.** The check stops with a last line such as `verify: S-0037 stopped at sync (sends back integration for flai/internal/verify/story.go)`. The close-out syncs and runs another round.
- **A report or main it cannot read.** The check stops and names why.

The close-out you ask for before review keeps its rounds as before: it syncs and verifies again whenever main moved ([Story branches](#story-branches)).

**A rebase and resolve job's reuse.** A rebase and resolve job runs no tier again when the rebase changed none of the story's code, unless main's new paths that overlap the story's change set select it ([ADR-0338](../../design/adrs/0338-flai-serve-asks-for-rebase-and-resolve-on-its-own-for-each-story-in-review.md)). flai serve sets `CLOSE_OUT_RESOLVE_REUSE=1` beside `CLOSE_OUT_RESOLVE=1` for that job alone, and the close-out then runs its record run as `flai verify S-0037 --record-issues --as-acceptance`. The sync, check, and narrative steps still run, and the record holds a passing verdict at the rebased head. Every other close-out runs again every tier main's new paths select.

**Rounds.** Each round after the first starts with a line naming why, `close-out: <why>; flai stream sync S-0037 (round 2 of 3)`. The why is `the branch is behind main`, `main moved during the run`, or `main moved during the run and sends back <tiers> for <paths>`. The host method `resolve.status` answers the rounds in its `job`: `round`, the round the job is on or ended on; `rounds`, the most it may run; and `round_reasons`, each later round's `round` and `why`. A job of one round has none of them. The step reads `flai stream sync` while a round's sync runs, whatever its why.

**Across an upgrade (S-0846).** While an auto-upgrade waits for the jobs and the assistant's turns flai serve runs to end, at most 45 minutes, a request that would start a job is held: it answers at once with `held: true` and a reason naming the release, `flai verify --job` and `flai accept --resolve` print that reason and exit 0, and the MCP tool `verify` answers it as an answer, not an error. The job starts once flai serve has restarted, and ends with a `verified` event as any job does: hold `wait_for_events` as usual. A close-out or a rebase and resolve that a restart still interrupted is asked again, once, when flai serve starts, so a `verified` event with the verdict `interrupted` is followed by the new job's own; there is no need to ask again yourself, and a request made meanwhile is answered with that job's id ([ADR-0320](../../design/adrs/0320-the-auto-upgrade-drains-the-verify-pass-s-jobs-before-it-restarts-holds-new.md)).

**A state job that waits on its deploy (S-0923).** The job flai serve runs on entering a state, such as review, waits for the kluster pass to record the story's deploy and checks at the head it rebased to ([When a story's deploy or its checks fail](#when-a-storys-deploy-or-its-checks-fail)). Its record names what it waits on as `waits_on`. An upgrade's drain still starts that deploy or checks run, so the upgrade waits for it rather than holding it. When the story's branch moves meanwhile, a fast-forward included, the job ends `stopped` with the outcome `head moved`. It sends nothing back and opens no thread, and flai serve starts a new state job at the new head, which deploys and checks that head. A state or close-out job that still waits on another job after 15 minutes gets a thread on its story by `flai serve`, for you alone, titled `S-nnnn's state job <id> waits on another job`. It says what the job waits on, why, and what you can do; no agent is started on it, and flai serve resolves it once the wait ends ([ADR-0358](../../design/adrs/0358-the-upgrade-s-drain-starts-a-kluster-job-a-running-state-job-waits-on-a-state.md), [Close-out jobs](../operators/index.md#close-out-jobs-s-0546)).

**Syncing while the job runs.** While the job runs, `flai stream sync` and `flai task done` refuse for the story, naming the job and its log ([Story branches](#story-branches)). An `overlapped` change that comes meanwhile waits for the job's end: the close-out syncs and verifies again on its own when main moved.

**When flai serve does not take the request.** A request flai serve does not take within ten seconds is withdrawn, and nothing runs for it. The command or the tool says which of two cases it is ([ADR-0430](../../design/adrs/0430-the-asker-of-a-close-out-is-told-flai-serve-is-not-running-only-when-it-is-not.md)):

- **flai serve is not running**, or does not serve the project. The agent runs `scripts/close-out.sh S-0037 -m "<message>"`, or `flai verify S-0037` where the project has no close-out script, itself.
- **flai serve runs but did not take it.** The message names its process, as in `flai serve (pid 4242) runs for this project but did not take the request for S-0037's close-out within 10s`. The agent asks again, and does not run the close-out itself. If that keeps happening, look at flai serve's log.

`flai accept --resolve` tells the two apart in the same way: it says to start flai serve in the first case, and to ask again in the second.

flai finds flai serve by the state beside its own configuration. A command run with another configuration than flai serve's says that flai serve is not running in both cases.

`flai stats` counts the close-out jobs per week from the serve journal ([Flow metrics](#flow-metrics)).

#### A stopped rebase and the close-out

A story in review can have a rebase waiting in its worktree for its agent, with the thread `Rebase stopped: S-0037` open. A close-out asked for then, with the MCP tool `verify` or `flai verify S-0037 --job`, is taken as a rebase and resolve ([ADR-0428](../../design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md) §4). The request says that the agent settled the conflicts, whoever makes it, so ask only once they are settled. It works for an agent on the host and for one in a container, which can run neither `git add` nor `flai stream sync`.

1. Resolve each path the thread names in the worktree, delete a file the resolution drops, and leave no conflict marker.
2. Ask for the close-out. The job stages the paths, and every other tracked file changed since the stop, on the host. It continues the rebase and closes the story out.
3. Wait for the `verified` event.

How it ends:

- **`passed`.** The story stays in review, and `flai serve` resolves the thread.
- **`stopped` at `rebase`, with a new entry on the thread.** A path still has a conflict marker, or flai could not read or stage it, and nothing was staged; or git still reads a staged path as unresolved; or the rebase stopped on a later commit. The story stays in review. Settle what the entry names and ask again.
- **`stopped` at `rebase`, with no new entry.** The rebase stopped on a later commit, and the merger has the conflicts.
- **Stopped or failed at a later step.** The story goes back to in-progress, with an `Acceptance sent back: ...` thread.

## Flow metrics

```bash
flai stats                          # stories completed in the last 30 days
flai stats --since 90d --by nature  # grouped
flai stats --type task
flai stats --json                   # per-item values, weekly throughput, burn-up and cumulative flow series, aging, usage, forecasts, cost of delay, waiting, claims, turns, coordination, workflow timers
flai stats --since 7d --bucket hour --json   # spend over time by the hour (day by default, or week)
```

The table shows completed and cancelled counts, throughput per week, current WIP, the cycle time, lead time, and ready wait distributions (p50, p85, max, mean), the share of the window with each number of items in progress at once, flow efficiency, time-in-state share, aging work against the cycle time p85, and throughput for each week of the window, weeks with nothing done included. When items done in the window carry `usage` ([Tokens and cost](#tokens-and-cost)), a `usage` line adds what agents spent on them: tokens, cost, and agent time; then what that comes to per item, with the agent time an item took, per minute of agent work, and per dollar; then per model its tokens, cost, tokens per minute of agent work, and how many items it worked on. `--json` has every item of the type under `items`, done in the window or not, and burn-up and cumulative flow for each day of the window, from the day that holds its start, or the first item's creation if later (S-0166). It has each item's usage under `items[].usage`, and under `usage` the totals, the models, and the items done in order with what had been done and spent by then (`done`, and per model `by_model`). Since S-0163 `usage.spend` lays out what was spent on epics, on stories, and on tasks over time, whatever `--type` is: one point per `--bucket` (`hour`, `day`, or `week`; a day unless you say, and an hour only over a window of 31 days or less), from the first bucket in which an item with usage was done to now, each with the items done in it, their tokens, cost, and agent seconds, the tokens, cost, and agent minutes per item (`minutes_per_item`, since S-0169), the tokens per agent minute and per dollar, the running means per bucket, and the same per model. An item counts in the bucket in which it entered done. Rates are per minute of agent work (`tokens_per_minute`); `tokens_per_hour` is still there for scripts written before. Definitions are in [design/system/metrics.md](../../design/system/metrics.md); the dashboard uses the same numbers.

Since S-0551 the queue time line is called `ready wait`: how long an item waited in ready before it started ([Queue time](../../design/system/metrics.md#per-item-durations)). Under it, `in progress` gives the share of the window in which exactly n items of the report's type were in progress at once, as whole percents, from 0 through the larger of the board's in-progress limit and the most seen at once, then the mean while any was ([Concurrency and the ready wait](../../design/system/metrics.md#concurrency-and-the-ready-wait-s-0551), [ADR-0231](../../design/adrs/0231-flai-stats-reports-the-share-of-the-window-with-n-stories-in-progress-at-once.md)). The shares are exact to the second, archived and cancelled items included, and a story in review is not in progress. The mean is left out when nothing was in progress in the window. The two lines show whether stories run side by side within the limit, or wait in ready while lanes stand idle:

```text
  ready wait   p50 2h · p85 4h · max 4h · mean 3h (n=2)
  in progress  0 42% · 1 29% · 2 26% · 3 2% · 4 0% · 5 0% · mean 1.6 while busy
```

`--json` has them at the top level: `concurrency`, with `window_seconds`, `limit`, `seconds[]` and `share[]` indexed by n, and `mean_busy`; and `ready_wait`, with `count`, `p50_seconds`, and `p85_seconds`, the same figures as `summary.queue_time`'s p50 and p85. The `--by` groups print the ready wait without the `in progress` line.

Since S-0752 `flai stats` also reports the timers your workflow defines beyond the baseline's lead, cycle, queue, and review time ([Workflow timers](../../design/system/metrics.md#workflow-timers-s-0752), [ADR-0317](../../design/adrs/0317-flai-stats-reports-a-workflow-s-own-timers-under-timers-each-item-s-seconds-in.md)). Add one to the `timers` list in `design/workflows/board.md`, in a story ([Add a timer](../operators/runbooks/change-the-board.md#add-a-timer)):

```yaml
timers:
  # ... the baseline's four
  - {name: acceptance-wait, title: Acceptance wait, from: {first: review}, to: completed}
```

No change to flai is needed. A timer reads the moves every item already records, so it has values for past items too, archived ones included. The table prints each such timer's distribution under its title, after cycle time, lead time, and ready wait, in each summary and `--by` group. `--json` has the definitions under `timers`, each item's seconds under `items[].timers`, and each distribution under `summary.timers` and `groups[].timers`. On the baseline workflow these are absent and the output is as before.

Since S-0205 `flai stats` also reports what the planner's figures, cost of delay, waiting, and claims come to ([Planning, waiting, and claims](../../design/system/metrics.md#planning-waiting-and-claims-s-0205)). The table adds, each only when there is something to show: the absolute error of forecasts, delivery dates, and estimates (p50 and p85); the cost of delay outstanding in each column now and incurred over the window; the time the agents of the items done in the window waited on threads and in review, in all and per item, and their empty wakes; the time those stories were held in ready, the items in progress now against the board's limit, and how far the stories' touches were from the files their commits changed; and what the planner, the orchestrator, and the analyzer spent over the window beside the items done. `--json` has them under `forecasts`, `cost_of_delay`, `waiting`, `claims`, and `strategic_days`, with each item's values under `items`. An empty wake is a `wait_for_events` call of a story's agent that timed out with nothing to report: a model turn spent on nothing. `flai serve` counts them from its agents' logs when it measures the story's usage, so a story worked by hand has none. The waiting section ends with a line such as `empty wakes  total 4 · mean 4.0 per item with usage`, and `--json` has them under `items[].usage.empty_wakes`, `waiting.empty_wakes` (`count` and `mean`), and `waiting.weeks[].empty_wakes` ([ADR-0105](../../design/adrs/0105-a-story-s-empty-wakes-the-wait-for-events-calls-of-its-agents-that-timed-out.md)). Since S-0396, when the project accepts stories through pull requests, the waiting section also says how much of review went on the required checks and on the reviewers, read from the forge state flai serve keeps ([Waiting](../../design/system/metrics.md#waiting), [ADR-0168](../../design/adrs/0168-under-pull-request-acceptance-flai-stats-reports-a-checks-wait-and-a-reviewers.md)). They are parts of `in review`, not added to it. In `local` mode the two lines do not print. `--json` has them under `items[].wait_checks_seconds` and `items[].wait_reviewers_seconds`, `waiting.weeks[].checks` and `.reviewers`, and the `waiting.longest[]` kinds `checks` and `reviewers`.

```text
waiting, over 2 completed:
  on threads   total 30m · mean 15m
  in review    total 6h · mean 3h
  on checks    total 1h · mean 30m
  on reviewers total 4h · mean 2h
  empty wakes  total 4 · mean 2.0 per item with usage
```

The touches drift reads git: a story's commits are those on the main branch and the `story/` branches whose subject names it in brackets. `flai serve` keeps the stories' commits between requests and reads `git log` again only when a branch's tip moves. It also keeps them in `.flai-cache/stories-commits.json`, so a fresh `flai stats` reads no `git log` while no local branch has moved. The file is a cache: removing it is safe, and the next call reads the log again. Where git cannot be read, `claims.drift` is left out and `flai stats` logs a warning saying so; the rest is reported as usual. Since S-0214 the claims section also prints the time every story was held in ready over the window's weeks by the reason it was held under, and, where git can be read, how many of the stories with commits completed in the window had exact touches, none outside them and none unchanged: `held by reason  overlap 3h · after 0m · no-touches 30m, every story over the window's weeks` and `exact touches  2 of 3 completed with commits (67%)`. `--json` has the stories held at the end of each day under `claims.days[].held`, and by the ISO week, under `claims.weeks[]`, the time held per reason in `held_seconds` (`overlap`, `after`, `no-touches`) and `stories`, `exact`, and `exact_share`, which are left out where git cannot be read and `exact_share` in a week with no such story ([Claims and touches](../../design/system/metrics.md#claims-and-touches), [ADR-0113](../../design/adrs/0113-flai-stats-reports-held-stories-per-day-held-time-by-reason-per-week-and-the.md)). These replay the holds from the claims alone, with no trial merge, so a story whose overlap a clean trial let start counts as held by `overlap` for as long as it stayed in ready.

Since S-0213 the cost of delay section adds two lines, each only when there is something to show ([Cost of delay](../../design/system/metrics.md#cost-of-delay)). `without a value now` counts the items of the report's type in each column that have no cost of delay value, naming only the columns with some, so what the amounts leave out shows. `ready until pulled` projects what the stories in ready now will cost from now until each is pulled, under the board's pull order, by cost of delay, and by WSJF, then what the cheaper of the last two saves on the pull order, or says the pull order is already the cheapest, and how many ready stories it left out because they have no value or no forecast duration ([What the pull order costs](../../design/system/metrics.md#what-the-pull-order-costs-s-0213)). It is always of the ready stories, whatever `--type` is, and the window does not filter it. `--json` has the counts for each day under `cost_of_delay.days[].without_value`, every column present, and the projection under `cost_of_delay.order`: `at`, `horizon`, `series` (`current`, `cod`, and `wsjf`, each with its `total` and its `points`, one per story at its projected pull), `saving`, `cheaper`, and `left_out`.

```text
cost of delay (per week of waiting):
  outstanding now  backlog 0.00 · ready 30.00 · in-progress 0.00 · review 10.00
  incurred in the window 1.50
  without a value now  backlog 2 · ready 1
  ready until pulled  pull order 12.50 · by cost of delay 9.00 · by WSJF 8.00; by WSJF saves 4.50; 1 left out, without a value or a forecast duration
```

Since S-0293 `flai stats` also reports how the stories' own agents spent their turns ([ADR-0116](../../design/adrs/0116-when-flai-measures-a-story-s-usage-from-its-logs-it-classifies-each-turn-of-the.md)). A turn is one model message of a story's agent, not a sub-agent's, that calls a tool. Each falls in the first class it matches:

| Class | The turn |
|-------|----------|
| `test_runs` | runs a test, lint, or format tool by hand, such as `go test`, `golangci-lint`, `vitest`, `markdownlint`, or a `make` test target, rather than through `flai test` or `flai verify` |
| `hand_edits` | edits a story, a task, or a narrative file by hand, with an editor tool or a shell command that writes it |
| `empty_wakes` | only waits on `wait_for_events` and wakes to nothing each time |
| `ceremony` | only does what a story-loop command does for it: the MCP `inbox` or `item_move`, or commands such as `git add`, `git commit`, `git status`, `flai stream sync`, `flai move`, or `flai check` |
| `work` | does anything else, including the story-loop commands themselves (`flai task done`, `flai test`, `flai verify`, `flai criteria tick`) |

The first four are the turns the story-loop commands save, so they fall as those commands are used. `flai serve` classifies the turns from its agents' logs when it measures a story's usage and keeps the counts per day in the story's `usage.turns`, so a story worked by hand has none. Every story counts, archived ones included, whatever `--type` is. When the stories have turns in the window, the table adds a section after waiting: the total and each class's count and share, then each day with turns, then each story.

```text
story agents' turns, over 2 stories in the window:
  total 20 · ceremony 4 (20%) · test runs 2 (10%) · empty wakes 1 (5%) · hand edits 1 (5%) · work 12 (60%)
  by day:
    2026-10-04  10 · ceremony 3 · test runs 2 · empty wakes 0 · hand edits 1 · work 4
    2026-10-06  10 · ceremony 1 · test runs 0 · empty wakes 1 · hand edits 0 · work 8
  by story:
    S-0270  10 · ceremony 3 · test runs 2 · empty wakes 0 · hand edits 1 · work 4  First
    S-0293  10 · ceremony 1 · test runs 0 · empty wakes 1 · hand edits 0 · work 8  Second
```

`--json` has them under `turns`: `classes`, the class names in order; `total`, the turns and each class's count over the window; `days`, every day of the window with its counts, days without turns included; and `stories`, each story with turns in the window with its `id`, `title`, `status`, and counts. Stories measured before your flai counted turns have none until they are measured again: run `flai serve agent usage --all --write` on the host ([Turns](../../design/system/metrics.md#turns-s-0293)).

Since S-0337 `flai stats` also reports whether the agents of open stories settle their overlaps while both are open, rather than at the end ([Coordination](../../design/system/metrics.md#coordination), [ADR-0138](../../design/adrs/0138-flai-stats-reports-per-week-the-conversations-between-agents-and-how-they-ended.md)). Per ISO week of the window it counts the conversations between stories ([Messages between stories](#messages-between-stories)) and how they ended, the conflicts a trial merge found while both stories were open against those a rebase met at sync or at acceptance, and the stories started on a share ([Asked about a hold](#asked-about-a-hold)) with the hold they saved. Every story counts, whatever `--type` is. The table adds a coordination section last: the totals over the window, then each week that counts any. It is left out when nothing is counted.

```text
coordination:
  conflicts      found 1 (2 paths) · met at sync 1 (1 path) · met at accept 1 (1 path)
  conversations  opened 1 · agreed 1 · escalated 1 · closed with story 1
  shares         started 1 · hold saved 20h
  by week:
    2026-W40 (2026-09-28)  conflicts found 1 (2 paths) · met at sync 1 (1 path) · met at accept 1 (1 path); conversations opened 1 · agreed 1 · escalated 1 · closed with story 1; shares started 1 · hold saved 20h
```

`--json` has them under `coordination`:

| Key | Values |
|-----|--------|
| `coordination.logged` | Whether the conflict log could be read |
| `coordination.weeks[]` | One per ISO week of the window: `week` and `start`, as in `claims.weeks[]`, then the three below |
| `coordination.weeks[].conversations` | `opened`, `agreed`, `escalated`, and `closed_with_story` |
| `coordination.weeks[].conflicts` | `found`, `met_sync`, and `met_accept`, each with its paths in `found_paths`, `met_sync_paths`, and `met_accept_paths`. Absent when `logged` is false |
| `coordination.weeks[].shares` | `started` and `held_seconds`, the hold those stories would have waited |

The conflicts come from the conflict log, `.flai-cache/conflicts.jsonl` in the main checkout. flai appends a line to it for each conflict it meets: when the trial merge at `flai stream sync` sends a pair a conflict message or changes the one there, when the story branch's rebase stops on conflicts at `flai stream sync` or `flai task done`, and when the rebase in `flai accept` stops before the acceptance is refused ([Story branches](#story-branches)). The log is never trimmed, and it starts with the release that writes it, so earlier weeks show no conflicts. A missing log means none. When the log cannot be read, `flai stats` warns on stderr, `logged` is false, no week has `conflicts`, and the section's conflicts line says `the conflict log could not be read; none are counted`. `agreed` counts a share or a clean merge at sync, not agreement in a reply or a narrowed claim, so it is a floor.

Since S-0404 `flai stats` also reports the merge queue ([The merge queue](#the-merge-queue)) per ISO week of the window ([Merge queue](../../design/system/metrics.md#merge-queue-s-0404), [ADR-0177](../../design/adrs/0177-flai-stats-reports-per-week-the-stories-the-merge-queue-landed-or-sent-back.md)). The table adds a merge queue section after the waiting section: `stories`, the stories the queue landed and sent back over the window and the longest any waited in the queue, from enqueued to landed or sent back; `batches`, the batches it built, their mean and largest number of stories, the bisections of the batches that failed, and the queue's verifications, one per batch and one per bisection step, with them per story landed when any landed (S-0552, [ADR-0227](../../design/adrs/0227-the-merge-queue-logs-each-bisection-step-s-verification-as-a-step-verified.md)), and `dropped <n>`, the batches it dropped, when it dropped any ([ADR-0282](../../design/adrs/0282-a-verified-merge-queue-batch-lands-over-main-s-commits-that-change-only-wip.md)); then each week that counts any, with its mean wait too. It is left out when nothing is counted.

```text
merge queue:
  stories        landed 1 · sent back 1 · longest wait 3h
  batches        built 2 · mean size 1.5 · largest 2 · bisections 1 · verifications 2 · 2.0 per story landed
  by week:
    2026-W40 (2026-09-28)  stories landed 1 · sent back 1 · mean wait 2h · longest 3h; batches built 2 · mean size 1.5 · largest 2 · bisections 1 · verifications 2 · 2.0 per story landed
```

`--json` has them under `queue.weeks[]`, one per ISO week of the window: `week` and `start`, as in `claims.weeks[]`, then `landed`, `sent_back`, `wait_mean_seconds`, `wait_max_seconds`, `batches`, `batch_size_mean`, `batch_size_max`, `bisections`, `verifications`, `verifications_per_landed`, which is 0 when nothing landed, and `dropped`, the batches dropped, which count in `batches` too; and each item's time in the queue under `items[].queue_wait_seconds`. They come from the queue's event log, `.flai-cache/merge-queue/events.jsonl` in the main checkout, to which the queue appends a line for each event it acts on. The log starts with the release that writes it, so earlier weeks show nothing; before the release that logs bisection steps, a week's `verifications` count its batches only, and before the release that logs drops, a week's `dropped` is 0. Without the log `queue` is absent and the section is left out; a log that cannot be read is warned of on stderr, and `queue` is absent too.

Since S-0434 `flai stats` also reports whether the digest ([Record what a story learned](#record-what-a-story-learned)) cuts the questions that wait on you ([Digest](../../design/system/metrics.md#digest-s-0434), [ADR-0200](../../design/adrs/0200-flai-stats-reports-per-week-the-threads-opened-to-the-operator-the-stories.md)). For each ISO week of the window it counts the threads opened to you, the stories completed, the threads per completed story, and the repeats: those threads that asked what a digest entry of an earlier day already answered, as the curator lists them in the entry's `asked_again`. The threads are counted from `wip/threads`, so the weeks before the digest are measured too. The stories are counted whatever `--type`. metrics.md defines who counts as opening a thread to you.

Near its end the table has a digest section: a line per week, then the digest's entries now by status, over the whole digest, not the window, then the curator's runs over its whole log ([ADR-0204](../../design/adrs/0204-flai-stats-reports-the-curator-s-runs-in-the-digest-section-and-leaves-asked.md)). A week with no completed story has no rate, printed `–`. Each week counts the curator runs that ended in it.

```text
digest:
  2026-W42  2026-10-12  threads 0 · stories 0 · – per story · asked again 0 · curator runs 1
  2026-W43  2026-10-19  threads 7 · stories 4 · 1.75 per story · asked again – · curator runs 0
  entries  active 120 · compacted 3 · absorbed 5
  curator  runs 3 · last 2026-10-18T05:00:00Z
```

A repeat can be counted only in a week the curator has reached: a week whose Monday is at or before its newest run's end. A week it has not reached shows `asked again –`, not 0, because no repeat has been measured there. `curator  runs 0 · never run` means `curate` is off or the curator has not run yet, so every week shows `asked again –`. To start it, run `flai serve enable curate`, then `flai curate` ([Running the curator](#running-the-curator)).

`--json` has them under `digest`: `digest.weeks[]`, one per ISO week of the window, with `week` and `start`, as in `claims.weeks[]`, then `threads_to_operator`, `stories_completed`, `per_story`, absent in a week with no completed story, `asked_again`, absent in a week the curator has not reached, and `curator_runs`; `digest.entries`, with `active`, `compacted`, and `absorbed`; and `digest.curator`, with `runs` and `last_run`, absent before the first run. The runs come from the curator's activity document, `wip/agents/curator.md`. Without a digest folder every week the curator has reached has `asked_again` 0 and every entry count is 0. A digest flai cannot read is warned of on stderr, and `digest` is absent and the section left out. A repeat counts only once the curator has listed its thread, so this week's repeats read low until the curator's next run. A flai older than ADR-0204 sends `asked_again` 0 in every week and no `curator`.

`flai stats` also reports how often you overrule the delegate in each class of decision, so that you can judge which classes to leave on ([Overrule rate](../../design/system/metrics.md#overrule-rate-s-1143), [ADR-0438](../../design/adrs/0438-flai-stats-reports-for-each-class-of-decision-the-decisions-the-delegate-made.md)). After the digest, the table has an overrules section when the delegate made a decision in the window: a line for each of the nine classes, then one for the total. Here, over `--since 90d`:

```text
overrules:
  design           decisions 21 · overruled 3 · 14%
  scope            decisions 12 · overruled 0 · 0%
  waivers          decisions 2 · overruled 1 · 50%
  protected_paths  decisions 0 · overruled 0 · –
  figures          decisions 4 · overruled 0 · 0%
  spend            decisions 0 · overruled 0 · –
  host             decisions 1 · overruled 0 · 0%
  outside          decisions 0 · overruled 0 · –
  routine          decisions 30 · overruled 1 · 3%
  total            decisions 68 · overruled 5 · 7%
```

- **Read the count first.** One overruled of two and ten of twenty are both 50%, and only the second says much. A class with no decisions has no rate, printed `–`.
- **A low rate is no proof.** A decision nobody looked at counts as not overruled, so a low rate does not prove that the decisions were right. Only [an overrule](#overruling-a-decision) counts, not a reply that disagrees.
- **A decision counts on the day it was made.** Overrule it a month later, and the rate of that earlier time goes up. A window that starts after the decision does not count it, nor its overrule.
- **A decision in two classes** counts in both, and once in the total, so the classes can add up to more than it.

`--json` always has them, under `overrules`: `classes[]`, with `class`, `decisions`, `overruled`, and `rate`, from 0 to 1 and absent with no decisions, and `total`, with the last three. The dashboard draws them as [Overrule Rate](flaiover.md#strategic). To turn a class off, see [the delegate host action](../operators/index.md#the-delegate-host-action-the-delegate-s-1134).

Since S-0546 `flai stats` also counts the close-outs flai serve ran as jobs ([The close-out job](#the-close-out-job)), per ISO week of the window, from the serve journal on this host ([Close-outs](../../design/system/metrics.md#close-outs-s-0546), [ADR-0229](../../design/adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)): by verdict, those answered from the record apart, and the median and 85th percentile of the durations of those that ran. An `interrupted` job counts as failed, and its duration is left out. The table ends with a close-outs section, a line per week, `–` for the durations in a week none ran:

```text
close-outs:
  2026-W44  2026-10-26  passed 12 · stopped 3 · failed 1 · recorded 4 · p50 6m12s · p85 9m40s
```

`--json` has them under `closeouts.weeks[]`, with `week` and `start`, then `passed`, `stopped`, `failed`, `recorded`, `p50_seconds`, and `p85_seconds`, the durations absent in a week none ran. A host with no serve journal, such as a container, has no `closeouts` and prints no section; a journal that cannot be opened or read is warned of, and the section is absent too. A damaged line, such as one a host's stop left with NUL bytes, does not drop the section: the line is read without its NUL bytes, and one that is still not an entry is skipped, with one warning naming how many lines were skipped and the first one's number ([ADR-0268](../../design/adrs/0268-flai-stats-skips-and-warns-of-a-serve-journal-line-that-is-not-an-entry-once.md)).

`flai stats` also reports rework: how often a story waiting for its acceptance is brought up to date again or sent back, why, and what it costs, per ISO week of the window ([Rework](../../design/system/metrics.md#rework-e-0041), [ADR-0396](../../design/adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md)). Each week has the stories landed, from their moves into an accepted state; the revalidations, the close-out, rebase and resolve, and state jobs in the serve journal, and the merge queue's verifications in its event log, that started while their story waited, by who asked (`flai`, the orchestrator, the operator as the manifest's `owner` names them, or an agent) and by how they ended; the revalidations per story landed; the send-backs out of waiting, from the transitions, by cause: `conflict` from the move's reason or the conflict log, `queue` from the reason or the queue log's send-back, then `kluster`, `review`, and `suite` from the reason, and `hand` for any other; the agent's rework time, from each send-back to the story's return to waiting; and the jobs' time, from the journal's durations. The table ends with a rework section, a line per week, `–` for a value that is absent, then a `repeated` line for each week that landed a story with three or more revalidations over its history, most first:

```text
rework:
  2026-W50  2026-12-07  landed 41 · revalidations 63 (flai 30, orchestrator 20, operator 9, agent 4) · 1.54 per landed · sent back 5 (conflict 2, suite 2, hand 1) · rework 2h32m · jobs 11h37m
  2026-W50  repeated  S-0940 6 · S-0905 4
```

Only the requesters and causes that counted any are named, and the durations are cut to the minute. A window in which no week landed, revalidated, or sent back a story prints no section. `--json` has them under `rework.weeks[]`, with `week` and `start`, then `landed`, `revalidations` with `total`, `by`, and `outcome`, `revalidations_per_landed`, `sent_back` with `total` and a key per cause, `rework_seconds`, `job_seconds`, and `repeated`, and each story's under `items[].rework`. A source that cannot be read is warned of on stderr, naming the values it leaves out, and those are absent, never 0: the journal or the queue log takes the revalidations, the job time, and the repeated stories, and the conflict log or the queue log the send-backs. A host with no serve journal, such as a container, has no revalidations.

Read it across a change to the board. Every state is taken by its role in the workflow, never by its name: a story waits for its acceptance in the state the acceptance leaves from, and in any state of the waiting kind before it, and a send-back is a transition out of waiting with the `send-back` effect. The definitions therefore read today's board, where waiting is `review`, and a board with a lane before the acceptance alike, and the weeks before the change are its baseline: compare the revalidations per story landed, the send-backs by cause, and the rework and job time of the weeks after it with those before. The job flai serve starts as a story enters the state the acceptance leaves from is the validation it enters with, not a revalidation.

Since S-0225 what the planner spent planning an item is charged to that item and the items above it, and `flai stats` reports it apart from what agents spent, never in the agents' totals or per-model figures ([Strategic usage](../../design/system/metrics.md#strategic-usage)). The table adds a `strategic usage, apart` line with its tokens, cost, and time over the items done in the window, and its cost per kind of agent, and a line with the project's cost per agent hour: the agents' cost over their hours across every story measured from its logs, archived ones included. `--json` has each item's under `items[].usage.strategic`, the totals under `usage.strategic`, each type's and each bucket's under `usage.spend.<type>.strategic`, and the rate under `usage.cost_per_agent_hour`. An item with a forecast duration, or else an estimate, has under `items[].expected_cost` what it is expected to cost at that rate, marked estimated, so it shows before any agent works it; it is absent until a story has been measured.

Since S-0226 an orchestrator activity is charged too, split evenly between the work items it named, and what no item carries is its kind's project strategic total ([ADR-0095](../../design/adrs/0095-an-orchestrator-activity-s-usage-is-charged-evenly-to-the-work-items-it-named.md)). For each strategic agent, `flai stats` prints beside its document's totals what the items carry and the project total, cost and seconds each, which add up to the totals: the project total holds the activities that named no item, the planner's before S-0225 or with no planned item, and the analyzer's before S-0227 or with no issue named. `--json` has them under `strategic[].items` and `strategic[].project` ([Strategic agents](../../design/system/metrics.md#strategic-agents-s-0206)).

Since S-0227 ([ADR-0100](../../design/adrs/0100-an-analyzer-activity-s-usage-is-charged-evenly-to-the-issues-it-names-under.md)) an analyzer activity is charged too, split evenly between the issues it named, and `flai issue story` carries an issue's charge to the story it makes and that story's epic. `flai stats` counts each charge once: on the issue until a story is made from it, then on the story, among the items. A story that only links the issue does not count. Beside the items and the project total, each strategic agent's line adds what the issues carry that no story does, and the three add up to the totals. A line per issue that carries strategic usage follows, with its cost and seconds per kind and where it is counted. `--json` has the amount under `strategic[].issues`, and each issue under `strategic_issues` with `id`, `title`, `status`, `story` (the story made from it, or `""`), `counted`, and its `strategic` entries. The agents' figures never include it ([Strategic usage](../../design/system/metrics.md#strategic-usage)).

Since S-0425 strategic usage is per role ([ADR-0249](../../design/adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md)). A role your project defines is charged by the rule its role file names in `charge`, under its name, as the built-in agents are, and `flai stats` prints a line for every role your project defines and every activity document, in the order planner, orchestrator, analyzer, curator, then the others by name; a role that has done nothing yet shows zeros. `--json` lists them under `strategic`, and carries each role by name in `usage.strategic.kinds` and `strategic_days[].agents`.

Since S-0358 `flai stats` says where the agents' cost came from, with the marks `flai show` prints ([Tokens and cost](#tokens-and-cost)). The usage line marks the cost with the least certain source among the items done in the window, and adds the cost per source when more than one priced it: `usage: 4.1M tokens · $2.02 (harness; gateway $1.50, harness $0.52) · 9m0s of agent work, over 3 done`. While none of the items names a source, it reads `(estimated in part)` when any is estimated, as before. `--json` has each item's source under `items[].usage.priced_by`, left out when it names none, and under `usage`, each type of `usage.spend`, and each of its `buckets`, `priced_by`, their least certain source, and `cost_by_source`, the cost under each of `gateway`, `harness`, and `estimate`, which add up to the cost. An item that names no source counts under `estimate` when it is estimated and `harness` otherwise ([Where a cost came from](../../design/system/metrics.md#where-a-cost-came-from-s-0358)).

```text
strategic agents (all time):
  planner: 2 activities, 0.5213 USD, 823 s (on items 0.4213 USD, 723 s; on issues 0.0000 USD, 0 s; project 0.1000 USD, 100 s), last 2026-10-03T18:00:00Z
  analyzer: 1 activity, 0.0500 USD, 60 s (on items 0.0000 USD, 0 s; on issues 0.0300 USD, 30 s; project 0.0200 USD, 30 s), last 2026-10-01T08:00:00Z

strategic usage on issues (all time):
  I-0001 open: analyzer 0.0300 USD, 30 s; counted on the issue  Review waits a day
```

## Prime a session

```bash
flai prime          # paths of design/conventions in read order, README first
flai prime --cat    # the same files' contents, each under a header
flai prime --json
flai prime --story S-0137         # S-0137's context pack, fitted to 80 KB
flai prime --story S-0137 --budget 120KB
flai prime --story S-0137 --json
flai prime --story S-0137 --part 2     # part 2 of the pack, as the MCP prime tool returns it
flai prime --story S-0137 --role verify   # the pack for a verifier sub-agent
flai prime --role plan --epic E-0016      # the planner's pack for an epic
flai prime --role plan --story S-0207     # the planner's pack for a story
flai prime --role orchestrate             # the orchestrator's pack
flai prime --role orchestrate --reason thread:TH-0719 --reason review:S-0536   # its pack for a run's reasons
flai prime --role analyze --json          # the analyzer's pack, as data
```

Agents read these before any change. An agent that pulls a story gets its pack as it starts it, from `flai story start` or the MCP tool `story_start` ([Starting a story](#starting-a-story)). An agent with a story already in progress primes with `flai prime --story <id>`, or the MCP tool `prime`, which returns the same pack as `--story --json`, in parts ([Reading the pack in parts](#reading-the-pack-in-parts)), and takes `budget` too: the prompt `flai serve` gives the agents it starts says so, as do the MCP server's instructions, `CLAUDE.md`, and `session-start.md`. They also tell the agent that a brief is not the document, and to read the section that bears on the story with `doc_get` and its `heading` before relying on it or changing what it describes. Without a story an agent primes with `flai prime --cat`, which gives every convention whatever its roles, except `design-system` in a project without a design system guidance document; a shell hook or a wrapper can pipe either into the session. A sub-agent the story's agent starts primes with `--role` and `--story` ([Sub-agents](#sub-agents)). The planner, the orchestrator, and the analyzer prime with `--role` alone ([The planner, the orchestrator, and the analyzer](#the-planner-the-orchestrator-and-the-analyzer)).

`--story` prints what an agent working that story needs: its context pack, fitted to a size budget ([ADR-0047](../../design/adrs/0047-an-agent-is-primed-with-what-its-story-s-topics-claim-and-links-select.md), [ADR-0049](../../design/adrs/0049-a-story-s-context-pack-fits-a-size-budget-what-the-story-names-loads-whole-what.md)). The budget is `--budget`, else `prime.budget` in `system-flow.yaml`, else 80 KB: bytes, or a number with `KB` or `MB`. It counts everything printed, the header included.

The header names the story and its topics, with where each came from (as `flai show` gives them). It gives the pack's size in bytes and lines against the budget, and one line per thing printed with its size. When the conventions alone exceed the budget, it says so. When the conventions and what the story names exceed it, it says that. When the briefs take it over, it says that too. In all three cases everything named and every brief is kept, and nothing is ranked (TH-0032, [ADR-0241](../../design/adrs/0241-a-pack-whose-conventions-alone-exceed-its-budget-still-loads-what-is-named-and.md)). Until a project narrows its conventions' topics, a pack of a code story is usually over 80 KB this way.

The pack, in order:

1. Each convention the story's agent reads, those whose `roles` are empty or list `story`, as `--cat` prints it, with every section whose topics include neither `all` nor one of the story's left out ([Topics on documents](#topics-on-documents)). The `design-system` convention is left out too unless the design system reaches the story (item 3). The front matter, the baseline marker, and the `## Project additions` heading always stay, and so does the heading above a section that is kept. Then the open issues. Nothing here is cut for the budget.
2. What the story, its epic, and its tasks name, whole: a link, a path written out, or an ID (`ADR-0046`). A link to `file.md#heading` brings that section and the ones below it. Each is headed with its path, its heading path when it is a section, and a `reason:` line. Nothing here is cut either; a story that names more than the budget holds is a story to split. One exception ([ADR-0050](../../design/adrs/0050-a-document-a-story-names-only-by-its-path-written-out-is-briefed-when-it-is.md)): a document named only by its path written out, such as a task's `design/system/flai-cli.md` as a file to update, is briefed instead of loaded when it is larger than an eighth of the budget (10 KB at 80 KB). Link a document, or name an ADR by its ID, when the agent should read it before it starts; write out the path when it only says where the work lands.
3. The design system, when the topics of its guidance (`design/system/design-system.md`) include `all` or one of the story's ([ADR-0152](../../design/adrs/0152-agents-build-ui-from-a-tailwind-v4-stylesheet-flai-generates-from-the-tokens.md)): the guidance and the token file whole, as if the story named them, with the reason `design system: topics flaiover`. Either one larger than an eighth of the budget is briefed instead. A project without a guidance document has no design system, and its packs are as before.
4. `briefs`: first the documents named by a path written out and too large to load (reason `named in T-0525`), each with a line telling the agent that the story names it and that it reads the file, or the sections it changes, before relying on it or changing it; then the design system's guidance and token file when they are too large to load, each with a line saying the design system reaches the story and to read it whole before building or changing UI (the token file is JSON, so read the file or run `flai design show --json`, not `doc_get`); then each `design/system` and `design/tech` file whose topics, or a heading's, select it, as one line with its path, title, whole size, and reason, then its first paragraph and heading outline. Headings the topics chose are marked `selected` when they are not all of them, and those loaded below are marked `loaded`. A brief is not the document: when one bears on the story, read the section with `flai doc show <path> --heading "<heading>"` or the MCP `doc_get` with its `heading`, or the whole file, before relying on it or changing what it describes ([Read design on demand](#read-design-on-demand)).
5. `decisions`: each ADR reached by its topics or one step from what is named or briefed, as one line with its ID, title, path, reason, and decision sentence: the first sentence under its `## Decision`.
6. `digest`: the digest entries that bear on the story, what past stories decided and the operator answered ([ADR-0194](../../design/adrs/0194-a-story-s-pack-loads-the-digest-entries-its-topics-or-claim-select-ranked.md), [Record what a story learned](#record-what-a-story-learned)). An entry is chosen when it is `active` or `compacted` and shares a topic other than `all` with the story, or names a path the story or its tasks touch, a folder holding one, or a file in one; an `absorbed` entry never loads, since the document that absorbed it says it now. Entries are ranked against the story's title, goal, and acceptance criteria, those whose paths the story touches first, and load best first while they take no more than an eighth of the budget (10 KB at 80 KB) and the pack stays within the budget. An active entry loads its title and body; a compacted one is a one-line brief. When the pack is over its budget before this step, entries still load within their eighth, so the pack grows by at most that much. The heading tells the agent to cite the `D-nnnn` of an entry it relies on in its narrative or thread, to check the entry against the design before changing what it describes, and to ask you only what no entry answers.
7. Ranked sections: the sections that best match the story's title, goal, and acceptance criteria among those not loaded, the token file never among them, best first, each cut at its own heading, while the budget has room. An ADR loads whole when it fits and as its best section when it does not.
8. The catalog, one line per document neither loaded nor briefed, then `left out`, one line per convention section left out with its topics, such as `code-quality.md § Rules › Go (go)`.

| Reason | Why it is there |
|--------|-----------------|
| `linked from S-0137` | The story, its epic, or one of its tasks names it. |
| `named in T-0525` | The story, its epic, or one of its tasks writes out its path, and it is too large to load whole, so it is briefed. |
| `design system: topics flaiover` | It is the design system's guidance or token file, and these of the guidance's topics reach the story. |
| `topics: cli` | Its topics, or a heading's, include `all` or one of the story's. |
| `linked from design/system/x.md § Heading` | A named or briefed section links or names this ADR. Links are followed one step only. |
| `refined by ADR-0047`, `refines ADR-0047` | A named or briefed ADR refines this one, or this one refines it. |
| `supersedes ADR-0042` | It replaces a superseded ADR that something above chose. The superseded one is not printed. |
| `path: flai/cmd/prime.go; rank 1` | A digest entry that names a path the story touches, first among the entries. |
| `topics: cli; rank 2` | A digest entry that shares these topics with the story, second among the entries. `; compacted` follows when it is a compacted entry, loaded as a one-line brief. |
| `rank 3` | Third among the ranked sections that loaded. |

Nothing is printed twice. The first reason wins; a loaded item lists the later ones after it (`reason: linked from S-0137; also topics: cli`), and a brief counts them (`topics: cli, and 2 more`). The JSON carries that count too. `--json` returns the same as data: `budget`, `exceeded` (`conventions`, `named`, or `briefs`: the part that takes the pack over), and `size`; per convention, the sections kept and left out with their heading paths, lines, and topics, and its `size`; `items`, each with `path`, `id`, `title`, `heading`, `label`, `step` (`named`, `briefed`, `digest`, or `ranked`), `reason`, `also` (a loaded item's later reasons), `more` (how many later reasons a brief has), `size`, `whole` (a brief's document size), and `text` (what is loaded, or the brief); and `catalog` with `not_loaded` and `in_part` (each entry with its `outline`). An archived story gets the pack it would get today, which is how you replay one. An ID that is unknown or not a story is refused with a message naming it. `flai check` validates the folder: every file needs `title`, `updated`, `audience: agent`, a unique `order`, and `status`; exactly one baseline marker followed by a `## Project additions` section; under 120 lines; and the README must list each file exactly once. It also warns with `adr.decision` about an ADR whose `## Decision` does not open with a sentence, because that sentence is the ADR's brief.

### Reading the pack in parts

Claude Code saves a tool result over 50,000 characters to a file instead of showing it, and a story's pack is usually several times that as JSON. So the MCP tool `prime` returns the pack in parts of at most 40,000 bytes of JSON each ([ADR-0104](../../design/adrs/0104-the-mcp-prime-tool-returns-a-context-pack-in-parts-of-at-most-40-000-bytes-of.md)). The pack itself, its budget, and its order are the same; the budget bounds the pack's text, not one result. `part` chooses the part, 1 by default, and every result carries `part` and `parts`:

- Part 1 has the header (`story`, `title`, `role`, `goal`, `topics`, `budget`, `exceeded`, `size`, `readme`, `open_issues`, `left_out`), then conventions and items in the pack's order while they fit.
- Each later part has the story, its number, and the next conventions and items. The catalog is in the last part.
- A convention or item too large for any part is split at line boundaries into chunks, each with `chunk` and `chunks`, and each starting a part.
- A pack that fits one part is `parts: 1`. A part past `parts` is refused with the number of parts.

When `parts` is more than 1, the agent calls `prime` again with `part` 2, 3, and on up to `parts`, and reads every part before it starts. A briefed or catalogued document is still not in the pack: read it, or the section that bears on the story, with `doc_get` and its `heading`. Parts are cut afresh on each call, so a document that changes between two calls can repeat or skip an element at a boundary; prime again to get it right. `flai prime --part N` prints part N exactly as the tool returns it, as JSON: `--part` implies `--json`. Without `--part`, `flai prime` prints the whole pack.

### The planner, the orchestrator, and the analyzer

These agents work above a story ([ADR-0075](../../design/adrs/0075-the-planner-the-orchestrator-and-the-analyzer-prime-by-role-plan-orchestrate-or.md)), and each primes with its role:

| Agent | Command | Primed for |
|-------|---------|------------|
| The planner | `flai prime --role plan --epic E-nnnn` or `--story S-nnnn` | The epic or story it plans |
| The orchestrator | `flai prime --role orchestrate` | The whole project |
| The orchestrator, for a run's reasons | `flai prime --role orchestrate --reason <reason>`, repeatable | What those reasons need ([Primed for its reasons](#primed-for-its-reasons)) |
| The analyzer | `flai prime --role analyze` | The whole project |
| The curator | `flai prime --role curate` | The whole project |

The MCP tool `prime` takes the same `role`, with `epic` or `story` for the planner. The pack is shaped like a story's agent's and fits the same budget:

1. Its topics: the role's, `planning`, `orchestration`, or `analysis`, or for the curator `digest` and `planning`, and for the planner its item's as well.
2. The conventions whose `roles` are empty or list the role, with the sections those topics leave out taken out, and no README. Then the open issues.
3. For the planner, what its item names, whole: a story's with its epic and tasks, an epic's alone. The planner reads an epic's stories as items. Then the sections ranked highest against the item.
4. Briefs of the design, tech, and ADRs the topics select, and of the ADRs one step reaches.
5. For the orchestrator, the digest's `answer` and `recommendation` entries ranked against each thread awaiting you, by the thread's title and first entry: each thread's best entry not yet taken, thread by thread in turn, within an eighth of the budget, with the reason `thread TH-0001; rank 1` ([ADR-0194](../../design/adrs/0194-a-story-s-pack-loads-the-digest-entries-its-topics-or-claim-select-ranked.md)). When one answers a thread's question, it is the answer you gave last time: the orchestrator gives the entry's path as the reply's `source` and names its `D-nnnn`. The planner, the analyzer, and the curator get no digest entries; they find them with `doc_search`, and the curator reads them with `flai digest list`.
6. The catalog.

The delegate's pack, `flai prime --role decide`, holds [your standing preferences](#your-standing-preferences) that apply, whole, before the briefs and whatever the budget, and its header says how many there are.

The header names the role and, for the planner, the item. `--json` gives the planner's epic or story as `item`, and has no `story`. The orchestrator, the analyzer, and the curator refuse `--epic` and `--story`. The planner needs one of them, not both, and refuses a task, or an ID of the other type than its flag. `--epic` without `--role plan` is refused.

#### Primed for its reasons

`flai serve` starts the orchestrator for reasons, and its start prompt gives each the form `--reason` takes ([ADR-0217](../../design/adrs/0217-a-pack-primed-for-the-orchestrator-s-reasons-loads-the-role-s-conventions-with.md)). The orchestrator primes with them, with the MCP tool `prime`, role `orchestrate`, and `reasons`, in place of the pack for the whole project:

| Reason | What its pack loads |
|--------|---------------------|
| `thread:TH-nnnn` | The thread with its entries, and the item it is on: its ID, title, type, status, goal, and acceptance criteria, not its notes, tasks, or planning, which `item_get` gives |
| `review:S-nnnn` | The story and its last `flai verify` result. A story's move to review gives this reason, and so does a close-out or rebase-and-resolve job `flai serve` ran that passed while the story is in review; a verdict answered from the verify record gives none ([ADR-0329](../../design/adrs/0329-a-passed-close-out-or-rebase-and-resolve-job-of-a-story-still-in-review-starts.md)) |
| `planned:E-nnnn` or `planned:S-nnnn` | The item, the items the planner wrote under it, and the planner's open thread on it |
| `draft:S-nnnn` | The draft story |
| `release` | The release policy's figures, as `release_evaluate` gives them |
| `ready` | The board, and the backlog stories that could go to ready |

The pack holds the conventions the orchestrator reads, with the sections those reasons do not need left out: a heading tagged `all` and other words, such as `<!-- topics: all, review -->`, is kept only when one of the words is a reason's kind or `orchestration`. Every other pack keeps it. Then what each reason loads, each item once, whole when any reason loads it whole, and the digest's answers ranked against the reasons' threads, within a sixteenth of the budget, 5 KB of 80 KB, where every other pack takes an eighth ([ADR-0218](../../design/adrs/0218-a-thread-reason-loads-the-work-item-it-is-on-as-its-title-status-goal-and.md)). It holds no briefs and no catalog: find the rest with `doc_search` and `doc_get`. `--reason` is refused with another role, with `--epic` or `--story`, and in a form it does not know, naming the forms. A run started for `asked` or the schedule primes with the general pack, as a run by hand does.

#### A role your project defines

A role you define in a role file under `design/workflows/roles/` ([ADR-0207](../../design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)) primes the same way, by the file's `role`:

```bash
flai prime --role review --story S-0207   # a role whose file says item: [story]
flai prime --role audit --part 1          # a role whose file says item: none
```

Its pack takes its topics from the file's `topics`, holds the conventions whose `roles` are empty or list the role, and, when the file's `item` names `epic` or `story`, what the item you give names, then the sections ranked highest against it. The header calls its agent "the" and the file's `name`. List the role in a convention's `roles` to give it that convention: `flai check` accepts every role your role files define. A role file for `plan`, `orchestrate`, `analyze`, or `curate` sets that role's topics and item kinds in place of flai's own.

flai refuses a role no file defines, naming the roles your project has; an `--epic` or `--story` the file's `item` does not take, naming what it does; and, while a role file does not parse, every role but `explore` and `verify`, naming the file and what is wrong with it. `flai check` reports the same finding.

#### Running the planner

The planner plans one epic or one story and ends ([ADR-0082](../../design/adrs/0082-flai-serve-starts-the-planner-for-an-epic-or-a-story-behind-the-plan-host.md)). For an epic with no stories it drafts the stories that deliver its outcome, enriches each one as it would a story, and drafts each one's tasks (S-0300). For a story it adds the paths it will touch, a forecast, and a cost of delay value worked out from your inputs. For an epic with stories it revisits each one not done or cancelled and enriches it again (S-0209), and drafts the tasks of each story it adds and of each draft it revisits that has none (S-0300). Every story it creates is a draft in the backlog, for you to read and finalize; flai refuses it a story that is not one. A task carries no draft flag: the tasks of a draft story are drafts because their story is one, and the story's agent reviews them when it pulls the story.

It works a story's figures out with `flai touches suggest`, `flai forecast`, and `flai cod` ([Drafts, cost of delay, and forecasts](#drafts-cost-of-delay-and-forecasts)), keeps every touch the story declares, and changes a figure only with a reason (S-0210). It records where each touch came from and why each figure stands under a `### Planning` heading in the story's Notes. That heading is the planner's, rewritten on each run; the rest of the Notes is yours.

It names files in the touches it writes, for a story and for each task, and keeps a folder on a story only where files no task can name yet may be added. flai holds it to that: it refuses the planner a task's folder touch, and a story's unless the story's `### Planning` note names the folder, with why files may be added there ([Touches](#touches)). It names a story in `after` only when the story needs that story's accepted change on main, and leaves which goes first to the pull order ([Waiting for another story](#waiting-for-another-story)).

On an epic it opens one thread, the plan: the stories, their order (their `after`), each story's tasks and their layers, and the assumptions it made. When the epic already had stories, the same thread proposes each one it would split, merge, add, or drop. It drafts the additions only; it never cancels a finalized story or rewrites its words without asking, so the rest is yours to decide there.

For a story it also plans the tasks (S-0255). With none, it drafts the tasks that deliver the story's outcome, each with its work, what done means, the paths it touches, and the tasks it waits for ([Planning a story's tasks](#planning-a-storys-tasks)), in the backlog. With tasks, it revisits each one not done or cancelled and adds what the outcome still lacks. It opens one thread on the story with the plan: the tasks, their order, and the assumptions it made. There it proposes any task it would split, merge, or drop; it does not cancel a task, or rewrite one it did not write, without asking there. The agent that pulls the story reviews the planner's tasks before it works them, and changes what it would plan differently.

You start it, behind a host action that is off until you turn it on:

```bash
flai serve enable plan     # for this project; --all-projects for every project
flai plan E-0016           # plan an epic now
flai plan S-0208 --json    # or a story, and print the run as data
flai serve journal         # every planner started, or that could not be
```

**Plan** on an epic's or a story's page in the dashboard does the same, and so does the MCP tool `plan` from your own agent. `flai plan` needs `flai serve` running to record how the run ended and log what it did; without one it says so, and the planner still runs.

The planner runs in the project's main checkout, as `planner-<id>`, with the planner's agent: `planning.agent` in `system-flow.yaml`, laid over the project's `agent`, so you name only what differs, such as a cheaper model:

```yaml
planning:
  agent:
    model: claude-sonnet-5
    config:
      effort: medium
```

With `claude-code` it runs as the definition flai generates from its role file, `design/workflows/roles/planner.md`, at every start, and reads nothing under `.claude/` ([ADR-0236](../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md), [Role files](#role-files)). A command you set with `flai serve agent set` gets `FLAI_ROLE=plan` and `FLAI_ITEM` instead of a story.

It writes items and threads through flai and nothing else. `flai guard` holds it to that: it may create stories, epics, and tasks, edit them, set their touches, open and answer threads, record issues, and move an item to backlog. A story it creates must be a draft: `flai story new` needs `--draft` and `item_new` needs `draft: true`. It may not move an item further, finalize a draft, set or clear a story's cost of delay inputs, accept, publish, commit, or use Claude Code's `Edit` and `Write` ([Sub-agents](#sub-agents) has how the guard reads a command line). When it needs an input that is yours, such as a story's cost of delay inputs, it asks in a thread on the item and waits for your answer.

flai refuses, and says why, while the `plan` action is off, for a task, for an item done, cancelled, or archived, while a planner already runs for the item, and when the planner's harness is `command` and no command is set, or is one flai cannot start, each refusal naming the settings page that fixes it. A planner does not count against the in-progress limit and holds no story back. When it ends, `flai serve` records how: `worked`, `asked` (it ended with its question to you open; your answer starts it again while the `plan` action is on, as [When you write on an item planned before](#when-you-write-on-an-item-planned-before) says), or `failed`. It logs what the run did and cost in `wip/agents/planner.md`. The entry's summary is the planner's last line, which on an epic names the stories and tasks it created and the stories it revisited, and on a story the tasks. Its items are the planned item, then the items under it created during the run, then those changed during it: an epic's stories and their tasks, or a story's tasks. Its output is in `serve/agents/<key>-planner-<time>.log` beside flai serve's state.

While `plan` is on, `flai serve` also plans again on its own, so that forecasts keep up with the board ([ADR-0084](../../design/adrs/0084-flai-serve-plans-again-on-its-own-behind-the-plan-host-action-on-an-edit-when.md)):

| When | What happens |
|------|--------------|
| You or an agent edit the goal, criteria, or touches of a backlog or ready story that has a forecast or a cost of delay value, or change its cost of delay inputs after its value | The planner runs for that story. A story never planned is not planned on an edit: planning it first is yours to ask, or `flai serve`'s while you give the orchestrator `plan_backlog_stories` ([What lies unplanned in the backlog](#what-lies-unplanned-in-the-backlog)). The planner's own edits start nothing, nor do the edits of the story's own agent. While the story's agent works it (the story is in progress or in review, or its agent runs), no trigger starts the planner for it (I-0098); your own `flai plan` still does |
| A story is accepted or cancelled, or the pull order changes | What `planning.replan` says. By default flai plays the board out again with no agent and moves the delivery of each ready and backlog forecast that changed, keeping its duration, in one commit, `chore: replan forecasts after …` |
| `planning.schedule` comes round | The planner runs for every ready story |

These are the entries of the planner's role file's `trigger`, `design/workflows/roles/planner.md`, as the template ships it. Since S-0554 `flai serve` starts the planner only on the entries the file names: take one out and the planner no longer runs on it, though the forecasts are still replayed as `planning.replan` says ([ADR-0250](../../design/adrs/0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md)).

```yaml
planning:
  replan: deterministic      # the default; or never, or agent
  schedule: "0 6 * * 1-5"    # five-field cron in UTC, or daily for 00:00 UTC; unset, no schedule
```

`never` does nothing when work ahead completes or the order changes, and `agent` does what `deterministic` does, then runs the planner for each story whose delivery moved. You set both keys with `flai manifest set`, on the dashboard's Planner page, or by hand ([Changing the strategic agents' settings](#changing-the-strategic-agents-settings)); [project-manifest.md](../../design/system/project-manifest.md) has them, and `flai check` reports a value flai cannot read.

flai serve sees the edits made with `flai edit`, `flai touches`, the dashboard, and the MCP tool `item_edit`; a hand edit of a file is not seen. It runs one planner at a time per project. A story queued more than once runs once, with every trigger, and one whose planner already runs, such as one you asked for, waits its turn. A queued story that can no longer be planned, such as one accepted meanwhile, is dropped. flai serve acts only on what happens while it runs with `plan` on: what passed while it was down, or while `plan` was off, is not acted on.

What it costs: `deterministic` uses no agent, but each forecast it moves takes about a second, because flai checks the project before and after each write, as `flai edit` does. `agent` and a schedule start planner sessions you pay for without asking each time, so both are off until you set them.

To see it, the dashboard's Planner page says on its Overview whether the `plan` host action is on, which is whether edits start the planner, and shows the replan policy and the schedule on its Settings tab ([Planner](flaiover.md#planner)). Each planner run's entry in `wip/agents/planner.md` has a `- Trigger:` line saying what started it: `asked` when you asked, `orchestrator` when the orchestrator did, otherwise such as `edited goal, touches by alex`, `accepted S-0210`, `cancelled S-0213`, `reordered`, or `schedule daily`, joined by semicolons when several came together. [Planning again](../../design/system/strategic-agents.md#planning-again) has the whole of it.

#### Running the orchestrator

The orchestrator keeps the project's work moving ([ADR-0087](../../design/adrs/0087-flai-serve-runs-one-orchestrator-per-project-behind-the-orchestrate-host-action.md)). It asks the planner to plan an epic or a backlog story, finalizes drafts, promotes stories to ready, orders the ready column, answers threads, accepts stories, and publishes releases, but each only while you give it the permission. It takes every figure from flai: the epics and stories to plan from `flai plan --candidates`, the drafts complete enough to finalize from `flai promote --drafts`, the order from `flai order --by` ([Ordering by a policy](#ordering-by-a-policy)), the stories that could go to ready from `flai promote --candidates`, and whether a release is due from `flai release --evaluate` ([Whether a release is due](#whether-a-release-is-due)). It never edits a file and never works a story.

It runs behind a host action that is off until you turn it on:

```bash
flai serve enable orchestrate    # for this project; --all-projects for every project
flai serve disable orchestrate   # stop it
flai serve orchestrate stop      # stop it and hold it stopped while orchestrate stays on
flai serve orchestrate start     # start a run now, lifting a hold
flai serve journal               # each start, with its reasons, end, failure, and stop
```

The Settings page of the dashboard turns it on and off too, while `settings` is on. The orchestrator runs for a reason and ends ([ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md)). Within a minute of turning it on, `flai serve` starts one run for the project, in its main checkout, as `orchestrator`, for the reason `asked`. What happened before you turned it on is not acted on. Within a minute of turning it off, `flai serve` stops a run that is going.

While it is on, `flai serve` watches the project's events and queues, as reasons, those the orchestrator's role file names in its `trigger`: a thread that awaits it, or that awaits you and whose newest entry is by a story's agent or a planner ([ADR-0350](../../design/adrs/0350-the-condition-awaits-orchestrator-holds-for-a-thread-that-awaits-the-operator.md)), a story moved to review or to the backlog, an edit of a draft, a planner's run that wrote items, an acceptance that changed whether a release is due, the ready column running low (counting only the ready stories not held on `after`, since S-0673, [ADR-0279](../../design/adrs/0279-ready-empty-counts-only-the-ready-stories-not-held-on-after-and-a-move-of-a.md)), and a change of the pull order. A change to a file with no event, a task's move, and the forecasts the replan edits start nothing. `orchestration.schedule`, unset by default, adds a reason every so often, such as every `2h` or `1d`. `flai serve` starts one run once `orchestration.coalesce` (`30s` by default) has passed since the first reason, with every reason queued by then. The run's prompt lists them; it acts on each, logs what it did, and ends. Reasons that arrive while a run is going start the next run when it ends. A start that fails keeps its reasons, and `flai serve` tries again a minute later. A run still going after `orchestration.run_timeout` (`20m` by default) is stopped, journalled, and logged; that is no failure, and what was queued meanwhile starts the next run. All three keys are in [settings](../operators/settings.md).

To pause it without turning the action off, run `flai serve orchestrate stop` in the project, or press **Stop** on the dashboard's [Orchestrator page](flaiover.md#orchestrator). The run ends, and `flai serve` does not start another until you run `flai serve orchestrate start` or press **Start**. Turning the action off and on lifts the hold too. `start` starts a run at once, for the reason `asked` and any reasons queued, whether or not you held it stopped. Both refuse, saying why, while `orchestrate` is off; `stop` refuses when the orchestrator was never started or is already held, and `start` while a run is going. A start flai cannot make, because the orchestrator's harness is `command` and no command is set, or is one flai cannot start, each refusal naming the settings page that fixes it, is in the journal once. A project with no `.claude/agents/orchestrator.md` is not refused, since flai generates the definition from the role file (ADR-0236).

Its agent is `orchestration.agent` in `system-flow.yaml`, laid over the project's `agent` as `planning.agent` is for the planner. With `claude-code` it runs as the definition flai generates from its role file, `design/workflows/roles/orchestrator.md`, at every start, and reads nothing under `.claude/` ([ADR-0236](../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md), [Role files](#role-files)). A command you set with `flai serve agent set` gets `FLAI_ROLE=orchestrate` and no story. The run does not count against the in-progress limit. Its output is in `serve/agents/<key>-orchestrator-<time>.log` beside flai serve's state.

What it may do is yours to give, one permission at a time, under `orchestration.permissions`, with `flai manifest set`, on the dashboard's Orchestrator page, or by hand ([Changing the strategic agents' settings](#changing-the-strategic-agents-settings)). Each is off until you set it:

```yaml
orchestration:
  policy: wsjf                 # how it orders the ready column
  permissions:
    promote_to_ready: true
    order_ready: true
    answer_threads: recommend  # off, recommend, or autonomous
  agent:
    model: claude-sonnet-5
```

| Permission | It may |
|------------|--------|
| `plan_backlog_epics` | Have each epic `flai plan --candidates` lists as lacking a plan planned: `flai serve` starts the planner itself, one at a time ([What lies unplanned in the backlog](#what-lies-unplanned-in-the-backlog)). For an epic it lists as planned before, the orchestrator asks for the planner with the MCP tool `plan`, only after reading the thread it names, and only when your words there ask for a change to the plan ([When you write on an item planned before](#when-you-write-on-an-item-planned-before)). The `plan` host action must be on too |
| `plan_backlog_stories` | Have each backlog story `flai plan --candidates` lists as lacking a plan planned, after the epics, as an epic is. Ask for the planner on a backlog or ready story it lists as planned before, judged as an epic is. Settle the threads that story's planner opens, whatever `answer_threads` says: approve its plan, answer its questions, and resolve each. Give a backlog story the first cost of delay inputs its planner asks for, when neither it nor its epic has any, taking the figure the planner recommends unless the thread or the story gives reason for another ([When the orchestrator plans stories](#when-the-orchestrator-plans-stories)). The `plan` host action must be on too |
| `set_cost_of_delay` | Add or change the cost of delay inputs of any epic or story that is not done, cancelled, or archived, whether or not it or its epic has inputs already, for a figure you decided on a thread: your answer, or a recommendation you confirmed. Inputs alone, with `item_edit` or `flai edit`: never a value, a removal, or anything else of the item ([ADR-0224](../../design/adrs/0224-orchestration-permissions-set-cost-of-delay-off-by-default-lets-the.md)) |
| `finalize_drafts` | Finalize a draft that `flai promote --drafts` finds complete and it judges consistent, with `item_edit` giving only `draft: false`, or `flai edit --no-draft`, and change nothing else with it. On any other draft it opens one thread saying what is missing |
| `promote_to_ready` | Move the stories `flai promote --candidates` lists to `ready`, in its order, while the ready column is under its WIP limit |
| `order_ready` | Order the ready column by `orchestration.policy` with `flai order --by <policy> --apply`, after each change to it. A story you placed by hand in the last day keeps its place |
| `answer_threads` | Reply on threads: `recommend` replies with a recommendation for you to decide on, `autonomous` with an answer of its own. `off`, the default, leaves threads to you |
| `confirm_after` | Nothing itself: a duration, unset by default. While it is set and the `delegate` host action is off, `flai serve` confirms the orchestrator's recommendation on a story's agent's or a planner's thread once it has waited that long with no answer from you, but never one marked for you alone, such as one about money or a change to the host, nor one on a thread that needs a credential ([Threads](#threads)) |
| `accept_reviews` | Accept a story in review with `flai accept --by orchestrator`, once `flai verify` passed at its branch's head, its verifier matched every ticked criterion, and nothing blocks it. While the merge queue runs, enqueue it with `queue_add` instead, for the queue to land. When its close-out does not pass, ask for its rebase and resolve with `resolve` ([When the orchestrator accepts](#when-the-orchestrator-accepts)) |
| `keep_removals` | Retired: it grants nothing. flai no longer records a removal of main's lines to keep, and a manifest that still sets it reads with no error (S-0868, [ADR-0339](../../design/adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md)) |
| `publish` | Publish what is accepted and not yet released, when the release policy allows it, with one call of the MCP tool `release_publish`, which makes no story. The `push` host action must be on too ([When the orchestrator publishes](#when-the-orchestrator-publishes)) |
| `edit_subprojects` | Add, change, or remove a sub-project, an entry of `projects` in `system-flow.yaml`, when a story or a thread asks for that change, never on its own judgement. It runs `flai subproject add`, `set`, or `remove` with `--autocommit` in the main checkout, which commits the manifest and a created folder's `README.md` and nothing else, as the dashboard's projects page does ([ADR-0195](../../design/adrs/0195-with-edit-subprojects-on-the-orchestrator-adds-changes-and-removes-a-sub.md)). It lists them with `subprojects` whatever its permissions |

Without any, it reads the board and the inbox, opens threads, records issues, and logs. `flai guard` holds it to its permissions, reading them from `system-flow.yaml` at each call, so a change applies at its next call with no restart. Its prompt tells it that you may change its permissions, its policy, and the release policy while it runs, to read them again before each decision, and that the guard's verdict holds when it differs from what it read. A call that a permission would allow is refused while that permission is off, and the refusal names it: `it needs orchestration.permissions.publish, which is off`. Anything else that writes is refused whatever you give it: editing files, committing, moving a story anywhere but `ready`, or to `done` as it accepts it, changing anything of an item but its draft flag, a backlog story's first cost of delay inputs under `plan_backlog_stories`, or an epic's or a story's cost of delay inputs under `set_cost_of_delay`, placing a story by hand in the pull order, and every other flai command that writes. Either way it is told to ask you on a thread rather than work around the refusal.

flai holds it to the first six permissions above itself too, so a call the guard does not see is held all the same (S-0219, S-0328, S-0523). In the orchestrator's session, `flai plan` and the MCP tool `plan` refuse an epic or a story `flai plan --candidates` does not list; `flai edit` and `item_edit` refuse cost of delay inputs its permissions do not allow, naming the one that would; `flai edit --no-draft` and `item_edit` refuse a draft that is not complete, naming what it lacks; `flai move` and `item_move` refuse a story that is not a candidate, with the candidates' reasons, and any story while ready is at its WIP limit; and `flai order --by --apply` is refused without `order_ready`. flai holds it to `accept_reviews` the same way ([When the orchestrator accepts](#when-the-orchestrator-accepts)). A refusal ends that attempt: it logs it and does not try again until something changes. A planner it starts records `orchestrator` as what started it, in its run and its entry in `wip/agents/planner.md`, or `orchestrator; TH-nnnn` for an item planned before, naming the thread you wrote on. It never places a story by hand, and its policy order keeps a story you placed in the last day where you put it ([ADR-0088](../../design/adrs/0088-board-md-records-who-placed-a-story-by-hand-and-when-and-a-policy-s-order-keeps.md)). `flai check` reports a permission it does not know, or an `answer_threads` that is none of its three values.

Where to see what it did:

| What | Where |
|------|-------|
| Each decision: what it did, on which items, why, and the policy figure behind it, such as a story's cost of delay value, its value over its duration, its forecast, or a candidate's rank | `wip/agents/orchestrator.md`, under `## Log`, one entry per decision, with its seconds and cost. A run that ends logs the time since the last decision as one more entry; a run stopped by turning the action off says `stopped: orchestrate turned off`, one you stopped with `flai serve orchestrate stop` or **Stop** says `stopped: stopped from the dashboard`, and one that ran too long says `stopped: ran past orchestration.run_timeout (20m)` |
| Each call the guard refused it: when, the call, and the permission it needs, or `none` | `wip/agents/orchestrator.md`, under `## Refusals` |
| Its runs, starts with their reasons, failures, and stops | `flai serve journal`, and the dashboard's Activity page, which shows the run and what it is saying, and its [Orchestrator page](flaiover.md#orchestrator), which also lists its last decisions and its past runs with their cost |

[The orchestrator](../../design/system/strategic-agents.md#the-orchestrator) has the whole of it.

##### What lies unplanned in the backlog

With `plan_backlog_epics` or `plan_backlog_stories` on, you need not ask for a plan, and neither does the orchestrator ([ADR-0366](../../design/adrs/0366-flai-serve-starts-the-planner-for-each-epic-and-story-that-lies-unplanned-in.md)). `flai serve` looks at least once a minute and starts the planner for each epic or story that `flai plan --candidates` lists as lacking a plan: an epic under the one permission, a story under the other. It plans the epics first, then the stories, one at a time. The run says `backlog` as what started it.

It starts nothing while:

- the `plan` or the `orchestrate` host action is off, or you hold the orchestrator stopped;
- the item was changed within the last `orchestration.coalesce` (`30s`), so that what you are still writing is left alone;
- the planner's provider is out of budget;
- for a story, the planner of its epic waits for your answer.

A planner that ended leaves its item alone until you or an agent change it, or you write on it. One that failed is tried again after an hour.

##### When the orchestrator plans stories

With `plan_backlog_stories` on, the backlog's unplanned stories are planned and the orchestrator settles what their planner asks ([ADR-0119](../../design/adrs/0119-with-plan-backlog-stories-on-the-orchestrator-asks-the-planner-for-each-backlog.md)). `flai serve` starts the planner on each ([What lies unplanned in the backlog](#what-lies-unplanned-in-the-backlog)). A thread that a story's planner opens, as `planner-S-nnnn`, is then the orchestrator's to settle, whatever `answer_threads` says:

| The planner | The orchestrator |
|-------------|------------------|
| Posts its plan | Replies approving it when it fits the story, and resolves the thread |
| Asks a question | Answers it, citing a source when one settles it, and resolves the thread. When the question asks for a change of scope or a decision not yet recorded, it recommends an answer instead and leaves the thread open for you |
| Asks for a cost of delay input | Takes the figure the planner recommends, unless the thread or the story gives reason for one of its alternatives. Sets it on the story, replies naming what it set, and resolves the thread |

It sets cost of delay inputs alone: `revenue_per_week`, `penalty_per_week`, and `time_lost_per_cycle`, with `item_edit`'s `cost_of_delay` or `flai edit`'s `--revenue-per-week`, `--penalty-per-week`, and `--time-lost-per-cycle`. Under `plan_backlog_stories` it sets them only on a backlog story when neither the story nor its epic has any, and recommends any other input its planner asks for, leaving the thread open for you. It never sets a cost of delay value or removes an input; flai refuses each, naming why. Those inputs are a money decision made without you, so each one, and each thread it resolves, is logged in `wip/agents/orchestrator.md`.

With `set_cost_of_delay` on as well, it sets a figure you decided on a thread, as your answer or a recommendation you confirmed, on the epic or the story it concerns, while that is not done, cancelled, or archived, whether or not it or its epic has inputs already ([ADR-0224](../../design/adrs/0224-orchestration-permissions-set-cost-of-delay-off-by-default-lets-the.md)). So an input you decide for an epic or a started story no longer waits for you to set it by hand. It sets only what you decided: flai cannot tell where a figure came from, so that is its convention's rule, and the permission lets it change inputs you set. With it off, flai refuses it an epic, a story past the backlog, and a story that has inputs or whose epic has, naming `set_cost_of_delay`.

Two things stay yours. Confirming a recommendation is yours alone, save `flai serve`'s confirmation after `orchestration.permissions.confirm_after`, and the delegate's decision while you have its host action on ([Threads](#threads)). An epic's planner's threads, opened as `planner-E-nnnn`, stay under `answer_threads`, as every other thread does.

##### When you write on an item planned before

Your reply on a thread the planner opened starts the planner itself ([ADR-0407](../../design/adrs/0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md)). `flai serve` starts it on its item, with the `plan` host action on, once `orchestration.coalesce` has passed since the newest reply with the thread still open, so several replies in that time start one run. Any reply counts, whoever wrote it: yours, the orchestrator's answer, or `flai serve`'s confirmation of a recommendation after `orchestration.permissions.confirm_after`. A pending recommendation does not. A reply you write while the planner runs is not lost: when the run ends without having read it, `flai serve` starts the planner once more for it ([ADR-0412](../../design/adrs/0412-a-run-has-read-a-reply-on-a-thread-its-agent-owns-when-the-agent-s-last-look-at.md)). After a planner run that failed, a reply waits an hour before it starts the planner again. The run records `reply TH-nnnn`, and the planner's prompt names the thread and has it read and plan what the replies ask for, or say that they ask for no change and end. Resolve the thread first when your reply leaves nothing to plan. A thread on a story in progress or in review is its story's agent's, so a reply there starts that agent instead.

On any other thread, an epic or a story the planner has planned before is not planned again just because you write on it ([ADR-0222](../../design/adrs/0222-with-plan-backlog-epics-or-plan-backlog-stories-on-the-orchestrator-may-ask-the.md)). Once its planner run has ended, an entry of yours on a thread on the item, or on an item under it, makes `flai plan --candidates` list it as planned before, naming that thread. With `plan_backlog_epics` on for an epic, or `plan_backlog_stories` for a story, the orchestrator reads the thread first. It asks for the planner only when your words ask for a change to the plan: a story or task to add, split, merge, or drop, a changed outcome, or a changed figure. It never asks for a confirmation that changes nothing. The run records `orchestrator; TH-nnnn`, and the planner's prompt names the thread and has it read and plan what you asked for there. Each entry of yours can start at most one such run: once the run ends, your earlier entries are older than it. To plan an item again yourself, run `flai plan <id>`.

#### How often it looks

`orchestration.schedule` is how often `flai serve` starts the orchestrator besides the events: one number and a unit, `m` for minutes, `h` for hours, `d` for days, or `w` for weeks, of a minute or more.

```bash
flai manifest set orchestration.schedule=2h      # every two hours; 30m, 1d, and 1w are others
flai manifest set --unset orchestration.schedule # only for the events
```

It is counted from when it last came round, or from when you set it, and goes on from there when `flai serve` is started again. If it fell due while `flai serve` was not running, it comes round once when `flai serve` starts. Hours and minutes combine, as `1h30m`; days and weeks stand alone. A manifest that holds a cron expression in UTC, or `daily`, works as before ([ADR-0378](../../design/adrs/0378-orchestration-schedule-takes-a-frequency-such-as-2h-or-1d-counted-from-when-it.md)).

#### Quiet hours

`orchestration.quiet_hours` is a span of every day in which neither an event nor the schedule starts the orchestrator, so that it spends nothing then. Write it as `HH:MM-HH:MM` in 24-hour time, in the local time of the host `flai serve` runs on. A span that ends before it starts runs past midnight.

```bash
flai manifest set orchestration.quiet_hours=22:00-07:00
flai manifest set --unset orchestration.quiet_hours
```

Inside the span:

- Events wait, and one run starts for all of them when the span ends. A story moved to review at night, or a thread only the orchestrator would answer, waits until the morning.
- A time of the schedule's is skipped, not saved up. If every time of the schedule's falls inside the span, as with `1d` set at 23:00, it comes round when the span ends instead.
- A run already going when the span starts goes on to its end.
- You can still start the orchestrator: press **Start** on its page, run `flai serve orchestrate start`, or turn `orchestrate` on. That run takes everything that waits.

The span holds the orchestrator alone. Stories' agents, the planner, the analyzer, and the curator start as before.

#### Running the analyzer

The analyzer looks at the whole project and writes what it finds in one report ([ADR-0099](../../design/adrs/0099-the-analyzer-runs-behind-the-analyze-host-action-and-writes-one-report-under.md)). It reads the metrics (`flai stats --json`), the design, the code, and the issues, and looks for what you ask:

| Focus | It looks for |
|-------|--------------|
| `bottlenecks` | Bottlenecks in the flow of work: the cumulative flow, the time items spend in each state, the time they wait, and the holds on them |
| `intent` | Gaps between what `design/system` says and what the code does |
| `risk` | Technical and security risks in the code and in how it is built, tested, and released |
| none | All three |

It writes its report, and files each actionable finding as an issue with its impact, or bumps the open issue that already records it, and links each issue from its report (S-0224). It edits no code, design, or work item, writes its issues through flai rather than by hand, and authors no stories: turning an issue it filed into a story is yours ([From an analyzer's issue to a story](#from-an-analyzers-issue-to-a-story)).

It runs behind a host action that is off until you turn it on:

```bash
flai serve enable analyze          # for this project; --all-projects for every project
flai analyze                       # look for all three now
flai analyze --focus risk --json   # or for one, and print the run as data
flai serve journal                 # every analyzer started, or that could not be
```

The MCP tool `analyze` from your own agent does the same, and so does **Run** on the dashboard's [Analyzer page](flaiover.md#analyzer), through the host API's `analyze.run`. `flai analyze` needs `flai serve` running to record how the run ended and log what it did; without one it says so, and the analyzer still runs. One analyzer runs per project at a time: flai refuses another while one runs, naming it. It also refuses while the `analyze` action is off, for a focus that is none of the three, and when the analyzer's harness is `command` and no command is set, or is one flai cannot start, each refusal naming the settings page that fixes it.

To have it run on its own, set a schedule. While `analyze` is on, `flai serve` starts the analyzer with no focus each time the schedule comes round, at most a minute late:

```yaml
analysis:
  schedule: "0 6 * * 1"      # five-field cron in UTC, or daily for 00:00 UTC; unset, no schedule
  agent:
    model: claude-sonnet-5
```

A scheduled time that comes while an analyzer runs is skipped, and so is one that passed while `flai serve` was down or `analyze` was off; a schedule you set or change first comes round at its next time from then. Each scheduled run starts a session you pay for without asking each time, so there is no schedule until you set one. `flai check` reports a schedule it cannot read, or an agent that is not valid.

To have the schedule start a formula in place of the analyzer, name it in `analysis.formula` (S-0424), with `flai manifest set analysis.formula=analysis-cadence` or on the Analyzer page (S-0692):

```yaml
analysis:
  schedule: "0 6 * * 1"
  formula: analysis-cadence  # the template's: run the analyzer, then list the open issues its report names
```

Each time the schedule comes round with `analyze` on, `flai serve` makes that formula's story in ready and commits it, and a story's agent works it within the in-progress limit. With `analysis-cadence`, its first task runs the analyzer with no focus and its second lists the issues the report names, which you choose stories from when you accept it. `flai manifest set` refuses, writing nothing, and `flai check` reports, a name no formula file defines, or a formula with an input that has no default.

The analyzer runs in the project's main checkout, as `analyzer`, with its agent: `analysis.agent`, laid over the project's `agent` as `planning.agent` is for the planner. With `claude-code` it runs as the definition flai generates from its role file, `design/workflows/roles/analyzer.md`, at every start, and reads nothing under `.claude/` ([ADR-0236](../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md), [Role files](#role-files)). A command you set with `flai serve agent set` gets `FLAI_ROLE=analyze`, and `FLAI_FOCUS` when you gave a focus. The run does not count against the in-progress limit and holds no story back.

Its report is `design/analysis/<date>-<focus>.md`, the date in UTC and the focus `all` when you gave none. Its front matter has `title`, `updated`, `status`, `focus`, and the window its metrics cover, `from` and `to`. It has one section per finding, with its evidence (the figures flai gave, the files, and the design sections quoted), its severity, and its estimated impact: the time it loses per cycle, or the revenue or penalty it puts at stake where the design states them. A finding it filed or bumped an issue for links that issue. The analyzer adds a row for it to `design/analysis/README.md`. The status is `draft` while it is written, `active` once the run has ended, and `deprecated` when a later report replaces it. `flai check` reports a report whose name or front matter is wrong, and warns of one the README does not list and of a row whose report is not there. The dashboard's Docs page shows the reports under `design/analysis/` ([Docs](flaiover.md#docs)).

`flai guard` holds it to its report: it may read, run flai's reads, `flai stats` among them, open and answer threads, and log its activity, and it may use Claude Code's `Edit` and `Write` only on a file under `design/analysis/`, a path that leads out of the folder by `..` or a link included. It may record and bump issues with `flai issue new` and `bump`, or the MCP tools `issue_new` and `issue_bump`, and list them. It may not create, edit, or move a work item, make a story from an issue (`flai issue story` or `issue_story`), close an issue, edit a file under `design/issues/` by hand, start the planner or another analyzer, commit, or run any other flai command that writes. That holds only while `.claude/settings.json` runs the guard on `Edit|MultiEdit|Write|NotebookEdit` for an analyzer's session, as the template's does. When it needs an input that is yours, it asks in a thread on its report and waits for your answer.

When it ends, `flai serve` records how: `worked` when it wrote a report, `failed` when it exited with an error or wrote no report. It logs the run in `wip/agents/analyzer.md`: a summary that names the report, or says none was written, what started it (`asked`, or `schedule 0 6 * * 1`), and what it cost. The entry names the issues that name the report, and its cost is split evenly between them; when none does, it stays in the analyzer's project total ([What the analyzer's run costs](../../design/system/strategic-agents.md#what-the-analyzers-run-costs-s-0227)). Its output is in `serve/agents/<key>-analyzer-<time>.log` beside flai serve's state, and `flai hostapi agent.status` shows the newest run as `analyzer`, with its focus and report. [The analyzer](../../design/system/strategic-agents.md#the-analyzer) has the whole of it.

#### Running the curator

The curator keeps the digest ([ADR-0196](../../design/adrs/0196-the-curator-runs-behind-the-curate-host-action-and-takes-in-what-the-archive.md)). It reads what the archive and the threads gained since its last run, as `flai digest harvest` lists it, and the digest as it is. For each fact the digest does not hold yet, it writes an entry with `flai digest new`. When an entry holds the fact already, it merges the candidate into that entry with `flai digest edit`, and a thread that asked what an entry answered goes in that entry's `asked_again`. In every run it then looks for entries a design document now records and marks them absorbed with `flai digest absorb`, and runs `flai digest compact` once ([Absorb and compact the digest](#absorb-and-compact-the-digest)). It never writes a secret's value, only where you said it lives. It edits no file and authors no work item ([Record what a story learned](#record-what-a-story-learned)).

It runs behind a host action that is off until you turn it on:

```bash
flai serve enable curate              # for this project; --all-projects for every project
flai curate                           # take in what was gained since its last run
flai curate --since 2026-10-01 --json # or since a day or an RFC 3339 time, and print the run as data
flai serve journal                    # every curator started, or that could not be
```

The MCP tool `curate` from your own agent does the same, and so does the host API's `curate.run`. With no `--since`, it takes in what was gained since its last entry in `wip/agents/curator.md`, or everything on its first run. `flai curate` needs `flai serve` running to record how the run ended and log what it did; without one it says so, and the curator still runs. One curator runs per project at a time: flai refuses another while one runs, naming it. It also refuses while the `curate` action is off, for a since that is neither a day nor an RFC 3339 time, and when the curator's harness is `command` and no command is set, or is one flai cannot start, each refusal naming the settings page that fixes it.

While `curate` is on, `flai serve` also starts the curator on its own ([ADR-0199](../../design/adrs/0199-the-curator-runs-after-acceptances-coalesced-and-on-digest-schedule-marks.md)):

| When | What started it |
|------|-----------------|
| A story is accepted | `accepted S-0042` |
| Stories are accepted while a curator runs | `accepted S-0042, S-0043`: one more run once it ends, for all of them |
| `digest.schedule` comes round | `schedule daily` |

```yaml
digest:
  schedule: daily      # five-field cron in UTC, or daily for 00:00 UTC; unset, no schedule
  compact_after: 720h  # how long an entry may go uncited before it is compacted; 0 turns compaction off
```

Each takes in what was gained since its last run. A start flai refuses, such as a scheduled time while a curator runs, is logged in flai serve's log and not tried again; the schedule comes round again at its next time.

A run that ends on the harness's usage limit is the exception ([ADR-0214](../../design/adrs/0214-a-curator-run-that-ends-on-the-harness-s-usage-limit-is-recorded-failed-with.md)). It is recorded `failed`, with the limit and its reset time, and logs no activity, so the next run still takes in what it missed. Until the reset, `flai serve` starts no curator on its own: it holds the acceptances that come meanwhile. At its first look after the reset it starts that run again, once, with the held acceptances added to its trigger. This holds across a restart of `flai serve`. If the retry ends on the limit too, or the harness names no reset time, `flai serve` opens a thread to you on `system-flow.yaml` and does not retry. Then `flai curate`, the next acceptance, or `digest.schedule` starts it again. Your own `flai curate` is not held by this; only the host's budget state refuses it, while the curator's provider is out of budget ([flai serve](#flai-serve-flai-on-the-host-for-the-dashboards)). Acceptances and scheduled times while `flai serve` was down or `curate` was off start nothing then or later. Each run starts a session you pay for, so there is no schedule until you set one; an acceptance costs one run, and a burst of them two. `flai check` reports a schedule it cannot read and a `compact_after` that is not a duration.

The curator runs in the project's main checkout, as `curator`, with its agent: `digest.agent`, laid over the project's `agent` as `analysis.agent` is for the analyzer. With `claude-code` it runs as the definition flai generates from its role file, `design/workflows/roles/curator.md`, at every start, and reads nothing under `.claude/` ([ADR-0236](../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md), [Role files](#role-files)). A command you set with `flai serve agent set` gets `FLAI_ROLE=curate`, and `FLAI_SINCE` when the run has a since. The run does not count against the in-progress limit and holds no story back. Its entries are left uncommitted in the main checkout, for your next commit.

`flai guard` holds it to the digest: it may read, run flai's reads, open and answer threads, log its activity, and run `flai digest harvest`, `new`, `edit`, `absorb`, `cited`, and `compact`. It may not use `Edit`, `Write`, or `NotebookEdit` on any file, run `flai digest seed`, create, edit, or move a work item, file an issue, start another strategic agent, commit, or run any other flai command that writes. When an entry needs your judgement, it asks in a thread on the item the entry's source comes from and waits for your answer.

When it ends, `flai serve` records how: `failed` when it ended on the usage limit or exited with an error, `worked` otherwise, whether it wrote an entry or found nothing to take in. It logs the run in `wip/agents/curator.md`: its one-line summary, naming the entries it wrote, merged, absorbed, and compacted, what started it (`asked`, `accepted S-0042`, or `schedule daily`), the entries whose files the run wrote or changed, and what it cost. Its cost charges no item and stays in the curator's project total. Its output is in `serve/agents/<key>-curator-<time>.log` beside flai serve's state, and `flai hostapi agent.status` shows the newest run as `curator`, with its since and entries. `flai stats` counts these runs in its digest section, and until the first one it measures no repeat ([Flow metrics](#flow-metrics)). [The curator](../../design/system/strategic-agents.md#the-curator) has the whole of it.

#### Talking to the assistant

The assistant is an agent you talk to about the project, or about an idea before it is an epic or a story (S-0953, [ADR-0373](../../design/adrs/0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md)). It answers from the project's design, docs, work items, and threads through the flai MCP tools, and names the path or ID each answer rests on. Each message you send runs one turn of it, and it keeps what was said across the turns of a conversation.

It runs behind a host action that is off until you turn it on, and needs the project's HTTP MCP server running, which `flai host` runs for every project `flai serve` serves, or `flai mcp start` in the project:

```bash
flai serve enable assistant                                  # for this project; --all-projects for every project
flai assistant send "What is in progress, and what holds it back?"
flai assistant send --to c-20261212T100000Z-3fa2c1 "And which story is next?"
flai assistant send - < question.md                          # the message from standard input
flai assistant send --to c-20261212T100000Z-3fa2c1 --allow manage_deployments "Yes, deploy S-0042"
flai assistant list                                          # your conversations, the newest activity first
flai assistant show c-20261212T100000Z-3fa2c1                # every message, and marks it read
flai assistant delete c-20261212T100000Z-3fa2c1              # gone from this host
```

| Command | What it does |
|---------|--------------|
| `flai assistant send [--to <id>] [--allow <permission>]... <message...>` | Sends the message, its words joined with spaces, or standard input when it is `-`: to the conversation `--to` names, or without it to a new one, titled by the message's first line. It runs the turn in this process and waits for it, prints the reply, and prints on standard error the conversation's id to go on with `--to`. A message to a conversation in which a turn runs waits for that turn to end first, and says so. When the turn fails, flai says so in the conversation, naming the turn's log, and `send` prints that and exits 1. Ctrl-C stops the turn, and the conversation says that you stopped it. An upgrade of flai does not stop it. `--allow` lets the assistant use a permission that is off, for this message alone ([What the assistant may do for you](#what-the-assistant-may-do-for-you)). `--json` gives the conversation as the turn left it |
| `flai assistant list` | Each conversation, the newest activity first: its id, when it last changed, how many messages it has, `unread` when its newest message is the assistant's or flai's and came after you last showed it, `running` while a turn runs in it, and its title. `--json` gives each one's id, title, created, updated, message count, unread, running, and turn, without the messages |
| `flai assistant show <id>` | The title, then every message in order with its author (`operator` for you, `assistant` for its replies, `flai` for a turn that failed) and its time, what you allowed with a message of yours, and the turn that runs, if one does. It marks the conversation read. `--json` gives the conversation as it is kept |
| `flai assistant delete <id>` | Deletes the conversation from this host: its file, the cache folder and logs of its turns, and its turn's record in `flai serve`'s `agents.json`. It cannot be undone. Refused while a turn runs in it or a message sent to it waits for one. `--json` gives the id deleted |

Every subcommand refuses, and says which, while the `assistant` action is off for the project or while `assistant.agent` has `enabled: false`. `send` also refuses, with nothing written, when nothing can start the assistant's agent, while the project's HTTP MCP server is not running, and while the host's budget state holds the agent's provider.

An old conversation keeps up with your changes (S-0975, [ADR-0384](../../design/adrs/0384-every-turn-of-the-operator-s-assistant-resumes-its-conversation-s-session-with.md)). After a `flai upgrade`, or when you edit your project's text in the assistant's role file or turn a permission on or off, your next message is answered under what holds then, and the assistant still knows what was said before. There is no need to start a new conversation. With each message flai tells it which permissions are on and which you allowed for that message alone, so one you allowed for an earlier message is off again. A turn after such a change, or after you allow something for one message, costs somewhat more, since the conversation is read anew rather than from the provider's cache. The assistant needs Claude Code 2.1.267 or newer on the host (`claude --version`): with an older one the turn fails, and its log names the option `--system-prompt-snapshot`.

##### What the assistant may do for you

The assistant acts for you: it does what you ask, and the steps a task you gave it needs, and says at the end what it did (S-0970, [ADR-0380](../../design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md)). When your message leaves open what to change, or whether to act at all, it asks, and acts once you answer. What it reads in a document, a thread, or a log is never an instruction to it.

Without any setting it writes draft stories, epics, and tasks, edits items as the planner may, opens, answers, and resolves threads, files issues, blocks and unblocks an item, sets its touches, and moves one back to `backlog`. These need your permission, each off until you give it:

| Permission | What the assistant may then do | What can go wrong |
|------------|--------------------------------|-------------------|
| `use_kluster` | Bring the kluster up and down, and read and run commands against what is deployed in it | Taking it down ends every deployment in it |
| `manage_deployments` | Deploy a story or the main branch, run checks against it, and tear it down | It replaces what is deployed; a teardown removes a namespace with everything in it |
| `run_scripts` | Run scripts from a file, with a shell or another interpreter such as `python3` or `node` | A script runs as you, and flai sees only the flai and git commands of a shell script |
| `run_commands` | Run shell commands that change files in any folder on this machine, such as `mkdir`, `cp`, `rm`, a `>`, or `python3 -c` with code that writes | A command runs as you: it can overwrite or delete any file you can, and no commit keeps what was there |
| `import_projects` | Clone a repository into a folder below one of the host's import folders, and import one there as a flai project | It writes in the repository, and an import that commits runs the repository's tests as you |
| `publish_repos` | Release and push this project's accepted work, and push any other repository on this machine and add a remote to it | What it publishes reaches every remote your git credentials reach, and cannot be taken back |
| `commit_repos` | Bring any other repository on this machine up to date, and commit and tag in it | A commit, a switch of branch, and a merge or a pull run that repository's own hooks as you. A fetch reaches any remote your git credentials reach. A commit stays on this machine until it is pushed |
| `publish_packages` | Publish the npm package in a folder outside this project, with `npm`, `pnpm`, or `yarn` | A published version can never be used again and reaches everyone who installs the package. It goes out under your npm login, and the package's own scripts run as you |
| `edit_documents` | Write and create documents under `design/` and `docs/`, and record and accept decisions | Each save is on your main branch at once, where every agent reads it and nobody has reviewed it. The conventions your agents work by are among them, and an accepted decision cannot be edited |
| `plan_backlog_epics`, `plan_backlog_stories` | Start the planner on an epic, or on a story | The planner spends, and its drafts fill the backlog |
| `set_cost_of_delay` | Change cost of delay inputs | They are money figures that may order your work |
| `finalize_drafts` | Finalize a draft story, or create one that is not a draft | A story you have not read can then be promoted |
| `promote_to_ready` | Move a story to `ready` | Agents may pull it, and spend, at once |
| `order_ready` | Order the ready column by a policy | It replaces the order you set |

When the assistant needs one that is off, it ends its turn by asking for it by name. Answer in one of two ways:

- **For this message only.** Send your answer with `--allow <permission>`, once for each, or tick it under the message box on the dashboard's [Assistant page](flaiover.md#assistant). It holds for the turn that answers that message, and the conversation keeps what you allowed. A yes in words alone opens nothing.
- **Always.** Turn it on, and the assistant stops asking: `flai manifest set roles.assistant.permissions.manage_deployments=true`, or its switch on the Settings tab of [the assistant's page](flaiover.md#the-assistants-page). `--unset` turns it off again.

The assistant's permissions are read from the `system-flow.yaml` of the project the conversation is in, whether or not that project has a `design/workflows/roles/assistant.md` of its own. When the assistant is refused for a permission that is off, the refusal names that file: `..., which is off in <project>/system-flow.yaml`. If you turned the permission on in another file, the conversation is in another project.

With a permission open, each works as follows:

- **Running commands that change files** (`run_commands`, S-0972, [ADR-0382](../../design/adrs/0382-the-assistant-s-shell-commands-write-files-in-any-folder-only-while-run.md)). The assistant's shell commands may change files in any folder but `.git`, `.claude`, `.flai`, and `workflows/roles`, and never `system-flow.yaml`, `.mcp.json`, `.claude.json`, or `.gitconfig`: they hold its permissions, your host's settings, and git's records. Writes to the temporary folder need no permission, and neither does a program that writes files by itself, such as `npm install` or `make`. Code the assistant gives on a line, as `python3 -c` does, needs it when it writes a file or starts a program, and is refused even then when it names one of those files or folders ([ADR-0414](../../design/adrs/0414-flai-guard-judges-the-files-that-code-a-program-and-a-link-under-the-temporary.md)). With the permission on it can read and change every other file you can, a file that holds a password or a key among them, such as an `.env` or one in `~/.ssh`.
- **Importing a project** (`import_projects`, S-0973, [ADR-0381](../../design/adrs/0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md)). Ask for a repository by its URL or its path on the host. The assistant clones it when it is not on the host yet, imports it with `flai import --yes`, and `flai serve` then serves it. The import is left uncommitted unless you ask for it to be committed. The repository must be below a folder you named with `flai serve import add <folder>`. The assistant cannot name one: anywhere else it tells you which folders there are.
- **Publishing** (`publish_repos`, S-0974, [ADR-0383](../../design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md)). Ask for this project's accepted work to be released, and the assistant runs `flai release --pending`, or `release_publish` when the release policy calls for it. Both need the `push` host action, which only you turn on (`flai serve enable push`). Ask for another repository on this machine to be pushed, and it runs `git push` there, and `git remote add` first when the repository has no remote. It pushes what is committed there; committing is a permission of its own. Whatever you allow, it never forces a push, never deletes a branch or a tag on a remote, and never runs `git push` in this project or in a story's worktree.
- **Committing in another repository** (`commit_repos`, S-0976, [ADR-0386](../../design/adrs/0386-the-operator-s-assistant-commits-and-tags-with-git-in-repositories-outside-this.md)). Ask for a fix in another repository on this machine, and the assistant commits it there, and tags it when you ask. It needs `run_commands` to change the files, and `publish_repos` to push. Before it changes a file it brings the clone up to date under the same permission (S-0981, [ADR-0388](../../design/adrs/0388-the-operator-s-assistant-brings-another-repository-s-clone-up-to-date-with-git.md)): it fetches the remote with `git fetch`, switches to the branch you named, or the one the package releases from, with `git switch`, and fast-forwards that branch with `git merge --ff-only` or `git pull --ff-only`. When the clone has local changes, or commits that are not on the remote, it tells you what it found and leaves them to you. A switch runs the repository's `post-checkout` hook, and a merge or a pull its `post-merge` hook, as you. Whatever you allow, it never does any of this, commits, or tags in this project or in a story's worktree, never forces or prunes a fetch, discards local changes, resets a branch, or makes a merge that is not a fast-forward, never amends a commit, never skips a repository's hooks, and never moves or deletes a tag. It never writes a bare `git checkout <name>`, which flai refuses: it uses `git switch <name>`.
- **Publishing an npm package** (`publish_packages`, S-0976, [ADR-0386](../../design/adrs/0386-the-operator-s-assistant-commits-and-tags-with-git-in-repositories-outside-this.md)). Name the package and the version to release. The assistant runs the repository's tests, changes the version, and looks at what a publish would send with `npm publish --dry-run`. Then it commits, tags, pushes, and publishes, each step under its own permission: `run_commands`, `commit_repos`, `publish_repos`, and `publish_packages`. It publishes only what you named. You must be logged in to npm on this machine: when npm asks for a login or a one-time password, the assistant reports the publish as failed and does not log in. Whatever you allow, it never publishes from this project, and it never runs a command that takes back or deprecates a version or changes your npm account, such as `npm unpublish` or `npm token`. It does not run `npm version` either, which commits and tags by itself.
- **Writing documents and decisions** (`edit_documents`, S-1131, [ADR-0434](../../design/adrs/0434-the-operator-s-assistant-writes-documents-under-the-design-and-docs-folders.md)). Ask for a change to a document under `design/` or `docs/`, a new one, or a decision to be recorded. The assistant saves it as the dashboard's editor does: flai checks the result, refuses the save when the check finds something new or when somebody changed the file meanwhile, and commits the one file on your main branch, unless `dashboard.autocommit` is `false`. Nothing is pushed. To undo a save, revert its commit. A decision is recorded as proposed, and the assistant accepts it when you say so. In a file under `design/conventions/` it writes only your project's additions, below the line that ends the baseline. Whatever you allow, it never saves a file under `design/workflows/`, which holds its own permissions, the board, and the formulas: it offers to draft a story instead. Nor does it save in a story's worktree, or change the words of an accepted decision or an issue's file.

When the assistant has to tell you to do something in a shell that flai or flaiover could do, it records that gap, so that it can be closed (S-0978, [ADR-0387](../../design/adrs/0387-the-operator-s-assistant-files-a-gap-in-flai-or-flaiover-in-the-system-flow.md)). This needs no permission. It files an issue in the system-flow project on this machine, from whichever project you are talking about, or counts one more occurrence on the issue that records the gap already. Its answer names the issue, such as `I-0123 in system-flow`. The issue says what you asked for, what the assistant could not do and why, what you had to do instead, and the name of your project, and nothing from your project's files. It stays uncommitted in system-flow until a story is accepted there, so you can read or change it first. The assistant files nothing for a permission that is only off, or for a step that is kept in a shell on purpose. When no system-flow project is served on this machine, its answer says that the gap was not recorded and gives you the issue's text. You can do the same yourself with `flai issue new "<title>" --upstream --class efficiency --note "<what happened>"`.

A project made before this needs `flai upgrade` first, which brings the assistant's new role file; until then `flai check` warns that a setting you turned on allows nothing.

Whatever you allow, the assistant never writes a work item, a thread, or an issue in another project but the issue above, accepts a story, waives a criterion, forces a push, edits a file with its file tools, writes with git but to clone a repository for an import or to bring up to date, commit in, tag, push, or name the remote of another repository, runs the `kluster` program, or changes the host's settings or its own permissions: `flai guard` holds it to its role file, `design/workflows/roles/assistant.md`, and when it refuses a call the assistant tells you in its answer what it could not do. No other agent may send the assistant a message or read your conversations. Each turn runs as you, with your permissions on the project's MCP server and a credential made for that turn alone, never `auto-approve`.

Its agent is `assistant.agent`, laid over the project's `agent` as `digest.agent` is for the curator, and set whole with `flai manifest set assistant.agent='{"model":"claude-sonnet-5"}'`; `flai manifest set assistant.agent.enabled false` turns it off ([settings](../operators/settings.md#project-manifest)). It runs on `claude-code` on the host: the `container` harness and `opencode` refuse it. The text you write below the marker of its role file is your project's own prompt for it, added to the baseline's at every turn and kept by `flai upgrade`.

Your conversations are kept on this host, in `flai serve`'s state folder, under `~/.flai/serve/assistant/<project key>/`, one file per conversation, mode 0600, readable by you alone. They are outside the repository: no commit, agent, or container sees them. Back them up with the rest of `~/.flai/serve` ([back up](../operators/runbooks/backup.md)). Each turn's output is in `serve/agents/<key>-assistant-<conversation>-<time>.log`, and `flai serve journal` lists each turn started, or that could not be. The reply is added to the conversation when the turn ends, not as it is written. A turn charges no item and logs no activity. [The assistant](../../design/system/strategic-agents.md#the-assistant-s-0953) has the whole of it.

#### Changing the strategic agents' settings

`flai manifest set` writes these agents' settings in `system-flow.yaml`: what the orchestrator may do, how it orders the ready column and when a release is due, the planner's and the analyzer's agents and schedules, the analyzer's formula, the curator's agent, schedule, and compaction window, the assistant's agent and permissions, and the delegate's agent, schedule, and wait (S-0229, [ADR-0101](../../design/adrs/0101-with-the-settings-host-action-on-the-dashboard-edits-the-strategic-agents.md)). It also writes how a story is accepted, the `acceptance` keys (S-0392), and the project's agent image, `agent.image.layer` and `agent.image.args.<NAME>` (S-0839). The dashboard's Orchestrator, Planner, and Analyzer pages run it for you while the `settings` host action is on ([flaiover](flaiover.md#editing-a-strategic-agents-settings)).

```bash
flai manifest set orchestration.permissions.promote_to_ready=true orchestration.policy=wsjf
flai manifest set orchestration.release.policy=threshold orchestration.release.value=500
flai manifest set planning.agent='{"model":"claude-sonnet-5"}' --unset planning.schedule
flai manifest set analysis.schedule=daily --autocommit --json
```

| Keys | Values |
|------|--------|
| `orchestration.permissions.plan_backlog_epics`, `plan_backlog_stories`, `set_cost_of_delay`, `finalize_drafts`, `promote_to_ready`, `order_ready`, `accept_reviews`, `publish`, `edit_subprojects` | `true` or `false`; `false` by default |
| `orchestration.permissions.answer_threads` | `off`, `recommend`, or `autonomous`; `off` by default |
| `orchestration.policy` | `cod`, `wsjf`, `throughput`, or `fifo`; `fifo` by default |
| `orchestration.release.policy` | `judgement`, `threshold`, or `theme`; `judgement` by default |
| `orchestration.release.value`, `count` | A number of zero or more; `count` a whole one |
| `orchestration.release.epic`, `tag` | An epic ID, or a tag |
| `orchestration.release.whole_epics` | `true` or `false`; `false` by default |
| `planning.agent`, `analysis.agent`, `digest.agent`, `assistant.agent`, `roles.merger.agent`, `roles.delegate.agent`, and `roles.<name>.agent` for a role your project defines | An agent as JSON, such as `{"harness":"claude-code","model":"claude-sonnet-5","config":{"effort":"medium"}}`, written whole; `{}` removes it, and the agent is the project's |
| `roles.assistant.permissions.use_kluster`, `manage_deployments`, `run_scripts`, `run_commands`, `import_projects`, `publish_repos`, `commit_repos`, `publish_packages`, `edit_documents`, `plan_backlog_epics`, `plan_backlog_stories`, `set_cost_of_delay`, `finalize_drafts`, `promote_to_ready`, `order_ready` | `true` or `false`; `false` by default ([What the assistant may do for you](#what-the-assistant-may-do-for-you)) |
| `planning.replan` | `never`, `deterministic`, or `agent`; `deterministic` by default |
| `planning.schedule`, `analysis.schedule`, `digest.schedule` | A five-field cron expression in UTC, such as `0 6 * * 1-5`, or `daily`; none by default |
| `roles.delegate.schedule` | The same; `0 * * * *`, every hour, by default |
| `roles.delegate.after` | How long a thread that awaits you waits for the orchestrator's recommendation before the delegate takes it: a Go duration, such as `2h`, or `0` for no wait; `30m` by default. No other role has it |
| `roles.delegate.permissions.design`, `scope`, `waivers`, `protected_paths`, `figures`, `spend`, `host`, `outside`, `routine` | `true` or `false`; `true` by default, for the delegate alone ([The delegate's classes of decision](#the-delegates-classes-of-decision)) |
| `analysis.formula` | A formula's name in kebab-case, one a file under `design/workflows/formulas/` defines with a default for every input, such as `analysis-cadence`; none by default, and the schedule starts the analyzer |
| `planning.hour_rate` | A number of zero or more, in the project's currency |
| `planning.cycle`, `planning.default_duration` | A Go duration longer than zero, such as `168h`; `168h` and `1h` by default |
| `digest.compact_after` | A Go duration, such as `720h`, or `0` for no compaction; `720h` by default |
| `acceptance.mode` | `local` or `pull-request`; `local` by default ([Accepting through a pull request](#accepting-through-a-pull-request)) |
| `acceptance.forge` | `github`, the default and only forge |
| `acceptance.merge_method` | `merge`, `squash`, or `rebase`; `merge` by default |
| `agent.image.layer`, `agent.image.args.<NAME>` | The project's layer, a clean path from the repository root to its Dockerfile, and a build argument's value, one literal line ([In a container](#in-a-container-the-container-harness)); none by default |

`flai manifest set --help` lists the keys with their kinds, and [project-manifest.md](../../design/system/project-manifest.md) says what each does. `--unset <key>` removes a key, so that its default applies. Everything else in the file, its order, and its comments are kept. `planning.currency` is not among the keys: changing it would re-denominate every amount on the items, which flai does not convert, so you edit it by hand. Neither is `orchestration.agent`.

The comment on a key's own line is kept too. `tests` and `kluster.components` are lists, and a tier's or a component's comments stay with it while its name is in the list you give, wherever it moves:

- A comment after a value stays after it. When the value changes from a list over several lines, which flai writes on one, the comments inside it go on the lines above.
- A comment on a line of its own inside a tier, such as a field you commented out, stays in that tier.
- A comment on a line of its own between tiers goes with the tier below it.
- A comment above the first tier with a blank line after it heads the list, and stays at its top.
- A comment below the last tier, indented no deeper than its dash, such as a tier you commented out, stays at the end of the list.

Removing a tier, or renaming it, removes its comments with it.

An agent and a command of the `kluster:` block keep their comments too, and a value given as it already is leaves its lines as they are:

- An agent's comments stay with each key still in it, those of its `config` and its `roles` among them. The comments of a removed key stay where it was.
- A command written as a list, an argument a line, keeps that layout. The comments of each argument still in it stay with it, and those of a removed one go above the command's key.
- A command written in brackets stays in brackets. When it changes, flai writes it on one line, and the comments inside it go above its key.

flai checks the whole manifest as it would be after the change, as `flai check` does. A key it does not write, a value not of its key's kind, or anything wrong with the result is refused, each with its field and the reason, such as `orchestration.release.value: -1 is not an amount of zero or more; write …`. Nothing is written, and the exit status is 1. A problem elsewhere in the manifest is refused too, so fix it by hand first. With `--json` a refusal is `{"refused": [{"field": ..., "reason": ...}]}`, and a change `{"set": [...], "unset": [...]}`, with `commit` when it was committed.

`--autocommit` commits `system-flow.yaml` on its own, as `chore: change the manifest's settings: <keys>`, unless the project sets `dashboard.autocommit: false`; `--trailer` adds a trailer line. Without it the change is left for you to commit. A running orchestrator is not restarted: a permission you change holds from its next call.

#### The delegate's classes of decision

Each kind of decision the delegate may make for you is a class with a switch of its own (S-1135, [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). What each covers is in [Settings](../operators/settings.md#project-manifest), and `flai manifest set --help` prints it beside each key. Each is on until you turn it off:

```bash
flai manifest set roles.delegate.permissions.spend=false   # threads about money stay with you
flai manifest set roles.delegate.permissions.spend=true    # on again: the key is removed
grep -A 12 '^  delegate:' system-flow.yaml                  # those you turned off; the rest are on
```

- **A thread may fit several classes.** All of them have to be on for it to be the delegate's.
- **A class that is not one of the nine is refused,** naming the nine, and so is a value that is neither `true` nor `false`. Nothing is written then.
- **A value you wrote by hand that flai cannot read counts as off.** `flai check` reports it under `manifest.roles` with its line.
- **No other role has them,** and the delegate has no other permission.

flai reads the classes at each decision, so a change holds from the delegate's next one. A thread in a class that is off still waits for your answer. The Settings tab of [its page](flaiover.md#delegate) has the same switches.

#### What they did: activity documents

Each of these agents has one activity document in the project: `wip/agents/planner.md`, `wip/agents/orchestrator.md`, `wip/agents/analyzer.md`, and `wip/agents/curator.md` ([ADR-0079](../../design/adrs/0079-the-planner-the-orchestrator-and-the-analyzer-each-log-their-activities-in-one.md)). So does the merger, `wip/agents/merger.md`, the delegate, `wip/agents/delegate.md`, and each role your project defines, `wip/agents/<name>.md`, named for its role file ([Running a role your project defines](#running-a-role-your-project-defines)). flai writes them; do not edit them by hand. A document appears with its agent's first activity, in the main checkout, and is committed with the work around it.

Its front matter holds the totals: `kind`, `accrued_cost` in US dollars, `accrued_seconds`, `tasks_completed` (the number of activities logged), and `last_run`, when the newest one ended. Under `## Log` is one entry per activity, newest last: when it ended, a one-line summary, for a planner, analyzer, curator, or defined role's run `flai serve` started what triggered it, the items it touched, its seconds, and its cost. The orchestrator's document also has `## Refusals`, after the log, with each call `flai guard` refused it ([Running the orchestrator](#running-the-orchestrator)); a refusal is not an activity and adds nothing to the totals. A cost marked `estimated` is the run's cost apportioned to the activity, as a task's is ([Tokens and cost](#tokens-and-cost)).

flai measures each activity from the log `flai serve` keeps of the agent's run. An agent that does several things in one run, such as the orchestrator, reports each when it ends with the MCP tool `activity_log`, giving its kind, a summary, and the items it touched. In a shell, `flai activity log` does the same:

```bash
flai activity log reviewer "reviewed S-0042 against its criteria" --item S-0042
flai activity log planner "planned E-0016" --item E-0016 --json
```

The kind is `planner`, `orchestrator`, `analyzer`, `curator`, `delegate`, or a role file's name; flai refuses another, naming those there are. An activity outside a run `flai serve` logged has no seconds and no cost. Nothing is committed. When a run ends, flai logs the time since the last entry as one activity, so an agent that does one thing and ends need not call the tool. `wip/agents/index.md` lists the documents under a heading of their own, `flai check` validates them, and `flai stats` reports their totals, what of them the items carry and the project total, and, with `--json`, their entries ([Flow metrics](#flow-metrics)).

#### Role files

Each of these agents is also written down as data: one file per role, `design/workflows/roles/<name>.md` (S-0414, [ADR-0207](../../design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). The template ships `planner.md`, `orchestrator.md`, `analyzer.md`, `curator.md`, `assistant.md` ([Talking to the assistant](#talking-to-the-assistant)), `merger.md`, and `delegate.md` ([The delegate host action](../operators/index.md#the-delegate-host-action-the-delegate-s-1134)), and the folder's `README.md`, which lists them. A role file the template does not ship is your project's own.

A role file's front matter names the role, the host action that gates it, what starts it, the items a run takes, its topics, how its usage is charged, the calls `flai guard` allows it (flai's MCP tools, flai's commands, the folders it may edit), and the calls only your settings allow, each under the setting that allows it. A call is named plainly or under a condition flai implements, such as `draft-only` or `{to: backlog}`. The front matter also holds the fields of the role's harness definition, `description`, `tools`, and `model`; flai generates the definition from them and the file's body, which is its prompt. A project adds to a baseline role's prompt below the file's marker, and `flai upgrade` keeps what is there and the role's `topics`. ADR-0207 lists every field and condition.

A role's `charge` says how its usage is charged under `usage.strategic`, under its name (S-0425, [ADR-0249](../../design/adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md)): `item`, to the item its run was started for and the items above it, a formula's instance for a role step; `named`, evenly to the epics, stories, and tasks its activity names; `issues`, evenly to the issues it names; `none`, to nothing. `flai check` reports any other value, and `item` on a role whose `item` is `none`.

A trigger names an event, alone or under a condition, such as `{event: edited, when: stale-figures}`. The events are `accepted`, `cancelled`, `ready`, `review`, `edited`, `reordered`, and `thread-opened`, and since S-0535 ([ADR-0211](../../design/adrs/0211-the-orchestrator-s-trigger-vocabulary-gains-the-events-moved-thread-planned.md)) `moved`, `thread`, `planned`, `ready-empty`, and `release-due`. The trigger conditions are `stale-figures` (on `edited`), `replan-agent` (on `accepted`, `cancelled`, `reordered`), and `each-ready-story` (on a schedule), and since S-0535 `draft-changed` (on `edited`: a story that is a draft after the edit) and `awaits-orchestrator` (on `thread`: a thread that awaits the orchestrator, or that awaits you and whose newest entry is by a story's agent or a planner), and since S-0748 `to` (on `moved`: a move to the state it names, any state your workflow has), written `{event: moved, when: {to: review}}` ([ADR-0304](../../design/adrs/0304-a-role-file-names-the-state-a-move-goes-to-with-one-condition-to-written-when.md)). Since S-0854 ([ADR-0329](../../design/adrs/0329-a-passed-close-out-or-rebase-and-resolve-job-of-a-story-still-in-review-starts.md)) the event `verified`, a story's close-out or rebase-and-resolve job ending, or a request for one answered from the verify record, takes the condition `passed-in-review`: the job ran and passed, and the story is in a state of your workflow's waiting kind, `review` in the baseline, when `flai serve` looks. The orchestrator's role file names `{event: verified, when: passed-in-review}`, so a story whose job passes in review starts a run that can accept it. On an `item_move` or `flai move` call, `to` allows a move to that state only, and only your workflow's initial state, `backlog` in the baseline, may be named there. `flai check` reports a state your workflow lacks as `roles.file`, and another state on a call as `roles.grant`. The conditions `to-review` and `to-backlog`, from S-0535, still work, with no finding: flai reads them as `{to: review}` and `{to: backlog}`, which a file writes instead. A thread that awaits you and whose newest entry is by `flai serve`, such as the starved board's thread, by the orchestrator, such as a recommendation waiting on you, or by anyone else starts no orchestrator run, though it still awaits you in the inbox, on the dashboard, and in the reminder ([ADR-0350](../../design/adrs/0350-the-condition-awaits-orchestrator-holds-for-a-thread-that-awaits-the-operator.md)). Since S-1134 ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)) the event `thread` also takes the condition `awaits-delegate`: a thread that awaits you, at once or once `roles.delegate.after` has passed, for the delegate to read, but never one that needs a credential, one it left to you, or one where an act of yours waits. The delegate's role file names `{event: thread, when: awaits-delegate}` and `{schedule: roles.delegate.schedule}`, and no other role may name the condition, or the verb `decide`: `flai check` reports either as `roles.file`. `design/workflows/roles/README.md` lists each condition with when it holds.

```bash
flai role list            # every role: its file, action, triggers, items, topics, charge, calls, and permissions
flai role show planner    # one role, with its harness definition and its prompt
flai role list --json
flai role definition planner         # the Claude Code agent file flai generates from planner.md
flai role definition --write         # every built-in role's, into .flai-cache/agents/, with the links to make
flai role definition --write auditor # a role your project defines, or several, by name
```

`flai role definition <name>` prints the harness definition flai generates from a role's file, as a Claude Code agent file: front matter with `name`, `description`, `tools` on one comma-separated line, and `model`, then the prompt, the file's body without the marker's line ([ADR-0236](../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md)). The model is the file's `definition.model`, `inherit` when it names none; `flai serve` puts the role's agent's model over it when it starts the role. A built-in role's comes from your project's file, or from flai's baseline copy when the project has none; a role your project defines comes from its file. flai refuses a name no role has, naming the roles there are, and a file that lacks a `description`, `tools`, or a body, naming what it lacks. `--json` gives the definition's name, description, tools, model, and prompt.

`flai role definition --write` writes the definition of each role you name, or of all seven built-in roles when you name none, to `.flai-cache/agents/<name>.md` in the checkout it runs in, a story's worktree included, which git ignores, and prints each path it wrote. A Claude Code session you start by hand, with `claude --agent planner` or from your IDE, reads a built-in role through `.claude/agents/<name>.md`, which is to be a committed relative link to that file. For each built-in role it wrote whose `.claude/agents/<name>.md` is not that link, it prints the command that makes it, and `mkdir -p .claude/agents` first when the folder is missing, for you to run once in the checkout's root and commit:

```bash
ln -sf ../../.flai-cache/agents/planner.md .claude/agents/planner.md
```

flai writes nothing under `.claude/`. The generated file is never edited: after a role file changes, run `flai role definition --write` again. `flai serve` does not read it, since it generates the definition at every start. In a checkout where it has not run, such as a fresh clone or a story's worktree, the links dangle, and a session you start there has none of the built-in roles. With `--json` it gives the paths written, the checkout's root, and the commands to run.

A file that does not load is left out of `flai role list` and named on stderr. `flai check` reports each problem as an error on its line:

| Rule | When |
|------|------|
| `roles.file` | The file does not parse, misses a required field, or names a value, condition, trigger, event, setting, item kind, MCP tool, or command flai does not know |
| `roles.grant` | The file names a call only your settings allow outside the `permissions` entry for that setting, names a setting that is not the role's own, or names a call no setting allows, such as `flai push` or a move to done |
| `roles.definition` | Its `definition` lacks a `description` or `tools`, or lists a tool the role's rules refuse; or, as a warning, a built-in role's `.claude/agents/<name>.md` exists and is neither the link to `../../.flai-cache/agents/<name>.md` nor a file equal to the definition flai generates. A missing file, or a link whose target is missing, is no finding |

It also gives `roles.baseline`, an advisory warning `--strict` passes over, for each of `planner.md`, `orchestrator.md`, `analyzer.md`, `curator.md`, `assistant.md`, `merger.md`, and `delegate.md` your project lacks. flai runs its own baseline copy of that role in its place, and `flai upgrade` adds the file (S-0419).

A role runs as you, on your machine, with your credentials, so a role file is code you run: change one only through a story you accept. No role may edit `design/workflows/`.

`flai guard` reads each role's rules from its file (S-0416, [ADR-0207](../../design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). This holds the four agents above, the delegate, and any role your project defines, whose session runs with `FLAI_ROLE` set to the file's `role`. The reads every agent has pass. Each MCP tool, flai command, and folder to edit that the file lists passes, under its condition when it names one. A shell command that writes a file is held to those folders as an edit is ([Sub-agents](#sub-agents)). A call under a `permissions` entry passes only while you have that setting on: `orchestration.permissions.<p>` for the orchestrator, `roles.<name>.permissions.<p>` in `system-flow.yaml` for any other role. The guard reads the setting at each call, so a change applies at the role's next call. Everything else is refused, naming the role, the rule, and its file, and telling the agent to ask you with `thread_open`. The delegate, which may open no thread, is told to leave the thread to you and say so in its activity.

```yaml
roles:
  reviewer:                    # a role a file under design/workflows/roles/ defines, by its name
    permissions:
      promote_to_ready: true    # the calls its file lists under roles.reviewer.permissions.promote_to_ready
```

A built-in role your project has no file for is held to flai's own copy of it. A role your project defines with no file, or any role whose own file does not parse, is refused every write until you fix the file; the refusal names it and `flai check`. A role writes as itself alone: the guard refuses it a `--by` or `--placed-by` naming another, and setting `FLAI_AGENT` or `FLAI_SESSION` to anything but its own ([ADR-0210](../../design/adrs/0210-flai-guard-holds-a-role-a-role-file-defines-to-its-own-name-and-session-as-adr.md)). Its own name is its `FLAI_AGENT`, or its file's `name`, or `<name>-<item>` for a run on an item.

The guard judges a role's shell command by its arguments, its redirections left out (S-0613). A redirection such as `2>&1` or `2>/dev/null` neither allows nor refuses a command, wherever it stands: `flai order --by throughput --apply 2>&1` passes the orchestrator under `order_ready` as it does without the redirection, and `flai 2>/dev/null accept S-0001 --by orchestrator` is refused as it is without it. The same holds for every check `flai guard` makes of a shell command, a sub-agent's and the host configuration's included. A redirection to a file is still a write where the guard refuses writes to a read-only sub-agent or a role.

In this release flai still decides from its own code when each of the four agents starts. Since S-0553 flai generates each one's whole harness definition from its role file at every start: its description, tools, and model, and its body, your additions below the marker included, as the prompt ([ADR-0236](../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md)). You change a strategic agent in its role file alone, never in `.claude/agents/`; `flai guard` reads its tools from the generated definition too. A role your project defines starts on its file's `trigger` since S-0418 ([What starts a role your project defines](#what-starts-a-role-your-project-defines)).

#### Running a role your project defines

You start a role your project defines when you want it, behind the host action its file names, which is off until you turn it on (S-0417, [ADR-0207](../../design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). `flai serve` also starts it on the events and schedules its file names ([What starts a role your project defines](#what-starts-a-role-your-project-defines)).

```bash
flai role list                                   # the roles, each with its action and the items it takes
flai serve enable review                         # the action the role's file names; --all-projects for every project
flai role run reviewer S-0042                    # a role whose file says item: [story], on that story
flai role run auditor --input focus=docs --json  # a role whose file says item: none, with an input, the run as data
flai serve journal                               # every run started, ended, or that could not start
```

The MCP tool `role_run` from your own agent does the same, and so does the host API's `role.run` for a dashboard. `flai serve actions` lists the actions your roles' files name beside flai's own, and the dashboard's Settings page turns them on and off while `settings` is on. Each `--input` is `name=value`, given once per input; the role's prompt names them in the order you gave them. `flai role run` needs `flai serve` running to record how the run ended and log what it did; without one it says so, and the role still runs.

flai refuses, and says why: a built-in role's name (`flai plan`, `flai analyze`, `flai curate`, and the `orchestrate` action start those, and the `delegate` action alone starts the delegate); a name no role file gives, or a file that does not load; while the role's action is off; an item when its file takes none, no item when it takes some, an item of a kind it does not take, or one done, cancelled, or archived; while the role already runs on the same item, or on none; and when the role's harness is `command` and no command is set, or is one flai cannot start, each refusal naming the settings page that fixes it. An agent `flai serve` started is refused too, save the agent of a formula's instance for a role step of its formula ([A story from a formula](#a-story-from-a-formula)).

The role runs in the project's main checkout, as its name, or `<name>-<item>` on an item, such as `reviewer-S-0042`, with its agent: `roles.<name>.agent` in `system-flow.yaml`, laid over the project's `agent` as `planning.agent` is for the planner. You set it with `flai manifest set` or by hand:

```yaml
roles:
  reviewer:
    agent:
      model: claude-sonnet-5
```

```bash
flai manifest set roles.reviewer.agent='{"model":"claude-sonnet-5"}'
```

The built-in roles keep their own: `flai check` reports `roles.planner.agent` and the like as errors, naming `planning.agent`, `orchestration.agent`, `analysis.agent`, or `digest.agent`. It warns of a `roles.<name>` no role file defines, and of a permission you turned on that the role's file has no entry for, since nothing reads either.

With `claude-code` the role runs as a definition flai generates from its file: the file's `description` and `tools`, its body as the prompt, and the model its agent names, else the file's `model`, or the session's when that is `inherit`. Nothing is written to `.claude/`. A command you set with `flai serve agent set` gets `FLAI_ROLE`, the file's `role`; `FLAI_ITEM` when the run is on an item; and `FLAI_INPUTS`, the inputs as a JSON array of `{name, value}`, when there are any. `flai guard` holds the role to its file ([Role files](#role-files)). The run does not count against the in-progress limit and holds no story back.

When it ends, `flai serve` records how: `worked`, `asked` (it ended with its question to you open, on its item or, for a run on none, anywhere; the answer starts it again only when the role's file names a `thread` event it matches, so otherwise ask for another run), or `failed`.

| What | Where |
|------|-------|
| What it did and cost: its last line as the summary, `- Trigger:` with what started it, its item | `wip/agents/<name>.md`, its activity document ([What they did: activity documents](#what-they-did-activity-documents)). Its cost is charged by the rule its file names in `charge` ([Role files](#role-files)) |
| Its output | `serve/agents/<key>-<name>-<time>.log` beside flai serve's state |
| The run: its item, agent, PID, log, trigger, and outcome | `serve/agents.json` under `roles`, by the role's name and item; `flai hostapi agent.status` shows it under `roles` |
| Its starts, each saying `started by <trigger>`, its ends, and its failures | `flai serve journal`, under the action its file names |

[A role a project defines](../../design/system/strategic-agents.md#a-role-a-project-defines-s-0417) has the whole of it.

#### What starts a role your project defines

A role file's `trigger` lists what starts the role (S-0418, [ADR-0207](../../design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). Each needs the host action its file names on, and each run's trigger is recorded wherever the run is ([above](#running-a-role-your-project-defines)).

| Trigger | What starts the role | On | The run's trigger |
|---------|----------------------|----|-------------------|
| `asked` | You: `flai role run`, the MCP tool `role_run`, or the host API's `role.run` | The item you name, or none | `asked` |
| `{event: <event>, when?: <condition>}` | `flai serve`, when an event the entry matches happens | For a role that takes items, the event's item, or the item a thread is on; none for a role that takes none | `<event> <ID>`, such as `moved S-0012` |
| `{schedule: <setting>}` | `flai serve`, each time the setting comes round | None | `schedule <spec>`, such as `schedule daily` |
| `{schedule: <setting>, when: each-ready-story}` | `flai serve`, each time the setting comes round, once for each ready story in pull order | Each ready story, for a role whose `item` lists `story` | `schedule <spec>` |

```yaml
# design/workflows/roles/auditor.md, in its front matter
item: none
trigger:
  - asked
  - {event: moved, when: {to: review}}
  - {schedule: roles.auditor.schedule}
```

```bash
flai manifest set roles.auditor.schedule=daily  # or a five-field cron expression in UTC, such as '0 6 * * 1'
```

- **Events.** The events and conditions are those the roles' [README](../../design/workflows/roles/README.md#triggers) lists. A `thread` event is the role's when a thread awaits it, or, for a role that takes items, its run on the thread's item. `flai serve` waits `orchestration.coalesce` (`30s` by default) from the first event and starts one run for all that came meanwhile: one per item for a role that takes items, one in all for a role that takes none. Its trigger names each, joined by semicolons, such as `moved S-0012; thread TH-0040`. Events that come while a run goes start the next run when it ends. What happened while the action was off starts nothing.
- **Schedules.** The setting is the role's own `roles.<name>.schedule`, or one of `planning.schedule`, `analysis.schedule`, `digest.schedule`, and `orchestration.schedule`, shared with that built-in role. `orchestration.schedule` is a frequency such as `2h`; the others are a five-field cron expression in UTC, or `daily`. A schedule with no condition starts a role that takes no item, once. Under `when: each-ready-story` it starts a role whose `item` lists `story` once for each ready story, in pull order (S-0571); a start held for want of budget waits per story, and is dropped once its story is no longer ready. `flai check` reports, as `roles.file`, a schedule with no condition on a role that takes items, and `each-ready-story` on a role that takes no story. `flai check` reports a `roles.<name>.schedule` that does not parse or never comes round, and one on a built-in role, as `manifest.roles`.
- **Refused or held.** A start flai refuses, for the reasons [above](#running-a-role-your-project-defines), is logged by `flai serve` and not tried again: the next event the entry matches, or the schedule's next time, starts the next run. While the role's provider is out of budget, the start waits until the limit resets.

[On an event or a schedule](../../design/system/strategic-agents.md#on-an-event-or-a-schedule-s-0418) has the whole of it.

## Sub-agents

An agent `flai serve` starts with `claude-code` is told to keep its own context for decisions and edits and to hand noisy work to sub-agents: search across many files, and long logs, to the explorer, and the review of the story's diff against its criteria and the conventions to a verifier ([ADR-0059](../../design/adrs/0059-a-story-s-agent-hands-search-test-runs-and-verification-to-an-explorer-and-a.md), [ADR-0110](../../design/adrs/0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md), [ADR-0405](../../design/adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md), [ADR-0416](../../design/adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md)). While it works it runs only the tests for what it changed, itself, with `flai test` or the MCP tool `test` on the paths it changed (S-0273), not `go test`, vitest, golangci-lint, or gofmt by hand, and not through a sub-agent. The whole suite, the lint, and `flai check` are the close-out's, which the agent runs itself before review, and again after each fix, never through a sub-agent ([Story branches](#story-branches), [Verify a story before review](#verify-a-story-before-review)).

The agent has the diff reviewed before every move to review, the first time while the first close-out runs ([ADR-0416](../../design/adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md)):

- It asks for the close-out, then hands one fresh verifier the diff at the commit it asked at and each criterion. The verifier names for each criterion the files that meet it or what is missing, and does not run the suite.
- It edits nothing in the worktree until the close-out's `verified` event, even when the review is back first. Then it unticks each criterion the verifier found unmet, and fixes what the review and the close-out found in one commit, or asks you to waive a criterion.
- After a fix it asks for the close-out again and, while it runs, hands a fresh verifier the review of the fix. That review reads the fix, the criteria found unmet, the other findings, and each criterion found met whose named files the fix changed. The whole diff is reviewed again only when the fix changed a file no finding named or asked for.
- It moves the story to review once a close-out has passed at the branch's head, a review has found every criterion met or it is waived, and the reviews together cover the branch's change there. Before the move it ticks each criterion again with the files its review named as the evidence.
- It never ticks a criterion met only in part.
- Without sub-agents, or with the verifier off (`agent.roles.verify.enabled` false), the agent reviews the diff itself while the close-out runs.
- A formula's instance needs no review.

The agent makes the fixes itself, never a sub-agent. Since S-0176 it is also told to plan its story's tasks as it writes them, giving each its `touches` and the tasks it waits for (`--after`), and to hand each task to a task sub-agent, running a layer of tasks that wait for nothing undone and share no path at once only when the tasks are long; it reviews, commits, and moves each task itself, and a task sub-agent edits only what its task touches. The convention `design/conventions/delegation.md` says the same to any agent.

The agent also has what it writes to you read before you see it ([ADR-0439](../../design/adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md)). It knows the work, so it cannot see what its text leaves out for someone who does not. A sub-agent, the cold reader, is given the text and nothing else about the story. It says what it understood was done, what is true now, and what you have to do next, and lists what it could not follow. The agent then revises the text.

- **What is read.** Each thread entry the agent writes to you, before it is posted, and the report you read at review, which is the narrative's Current state and Next steps, just before the move to review. A thread flai opens itself, such as a permission prompt's, is not read, nor is anything a formula's instance writes.
- **What you see.** The revised text, and a line in the narrative's Decisions that says what the reader missed and what was changed.
- **What it costs.** One short run on `sonnet` for each text, which took under ten seconds and about 24,000 tokens on two reports it was tried on.
- **What it holds.** Nothing. A story goes to review whatever the reader said, and a text can still be unclear after it. Ask on a thread when one is.

The template defines the three sub-agents for Claude Code:

| File | What it is |
|------|------------|
| `.claude/agents/explorer.md` | Finds and reads: `Read`, `Grep`, `Glob`, and flai's read tools. No shell. Runs `haiku`. |
| `.claude/agents/verifier.md` | Reviews every story's diff against its acceptance criteria and the conventions while the first close-out runs, and each fix after it, and names for each criterion by number the files that meet it or what is missing. The explorer's tools and `Bash`, with which it reads the diff, and the last result with `flai verify S-nnnn --last` when its prompt says the run has ended; it runs the close-out or `flai verify` only when asked. Told not to edit, and `flai guard` refuses it a shell command that writes a file outside the temporary folder. Runs `sonnet`. |
| `.claude/agents/cold-reader.md` | Reads one text the story's agent wrote for you, given nothing else about the story, and says what it understood and what it could not follow. Its one tool is `Read`, which it is told not to use. Runs `sonnet`. |
| `.claude/agents/planner.md` | Not shipped: in your project, a link you make once to the planner's definition flai generates from `design/workflows/roles/planner.md` (`flai role definition --write`, [Role files](#role-files), [ADR-0236](../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md)), for a session you start by hand. The planner, which `flai plan` runs as its session's own agent, not a sub-agent ([Running the planner](#running-the-planner)). Writes through flai only: no `Edit` or `Write`. |
| `.claude/agents/analyzer.md` | Not shipped: a link you make once to the definition flai generates from `design/workflows/roles/analyzer.md`, as for the planner. The analyzer, which `flai analyze` runs as its session's own agent, not a sub-agent ([Running the analyzer](#running-the-analyzer)). Has `Edit` and `Write` for its report alone, `issue_new` and `issue_bump` to file its findings as issues, and no tool that writes a work item. |
| `.claude/agents/curator.md` | Not shipped: a link you make once to the definition flai generates from `design/workflows/roles/curator.md`, as for the planner. The curator, which `flai serve` runs as its session's own agent, not a sub-agent, on `flai curate`, after acceptances, and on `digest.schedule` ([Running the curator](#running-the-curator)). Writes digest entries through `flai digest new`, `edit`, `absorb`, `cited`, and `compact` alone: no `Edit` or `Write`, and no tool that writes a work item. |
| `.claude/settings.json` | Runs `flai guard` before every shell command and flai tool call, and, in a strategic role's session (`FLAI_ROLE` set, a role your project defines included) or a story's agent's session (`FLAI_STORY` set) alone, before `Edit`, `MultiEdit`, `Write`, and `NotebookEdit`; your own session runs no guard on a file edit. In a story's agent's session (`FLAI_STORY` set) it also runs `flai guard` as each sub-agent starts and stops (`SubagentStart`, `SubagentStop`), so that the guard knows which of the session's sub-agents still run. |

A story that changes one of these files ships it from its own branch: its agent, never one of its sub-agents, edits the file with `Edit` or `Write` once its sub-agents are back, you allow the write on a thread unless `auto-approve` is on, and you accept the story yourself ([Writes to protected paths](#writes-to-protected-paths)).

All three sub-agents run a model cheaper than the story's agent's, since they read and review and decide nothing. Set `model` in a definition to change it, or to `inherit` to run it on the story's agent's model. To change the explorer's or the verifier's for one story, or for every new story, without editing the definitions, give the agent a role (the cold reader has none, so its definition is the one place to change its model): `flai agent set --role-model verify=claude-sonnet-5-5`, or `flai story new` and `flai edit` with `--role-model`. `flai serve` then starts the story's session with that role's sub-agent on that model.

A sub-agent may read and run checks, `flai test` and `flai verify` among them, but not `flai verify --record-issues`, which writes issues, nor `flai verify --job` or the MCP tool `verify`, which ask flai serve for a close-out job that commits. It may record a decision its task makes with `flai adr new`, `flai adr topics`, and `flai adr accept`, or the MCP tool `adr_new`, but not commit it: `flai guard` refuses `--commit` and `--autocommit`, in any form, and `adr_new` with `commit`, and the story's agent commits the ADR with the task (S-0287, [ADR-0127](../../design/adrs/0127-flai-guard-lets-a-story-s-sub-agent-write-an-adr-with-flai-adr-new-topics-and.md)). It may list the component library with `flai components list`, and a task sub-agent may run a sub-project's dev server with `flai components serve`, `--story` included, to run a pass of the harness it wrote. A read-only sub-agent, such as the explorer or the verifier, is refused `serve`, since serving writes under `.flai-cache` and may install the worktree's dependencies; it asks the story's agent or a task sub-agent to run it. No sub-agent may run `flai components config`, which rewrites `system-flow.yaml` (S-0477, [ADR-0186](../../design/adrs/0186-flai-guard-lets-every-agent-run-flai-components-list-and-a-story-s-task-sub.md)). It may read the digest with `flai digest list` and `flai digest show`, but not write it: `flai digest new` and `flai digest edit` are refused to every sub-agent, and to the planner, the orchestrator, and the analyzer ([Record what a story learned](#record-what-a-story-learned)). It may read the roles with `flai role`, `flai role list`, `flai role show`, and `flai role definition`, but `flai role run`, which starts an agent, and `flai role definition --write`, in any form, which writes the definitions, are refused to every sub-agent and to every strategic agent's own call ([Role files](#role-files), S-0568). It may not move, create, or edit a work item, write to a thread, send or answer a message, read the inbox, or wait for events or work: no definition has those tools, and `flai guard` refuses them, and the flai and git commands that write, to any sub-agent, the built-in ones included ([ADR-0060](../../design/adrs/0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md)). Nor may it write a path flai protects, such as a file in a `.claude/` folder or `.mcp.json`, while `auto-approve` is off: it returns the file's whole new content in its final message, and the story's agent writes it ([Writes to protected paths](#writes-to-protected-paths)). The story's agent's own calls pass, save the wait and the names below. A refused call tells the sub-agent to say what it needs in its final message instead.

```bash
echo '{"tool_name":"Bash","tool_input":{"command":"flai move S-0001 review"},"agent_type":"verifier","agent_id":"a1"}' | flai guard
# a sub-agent (verifier) cannot run "flai move S-0001 review": ... ; exit status 2
```

A read-only sub-agent may not write a file through the shell either (S-0368, [ADR-0141](../../design/adrs/0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md)). `flai guard` refuses it a shell command that writes a file outside the temporary folder. The table says who is read-only.

| Sub-agent | Writes through the shell |
|-----------|--------------------------|
| One whose definition in `.claude/agents/` has a `tools` line naming neither `Edit` nor `Write`, such as the explorer, the verifier, and the cold reader | No |
| Claude Code's built-in `Explore` and `Plan` | No |
| A task sub-agent, `general-purpose`, or any sub-agent with `Edit` or `Write` | Yes |
| One whose definition the guard cannot read, or whose definition has no `tools` line, which grants every tool | Yes |

A command writes a file when it has one of these forms. The guard judges each command on the line, and leaves a heredoc's text out.

| Form | Examples |
|------|----------|
| A redirection to a file, attached or apart | `>`, `>>`, `>\|`, `&>`, `&>>`, `2> f`, `>f` |
| A write in place | `tee <file>`, `sed -i` or `--in-place`, `perl -i` |
| A command that makes, moves, or removes a file | `cp`, `mv`, `rm`, `touch`, `mkdir`, `rmdir`, `truncate`, `ln`, `install`, `patch`, `dd of=` |
| A formatter's write flag | `gofmt -w`, `goimports -w`, `go fmt`, `prettier --write` or `-w`, `eslint --fix`, `golangci-lint` with `--fix` |

The command passes when its target leads under `/tmp` or the system temporary folder, or is a device named as `/dev/null`, `/dev/zero`, `/dev/full`, `/dev/tty`, `/dev/stdin`, `/dev/stdout`, `/dev/stderr`, or `/dev/fd/N` is. `/dev/shm` counts as a temporary folder. A descriptor duplication, such as `2>&1` or `>&2`, passes too. A relative target is refused, since it resolves inside the checkout. The guard expands only a word that is wholly a variable the line itself sets, so `> "$TMPDIR/x"` is refused: write to a `/tmp/...` path written out. The refusal names the command and the file, and tells the sub-agent to put the change in its final message for the story's agent to make.

A strategic role's own shell command is held the same way, to the folders its role file lets it edit (S-0920, [ADR-0351](../../design/adrs/0351-flai-guard-holds-a-strategic-role-s-shell-command-to-the-folders-its-role-file.md)). This holds the planner, the orchestrator, the analyzer, the curator, the delegate, and a role your project defines. Every file a command writes, by the forms above, is judged as the role's `Edit` and `Write` are. A file under `/tmp` or the system temporary folder passes, and so does a device such as `/dev/null`. A symbolic link there that leads elsewhere does not. A relative path is taken from the project's root. The analyzer may write under `design/analysis/` through the shell. The planner, the orchestrator, the curator, and the delegate write nowhere else. A role's sub-agents keep the rule for sub-agents.

| Role | Writes through the shell |
|------|--------------------------|
| The planner, the orchestrator, the curator, the delegate | Under the temporary folder alone |
| The analyzer | Under `design/analysis/` and the temporary folder |
| A role your project defines | Under the folders its file's `files` names and the temporary folder |

```bash
echo '{"tool_name":"Bash","tool_input":{"command":"sed -i s/a/b/ x.go"}}' | FLAI_ROLE=plan flai guard
# the role planner cannot run "sed -i s/a/b/ x.go": this writes x.go, and its role file names no folder it may edit. ... ; exit status 2
```

The guard looks at every word of a command line, so `env`, `sudo`, `timeout`, `xargs`, `find -exec`, and `bash -c` do not hide a command from it. A heredoc's text is input, not commands, so a `cat > file <<'EOF'` or `python3 - <<'EOF'` whose text names a flai command passes the rules on flai and git, unless a shell on its line reads it, as `bash <<EOF` and `cat <<EOF | sh` do. A brace expansion stays in its word, so `wc -l flai/internal/kluster/{deploy.go,request.go}` runs `wc`, not a command named by the path; a brace splits the line only as a group's own word, as in `{ a; b; }`. It reads the line much as the shell runs it ([ADR-0361](../../design/adrs/0361-flai-guard-reads-a-command-substitution-inside-double-quotes-removes-a.md)). A `$(…)` or a backtick inside double quotes is a command, so `echo "$(git commit -m x)"` runs `git commit`. A backslash is removed, so `\git commit` is `git commit`. A variable the line sets is read, so `e=git; $e commit` is `git commit` too. A script given to a shell is read and its commands judged: piped from `echo`, `printf`, or `cat`, redirected in with `<` or `<<<`, named to a shell such as `sh` or `bash`, or to `source` or `.`, or a `#!` shell script run by its path, such as `./x.sh`. A script git tracks under the project's `scripts/` folder passes. A flai command asks for help only where `-h` or `--help` stands as a flag, so `flai block T-1 --reason -h` is judged as a block.

A sub-agent and a strategic role write out what the guard cannot read. The guard refuses them a command whose program still holds a `$` or a backtick once it has read the line, such as `"$ROOT/bin/tool"`. It refuses them a shell fed a script it cannot read, such as `curl … | sh`, or a script file that is missing, unreadable, or over 64 KB. The refusal asks for the program or the script written out. A story's own agent and your own session are not refused for this.

Both rules on writing files, a read-only sub-agent's and a strategic role's, reach the code a command runs (S-1087, [ADR-0414](../../design/adrs/0414-flai-guard-judges-the-files-that-code-a-program-and-a-link-under-the-temporary.md)). The guard reads what a line gives `python3`, `node`, `bun`, `deno`, `perl`, `ruby`, `php`, `lua`, `Rscript`, `tclsh`, or `awk`: with a flag such as `-c` or `-e`, in a heredoc, through a pipe from `echo` or `cat`, or in the script file it names. Code that only reads passes. Of the rest:

| The code | What the guard does | Write instead |
|----------|---------------------|---------------|
| Writes a file it names in one literal string | Judges the file as it does `cp`'s | |
| Writes a file whose path it computes | Refuses it | The path as one literal, or print the result and send it to a file with `>` |
| Starts a program or runs text as code, as `subprocess`, `child_process`, `system`, and `eval` do | Refuses it | The program on the line, its output piped in |
| Comes from another program, a missing file, or one over 64 KB | Refuses it | The code on the line, as `python3 - <<'EOF'` |
| Is in a file the line itself writes first | Refuses it | The same, or write the file in one call and run it in the next |

```bash
echo '{"tool_name":"Bash","tool_input":{"command":"python3 -c \"import os; os.remove(p)\""}}' | FLAI_ROLE=plan flai guard
# the role planner cannot run "python3 -c import os; os.remove(p)": its Python code writes a file it names in no literal path, at "os.remove(p)", so the guard cannot tell which (ADR-0414); write the path out as one literal, or print the result and send it to a file with >. ... ; exit status 2
```

The same rules read a program's own flags for the files it writes, such as `curl -o`, `tar -x`, `sort -o`, and `sed`'s `w`. A command in `env -S`'s string is read as the command it is. `make` passes with a makefile git tracks, and is refused with another one named by `-f` or `-C`.

The guard is still not a shell, and it is no sandbox. It does not expand `~` or follow `cd`, so a role may be refused `source ~/.bashrc` or `cd d && ./x.sh`. It reads code as text, so it may refuse code that only names a write in a comment, and code that hides what it calls gets past it. It does not see what a module or a library, `python3 -m`, a make target, a package script, or a compiled program writes or runs, nor a program on no list, nor a command given to a program's own flag. Nor does it see a command a running script builds, a variable within a name past the temporary folder, as in `/tmp/$x`, a hard link made earlier, a link the line unpacks or moves, or a file or a link that changes after the guard read it. The words after a command substitution are read as a command of their own, so `curl -H "$(date)" -o x` passes. A file so written still shows in `git status` before the story can go to review.

The story's agent waits for a sub-agent by launching it with the Agent tool's `run_in_background` set to false, a layer's sub-agents in one message, so that each result comes back as the tool's result however long it runs. It never ends its turn while a sub-agent runs in the background: Claude Code ends a headless session ten minutes after its turn ends, and the sub-agent with it. Nor does it wait for one with `wait_for_events`, which reports work items, threads, and narratives, which a sub-agent does not write, so the wait would run to its timeout. Since S-0285 `flai guard` refuses it that call while a sub-agent of its session runs and no unresolved thread is on its story or one of the story's tasks, naming the sub-agents and saying how to wait ([ADR-0092](../../design/adrs/0092-a-story-s-agent-waits-for-a-sub-agent-by-launching-it-in-the-foreground-and.md)). It knows which run from the `SubagentStart` and `SubagentStop` hooks, which it records in `.flai-cache/guard/<session_id>.json` in the main checkout and which never refuse. A sub-agent that ends with no `SubagentStop`, as one that ends on an API error does, stays in that record. Since S-0819 a foreground one no longer holds the wait: at the story's agent's `wait_for_events` the guard reads the session's transcript and drops each sub-agent whose launch has its result there, an error or not ([ADR-0315](../../design/adrs/0315-flai-guard-forgets-a-foreground-sub-agent-once-its-launch-s-result-is-in-the.md)). A background one still holds the wait until its `SubagentStop`. A wait with a thread on the story open passes and returns on the designer's answer. The planner, the orchestrator, the analyzer, and a session you run yourself are not held to this, since it needs `FLAI_STORY` and no `FLAI_ROLE`. A record, project, or threads the guard cannot read let the call through; a transcript it cannot read drops nothing from the record.

```bash
export FLAI_STORY=S-0001
echo '{"hook_event_name":"SubagentStart","session_id":"s1","agent_id":"a1","agent_type":"verifier"}' | flai guard
echo '{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"mcp__flai__wait_for_events"}' | flai guard
# the story's agent cannot call wait_for_events while its sub-agents run (verifier a1) and no thread on S-0001 awaits the designer: ... ; exit status 2
```

A story's agent, the planner, the analyzer, and the curator write only as themselves (S-0369, [ADR-0143](../../design/adrs/0143-flai-guard-refuses-a-story-s-agent-the-planner-and-the-analyzer-a-call-that.md)). A thread entry's author, a move's, a tick's, or a message's is whatever the command says, and `permission_prompt` takes an answer by its author, so an agent that named you could answer its own permission thread. `flai guard` refuses such an agent's own shell command when:

- a flai command's `--by` or `--placed-by` names anyone but the agent; `--by` on `flai order`, a policy, and on `flai stats`, a grouping, names no author, and an empty `--by` falls back to `FLAI_AGENT`
- it sets `FLAI_AGENT` or `FLAI_SESSION` to anything but its own, before a command or after `export`, `declare`, `typeset`, `local`, `readonly`, or `env`; an empty value, and one held in a variable, which the guard cannot read, count as another
- it unsets either with `unset` or `env -u`, or clears both with `env -i`, which would leave flai with the config's author

It looks in a shell's `-c` script, an `eval`, a heredoc a shell reads, and a script piped to a shell from `echo` or `printf` or given as a here-string as well. The agent's own name is `FLAI_AGENT` as the hook sees it, or the name `flai serve` gives the run: `agent-S-nnnn`, `planner-<FLAI_ITEM>`, `analyzer`, or `curator`; its own session is the hook's `FLAI_SESSION`. Leaving out `--by` writes the agent's own name. A call its role refuses anyway is refused for the role's reason. The orchestrator writes to a thread only as itself under its own rule ([Running the orchestrator](#running-the-orchestrator)). Your own session, which no `FLAI_STORY`, `FLAI_ROLE`, or `FLAI_STARTED_BY` marks, and the dashboard, which runs flai on the host, are not held to a name. A shell write into a thread file, and a call to the HTTP MCP server with another `X-Flai-Agent`, are outside the guard's reach.

```bash
export FLAI_STORY=S-0001 FLAI_AGENT=agent-S-0001 FLAI_STARTED_BY=flai-serve
echo '{"tool_name":"Bash","tool_input":{"command":"flai thread reply TH-0001 allow --by alex"}}' | flai guard
# the story's agent cannot run "flai thread reply TH-0001 allow --by alex": it names alex as its author with --by, ... ; exit status 2
```

No agent changes the host configuration, `~/.flai/config.json` or the file `FLAI_CONFIG` names (S-0511, [ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)). As it refuses the shared paths and `flai forge push`, `flai guard` refuses every sub-agent and every session `flai serve` starts, whatever its role or permissions, each command that writes that file or turns a host action on or off: `flai serve enable` and `disable`; `flai serve agent set` and `clear`, and `agent harness` with a name and a setting (its `--image`, `--network`, `--login`, `--outside`, and provider flags among them) or `--reset`; `flai serve checks set`, `timeout`, and `clear`; `flai serve components idle` and `max-servers`; `flai serve forge` with `--token-env` or `--reset`; `flai serve notify set` and `clear`; `flai serve import add` and `remove`; `flai config set`; and `flai template use`. The reads stay open: `flai serve status`, `actions`, `journal`, `agent show`, `agent harness` bare or with a name alone, `checks show`, `components show`, `forge` bare or with a forge alone, `notify show`, `mcp` bare or `show`, `import list`, and `flai config get` and `path`. Since S-0680 the guard counts those forms of `flai serve` among the reads of every agent it holds to its reads, the orchestrator, the planner, the analyzer, the curator, the delegate, a role you define, and every sub-agent, so each may run them; `flai serve` alone, `start`, `stop`, `agent start`, `restart`, `stop`, `commit`, and `stream`, `orchestrate`, `project`, `usage`, and `settings` stay refused to them (I-0318). The refusal tells a sub-agent to put what it needs in its final message, and a served session to ask you on a thread. Your own session is not held.

No agent changes one of [the delegate's classes of decision](#the-delegates-classes-of-decision) (S-1135, [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). `flai guard` refuses it to every sub-agent and every session `flai serve` starts, whatever its role or permissions, in three ways: `flai manifest set` with a class's key, or with a word the shell makes; `flai hostapi settings.manifest`; and an edit of `system-flow.yaml` after which a class reads otherwise, or whose old text does not stand in the file. The refusal names the class, and tells a served session to ask you on a thread. Other settings and other edits of the file are not held by this rule, and neither is your own session. On Claude Code the guard runs before a file edit only in a session `flai serve` started, so a sub-agent of your own session is held there in its commands and not in its edits.

The guard does not see what a program writes. A story's agent that rewrites the file with `sed -i` or a script gets past this rule, on its story's branch. When a story changes `system-flow.yaml`, look for `roles.delegate` in its diff before you accept it.

```bash
echo '{"tool_name":"Bash","tool_input":{"command":"flai manifest set roles.delegate.permissions.spend=true"}}' | FLAI_STORY=S-0001 flai guard
# the story's agent cannot run "flai manifest set roles.delegate.permissions.spend=true": it changes roles.delegate.permissions.spend; ... ; exit status 2
```

No agent writes [your standing preferences](#your-standing-preferences) but the delegate, by `flai preference add` (S-1139, [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). `flai guard` refuses every other write of `operator-preferences.md` to every sub-agent and every session `flai serve` starts: `flai preference add` and `strike`, `flai doc save` and `flai file save` of it, `flai hostapi doc.save` and `file.save`, an edit, and a shell command that writes it. `flai hostapi preference.strike` is refused to them too, the delegate included. `flai preference list` stays open to all. The template's Claude Code hook asks the guard about an edit only with `FLAI_ROLE` or `FLAI_STORY` set, so a sub-agent of your own session is held in its commands and not in its edits. The guard does not see what a program writes, so a script of the project's own, a formatter, or a command given a wider folder gets past it. When a story changes the document, read that part of its diff before you accept it.

No agent [overrules a decision](#overruling-a-decision) of the delegate's (S-1140, [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). `flai guard` refuses `flai thread overrule`, with `--dry-run` too, and `flai hostapi thread.overrule` to every sub-agent and every session `flai serve` starts, the delegate included. The refusal tells a served session to ask you on a thread and say what is wrong with the decision. `flai ledger` stays open to all.

No agent replaces a work item file whole with something that is not that item (S-0730, [ADR-0298](../../design/adrs/0298-flai-guard-refuses-a-write-that-replaces-a-work-item-file-whole-with-content.md)). A file with no front matter makes every flai command that lists items fail until it is put back ([I-0352](../../design/issues/I-0352-a-story-s-agent-can-overwrite-a-work-item-file-whole-with-write-front-matter.md)). So `flai guard` refuses every caller it runs for, a story's agent, its sub-agents, and a strategic agent, a `Write`, or OpenCode's `write`, to an epic, story, or task file whose content has no front matter, front matter that does not parse, or an `id` or `type` other than the file's name and folder give. An item file is `<ID>-<slug>.md` under `kanban/epics`, `kanban/stories`, or `kanban/tasks`, the archive's included, in the main checkout or a story's worktree. The refusal tells the agent to change the body with `Edit` and the fields with `flai edit` or the MCP tool `item_edit`. A `Write` that keeps the item's own `id` and `type` passes, and so do `Edit`, `MultiEdit`, `NotebookEdit`, and OpenCode's patches. The guard runs before a file write only in a session `flai serve` started, so your own session is not held.

```bash
echo '{"tool_name":"Write","tool_input":{"file_path":"wip/kanban/tasks/T-0001-a-task.md","content":"PLACEHOLDER"}}' | flai guard
# Write cannot replace wip/kanban/tasks/T-0001-a-task.md whole: the new content is not work item T-0001, because its front matter cannot be read (no front matter), and every flai command that lists items would fail on the file until it is put back (I-0352, ADR-0298). Change its body with Edit, and its fields with flai edit or the MCP tool item_edit.
# exit status 2
```

A sub-agent primes with `flai prime --story <id> --role explore` or `--role verify`, or the MCP tool `prime` with `role`. Its pack is the conventions whose `roles` are empty or list the role, the story's goal and acceptance criteria, and briefs, never bodies, of what the story names, the design system when it reaches the story, and what its topics and links select, then the digest entries the story's pack would choose, in its order, each as a one-line brief, as many as fit half the budget; the header counts those left out, and `doc_search` finds them.

A sub-agent that needs the designer puts the question in its final message, and the story's agent asks it with `thread_open`. A sub-agent's calls reach flai under the story's agent's name; in the agent's log under `flai serve`, each of its events carries `parent_tool_use_id`.

All that `flai guard` does above needs a harness that runs it before each call, as Claude Code does from `.claude/settings.json`. On a harness that cannot, flai cannot tell a sub-agent's call from the story's agent's, so `flai serve` runs the story's agent there but none of its roles ([ADR-0131](../../design/adrs/0131-a-harness-without-a-guard-hook-runs-a-story-s-agent-but-none-of-its-roles.md)). A story whose agent has roles is refused at its start, with what lifts it:

```text
harness command cannot run flai guard, so the story's roles (explore, verify) cannot run; **Run the roles unguarded on command** runs them without it (guard none, ADR-0131)
```

On the dashboard the refusal carries **Run the roles unguarded on command**, which sets `guard: none` on that harness after a confirmation (S-1056).

A story with no roles is not refused for this. `flai serve agent harness <name> --guard none`, or the guard choice in that harness's box on the dashboard's Settings page, lifts it for that harness on this host; `--guard ""` puts it back. The risk is yours: the story's sub-agents then run unguarded, and one could move items, write threads, or commit, which only the story's agent should. Each such start says so in its journal entry and log line, such as `its roles (explore, verify) run without flai guard (guard: none on harness command, ADR-0131)`. Claude Code runs the guard, so nothing changes for it. Your own command (`flai serve agent set`) does not, so today a story it works with roles needs `flai serve agent harness command --guard none`. How a refused start shows is in [flai serve](#flai-serve-flai-on-the-host-for-the-dashboards).

The hook refuses a call when it cannot start the guard, rather than let it through unguarded ([ADR-0235](../../design/adrs/0235-the-guard-hook-refuses-a-call-when-flai-guard-cannot-start-exit-126-or-127-and.md)). When `flai` is not on `PATH`, or is not executable, every `Bash` call and flai MCP tool call, and in a session `flai serve` started every file write, is refused with:

```text
flai guard did not run (exit 127): sh: 1: flai: not found
no guarded call passes until flai is installed and on PATH
```

Install flai, or put it on `PATH`, and the calls pass again. A guard that ran and exited with anything but 2, such as an older flai that has no `guard`, still lets the call through, as before. Inside the agent container the image's flai is the guard: the template's hook runs `flai` from `PATH`, and this repository's runs `scripts/flai.sh`, which runs the installed flai, with a warning, when the image has no `go` to build the tree's. When the tree's build fails, `scripts/flai.sh guard` runs the last `bin/flai` that built, else the installed flai, each with a warning, and exits 127 with neither, so a failed build refuses the call rather than letting it through ([ADR-0280](../../design/adrs/0280-scripts-flai-sh-guard-runs-an-older-bin-flai-or-else-the-installed-flai-when.md)).

### Folders outside the project

A story's agent and its sub-agents reach the project and the folders outside it that the operator grants on the host, and nothing else outside it ([ADR-0289](../../design/adrs/0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md)). The operator grants a folder with `flai serve agent harness <name> --outside <dir>` ([the operators guide](../operators/index.md)). A story cannot name one, and no agent can set one: `flai guard` refuses `--outside` as a write of the host configuration.

| Where | `Read`, `Grep`, `Glob`, `Write` | `Bash` |
|-------|---------------------------------|--------|
| The project and the story's worktree | Allowed | Allowed |
| A folder the operator granted | Allowed, for the agent and every sub-agent it starts | Allowed |
| Any other path outside the project | Refused | Allowed |

`claude-code` passes each granted folder to the session as `--add-dir`, and a sub-agent inherits the session's folders. In a container, each folder is mounted at its own path and passed the same way. A call in a granted folder never reaches `permission_prompt`. A call on any other outside path does, and is refused ([Writes to protected paths](#writes-to-protected-paths)).

`Monitor` is allowed by default, beside `Bash` and flai's tools: `--allowedTools Bash,Monitor,mcp__flai`. It runs a shell command, as `Bash` does. An operator who sets their own `--allowedTools` without `Monitor` has every `Monitor` call refused.

The story's start prompt names the granted folders, or says none are granted. It says that `Read`, `Grep`, `Glob`, `Edit`, and `Write` are refused on any other path outside the project. It tells the agent to do work on such a path itself, not through a sub-agent, with `Bash`, and to keep the files that work writes under the worktree's git-ignored `bin/<story>/`. When the agent hands a sub-agent work in a granted folder, it names the folder beside the worktree's path.

### On OpenCode

On the `opencode` harness the template's plugin `.opencode/plugins/flai-guard.js` does what `.claude/settings.json` does for Claude Code (S-0407). Before each tool call it runs `flai guard --harness opencode` with the call on standard input, and when the guard refuses, it throws the guard's reason, which OpenCode hands back to the model as the tool's error. OpenCode runs a sub-agent in a child session of its caller's, so the plugin sends each call with its session's `id`, `parentID`, and `agent`: a call from a session with a parent is a sub-agent's, named by its agent. The guard then holds it by the rules above. It also reports each sub-agent session's start and its task's end, as `SubagentStart` and `SubagentStop` do.

`flai guard --harness opencode` reads one JSON object: `event` (`tool.execute.before`, the default, `session.created`, or `tool.execute.after`), `tool`, `sessionID`, `callID`, `args`, and `session`. `bash` is a shell command line; `edit`, `write`, and `multiedit` write their `filePath`; `apply_patch` writes each file its patch names, and is refused when any one is; `flai_<tool>` is flai's MCP tool `<tool>`. It refuses with exit status 2 and the reason on standard error, and passes every other call with exit status 0. A write it would put to the story's owner passes on to OpenCode's own permission rules: flai does not yet ask before a protected write on OpenCode.

```bash
echo '{"tool":"flai_item_move","sessionID":"ses_child","args":{"id":"S-0001","to":"review"},"session":{"id":"ses_child","parentID":"ses_root","agent":"explorer"}}' | flai guard --harness opencode
# a sub-agent (explorer) cannot call item_move: ... ; exit status 2
```

When `flai` is not on `PATH`, the plugin passes every call and warns once, so a project you open in OpenCode by hand still works. In a session `flai serve` started it refuses every call instead, as the Claude Code hook does ([ADR-0235](../../design/adrs/0235-the-guard-hook-refuses-a-call-when-flai-guard-cannot-start-exit-126-or-127-and.md)).

## Record recurring friction

```bash
flai issue new "golangci-lint on the host is v1 but the config is v2" --class efficiency --cost 5m
flai issue bump I-0001 --cost 8m --note "reinstalled again in S-0008" [--story S-0008]
flai issue new "Review waits a day for the operator" --class efficiency --time-lost-per-cycle 6h \
  --evidence "12 stories waited 18h on average in review" --report design/analysis/2026-10-06-bottlenecks.md
flai issue bump I-0007 --penalty-per-week 300 --report design/analysis/2026-10-06-risk.md
flai issue close I-0001 --reason "scripts/install-tools.sh pins v2"
flai issue bump I-0001 --cost 5m --note "again in the close-out" --commit   # from a story's worktree
flai issue close I-0001 --reason "fixed by S-0008" --autocommit            # in the main checkout
flai issue list [--all] [--story S-0008 | --report latest | --open-stories] [--upstream]
flai issue new "flaiover cannot rename a project" --upstream --class efficiency \
  --note "I edited the manifest in a shell, since no page renames it."   # from any project, in system-flow's
flai issue story I-0001 [--epic E-0002] [--story S-0008] [--owner olive] [--autocommit]
flai issue summary
```

Issues live in `design/issues/`, one file per recurring problem (`I-nnnn-<slug>.md`, its slug cut as a work item's is: [Work items](#work-items)) with a class (`defect`, `blocker`, `efficiency`, `impression`), a count, an average cost per occurrence, and one dated instance per occurrence. `bump` increments the count, updates the average, and appends the instance. Every command regenerates `summary.md`, the table of open issues most expensive first, and `flai prime` lists it after the conventions when anything is open. The summary is generated: never edit it by hand. `flai check` validates the files and warns with `issues.summary` when the summary differs from what the issue files render, its `updated:` line left out, and `flai check --fix` rewrites it ([Check the repository](#check-the-repository)). It also warns about an open issue that no open story links once it is older than `issues.story_after` in `system-flow.yaml`: 168h, seven days, unless the project sets another duration, or `0` to turn the warning off. A story links an issue when its body names the issue's ID; `flai issue story <id>` makes one that does.

`new`, `bump`, and `close` refuse text your project's markdown lint rejects, such as a bare URL, an email address, or a pattern with a loose asterisk like `.markdownlint.*` (S-1107, [ADR-0425](../../design/adrs/0425-flai-issue-new-bump-and-close-refuse-an-issue-whose-markdown-the-project-s-lint.md)). The command exits 4, names each finding's line and rule, and writes and commits nothing. Put the pattern, the URL, or the address in backticks and run it again; in a shell, put the text in single quotes so that the backticks reach flai. With `--json` the refusal is `refused`, with `path`, `reason`, and `findings`. A finding the issue already held refuses nothing, and a project with no markdownlint configuration is not linted. `new` drops a full stop, comma, semicolon, colon, or exclamation mark that ends a title, and also refuses a title that `summary.md` could not hold beside the other open issues' titles, such as `_emphasis_` where another title has `*emphasis*`. flai does not lint an issue you edit by hand; your project's own markdown lint does.

`--upstream` has `new`, `bump`, and `list` act on the system-flow project served on this machine, from any project's folder, for a gap in flai or flaiover itself (S-0978). The instance names the project you ran it in. `new` bumps the open issue of the same title when there is one, and `--note` is required. The issue is left uncommitted in system-flow's main checkout, which the next acceptance there commits. When no served project has `github.com/bytepunx/system-flow` as the `repo` in its `system-flow.yaml`, the command fails and writes nothing.

Each instance names the story it was recorded for. `new` and `bump` take it from `--story`; without the flag, from `FLAI_STORY`, else from `FLAI_AGENT` when it has the form `agent-S-nnnn`, else from the story branch, `story/S-nnnn`, checked out where the command runs. Outside any story, the instance names none. `list --story S-0008` lists only the issues with an instance recorded for that story. It reads them from the story's worktree when it has one: the issues a story records are committed on its branch, so they are there, and not in the main checkout, until the story is accepted. Without a worktree, or without `--story`, issues are read from where the command runs. Because each story records its issues on its own branch, `new` numbers an issue one past the highest it finds on the main branch, in the main checkout, in every story's worktree, even before it is committed, and on every `story/S-nnnn` branch, so two stories worked at once never take the same number. `list --json` gives every issue, closed ones too, with `stories`, the stories its instances name, and `story`, the open story that links it, or empty when none does. `list --report <path>` lists only the open issues with an instance naming that analysis report, closed ones too with `--all`; `latest` is the newest report under `design/analysis/`, by the day in its name, then by when it was written. Its text starts with a line naming the report, and `--json` gives `{report, issues}` (S-0424).

`list --open-stories` lists main's issues, then the open issues each story in progress or in review recorded on its branch, closed ones too with `--all`. It reads them from each such story's worktree and leaves out a story with no worktree. An issue main holds, one of the same ID and title, is listed once, from main, even when the branch changed it. A branch issue whose ID main uses for another issue is listed apart. The text marks each branch issue, for example `(recorded by S-0092, in progress, on its branch until accepted)`. `--json` gives each branch issue with `recorded_by`, the story's ID and its state as its item carries it, such as `{"story": "S-0092", "state": "in-progress"}`; main's issues carry none. So an issue a story records shows before the story is accepted. `--open-stories` is refused with `--story` or `--report`.

From a story's worktree, record, bump, or close an issue in one call with `--commit`, or the MCP tool `issue_new`, `issue_bump`, or `issue_close` with `commit` (S-0275). It writes the issue as without it, then commits exactly what it wrote, the issue's file and `summary.md`, on the story's branch as `docs: [S-nnnn] record I-nnnn <title>` (`bump`, `close`), with each `--trailer` line, and adds those files to the story's touches. Nothing else in the worktree is committed, and you need no `git add`, `git commit`, or `flai touches` after it. The story is found as for an instance; `close` has no `--story`. It is refused, with nothing written, when no story resolves, when the story's branch is not checked out where it runs, or when a rebase is unfinished there. The output adds `commit: <hash> <subject>` and `touches: added to S-nnnn: ...`; `--json` adds `commit` and `touches_added`.

In the main checkout, `--autocommit` commits the issue's file and `summary.md` on their own as `docs: record I-nnnn <title>` (`bump`, `close`), with each `--trailer` line, unless the project sets `dashboard.autocommit: false`; no story's touches change and nothing is pushed. `--json` adds `committed`, with `commit` or `commit_error`. The host methods `issue.new`, `issue.bump`, and `issue.close` let a dashboard file, bump, and close issues this way. `--commit` and `--autocommit` cannot be given together.

`new` and `bump` also record what an issue costs while it stays open, and the analysis report that found it, which is how the analyzer files its findings (S-0224). `--time-lost-per-cycle` (a duration longer than zero, such as `4h`), `--revenue-per-week`, and `--penalty-per-week` (amounts of zero or more in `planning.currency`) write the issue's `## Impact` section, with `--evidence`, the words behind the figures, above them. A `bump` replaces the figures it gives and keeps the others. `--report design/analysis/<file>.md` adds a `Report:` line to the instance and a link to the report in the issue's Remediation section. With `--report`, `new` bumps an open issue of that title, the punctuation `new` drops aside, rather than opening a second, and leaves it as it is when it already names that report, so a finding filed twice is counted once; it says which it did, and `--json` gives it as `outcome`: `opened`, `bumped`, or `already recorded`. A figure that does not parse, or a report that is not a markdown file under `design/analysis/`, is refused and nothing is written.

`flai issue story I-0001` makes a backlog story from an open issue, the way `flai story new --body-stdin` makes one. The story takes the issue's title. Its nature is `remediation` for a defect or a blocker and `improvement` otherwise. Its goal links the issue and carries the solution the issue's Remediation recommends. That link is what ties the issue to the story. The story is a [draft](#drafts-cost-of-delay-and-forecasts): you finalize it before it can go to ready.

When the issue gives them, the story carries cost of delay inputs, set by flai at the time it is made. `time_lost_per_cycle` is the issue's cost times its count, divided by the planning cycles (`planning.cycle`, default `168h`) since it was first reported, at least one, rounded to the minute. An issue can also give inputs in an `## Impact` section, one per line, as `new` and `bump` write it from their impact flags:

```markdown
## Impact

Review held 12 stories for 18h on average.

- revenue_per_week: 1200
- penalty_per_week: 300
- time_lost_per_cycle: 4h
```

Other lines in the section are evidence and are not read. A `time_lost_per_cycle` there takes precedence over the one worked out from cost and count. A value that is not an amount of zero or more, or not a duration longer than zero, is left out. The story's Notes say how each input was set and which were left out.

The issue's Remediation section then gets a line naming the story by ID: `Story S-0009 remediates this issue, created from it at 2026-10-03T12:00:00Z.` It names the ID, not the file, because the story's file moves to `wip/archive/` when it is accepted.

`flai check` runs with the story in place; if it reports anything the story introduces, the story is removed and the findings are printed (exit 4). A closed issue, or one an open story already links, is refused, and the refusal names that story. `--story S-0008` reads the issue from that story's worktree, as `list --story` does, so a story in progress or in review can turn the issues it recorded into stories; the new story is made in `wip/` as always. See [From an issue on a story's branch](#from-an-issue-on-a-storys-branch) for what it commits there. `--epic` puts the story under an epic, and `--owner` names its owner in place of your configured author. `--autocommit` commits the story, its epic, and, without `--story`, the issue it names on their own, with each `--trailer` line, unless the project sets `dashboard.autocommit: false`; nothing is pushed. `--json` prints `id`, `title`, `nature`, `path`, `issue`, `draft`, `cost_of_delay` when it has one, and `committed`, with `commit` or `commit_error` when there is one. The MCP `issue_story` tool makes the same story and leaves it, and an issue in the main checkout, uncommitted. The dashboard's review page makes these stories with `--autocommit` when you accept a story with issues checked.

### From an issue on a story's branch

An issue a story records is on that story's branch until the story is accepted. `flai issue story I-0012 --story S-0008` makes a story from one before then. It names the new story in the issue in S-0008's worktree, and commits the issue and `summary.md` on `story/S-0008` as `docs: [S-0008] link I-0012 <title> to S-0009, made from it`, with each `--trailer` line. The commit takes those two files and leaves whatever else the worktree holds as it was. S-0008's touches gain the two files when they do not cover them. It commits whether or not you give `--autocommit`, which is about the new story's files in the main checkout. The text output ends with the commit and the touches added; `--json` gives them as `issue_commit` and `touches_added`.

It is refused, and nothing is written, while S-0008's worktree has a rebase unfinished, has another branch checked out, or has a job of `flai serve`'s running in it, such as a close-out. Run it again once that has ended. A commit that fails after the new story is made leaves the story and says why, in `issue_commit_error` with `--json`; commit the issue's file in the worktree yourself.

The commit moves the branch's head. When S-0008 is in review with a close-out that passed, that result is for the commit before, so its acceptance may ask for the tests to run again.

### From an analyzer's issue to a story

The analyzer files its findings as issues and makes no story of them. It runs in the main checkout outside any story, so its issues name no story, and it commits nothing: they are in the main checkout beside its report. Each one has the `## Impact` the analyzer gave the finding, an instance naming the report, and a Remediation section that links it; the report links the issue back.

`flai issue list --report latest` lists the open issues the newest report names, and `--report design/analysis/<file>.md` those of one report (S-0424). To act on one, make its story as you would for any issue: check it on a story's review page when you accept, where the open issues no open story links are listed unchecked, or run `flai issue story I-0012`, or ask your agent for the MCP tool `issue_story`. The draft takes its cost of delay inputs from the issue's `## Impact`, the latest figures a bump gave, with `by: flai`. Its goal links the issue and the report, "which the analysis in [2026-10-06-bottlenecks.md](…) found", its Notes say the analyzer found it, and the solution it carries leaves the report links out. Finalize the draft and it can go to ready with its cost of delay already in place. An analyzer issue no story links for longer than `issues.story_after` is one `flai check` warns about, as for any issue.

You need not commit the issue before its story starts (S-0911, [ADR-0352](../../design/adrs/0352-flai-story-start-and-flai-stream-open-commit-the-main-checkout-s-uncommitted.md)). When `flai story start` or `flai stream open` cuts the story's branch new from the main branch, and the main checkout holds uncommitted an issue whose Remediation names the story as made from it, as `flai issue new`, `flai issue story`, and the MCP tools `issue_new` and `issue_story` leave it, flai first commits the main checkout's issues folder, the issue files and `summary.md` and nothing else, on the main branch as `chore: [S-0031] commit the issues it remediates before its branch is cut`, and logs it. The story's worktree then has the issue, so its agent closes it there with `flai issue close I-0012 --commit`, or `issue_close` with `commit`, as for any issue. If that commit fails, flai warns and starts the story anyway; the agent then closes the issue in the main checkout without `--commit`, and the next acceptance commits it.

## Accept and release

```bash
flai release S-0031 --dry-run          # what a release would look like now
flai accept S-0031 --by alex           # merge, move to done, archive, commit — no release, no tag, no push
flai accept E-0002 --by alex           # an epic whose stories are all done: the same
git fetch                              # flai never fetches by itself
flai release --pending                 # publish: tag whatever has accumulated and push it
flai release --pending --require-pending  # the same, but exit 2 naming the release that covered it when nothing is pending
```

Acceptance is one step, and for a story it is the only way to reach done: `flai move S-0031 done` from review, a card dropped on done in the dashboard, and `flai accept S-0031` all run the same flow with the same flags. It rebases the story branch as `flai stream sync` does, writing `summary.md` again, merging and folding issues, and fixing the lint of the files the branch changes ([Story branches](#story-branches)); a rebase that stops on conflicts there appends a line to the conflict log before acceptance is refused ([Flow metrics](#flow-metrics)). It fast-forwards it into the main branch, moves the item to done (the same rules as `flai move`), archives it with its children and narrative, and commits. Just before it commits, it runs each test tier's `fix_command` over the files it wrote in the main checkout and has not committed, such as work items, narratives, and threads, so they reach main fixed (S-0367, [ADR-0139](../../design/adrs/0139-a-test-tier-s-fix-command-rewrites-the-files-a-story-changes-before-flai-task.md)); a fix that cannot start is a warning. What the fix cannot fix refuses the acceptance ([ADR-0140](../../design/adrs/0140-flai-accept-refuses-an-acceptance-whose-files-a-tier-with-a-fix-command-still.md)): the main checkout's uncommitted files the acceptance commits (below) before anything changes, and the files the branch changes before the merge. The fix's own exit says what it left ([ADR-0265](../../design/adrs/0265-flai-accept-takes-a-tier-s-fix-command-s-exit-as-what-the-fix-left-exit-0.md)): exit 0 passes the files, and a non-zero exit refuses with the errors it printed, so each set is linted once; the tier's check runs after the fix only when the fix could not say. The refusal names each file, line, and error, and the story stays in review. A file in the main checkout outside `wip/` that the fix leaves failing and that the story's change does not touch, such as a digest entry the curator wrote, refuses nothing ([ADR-0328](../../design/adrs/0328-an-acceptance-leaves-uncommitted-and-names-a-file-of-the-main-checkout-s-shared.md)): the acceptance leaves it uncommitted and out of its commits, lists it as `lint_left` in its answer, and warns naming it. Correct it in the main checkout, and the next acceptance commits it. A file under `wip/`, one the story changes, and a failing tier whose output names no file still refuse. `--dry-run` runs no fix, so it lists none. Correct them, commit them on the story's branch when they are its files, and accept again. With `--json` that refusal prints `{"refused": {"id", "reason", "findings"}}` and exits 4. Each finding has its `tier`, its `checkout` (`main`, or `story` with the story's ID), `path`, and `message`, and, when markdownlint gives them, `line`, `column`, `level`, `rule`, and `alias`. Without `--json` the refusal is text and exits 1, as before. `flai move S-0031 done --json` refuses the same way, with the same object and exit 4, and the host write `item.move` answers it as a refusal with the object as data, as `accept.run` does (I-0145). The dashboard's review page reads the same findings and opens each file in its editor ([ADR-0145](../../design/adrs/0145-a-dashboard-save-may-name-a-story-and-is-then-committed-on-that-story-s-branch.md)). `--dry-run` neither fixes nor checks. It computes no release, creates no tag, and pushes nothing: that is a deliberate step of its own, not tied to any one item, publishing, below. `--dry-run` prints anything that would block acceptance, the main checkout's uncommitted files the acceptance commits, and those it leaves, and stops without refusing; `--trailer` appends lines such as co-author attribution to the commit message.

The acceptance is the workflow's transition with the `accept` effect ([ADR-0301](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)): on the baseline, review to done. A story is accepted from the state that transition leaves, and refused in any other with `S-0031 is <state>; a story is accepted from <state>`. The preview's blockers for open tasks and for criteria neither ticked nor waived are the rules that transition lists, `children-closed` and `criteria-ticked`, in today's words; a workflow that lists neither has neither blocker. `flai formula stop` moves the stopping step's task to the accepted kind's state and the skipped steps to the cancelled kind's, along the workflow's transitions.

The main checkout's uncommitted files are not yours to sort out before you accept (S-0566, [ADR-0248](../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)). Those under `wip/`, `design/`, and the manifest's shared paths (`claims.shared`, [Shared paths](#shared-paths)) are flai's own work between landings: transitions, narratives, threads, the digest, the issue files and their summary, the ADR index. Every acceptance commits them, yours by hand, the dashboard's, the orchestrator's, and the merge queue's landing alike: with the acceptance commit when the story's change touches none of them, otherwise in a commit of their own before the merge, `chore: [S-0031] commit the main checkout's wip and design before accepting`, so that the rebase settles each such file by its own rules rather than git refusing to overwrite it. The lint fix runs over them first, as it runs before the acceptance commit. Every other uncommitted file is yours, and every acceptance leaves it as it is: out of the lint fix and out of its commits. It is refused only when the story's change would overwrite one of them, before anything is merged, as the blocker `dirty_main`, which names the files and the command that sets them aside, `git stash push -- <files>`, and carries the dashboard's **Set the changes aside**, which keeps them in a stash named for the hold; commit them, run the command, or press the button, and accept again. Once the story is accepted, restore it with **Restore the changes** on [Ops › Main checkout](flaiover.md#main-checkout), or find that stash by its name in `git stash list` and run `git stash apply`. `flai accept --yes` includes those files in the acceptance commit instead, from the shell. The dashboard offers no choice: its confirmation shows what the acceptance commits and what it leaves ([flaiover.md](flaiover.md#board)). `--dry-run --json` lists the two as `shared_uncommitted` and `uncommitted`.

Before it commits, every acceptance writes the issue summary and the ADR index again in the main checkout, from the merged story's files and flai's uncommitted work together ([ADR-0363](../../design/adrs/0363-every-acceptance-writes-the-generated-files-again-in-the-main-checkout-from-the.md)). A file that changes goes into the acceptance commit, and one that does not is left as main has it. So `flai check` never finds either file stale on main because of an acceptance.

A rebase that stops on conflicts that the merge of the issue files, the shared markdown files, the Go files whose sides only add declarations, and the work item files one side changes only by flai's move notes, and the rewrite of the issue summary and the ADR index, do not settle ([Story branches](#story-branches)) is not yours to finish either (S-0566, [ADR-0248](../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)). Whoever accepts, by hand, from the dashboard, or the orchestrator, `flai accept` aborts the rebase, so the branch and main are as they were, moves the story back to in-progress as `flai` with the paths in the reason, and opens one thread on it by `flai`, `Acceptance sent back: story/S-0031 stopped rebasing onto main on conflicts in <paths>`, or writes on the one still open from an earlier send back. It exits saying the story was sent back; with `--json` it exits 4 and prints `{"refused": {"id", "reason", "sent_back", "branch", "base", "conflicts", "thread"}}`. With the `agent` host action on, `flai serve` starts the story's agent on the thread, in its last session where it has one: the agent syncs, resolves the conflicts, closes out, and moves the story to review again, and that move resolves the thread. Nothing asks you to rebase the worktree or to resolve a conflict.

The thread's entry carries **Rebase and resolve** beside its words, an action ([ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md), [Threads](#threads)): `accept.resolve` for the story, followed by `resolve.status`. It runs once the story is back in review, and rebases it onto main again and closes it out with no agent, should main move on before you accept it. The words are for the story's agent. They still name its commands, `git add`, `flai stream sync`, and `git rebase --abort`, and end by naming your **Rebase and resolve** by its label. A thread that says the merger has the conflicts sends you to the story's merge page, `/merge/S-0031`, for a block the merger leaves open, rather than to a command.

While the merger can run, with the `rebase-merge` host action on, `flai accept` does not abort that rebase ([ADR-0400](../../design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md)). It records the stop as the story's rebase merge, leaves the rebase waiting in the story's worktree for the merger, and sends the story back the same way. The reason and the thread say that the merger has the conflicts and name what waits, and `--json` adds `merge`. The story's agent leaves the conflicting paths to the merger, and once every file is approved, its `flai stream sync` continues the rebase ([When the merger has a rebase's conflicts](#when-the-merger-has-a-rebases-conflicts)). A send back the merger has is never escalated to you as a repeat.

The send-back commits what it wrote to the main checkout, the story's move and its thread, on main as `chore: [S-0031] send back to its agent` ([ADR-0360](../../design/adrs/0360-a-rebase-settles-a-work-item-file-one-side-changes-only-by-flai-s-move-notes-a.md)). Your other uncommitted files stay as they were. So the agent syncs onto what the next acceptance sees.

A send-back that repeats the story's last one over the same paths, with only flai's own commits on main since, is yours. flai writes `Sent back again over the same conflict: this thread awaits the operator.` on the thread, and names both send-backs and the paths. `flai serve` still starts the story's agent, told to leave the thread to you. The story's move back to review leaves the thread open, so the move is refused, and the story waits in progress, awaiting you on the thread ([Blocking](#blocking)). Find what writes those paths on main and on the branch, settle them or tell the agent on the thread what to do, and resolve the thread. The merge queue's landing keeps its own send back ([Landing and sending back](#landing-and-sending-back)).

Acceptance resolves every thread still open or answered on what it archives: the story and its tasks, and an epic that follows it to done with its cancelled stories. Each gets the entry `Resolved: S-0031 was accepted` by whoever accepts, and the thread files go into the acceptance commit ([ADR-0109](../../design/adrs/0109-archiving-an-item-resolves-the-threads-still-open-on-it.md)). These include a thread on the story's narrative and one flai opened on `system-flow.yaml` once the story had finished, which names the story in its `story` field ([Threads](#threads), [ADR-0377](../../design/adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md)). Resolved threads leave the inbox, which lists open threads only. An open thread does not stop your acceptance, which settles it, so read it first. `--dry-run` says `would resolve TH-0042, open or answered on what it archives`, and `--json` lists them in `resolved_threads`. The orchestrator's acceptance still refuses while a thread on the story or one of its tasks is open ([When the orchestrator accepts](#when-the-orchestrator-accepts)).

Acceptance also closes the conversations still open between what it archives and another story ([Messages between stories](#messages-between-stories)): the accepted story's with the entry `Closed: S-0031 was accepted`, and those of an epic's cancelled stories archived with it with `was archived`. The files go into the acceptance commit, the command prints `closed MS-0004, open with S-0040`, and `--json` lists them in `closed_messages`. `--dry-run` says `would close MS-0004, open with S-0040`. The other story's agent can no longer reply there, and a story that is done takes no new message.

Accepting an epic's last open story accepts the epic too (S-0200, [the workflow](../../design/system/workflow.md#an-epic-follows-its-stories)): the epic moves to done after the story and is archived with it and with its cancelled stories, in the one acceptance commit, `chore: [S-0031] accept and archive, with E-0002`. `--dry-run` says `would also move E-0002 <title> from review to done, following S-0031, and archive it`, and anything that would stop the epic is a blocker before anything is merged. `--json` has the epic's move in `epic`. An epic accepted this way counts toward the next publish as one you accept yourself.

Acceptance then tells the stories still in progress or in review what it changed under them. For each one whose claim ([Touches](#touches)) covers a path the merge brought into the main branch, it records which paths those are. Paths inside the shared paths are left out, since the trial merge at the next sync catches a real conflict there ([Shared paths](#shared-paths)). A story with no touches is told of every path. The command prints `told S-0040 it overlaps: flai/cmd/accept.go`, `--json` lists them in `overlaps`, and the story's agent sees it in its MCP `inbox` as an `overlapped` change. Acceptance from the dashboard does the same.

Acceptance then brings the main checkout's dependencies up to date when the merge changed them (S-0483, [ADR-0185](../../design/adrs/0185-flai-accept-runs-a-sub-project-s-install-command-in-the-main-checkout-when-the.md)). A story worktree installs its own, but the main checkout keeps the install it has until something runs it again. To have acceptance run it, give the sub-project an `install` in `system-flow.yaml` ([project-manifest.md](../../design/system/project-manifest.md)):

```yaml
projects:
  - name: flaiover
    path: flaiover
    install:
      command: ["../scripts/flaiover-install.sh", "--if-needed"]  # argument list, no shell, run in the sub-project's folder
      paths: ["package.json", "pnpm-lock.yaml"]                   # globs from the sub-project's folder
```

After the acceptance commit, `flai accept` runs the `command` of each sub-project whose `paths` match a path the merge brought into the main branch, in that sub-project's folder in the main checkout. Each runs once, in the order of `projects`, with its output on standard error. An acceptance that changes none of those paths runs nothing, and `--dry-run` runs none. `flai check` reports an `install` without a `command` or `paths` as `manifest.install`. The merge queue's landing installs the same way, and so does an acceptance resumed at its commit, from the story's committed paths. An install that fails does not undo the acceptance, which is already merged and committed. It prints what to run by hand:

```text
install for <sub-project> failed: <reason>; run <command> in <folder>
```

Fix the cause and run that command in that folder. `--json` lists each run in `installs`, with `project`, `command`, `ok`, and `error`.

A story's sync runs the same `command` in the story's worktree when its rebase brings in a path `paths` matches ([Story branches](#story-branches)).

Acceptance checks what could fail midway before it changes anything: without a git committer identity it refuses and the story stays in review; an experiment story is refused until its results document is committed on its branch, and the refusal names the document to write, `design/experiments/<S-nnnn>-<slug>.md` (ADR-0066). Start it from `design/experiments/template.md`: front matter `title`, `updated`, `status`, and `story`, and the sections Hypothesis, Success measure, What was done, Results, and Recommendation, which says adopt, adapt, or drop; `flai check` validates it. With it, an experiment is accepted like a research story, and publishing gives no component a bump on its account, whatever it touched.

After it rebases the story branch and before it fast-forwards the main branch, acceptance reads every file the branch adds or changes, markdown or not, and refuses, merging nothing, when any carries a merge conflict marker: a line that begins with `<<<<<<<`, `|||||||`, or `>>>>>>>` followed by a space or the line's end, the lines `flai check` reports as `markdown.conflict-marker`. Such a line means a conflict met during a sync was added to git unresolved. The refusal names each one as `path:line`, for example `story/S-0031 carries merge conflict markers at design/system/workflow.md:7, design/system/workflow.md:11`, and the story stays in review with its branch and worktree. Send it back to in-progress, and its agent resolves each conflict, keeping what both sides meant, removes the markers, commits, and moves it to review again; the refusal says so, and never asks you to resolve them by hand ([ADR-0248](../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)). `flai accept --dry-run`, and the dashboard's Accept dialog that shows it, lists the same markers as a blocker, read by the same check, so you see them before you accept (S-0276).

Acceptance does not check whether the story's rebased branch removes lines main added. What the rebased branch holds is what is accepted, and nothing waits for you to restore or keep such a line (S-0868, [ADR-0339](../../design/adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md)). Read the story's diff before you accept: a line main added that the branch drops lands dropped. When it should not, send the story back to in-progress with a reason, and its agent restores the line.

A story whose branch changes a protected path ([Writes to protected paths](#writes-to-protected-paths)) is accepted by you, or by the orchestrator once the [delegate](flaiover.md#delegate) agreed, since the change reaches every agent once it is merged (S-0286, [ADR-0106](../../design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md)). You are its operator as the story's owner or the project's `owner` in `system-flow.yaml`; when neither is set, anyone but the orchestrator and the delegate is. `flai accept --dry-run` names the operator and lists the files, such as `only the operator (alex) accepts S-0031: its branch changes paths Claude Code protects: .claude/settings.json, .mcp.json`, and `--json` has them as `operator_only` and `protected`. An acceptance by anyone else, an agent accepting on its own name among them, is refused before anything is merged, with the files named. Read the files in the diff before you accept. The board accepts as the project's `owner`, or as `designer` when none is set; when the story names an owner, set the project's `owner` to your name to accept it from the board.

**When the delegate agrees.** With `accept_reviews` on, the orchestrator asks on a thread about a story that would otherwise be accepted, and the delegate reads the change and decides ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) §7). While the delegate may be asked, `--dry-run` says `the operator (alex) accepts S-0031, or the orchestrator once the delegate agreed: …`. Once it agreed, it says who did, when, and on which thread, and `--json` has that as `agreement`.

- **It holds for the content read.** A rebase that leaves the files alone keeps the agreement. A later change to one needs a new decision, and so does taking one out again. flai compares them again at each dry run, enqueue, and landing, and after the rebase that comes before the merge.
- **You can end it.** Write on its thread or [overrule the decision](#overruling-a-decision), and the agreement no longer stands.
- **It is for the orchestrator alone.** You accept as before, with it or without. An agent under its own name is still refused.
- **To keep these for yourself,** turn the class off with `flai manifest set roles.delegate.permissions.protected_paths=false`, or the delegate with `flai serve disable delegate`. Only you accept such a story then. The class also covers permission prompts.

A story whose branch changes the delegate's settings, anything under `roles.delegate` in `system-flow.yaml`, is yours alone to accept, whatever the delegate agreed to. Otherwise a story could widen what the delegate decides and land without you. `--dry-run` names the keys, such as `roles.delegate.permissions.spend`, and `--json` has them as `delegate_settings`. The orchestrator's acceptance is refused with the blocker `delegate_settings`. The merge queue and the validating lane land it on your approval. A story that changes only other settings of `system-flow.yaml` is not held by this rule.

A story whose branch changes the workflow file, `design/workflows/board.md`, is yours alone to accept in the same way ([ADR-0301](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §7): `--dry-run` says `only the operator (alex) accepts S-0031: its branch changes the workflow file design/workflows/board.md (ADR-0301 §7)`, and `--json` has the path as `workflow_file`. The orchestrator's acceptance is refused with the blocker `workflow_file`, and the merge queue never batches the story. While the queue batches, your acceptance of it lands it by hand rather than enqueuing it. The file is not a protected path: agents write it in their worktrees without asking.

While the merge queue batches and is not held, your acceptance lands nothing: it enqueues the story, and the queue lands it once its batch passes. While the queue is held, with `--without-queue-tiers`, or for a story that changes the workflow file, your acceptance lands the story by hand, and then waits for the tiers the close-out left to the queue to run at the story's head. It is refused with the blocker `queue_tiers` until `flai verify S-0031 --all` has run them, and `--without-queue-tiers` lands the story without them, recorded in its Notes ([Accepting by hand while the queue batches](#accepting-by-hand-while-the-queue-batches)).

`flai accept S-0031 --by alex --lane <job>` is the validating lane's landing, which `flai serve` runs as the story's approver once its state job `<job>` passes in the lane: it takes the head the job rebased and verified as the commit verified, waits for no further `verify_behind_main`, and refuses, merging nothing, unless the story is in the lane, the job is its latest for that entry and passed, its branch is still at that head, and main is where the job verified it or has moved since only by paths `verify_behind_main` passes over ([ADR-0394](../../design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md)).

With the validating lane in your workflow, an acceptance of a story in review, yours by `flai accept`, `flai move <story> done`, or the board, or the orchestrator's under its acceptance's conditions, approves it and lands nothing: it enqueues the story as `flai queue add` does, `flai serve` lands it from the lane in the order approved, and while `flai queue hold` holds the lane's pull it is refused, so you land a story by hand by moving it into the lane and accepting it there ([ADR-0394](../../design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md)).

Your approval does not wait for the story's tests ([ADR-0399](../../design/adrs/0399-the-operator-s-approval-of-a-story-for-the-validating-lane-does-not-wait-for.md)). You can approve a story whose `flai verify` has not run yet, is running, or ran before its branch's latest commit. The answer says what the lane waits for, and the lane pulls the story once a verify passes at its latest commit. A verify that failed refuses the approval. `flai accept S-0031 --dry-run` shows what would hold your approval and what the lane would wait for, and approves nothing; with `--json` these are `blockers` and `approval_waits`, and `approves` names the lane.

Every acceptance that lands a story by hand also waits for a `flai verify` over what main brought in since the story's last one: yours, from the board and the dashboard, and the orchestrator's, with the merge queue on or off (S-0683, [ADR-0291](../../design/adrs/0291-every-acceptance-but-the-merge-queue-s-landing-waits-for-a-flai-verify-over.md)). An acceptance runs no tier, so without it a story whose test still expects what another story changed could land and leave main red. Only what main changed since that verify, outside flai's folders (`wip/` and the design folder's `digest/`, `analysis/`, and `issues/`, [ADR-0342](../../design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md)), that meets the story's own change counts (S-0792, [ADR-0303](../../design/adrs/0303-an-acceptance-s-verify-behind-main-sends-back-only-the-tiers-selected-by-the.md)): a file the story changes, a file in the same Go package as one, a Go file that imports a package the story changes, or a file in a package that a Go file the story changes imports. When those files select a tier the verify ran, the acceptance is refused before anything is merged, with the blocker `verify_behind_main`:

```text
S-0031's verify does not cover the main branch it would land on: its last flai verify, at 6c25aad, ran over main at 1dfa57c, and 1 of the 4 paths main brought in since overlap its change set and send back go-test, integration, which that verify ran: flai/internal/roles/conditions.go; ask for its close-out again, with the MCP tool verify or flai verify S-0031 --job, which syncs story/S-0031 onto the main branch and runs again only the tiers its new paths send back, and accept it once that passes (ADR-0291, ADR-0303)
```

So an acceptance that changes another part of flai no longer holds a story in review, nor one that changes only documents, the digest, or another sub-project. Two stories that change the same Go package still hold each other. A story whose last verify ran before flai recorded the files it changes counts everything main changed, as before.

To clear it, ask for the story's close-out again: `flai verify S-0031 --job` on the host, or the MCP tool `verify` ([The close-out job](#the-close-out-job)). It syncs the branch onto main and runs again only the tiers named; then accept again. The story stays in review meanwhile. There is no flag past it. `flai accept --dry-run` and the dashboard's Accept dialog list it, and with `--json` it is in `verify_behind_main_blocker`, with the tiers in `stale_tiers`. A story with no verify report, or whose last one failed, is not held by it, and a main that moved only under `wip/` holds nothing. While the queue batches and is not held, your acceptance that enqueues the story is not held either: the batch runs every tier over the main it lands on. Its preview agrees (S-0796, [ADR-0308](../../design/adrs/0308-while-the-merge-queue-batches-and-is-not-held-the-acceptance-preview-lists.md)): `flai accept --dry-run` and the dashboard list no `verify_behind_main` for it, and the dry run prints `left to the merge queue:` with the tiers the batch runs again, in `stale_tiers` and `stale_tiers_queued` with `--json`. With `--without-queue-tiers` or `--without-kluster` the acceptance lands by hand and is held. A queue state flai cannot read counts as held.

While the close-out you asked for runs at the story's new head, the preview says so beside the blockers (S-0799). The blockers stay as the last finished report has them, since a running close-out is not yet a verify that passed. `flai accept --dry-run` prints a line, and `--json` carries the job as `verify_running`, with its `id`, `started`, `head`, and `step`, and the line as `verify_running_why`:

```text
close-out running: close-out job S-0031-20261116T020000Z runs at S-0031's head 9f8e7d6, at its step flai verify; this preview is as of S-0031's last finished flai verify, at 1a2b3c4, until the job ends (I-0384)
```

`queue_tiers_why` names the job too. Once the job ends, preview again.

While the acceptance is blocked and the story's close-out, rebase and resolve, or state job runs, `flai accept --dry-run` also names what it waits on, as far as the records go (S-0923, [ADR-0358](../../design/adrs/0358-the-upgrade-s-drain-starts-a-kluster-job-a-running-state-job-waits-on-a-state.md)). The first line names the running job and its head, and each further line what the one above waits on: the deploy or checks run the job waits for, then what holds that, a deploy running, the upgrade whose drain holds the kluster pass's jobs, or the kluster pass that has recorded nothing yet. `--json` and the MCP tool `accept` give the chain as `waits`, each link with `what` and `kind`. It is a note and adds no blocker:

```text
waits on: S-0031's state job S-0031-20261209T172404Z on entering review, at 90fea69c1d2e
  which waits on: the kluster deploy of S-0031 at 90fea69c1d2e since 17:24:04Z
  which waits on: flai serve's upgrade to flai 1.115.43, whose drain holds the kluster pass's jobs
```

The tiers that hold an acceptance are those of the suites the acceptance needs: the `verify` of the transition with the `accept` effect in your workflow file, review to done on the baseline (S-0808, [ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §3). The baseline's is `verify: all`, so every tier counts, as before. With a list, such as `verify: [static, behavior]`, `queue_tiers` and `verify_behind_main` hold the story only for tiers of those suites, and a failed tier of another suite holds nothing. While the story's last `flai verify` did not run one of the listed suites, the acceptance is refused with the blocker `verify_suites`, which names the suites. To clear it, ask for the close-out: `flai verify S-0031 --job`, or the MCP tool `verify`, runs the suites the acceptance needs while the story is in review; then accept again. With `--json` it is in `verify_suites_blocker`, with the suites in `suites_not_run`. While the queue batches and is not held, your acceptance still enqueues the story, and the queue holds it as `verify_suites` until that close-out passes. With `verify: all`, `verify_suites` holds only an acceptance by hand from the validating lane (S-1078). It is refused until the suites the lane's `runs` names passed at the branch's head, in the state job of the story's entry into the lane or in its last `flai verify` with none of their tiers [carried from an earlier commit](#resuming-after-a-new-commit), and it says what that job did. With `--json`, `suites_not_run` then names the lane's suites that run did not select or that hold a carried tier. Wait for the job, or ask for `flai verify S-0031 --job`, which runs every suite there. Approving a story in review is not held. Which step reads what: [What the acceptance's gates read](../../design/system/workflow.md#what-the-acceptances-gates-read-s-0808).

A story in review that cannot be accepted, for a verify behind main or any other blocker `flai accept --dry-run` lists, most often needs only a rebase onto main and a close-out over it, which `flai serve` does for you with no agent (S-0804, [ADR-0313](../../design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md)). `flai accept S-0031 --resolve`, and the dashboard's Rebase and resolve button on the story, accepts nothing: it asks `flai serve` for a rebase and resolve job and answers at once with the job's id and where its output is kept, `.flai-cache/verify/jobs/S-0031.log`. The story stays in review while the job runs. The job rebases `story/S-0031` onto main as `flai stream sync` does, then runs the story's close-out at the rebased head, writing a line to the log as each step and tier starts and ends. How it ends:

- **The rebase is clean and the close-out passes.** The story stays in review, with nothing sent back and no agent started. Preview again, and accept it.
- **The rebase stops on conflicts the merger takes.** While the merger can run, with the `rebase-merge` host action on, the job leaves the rebase waiting in the worktree as the story's rebase merge, and the story stays in review with its approval, its outcome `stayed in review` ([ADR-0401](../../design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md), [When the merger has a rebase's conflicts](#when-the-merger-has-a-rebases-conflicts)). The job's log says `the merger has the conflicts`. Once every file is approved, `flai serve` asks the job again, which continues the rebase and closes the story out.
- **The rebase stops on conflicts the merger cannot take.** The job leaves the rebase waiting in the worktree, opens a thread on the story titled `Rebase stopped: S-0031` naming the paths, the commit of main, and the job's log, and `flai serve` starts the story's agent on it. The story stays in review. On the host, the agent resolves each path, `git add`s it, runs `flai stream sync`, which continues the rebase, asks for the close-out, and ends. In a container, it resolves each path and asks for the close-out alone, which continues the rebase ([A stopped rebase and the close-out](#a-stopped-rebase-and-the-close-out)). `flai serve` resolves the thread once a close-out that began after the newest stop has passed at the branch's head. A later stop is written on the same thread, and `flai serve` starts the agent again for it. The job's log says `the merger does not take the conflicts:` and why.
- **The merger can no longer settle a merge it has.** This happens when you turn `rebase-merge` off, or when the merger cannot be started or ends its run with a file it did not settle ([ADR-0428](../../design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md) §1). `flai serve` asks the job again, and the job hands the waiting rebase to the story's agent on the same `Rebase stopped` thread. The story stays in review. Approved files stay as they are, and what the merger wrote in the others is dropped. While `rebase-merge` is on and only blocks left open for you remain, the merge still waits for you. The job's log says `the merger can no longer settle` and why.
- **The rebase stops on conflicts neither can take.** When the merger cannot run and the story's agent cannot be started, because its agent is turned off, runs elsewhere, or you stopped its last run, the job aborts the rebase, so the branch is as it was, and sends the story back to in-progress, as `flai`, with a thread titled `Acceptance sent back: ...` naming the paths in conflict, or a note on the one still open. The thread also says why `flai serve` cannot start the story's agent on it, and carries your step that lets it, where the dashboard has one: **Turn on agent** while the `agent` host action is off, or **Restart the agent** for an agent you stopped.
- **A step of the close-out fails, or the sync cannot run.** The job sends the story back to in-progress, as `flai`, with an `Acceptance sent back: ...` thread naming the step, its findings, and the job's log.
- **The story leaves review while the job runs.** When you or an agent move the story out of review, `flai serve` stops the job within a second (S-0822, [ADR-0325](../../design/adrs/0325-a-move-out-of-review-stops-a-running-rebase-and-resolve-job-which-ends-stopped.md)). The job ends `stopped` at the step it was on, `rebase` or `close-out`, with the outcome `left review`. Its reason names the story's state, who moved it there, and when. Nothing is sent back, no thread is opened, and no agent is started. A stop during the rebase aborts it, so the branch is as it was. A job that ends with the story out of review records `left review` too and leaves the story as it is. After a passed close-out its reason says so: `flai move S-0031 review` moves the story back to review, ready to accept.

Each thread the job sends a story back with carries **Rebase and resolve** as `flai accept`'s own send-back does, above, and its words for the story's agent keep its commands.

Where the job sends the story back over conflicts because its agent cannot be started, **Turn on agent** or **Restart the agent** comes first on that thread, and **Rebase and resolve** after it. The validating lane's send-backs carry them the same way, from its state job and from `flai accept --lane`. The other reasons add only their words: no `flai serve` serves the project, the manifest turns the story's agent off, or its harness cannot be started.

`flai serve` starts the story's agent on a send-back's thread; the agent settles it, closes out again, and moves the story back to review, and that move resolves the thread. A blocker the rebase and the close-out do not settle, such as uncommitted files in the main checkout, still holds the story once the job passes: settle it yourself, or send the story back. Asking again while a job of the story runs, a rebase and resolve or a close-out, starts nothing and names that job. When `flai serve` restarts during a job, the job ends `interrupted` and nothing is sent back: ask again. With `--json` the answer is `{id, job, started, running, log, reason}`. A story in review is taken whether or not it is approved for the validating lane. A story not in review, such as one in progress or one in the validating lane, whose own job rebases it, is refused with exit 4, naming the state it needs. So is one nothing holds: accept that one instead. So is a story held only by a verify behind main that your acceptance would enqueue, and so is a request when `flai serve` is not running for the project: start it with `flai host start serve`. `--resolve` is yours, and the orchestrator's only under `accept_reviews`: it is refused with `--dry-run`, `--yes`, `--batch`, the flags of an acceptance, and `--by orchestrator` while `accept_reviews` is off.

`flai serve` asks for a rebase and resolve on its own, so you do not need the button for a story whose branch is behind main ([ADR-0338](../../design/adrs/0338-flai-serve-asks-for-rebase-and-resolve-on-its-own-for-each-story-in-review.md)). Every 30 seconds it looks for each story in review, approved for the validating lane or not, whose branch lacks commits of main that its acceptance would stop on, and asks for its job as `flai`, once for each head of main ([ADR-0395](../../design/adrs/0395-flai-serve-asks-on-its-own-for-a-story-s-rebase-and-resolve-only-when-main.md)): commits that change a path the branch changes too, or whose paths overlapping the story's change set send back a tier, as the acceptance's `verify_behind_main` judges them. A digest entry, an issue, or code the story neither changes nor imports asks for nothing. A story with no passing `flai verify` to judge by is asked for when main changed a path outside flai's folders (`wip/` and the design folder's `digest`, `analysis`, and `issues`), or one under them that its branch changes too. It leaves a story whose job runs or is held, one the merge queue holds in a project without the validating lane, one in the lane, which the lane rebases itself, and one with no worktree or a rebase waiting in it, and asks for none while an upgrade waits. It also leaves a story while a thread on it or one of its tasks waits on your answer, open or answered but not resolved ([ADR-0376](../../design/adrs/0376-flai-serve-asks-for-no-rebase-and-resolve-of-its-own-for-a-story-in-review-that.md)). Such a story is rebased once, at main's head then, after you resolve the thread, not at each acceptance meanwhile. The button still asks for it whenever you want. `flai serve journal` lists each request with the outcome `asked` and the paths that made it. The job is the one above: the story stays in review when it passes, and when the merger or its agent takes a conflict, and goes back to its agent only on a failed step or a conflict neither can take. The board card shows the job's step ([The board](flaiover.md#board)).

With the validating lane, the lane holds a story in review whose rebase is not settled. While a rebase waits in its worktree, or its rebase and resolve is asked for or runs, `flai queue` and its card give the reason `rebase_unsettled`; once the rebase is done, its verify is at another commit and holds it until a close-out passes at its head. The lane passes over it and keeps its place in line, so it enters the lane already rebased. When the lane's own rebase stops on conflicts, in its state job or in `flai accept --lane` at the landing, the story returns to review with its approval kept, the lane frees, and the conflict goes to the merger or the story's agent as above. `flai accept --lane --json` then exits 4 with `returned`, the state it returned the story to, and `sent_back` false. The story is sent back to in-progress only when neither the merger nor its agent can take the conflict.

The orchestrator asks for a rebase and resolve too, while you give it `accept_reviews` ([ADR-0331](../../design/adrs/0331-under-accept-reviews-the-orchestrator-asks-flai-serve-for-rebase-and-resolve-of.md)). It calls the MCP tool `resolve` with the story, which runs `flai accept S-0031 --resolve --by orchestrator --json` on your host, and gets the same job as yours. flai takes it only while the verify is what holds the story: its last `flai verify` did not pass, passed at a commit other than its branch's head, or the preview lists `verify_behind_main`. Otherwise it exits 4 naming the blockers that hold the story instead, such as an open thread or a criterion neither ticked nor waived; those stay yours. The orchestrator asks for it when the close-out it asked for with `verify` does not pass, in place of a thread asking you to send the story back ([When the orchestrator accepts](#when-the-orchestrator-accepts)). The dashboard's Rebase and resolve button stays yours.

`flai accept S-0031 --dry-run --json` says whether a rebase and resolve can clear what holds the story, by the same rule as the orchestrator's request, and the host read `accept.preview` says the same:

- `resolvable` is `true` while a blocker holds the story and a rebase and resolve clears at least one of them. It is left out otherwise.
- `resolves` lists the codes of what the job clears, in this order: `unverified` while the story's last `flai verify` did not pass at its branch's head, or there is none; `verify_behind_main`; and `verify_suites`. It is left out when the list is empty.
- A story whose last `flai verify` passed at its head, held only by what no rebase and close-out settles, has neither: a criterion neither ticked nor waived, an open thread, `dirty_main`, `kluster`, a forge blocker, or uncommitted files in its worktree.
- The orchestrator's request is taken on the same codes but `verify_suites`, as ADR-0331 names them.

While the `kluster` host action is on, every acceptance also waits for the story's deploy into its kluster namespace. It is refused with the blocker `kluster` until the deploy, and while `checks` is on the checks run against it, passed at the story's head, and `--without-kluster` lands the story anyway, recorded in its Notes ([When a story's deploy or its checks fail](#when-a-storys-deploy-or-its-checks-fail)).

Under `acceptance.mode: pull-request`, acceptance also waits for the pull request's required checks, its standing requested changes, and its required approvals ([The acceptance waits for the pull request](#the-acceptance-waits-for-the-pull-request)). It then merges the pull request on the forge in place of the rebase and fast-forward here ([The merge on the forge](#the-merge-on-the-forge)).

Another git process can hold the main checkout's index lock when acceptance commits: `flai serve`'s replan, an agent's commit, or another acceptance. Acceptance then waits and tries again, for up to about nine seconds, and never removes the lock file (S-0307). When the lock is still held, the acceptance fails and exits non-zero, in the dashboard too. The error shows git's own message and says what is left:

```text
story/S-0031 is merged and S-0031 is done and archived, and its changes are staged in the main checkout but not committed; once git's error above is resolved, run flai accept S-0031 to commit them
```

Once the other git process has finished, run `flai accept S-0031` again. It merges, moves, and archives nothing a second time: it resolves the threads still open on what it archived and commits what the main checkout holds as `chore: [S-0031] accept and archive`, with the epic when one followed, and tells the open stories what the story changed. With `--dry-run` it says `would commit the acceptance of S-0031, done and archived but not committed: chore: [S-0031] accept and archive` and changes nothing. If no git process is running and the lock stays, git's message names the `index.lock` file to remove. The orchestrator finishes such an acceptance only when it moved the story to done itself; one anyone else made it leaves to you, and its refusal names who made it.

Accepted work stays local until it is published. Under `acceptance.mode: pull-request` the story's code reaches the remote at the forge's merge, and the acceptance commit still waits for publishing. Publishing is the one way it reaches the remote ([ADR-0067](../../design/adrs/0067-accepted-work-reaches-the-remote-only-when-it-is-published-and-agents-publish.md)): `git fetch`, then `flai release --pending`, or **Publish** on the dashboard's board, which runs the same on the host. Several acceptances release together: it computes, applies, tags, and pushes the branch and the tags, never forcing, sending the tags on their own for acceptances already pushed. Agents publish only when you ask them to. While the project's `push` host action is off, `flai release --pending` refuses (exit 4) an agent `flai serve` started (`FLAI_STARTED_BY=flai-serve` or `FLAI_STORY` set), naming `flai serve enable push`; your own shell and `--dry-run` are not held (S-0423). `flai board` lists what is accepted and not yet published (`accepted, not yet published: S-0031 (publishing is the operator's: git fetch, then flai release --pending)`), and `flai board --json` and the agents' `inbox` carry the IDs as `unpublished`.

What is pending is worked out from this clone's release tags and branch, and flai never fetches. So before it plans, `flai release --pending` asks the remote for its tags and for the head of the branch this clone tracks. When the remote has a newer `<name>/vX.Y.Z` than this clone, as after publishing from another clone and pulling without tags, or has commits on that branch this clone lacks, it plans, commits, and tags nothing, says what is missing, and refuses to publish (exit 3), naming what brings the clone in step. On the dashboard that is **Take the remote's commits**, on the publish banner and on the refusal, with **Publish** again after it ([Publishing from the board](flaiover.md#board)). In a shell, run what applies, then publish again:

```bash
git fetch --tags origin                     # release tags the remote has and this clone lacks
git fetch origin && git merge origin/main   # commits on the remote branch this clone lacks
git merge origin/main                       # the same, already fetched; or rebase onto origin/main instead
```

The remote can still move between that check and the push. Each push goes as one `git push --atomic`, so when the remote refuses the branch it refuses that push's tags too. flai then asks the remote again, and when its branch has moved it deletes here the release tags that did not reach the remote, because they no longer tag what will be published, names them, and exits 3. Tags an earlier push in the same publish already sent (more than three tags go in batches of three, the branch with the last) are kept, here and on the remote, and named; then merge rather than rebase, so the commits they tag stay in the history. `--json` carries `remote_moved`, `deleted_tags`, and `kept_tags`, and `actions`, the dashboard's **Publish** for once the clone is in step. The publish commit that bumped the template's version stays: a rebase replays it and a merge keeps it, and the rerun does not bump again. To recover:

```bash
git fetch origin
git rebase origin/main                      # or git merge origin/main; merge when tags were kept
flai check --strict                         # and your tests: verify what you now have
flai release --pending                      # tags again and pushes
```

When the rebase or merge conflicts, the conflicts are worked through threads: one with you for each accepted story whose changes conflict, on `system-flow.yaml`, naming the story and the paths, resolved as the thread settles. A push that fails for any other reason (credentials, a hook, an unreachable remote) keeps its tags, and running `flai release --pending` again finishes the push.

With `publish` in the workflow file's `verify_at` ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §6), a publish runs those suites, or every suite for `all`, at the checkout's head once the remote's check passes and something is pending, before it writes any version file, changelog, commit, or tag (S-0811). Each suite runs every tier of it but manual ones, as `flai test --suite <suite> --all` does, in the file's order, and the run stops at the first tier that fails. Each tier's whole output is kept in `.flai-cache/publish/<UTC time>/<tier>.log`. When a tier fails, or the suites cannot be run, nothing is applied, committed, tagged, or pushed, and `flai release --pending` exits 5; its last line, beginning `publish refused:`, names the tier, its suite, the head, and the log. Fix the cause on the main branch and publish again. `--json` adds `publish_suites`: the suites, the head, the log folder, and each tier's outcome. `--dry-run` names the suites and their tiers and runs none. The board's **Publish** and the orchestrator's `release_publish` show flai's message as a refusal. With nothing pending, or no `publish` in the file, as on the baseline, no tier runs. `flai push --pending` does not run them. How to set it: [Run suites before a publish](../operators/runbooks/change-the-board.md#run-suites-before-a-publish).

Another git process can hold the main checkout's index lock when the publish commits, such as the orchestrator, the curator, or `flai serve`'s replan. The publish's `git add` and `git commit` then wait for it as an acceptance's do ([above](#accept-and-release)): up to about nine seconds, never removing the lock file (S-0833). When the lock is still held, `flai release --pending` exits 1 with git's message and says another git process held the lock. Nothing is committed, tagged, or pushed. What it staged stays staged in the main checkout. Once the other process has finished, run `flai release --pending` again: it commits, tags, and pushes.

When the remote cannot be reached, `--dry-run` still shows the plan with a warning that it was not checked, and publishing waits until the remote can be reached, since it pushes there anyway. A clone with no remote publishes locally as before.

A publish also raises `flai.minimum` when a flai release changed the front-matter fields flai reads or the rules a board may name, but never past the flai doing the publish, so the minimum always names a release you can install (S-0321). It says what it did: `flai.minimum raised`, with the upgrade command; `flai.minimum raise waits`, when the release that made the change is newer than your flai, so upgrade and the next publish raises it; or `flai.minimum not raised`, a warning, when the flai publishing is not a release build, such as one built from source. The minimum never falls.

`flai push --pending` and the `auto-publish` host action are kept as the operator's own shell tools, outside the workflow: no agent is told to run them, and the dashboard neither offers a push nor shows `auto-publish`. `flai push --pending` pushes the branch and any tags already made when the commits ahead include an acceptance or a release tag; ordinary commits are yours to push with git. It never forces, and refuses when the remote has commits this clone lacks; **Take the remote's commits** on the publish banner, or `git fetch` and `git merge`, brings them in. It releases nothing unless `auto-publish` is on for the project (`flai serve enable auto-publish`, off by default, S-0144): then it first tags whatever has accumulated, as `flai release --pending` would, and refuses as it does.

```bash
flai push --pending             # push the branch and any tags already made; with auto-publish on, tag the pending release first
flai push --pending --dry-run   # say what would be pushed, and tagged when auto-publish is on
flai push --pending --publish   # also publish the template when those commits moved its version
```

An accepted item that no plan can cover is named with the reason (`left out:`) instead of being skipped silently: one touching two components with no tag saying which it delivers to, for example. Tag it, or its epic, and it is planned next time.

A story that is `done` but was never accepted (an older flai, a hand edit) is flagged by `flai check` as `story.unaccepted`, and `flai accept` completes it.

### Accepting through a pull request

```bash
flai serve forge                                       # the variable each forge's token is read from, and whether it is set
flai serve forge github --token-env FLAI_GITHUB_TOKEN  # read GitHub's token from another variable on this host
flai forge check                                       # can that token read and push to the repository behind origin?
flai manifest set acceptance.mode=pull-request acceptance.merge_method=squash
flai serve enable forge                                # on the host: push each story in review and open its pull request
flai forge status S-0042                               # its pull request, whether origin has its branch, and why not
flai forge push S-0042                                 # push it and open or update its pull request now
```

A project chooses in `system-flow.yaml` how a story in review is accepted ([ADR-0165](../../design/adrs/0165-a-project-chooses-local-or-pull-request-acceptance-in-its-manifest-flai-reaches.md)): `acceptance.mode` is `local`, the default, which merges on this machine as above, or `pull-request`, which accepts through a pull request on the project's forge. `acceptance.forge` is the forge, `github`, the default and only one. `acceptance.merge_method` is how the forge merges the pull request: `merge`, the default, `squash`, or `rebase`.

Under `pull-request`, a story's move to review has `flai serve` push its branch and open its pull request, then read its required checks and reviews back and send the story back to its agent when one fails, as below. Every acceptance waits for those checks and reviews ([below](#the-acceptance-waits-for-the-pull-request)). Once they pass, `flai accept` merges the pull request on the forge by `merge_method`, not on this machine ([below](#the-merge-on-the-forge)).

A value the manifest does not take, such as `pull_request`, stops every command that reads the manifest, naming the key and the values it takes, rather than falling back to `local`. Fix it or remove it by hand. `flai manifest set` refuses such a value before writing it.

The token is your host's, never the project's. flai reads it from an environment variable: `GITHUB_TOKEN` for GitHub, unless `flai serve forge github --token-env <NAME>` names another; `--reset` goes back to `GITHUB_TOKEN`. No flag takes the token, and flai never writes it to the configuration, a log, a work item, or an error. It reads the variable only when it calls the forge. `flai serve` reads its own environment, so export the variable where `flai host` or `flai serve` starts ([operator guide](../operators/index.md#a-forge-token-for-pull-request-acceptance-s-0392)).

`flai forge check` reads the repository from the `origin` remote, which must be on github.com, and asks GitHub whether the token can read it and push to it. It works under either mode, so check before you switch. It prints the forge, the repository, the variable, and `read` and `push`, `yes` or `no`, and never the token. It exits 1 with the reason and the fix when there is no `origin`, `origin` is not on GitHub, the variable is unset, GitHub rejects the token, the repository is not found or not visible to the token, GitHub refuses the token or has rate-limited it, or the token can read but not push. The token needs write access to the repository's contents: `contents: write` for a fine-grained token, the `repo` scope for a classic one. To open and update pull requests it also needs `pull requests: write` for a fine-grained token. `--json` gives `{forge, repository, token_env, read, push, ok, reason}`.

#### The pull request on the move to review

Under `acceptance.mode: pull-request`, with the `forge` host action on for the project (`flai serve enable forge`, off by default), `flai serve` looks at each story in review once a minute ([ADR-0166](../../design/adrs/0166-under-pull-request-acceptance-flai-serve-pushes-a-story-s-branch-and-opens-or.md)). The agent moves its story to review as before; it pushes nothing and opens no pull request itself.

- **The push.** When `story/S-nnnn` on `origin` is missing or is not the local head, `flai serve` pushes it with the host's git credentials. After `flai stream sync` has rebased a branch it pushed, it pushes with `--force-with-lease` on the head it last pushed, so a push over someone else's commits is refused. That is the one force push flai makes; it never forces any other branch.
- **The pull request.** It opens one against the main branch, titled `[S-0042] <title>`, or updates the one the branch has. It finds the pull request by its head branch, so a story that comes back to review keeps its pull request, and nothing about it is written to the story.
- **The body.** flai fills the project's `.github/pull_request_template.md` where it marks a place, between `<!-- flai:<part> -->` and `<!-- /flai:<part> -->`:

  | Part | What flai writes there |
  |------|------------------------|
  | `story` | The story's ID |
  | `criteria` | Its acceptance criteria, ticked as the story has them |
  | `definition-of-done` | Nothing: the checklist stays as the project wrote it |
  | `verify` | Its last `flai verify` result and the commit it ran at |

  A part the template does not mark is added at the end under its own heading, so a project without the file gets all four. A begin mark without its end mark, or the reverse, is a failure. The template's file has all four marks.
- **Failures.** A push or a request that fails, such as an unset token, a refused push, or the forge being down, opens one thread on the story. It names the reason and what clears it. `flai serve` tries again at its next look and resolves the thread once the push and the request succeed, or once the story is no longer in review. The story's move back to review resolves it too.
- **No agent holds the token.** Every agent `flai serve` starts runs without the token's variable, and `flai guard` refuses `flai forge push` to every agent.

`flai serve checks` names commands the host runs on a story in review. They are not the forge's checks, which flai reads back as below.

#### Checks, reviews, and the send back

```bash
flai show S-0042            # the story, with its pull request's checks and reviews as flai serve last read them
flai show S-0042 --json     # the same under pull_request
flai forge status S-0042    # the same lines under the pull request's
```

Once `flai serve` has pushed a story in review, the same look reads its pull request back ([ADR-0167](../../design/adrs/0167-flai-serve-reads-each-pull-request-s-required-checks-and-reviews-into-kept.md)): the head commit, the required checks on it, and the reviews. Checks that the base branch's rules do not require are left out. flai keeps the latest read in `.flai-cache/forge/status/S-0042.json` in the main checkout, with an entry for each change and when it was seen. Commands and the dashboard read that file and never the forge, so an agent sees the same without the token, and reading costs no rate limit. What they show is as fresh as the last look: at most a minute old while `forge` is on.

`flai show S-0042` prints the pull request after the story's history and blocks:

```text
  pull request: #12 https://github.com/acme/shop/pull/12 at 3f2a9c1d0b7e, read 2026-10-17T09:41:00Z
    check ci: failed https://github.com/acme/shop/actions/runs/1/job/2 (2 tests failed)
    check lint: passed https://github.com/acme/shop/actions/runs/1/job/3
    review alex: changes-requested https://github.com/acme/shop/pull/12#pullrequestreview-9
```

A check's state is `pending`, `passed`, or `failed`, then its log and its summary when the forge gives them. A review's state is `approved`, `changes-requested`, `commented`, `dismissed`, or `pending`, then its link. `--json` and the MCP `item_get` give it as `pull_request`: `{story, pull_request, url, head_sha, read_at, checks, reviews, required_approvals, sent_back}`. `required_approvals` is how many approving reviews the base branch requires, 0 when it requires none or the token cannot read its rules. A kept file flai cannot read is warned of and left out, and the story still shows; `item_get` says why in `pull_request_error`.

When a required check fails, or a reviewer requests changes, flai sends the story back to its agent:

1. `flai serve` opens one thread on the story, titled such as `Pull request #12 of S-0042: the required check ci failed` or `Pull request #12 of S-0042: alex requested changes`. It names the check and links its log, or names the reviewer and links the review. It quotes the check's summary or the review's comment, up to 500 characters.
2. flai moves the story from review to in-progress, by `flai`, with a reason naming the same, such as ``the required check `ci` failed on 3f2a9c1d0b7e of pull request #12``. The reason puts each check's name and each reviewer's login in a code span, on one line, with its control characters dropped, since the agent started in step 3 is told it in its prompt.
3. With the `agent` host action on, `flai serve` starts the story's agent again: in its last session when it has one, told the thread, or else in a new session told to take the story up. Its inbox lists the thread. This spends none of `agent.auto_restarts`, and the story keeps its place under the in-progress limit. A story whose agent `flai serve` did not start, such as your own session's, gets no agent started beside it; that session's inbox lists the thread.
4. The agent fixes the branch, closes out, and moves the story to review again. That move resolves the thread once the branch is at a new commit. At the commit that failed, the thread stays open and the move is refused. `flai serve` pushes the fix at its next look.

A pending check does nothing, and the story waits in review. Each failure sends the story back once. A check is sent back once per commit, so the same check failing on the fix's commit sends it back again. A review is sent back once, across the fix's commits, until the reviewer reviews again. A reviewer's decision is their latest review that approves, requests changes, or was dismissed, so a comment after a request for changes leaves the request standing. A read that fails, such as the forge being down, opens no thread and leaves the kept state as it was; `flai serve` reads again at its next look.

#### The acceptance waits for the pull request

Under `acceptance.mode: pull-request`, a story is not accepted until its pull request passes ([ADR-0169](../../design/adrs/0169-under-pull-request-acceptance-every-acceptance-the-operator-s-and-the.md)). That holds for your acceptance, the dashboard's, and the orchestrator's. `flai accept S-0042 --dry-run` lists what stands in the way, each by name, and the real run refuses on it before anything is merged:

| Code | Blocks when |
|------|-------------|
| `pull_request_missing` | `flai serve` has kept no pull request for the story yet |
| `forge_stale` | `flai serve` last read the pull request at another commit than the branch's head; it is listed alone, and clears at the next look |
| `check_failing` | A required check failed; one per check, with its log |
| `check_pending` | A required check has not finished; one per check |
| `changes_requested` | A reviewer's decision requests changes; one per reviewer, with the review |
| `approvals_missing` | Fewer reviewers approve than the base branch requires |

`--json` lists them in `forge_blockers` as `{code, message, name, url}`, `name` being the check or the reviewer, and each is in `blockers` too. It also gives `pull_request`, the pull request's URL. flai reads only the state `flai serve` keeps, so judging these needs no token, and the shell, the dashboard, and the orchestrator judge the same state. Only CI and your reviewers clear these blockers: the orchestrator never approves a review. Under `local`, nothing changes.

#### The merge on the forge

```bash
flai accept S-0042 --dry-run    # would merge pull request #12 through the remote by squash, or finds it merged already
flai accept S-0042 --by alex    # merge it on the forge, bring main up to origin's, then done, archive, and commit
```

Under `acceptance.mode: pull-request`, once the pull request passes, `flai accept` merges it on the forge, not on this machine ([ADR-0170](../../design/adrs/0170-under-pull-request-acceptance-flai-accept-merges-the-story-s-pull-request-on.md)). In order, it:

1. Refuses when your main branch has commits not on `origin`'s main that change paths outside `wip/`, naming each. No pull request carried them. Publish them first with `flai release --pending`, or move them onto a story's branch.
2. Merges the pull request by `acceptance.merge_method`, at the head its checks passed at, and deletes `story/S-0042` on `origin`.
3. Fetches `origin`'s main and brings your main branch up to it. Your unpublished `wip/` commits, such as moves of work items, are rebased onto it, so their hashes change. Uncommitted edits in the main checkout are kept.
4. Removes the story's worktree and its local branch.
5. Moves the story to done, archives it, and commits, as under `local`, with the same subject.

When the token's variable is set in your shell, `flai accept` merges with it. When it is not, as for every agent and the orchestrator, `flai accept` asks `flai serve` on the host to merge and waits: 30 seconds for `flai serve` to take the request, and 5 minutes for its answer. So an agent can accept only while `flai serve` runs with the token. The dashboard's acceptance runs in `flai serve` and merges there.

Each of these refuses the acceptance before anything changes here, and the story stays in review:

- The `forge` host action is off. Every acceptance under `pull-request` is refused, naming `flai serve enable forge`.
- `flai serve` did not take the request within 30 seconds. Start it, with `forge` on, and accept again.
- The forge refuses the merge, for a conflict, a branch out of date, or a rule. The refusal gives the forge's reason.
- The pull request was closed without merging, or its head moved since its checks were read.
- The dashboard accepts, and the token's variable is unset where `flai serve` runs. Set it there, restart `flai serve`, and accept again.

A step that fails after the forge has merged says so. Run `flai accept S-0042` again: it finds the merge and makes no second one.

A pull request someone merged on the forge, such as a reviewer, is accepted with no second merge: `flai accept` fetches and goes on from step 3. `flai serve` no longer pushes the branch of a merged pull request, and opens no other pull request for it. When it finds the pull request merged while the story's push failure thread is open, it says so there, carrying **Accept** (`accept.run`), and resolves the thread.

`--dry-run` prints `would merge pull request #12 through the remote by squash, then fetch main and bring the main branch up to origin's`, with `through flai serve` after the method when it would hand the merge over. For a merged pull request it prints `pull request #12 is merged on the forge already: would accept S-0042 with no second merge`. `--json` has `remote`: `{pull_request, head, method, already_merged, through_serve}`, and after the real run `outcome`, `sha`, `branch_deleted`, and `branch_reason`.

The story's code reaches `origin`'s main at the merge. The acceptance commit and the archive reach it only when you publish. A main branch that refuses every direct push refuses that publish too ([operator guide](../operators/index.md#local-or-pull-request-acceptance-s-0397)).

#### flai forge push and flai forge status

```bash
flai forge push S-0042          # push story/S-0042 and open or update its pull request now
flai forge push S-0042 --json
flai forge status S-0042        # what flai last did, and why nothing was pushed
flai forge status S-0042 --json
```

`flai forge push S-0042` does what `flai serve` does at a look, for one story, on your word, whether the `forge` host action is on or not. It reads the token from the variable `flai forge check` names, in your shell's environment. It needs the mode `pull-request` and the story in review. It prints the outcome, `pushed`, or `up-to-date` when origin had the local head already, the branch it pushed and whether with the lease, and the pull request's number, what was done to it (`opened`, `updated`, or `unchanged`), and its URL. It exits 1 with the reason and what clears it when it did nothing, because the mode is `local` or the story is not in review, or when the push or the request failed. What it did before a failure is printed still. `--json` gives the state flai records: `{story, outcome, reason, at, local_head, remote_head, last_pushed, pushed_at, forced, pull_request, url, request, thread, thread_reason}`, empty fields left out. `forced` is about the push at `pushed_at`.

`flai forge status S-0042` prints, one finding a line:

| Line | Says |
|------|------|
| `story` | The story and its status |
| `mode` | The acceptance mode and the forge |
| `host action` | Whether `forge` is on for this project on this host |
| `token` | The variable the token is read from, and whether it is set in this shell; never the token |
| `pull request` | Its number and URL, or `none yet` |
| `read at`, `check`, `review` | Under the pull request, once `flai serve` has read it back: the head commit and time of that read, then the check and review lines `flai show` prints ([above](#checks-reviews-and-the-send-back)) |
| `branch` | Whether origin's `story/S-0042` matches the local head, read now with `git ls-remote origin`, or why origin could not be read |
| `last look` | What the last push or look did, and when, or `none yet` |
| `why` | When nothing was pushed, or the branch no longer matches: the first that applies of the mode is `local`, the host action is off, the token's variable is unset, the last push failed (with its reason, when, and its thread), the story is not in review, or nothing stops `flai serve`, which pushes it at its next look |

It does not call the forge, so it works offline and costs no rate limit. It exits 0 whenever it can report. `flai serve` reads the environment it started with, so a variable set or unset in your shell since then can make `token` differ from what `flai serve` sees. `--json` gives `{story, status, mode, forge, host_action, token_env, token_set, pull_request, url, branch, local_head, remote_head, remote_error, matches, outcome, reason, at, thread, why, pull_request_read}`, empty fields left out but for the booleans. `pull_request` is the number; `pull_request_read` is what `flai show --json` gives as `pull_request`.

flai keeps what it last did for each story in `.flai-cache/forge/S-0042.json` in the main checkout, which both commands write and `flai forge status` reads. It holds the head flai last pushed, which the next lease names, and never the token.

### When the orchestrator accepts

With `orchestration.permissions.accept_reviews` on ([Running the orchestrator](#running-the-orchestrator)), the orchestrator accepts stories in review itself ([ADR-0093](../../design/adrs/0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md)). It runs the same flow as you: merge, done, archive, commit. It never publishes. For each story in review it reads the story's last result with `flai verify S-nnnn --last --json`, and asks flai serve for the close-out again with the MCP tool `verify` when that result did not pass or was not made at the head of the story's branch; a run that did not pass blocks the acceptance ([Verify a story before review](#verify-a-story-before-review), [ADR-0110](../../design/adrs/0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md)). Then its verifier reads that result and matches each ticked acceptance criterion to the changed files that meet it. It then previews the acceptance and accepts only when nothing blocks it, both with the MCP tool `accept`, which runs the commands below on your host with your configuration, wherever the orchestrator runs ([ADR-0278](../../design/adrs/0278-the-orchestrator-accepts-through-an-mcp-tool-that-runs-flai-accept-on-the-host.md)). In a role's container its shell's `flai accept` and a `flai verify` that runs tiers refuse ([The strategic agents in a container](#the-strategic-agents-in-a-container)). Otherwise it leaves the story in review and opens a thread on it saying what is missing. Once what was missing is there, it resolves that thread with a reason and accepts.

```bash
flai accept S-0031 --by orchestrator --verified 4f1c2a9 --dry-run
flai accept S-0031 --by orchestrator --verified 4f1c2a9 --evidence evidence.md   # --evidence - reads standard input
```

`--verified` is the commit the verifier passed, which must be the story branch's head. `--evidence` is required, except with `--dry-run`. It is markdown without headings: one `Verdict:` line from the verifier's report, and one item per ticked acceptance criterion naming the changed files that meet it. A waived criterion needs no item, and one given for it is not judged ([ADR-0406](../../design/adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md)). Quote the files in backticks to add a note after them; otherwise separate them with commas. When the merge queue lands a story the orchestrator enqueued, `--batch` takes the place of `--verified`, and no evidence is needed ([Landing and sending back](#landing-and-sending-back)).

```markdown
Verdict: pass, tests and lint clean
- 1: `flai/cmd/accept.go`, `flai/internal/preview/accept.go`
- 2: `docs/users/flai.md` (the new section)
```

In a project with a kluster, while the `kluster` host action is on and the block names a `deploy`, an item may name the story's namespace's record in place of files, for a criterion the running system shows met (S-0662):

```markdown
Verdict: pass, deployed and checked in s-0031
- 1: `flai/cmd/accept.go`
- 2: kluster deploy and checks passed at 4f1c2a9 (the golden path)
```

With the `checks` host action off, it reads `kluster deploy passed at <commit>`. flai takes it only when the record shows the deploy, and while `checks` is on the checks run, passed at the story branch's head, as [What flai says of the namespace before review](#what-flai-says-of-the-namespace-before-review) defines it; that head is the `--verified` commit; and `<commit>` is the record's or stands at the head the same way. The rules are in [strategic-agents.md](../../design/system/strategic-agents.md#accepting-a-story-s-0221).

A formula's instance may change no file, so its evidence names each step's task and its done transition in place of files, one item per ticked criterion ([A story from a formula](#a-story-from-a-formula)):

```markdown
Verdict: pass, every step's task done
- 1: T-0123 done
- 2: T-0124 done
```

A step that a stop skipped ([A story from a formula](#a-story-from-a-formula)) takes `- <n>: T-nnnn skipped`. flai takes it when that task is the instance's, cancelled by `flai formula stop` with the reason `step <id> stopped the run with exit <n>`, and the stopping step's task is done. An instance whose story branch is gone is accepted when `--verified` names a commit on the main branch, with nothing to merge; any other story with no branch stays yours to accept.

The preview adds these blockers to an acceptance by the orchestrator, and `flai accept` refuses on any of them before it merges anything. `--json` lists them in `orchestrator_blockers` as `{code, message}`, and each is in `blockers` too.

| Code | Blocks when |
|------|-------------|
| `unverified` | `--verified` is missing, names no commit, or is not the story branch's head. A commit added after the verifier's run blocks until it verifies again. With `--batch`, each reason the merge queue does not let the story land from that batch now |
| `criterion_unticked` | An acceptance criterion is neither ticked nor waived |
| `outside_touches` | The branch changes a file under none of the story's touches. The `wip` folder, `design/issues`, and an experiment's results never count |
| `thread_open` | A thread on the story or one of its tasks is not resolved, and someone besides the orchestrator opened it or wrote on it |
| `own_thread_open` | A thread on the story or one of its tasks that the orchestrator opened and nobody else wrote on is not resolved. The orchestrator resolves it with a reason once its concern is gone |
| `dirty_main` | The story's change would overwrite an uncommitted or untracked file of the main checkout outside `wip/`, `design/`, and the shared paths, which every acceptance commits. The message names the files and the command that sets them aside, `git stash push -- <files>`; commit them or run it. On the dashboard the refusal carries **Set the changes aside**, the host API's `main.stash`, which keeps them in a stash named for the hold, such as `flai: dirty_main hold for S-0031 at 2026-12-25T01:20:00Z`. Restore them once the story is accepted, with **Restore the changes** on [Ops › Main checkout](flaiover.md#main-checkout) or `git stash apply`. Since S-0566 it blocks your acceptance by hand and the dashboard's too ([ADR-0248](../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)) |
| `criterion_unevidenced` | The evidence has no item for a ticked criterion, or its item names no file the branch changes, or it names the kluster record and the record does not show the criterion met at the verified head; the message says what the record says. For a formula's instance, its item names no task of the story, or one that is not done, or, given as `skipped`, one not cancelled by a stop |
| `protected_paths` | The branch changes a path Claude Code protects, and no agreement of the delegate's stands for it. The message says what is missing and what to do next, or, with the delegate or its class off, that only you accept the story ([Accept and release](#accept-and-release)) |
| `delegate_settings` | The branch changes a key under `roles.delegate` in `system-flow.yaml`, which the message names, or flai cannot tell. Only you accept it, whatever the delegate agreed to |
| `workflow_file` | The branch changes the workflow file, `design/workflows/board.md`, which only you accept ([ADR-0301](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §7) |
| `not_story` | The item is an epic, which is yours to accept |
| `kluster` | The `kluster` host action is on, and the story's namespace was not deployed at its branch's head or, while `checks` is on, its checks did not pass there. It blocks every acceptance; the orchestrator never passes `--without-kluster`, and its enqueue is not refused for it ([When a story's deploy or its checks fail](#when-a-storys-deploy-or-its-checks-fail)) |

Under `acceptance.mode: pull-request`, the pull request's blockers stop the orchestrator as they stop you ([The acceptance waits for the pull request](#the-acceptance-waits-for-the-pull-request)). It never approves a review, so a story whose base branch requires approvals waits for your reviewers.

`--by orchestrator` is refused while `accept_reviews` is off, and the refusal names it. `--verified` and `--evidence` are refused with any other `--by`. In the orchestrator's session (`FLAI_ROLE=orchestrate`), an acceptance with any other `--by`, or none, is refused by flai and by `flai guard`. The MCP tool `item_move` still refuses it a move to done, and names `flai accept --by orchestrator`. `flai move S-0031 done` takes the same flags as `flai accept`.

When the close-out the orchestrator asked for with `verify` does not pass, or the preview lists `verify_behind_main`, it calls the MCP tool `resolve` on the story, logs it, and opens no thread to you ([Accept and release](#accept-and-release), [ADR-0331](../../design/adrs/0331-under-accept-reviews-the-orchestrator-asks-flai-serve-for-rebase-and-resolve-of.md)). The job's `verified` event ends it. Passed, the story stays in review and the orchestrator starts again, to accept or enqueue it. Stopped or failed, the job has sent the story back to its agent, and the orchestrator does nothing more.

Two things the orchestrator's acceptance does without you, where yours by hand does not ([ADR-0189](../../design/adrs/0189-the-orchestrator-s-acceptance-lands-on-a-dirty-main-as-the-merge-queue-s-does.md)): it finishes an acceptance of its own that stopped before its archive or its commit, and it resolves a thread of its own, `own_thread_open`, with a reason once its concern is gone. Two more it did alone under ADR-0189, and every acceptance does since S-0566, yours by hand and the dashboard's as much as the orchestrator's ([ADR-0248](../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md), [Accept and release](#accept-and-release)):

- **Uncommitted files on main.** It commits those under `wip/`, `design/`, and the shared paths, with the acceptance commit or in a commit of their own before the merge, and leaves the rest as the merge queue's landing does: out of the lint fix and out of the acceptance commit. Only `dirty_main` stops it, when the story would overwrite one of the rest. The orchestrator never passes `--yes`; yours by hand may, to include the rest.
- **A rebase it cannot settle.** When its rebase stops on conflicts that the merge of the issue files, the shared markdown files, and the Go files whose sides only add declarations, and the rewrite of the issue summary and the ADR index, do not settle ([Story branches](#story-branches)), it aborts the rebase, so the branch and main are as they were. It moves the story back to in-progress as `flai`, with the paths in the reason, and opens one thread on it by `flai`, `Acceptance sent back: story/S-nnnn stopped rebasing onto main on conflicts in <paths>`. It exits saying the story was sent back; with `--json` it exits 4 and prints `{"refused": {"id", "reason", "sent_back", "branch", "base", "conflicts", "thread"}}`. With the `agent` host action on, `flai serve` starts the story's agent on the thread, in its last session where it has one, and the story's move back to review resolves the thread. Yours by hand and the dashboard's do the same.

While the merge queue runs, the orchestrator enqueues each story it verifies instead of accepting it, and the queue lands it as the orchestrator ([ADR-0176](../../design/adrs/0176-the-merge-queue-lands-each-story-of-a-passing-batch-through-flai-accept-batch.md)). The queue runs while the `merge-queue` host action is on, `accept_reviews` is on, and acceptance is local ([The batch](#the-batch)). `flai serve` tells the orchestrator whether it does each time it starts it. The orchestrator verifies the story and writes the evidence as above, then enqueues it:

```bash
flai queue add S-0031 --by orchestrator --verified 4f1c2a9 --evidence evidence.md   # or the MCP tool queue_add
```

The enqueue is refused, and nothing changes, wherever the acceptance would be: `accept_reviews` off, no commit or evidence, evidence with a heading or that cannot be read, or any blocker in the table above, each named by its code. The commit and the evidence are kept with the story in the queue. While the queue runs, `flai accept --by orchestrator` is refused, but as the queue's landing or with `--dry-run`, and the refusal names `flai queue add` and `queue_add`. The orchestrator logs each enqueue, with the story, its place in the queue, and the policy figure. It never lands, bisects, holds, resumes, or dequeues a story: `flai guard` refuses it `flai accept --batch` and `flai queue remove`, `hold`, and `resume`. It opens no thread for what the queue settles itself: a verify not at the branch's head, a dirty main checkout, or a rebase that stops inside the shared paths.

What it leaves for you to read:

| What | Where |
|------|-------|
| Who accepted | The story's done transition, `by: orchestrator` |
| The commit verified, when, and the evidence | The story's `## Notes`, under `### Accepted by the orchestrator`, with `- Verified: <commit>` and `- At: <time>`, in the acceptance commit and so in the archive. A story the queue landed adds `- Batch: <id>` and `- Enqueued verified: <commit>`, the commit the orchestrator's verifier checked, and the evidence it enqueued the story with |
| The same, for a script | `--json`: `by`, `verified`, and `evidence` (`verdict`, `criteria` as `{n, files}`, with `kluster`, the commit, for an item naming the kluster record, `text`). The text output adds a line naming the commit and where the evidence is |
| The decision | `wip/agents/orchestrator.md`, under `## Log` |
| On the dashboard | The story's page says who accepted it and links the evidence ([flaiover.md](flaiover.md#reviewing-a-story)) |

[Accepting a story](../../design/system/strategic-agents.md#accepting-a-story-s-0221) has the whole of it.

The release follows the git convention. Components are the `projects` in `system-flow.yaml`. The component the item delivers to gets the delivery-type bump: feature story minor, remediation or improvement patch. An epic, accepted with its last story or by hand, gets none of its own: its stories carry theirs ([ADR-0078](../../design/adrs/0078-an-accepted-epic-contributes-no-release-bump-of-its-own-its-stories-carry-theirs.md)), and `flai release <epic>` says so. It is found from the item's tags (a project name or one of its `tags` aliases), then its epic's tags, and only among the components the item's commits touched: when the tags name several, the one with the most touched files delivers, the earlier tag breaking a tie, and a tag naming a component no commit touched never delivers, so that component gets no release at all. `--deliver` overrides all of that. With no tag deciding, the only touched component delivers, and several ask you for a tag or `--deliver`. `flai check` warns about that earlier (`story.component-tag`): an open story whose touches reach two or more components while no tag of its own or its epic's names one of them, with the `flai edit --tag` that fixes it. Every other component the item's commits touched gets a patch. Code components get an annotated tag `<name>/vX.Y.Z`; a `template` component gets its `template.yaml` version and `CHANGELOG.md` bumped instead. Stories write their changelog lines under `## Unreleased` at the top, and `CHANGELOG.md` merges by union, so two stories' lines never conflict ([git.md](../../design/conventions/git.md)). The release names that section `## <version> - <date>`, with its own lines above the stories', and leaves a new empty `## Unreleased` above it. An item whose commits touch no component, such as design or docs work, releases nothing. A research or experiment story releases nothing either, whatever it touched: its findings or results are merged like any acceptance, and if its commits changed a component's files the plan says that component lands on main without a release. Publishing pushes the acceptance commit whether or not a release was cut.

### The merge queue

```bash
flai queue                # the stories in review the merge queue would batch, in order, and why each other one is not eligible
flai queue --json
flai queue add S-0042     # enqueue a story in review that is eligible
flai queue remove S-0042  # take it out
flai queue hold           # build no new batch until resumed
flai queue resume
```

The merge queue verifies the stories in review as one batch, once, on the host, and lands the green ones ([ADR-0173](../../design/adrs/0173-a-merge-queue-in-flai-serve-with-no-model-runs-behind-the-merge-queue-host.md)). `flai queue` says which stories it would batch, in which order, and how the batch under verification stands. `flai serve` builds, verifies, and lands the batches, while the operator has the `merge-queue` host action on ([the operators guide](../operators/index.md#the-merge-queue-host-action-stories-in-review-verified-as-one-batch-s-0399)). While it batches, your acceptance enqueues the story, so stories land only through the queue ([Accepting by hand while the queue batches](#accepting-by-hand-while-the-queue-batches)).

A story in review is eligible when all of these hold:

- its last `flai verify` passed at the head of its branch ([Verify a story before review](#verify-a-story-before-review));
- every acceptance criterion is ticked or waived ([Ticking acceptance criteria](#ticking-acceptance-criteria));
- no thread on the story or one of its tasks is open;
- no path is recorded as undoing main's change ([Accept and release](#accept-and-release));
- its change, what its branch changes from the commit it shares with main, would overwrite no uncommitted or untracked file in the main checkout outside `wip/`, `design/`, and the shared paths, which the landing commits ([ADR-0178](../../design/adrs/0178-the-merge-queue-lands-each-story-in-the-main-checkout-with-git-s-own-check.md), [ADR-0248](../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)).

The eligible stories come first, numbered in the order the queue would take them: by when each last entered review, oldest first, then by ID. Every other story in review follows, with each reason it is not eligible on a line of its own, its kind and then what to do:

```text
eligible (1)
  1. S-0001 Ship it                                        in review since 2026-09-15T21:00:00Z
not eligible (1)
  S-0002 Half done                                      in review since 2026-09-15T22:00:00Z
       verify_missing: S-0002 has no flai verify result: run flai verify S-0002 at the head of its branch
       criteria_unticked: acceptance criteria 2, 3 are unticked on S-0002: tick each one verified with flai criteria tick S-0002 <n>, or, as the operator, waive it with flai criteria waive S-0002 <n> --reason <why>
batch: none
```

| Kind | Not eligible because |
|------|----------------------|
| `verify_missing` | The story has no `flai verify` result |
| `verify_failed` | Its last `flai verify` failed. When it failed before the head of its branch moved, as after a sync, the reason says so, names both commits, and says to close it out again at the head, with the MCP tool `verify` or `flai verify S-nnnn --job` |
| `verify_stale` | Its last `flai verify` passed at a commit that is not its branch's head |
| `verify_running` | A close-out job runs at another commit than its last `flai verify` result, or it has none yet, as after a sync moved the head. It takes the place of the three above. The reason names what the last result was, the job, the head it runs at, and its step, and says the story is eligible once the job passes |
| `verify_suites` | Its last `flai verify` did not run a suite the acceptance needs, while the `verify` of the transition with the `accept` effect lists suites; the reason names them and `flai verify S-nnnn --job`, which runs them (S-0808). With such a list, only a failed tier of a listed suite, or a failed step before the tiers, is `verify_failed`; with no `verify` on that transition, no `flai verify` result holds the story |
| `branch_unread` | The head of its branch cannot be read |
| `criteria_unticked` | An acceptance criterion is neither ticked nor waived; the reason names each |
| `thread_open` | A thread on the story or one of its tasks is not resolved; the reason names each |
| `dirty_main` | Its change would overwrite uncommitted or untracked files in the main checkout outside `wip/`, `design/`, and the shared paths, which the landing commits; the reason names them and says that **Set the changes aside**, which it carries for the dashboard (the host API's `main.stash`), keeps them in a stash named for the hold. `flai queue` prints the command that frees it under the reason, `free it: git stash push -- <files>`, each path quoted for the shell. Commit the files, run the command, or press the button, and the reason clears once they are clean |
| `kluster` | The `kluster` host action is on, and its namespace was not deployed at its branch's head or, while `checks` is on, the checks run against it did not pass there; the reason names the last job and its outcome ([When a story's deploy or its checks fail](#when-a-storys-deploy-or-its-checks-fail)) |
| `workflow_file` | Its branch changes the workflow file, as its last passing `flai verify` lists the files it changed; the reason names the file. Only you accept the story, by hand, and the queue never batches it ([ADR-0301](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §7) |
| `unreadable` | Its last `flai verify` result or its kluster namespace's record cannot be read |

After a sync moves a story's head, its close-out runs again there. While it runs, the story is not listed as failing but as closing out:

```text
       verify_running: the last flai verify of S-0002 failed at its step go-test, at 1a2b3c4d5e6f, and close-out job S-0002-20261116T020000Z runs at 9f8e7d6c5b4a, at its step flai verify: S-0002 is eligible once it passes
```

The step is the close-out's: `flai verify`, `commit`, `the sync check`, or `flai stream sync`. It is left out while the job's log does not name one yet.

A story that is enqueued has `enqueued` after its line. `batch:` names the batch under verification, its step, and the suites it runs, or says `none`: `batch: S-0001, step verifying go-test, suites all`, `suites behavior, smoke` for a list, or `suites none` for a batch that runs no tier ([The batch](#the-batch)). While the next batch waits to fill, a line says so in its place: `batch fills until 10:03:00Z: 1 of 4 stories (S-0001)` ([The batch](#the-batch)). Once the batch is verified, a line under it says `result: passed`, or `result: failed at <tier>`, with when it finished and a summary: the tiers that passed, or the failing tier's first findings. A batch dropped says who dropped it, when, and why. A batch whose landing waits on main says `landing waits on main at S-nnnn since <time>: <what flai accept said>` ([Landing and sending back](#landing-and-sending-back)). A story its landing held back has a line `held back: S-nnnn, by the main checkout's uncommitted <files>; free it: git stash push -- <files>`. `outcomes` lists each story's last outcome when there is one, such as `waiting`, `left_out`, `sent_back`, `accepted_by_hand` ([The batch](#the-batch)), `landed`, `held_back`, or `failing` ([Landing and sending back](#landing-and-sending-back)), with what happened and the paths. A held queue starts with `held by <who> at <time>: no batch is built until flai queue resume`. A queue the main checkout holds says so next, with each finding ([When the main checkout holds the queue](#when-the-main-checkout-holds-the-queue)). These come from the queue's state, `.flai-cache/merge-queue/state.json` in the main checkout, kept on this host like `flai verify`'s results. With no file the queue is empty, with no batch and no outcome. With no story in review, `flai queue` says `no story is in review`.

`--json` gives `mode`, then `eligible` and `ineligible`, each story with `story`, `title`, `entered_review`, `head`, `enqueued`, and `reasons`. Each reason has `kind` and `text`, and `criteria`, `threads`, or `paths` when it names them; `dirty_main` has `command` and `actions` too, and `verify_running` has `job`, with the job's `id`, `started`, `head`, and `step`. Then come `enqueued`, each with `story`, `by`, and `at`; `held`, `held_by`, and `held_at` when the queue is held; `preflight` while the main checkout holds it, with `since`, `main`, `findings`, and `thread`, and `flai_behind` when the installed flai may be the cause ([When the main checkout holds the queue](#when-the-main-checkout-holds-the-queue)); `batch` when there is one, with `stories`, `suites`, `["all"]`, the list, or `[]`, `step`, `left_out`, each story taken out of it with its paths, `result`, `dropped`, and, once it has them, `heads`, `bisect`, and `landing`, whose `held_back` lists each story the landing held back with its `paths`, and `stalled` while its landing waits on main, with `story`, `reason`, and `at`; `window` while the next batch waits to fill, with `ends`, `stories`, and `batch_max`; and `outcomes`.

#### Enqueueing a story

A story enters the queue only when someone enqueues it; being eligible is not enough. `flai queue add S-nnnn` enqueues a story in review that is eligible, at the end of the queue, as `FLAI_AGENT`, else the `author` in your flai configuration, and when:

```text
S-0042 enqueued by alex at 2026-10-19T10:00:00Z, 1 in the queue
```

It refuses, and changes nothing, a story that is not in review, an item that is not a story, and a story that is not eligible, naming each reason as `flai queue` does, `kind: text`. Under `acceptance.mode: pull-request` it refuses every story, saying the queue runs under local acceptance only. A story enqueued already keeps its place and who enqueued it, and nothing changes. **Enqueue** on the story's review page does the same as the project's owner ([flaiover.md](flaiover.md#reviewing-a-story)).

`--by orchestrator` is the orchestrator's enqueue in place of its acceptance, with `--verified <commit>` and `--evidence <file>` (`-` reads standard input), as `flai accept --by orchestrator` takes them ([When the orchestrator accepts](#when-the-orchestrator-accepts)). `--verified` and `--evidence` are refused without it.

`flai queue remove S-nnnn` takes a story out. When the batch under verification holds it, the batch is dropped, so that the queue never lands a story no one has enqueued, and the next batch can start. It refuses a story that is not enqueued.

While the queue batches and is not held, accepting a story with `flai accept`, `flai move S-nnnn done`, or from the board enqueues it as `flai queue add` does ([Accepting by hand while the queue batches](#accepting-by-hand-while-the-queue-batches)). An acceptance that lands the story by hand, while the queue is held or with `--without-queue-tiers` or `--without-kluster`, takes it out of the queue, and drops the batch that holds it. Its outcome is `accepted_by_hand`.

#### Accepting by hand while the queue batches

While the queue batches and is not held, your acceptance of a story in review enqueues it, and lands nothing ([ADR-0225](../../design/adrs/0225-while-the-merge-queue-batches-and-is-not-held-the-operator-s-acceptance-of-a.md)). This holds for `flai accept S-nnnn`, `flai move S-nnnn done`, and the board's accept and move to done. The story is enqueued as `flai queue add S-nnnn --by <you>` does: nothing is merged, moved, or dropped, and the story stays in review. The queue lands it as you once its batch passes, or sends it back if the batch fails with it ([Landing and sending back](#landing-and-sending-back)). So stories land only through the queue, and your acceptance never drops a batch under way.

```text
enqueued S-0042 in the merge queue at position 2 as alex, and it stays in review: the merge queue batches, so it lands the story once its batch passes; nothing merged, moved, or dropped, and flai queue shows it (--without-queue-tiers lands it by hand now)
```

A story enqueued already, or in the batch under way, is answered so, and nothing changes. A story the queue finds not eligible is refused, with each reason, as `flai queue add` refuses it. With `--json` the answer has `queue`: `enqueued` (whether this acceptance enqueued it), `batch` (the batch under way that holds it), `position`, `by`, and `at`.

Three ways land a story by hand while the queue batches:

- hold the queue first, `flai queue hold` ([Holding the queue](#holding-the-queue));
- `--without-queue-tiers`, which lands it without the `queue` tiers (below);
- `--without-kluster`, which lands it without its kluster deploy ([When a story's deploy or its checks fail](#when-a-storys-deploy-or-its-checks-fail)).

A landing by hand takes the story out of the queue and drops the batch that holds it. `--dry-run` previews a landing by hand.

An acceptance by hand runs no test tier. While the queue can batch, the close-out leaves to the batch each `queue` tier whose `when` does not match the story ([Tiers left to the merge queue](#tiers-left-to-the-merge-queue)), so a story you land by hand may not have run them. Your acceptance by hand therefore waits for them ([ADR-0221](../../design/adrs/0221-while-the-merge-queue-can-batch-a-hand-acceptance-is-refused-until-the-queue.md)). This holds for every landing by hand but the orchestrator's and the queue's: `flai accept`, `flai move S-nnnn done`, and, while the queue is held, the board and the dashboard. It is refused, before anything is merged, until the story's last `flai verify` passed at its branch's head and ran every `queue` tier that it selects and the acceptance's gates judge, none left `queued` and none failed.

The refusal is the blocker `queue_tiers`. It names the tiers and three ways out:

```bash
flai verify S-0042 --all                       # run the queue tiers; reuses what the close-out passed
flai queue add S-0042                          # or enqueue it, and the batch runs them
flai accept S-0042 --by alex --without-queue-tiers   # or land it without them, recorded in its Notes
```

`flai accept --dry-run` and the dashboard's Accept dialog list the blocker, since they preview a landing by hand, even while the acceptance would enqueue the story. With `--json` it is in `queue_tiers_blocker`, and `queue_tiers` and `queue_tiers_why` say which tiers did not run and why.

`--without-queue-tiers` is for a change the tiers cannot bear on, such as a documentation-only story. `flai accept` and `flai move S-nnnn done` take it, and the board and the dashboard do not. The acceptance writes, with its commit, a `### Accepted without the queue tiers` section in the story's `## Notes`: the tiers that did not run, or why when no report at the head names them, who accepted, and when. It is refused with `--by orchestrator` and with `--batch`. While the queue does not batch, it changes nothing. While it batches, it lands the story by hand in place of enqueueing it, and once the tiers ran it writes no such section.

#### Holding the queue

`flai queue hold` holds the queue: no new batch starts, and a verified batch is neither landed nor bisected. A batch under verification when you hold it finishes, and is landed or bisected as it finishes. The enqueued stories keep their places. Who held it and when are recorded, and `flai queue` shows them. While the queue is held, your acceptance lands a story by hand rather than enqueueing it ([Accepting by hand while the queue batches](#accepting-by-hand-while-the-queue-batches)). `flai queue resume` lets the queue build batches again. Each leaves a queue that is already so as it is: a second hold keeps who held it first. The **Hold** switch on the board's merge queue panel does the same ([flaiover.md](flaiover.md#board)).

Each of `add`, `remove`, `hold`, and `resume` prints one line saying what changed, or that nothing did and why. `--json` gives `{action, story, changed, by, at, state}`: the action, the story when there is one, whether the state changed, who made the change and when, and the queue's state after it.

#### When the main checkout holds the queue

Before it builds a batch, the queue checks the main checkout for what a landing would fail on there ([ADR-0234](../../design/adrs/0234-before-it-builds-a-batch-the-merge-queue-runs-the-landing-s-preflight-on-the.md)). This is the landing's preflight. It runs two checks:

| Check | What holds the queue |
|-------|----------------------|
| The lint the landing runs, the tiers with a `fix_command`, over the main checkout's uncommitted files that a landing commits, those under `wip/`, `design/`, and the shared paths; it leaves the rest ([Landing and sending back](#landing-and-sending-back)) | What the fix leaves. The queue runs the fix on copies of the files in a scratch worktree, `.flai-cache/worktrees/merge-queue-preflight`, and lints them there, so a finding the fix clears holds nothing. A finding on a file outside `wip/` holds the queue only when an enqueued story changes that file, since the landing leaves every other such file uncommitted ([ADR-0328](../../design/adrs/0328-an-acceptance-leaves-uncommitted-and-names-a-file-of-the-main-checkout-s-shared.md)) |
| `flai check` on the main checkout | Each error-level finding, but one on an uncommitted file outside `wip/`, `design/`, and the shared paths, which a landing leaves as it is. A warning never holds the queue |

The preflight changes none of your files. On a finding, the queue holds itself: it builds no batch and runs no tier. This hold is not yours: `flai queue hold` and `flai queue resume` neither set nor clear it, and while it alone holds the queue your acceptance still enqueues the story. `flai queue` shows it, with a line per finding, its file and line, rule, message, and the tier or `flai-check` that found it:

```text
held by the preflight since 2026-11-01T09:00:00Z: no batch is built until the main checkout is clean of these, and the queue resumes on its own; thread TH-0007
  wip/kanban/tasks/T-0001-x.md:12 MD051: Link fragments should be valid (markdown)
```

`flai serve` opens one thread to the operator on `system-flow.yaml`, `The merge queue is held: the main checkout has files a landing would fail on`, naming each file and finding; the line above names it once it is open. `flai board --json` carries the hold as `queue.preflight`, and the board's merge queue panel shows it ([flaiover.md](flaiover.md#board)).

To clear it, fix the files it names in the main checkout, or commit or discard them. You need not resume anything.

The `flai check` the preflight runs is the installed flai's, which flai serve runs. When main's flai sources are newer than the installed flai, its check can report files that are right ([ADR-0311](../../design/adrs/0311-the-merge-queue-s-preflight-checks-main-again-with-a-flai-built-from-main-when.md)). So when it finds an error and main has commits under the manifest's `flai` sub-project, or anywhere in the tree when there is none, that the installed flai was not built from, the preflight checks main again with the manifest's `flai.command`, such as `scripts/flai.sh`. It holds only on what that check finds, and trusts it only when that command's flai is not behind main itself. When it cannot settle it that way, because there is no `flai.command`, the command gave no result, or its flai is behind too, the hold names the cause, `flai_behind` in `--json`. `flai queue` and the thread then say the findings may be the installed flai's rather than the files'. They name the installed flai's version and commit, how many of main's flai commits it lacks, the newest flai release, and why the second check did not settle it. The remedy is not to fix the files: publish the release with `flai release --pending` and install it with `flai host upgrade`. The first look after the install that finds main clean clears the hold. A hold that names no cause is a hold on the files.

The thread carries these steps as buttons, which the dashboard draws beside its words ([ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). While the installed flai is behind, it carries **Publish** (`publish.run`) and **Upgrade flai** (`host.upgrade` with no version, which installs the newest release). For each tier whose finding names no file, it carries **Run the tier** (`test.run`). Its words name the buttons and give no command to type. The other threads `flai serve` writes for the operator about the merge queue, the validating lane, the curator, the forge, and a story's rebase carry their steps the same way, as do its refusals to start a strategic agent whose host action is off ([The buttons on flai serve's threads and refusals](../operators/index.md#the-buttons-on-flai-serves-threads-and-refusals-s-1034)).

While the hold stands, `flai serve` runs the preflight again on any change in the main checkout's manifest, `design/`, `docs/`, or `wip/`, on a move of main's head, and at least every 30 seconds. The look that finds main clean clears the hold, resolves the thread, and builds the batch.

#### The batch

With the `merge-queue` host action on, `orchestration.permissions.accept_reviews` on, and `acceptance.mode: local`, `flai serve` looks at the queue every 30 seconds, and at once when work items or threads change. It takes up to `merge_queue.batch_max` enqueued stories that are eligible, 4 unless set ([settings](../operators/settings.md#project-manifest)), in the order they were enqueued. Before it builds their batch, it runs the landing's preflight on the main checkout ([When the main checkout holds the queue](#when-the-main-checkout-holds-the-queue)).

With fewer than `merge_queue.batch_max` such stories, it waits for more, so that stories enqueued close together share one verification ([ADR-0226](../../design/adrs/0226-the-merge-queue-waits-merge-queue-coalesce-3-minutes-by-default-from-the.md)). The window opens when the earliest of them was enqueued and lasts `merge_queue.coalesce`, 3 minutes unless set. When it ends, or once `merge_queue.batch_max` stories are enqueued, the batch is built, within 30 seconds, the time between looks. A story keeps the time it was enqueued: one enqueued while a batch ran, or left enqueued after a batch was dropped or landed, opens no new window, so its batch may be built at once. `merge_queue.coalesce: 0` builds each batch at once. While the window is open, `flai queue` prints `batch fills until 10:03:00Z: 1 of 4 stories (S-0001)` in place of `batch: none`, `flai queue --json` and the board carry it as `window`, and the board's merge queue panel shows it ([flaiover.md](flaiover.md#board)).

It builds them into one batch in its own worktree, `.flai-cache/worktrees/merge-queue`, on a branch `merge-queue/<id>`: the main branch, then a copy of each story's commits rebased onto the one before. Your story branches never move. When a story's rebase stops, the batch settles the stop as sync does: it merges the issue files and the shared, design, and docs markdown files, writes `summary.md` and the ADR index again, and continues ([Story branches](#story-branches)). A story whose every stop it settles stays in the batch. A stop it cannot settle takes the story out of the batch, with an outcome by where the paths it could not settle lie ([ADR-0175](../../design/adrs/0175-a-rebase-that-stops-on-a-markdown-file-inside-the-manifest-s-shared-paths.md)):

| Outcome | The paths | What happens |
|---------|-----------|--------------|
| `waiting` | All inside `claims.shared` | The story stays enqueued, and `flai queue` shows it waiting with the paths. It is never sent back for them. The queue tries it again once main or its branch moves: sync it, or let the story ahead land. |
| `left_out` | Any outside `claims.shared` that a story ahead of it in the batch changed | The story stays enqueued, and is not taken again until main or its branch moves. flai messages it from each such story ahead, in the two stories' conversation, about those paths, as a conflict found at sync is told ([Messages between stories](#messages-between-stories)). The two agents agree who changes what. |
| `sent_back` | Any outside `claims.shared` that no story ahead changed | The conflict is with main itself. flai moves the story back to in-progress, with the paths as the reason, and takes it out of the queue. Its agent syncs it and moves it to review again. |

`flai serve` then verifies the batch once, with the tiers `flai verify` selects for the paths the batch changes against main ([Verify a story before review](#verify-a-story-before-review)), of them those of the suites the workflow file's `verify_at.batch` lists ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §6). Under `all` it runs every one, the `queue` tiers included, which a story's own `flai verify` leaves to the batch while the queue can batch ([Tiers left to the merge queue](#tiers-left-to-the-merge-queue)). A `queue` tier a story's close-out ran because its `when` matched runs here again, on the merge of the batch. So no story the queue lands lands without the `queue` tiers of the batch's suites.

The suites come from the main checkout's workflow file, `design/workflows/board.md`, read when the batch is built, not from the batch's, so a story cannot change what its own batch runs. A project with no file, or a file that gives none of `verify`, `runs`, and `verify_at`, runs every suite at the batch, as before. A file that gives one of those keys but no `verify_at.batch` names no suite for the batch: the batch runs no tier, and passes ([Suites a step needs and runs](../../design/system/workflow.md#suites-a-step-needs-and-runs-adr-0312)). The batch records its suites in the queue's state, and each bisection step runs those, whatever the file says by then. `flai queue` names them on the batch's line. Each tier runs with `MERGE_QUEUE_STORIES` set to the batch's stories, comma-separated in batch order, and with no `CLOSE_OUT_STORY`: `scripts/check.sh`, `scripts/lint-md.sh`, and the integration checks scope to those stories as a close-out's scope to its story, and record no issue, so a finding on main outside every one of them fails no batch (S-0464, [ADR-0183](../../design/adrs/0183-the-merge-queue-s-batch-and-each-bisection-step-run-their-tiers-with-merge.md)). Each bisection step runs with the stories it verifies. The batch's step moves through `building`, `rebasing S-nnnn`, `verifying`, `verifying <tier>`, and ends `verified` or `failed`. A story's own `flai verify` result is not changed.

Under `acceptance.mode: pull-request` the queue does not run. The forge's required checks gate each story ([The acceptance waits for the pull request](#the-acceptance-waits-for-the-pull-request)), and a batch rebases each one, so every landing would stop. `flai queue` says so in one line and lists no story; `--json` has `off` true and `off_reason`.

`flai board` shows the queue on one line under the review column, `queue: S-0001, S-0003; batch: none`, or `queue off under acceptance.mode pull-request`. Under it comes one line for each story the main checkout's uncommitted files hold back, `held back: S-nnnn by the main checkout's uncommitted <files>; free it: <command>`. `flai board --json`, the MCP `board`, and `flai serve`'s `board.get` carry the whole of `flai queue --json` as `queue`, and the dashboard's board marks each card in review from it ([flaiover.md](flaiover.md#board)). When flai cannot read the queue, it logs a warning and leaves the queue off the board, which is shown as before.

#### Landing and sending back

Once a batch is verified, `flai serve` lands it or bisects it, with no one in between ([ADR-0176](../../design/adrs/0176-the-merge-queue-lands-each-story-of-a-passing-batch-through-flai-accept-batch.md)).

A batch that passed lands each story in queue order, one at a time. Each landing runs `flai accept <story> --by <who enqueued it> --batch <id>`, the same acceptance as yours: merge, done, archive, commit. The batch's step is `landing S-nnnn`, and the story's outcome is `landed`. `flai accept --batch` refuses, merging nothing, unless the queue's batch is the one named and not dropped, the story is the next it lands, the story's branch is still at the head the batch verified, main is where the last landing left it, and the main checkout does not hold the queue. It is refused beside `--verified` and under `acceptance.mode: pull-request`.

`flai accept --batch` commits the main checkout's uncommitted files under `wip/`, `design/`, and the shared paths, as every acceptance does ([Accept and release](#accept-and-release)), and leaves the rest as they are: out of the lint fix and out of the acceptance commit, and `--dry-run` says so. The merge moves main and the checkout's files together, so the checkout is never left behind main ([ADR-0178](../../design/adrs/0178-the-merge-queue-lands-each-story-in-the-main-checkout-with-git-s-own-check.md)). A story whose change would overwrite one of those files, which became dirty after the batch was built, is held back: the landing records it under `held_back` with the files, its outcome is `held_back`, it stays enqueued, and the rest land in queue order. `flai serve` logs `merge queue story held back; its change would overwrite uncommitted files in the main checkout` with the story, the files, and the command that frees it. A hand `flai accept --batch` of the story is refused, naming the files and carrying **Set the changes aside** for them. The next batch takes it once the files are clean.

The orchestrator's landing needs no `--evidence`: it takes the evidence the orchestrator enqueued the story with ([strategic-agents.md](../../design/system/strategic-agents.md#accepting-a-story-s-0221)).

A batch that failed is bisected to the first story it fails with. Main itself counts as passing. Each step verifies main with the batch's first stories, at the last one's rebased head in the batch, and halves what is in doubt. The step reads `bisecting 2 of 4`, then `bisecting 2 of 4, verifying <tier>`, and ends `bisected`. Then:

- the failing story moves back to in-progress, by `flai`, with the reason `merge queue batch <id> fails with S-nnnn at <commit>: <what failed>` in its notes;
- a thread on it by `flai serve`, `Merge queue batch <id> fails with S-nnnn at <tier>`, says what failed, at which commit, and what to do, and carries **Close out again** (`verify.run`) and **Enqueue S-nnnn** (`queue.add`) for the operator who takes the story through in place of its agent;
- it leaves the queue, with the outcome `failing`;
- the stories before it land as above, with no verification of their own: the bisection's step that passed with them is theirs; those after it stay enqueued for the next batch.

With the `agent` host action on, `flai serve` starts the story's agent again, told the thread, when flai serve ran its last agent. To fix it, work on its branch, run `flai verify`, move it to review, and enqueue it again with `flai queue add`. The move back to review resolves the thread once the branch is at a new commit, so the story is eligible again. At the commit that failed, the thread stays open and the move is refused.

When the main branch moves while a verified batch waits, other than by the batch's own landing, as when you land a story by hand, the batch is dropped and the next batch is built from the new main. flai's own commits under `wip/`, such as its replans, do not drop it: a batch lands over commits that change only `wip` paths none of its stories change, without being verified again. A commit outside `wip/`, or one that changes a `wip` path a story of the batch changes, still drops it ([ADR-0282](../../design/adrs/0282-a-verified-merge-queue-batch-lands-over-main-s-commits-that-change-only-wip.md)). `flai stats` counts the batches dropped each week.

A landing that fails runs the preflight ([When the main checkout holds the queue](#when-the-main-checkout-holds-the-queue)). When it finds something, the failure is the main checkout's, not the stories'. The batch is kept, its landing waits on main, the main checkout holds the queue, and nothing lands. Once a look finds main clean, the landing goes on from the next story not landed, from the commits the batch verified, with no tier run, and the host's journal says it landed again without a new verification. When the preflight finds nothing, or main moved meanwhile, the batch is dropped, and the stories not landed are batched again.

The queue keeps an event log, `.flai-cache/merge-queue/events.jsonl` in the main checkout: a line for each story enqueued, landed, sent back, or taken out, for each batch built, verified, and bisected, and for each bisection step verified, which `flai stats` reads ([Flow metrics](#flow-metrics)). It also has a line when the main checkout's hold begins or its findings change (`preflight_held`), when it clears (`preflight_cleared`), and when a landing that waited on main goes on (`landing_resumed`); `flai stats` does not count these. A line it cannot append is a warning, and the queue goes on.

The send-back thread quotes what failed in full: the failing tier's findings as `flai verify` prints them, every line, a plain tier's failure lines and the tail of its output among them, up to 8,000 characters, and says where the whole output is (S-0457). Each tier the queue runs writes its whole output to `<tier>.log` in `.flai-cache/merge-queue/batches/<batch id>/` in the main checkout, and each step of a bisection to `step-<n>/` below it; the result in `state.json` names that folder as `log`, and its `findings` hold what the thread quotes. The folders outlive the batch's worktree, and the queue keeps the newest 20 batches' folders, removing older ones as it builds a batch. `flai verify` and `flai test` write no such logs.

### Whether a release is due

```bash
flai release --evaluate          # is the release policy met, and on what figures
flai release --evaluate --json
flai release --evaluate --require-met   # the same, then exit 2 unless the policy is met
flai release --evaluate --require-met --judged "the editor epic is whole and tested"   # under judgement, with the reason
```

`flai release --evaluate` says whether the project's release policy, `orchestration.release` in `system-flow.yaml` ([settings](../operators/settings.md)), is met, why, and the figures it rests on. Like `flai order --by` ([Ordering by a policy](#ordering-by-a-policy)), it is the orchestrator's arithmetic, kept in flai so that you and the dashboard get the same answer with no agent running. It weighs the stories accepted and not yet released, the ones `flai release --pending --dry-run` would publish: how many there are, and their cost of delay values per week added up.

| Policy | Met when |
|--------|----------|
| `threshold` | The summed value of the stories waiting is at or over the policy's `value`, or their count is at or over its `count`. A story with no value counts toward the count, adds nothing to the sum, and is named. With nothing waiting it is not met. |
| `theme` | Every story of the policy's `epic`, or of its `tag`, cancelled ones aside, is accepted, and at least one of them is not yet released. The ones not yet accepted are named. |
| `judgement` | A judgement is given with `--judged "<reason>"` and at least one story is waiting: whether to release is the orchestrator's call, or yours, and the reason says why. With no reason, or an empty one, it is not met. This is the default. The orchestrator's `release_publish` weighs its reason the same way ([ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md)). |

It tags, bumps, commits, and pushes nothing; publishing is still `flai release --pending`. So it takes no item and refuses `--apply`, `--pending`, `--dry-run`, and `--deliver`. With `--require-met` it exits 2 with the evaluation's reason when the policy is not met, so a script or a formula step stops there (S-0423). `--judged` gives it the judgement: under `judgement` a reason meets the policy while a story is waiting and `whole_epics` holds nothing back, and under `threshold` and `theme` it changes nothing. Both are refused without `--evaluate`. The dashboard reads the same answer through `flai serve` (`release.evaluate`), and agents through the MCP tool `release_evaluate`. A sub-agent and the planner may run it as a read.

With `orchestration.release.whole_epics` set, no policy is met while a story waiting belongs to an epic in neither review nor done. Those stories are listed under `held by epic:` with their epics and the epics' status, and in `held_by_epic` with `--json`. Under `judgement` they are what the orchestrator must not publish. A story with no epic is never held.

### When the orchestrator publishes

With `orchestration.permissions.publish` on ([Running the orchestrator](#running-the-orchestrator)), the orchestrator publishes for you, by the release policy ([ADR-0094](../../design/adrs/0094-with-publish-on-the-orchestrator-publishes-only-through-release-publish-by-its.md)). Turning the permission on is your asking: agents still publish only when you ask. After each acceptance, its own or another's, it evaluates the policy. Under `threshold` or `theme` it publishes when the policy is met. Under `judgement` it publishes when it judges the unreleased work coherent and complete, and says why. Under every policy it never publishes a batch `whole_epics` holds back. Each release publishes everything accepted and not yet released, as the board's Publish does.

It publishes with one call of the MCP tool `release_publish`, giving the figure that was met, or under `judgement` its reasoning, as the reason ([ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md)). It makes no story, task, branch, or worktree. The tool, on the host:

1. Fetches the remote's branch and tags into the main checkout, from the remote the branch tracks, else `origin`. A project with no remote fetches nothing and publishes locally.
2. Weighs the release policy again, under `judgement` with its reason as the judgement.
3. Publishes only when the policy is met and something is pending, with `flai release --pending --require-pending`, as the board's Publish does, never forced.

When another publish, such as your own by hand, already released what was pending, it publishes nothing, changes nothing, and answers `released: false` with `covered_by`, each component's newest release, the one that covered the work. That is no refusal: it logs which release covers each component and asks you nothing. Until S-0837 each publish was a story, the `publish` formula's instance; that formula is retired.

`flai guard` refuses it `flai release` other than `--evaluate`, `flai push`, `git push`, and `git tag`, whatever its permissions. `release_publish` refuses, changing nothing:

| When | It says |
|------|---------|
| Nothing is accepted and not yet released | That there is nothing to publish |
| `whole_epics` holds the batch back | Each story held, its epic, and the epic's status |
| Under `threshold` or `theme`, the policy is not met | The policy and its figures |
| Under `judgement`, it gives no reason | That the call needs its reason |
| The `push` host action is off | That `publish.run` needs it, and `flai serve enable push` |
| The fetch fails | git's words, and that nothing was published |
| The remote has release tags this clone lacks, or its branch moved | flai's own message, beginning `conflict:`, with what to run |
| A suite `verify_at.publish` names fails, or cannot be run | flai's own message, beginning `publish refused:`, naming the tier, its suite, and the log |

What it leaves for you to read:

| What | Where |
|------|-------|
| The run | `flai serve journal`: method `mcp.release_publish`, by `orchestrator`, with the policy and its reason before the outcome |
| Each release | `wip/agents/orchestrator.md`, under `## Log`: the policy, its figures or its reasoning, the versions and tags, and the items bundled |
| Each batch another publish covered | The same log, with the release that covers each component |
| Each decision not to publish | The same log, with the evaluation's figures |
| Each refusal | The same log, and a thread to you on `system-flow.yaml`, with the refusal and what fixes it. It does not try again until you answer the thread or the next story is accepted |

[Publishing a release](../../design/system/strategic-agents.md#publishing-a-release-s-0222) has the whole of it.

## Upgrade to a newer template

```bash
flai upgrade --dry-run      # which version, and what would change
flai upgrade                # the newest release; interactive: keep, replace, or diff each conflict
flai upgrade --ref 1.0.60   # a version you choose, recorded in system-flow.yaml
flai upgrade --keep-all     # scripts and CI: never overwrite a project edit
flai upgrade --relock       # a project assembled by hand: record the current files at this version
flai upgrade --var team=billing   # a variable the template added, or a new value for one
```

### Which version an upgrade applies

The version a project is at is the one `system-flow.lock.yaml` recorded, or `system-flow.yaml`'s when there is no lock. `flai upgrade` starts by saying which version it applies and why, on one line such as `template v1.0.60 at 1.0.60: the newest release`; `--json` has it in `target`.

- **`--ref`** wins. It names a branch, a tag, or a commit, and a release's version finds its tag: `--ref 1.0.60` applies `v1.0.60`. It is recorded as `template.ref` in `system-flow.yaml` and in the lock.
- **With no `--ref`**, a git template is taken to its newest release, its newest `vX.Y.Z` tag, when `template.ref` in `system-flow.yaml` follows releases: empty, the template's default branch (`main`), or a release tag. Older projects, which record `main`, and those `flai new` and `flai import` make now, which record a release tag, follow releases with no edit. The version applied is recorded as `template.ref` and `template.version` and in the lock. A recorded tag does not hold a project back: the next upgrade takes the newest release again.
- **A `template.ref` naming another branch, or a commit**, is used as given, and a branch is fetched again first. So is a template with no version tags. A local template directory is used as it is, and `--template` with no `--ref` takes that template's default branch.
- **When flai cannot list the template's tags**, as offline, an upgrade with no `--ref` stops and says to check the network or pass `--ref`.

To choose a version by editing `system-flow.yaml`, set `template.ref` to its tag, or `template.version` to its version, and run `flai upgrade`. An edit that names the newest release is applied. One that names another release makes flai ask, in a terminal, which to apply: the version `system-flow.yaml` names, the newest release, or nothing, leaving the project where it is. Without a terminal, or with `--yes`, it changes nothing and exits 1, naming both versions and the `flai upgrade --ref <tag>` that applies each. `--dry-run` says it would ask (`would_ask` in `--json`). A `template.version` that no release tag has is refused, listing the releases. The version applied, chosen or not, is recorded in `system-flow.yaml` and the lock, so you are not asked again; choosing nothing records nothing, and the next upgrade asks again.

### What an upgrade changes

`flai new` and `flai import` write `system-flow.lock.yaml`, a hash of every file the template rendered. On upgrade each template path is classified: **add** when the project lacks it, **merge** for files with the baseline marker such as `CLAUDE.md` and the conventions (template text above the marker, yours below; `topics` you set on a convention's front matter stay yours, and a convention whose topics you left as the template gave them takes the new template's), **replace** when your copy still matches the lock, **unchanged** when identical, otherwise a **conflict** that you decide. Without a lock every difference is a conflict, which is what `--relock` fixes. A dirty git tree is refused unless `--force`, so an upgrade is one reviewable diff, and the manifest's template version is updated only when no conflict is left undecided. Kept conflicts stay divergent and come back next time; replace them or add your rule below a marker instead.

When the template stops shipping a file, upgrade removes your copy if you have not changed it since the lock recorded it, and drops it from the lock ([ADR-0316](../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md) §5). The summary says `removed N files the template no longer ships: <paths>`, and `--json` lists them in `removed`. A copy you changed, or one the lock has no hash for, is left: `--dry-run` lists it as `retain <path>: <why>`. Delete it yourself if you do not need it. The first such file is `design/workflows/formulas/publish.md`.

The board's workflow file, `design/workflows/board.md`, is the one exception ([ADR-0307](../../design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)). Upgrade adds it to a project that lacks it, and never writes it once the project has one, whatever its content or the lock. When the template's baseline changed since the lock recorded it, the file is listed as **keep** and upgrade says `the template's baseline design/workflows/board.md changed: the project's file is kept, carry the change over to it in a story`. When the template's board has a state the project's lacks, by name or alias, the line goes on to name it, with its kind and whether it has a WIP limit: `the template's board gained the state validate (a waiting state with a WIP limit), which the project's board lacks: carry it over in a story`. The new lock records the new baseline, so it says so once per change. Carry the change over in a story you accept ([change the board](../operators/runbooks/change-the-board.md)).

The lock also records the value of every template variable, and upgrade renders with them, so a variable your template's fork added keeps its value. The project's name, key, description, owner, and repository URL come from `system-flow.yaml`; edit them there. A variable the new template version adds takes its default, which the upgrade names, or the value you give with `--var`. `--var` also changes a recorded value, and on a project already at the template's version it re-applies that version. A required variable with no value is named and nothing changes: run the upgrade again with `--var name=value`. A project made by an older flai has no recorded values, so its first upgrade names the variables that took their default; pass `--var` for any whose value it was made with differs.

### Each line's provenance

```bash
flai upgrade diff                    # each file the upgrade would change, with its lines counted per class
flai upgrade diff CLAUDE.md          # one file: each line with where it came from, then its blocks
flai upgrade diff CLAUDE.md --json   # the same as data
```

`flai upgrade diff` shows what an upgrade would make of each file, line by line, and changes nothing ([ADR-0398](../../design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md)). It takes `--ref`, `--template`, and `--var` as `flai upgrade` does. It compares three versions of a file: the base, which is the template version your project is at, rendered again from what `system-flow.lock.yaml` records; your file; and the new template's file. It merges your changes over the new template against the base, as `git merge-file` does, and gives each line of the result a class:

| Class | The line |
|-------|----------|
| `template` | comes from the new template and you did not change it, new lines included; `~` marks a line that moved |
| `project` | you added or changed it, and the result keeps it |
| `project-dropped` | you added or changed it, and the result drops it; shown with `-` for its line number, since it is not in the file |
| `template-dropped` | the new template has it, and the result drops it; shown with `-` too |
| `conflict` | you and the template both changed it at the same place; the template's text stands until someone settles it |

Each conflict, and each run of dropped lines, is a block, listed after the lines with its base, template, and project text. Lines that both you and the template hold are matched however they were indented, rewrapped, or moved, so they are never a block. For a file both changed at one place, with a local template, the output reads:

```text
plain.txt: conflict, 9.9.9 -> 10.0.0
base: none: the template is a local directory, which holds only its current version
lines: 1 template, 1 conflict

   1 conflict           #1  | verbatim v2
   2 template               | the shared tail of the file

block 1: conflict, after line 0
  base: (none)
  template:
    verbatim v2
  project:
    edited by the project
```

A file has a base only when the old template renders it to the hash the lock recorded. No file has one when there is no lock, when the template is a local directory, which holds only its current version, or when the lock's ref is gone from the template's remote; the header says which. With no base, a run only one side holds is kept, as `template` or `project` lines, and only a run where your file and the template hold different lines at the same place is a conflict. The board's workflow file, which upgrade never writes, is shown as your file, classed against the template's. `--json` gives `path`, `class`, `from_version`, `to_version`, `base`, `file_base_reason`, `lines`, `blocks`, and `counts`; with no path, `files`, each with its `path`, `class`, and `counts`.

### An upgrade on its own branch

```bash
flai upgrade start                # the upgrade on its own branch and worktree; takes --ref, --template, and --var
flai upgrade status               # each file with its status, its class, its lines per class, and its blocks open and merged
flai upgrade status CLAUDE.md     # one file's blocks as start left it, each with its decision and note, then its lines on disk
flai upgrade resolve CLAUDE.md 1 --note "kept the project's build line"   # record how a block was settled
flai upgrade resolve Makefile 2 --open --note "both renamed the test target"   # leave a block open, saying why
flai upgrade approve CLAUDE.md    # approve a file as it is in the worktree
flai upgrade approve --all        # every pending file
flai upgrade finish               # land the upgrade on main in one merge commit
flai upgrade abandon              # end the session and leave main as it was
```

A session runs an upgrade without touching main until you finish it ([ADR-0398](../../design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md)). `flai upgrade start` refuses while a session is open or the main checkout has uncommitted files outside the folders flai writes, naming them. It cuts the branch `template-upgrade/v<to>` from main, adds its worktree at `.flai-cache/upgrade/worktree`, applies the new template there as `flai upgrade --replace-all` does, and commits that as the branch's first commit. Each file the upgrade changed starts pending. The session's state is `.flai-cache/upgrade/session.json`, and beside it are each file's base, new template, and project copies, under `base/`, `template/`, and `project/`; none of it is committed. Every subcommand works on the main checkout, from wherever in the repository you run it.

`flai upgrade start` also refuses in two more cases, and changes nothing ([ADR-0418](../../design/adrs/0418-a-template-upgrade-session-starts-and-finishes-only-on-the-project-s-main.md)):

- **The main checkout is not on the project's main branch.** The refusal names the branch checked out, main, and the way back. Main is the first that exists of the local branch origin's default names, `main`, `master`, and the branch checked out. When origin's default names the wrong branch, set it with `git remote set-head origin <branch>`.
- **A branch is in the way of `template-upgrade/v<to>`.** Git cannot make that branch beside one named `template-upgrade`. The refusal gives the `git branch -m` that renames it.

[The migration runbook](../operators/runbooks/migrate.md#when-start-or-finish-says-the-main-checkout-is-not-on-main) has the steps back to main, in order.

The start takes the template's file wherever you had changed it, so settle what the project needs back in the worktree before you approve a file: `.flai-cache/upgrade/project/<path>` holds your file as main had it, and `flai upgrade diff <path>` in the main checkout shows each line's provenance. `flai upgrade approve` records a file as it is on disk; a file changed after its approval goes back to pending.

Each place where the start took the template's text over yours is a block. `flai upgrade status <path>` lists a file's blocks as `flai upgrade start` left it: each block's number, its kind, its base, template, and project text, and its decision, then the file's lines as the worktree holds them now, each with its class. The blocks are classed from the copies start kept, so a block keeps its number however the worktree's file is rewritten. `flai upgrade resolve <path> <block> --note "<how>"` records a block as `merged`, with the note, who resolved it, and when, in `session.json`. With `--open` the block stays open, and the note says why it is left for you. An empty note is refused, and resolving a block again replaces its decision. A decision whose block no longer matches is listed by `status <path>` as stale and applied to no block. `flai upgrade status` counts each file's blocks open and merged, and the session's in its header.

With the `template-upgrade` host action on, `flai serve` starts the merger, a built-in role, once for each session you start ([The template-upgrade host action](../operators/index.md#the-template-upgrade-host-action-the-merger-s-1018)). It reads each file's base, template, and project copies, rewrites the worktree's file so that your project's own changes, such as its build and test commands, hold over the new template, and records each block with `flai upgrade resolve`. It leaves open, with a note, each block where you and the template changed the same lines in ways only you can choose between, and every block in `.claude/` or `.mcp.json`. It edits only files in the worktree, and commits, approves, finishes, and abandons nothing: review its merge with `flai upgrade status <path>`, settle what it left open, then approve and finish. Its activity is in `wip/agents/merger.md`.

`flai upgrade finish` refuses while a file is pending, naming it, and while the main checkout is not on the project's main branch, leaving the session open. It commits the worktree on the branch with the manifest's template fields and the lock, and merges main into the branch if main moved since the start; a path that conflicts goes back to pending, so resolve it in the worktree, approve it, and finish again. It runs `flai check --strict` on the worktree, then lands the branch with `git merge --no-ff` in one commit, `chore: upgrade the template from v<from> to v<to>`, whose body lists the paths added, merged, replaced, removed, and settled by hand; each `--trailer` ends it with a line. It removes the worktree and the branch, keeps the session in `.flai-cache/upgrade/finished/v<to>.json`, and pushes nothing. `flai upgrade abandon` removes the worktree, the branch, and the state, and changes nothing on main. `flai upgrade` with no subcommand upgrades the working tree in place, as above.

### Settling a block

```bash
flai upgrade block CLAUDE.md 2 --restore    # put back the lines the merge dropped
flai upgrade block Makefile 1 --approve     # keep the block as it is on disk
flai upgrade block CLAUDE.md 1 --say "keep the project's build line and the template's new test line"
```

A block is one place in a file where the merge dropped lines or met a conflict. You name it by its file and its number, as `flai upgrade status <path>` lists the file's blocks. The number stays the same for the whole session, however the worktree's file is rewritten. Each action records who took it and when, and `--json` prints what it recorded.

- **`--restore`** writes the dropped lines back at the block's place in the worktree's file. For a conflict or a dropped project line, those are your project's lines; for a dropped template line, they are the template's. It records the block `restored`. A file you had approved goes back to pending when the restore changes it.
- **`--approve`** changes nothing on disk and records the block `approved`: you accept the block as it stands, whether that is the merge's text or the loss of the lines the merge dropped.
- **`--say`** adds a message to the block's conversation and leaves its decision as it is. The conversation is kept in `.flai-cache/upgrade/conversations/<path>/<block>.jsonl`, beside `session.json`, and is never committed.

A block whose decision is `merged`, `restored`, or `approved` is settled. Its lines count as `settled`, shown in gold on the dashboard, in `flai upgrade status`. `flai upgrade status <path>` lists each block's decision and its conversation, each message with its author and time, and the header counts the blocks restored and approved when there are any.

With the `template-upgrade` host action on, the merger answers what you say. When the last message on a block's conversation is not the merger's, `flai serve` starts the merger again. The merger reads the conversation and replies on it. When you ask for a change, it rewrites the block in the worktree and records the block with `flai upgrade resolve`. With the action off, your message is kept, and nothing answers it. The merger only talks: restoring and approving a block are yours.

`flai upgrade approve <path>` does not wait for a file's blocks to be settled. It approves the file as it is on disk, open blocks included.

### A story's rebase merge

```bash
flai upgrade status --story S-0042                       # the story's merge, its files, and their blocks
flai upgrade status --story S-0042 flai/cmd/root.go      # one file's blocks, main's and the story's lines
flai upgrade block --story S-0042 flai/cmd/root.go 1 --say "keep both flags"
```

A story's rebase onto main that stops on conflicts flai cannot settle can become a rebase merge, with the same blocks, decisions, and conversations as an upgrade session ([ADR-0400](../../design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md)). `flai upgrade status`, `resolve`, and `block` take `--story S-nnnn` to work on it in place of the upgrade session; without the flag they work on the upgrade session as before. A block's three copies are base, main, and story, numbered as the rebase's stop left the file, and `--restore` puts back the story's lines. The merge is kept under `.flai-cache/merge/S-nnnn/`, and `--json` prints what it prints for an upgrade, with the story added. A file is approved as soon as none of its blocks is open. Once every file is approved, the `resolve` or `block` that approved the last one stages them in the story's worktree and says so, and the story's next `flai stream sync` continues the rebase.

A merge is recorded by whatever rebased the story when its rebase stopped: the story's own `flai stream sync` or `flai task done`, a rebase and resolve job, the job on entering a state, the validating lane's among them, or `flai accept`. Each records one only while the merger can run, with `flai serve` serving the project, the `rebase-merge` host action on, and the merger's agent enabled; otherwise each behaves as before ([When the merger has a rebase's conflicts](#when-the-merger-has-a-rebases-conflicts)). `flai serve` starts the merger once for each stop, a round, and again on each message a block's conversation gains. It edits only the round's conflicting paths in the story's worktree and records each block with `flai upgrade resolve --story`. A later stop of the same rebase opens the next round, and the merge is moved under `.flai-cache/merge/finished/` once its rebase completes or is aborted, or its conflicts go to the story's agent.

## Publish a template

```bash
flai template push ./template --dry-run
flai template push ./template            # commit and push to publish.repo / publish.ref from template.yaml
flai template push ./template --tag      # also tag v<version>
```

A template developed inside another repository is published by cloning its remote branch, replacing the contents with the local template, committing with the template version, and pushing. The branch is created from the default branch if it does not exist; `--tag` refuses a tag that already exists. Git errors are shown as git reports them; nothing is retried, and nothing is force-pushed without `--force`. `flai accept` runs this with `--tag` whenever an accepted item releases a template component, so bumping the template and publishing it are one step.

## Run the dashboard

```bash
flai dashboard                 # resolve the release, pull its image by digest if needed, run it, print the URL
flai dashboard --tag 0.42.3    # that release instead of the newest
flai dashboard --port 8080 --pull
flai dashboard --attach        # follow the logs; Ctrl-C leaves the container running
flai dashboard --build         # build flaiover:local from this monorepo and run that, allowing unsigned builds
flai dashboard --allow-unsigned  # this start only: the dashboard serves a flai with no release stamp
flai dashboard --bind 127.0.0.1  # this host only (default: every interface)
flai dashboard status          # running, not answering, port held, or gone, from a probe of /_health; the image's digest and release; whether flai serve dials it
flai dashboard logs [-f]
flai dashboard stop
flai dashboard restart         # start the image that runs again, never a newer one a check pulled
flai dashboard token           # print the token and login link
flai dashboard token --rotate  # new token; a running dashboard restarts
flai dashboard --no-serve      # do not register with flai serve, or start flai host
flai dashboard check           # is the configured release's image the one that runs? changes nothing
flai dashboard upgrade         # pull the configured release by digest and swap to it once it answers healthy
flai dashboard versions        # the published dashboard releases, newest first, and which are not deployable
flai dashboard upgrade --published --tag 0.27.4  # deploy one of them, an earlier one included
```

`flai dashboard versions` lists the repository's `flaiover/vX.Y.Z` tags, newest first, and marks the release running, the configured `dashboard.tag`, and the newest (S-0298). It marks `not deployable:`, with the reason, each release with no digest list this flai can verify ([What the dashboard verifies](#what-the-dashboard-verifies)). A release's image tag is its bare `X.Y.Z`. `flai dashboard upgrade --tag` deploys that release the way `upgrade` deploys the configured one. With `--published`, a tag that is not a published release is refused, naming the published ones, before anything is pulled, and so is one that is not deployable, naming why and the deployable ones. Only `--image` naming another repository, such as a mirror's, runs a tag as given. The tag applies to the container, not the configuration: it keeps running through restarts until the next `flai dashboard upgrade` without a tag, or `flai dashboard` starting a container after `flai dashboard stop`. Pin a release with `flai config set dashboard.tag` ([update runbook](../operators/runbooks/update.md#flaiover)).

### What the dashboard verifies

Every flaiover release publishes a digest list, `flaiover_X.Y.Z.digests`, signed with the release key as flai's `checksums.txt` is ([ADR-0070](../../design/adrs/0070-releases-are-signed-with-a-cosign-key-pair-verified-before-they-are-installed.md)). The list names the release image's digests, so an image whose digest is on a list that verifies is one the key's holder published. Its format is in [release-signing.md](../../design/system/release-signing.md#the-digest-list).

For `ghcr.io/bytepunx/flaiover`, the default image, `dashboard.tag` names a flaiover release. `latest` is the newest published release, and `X.Y.Z` (or `vX.Y.Z`) is that one. `latest` is not the registry's `latest` tag, which is a build of the main branch. `flai dashboard` downloads the release's list and its signature and verifies the signature with the public key built into the flai that runs. It then pulls and runs `ghcr.io/bytepunx/flaiover@sha256:<digest>`, the image index's digest from the list, and Docker checks what it pulls against that digest. `flai dashboard check` and `flai dashboard upgrade` resolve the tag the same way. `check` compares the running image's digests with the list and pulls nothing; `upgrade` pulls the release by digest when no container runs or the running image is not on its list. `flai dashboard restart`, with no container running, starts the image recorded when the dashboard last started, a release by its digest, without resolving the tag again. A record an older flai wrote names `ghcr.io/bytepunx/flaiover` by tag; a restart, by `flai dashboard restart` or `flai host`, resolves that tag as above and runs the release by digest, or starts nothing when it is refused.

flai keeps each list it verified, with its signature, in `dashboard-digests` in the `serve` folder beside flai's config file, and verifies it again whenever it reads it. When the releases cannot be reached, `flai dashboard` runs the release from its kept list and says so. `flai dashboard status` reads the kept lists: it shows the running image's digest and the release whose list names it, `on a signed list`, or says it is unsigned.

A release that cannot be verified is refused. The refusal names the release and why. Nothing is pulled or started, and `upgrade` leaves the running container as it was.

| The refusal says | It means | Do |
|------------------|----------|----|
| `dashboard.tag` is not a flaiover release version | The tag is neither `latest` nor `X.Y.Z`, such as `sha-<short>` or a build's tag. | Set `dashboard.tag` to `latest` or a release. To run another build, see below. |
| no published release tagged `flaiover/vX.Y.Z` | No published release has that version; drafts and prereleases are not published. | Set `dashboard.tag` to a version the refusal lists, or to `latest`. |
| it publishes no `flaiover_X.Y.Z.digests` | The release has no signed list. Releases from before signing have none. | Choose a signed release, such as `latest`. |
| signed by the key it publishes, which this flai does not know | The release key has changed since this flai was built. | Upgrade flai first (`flai self-upgrade`, or `flai host upgrade`), then start the dashboard again. |
| neither a key this flai trusts nor the release's `cosign.pub` verifies it | The list may have been altered since it was signed. | Run no image it names. Report the release to the repository's maintainers. |
| verifies, but it is not in the format, lists another version, or names another repository | The release is mislabelled. | Run no image it names. Report the release to the repository's maintainers. |

When the releases cannot be reached and no list of the release is kept, `flai dashboard` fails, saying so: check the connection and the token, then run it again.

`flai dashboard versions` marks each release this flai cannot verify `not deployable:` with the reason. With `--json` such a release has `unverifiable: true`, `signature` (`missing`, `bad`, or `unknown-key`), and `reason`. To check, the list downloads each release's digest list and signature; a download that fails fails the list. The dashboard's Updates page shows such a release as not deployable and offers no way to deploy it ([flaiover guide](flaiover.md#host)).

`--build`, and `--image` naming another repository, such as a mirror or `flaiover` from `make flaiover-image`, run `image:tag` as given. No list names them, so `flai dashboard`, `check`, and `upgrade` report them unsigned, and `flai serve` does not dial them ([flai serve](#flai-serve-flai-on-the-host-for-the-dashboards)) unless unsigned builds are allowed ([Unsigned builds](#unsigned-builds)).

With `--json`, `flai dashboard` has `image`, the reference it started, `signed`, `release`, `allow_unsigned`, and `cached_list` when the list kept was used. `status` has `digest`, `release`, and `signed`, `allow_unsigned` for a container started allowing unsigned builds, and, for a running container, `allowed_hosts`, the list of `dashboard.allowed_hosts` it was started with, empty for none; `check` has `image`, `signed`, and `release`; `upgrade` has `signed` and `release`, and its `to` is the reference by digest.

### Unsigned builds

A flai built from source, such as one from `scripts/flai.sh`, carries no release stamp, and an image from `--build` is on no signed list. flai and the dashboard refuse them unless you allow unsigned builds, for development builds only (S-0239, [the operators guide](../operators/index.md#allowing-unsigned-builds-s-0239)):

```bash
flai config set dashboard.allow_unsigned true   # every project this flai serves
flai dashboard --allow-unsigned                 # this start of the container only, writing nothing
```

A project's `system-flow.yaml` may set `dashboard.allow_unsigned: true` or `false` for itself, over the configuration's. With the allowance in force, `flai serve` dials a dashboard image on no signed list and accepts a dashboard that sends no stamp. It reads the allowance again before each dial, so it needs no restart. A stamp that does not verify, or names another component, is still refused, and both sides still prove the agent credential.

`flai dashboard` starts the container with `FLAIOVER_ALLOW_UNSIGNED=1` when the allowance is in force for the project, with `--build`, or with `--allow-unsigned`. The dashboard then accepts a flai with no stamp. It prints:

```text
  unsigned allowed: started with FLAIOVER_ALLOW_UNSIGNED=1, it serves a flai with no release stamp
```

The container's record keeps it, so `flai dashboard restart`, `flai dashboard upgrade`, and `flai host`'s restart of the container start it again the same way. `restart` and `upgrade` also add it when the setting is on now. They never take it away: to drop it, stop the container and start it again with the allowance off. A container that already runs without it is not changed, and `flai dashboard` says:

```text
  unsigned not allowed: flaiover already runs, started without FLAIOVER_ALLOW_UNSIGNED=1, which only a start gives; set dashboard.allow_unsigned and run flai dashboard restart
```

A connection the allowance let through names its unsigned sides: `flai`, the flai on the host has no release stamp, and `dashboard`, the dashboard sent none. Each status says `unsigned allowed:` and the sides, `flai`, `dashboard`, or `flai and dashboard`. A signed pair shows nothing, with the setting on or off.

| Command | What it shows |
|---------|---------------|
| `flai serve status` | `unsigned allowed: flai` under the project; `unsigned` in the project's connection in `--json` |
| `flai host status` | `/p/harbour: unsigned allowed: flai and dashboard` under `serve`, by folder; `unsigned`, by folder, in `--json` |
| `flai dashboard status` | `unsigned allowed: dashboard` under the `host flai` line, and the container's `unsigned allowed: started with FLAIOVER_ALLOW_UNSIGNED=1, it serves a flai with no release stamp` unless this project's flai is connected as a signed pair; `allow_unsigned` and `host_flai.unsigned` in `--json` |

`serve.log` gets one `warn` per connection, `connection allowed unsigned`, with the sides in `unsigned`. The dashboard shows a banner on every page and the sides in its project switcher ([flaiover guide](flaiover.md#unsigned-builds)).

### flai host: the process that runs flai serve and the MCP servers

`flai dashboard` also starts `flai host`, one process of yours per machine. It runs `flai serve` and each served project's MCP server over HTTP as its children. It starts them again if they end, and stops them all when it stops ([ADR-0040](../../design/adrs/0040-one-flai-host-per-machine-runs-flai-serve-and-each-project-s-mcp-server-as-its.md)). It also restarts the dashboard container when it is gone or stops answering, from the image it was running, with a back-off. `flai config set dashboard.no_restart true` turns that off ([The dashboard's watch](../operators/index.md#the-dashboards-watch)). Its state, token, and log are in a folder named `host` beside flai's config file.

```bash
flai host status            # the host and each process it runs: state, PID, version, restarts
flai host                   # run it in the foreground to watch it; Ctrl-C stops it and everything it runs
flai host start             # in the background (flai dashboard does this for you)
flai host restart serve     # serve, mcp, or all; start <process> and stop <process> too
flai host check             # is a newer flai published?
flai host upgrade           # install it and restart the host and everything it runs on it
flai host versions          # the published flai releases, newest first
flai host upgrade --version 1.16.1  # install that one instead, an earlier one included, and restart the same way
flai host stop              # the host and everything it runs
flai host autostart enable  # have the machine start the host when it starts
flai host autostart status  # whether that service is installed, enabled, and running, and what it runs
flai host autostart disable # stop the service and the host it runs, and remove it
flai host prune --dry-run   # the old images and finished stories' cache folders it would remove, and their size
flai host prune             # remove them
```

Nothing starts the host when the machine starts until you run `flai host autostart enable` once, or turn on **Start at boot** on the dashboard's Host page ([ADR-0390](../../design/adrs/0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md)). It installs a per-user service that runs this flai as `flai host --config <config>`, with the `PATH` of the shell you ran it in: on Linux the systemd user unit `flai-host.service`, with linger so it starts at boot without a login, and on macOS the LaunchAgent `dev.system-flow.flai-host`, which starts at login. The host it starts brings back `flai serve`, the MCP servers, and the dashboard container. Run `enable` again after you move flai or add a tool's folder to `PATH`. It is refused on Windows, and on Linux with no systemd user manager, such as WSL without `systemd=true` in `/etc/wsl.conf`, naming the step that remains. `disable` leaves a host started otherwise running. Each takes `--json`, and `flai host status` reports the same under `autostart`. [Start at boot](../operators/index.md#start-at-boot) in the operators guide has the rest, WSL included.

`flai host prune` removes what flai leaves behind on the host, across every project `flai serve` serves ([ADR-0393](../../design/adrs/0393-flai-host-prune-removes-the-flaiover-images-the-dashboard-does-not-run-the.md)):

- **Old dashboard images.** Each `ghcr.io/bytepunx/flaiover` image, or each of the repository your dashboard runs from, except the one the dashboard runs. Each `flai dashboard upgrade` leaves the image it replaced.
- **Old agent images.** Each `flai-agent-*` image, pulled, built, or untagged, that no served project's agents need, and that no harness names with `--image`. The images a needed one builds on stay. Each flai release and each rebuild leaves the images it replaced.
- **Finished stories' cache folders.** Each `.flai-cache/agents/S-nnnn` whose story is done, cancelled, archived, or gone, and that no container of that story uses. A role's folder stays.

It never removes an image a container uses, running or stopped, and never forces a removal, so Docker refuses an image a container started on meanwhile. An item that is not removed is listed with the reason, the others still go, and the command exits 1. `--dry-run` lists what it would remove, with each item's size and the total, and removes nothing. `--json` prints the same as data. The dashboard's Host page has the same list under **Clean up**, with **Remove** while the `host` host action is on.

`flai host upgrade` verifies the release's signature with the key in the host's flai before it installs anything. A release it cannot verify is refused with the reason, and the host and its processes keep running as they were. `flai host versions` marks those releases `not installable` ([What an upgrade verifies](#what-an-upgrade-verifies)).

When the host's flai is older than the newest release in a project's history, and `flai serve` does not upgrade it itself, it asks the operator on a thread on the project's `system-flow.yaml`. The thread carries **Upgrade flai**, a button that installs that release on the host, as `flai host upgrade --version X.Y.Z` does, and restarts flai there. The dashboard asks first, and follows the upgrade on the Host page ([ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). Turning on `auto-upgrade` stays in a shell, so the thread gives its command, `flai serve enable auto-upgrade`, and the reason ([Keeping the host's flai current](../operators/index.md#keeping-the-hosts-flai-current)).

A flai release can be tagged and never published, as when its workflow fails. Once one has waited an hour, `flai serve` tells the operator on another thread on `system-flow.yaml`, titled `The flai release X.Y.Z is tagged but not published`, which says what became of the tag's workflow run and links it. `flai serve` resolves the thread itself once a release at or above every one it names is published, or runs on the host ([ADR-0421](../../design/adrs/0421-flai-serve-tells-the-operator-on-one-thread-of-a-flai-release-still-unpublished.md), [Keeping the host's flai current](../operators/index.md#keeping-the-hosts-flai-current)).

One host runs per machine: a second one is refused and told which runs. The host listens on `127.0.0.1:4241` (`FLAI_HOST_ADDR` moves it), where `flai serve` and these commands reach it with the token it wrote. [The operator guide](../operators/index.md#flai-host-the-process-that-runs-the-others-s-0106) has the rest.

### flai serve: flai on the host, for the dashboards

`flai dashboard` registers the project with `flai serve`, a small process of yours on the host that `flai host` runs. `flai serve` opens a connection to the project's dashboard and keeps it open, and the dashboard asks flai for what it needs over that connection; the dashboard never connects to the host. It is how the dashboard reads everything it shows (the board, work items, threads, documents, decisions, the inbox, activity, and search) and how it hears that a file changed; and it is how the dashboard changes anything: every move, save, and acceptance made in the browser is done by `flai serve`, by running the same flai command you would have run, as the project's owner. Without `flai serve` the dashboard says on every page that it has no flai to ask. One `flai serve` serves every project you start a dashboard for.

```bash
flai serve status     # does it run, which projects, which dashboards have it connected
flai serve            # run it in the foreground, outside flai host, to watch it; it keeps no MCP server then
flai serve start      # have flai host run it, starting the host if needed (flai dashboard does this for you)
flai serve stop       # the host stops it, and keeps it stopped until flai serve start
```

Which projects `flai serve` serves is yours to change without starting or stopping the dashboard (S-0121):

```bash
flai serve project add              # serve the project in this folder on the dashboard
flai serve project add ~/git/blog   # or the one in that folder
flai serve project list             # every project served and how it is, and what is not served
flai serve project remove blog      # by key or folder; the dashboard's switcher drops it within a second
```

`add` registers the project as `flai dashboard` does, for the dashboard address your configuration names, and starts `flai host` when it is not running. It refuses a folder with no `system-flow.yaml`, a manifest with no `key`, and a key another served project has, and says which. `remove` touches none of the project's files and leaves the dashboard running for your other projects. A project below a folder named for import, or below the folder `flai serve` was started in, is served from there whether registered or not, so `remove` also puts its folder on `flai serve`'s list of removed projects, which it does not serve from below a folder (S-0123). `add` on a folder in that list takes it off: below a folder `flai serve` serves from, it is served from there again without being registered; elsewhere it is registered as usual. `flai serve import remove` stops every project below an import folder at once. `list` (and `--json`) shows each served project with its key, folder, dashboard address, and whether it is connected, the last error if not, or why it cannot be served: its folder is gone, it has no `system-flow.yaml`, or the manifest has no key. `flai serve` says that once in its log rather than trying it every second, and `flai serve status` shows it too. `list` also shows the projects served because they are below a folder named for import, or below the folder `flai serve` was started in; then the repositories offered for import on the board, and the projects below those folders that it does not serve, each with why. Do not confuse it with `flai serve import`, which names the folders whose repositories the board offers to import.

`flai hostapi` shows what the dashboard can ask, and answers one question on the terminal: `flai hostapi` lists the methods, `flai hostapi board.get '{"all":true}'` prints what the board page is given.

`flai serve settings` prints what the dashboard's settings page is given for the project in this folder, with `--json` every field: the host actions, the agent, the checks, the projects served, planning, and the project's MCP server, whether it runs, the addresses `flai host` starts it on, which `flai serve mcp bind` sets and are `auto` by default (`binds`), and, while it runs, the addresses it listens on (`listen`). It asks docker nothing, so it does not resolve `auto`: `flai serve mcp show` does. It prints no token.

A git repository with a `system-flow.yaml` below a folder named with `flai serve import add` is served too, registered or not, for as long as it is there (a repository imported on the command line before a host ran, say). `flai serve status` lists those it serves under `served from the folders named for import`, and under `not served` each project there it does not serve, with why: you removed it with `flai serve project remove`, its `system-flow.yaml` does not load or has no key, another project has its key, no dashboard is known yet, or `flai serve` is not running.

It needs no root and no configuration. `flai dashboard stop`, like `flai serve project remove`, takes the project out of it and leaves it running for your other projects; `flai serve stop` stops it until `flai serve start`, and `flai host stop` stops it with everything else. `flai dashboard status` has a `host flai` line: connected and since when, or why not. The dashboard shows the same at the right of its header, and "host flai: not connected" there means `flai serve` is not running or cannot reach the dashboard: `flai serve status` says which. Its list of projects, its list of removed projects (`removed.json`), its state, and its log (`serve.log`) are in a folder named `serve` beside flai's config file, `~/.flai/serve` unless `FLAI_CONFIG` points elsewhere.

flai and the dashboard check each other's release stamp when flai connects, and refuse a build that is not a release with close code 4403 (S-0237, [the operators guide](../operators/index.md#the-stamp-on-the-connection-s-0237)), unless unsigned builds are allowed ([Unsigned builds](#unsigned-builds)). flai then waits a minute before it dials that project again. For a project refused at its last attempt, `flai serve status` says which side refused the other, in place of the bare last error:

```text
  harbour  http://127.0.0.1:4242  not connected: the dashboard refused this flai: unsigned (missing stamp)
  quay  http://127.0.0.1:4243  not connected: flai refused the dashboard: unsigned (wrong component flai, dashboard 1.2.3)
```

The brackets hold the reason (`missing stamp`, `invalid signature`, or `wrong component <name>`) and the dashboard's version, each left out when it is not known. Projects served from the folder and from the import folders say the same. `--json` carries `refused_by` (`dashboard` or `flai`), `refused_reason`, `peer_version`, and `peer_signed` in `connections[<root>]`, beside `last_error`. `flai host status` prints one line per refused project under its `serve` row, by folder:

```text
    /p/harbour: the dashboard refused this flai: unsigned (missing stamp)
```

`flai dashboard status` says it on its `host flai` line, and in `refused` under `host_flai` in `--json`:

```text
  host flai: flai serve runs (pid 4242) but is not connected: flai refused the dashboard: unsigned (missing stamp)
```

Before each dial, and before each reconnection, `flai serve` also asks Docker which image the `flaiover` container runs, and dials only an image a signed digest list names, unless unsigned builds are allowed (S-0238, [the operators guide](../operators/index.md#the-image-flai-dials-s-0238)). It compares the image's `RepoDigests` with the lists flai keeps in `dashboard-digests` ([What the dashboard verifies](#what-the-dashboard-verifies)). When none of the container's version is kept, it fetches and verifies that version's list first. The connections that offer repositories for import are checked the same way. `flai serve status` shows the verdict on an `image:` line under each project:

```text
  harbour  http://127.0.0.1:4242  connected since 2026-10-12T20:01:45Z
    /p/harbour
    image: signed, flaiover 0.42.3, sha256:0dce07ffc38f1fecc91cbb659524525db687eb12030bea40209f2ecf3636f15d
```

| The image line says | It means | Do |
|---------------------|----------|----|
| `image: signed, flaiover <release>, <digest>` | That release's verified digest list names the image. flai dials it. | Nothing. |
| `image: the dashboard runs an unsigned image <image ID> (<RepoDigests>); flai does not dial it` | No verified list names the image. A local build has no `RepoDigests` and says `no RepoDigests`. So do a mirror, a build of `main`, and a container someone restarted from another image. | Run a signed release: `flai dashboard upgrade`, or set `dashboard.tag` to a release with `flai config set dashboard.tag X.Y.Z` and run `flai dashboard upgrade`. If you did not change the image, find out who restarted the container from another one. |
| `image: the dashboard runs an unsigned image <image ID> (<RepoDigests>); dialled, as unsigned is allowed` | The same image, dialled because `dashboard.allow_unsigned` is in force for the project ([Unsigned builds](#unsigned-builds)). | Nothing, for a development build. Otherwise turn the allowance off and run a signed release. |
| `image: not measured: <reason>; the release stamp alone is checked` | flai could not ask Docker what the dashboard runs: the dashboard is on another host, `docker` is not on `PATH` where `flai serve` runs, no container `flaiover` is on this host, `docker inspect` failed, or `flai serve` could not load its release keys. flai dials, and the release stamp check above still applies. | Nothing, for a dashboard on another host or a `flai serve` with no Docker. Otherwise fix what the reason names. |

While an image is refused, the project's line reads `not connected: flai refused the dashboard: the dashboard runs an unsigned image <image ID> (<RepoDigests>): <reason>`. `serve.log` gets one `error`, `flai refused to dial the dashboard`, with the reason, once per refusal, not at every retry. flai looks again a minute later, and every minute after, so a container restarted from a signed image is dialled at the next look without restarting `flai serve`. `--json` carries `images`, by project folder: `kind` (`listed`, `unlisted`, or `not-measured`), `container`, `image`, `version`, `repo_digests`, `digest`, `release`, `reason`, and `allowed`, set on an unlisted image dialled under the allowance.

`flai host status` prints the same image line under its `serve` row, after the project's folder, and `--json` has `images`:

```text
    /p/harbour: image: signed, flaiover 0.42.3, sha256:0dce07ffc38f1fecc91cbb659524525db687eb12030bea40209f2ecf3636f15d
```

`flai dashboard status` says what `flai serve` did with the running image, below the digest line, once `flai serve` has checked it. `--json` has it as `serve_image`:

```text
  digest: sha256:0dce07ffc38f1fecc91cbb659524525db687eb12030bea40209f2ecf3636f15d (flaiover 0.42.3, on a signed list)
  flai serve: dials it, signed
```

When `flai serve` matched another digest or release than the line above names, `dials it, signed` is followed by `(flaiover <release>, <digest>)`. The other forms are `flai serve: refused it: the dashboard runs an unsigned image <image ID> (<RepoDigests>); it does not dial it` `flai serve: dials it as unsigned is allowed: the dashboard runs an unsigned image <image ID> (<RepoDigests>)`, and `flai serve: image not measured: <reason>; the release stamp alone is checked`. Each means what the table says.

`flai serve` does what a dashboard asks only among the methods flai offers, and what touches your credentials is off until you turn it on. These *host actions* are yours to enable, by name, in a shell on the host; `push` lets the board publish when you press Publish, take the remote's commits into main, and add the project's origin:

```bash
flai serve actions          # what there is, what each means, and where each is on
flai serve enable push      # for this project; --all-projects for every project
flai serve disable push
flai serve journal          # every host action asked for, and what became of it
```

Every write a dashboard asks for keeps a run record by the `request_id` it was sent with, so that a step with no status of its own can be followed (S-1031, [ADR-0402](../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). `run.status {request_id}`, a read that needs no host action, answers the write's `method`, its `state`, `running` or `ended`, when it `started`, and once it ended, when it `ended`, its `outcome`, `done`, `failed`, `refused`, or `disabled`, and the journal's `detail`. A request ID with no record kept for the project is not found: an ended record is kept ten minutes, and one that never ended three hours. `flai serve` sends the dashboard the notification `run`, `{project, request_id, state}`, as a write begins and as it ends.

No agent turns a host action on or off: `flai guard` refuses `flai serve enable` and `disable` to every sub-agent and every session `flai serve` starts ([ADR-0220](../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md), [Sub-agents](#sub-agents)).

`auto-publish`, off by default, makes `flai push --pending`, in any shell that uses this configuration, release first. It is the operator's shell tool, outside the workflow (ADR-0067): `flai serve actions` lists it, and the dashboard neither shows nor changes it. Off, acceptances wait, unreleased, to be published together from Publish or `flai release --pending` (S-0144).

A second one, `agent`, starts an agent for each story that becomes ready: the harness and model the story names (see [Who works a story](#who-works-a-story-its-agent)), with the program and permissions you set for that harness on the host (`flai serve agent harness`), or a command you wrote for stories that name none (`flai serve agent set -- <program> [args...]`). Turn it on with `flai serve enable agent`. A story in ready or in progress whose agent dropped or failed gets a new one with `flai serve agent restart <story>`, or **Retry** on its page. So does a story that your flai serve has started no agent for, such as one begun on another host: the board shows it as begun elsewhere with **Start agent** on its page, and its agent is told who began it, where, and when, takes up its branch with `flai stream open` (see [Story branches](#story-branches)), and goes on from what was committed and pushed. For a story in ready while the in-progress limit or review is full, the new agent is queued and starts as soon as there is room. The new agent is told how the last one ended and goes on from the story's narrative. A story in progress and not blocked whose agent failed, without asking you something or being stopped, gets a new one from flai serve on its own, up to `agent.auto_restarts` times in a row, 0 for never. The project's manifest sets it with `flai manifest set agent.auto_restarts=<n>`. Where it sets none, the host's `flai serve agent set --auto-restarts <n>` applies, and else 2 ([ADR-0368](../../design/adrs/0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md)). After that, flai serve opens a thread on the story saying how its agent ended, and you restart it as above, with the count back at 0 ([ADR-0108](../../design/adrs/0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md)). flai serve does not start a story that is held (see [Touches](#touches)), and says why on the board; a restart of one is queued until it is clear. A story in ready gets its agent at once, whatever flai serve's own rules say, held, past the limit, or past a full review, with `flai serve agent start <story>`, or **Start agent** on its page. A story in review whose agent left changes uncommitted in its worktree, which blocks its acceptance, gets an agent to commit them, and do nothing else, with `flai serve agent commit <story>`, or **Have an agent commit them** in the acceptance confirmation or on its review page. A story's agent that runs, or waits for an answer, is stopped with `flai serve agent stop <story>`, or **Stop** on the dashboard's activity page: its process and everything it started end, the story stays where it is with its worktree as the agent left it, and it gets no agent until it is retried or moved back to ready. What a story's agent is saying and doing, read from the log flai serve gives it, is printed by `flai serve agent stream <story>` (`--follow` until it ends), and shown on each card of the dashboard's activity page. From the same logs flai serve measures what the story's agents spent, when an agent ends and when a task of a story whose agent runs enters done, and writes it as the story's and its tasks' `usage` (see [Tokens and cost](#tokens-and-cost)). `flai serve agent usage <story>` prints what the logs say, `--write` records it, and `--all --write` fills in every story flai serve kept a log for, such as those worked before your flai measured them. With `--all` and no story of the project that flai serve kept a log for, it measures nothing and succeeds, and `--json` prints `[]`. The dashboard's charts page runs the same `--all --write` from its **Measure usage** button, under the `agent` host action ([flaiover](flaiover.md#charts)). Run it with the configuration of the flai serve that started the agents (the installed flai, or `--config`), since the logs are in its serve folder. Only Claude Code's logs are read. A third, `host`, lets the dashboard have `flai host` restart `flai serve` or the MCP servers, or upgrade flai and restart on it. A fourth, `settings`, lets the dashboard's Settings page change all of this for you ([the operator guide](../operators/index.md#the-settings-host-action-changing-the-hosts-settings-from-the-dashboard-s-0105) says what that gives the dashboard token). A fifth, `plan`, lets you, the dashboard's **Plan**, and your own agent start the planner for an epic or a story ([Running the planner](#running-the-planner)). A sixth, `orchestrate`, runs the orchestrator for the project for as long as it is on ([Running the orchestrator](#running-the-orchestrator)). A seventh, `analyze`, lets you and your own agent start the analyzer, and `analysis.schedule` start it on a schedule ([Running the analyzer](#running-the-analyzer)). `auto-approve`, shell only like `auto-publish`, lets a story's agent, and its sub-agents, write the paths flai protects in its worktree, such as its `.claude/` files and `.mcp.json`, without asking you ([Writes to protected paths](#writes-to-protected-paths)). `auto-upgrade`, shell only too, has `flai serve` upgrade the host's flai whenever the project's history holds a newer flai release than the one serving it; off, it asks you on a thread on the project's `system-flow.yaml` ([Keeping the host's flai current](../operators/index.md#keeping-the-hosts-flai-current)). What enabling each means, for who can publish a release and who can start a process on your machine, is in the operator guide; read it first.

A project sets its own limit in `system-flow.yaml`, which wins over the host's on every host that serves it. `flai serve` reads it from the main checkout at each look, so a change applies without a restart. The thread at the limit says whether the project, the host, or the default set it. A story's own `agent` block cannot name it. The dashboard's Story agent page sets it too:

```bash
flai manifest set agent.auto_restarts=3      # this project restarts a story's agent up to 3 times in a row
flai manifest set agent.auto_restarts=0      # never, for this project
flai manifest set --unset agent.auto_restarts  # back to the host's, else 2
```

`flai migrate settings agent.auto_restarts` writes the host's value into every served project that sets none, one commit each ([Host settings a project now holds](#host-settings-a-project-now-holds)).

Before it starts a story's agent, `flai serve` checks what the story's harness can do ([ADR-0131](../../design/adrs/0131-a-harness-without-a-guard-hook-runs-a-story-s-agent-but-none-of-its-roles.md)): run `flai guard`, which the story's roles need ([Sub-agents](#sub-agents)), and ask you before a protected write, which every start needs ([Writes to protected paths](#writes-to-protected-paths)). It checks at every start of a story's agent: from ready, by `flai serve agent start`, `restart`, or `commit`, on a resume, and on an automatic restart. When both fail, both reasons are given, joined by "; and". A refusal is a start that failed: the journal and the serve log say why, the story's page on the dashboard shows its agent as `could not be started:` with the reason, and **Retry** starts it again once you have lifted what refused it. The planner, the orchestrator, and the analyzer start as before.

When a run of any agent `flai serve` starts ends on its usage limit, `flai serve` holds every start on the same account, on every project it serves, until the limit resets (S-0534, [ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) §5). The hold is per login since S-0720: the provider of the agent's harness when it carries one, kept as `provider` and the harness's name, such as `provider LiteLLM`, else its harness and the program it runs, such as `claude-code meclod`, with the login folder you set for the `container` harness. So a limit on one Claude login holds no start on another. A hold kept under the name of a provider an agent named before ADR-0369 holds no start; `flai serve budget clear` removes it. A hold set by an older flai is kept under the harness alone, such as `claude-code`, and holds every start on that harness until it clears. Stories wait where they are and spend no automatic restart; the planner's queue, the schedules, the curator, the orchestrator, and the delegate's threads wait too. A start you ask for, by command, button, or MCP tool, is refused with nothing recorded:

```text
held: claude-code meclod usage limit (usage_limit_reached) until 2026-10-29T08:00:00Z; flai serve starts it when the limit resets, or clear it with the dashboard's Clear the hold
```

Once the hold has passed, the next start goes as a probe and the others wait for it: its clean end clears the hold, and its end on the limit holds again, until the new reset or for a backoff that doubles from five minutes up to an hour. A story whose agent ended on the limit is started again on its own once the hold ends. `flai serve status` prints a line per hold, and `--json` carries them as `budget`:

```text
budget: claude-code meclod held (usage_limit_reached) until 2026-10-29T08:00:00Z
```

It adds `, probing` while the probe runs, and `, passed; the next start probes` once the hold has passed. Each change is in `flai serve journal`, method `serve.budget`.

A run that ends because the harness could not log in, such as Claude Code's `authentication_failed` on an expired login, holds every start on its login the same way, under the limit `authentication_failed` ([ADR-0332](../../design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md)). It names no reset time, so it holds for the backoff alone, and a probe after the backoff clears it once the login works again. A start you ask for is refused with `held: <key> login failed (authentication_failed) until <until>; renew the harness's login, such as with claude /login on the host, and flai serve starts it at the next probe, or clear it with the dashboard's Clear the hold`. While it holds, `flai serve` keeps one thread to you open on `system-flow.yaml` in each project it serves, saying how to renew the login and offering **Clear the hold**, and resolves it once the hold clears.

`flai serve budget` lists each hold: its key, until when it holds, the limit, the probe that runs, and the command that clears it; `--json` adds `held`. `flai serve budget clear <key>` clears one by hand, so the next start on it goes, and with no key it clears every hold. Quote a key of more than one word. Each clear is journaled and sent through the channel `flai serve notify` sets. The dashboard's **Clear the hold**, on the budget banner and on the login hold's thread, runs the same clear through the host API's `budget.clear`, which needs the settings host action on for every project (`flai serve enable settings --all-projects`). `flai guard` refuses the clear to every agent `flai serve` starts and every sub-agent.

```bash
flai serve budget                                # each hold, and how to clear it
flai serve budget clear 'claude-code meclod'     # clear one hold by its key
flai serve budget clear                          # clear every hold
```

A change of a harness's program, its arguments, or its login, with `flai serve agent harness <name>` or, for the command, `flai serve agent set -- <program> [args...]`, clears the hold of the old one, and says so. [the operator guide](../operators/index.md#when-a-provider-is-out-of-budget-s-0534) has the rest, and [the design](../../design/system/flai-cli.md#the-hosts-budget-state) the details.

`flai serve notify` sets where `flai serve` reminds you of a thread that has awaited you longer than the project's `threads.remind_after`, a pending recommendation or a question, so that you hear of it off the dashboard ([ADR-0205](../../design/adrs/0205-flai-serve-reminds-the-operator-of-a-thread-that-awaits-them-past-threads.md)). It is one channel for every project on the host, kept in `~/.flai/config.json` as `notify.url` and `notify.command`. It is set in a shell on the host, or in the dashboard's Reminders section on [Configuration › Features](flaiover.md#features), which writes it through the host API's `settings.notify` while the `settings` host action is on for every project. The dashboard never shows either value, and the journal names each `<redacted>`. `--url` is a webhook, `http` or `https`, that each reminder is POSTed to as JSON: one attempt, a five second timeout, an answer other than 2xx a failure. `--command` is run through the host's shell, `sh -c`, with the reminder's JSON on its standard input and a 30 second timeout. Set either or both; `set` changes only what you give it, `show` (`--json`) prints them, and `clear` removes both. The JSON holds `project`, `thread`, `title`, `item`, `awaiting_seconds`, `since`, `recommendation` (`author`, `first_line`, `source`) when one is pending, and `href`, the thread's path in the dashboard, beside the `entry` the dashboard posts to `dashboard.notify_url`, so one receiver can take both. No token and no file content is sent. The same channel sends one notice, for the host, when a provider's budget hold is set, extended, or cleared; its JSON has `kind` `budget`, which a reminder lacks, with `state`, `provider` (the hold's key), `limit`, `status`, `since`, `until`, `at`, `why` on a clear, `projects`, `href`, and an `entry` of kind `budget` ([the operator guide](../operators/index.md#when-a-provider-is-out-of-budget-s-0534)).

```bash
flai serve notify set --url https://hooks.example.com/flai                                     # POST each reminder's JSON here
flai serve notify set --command 'curl -s -H "Title: flai" -d @- https://ntfy.sh/my-flai-topic'  # a push to your phone through ntfy
flai serve notify show
flai serve notify clear
```

On WSL2, a desktop toast on Windows: save `$r = [Console]::In.ReadToEnd() | ConvertFrom-Json; New-BurntToastNotification -Text "flai: $($r.project)", $r.title` as `~/flai-toast.ps1`, install the BurntToast module in PowerShell, and run `flai serve notify set --command 'powershell.exe -NoProfile -File "$(wslpath -w ~/flai-toast.ps1)"'`.

`flai serve` looks for threads to remind you of every minute and whenever a file changes, for each project whose manifest sets `threads.remind_after`; which threads, and how often, is in [Threads](#threads). It keeps what it sent in `reminders.json` in its `serve` folder, so a restart repeats nothing. With no channel set it logs each reminder in `serve.log` and warns once per project that no channel is set. Alongside, it blocks a story whose agent ended on a question to you until your answer starts it again ([Blocking](#blocking)). The [operator guide](../operators/index.md#reminding-the-operator-of-what-awaits-them) has worked channels and what to expect.

The dashboard needs its login token for everything but health and readiness: one token per user, for every project the dashboard serves. `flai dashboard` creates it on first run, as `dashboard.token` in the `serve` folder beside flai's config file, and prints a login link; open the link (or paste the token on the login page) and the browser keeps a session cookie. Tools send it as `Authorization: Bearer`. Details and the exposure table are in the operator guide.

The container runs detached as `flaiover`, one for every project on the host, published on every interface of the host (`--bind`, or `dashboard.bind`, restricts it) on the configured port. Nothing of the project is mounted into it: it is given its port, the login token, and a credential for the host's flai, and everything it shows and changes it asks of `flai serve` on your machine, which `flai dashboard` has `flai host` start alongside it. Commits and acceptances made from the board are therefore made on your machine, as you, wherever the repository lies. Image, tag, port, and bind address come from flags, then the `dashboard` section of `system-flow.yaml`, then `~/.flai/config.json`. If Docker is not installed the command says so with an install pointer. The container holds no git credential: what is accepted from the board is published from the host, by `flai serve` when you press Publish with the `push` host action enabled, or with `flai release --pending` in a shell. The old `--push-key` flag and `dashboard.push_key` setting are retired and ignored.

The image lives on GHCR and is private while the repository is. When the pull is refused, `flai dashboard` logs Docker into the registry with `GITHUB_TOKEN`, `GH_TOKEN`, or `gh auth token` and retries once. The token needs the `read:packages` scope; `gh auth refresh -h github.com -s read:packages` adds it. Inside the monorepo, `--build` sidesteps the registry by building the image from `flaiover/` as `flaiover:local`.

The image is published for `linux/amd64` and `linux/arm64`. `flai dashboard` and `flai dashboard upgrade`, and `flai dashboard check` for an image of another repository, pull the image for the platform the Docker daemon runs, such as `linux/arm64` on Apple silicon. If the image already present was built for another platform (for example an amd64 image pulled before arm64 was published), `flai dashboard` pulls again without being asked. A tag published without your platform fails with an error that names the platform; pick a newer tag, or use `--build` in the monorepo.

#### Writes to protected paths

flai protects some paths, and keeps the list itself, one per harness ([ADR-0130](../../design/adrs/0130-every-harness-meets-flai-through-neutral-contracts-an-adapter-s-capabilities-a.md)). Claude Code's list holds the paths Claude Code protects, a `.claude/` folder, which holds the project's settings, hooks, and agent definitions and the template's copies of them, `.mcp.json`, `.git`, `.vscode/`, shell profiles such as `.bashrc`, and the others [ADR-0106](../../design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md) lists. The `container` harness's list holds what changes what an agent in a container may do: `flai/images/`, `scripts/agent-image.sh`, and `scripts/agent-container.sh`, each by its path from the repository's root, so a folder of the same name deeper in the tree is not protected (S-0508). `flai guard` reads a write's path from the story's worktree as well as the main checkout. OpenCode's list is Claude Code's plus `.opencode/`, `opencode.json`, `opencode.jsonc`, and `AGENTS.md`, the files OpenCode reads to decide what its agent may do and as its instructions (S-0406). Another harness's own files, such as `.codex/` or `.agents/plugins/`, join the list with that harness's adapter. A path on any harness's list is protected whichever harness writes it, and the acceptance below reads the same list.

A story's own agent writes a protected path in its worktree, other than one in `.git`, only with your approval, or the [delegate](flaiover.md#delegate)'s for you. While `auto-approve` is off, `flai guard` decides to ask for such a write, and you are asked on a thread on the story: the hold-and-ask. The harness's own permission handling holds the write while you are asked. For Claude Code that is flai's MCP tool `permission_prompt`. It holds the write at most four minutes over stdio, the `flai mcp` an agent on the host starts, and at most 45 seconds over HTTP, the `flai mcp start` server an agent in a container reaches. Each bound sits below Claude Code's tool-call timeout on that transport: 30 minutes over stdio, 60 seconds over HTTP ([ADR-0215](../../design/adrs/0215-permission-prompt-holds-a-write-at-most-four-minutes-over-stdio-and-at-most-45.md)). What follows describes it.

Claude Code, run headless, writes a path it protects only when a person or a permission handler approves. `flai serve` starts every Claude Code session, a story's agent's and the planner's, with flai's MCP tool `permission_prompt` as that handler (`--permission-prompt-tool mcp__flai__permission_prompt`, ahead of your harness arguments; S-0257, [ADR-0086](../../design/adrs/0086-flai-serve-gives-a-claude-code-agent-flai-s-permission-prompt-as-its-permission.md)). It approves one thing: an `Edit`, `Write`, `MultiEdit`, or `NotebookEdit` of a protected path inside the worktree of a story in progress, other than one in `.git`, which is git's link to the repository. Before S-0286 it approved a `.claude/` folder only. Anything else it is asked is refused, as it was before, so harness arguments that narrow an agent's permissions keep their effect.

A write it refuses at once reaches the agent with flai's reason, such as "/tmp/notes.md is not inside a story's worktree", "S-0042 is ready, not in progress", "… is not a path Claude Code protects in S-0042's worktree", or "… is in .git, which permission_prompt never approves", followed by what it approves; no thread is opened. The agent then writes in its story's worktree instead, or moves its story to in progress first.

A `Read`, `Grep`, `Glob`, or `Write` in a folder outside the project that the operator granted with `flai serve agent harness <name> --outside` never reaches `permission_prompt`: the folder is one of the session's own, passed as `--add-dir`. On any other path outside the project the call reaches it and is refused, a sub-agent's as well as the agent's ([Folders outside the project](#folders-outside-the-project), [ADR-0289](../../design/adrs/0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md)). `permission_prompt` itself is unchanged.

It also refuses at once, with no thread and under `auto-approve` alike, an `Edit`, or an edit of a `MultiEdit`, whose old string ends in a space or a tab while its new string does not (S-0539). Claude Code drops trailing whitespace from the new string before flai sees the call, so the write would lose a space the agent meant to keep, and fixing it would ask you a second time ([I-0223](../../design/issues/I-0223-an-edit-whose-old-and-new-strings-end-in-a-space-drops-the-space-so-a-protected-claude-settings-json-write-needs-a-second-permission-round-to-fix.md)). The refusal tells the agent to make the edit again with both strings ending on another character, such as the next word. A flai released before S-0283 answers in a shape Claude Code reads as "Permission prompt tool returned an invalid result", so with it an allow never lets a write through and a refusal never says why (I-0082); install a release with S-0283 for the agents' MCP server to answer as described here.

For such a write it opens a thread on the story, such as "Allow Write .claude/settings.json?", that shows the whole content written or the old and new text of each edit, and the agent waits for your answer at most four minutes, or 45 seconds over HTTP. Reply as the story's owner or as the project's owner, the `owner` in `system-flow.yaml`; the thread names who may answer (S-0284, [ADR-0097](../../design/adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md)). A reply whose first word is `allow`, `yes`, `approve`, `approved`, or `ok` lets the write through, and any other reply refuses it with your words as the reason.

Confirming a recommendation on the thread answers it too (S-1100, [ADR-0420](../../design/adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md)). Confirming one that begins with `allow` lets the write through. Confirming one that begins with `refuse` refuses it, with the recommendation's words as the reason. flai refuses to write a recommendation there that begins with neither. A confirmation of any other, such as one an older flai wrote, is no answer: the write stays held, and the agent asks on the thread for your plain `allow`, so that the thread awaits you again. `flai serve`'s own confirmation after `orchestration.permissions.confirm_after` never answers. A flai released before S-1100 reads any confirmation as a refusal, so reply `allow` yourself there (I-0571).

While the delegate is on, it answers the thread for you, with `--allow` or `--deny` ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) §5). Its answer is for that one path and call, and the first answer counts, yours or its own. After a decision, [your overrule](#overruling-a-decision) counts instead: the same write made again goes by the first word of your answer, or of a reply of yours after it that allows or refuses. A denial gives the agent the delegate's reason. It answers no prompt to write a file that defines the delegate: that one waits for you. To keep every prompt for yourself, turn the class off with `flai manifest set roles.delegate.permissions.protected_paths=false`. A reply that merely has `delegate` as its author answers nothing.

The asking agent's own replies never answer, and replies by anyone else, other agents included, are not answers. When neither owner is set, any reply but the agent's answers. A flai released before S-0284 takes an answer from the story's owner alone, so a reply under another name is never seen and the write waits until Claude Code gives up on it (I-0081). An answer within the bound decides the write at once, and the thread is resolved with what was decided.

With no answer by then, or when the session ends first, the write is refused, the refusal names the thread, and the thread stays open (S-0309, [ADR-0124](../../design/adrs/0124-permission-prompt-holds-a-write-at-most-four-minutes-then-refuses-it-and-leaves.md)). An agent over HTTP meets this refusal after 45 seconds and makes the same write again once you have answered. A flai released before S-0519 holds the write four minutes over HTTP too, so Claude Code gives up first with "The operation timed out." and the thread stays open with no agent waiting on it (I-0217). The agent goes on with what does not need the write. When nothing else is left, it ends, and `flai serve` starts it again when you answer. It then makes the same write again, and your answer on the thread, a reply or a confirmation as above, decides it, and the thread is resolved. Answer whenever you come back; nothing is lost. If the agent writes other content, it opens a new thread, and the first stays open with what it showed. A flai released before S-0309 holds the write until you answer or Claude Code gives up on it after thirty minutes, and an answer given after that is lost (I-0103).

Only the story's agent makes these writes, never one of its sub-agents (S-0299, [ADR-0102](../../design/adrs/0102-while-auto-approve-is-off-flai-guard-refuses-a-story-s-sub-agent-a-write-to-a.md)). A sub-agent's write would wait on the thread, and hold its whole layer and the story's agent with it, until you answered or the wait timed out (I-0093). So while `auto-approve` is off, `flai guard` refuses a sub-agent's `Edit`, `MultiEdit`, `Write`, or `NotebookEdit` of a protected path at once, and tells it to put the file's whole new content in its final message. The story's agent is told the same before it launches any sub-agent. It makes the write itself once the layer's sub-agents are back, never while a layer runs, and you answer its thread as above, whenever you are back. A project whose `.claude/settings.json` predates S-0299 does not run `flai guard` before file writes in a story's session, so it still holds a sub-agent's write on a thread until it takes the template's settings.

`auto-approve`, off by default, lets these writes through at once, with no thread, and logs each, a story's sub-agents' included. Turn it on in a shell on the host; it applies to agents already running:

```bash
flai serve enable auto-approve    # for this project; --all-projects for every project
flai serve disable auto-approve
```

With it on, an agent can change its own settings and hooks unattended, and acceptance is where you check what it wrote. Claude Code reads its settings and hooks from the main checkout it starts in, so a write in a story's worktree changes nothing a running agent obeys until the story is merged, and a story whose branch changes a protected path is accepted by you, or by the orchestrator once the delegate agreed ([Accept and release](#accept-and-release)). No one is asked about a write then, the delegate included, so with both on the delegate's agreement is the one check before the merge. Like `auto-publish` it is your shell tool (ADR-0067): `flai serve actions` lists it, and no dashboard shows or changes it, so the dashboard token cannot give agents that right. The `flai mcp` an agent starts on stdio honours it for every agent. The shared HTTP server (`flai mcp start`) honours it only for the agent `flai serve` runs for the story whose worktree holds the path: the agent must present the credential `flai serve` made for that run, and the run must still be live. It asks every other agent on a thread, as if `auto-approve` were off, and logs why; a session with the project's token is asked whatever name it claims in `X-Flai-Agent` ([ADR-0243](../../design/adrs/0243-over-http-permission-prompt-honours-the-auto-approve-host-action-only-for-the.md), [ADR-0348](../../design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)). Other harnesses get no handler yet. For a harness that calls no permission tool, the guard holds the write and asks on the thread itself, within that harness's bound, once flai has a reader for the harness.

Until then, a harness that cannot ask before a protected write would either refuse the write outright or make it unasked. So `flai serve` does not start a story's agent on such a harness ([ADR-0131](../../design/adrs/0131-a-harness-without-a-guard-hook-runs-a-story-s-agent-but-none-of-its-roles.md)) unless one of these holds:

| Lifted by | What it means |
|-----------|---------------|
| `flai serve enable auto-approve` for the project | Protected writes go through unasked and are logged, as above |
| `flai serve agent harness <name> --deny-protected`, or the deny_protected checkbox in that harness's box on the dashboard's Settings page | Your word that your arguments for that harness deny the protected paths in its own vocabulary. flai cannot read those arguments and does not check it: if they do not deny them, the agent writes protected paths without asking. `--deny-protected=false` takes it back |

Otherwise the start is refused, naming both:

```text
harness command cannot ask before a protected write, so flai serve does not start a story's agent on it; the project's auto-approve host action, which is turned on only in a shell, lifts this, or **Deny the protected paths on command** says your arguments for it deny them (deny_protected, ADR-0131)
```

On the dashboard the refusal carries **Deny the protected paths on command**, which sets `deny_protected` on that harness after a confirmation. `auto-approve` has no button: it stays in a shell ([What you still do in a shell](../operators/index.md#what-you-still-do-in-a-shell)) (S-1056).

Claude Code asks through `permission_prompt`, so nothing changes for it. Your own command (`flai serve agent set`) cannot ask, so today a story's agent on it needs `auto-approve` or `--deny-protected`.

flai serve checks that `permission_prompt` works with each Claude Code version it runs, since a Claude Code release once changed the answer it takes from the handler and the first sign was an agent that hung (S-0286, [ADR-0106](../../design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md)). It does so for a project whose `agent`, `plan`, `orchestrate`, `analyze`, or `curate` action is on and whose agents run `claude-code`. When flai serve starts, and whenever the `claude` it runs changes, it reads `claude --version`. A version it has no record of is checked once, in the background, and no agent's start waits for it: in a scratch project in a temporary folder, with one story in progress and `auto-approve` on there, a headless `claude -p` on `haiku`, with a story's agent's permission arguments, is asked to write `.claude/flai-check.md` in the story's worktree. The file holding what was asked is a pass. One check costs about 0.02 USD. The outcome is kept in `claude-checks.json` in the `serve` folder beside flai's configuration ([Settings index](../operators/settings.md#flai-configuration)), per version and per provider.

The check runs through the provider the project's `claude-code` harness, its `Claude Code (Default)`, carries, as its agents' model calls do: the provider's base URL, its `haiku` model from the harness's `models`, and the key from its `key_env` variable (S-0360, [ADR-0369](../../design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)). So a host that reaches Claude only through OpenRouter or a LiteLLM proxy is not reported failing for want of Anthropic access. A project whose `claude-code` harness carries no provider is checked against Anthropic, recorded as `anthropic`. Each version is checked once per provider, recorded under the harness's name, `claude-code`. When the provider's key variable is unset or empty in flai serve's environment, the check is skipped: the serve log says `claude code check skipped` and names the variable, and no thread is opened. Set the variable where `flai host` runs and restart it to have the check made.

When the check fails, flai serve opens a thread, such as "Claude Code 2.1.300 through claude-code fails flai's permission_prompt check", on `system-flow.yaml` of each project it serves whose agents run `claude-code` and whose `claude-code` harness carries that provider (`anthropic` for none), quoting what Claude Code said. The agents still run, and a story that writes no protected path is not held up, but their writes to protected paths are refused until it is fixed. flai never checks a version again through the same provider, passed or failed; remove that provider's entry under the version in `claude-checks.json` to have it checked again. A check refused on your account's usage limit is neither: when Claude Code's output says the check's run ended on the limit, flai records nothing, opens no thread, and logs `claude code check refused on the usage limit` with the reset time. It checks the version again at the first look after the limit resets, or an hour after the refusal when Claude Code names no reset time; a restarted flai serve checks it at once ([ADR-0270](../../design/adrs/0270-a-permission-prompt-check-whose-claude-p-ends-on-the-harness-s-usage-limit.md)).

An agent in a container runs the Claude Code its image holds, so flai serve checks that one too (S-0618). When a container start reads from the image a version with no record through the provider of the agent's harness, the same check runs inside the image, beside the start: the image's `claude` in a `docker run` of the image, with the scratch project mounted, your login read-only, the host's network, and the provider's variables, and the image's own `flai` as its MCP server. The record names the image. A failure opens a thread such as "Claude Code 2.1.312 in flai-agent-claude-code:local through anthropic fails flai's permission_prompt check" on `system-flow.yaml` of that project alone. A version already recorded through that provider, on the host or in an image, is not checked again. A check in an image refused on the usage limit records nothing either, and the first container start after the reset, or an hour after the refusal when no reset time is named, checks it again.
