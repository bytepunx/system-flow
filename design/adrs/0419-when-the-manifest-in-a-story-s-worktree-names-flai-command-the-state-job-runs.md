---
id: ADR-0419
title: "When the manifest in a story's worktree names flai.command, the state job runs that command's flai verify there for each suite, in place of flai serve's own"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0201, ADR-0312]
topics: [cli, workflow, acceptance]
---

# ADR-0419 When the manifest in a story's worktree names flai.command, the state job runs that command's flai verify there for each suite, in place of flai serve's own

## Context

The state job ([ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4) ran `flai verify` for each suite with flai serve's own executable. The close-out runs the worktree's `scripts/close-out.sh`, and so the flai the branch builds. The two disagree whenever the host's flai is behind a format the branch or main carries.

[I-0575](../issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md) records what that cost. On 2026-12-29 the host ran flai 1.136.1, which predates the `evidence` field of [ADR-0404](0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md). The validating lane sent S-1057, S-1065, and S-1076 back on `item.unknown-field` in their own files, each after its close-out had passed. Nothing on a branch could fix it.

[ADR-0201](0201-when-the-manifest-names-flai-command-task-done-s-check-step-runs-that-command-s.md) already has task done check a branch with the manifest's `flai.command`, and [ADR-0311](0311-the-merge-queue-s-preflight-checks-main-again-with-a-flai-built-from-main-when.md) has the landing's preflight check main with it. The state job was the check left out.

## Decision

When the manifest in a story's worktree names `flai.command`, the state job runs that command's `flai verify` there for each suite, in place of flai serve's own.

1. **What runs.** After the rebase step, each suite step on the host reads `flai.command` in the worktree's `system-flow.yaml` and runs `<worktree>/<flai.command> verify <S-nnnn> --all --suite <suite>`, with the directory and the environment flai serve's own flai had, but for `FLAI_CONFIG`. flai serve exports the path of the operator's configuration there, and `scripts/env.sh` keeps a value that is set, so the branch's tests would run against the operator's configuration. Without it the command chooses its own.
2. **Reading the key.** The key is read without the manifest's other rules. `Load` refuses a manifest whose `flai.minimum` is above the running flai, which is the case of a host behind the branch. The rule for the path stays: an absolute path, one that leaves the repository, or one that is not clean is refused, and nothing runs from it.
3. **When flai serve's own flai runs.** It runs when the key is unset, and when the manifest is missing, does not parse, or gives a refused path. That flai's `flai verify` then reports what is wrong with the manifest. The job's log says why the command was passed over.
4. **A failure.** A command that exits non-zero, is missing, or cannot be executed fails the step and sends the story back, as a failing suite does. The step's reason, the thread, and the job's log name the command, so that they say which flai judged the story. flai serve's own flai is not tried in its place.
5. **A story in a container.** Its suites still run in its container with the image's flai, as its close-out did ([ADR-0274](0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)). That image must hold the version main's `flai.command` prints ([ADR-0295](0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md) §3).
6. **What stays flai serve's.** The job's rebase and the landing run flai serve's own flai. Neither runs `flai check`.

**Why a branch's manifest may name a program that runs on the host.** ADR-0295 §7 refuses that for the image build command, since it would run with the operator's rights from whatever a branch says. Here the exposure is not new. For a story worked on the host, the close-out job already runs the branch's `scripts/close-out.sh` there, and the state job's own tiers run the commands the branch's manifest declares. A story worked in a container keeps its suites in the container, so nothing of its branch runs on the host by this decision.

This refines ADR-0201 and ADR-0312.

## Consequences

- In a project whose manifest names `flai.command`, as this repository's does, a host behind the branch no longer sends back a story whose close-out passed.
- The first suite after a rebase may wait for the command to build flai in the worktree.
- A wrapper may run a flai older than the branch. Without `go`, `scripts/flai.sh` runs the worktree's `bin/flai` as it is, else the installed flai, and warns first. The job's log carries the warning; a send-back's thread carries only the last lines of the output, which may leave it out.
- A project that names no `flai.command` gains nothing: its host still has to be upgraded before a story that uses a new format enters the lane.

## Alternatives considered

- **Hold state jobs while flai serve is outdated, and send nothing back.** It also covers a project with no `flai.command`. It lost because it stops the lane for every story until a release is published, and on 2026-12-29 S-1076, the story that repaired the releases, needed the lane.
- **Run flai serve's own flai first, and the command only when it fails.** Lost: a slow suite would run twice, and an older flai can also pass what the branch's own rules refuse.
- **Compare versions, and run the command only when flai serve is behind.** Lost: a tree build reports `dev`, and the branch's own flai is the right judge of the branch whichever is newer, as at the close-out.
