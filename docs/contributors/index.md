---
title: Contributors guide
updated: 2026-12-29
status: draft
---

# Contributing to system-flow

This monorepo builds itself with its own conventions. Start with the root `CLAUDE.md` and `wip/agents/index.md`, then the [design index](../../design/system/README.md).

| Part | Folder | Stack |
|------|--------|-------|
| Standard | `design/` | Markdown |
| Template | `template/` | Go text/template files, see the [template guide](template.md) |
| CLI | `flai/` | Go 1.26, see [go.md](../../design/tech/go.md) |
| Dashboard | `flaiover/` | SvelteKit 2, Svelte 5, Tailwind 4, see [sveltekit.md](../../design/tech/sveltekit.md) |

## Working a story

1. Pull a `ready` story from `wip/kanban/board.md` to `in-progress`.
2. Open its narrative under `wip/agents/`.
3. Keep the narrative's current state and next steps true as you go, with `flai stream state`.
4. Meet the definition of done in [workflow.md](../../design/system/workflow.md), move the story to `review`, open a pull request that names the story.

## What your change is held to

The operator works through flaiover ([ADR-0385](../../design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md)). A feature you add can be used from the dashboard, or its design says why not. When you meet a step that sends the operator to a shell for something flaiover could do, record it with `flai issue new`, class `efficiency`. A change that adds or removes such a step also changes the operators guide's [list of them](../operators/index.md#what-you-still-do-in-a-shell). This is no reason to weaken a consent, a permission, or a host action that protects the operator.

## Running the dashboard from source

This repository builds both sides from source: flai from `scripts/flai.sh`, with no release stamp, and the dashboard from `flai dashboard --build`, an image on no signed digest list. flai and the dashboard refuse such builds unless unsigned builds are allowed ([Allowing unsigned builds](../operators/index.md#allowing-unsigned-builds-s-0239)). Allow them in the configuration `scripts/flai.sh` uses, `.flai-cache/config.json`:

```sh
scripts/flai.sh config set dashboard.allow_unsigned true
scripts/flai.sh dashboard --build
```

When the `flai serve` that dials the dashboard runs with another configuration, such as the installed flai's `~/.flai/config.json`, set it there too: `flai config set dashboard.allow_unsigned true`. `flai serve` reads it before each dial and needs no restart. `--build` starts the container with `FLAIOVER_ALLOW_UNSIGNED=1`, so the dashboard accepts a flai with no stamp.

Expect it to be shown, never silent:

- A banner on every dashboard page, headed `unsigned allowed: flai`, `unsigned allowed: dashboard`, or `unsigned allowed: flai and dashboard`, and the same words beside the project in the switcher.
- `unsigned allowed: <sides>` in `flai serve status`, `flai host status`, and `flai dashboard status`.
- One `warn` per connection in `serve.log`, `connection allowed unsigned`.

## Tools and environment

Every script in `scripts/` sources `scripts/env.sh`, which sets this environment:

| What | Value |
|------|-------|
| `PATH` | The tree's own `bin/`, then the main checkout's `bin/` (from a story worktree under `.flai-cache/worktrees/`), then the main checkout's pnpm, then `~/go/bin` |
| `FLAI_CONFIG` | `.flai-cache/config.json` in the main checkout, unless already set |
| `FLAI_CACHE_DIR`, npm and pnpm caches | Under the main checkout's `.flai-cache/` |
| `LITELLM_BASE_URL`, `LITELLM_API_KEY`, `FLAI_TEST_LITELLM_HAIKU` | From `.flai-cache/litellm/litellm.env` when `scripts/litellm.sh up` has written it and the environment does not already set them: the local LiteLLM proxy and its budgeted virtual key, for the gateway tests and the agents `flai serve` starts; `up` writes `FLAI_TEST_LITELLM_HAIKU` as `LITELLM_HAIKU_MODEL` when that is set, and the script's default otherwise |

`FLAI_CONFIG` also decides which host actions the tree's flai sees, and the merge queue is one of them. While the merge queue can batch, the close-out leaves the tiers its workflow file leaves to the queue's batch ([ADR-0174](../../design/adrs/0174-while-the-merge-queue-can-batch-flai-verify-and-the-close-out-leave-the-test.md)). This repository's board has the validating lane, so its queue builds no batch and nothing is left to one. `scripts/close-out.sh` runs the tree's flai, so the host action must be on in this configuration too, not only in flai serve's. Turn it on from the main checkout:

```sh
scripts/flai.sh serve enable merge-queue
```

Without it, every close-out that changes `flai/` runs both tiers, about twelve minutes a round, which is longer than an agent's ten-minute tool call. `flai verify` then prints, before its outcome, the tiers it ran and the condition that is off (S-0466).

Run `make install-tools` once, from any tree: it installs the pinned golangci-lint v2, GoReleaser, ShellCheck, and markdownlint-cli2 into the main checkout's `bin/`, so every story worktree lints with them. `make flai-test` names the golangci-lint it runs and stops if it is not v2. `scripts/lint-md.sh` runs the installed markdownlint-cli2 when it is the version the script pins, and starts it through `npx` otherwise, about 0.7 to 0.9 s slower a run; its first line says which it ran.

### Git identity in tests

The `go-test`, `integration-changed`, `integration`, and `race` tiers, `make test`, and `make flai-test` run `go test` with none of your git configuration or identity, as a CI runner has none ([workflow](../../design/system/workflow.md#what-a-close-outs-go-tests-run-s-0722)). `scripts/no-git-identity.sh` does it, and you can run a command of your own through it:

```sh
scripts/no-git-identity.sh go test ./internal/serve/ -run TestALanding
```

A test that commits or rebases in a repository with no identity of its own fails there, though it passes under your own `~/.gitconfig`. Git says `Author identity unknown` or `Committer identity unknown`, then `fatal: no email was given and auto-detection is disabled`. The code under test may give it in its own words instead, such as `committed false`, or a landing sync that git stopped with no path in conflict.

Give the test's repository its own identity, right after `git init`:

```go
runGit(t, root, "init", "-q", "-b", "main")
runGit(t, root, "config", "user.name", "t")
runGit(t, root, "config", "user.email", "t@example.com")
```

`landSyncLab` in `flai/internal/serve/landsync_test.go` does this. An identity given only to the test's own git, with `-c` or in its environment, does not reach the git that flai runs. In a test that does not call `t.Parallel`, `gittest.Identity` from `flai/internal/gittest` does the same for the whole test, with `t.Setenv`, which a parallel test cannot use.

### Which Go tests run when

`flai test <path>...` runs the short Go tests of the packages you name and of those that import them. The tests that need real git skip there. Run them before the close-out by naming their suite:

```sh
flai test --suite integration-changed flai/internal/taskdone
```

A close-out runs that tier for what the branch changed, on one core, so several close-outs at once do not saturate the host. The whole Go suite, on four cores, and the smoke tests run once the story enters the validating lane, after review. A failure there sends the story back ([ADR-0409](../../design/adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md), [workflow](../../design/system/workflow.md#what-this-repository-runs-before-the-lane-and-in-it-s-1078)). `make integration` runs the whole suite as the lane does.

### Race detector

Neither a close-out nor the validating lane runs the race detector (S-0722, [workflow](../../design/system/workflow.md#what-a-close-outs-go-tests-run-s-0722)). The race detector is the `race` tier of `system-flow.yaml`, a manual tier like `gateway`: it runs the whole Go suite under `-race` on every core, only when you name it.

```sh
flai test race                # or make race, or scripts/integration.sh --race
```

`make flai-test` runs it too. No close-out, `flai test --all`, or merge queue batch does, so a data race in your change is not caught before review. Run it after a change to concurrent code, such as goroutines, locks, channels, or shared caches, and before a release.

### Gateway checks

The gateway checks run `claude -p` through a gateway with the `claude-code` adapter's arguments, `flai guard`, and `permission_prompt` on, and log what the gateway charged beside Claude Code's `total_cost_usd`. Each run spends real money on the gateway's key. They are the only check that the guard and `permission_prompt` hold through a gateway (S-0351, S-0356). `scripts/gateway-smoke.sh` runs the check of each gateway whose variables are set and prints one line for each it skips, naming the variables missing. It is the `gateway` tier of `system-flow.yaml`, a manual tier, which runs only when it is asked for:

```sh
flai test gateway             # or scripts/flai.sh test gateway, or scripts/gateway-smoke.sh
```

A run starts in one of three ways:

- by name in a shell, `flai test gateway`;
- with **Run now** on the dashboard's Ops › Tests page, while the `manual-tests` host action is on;
- on its `test_schedules` entry in `system-flow.yaml`, which `flai serve` runs while `manual-tests` is on.

Each run by name, from any of the three, keeps its record under `.flai-cache/tests/gateway/` of the checkout it ran in: `last.json`, the result with its start and end, and `last.log`, the whole output, both replaced by the next run. `flai test --manual` lists the manual tiers with their schedules and last runs, and the Tests page shows the same. A second run while one holds `.flai-cache/tests/gateway/lock` is refused, naming the run under way. `scripts/gateway-smoke.sh` run alone keeps no record.

No path selects it, and neither `flai test --all`, a close-out, nor the merge queue's batch runs it: since S-0548 the smoke tier no longer ends with it, so no batch spends gateway money or fails on a provider's answer, as one did on OpenRouter's 402 on 2026-10-31. The go-test, integration-changed, and integration tiers skip `^TestGateway`, and `make test` never runs them. So name a gateway test `TestGateway…` only when it is a paid check the script runs by name; a test that needs no network takes another name, or it runs in no tier, and `TestOnlyThePaidChecksAreNamedTestGateway` fails on it (I-0334). A check whose key is out of credit fails once, naming the provider's 402, which adding credit or raising the key's limit clears ([what it prints](../operators/index.md#the-manual-tests-host-action-the-gateway-checks-on-a-schedule-s-0548-s-0985)). How to set the tier's schedule, turn `manual-tests` on, and put the keys where a scheduled run gets them is in the [operators guide](../operators/index.md#the-manual-tests-host-action-the-gateway-checks-on-a-schedule-s-0548-s-0985).

What a run spends: in the batches of 2026-10-29 and 2026-10-30, the OpenRouter check raised its key's usage by 0.085 to 0.087 USD, which Claude Code counted as about 0.33 USD, and the LiteLLM check ran on a free model, so its key's spend did not move, though Claude Code counted 0.29 to 0.36 USD for it. That Claude Code figure, about 0.32 USD a check, is what `FLAI_TEST_GATEWAY_BUDGET` caps, for each check's session; a run of both takes 70 s to 194 s.

To run the tier and spend nothing, unset the keys. Unsetting `LITELLM_BASE_URL` is not enough, because `scripts/env.sh` then reads it and the virtual key from `.flai-cache/litellm/litellm.env`; set it to a placeholder instead, so that the LiteLLM check skips for want of `LITELLM_API_KEY`:

```sh
env -u OPENROUTER_API_KEY -u LITELLM_API_KEY LITELLM_BASE_URL=unset flai test gateway
```

| Variable | Default | What |
|----------|---------|------|
| `OPENROUTER_API_KEY` | none: the check skips | The OpenRouter key the check runs on |
| `FLAI_TEST_OPENROUTER_HAIKU` | `anthropic/claude-haiku-4.5` | The OpenRouter model `haiku` resolves to |
| `LITELLM_BASE_URL` | none: the check skips | The LiteLLM proxy's root, such as `http://127.0.0.1:4000`; the check runs through its unified `/v1/messages` |
| `LITELLM_API_KEY` | none: the check skips | The proxy's virtual key the check runs on |
| `FLAI_TEST_LITELLM_HAIKU` | The first that answers of `litellmHaikuDefaults` in `gateway_test.go`, in order, each as `openrouter-messages/<slug>`: `nvidia/nemotron-3-ultra-550b-a55b:free`, `minimax/minimax-m3.1-flash:free`, `nvidia/nemotron-3.5-lightning:free` | The proxy's model `haiku` resolves to on the unified route. Unset, or a slug on the list, the check probes the list in order, runs on the first slug the proxy answers 2xx, and logs each it passed over; when none answers, it fails, naming each slug and its answer. A slug not on the list is used alone, and fails the check when the proxy refuses it. The defaults are free OpenRouter models, so the check spends nothing. `scripts/litellm.sh up` sets it in the key file: `admin.env` keeps `LITELLM_HAIKU_MODEL` only when it was set, and drops it when it is a default the script has retired |
| `FLAI_TEST_LITELLM_PASSTHROUGH` | unset: the pass-through skips | `1` runs the check through the proxy's `/anthropic` pass-through too, on `claude-haiku-4-5`; it forwards to Anthropic only, so it needs the proxy's upstream `ANTHROPIC_API_KEY` and spends on it |
| `LITELLM_MASTER_KEY` | none: the spend log is not read | The proxy's master key, the only key that reads `/spend/logs`; without it the check logs the virtual key's spend from `/key/info` alone |
| `FLAI_TEST_GATEWAY_BUDGET` | `1.00` | Each check's `max_budget_usd`, held to Claude Code's own count, which runs three to four times what OpenRouter charges; an OpenRouter check costs about $0.09 at OpenRouter and $0.33 in Claude Code's count |

Give the key a credit limit of its own on OpenRouter's keys page, so that a run gone wrong cannot spend past it, then run one check:

```sh
OPENROUTER_API_KEY=sk-or-... FLAI_TEST_GATEWAY_BUDGET=0.50 scripts/gateway-smoke.sh
```

For LiteLLM, `OPENROUTER_API_KEY=sk-or-... scripts/litellm.sh up` starts a local proxy that reaches OpenRouter's models as `openrouter-messages/<slug>`, in Anthropic's format through OpenRouter's Anthropic API, Anthropic's too when `ANTHROPIC_API_KEY` is set, and issues a virtual key with a `max_budget` (`LITELLM_MAX_BUDGET`, default 5 USD per 30 days), so a run gone wrong cannot spend past it. `scripts/env.sh` reads the key file it writes, so `scripts/gateway-smoke.sh` runs the LiteLLM check with no variable set by hand. The master key stays in `.flai-cache/litellm/admin.env`; set `LITELLM_MASTER_KEY` from it for one run when you want the spend log's rows:

```sh
LITELLM_MASTER_KEY="$(sed -n 's/^LITELLM_MASTER_KEY=//p' .flai-cache/litellm/admin.env)" scripts/gateway-smoke.sh
```

What each check found is in [agent-adapters.md](../../design/system/agent-adapters.md) § Checked against OpenRouter and § Checked against LiteLLM.

### Forge check

`flai/tests/integration/forge_github_test.go` reads a real GitHub repository through the forge adapter ([ADR-0165](../../design/adrs/0165-a-project-chooses-local-or-pull-request-acceptance-in-its-manifest-flai-reaches.md)). It writes nothing to the repository, and it is skipped, naming what is missing, unless the repository and the token are set.

| Variable | Default | What |
|----------|---------|------|
| `FLAI_FORGE_TEST_REPO` | none: the check skips | The repository, as `owner/name`, such as `bytepunx/system-flow` |
| `GITHUB_TOKEN` | none: the check skips | A token that can read the repository; `GITHUB_TOKEN="$(gh auth token)"` lends it `gh`'s for one run |
| `FLAI_FORGE_TEST_HEAD` | unset: checks and reviews are not read | A branch of the repository with an open pull request, whose checks and reviews the check reads |
| `FLAI_FORGE_TEST_API` | `https://api.github.com` | The API's root, for GitHub Enterprise |

An agent `flai serve` starts gets flai serve's environment without `FLAI_HOST_URL`, `FLAI_HOST_TOKEN`, and `FLAI_CONFIG`, plus `FLAI_AGENT`, `FLAI_STORY`, `FLAI_SESSION`, and `FLAI_STARTED_BY`. A `flai serve` it runs to try a change, with a `--config` of its own, does not reach the operator's host. `scripts/flaiover-dev.sh` gives the dev server the dashboard token file that `flai dashboard token --json` names.

## Changing a decision

Write a new ADR in `design/adrs` that supersedes the old one, then update `design/system` and `design/tech` in the same pull request.

## Releasing

Releases are per component and computed from what was accepted, never tagged by hand; the rules are in [git.md](../../design/conventions/git.md). Publishing, `flai release --pending` after a fetch or the board's Publish action, bumps each component that has accepted work since its last release, and is the one way accepted work reaches the remote ([ADR-0067](../../design/adrs/0067-accepted-work-reaches-the-remote-only-when-it-is-published-and-agents-publish.md)):

- `flai`: tag `flai/vX.Y.Z`, GoReleaser publishes binaries.
- `flaiover`: tag `flaiover/vX.Y.Z`, the image workflow publishes to GHCR.
- Template: the version in `template/template.yaml` and an entry in `template/CHANGELOG.md`, then published to its own repository.

## The template

The template is developed in `./template` and published to [bytepunx/system-flow-template](https://github.com/bytepunx/system-flow-template), which is flai's default source. This repository keeps `template.repo: ./template` in `system-flow.yaml` so it develops against the working copy. How to edit, test, version, and publish it, here or in a fork: the [template guide](template.md).
