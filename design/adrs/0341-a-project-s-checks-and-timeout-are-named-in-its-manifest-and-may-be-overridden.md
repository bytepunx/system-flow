---
id: ADR-0341
title: "A project's checks and timeout are named in its manifest and may be overridden for that project alone on the host, its runs are kept under its own .flai-cache, and a host-wide list reaches no project until the operator moves it to the projects they name or clears it"
status: proposed
date: 2026-12-08
supersedes: []
superseded_by: []
refines: [ADR-0029]
---

# ADR-0341 A project's checks and timeout are named in its manifest and may be overridden for that project alone on the host, its runs are kept under its own .flai-cache, and a host-wide list reaches no project until the operator moves it to the projects they name or clears it

## Context

E-0037 makes a project's checks that project's own. Today, from S-0082 and [ADR-0029](0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md)'s `checks` host action, only the action is per project. Everything else about checks is host-wide:

| What | Where today | Code |
|------|-------------|------|
| The commands | `checks.commands` in the host configuration, a list of `{name, command}`, written by `flai serve checks set` and the dashboard's `settings.check` | `config.ChecksConfig`, `flai/internal/config/config.go`; `flai/cmd/serve_checks.go`; `flai/internal/hostapi/settings.go` |
| Which list wins | The host's list when it names any command, else the manifest's `checks:`, never both | `serve.ResolveChecks`, `flai/internal/serve/checks_config.go` |
| The timeout | `checks.timeout_minutes`, 15 when zero, for one run of all the commands; the manifest has none | `config.ChecksConfig`; `serve.DefaultChecksTimeout` |
| A run's state, cancel file, and log | `<S-nnnn>.json`, `<S-nnnn>.cancel`, and `<S-nnnn>-<time>.log` in `checks/` under flai serve's state folder, `~/.flai/serve` by default | `flai/internal/serve/checks.go` |
| Who reads them | `flai checks run`, the review pass, the kluster pass's `checksConfigOf`, `flai serve checks show`, the host API's settings and checks methods | `flai/cmd/serve_agent.go` `checksConfig` |

Two things follow:

- The host's list wins over every manifest. On the operator's host it names authstar's `integration/scripts/scenario-golden-path.sh`, so every project with the `checks` action on (system-flow, blog, might-of-math, broadkeep, and the rest) is checked with a script none of them has.
- A run is keyed by story ID alone. `S-0007` in two projects shares one state file and one cancel file: one project's run reads as the other's, a cancel in one stops the other, and the dashboard shows the wrong log.

What the configuration already does elsewhere:

- `host_actions` is keyed by the project's main-checkout root, and `agent.projects` holds per-project agent settings keyed by that root over a host-wide fallback ([ADR-0261](0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md) §3). ADR-0261 moved nothing: the host-wide values stayed the fallback.
- The close-out's state is under the project's `.flai-cache/verify/jobs/`, and the merge queue's under its `.flai-cache/merge-queue/`.
- `config.Parse` refuses an unknown key, so a key the struct drops makes every host file that holds it unreadable. The only retired-key precedent, `retiredPermissions` in `flai/internal/manifest/manifest_roles.go` (S-0868), is for the manifest, and reads the key and ignores it.
- Nothing in flai rewrites the host configuration on upgrade, and neither `flai check` nor `flai serve` says anything about the checks the host holds.

## Decision

**A project's checks and timeout are named in its manifest and may be overridden for that project alone on the host; its runs are kept under its own `.flai-cache`; and a host-wide list reaches no project until the operator moves it to the projects they name or clears it.** This refines ADR-0029's `checks` host action and S-0082's design.

Parts 1 and 4 carry the two choices asked of the operator on a thread on S-0883. Each gives its options and the one recommended; the recommended option is written as the decision until the operator answers.

### 1. Where a project's checks are named

Options:

- **A. The manifest's `checks:` alone.** The commands are committed with the project. `flai serve checks set` and the dashboard's checks settings write the manifest, through `flai manifest set` as ADR-0101 writes the strategic settings, so each change is a commit on main.
- **B. The manifest's `checks:`, and a host-local override for that project (recommended).** The host configuration gains `checks.projects`, a map keyed by the project's main-checkout root, as `host_actions` and `agent.projects` are keyed, each entry `{commands, timeout_minutes}`. `flai serve checks set`, `timeout`, `clear`, and `show`, the dashboard's checks settings, and the host API's settings methods write and read the entry of the project they act for, and write nothing in the repository.

With B, which wins: a project's commands are its override's when the override names any, else its manifest's `checks:`, never a merge of the two, as `ResolveChecks` decides between the host and the manifest today. No other project's entry, and no host-wide list, is ever read for it.

B is recommended because:

- The commands that need this host's own setup (a script outside the repository, a local cluster, a credential the host holds) stay off the repository, as today.
- The dashboard's settings page and `flai serve checks` keep writing the host configuration without a commit, under the `settings` host action, as S-0082 built them.
- It follows `agent.projects`, so an operator finds per-project host settings in one shape.

### 2. Where the timeout is named

The timeout is named beside the commands, in both places:

- The manifest gains `checks_timeout_minutes`, an integer beside `checks:`. `checks:` stays a list, so no manifest that names checks today changes.
- An override entry carries `timeout_minutes`.

It resolves field by field: the override's `timeout_minutes` when set, else the manifest's `checks_timeout_minutes` when set, else 15. So an operator may give a project a longer run on this host while the project's own commands run. The timeout still bounds one run of all the commands together.

### 3. Where a run is kept

A run's state, cancel file, and log are kept in the project's main checkout, at `.flai-cache/checks/<S-nnnn>.json`, `.flai-cache/checks/<S-nnnn>.cancel`, and `.flai-cache/checks/<S-nnnn>-<UTC time>.log`, as the close-out's and the merge queue's state are.

- A story ID two projects share is told apart by the project the folder is under: each project's `S-0007` has its own state, its own cancel file, and its own logs. Every reader and writer, `flai checks run`, `status`, and `cancel`, the review pass, the kluster pass, and the host API's `checks.status` and `checks.tail`, takes the project it acts for and reads that project's folder alone.
- The runs left under `~/.flai/serve/checks/` are not moved, since nothing in them names their project. flai no longer reads them as runs; `log.read` still reads their logs. A story still in review shows no checks run until its checks run again. The operator may delete the folder.

### 4. What an upgrade does with a host-wide list

Options:

- **A. Kept as a warned fallback.** The host-wide `checks.commands` and `checks.timeout_minutes` stay in force for every project with the `checks` action on and no override of its own, as ADR-0261 kept the host-wide agent settings, and `flai check` and `flai serve` warn until the operator moves them. Until then every such project keeps running authstar's script: the defect stays, warned.
- **B. Moved to every project with the `checks` action on, automatically.** No project loses or gains a command, and nothing is asked. It writes authstar's script into the override of every project that should not run it, so the defect becomes each project's own setting.
- **C. Reaches no project until the operator moves or clears it (recommended).** The two keys stay readable, so the host configuration still parses, but no run reads them. While the host configuration holds a host-wide list:
  - every checks run on the host is refused, naming the list and the two commands that settle it, so no project silently runs another's commands or silently runs its manifest's in their place;
  - `flai serve checks move --to <root> [--to <root> ...]` copies the list and the timeout into the override of each project named, leaving an override a project already has as it is and naming it, and then removes the host-wide keys;
  - `flai serve checks clear` with no project removes them;
  - once they are gone, each project runs its own: its override, else its manifest's `checks:`, else nothing, refused as today with "no checks are named".

With C, the operator is told by both:

- **`flai serve`**, at start and whenever it reads the host configuration again, journals a warning, and opens one thread to the operator on the `system-flow.yaml` of each served project with the `checks` action on, naming the list and the move and clear commands, and resolves each once the keys are gone.
- **`flai check`**, run in a project with the `checks` action on, warns `checks.host-wide`, reading the host configuration as `check/image.go` reads it for the agent images. A check scoped to a story leaves it out unless the story changes `system-flow.yaml`, as ADR-0255 leaves out the `agent.image` findings only the host clears.

C is recommended because it is the only option under which no project silently loses or gains checks: the list reaches no project, the refusal says why at the first run, and the operator, who alone knows which project the list was written for, names it.

The keys stay readable for as long as a host configuration may hold them. flai never removes them but through `move` and `clear`.

## Consequences

- S-0884 moves the run state, S-0885 resolves the commands and the timeout per project and gives `flai serve checks` its project, S-0886 builds `move`, the refusal, and the two warnings, and S-0887 makes the dashboard's checks settings and a story's checks panel per project. Each updates `design/system/flai-cli.md`, `design/system/project-manifest.md`, `design/system/kluster.md`, `docs/operators/settings.md`, and `docs/users/flai.md` where it changes what they describe.
- Until the operator moves or clears the list on a host, every checks run there is refused, including those of projects whose manifests name checks. On the operator's host that costs nothing that works today: those runs run authstar's script.
- A host configuration that holds `checks.projects` is refused by a flai older than the one that adds it, as any new host key is.
- `flai serve checks` and the dashboard act on one project at a time; an operator who wants one list for several projects sets it for each, or commits it in each manifest.
- An agent reading a project's manifest does not see a host override. `flai serve checks show` and the dashboard's settings page show which list a project runs and where it came from.

## Alternatives considered

- **The manifest's `checks:` alone (part 1, option A).** One place, versioned, visible to agents. Left because each change from the dashboard or `flai serve checks` becomes a commit on main, and commands that need this host's own setup would be committed for every clone.
- **A host-local list per project with no manifest `checks:`.** Left: the manifest's `checks:` already exists, travels with the clone, and is what a project with no host override runs.
- **The override merged with the manifest's list.** Left, as S-0082 left it: a merge makes it unclear which commands run, and a project could not drop a manifest command on one host.
- **The timeout as a field of `checks:` made a mapping.** It would change the shape of every manifest that names checks. A sibling key changes none.
- **A per-command timeout.** Nothing asks for it; the run's timeout stays one bound for all the commands.
- **The run state under flai serve's state folder, keyed by project key and story.** It keeps a project's runs away from its own `.flai-cache`, where its close-out and merge queue state are, and from `log.read`'s rule for the project's cache.
- **Moving the runs under `~/.flai/serve/checks/` to their projects.** Nothing in them names their project.
- **A kept warned fallback (part 4, option A).** Leaves authstar's script reaching every project until the operator acts; the warning does not stop the wrong commands running.
- **An automatic move to every project with the action on (part 4, option B).** Makes the wrong commands each project's own setting.
- **Telling the operator through `flai serve` alone, or `flai check` alone.** `flai serve`'s thread reaches an operator who uses the dashboard; `flai check` reaches one who works in a shell or CI. The refused run reaches both.
