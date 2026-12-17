---
title: "Runbook: install"
updated: 2026-12-17
status: active
---

# Install

## Before you start

| Need | For | Check |
|------|-----|-------|
| Linux or macOS on amd64 or arm64 | `install.sh`; on Windows use the zip from the releases page, and note that `flai host` there has not been tried | `uname -sm` |
| `curl`, `tar`, `openssl`, and `sha256sum` or `shasum` | `install.sh`; `openssl` verifies the release's signature, and the script refuses to run without it | `command -v curl tar openssl sha256sum shasum` |
| `git` | every project command | `git --version` |
| Docker Engine 24 or newer, on `PATH` | the dashboard, and the `container` harness, which runs a story's agent in a container | `docker version` |
| A GitHub token, while the repository is private: `GITHUB_TOKEN`, `GH_TOKEN`, or `gh auth login` | the download, and the dashboard image (scope `read:packages`) | `gh auth status` |

Nothing here needs `sudo`. Everything flai keeps is under `~/.flai` and each project's `.flai-cache/`.

## flai

1. Install the newest release into `~/.flai/bin`:

   ```bash
   curl -fsSL https://raw.githubusercontent.com/bytepunx/system-flow/main/install.sh | sh
   ```

   `FLAI_VERSION=1.16.1` pins a release; `FLAI_INSTALL_DIR=/some/dir` installs elsewhere, into a folder you can already write to. The script verifies the release's signature over `checksums.txt` with the release key it carries, prints `Signature verified`, then verifies the archive's SHA-256 against `checksums.txt`. It stops, installing nothing, if either fails. A release before flai 1.42.0, the first signed one, has no signature and is refused.
2. Put the folder on your `PATH`, with the line the script prints, in your shell profile. If it says an earlier `PATH` entry takes precedence, another `flai` comes first: remove it or reorder.
3. Check it:

   ```bash
   flai version
   flai config path     # creates ~/.flai/config.json with the defaults
   flai config get
   ```

4. Change what you need in the configuration ([settings](../settings.md#flai-configuration)). Most installs change nothing. A fork of the template: `flai config set template.repo <url>`.
5. Start or join a project:

   ```bash
   flai new my-project          # a new repository from the template
   cd existing-repo && flai import   # or bring an existing one under the standard
   flai check --strict          # in a project: the repository conforms
   ```

   Both are in [the flai guide](../../users/flai.md#create-a-project). A project's `.mcp.json` runs `flai mcp` from your `PATH`, so an agent in it reaches the flai you just installed. Its `system-flow.yaml` names a default agent, `harness: claude-code`. Once you turn on the `agent` host action (`flai serve enable agent`), `flai serve` starts a ready story's agent with `claude` from your `PATH`, or the program you set for this project with `flai serve agent harness claude-code --program <path>` ([ADR-0261](../../../design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)).

If the download is refused, the repository is private and no token was found: `gh auth login`, or set `GITHUB_TOKEN`, and run it again.

If the script refuses the release, it says why: `openssl` is missing, the release has no signature, or the signature does not verify. What each means and what to do is in [What an upgrade verifies](../../users/flai.md#what-an-upgrade-verifies). To check a release yourself, follow [Check a release by hand](release-key.md#check-a-release-by-hand), which compares the key's fingerprint with [Current key](release-key.md#current-key).

## flaiover

1. Give Docker access to the image, while it is private: `gh auth refresh -h github.com -s read:packages`. `flai dashboard` logs Docker in with that token when a pull is refused ([Access to the image](../index.md#access-to-the-image)). Inside this monorepo, `flai dashboard --build` builds the image instead.
2. Decide where it listens. On a machine only you use, keep it to this machine: `flai config set dashboard.bind 127.0.0.1`. Read [Security posture](../index.md#security-posture) before you publish it on any other address.
3. In a project, start it:

   ```bash
   flai dashboard
   ```

   This pulls the image, starts the one `flaiover` container for this host, starts `flai host` (which runs `flai serve` and the project's MCP server), registers the project, and prints a login link. Run it in each project you want on the board, or once in a folder above them to serve every project below it.
4. Open the login link. The header says `host flai: connected` once `flai serve` has reached the dashboard.
5. Check it:

   ```bash
   flai dashboard status   # the container, and a host flai line
   flai host status        # the host, flai serve, and each MCP server: running
   flai serve status       # the projects served and the dashboards connected
   ```

6. Have the machine start `flai host` when it starts, so that the host, `flai serve`, the MCP servers, and the dashboard come back after a restart with no shell ([ADR-0390](../../../design/adrs/0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md)):

   ```bash
   flai host stop                  # the host flai dashboard started, so that the service runs its own
   flai host autostart enable      # a systemd user unit on Linux, a LaunchAgent on macOS
   flai host autostart status      # autostart: enabled, running; on Linux, linger: on
   ```

   Run it from the shell whose `PATH` has git, docker, and your agents' harness: the service keeps that `PATH`. Without the `flai host stop`, the service's host finds the running one and exits, and `status` says `enabled, not running` until the next boot. On Windows it is refused: start `flai dashboard` at logon from Task Scheduler instead. On WSL, have Windows start WSL at logon too (the table below). What it installs, and how to turn it off, is in [Start at boot](../index.md#start-at-boot).
7. Leave the host actions off unless you want them from the board. Each is turned on by name, in a shell: `flai serve actions` lists them, and [the operators guide](../index.md#the-push-host-action) says what each gives whoever holds the token.

| When | Do |
|------|----|
| The port is taken | `flai dashboard --port 8080`, or `flai config set dashboard.port 8080` |
| The pull is refused | The token lacks `read:packages`: step 1 again, or `flai dashboard --build` in the monorepo |
| The pull says the tag has no image for your platform | Tags published before S-0119 are amd64 only; use `--tag latest` or a newer version, or `flai dashboard --build` in the monorepo |
| `flai host` will not start: another program holds `127.0.0.1:4241` | Set `FLAI_HOST_ADDR` to another loopback address for every flai you run |
| `flai dashboard` is refused because a host runs with another configuration | One host runs per machine, for one configuration; use the same `FLAI_CONFIG`, or stop the other host with `flai host stop` |
| Pages say no flai is connected | `flai serve status` says why; `flai host restart serve` |
| `flai host autostart enable` says `linger refused:` | The unit starts at your first login, not at boot, and `flai host autostart status` says `linger: off`. An administrator can run `loginctl enable-linger <you>`, after which it says `linger: on` |
| `flai host autostart enable` is refused: no systemd user manager answers | On WSL, add `systemd=true` under `[boot]` in `/etc/wsl.conf` (as root), run `wsl --shutdown` from Windows, open WSL again, and run `flai host autostart enable` again. On other Linux, log in to a session that starts a systemd user manager, or start `flai dashboard` from the platform's own scheduler |
| On WSL, nothing runs after Windows starts | Windows starts WSL only when something first runs in it. Add a Task Scheduler task on Windows, at logon, that runs `wsl.exe --exec /bin/true` |
| The host the service started cannot find git, docker, or a harness | The service runs with the `PATH` it was enabled with: run `flai host autostart enable` again from a shell that finds them |

## Agents in containers

Only if a story's agent is to run on the `container` harness ([In a container](../../users/flai.md#in-a-container-the-container-harness)). It needs Docker Engine on the `PATH` `flai serve` runs with, the agent images, and your Claude login on this host.

1. Sign in to Claude Code on the host with `claude`, so that `~/.claude/.credentials.json` exists.
2. Get the images. You need do nothing: `flai serve`'s image job makes a missing or stale image before a start that needs it, and holds the start until it ends. To make them before the first start, or for a start outside `flai serve`, run this from the project's root, with Docker running:

   ```bash
   flai image ensure         # pull, else build, the harness images, then the project's layer
   flai image build --layer  # after a change to the layer alone
   ```

   A released flai pulls `flai-agent-bedrock` and `flai-agent-claude-code` by the digests its release's signed lists name ([the published images](agent-container.md#the-published-images)). When the pull fails, it builds them on this host from the Dockerfiles it carries. When `system-flow.yaml` names a Dockerfile under `agent.image.layer`, it then builds it over the harness image, with the build arguments `agent.image.args` gives, as `flai-agent-<key>-claude-code:local` ([settings](../settings.md#project-manifest)). To use a build command of your own, or to turn the job off, see [Your own images](agent-container.md#your-own-images). `flai check` warns `agent.image` until the images are built on this host.

   In system-flow's repository, flai is a development build, so nothing is pulled. Its build command is `scripts/agent-image.sh`, and `make agent-images` builds all three images by hand ([In this repository](agent-container.md#in-this-repository)). Its layer, `flai-agent-sf-claude-code:local`, holds the tools its tests run, about 1.56 GB. Its first build also downloads the Go and ShellCheck images, golangci-lint's source, and flai's modules.
3. Name the folder of your login, which the container mounts read-only:

   ```bash
   flai serve agent harness container --login ~/.claude
   flai serve agent show     # the image, the network, and the login
   ```

4. On a native Docker engine on Linux, not Docker Desktop, check that the MCP servers listen where a container reaches them: `flai serve mcp show` lists the addresses. `mcp.bind`'s default, `auto`, adds the bridge's gateway to 127.0.0.1 at each server start; after a change of engine, run `flai host restart mcp` ([MCP over HTTP](../index.md#mcp-over-http)). While a server does not listen there, `flai serve` refuses each container start and names `flai serve mcp bind auto` ([ADR-0293](../../../design/adrs/0293-mcp-bind-holds-one-address-or-several-or-auto-the-default-which-flai-host.md)).
5. Give a story the harness: `flai edit S-nnnn --harness container`, or `flai agent set --harness container` for every new story.

The image, the network, and the login are in the [settings index](../settings.md#flai-configuration).
