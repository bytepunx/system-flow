---
title: "Runbook: update"
updated: 2027-01-02
status: active
---

# Update

flai and the dashboard are released separately (`flai/vX.Y.Z` and `flaiover/vX.Y.Z` tags) and are updated separately. Neither update touches a project's files. Bringing a project to a newer template is in [migrate.md](migrate.md#a-project-to-a-newer-template).

Before either, read the release notes on the [releases page](https://github.com/bytepunx/system-flow/releases) for anything marked breaking, and the operators guide's sections headed "Upgrading from", which say what to do when a release changed how things are kept.

## flai

1. See whether there is one:

   ```bash
   flai self-upgrade --check   # the installed version and the newest
   flai host check             # the same, for the flai the host runs
   ```

   Agents stop closing tasks only behind a release that raised the major version or flai's task-done rules number, `task_done_rules` in `flai version --json`; behind any other release the host only warns ([ADR-0180](../../../design/adrs/0180-flai-task-done-refuses-an-older-flai-only-when-the-newest-flai-release-raised.md)); see [Keeping the host's flai current](../index.md#keeping-the-hosts-flai-current).

2. Update, and restart everything that runs flai, in one step:

   ```bash
   flai host upgrade
   ```

   The host's flai verifies the release's signature with the release key built into it, downloads the archive and checks it against the signed `checksums.txt`, installs it over the flai it runs, then stops `flai serve` and every MCP server it runs and starts itself again on the new binary. From the dashboard, the Upgrade button does the same once the `host` host action is on.
3. Or, with no host running, or to choose the release:

   ```bash
   flai self-upgrade                   # the newest
   flai self-upgrade --version 1.16.1  # a given release
   flai host stop && flai host start   # a running host keeps the old binary until it restarts
   ```

   If the release is refused, nothing was installed and nothing restarted. The refusal names the release and why: it has no signature, its signature does not verify, or it is signed by a key this flai does not know. For an unknown key it names the release to install first: install that one with `--version`, then upgrade again. What each refusal means is in [What an upgrade verifies](../../users/flai.md#what-an-upgrade-verifies), and the key's fingerprint under [Current key](release-key.md#current-key).

4. Check it:

   ```bash
   flai version
   flai host status   # every process on the same version
   ```

5. Or let `flai serve` do it: with the `auto-upgrade` host action on for a project (`flai serve enable auto-upgrade`, in a shell), `flai serve` asks the host for each newer flai release tagged in the project's history, within about a minute of its being published. It first waits for the close-out, state, and kluster jobs it runs, and for the answers the assistant is writing in the dashboard ([ADR-0441](../../../design/adrs/0441-the-auto-upgrade-waits-for-the-assistant-s-turns-from-the-dashboard-as-it-waits.md)), for at most 45 minutes. It starts no new job meanwhile, but for a deploy or checks run that a running state job waits on, which it starts so that the state job can end (S-0923, [ADR-0358](../../../design/adrs/0358-the-upgrade-s-drain-starts-a-kluster-job-a-running-state-job-waits-on-a-state.md)). Off, it asks you on a thread on the project's `system-flow.yaml`. A host older than flai 1.50.1 has no such check: upgrade it once by hand, as in step 2, first. See [Keeping the host's flai current](../index.md#keeping-the-hosts-flai-current).
6. Agents already running keep the flai they started with: an MCP server that `.mcp.json` started over stdio runs until its session ends. An MCP server that is flai 1.51.1 or newer closes tasks through the flai now installed ([ADR-0160](../../../design/adrs/0160-an-outdated-mcp-server-s-task-done-closes-the-task-with-the-installed-flai-once.md)). An older one keeps refusing `task_done` after a release that stops agents, as step 1 says: start its session again, or have its agent run `flai task done` in a shell.
7. Look for a host-wide checks list. An upgrade does not change the host configuration. A host-wide `checks.commands` or `checks.timeout_minutes` from an older flai reaches no project, and while the configuration holds either, every checks run on the host is refused ([ADR-0341](../../../design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md)). `flai serve`'s start warning, its thread on `system-flow.yaml` in each served project with the checks action on, and `flai check`'s `checks.host-wide` say so too. The thread resolves on its own once the list is gone.

   ```bash
   flai serve checks show                                 # prints the refusal and the list, when one is held
   flai serve checks move --to ~/git/one --to ~/git/two   # into the projects it was written for
   flai serve checks clear --host-wide                    # or remove it
   ```

   What each does is in [The checks host action](../index.md#the-checks-host-action-s-0082).

### To go back, or to a chosen release

1. List the published releases, newest first:

   ```bash
   flai host versions          # through the host
   flai self-upgrade --list    # where no host runs
   ```

   Each list marks the installed release, the newest, any below the `flai.minimum` of a project `flai serve` serves, and, `not installable`, any the flai that would install it cannot verify. Those are refused, so you cannot go back past flai 1.42.0, the first signed release.
2. Install one:

   ```bash
   flai host upgrade --version 1.16.1     # through the host
   flai self-upgrade --version 1.16.1     # where no host runs; then restart the host as in step 3
   ```

   A release that is not published is refused, naming the published ones, before anything is downloaded. A release below a project's `flai.minimum` is installed with a warning: a flai below it will not read that project. Through the host, an earlier release restarts the host, `flai serve`, and the MCP servers exactly as installing the newest does.

From the dashboard, the flai host area of the Updates page has **Versions**, which lists the same releases and deploys a chosen one once the `host` host action is on ([flaiover guide](../../users/flaiover.md#host)).

A `flai` that runs from inside a system-flow project, such as a checkout's own `bin/flai`, is not replaced: `flai self-upgrade` installs the release into `~/.flai/bin` (or `FLAI_INSTALL_DIR`) and says to put that folder first on your `PATH`.

## flaiover

1. See whether there is one:

   ```bash
   flai dashboard check
   ```

2. Update:

   ```bash
   flai dashboard upgrade
   ```

   It resolves `dashboard.tag` to a flaiover release, `latest` for the newest or `X.Y.Z` for that one, and verifies the release's signed digest list with the key built into flai. When the running image is not on the list, it pulls the release by digest, `ghcr.io/bytepunx/flaiover@sha256:…`, starts it beside the running container, waits for it to answer healthy, and only then replaces the running one. If the new one never answers healthy, the running container is left as it was and the command says why. If it answers healthy but then fails to start in the running one's place, the command starts the previous image again and fails with an error ending `<name> runs the previous image <ref> again`. Only if that fails too does the error end `the dashboard is down: run flai dashboard to start it`; run `flai dashboard`. From the dashboard, its own Upgrade button does the same once the `dashboard` host action is on.

   If the release is refused, nothing was pulled and the running container is as it was. The refusal names the release and why: it publishes no digest list, its list's signature does not verify, or the list is signed by a key this flai does not know. For an unknown key, upgrade flai first ([flai](#flai)), then the dashboard. What each refusal means is in [What the dashboard verifies](../../users/flai.md#what-the-dashboard-verifies).
3. Check it: `flai dashboard status` shows the image's digest and the release whose signed list names it, and the dashboard's `/metrics` reports the release in `flaiover_build_info`. Browser sessions survive: the login token did not change.

### To go back, or to a chosen release

1. List the published releases, newest first. Each is a `flaiover/vX.Y.Z` tag, and its image tag is the bare `X.Y.Z`:

   ```bash
   flai dashboard versions   # marks the running release, the configured tag, the newest, and the not deployable
   ```

   A release is `not deployable` when it has no digest list this flai can verify, such as one from before signing. flai refuses to run it.

2. Deploy one:

   ```bash
   flai dashboard upgrade --published --tag 0.27.4
   ```

   It swaps the container as `flai dashboard upgrade` does, by digest, only once the new one answers healthy. With `--published` a tag that is not a published release is refused, naming the published ones, and so is a release that is not deployable, naming why and the deployable ones, before anything is pulled. Only `--image` naming another repository, such as a mirror's, runs a tag as given, unsigned.

From the dashboard, the Dashboard area of the Updates page has **Versions**, which lists the same releases and deploys a chosen one once the `dashboard` host action is on ([flaiover guide](../../users/flaiover.md#host)).

A chosen release applies to the container, not the configuration. It keeps running through restarts (`flai dashboard restart`, or flai host's watch) until the next `flai dashboard upgrade` without a tag, the page's Upgrade, which goes to the configured `dashboard.tag`, or until `flai dashboard` starts a container after `flai dashboard stop` ([ADR-0118](../../../design/adrs/0118-a-dashboard-release-chosen-on-the-updates-page-keeps-running-through-restarts.md)).

`dashboard.tag: latest` is the newest flaiover release. To stay on a release, pin its version, then upgrade to it:

```bash
flai config set dashboard.tag 0.27.4   # or dashboard.tag in system-flow.yaml, for one project
flai dashboard upgrade
```

### Released and unreleased images

| Tag | Built from | Signed |
|-----|------------|--------|
| `X.Y.Z`, and its major `X` | a `flaiover/vX.Y.Z` tag | yes: the image carries a cosign signature by the release key, and its digests are on the release's signed digest list |
| `latest`, `sha-<short>` | every push to main | no: no signature, on no digest list |

The registry's `latest` and `sha-*` are builds of main, not releases, and `flai dashboard` does not run them from `ghcr.io/bytepunx/flaiover`: there `dashboard.tag: latest` is the newest release, and `sha-*` is refused as not a release version. `--build`, and `--image` naming another repository, run what they name and are reported unsigned. How the list and the check work is in [release-signing.md](../../../design/system/release-signing.md#the-digest-list).

### Check a release image by hand

1. From the release `flaiover vX.Y.Z` on the [releases page](https://github.com/bytepunx/system-flow/releases), download `flaiover_X.Y.Z.digests` and `flaiover_X.Y.Z.digests.sig`, and `cosign.pub` from the same release or from your own copy. Compare the key's fingerprint with the one under [Current key](release-key.md#current-key) first.
2. Verify the list, with cosign:

   ```bash
   cosign verify-blob --key cosign.pub --signature flaiover_X.Y.Z.digests.sig --insecure-ignore-tlog flaiover_X.Y.Z.digests
   ```

   or with openssl:

   ```bash
   openssl base64 -d -A -in flaiover_X.Y.Z.digests.sig -out flaiover_X.Y.Z.digests.der
   openssl dgst -sha256 -verify cosign.pub -signature flaiover_X.Y.Z.digests.der flaiover_X.Y.Z.digests   # Verified OK
   ```

3. Verify the image's signature in the registry, by the `index` line's digest:

   ```bash
   cosign verify --key cosign.pub --insecure-ignore-tlog=true ghcr.io/bytepunx/flaiover@sha256:…
   ```

4. Check that the image you run is on the list: `docker image inspect --format '{{json .RepoDigests}}' "$(docker inspect --format '{{.Image}}' flaiover)"` names a digest the list has. `flai dashboard status` does the same against the lists flai verified.
