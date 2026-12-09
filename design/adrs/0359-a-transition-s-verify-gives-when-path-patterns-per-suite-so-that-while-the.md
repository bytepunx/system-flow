---
id: ADR-0359
title: "A transition's verify gives when, path patterns per suite, so that while the merge queue can batch a move needs the suite only for a story they match, ADR-0323's mapping carries a queue tier's when over to it, and once a project's file gives verify.when, queue and when are ignored on every tier"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0312, ADR-0323]
topics: [cli, flai, workflow, manifest]
---

# ADR-0359 A transition's verify gives when, path patterns per suite, so that while the merge queue can batch a move needs the suite only for a story they match, ADR-0323's mapping carries a queue tier's when over to it, and once a project's file gives verify.when, queue and when are ignored on every tier

## Context

[ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §2 lets a transition's `verify` name the suites a move by it needs. It has no path condition. [ADR-0323](0323-a-tier-s-queue-and-when-are-read-as-the-workflow-file-s-suites-a-suite-all-of.md) read a tier's `queue` without `when` as the workflow file's suites and retired it. It left a `queue` tier that gives `when` out of the migration, because the file could not say what `when` says: the close-out runs the tier for a story whose claim or changed paths match, and leaves it to the batch otherwise ([ADR-0233](0233-while-the-merge-queue-can-batch-the-close-out-runs-a-queue-tier-whose-when.md)). The operator chose on TH-1336 to keep that migration exact, and asked for a story to give `verify` a path condition.

So such a tier keeps both keys, honoured whatever the file says, and the manifest and the file still say one thing twice. In this repository `integration` and `smoke` give `queue: true` and `when: ["flai/**", "template/**"]` for that reason ([I-0429](../issues/I-0429-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md)). Neither key can be retired while they stand.

## Decision

A transition's `verify` gives `when`, path patterns for each suite it conditions. While the merge queue can batch, a move by the transition needs such a suite only for a story whose claim or changed paths match one of its patterns, and leaves it to the batch otherwise. flai applies it by giving the suite's tiers the `queue` and `when` the code of ADR-0174, ADR-0221, and ADR-0233 already judges. ADR-0323's mapping carries a `queue` tier's `when` over to it. Once a project's file gives `verify.when`, flai ignores `queue` and `when` on every tier.

### 1. The shape

The mapping form of a transition's `verify` may give `when`: a map from a suite to a non-empty list of path patterns, in the language a tier's `paths` and `when` use. For example:

```yaml
verify: {suites: all, severity: warn, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}
```

- `{suites: all, ...}` takes `when` too. It then conditions only the suites it names, so a suite added later is still needed by default.
- `{suites: [...], ...}` takes `when` for suites its list names.
- The parser refuses, as `workflow.file` with its line: a suite in `when` that a list-form `suites` does not name, an empty pattern list, an invalid pattern, and an empty `when` map.
- `verify_at` and a state's `runs` take no `when`. The parser refuses it there as an unknown key.

### 2. The meaning

It is exact to ADR-0233.

- **While the merge queue can batch**, by ADR-0174's three conditions, a move by the transition needs a suite named in `when` only for a story whose claim matches one of the suite's patterns, or a path its branch changes does. The claim is the story's touches and its open tasks', as its claim holds them. Otherwise the suite's tiers are left to the batch and recorded `queued`. The `verified` rule already counts a tier left to the merge queue as held (S-0807).
- **While the queue cannot batch**, `when` conditions nothing. Every suite the `verify` names is needed.
- **The batch** never leaves a tier out. It runs a suite's tiers again on the merge of its stories, as `verify_at.batch` says.

A suite named without `when` is needed as before. `when` decides only among the tiers a story's paths already select.

### 3. How flai applies it

Once the project's file gives `when` on any transition's `verify`, flai ignores `queue` and `when` on every tier of the manifest. It then gives the tiers that are not `manual` of each suite a `verify.when` names the effective `queue: true`, and that suite's patterns as their `when`. So the code of ADR-0174, ADR-0221, and ADR-0233 keeps judging tiers: the report's `queued` steps, its `ran_for`, the reuse under `flai verify --all`, and the `queue_tiers` blocker.

Which `verify` applies depends on the reader:

- **The close-out** takes the `verify` of each transition out of the story's state. A suite one of them needs without `when` is needed without condition. The patterns several give for one suite are joined.
- **The move's `verified` rule** takes its own transition's `verify`.
- **The acceptance's gates**, `verify_suites`, `queue_tiers`, and `verify_behind_main`, and **the merge queue's eligibility** take the `verify` of the transition with the `accept` effect.

### 4. The mapping

This refines ADR-0323 §1.

- **A suite carried over.** A suite whose tiers that are not `manual` all give `queue: true` and `when` is carried over. The move to review's `verify` keeps the suite and gains `when: {<suite>: <the union of those tiers' when patterns>}`. The acceptance's `verify` becomes `{suites: all, when: {...}}` with the same entries, so `queue_tiers` blocks a hand acceptance as it did.
- **Lists that differ.** When the tiers of one suite give different `when` lists, the union errs towards running a tier, and `flai check` says so.
- **A mixed suite.** A suite that mixes a `queue` tier with `when` and a tier without `queue` is not carried over. `flai check` advises giving the `queue` tier a suite of its own, as ADR-0323 §1 does for a mixed suite.
- **`queue` without `when`** maps as ADR-0323 §1 says: a suite left to the batch is left out of the move to review's `verify`.
- `verify_at.batch` stays `all`.

For this repository the move to review's `verify` becomes `{suites: all, severity: warn, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}`, and the acceptance's `{suites: all, when: {...}}` with the same entries.

### 5. The retirement

This refines ADR-0323 §2, §3, and §4.

- **Keys or file.** The retirement has three steps, read from the project's file:
  - While the keys are honoured (the project has no file, or its file gives none of ADR-0312's keys), flai honours `queue` and `when` as ADR-0174, ADR-0221, and ADR-0233 say.
  - Once the file decides (ADR-0323 §2) and no transition's `verify` gives `when`, flai ignores `queue` on a tier without `when`, as ADR-0323 §2 says, and honours a `queue` tier that gives `when`, as ADR-0323 §1 says. So a project that has not yet written `verify.when` runs what it ran before.
  - Once any transition's `verify` gives `when`, the file says what `when` said, and flai ignores `queue` and `when` on every tier, with or without `when`. `queue_tiers` then judges only the tiers a `verify.when` makes queue tiers, and blocks nothing when there are none.
- **The check.** `flai check` advises each tier that sets `queue` with `manifest.tests-retired`, an advisory `--strict` passes over. While flai honours a tier's keys it gives the lines to write into `design/workflows/board.md`, `when` included. Once flai ignores them it says so and to remove them.
- **The upgrade.** `flai upgrade`, when it adds the template's workflow file to a project without one, writes the mapped `verify` and `when` too. A project's own file it never writes.
- **The manifest** still parses and checks both keys, for a project whose keys are honoured. `manifest.tests` still refuses a `when` without `queue`, an empty or invalid pattern, and `queue` on a `manual` tier.

### 6. The new key

`when` inside `verify` is a new key of the workflow file. An older flai's strict parse refuses a file that gives it ([ADR-0301](0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md), [ADR-0307](0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md) §2), and so stops every command on the project.

- The key is listed in the fields file, so the first publish from the release that carries it raises `flai.minimum` to that release, as ADR-0312's keys did.
- The template's workflow file and flai's baseline give no `when` before that release is the oldest a project runs.
- This repository's own file moves to `verify.when` only once a flai that reads it is installed on the host that serves it, since its flai serve, its MCP server, and `task_done` read the file.

### 7. What it supersedes

ADR-0174, ADR-0221, and ADR-0233 still govern every project whose keys are honoured. Their tier-level logic is also what `verify.when` drives. So none is superseded whole, and none gets `superseded_by`. For a project whose file gives `verify.when`:

- **ADR-0174**: the `queue` key no longer leaves a tier to the batch. A suite in a `verify.when`, or one the move to review's `verify` leaves out, does. ADR-0174's three conditions still say when the queue can batch, and `flai verify --all` still runs every suite's tiers.
- **ADR-0233**: a tier's `when` no longer decides. The patterns of `verify.when` do, matched as ADR-0233 matches them, with the report's `ran_for` as before.
- **ADR-0221**: `queue_tiers` and `--without-queue-tiers` judge the tiers the acceptance's `verify.when` names, not the tiers that set `queue`.

ADR-0323 §1's exception for a `queue` tier that gives `when`, and §5's "ADR-0233: nothing yet", no longer hold for such a project.

## Consequences

- A project can say in its workflow file everything the manifest's `queue` and `when` said, and remove both keys. The manifest and the file no longer say one thing twice.
- A project whose file decides and still sets `queue` or `when` on a tier gets neither honoured. The check says so on each such tier and gives the lines to write.
- In this repository, `integration` and `smoke` keep their `queue` and `when`, honoured as before, until its own file gives `verify.when`. A flai that carries this decision runs what it ran before on the file as it is, so the file can move once that flai is installed, with no change to what any step runs.
- A move needs a suite by a condition the board shows, not one hidden in the manifest. A project chooses per transition which suites wait for the batch.
- The workflow file gains a key, so an older flai refuses a file that gives it.

## Alternatives considered

- **`when` holds while the queue cannot batch too.** No batch would run a suite left out, and a story would reach main without it. Rejected: ADR-0233 defers a tier only while the queue can batch, and the operator chose on TH-1336 to keep the migration exact.
- **`when` on `verify_at` and a state's `runs`.** A point outside a move has no one story's claim to match, and a state's job runs what it names on entry. Rejected: nothing asks for it.
- **Keep a path condition on the tier in the manifest.** The manifest does not know the project's transitions, and one suite may be needed at several moves (ADR-0312's alternatives).
- **New code that reads `verify.when` in each reader.** It would repeat ADR-0233's matching, the report's `queued` and `ran_for`, the reuse, and `queue_tiers`. Feeding the tiers the effective `queue` and `when` keeps one path.
- **The intersection of differing `when` lists.** It errs towards leaving a tier to the batch, which a story then fails later. The union errs towards running it.
- **Carry a mixed suite over.** `when` on the suite would condition its tier without `queue` too, which ran at every close-out.
- **Keep honouring `queue` with `when` once the file gives `verify.when`.** The manifest and the file would say one thing twice, and the keys could not be retired.
- **Ignore `queue` with `when` as soon as the file decides.** A project whose file names suites but no `verify.when` yet, as this repository's does, would run its slow suites at every close-out that selects them, and `queue_tiers` would block nothing, until its file moves.
- **Set `superseded_by` on ADR-0174, ADR-0221, and ADR-0233.** They still govern a project whose keys are honoured, and their logic is what `verify.when` drives.
