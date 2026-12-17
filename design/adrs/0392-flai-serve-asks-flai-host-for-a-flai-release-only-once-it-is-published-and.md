---
id: ADR-0392
title: "flai serve asks flai host for a flai release only once it is published, and resolves its upgrade thread once the release is installed"
status: accepted
date: 2026-12-17
supersedes: []
superseded_by: []
refines: [ADR-0158, ADR-0161]
---

# ADR-0392 flai serve asks flai host for a flai release only once it is published, and resolves its upgrade thread once the release is installed

## Context

[ADR-0158](0158-flai-serve-checks-each-served-project-for-a-newer-flai-release-every-minute.md) point 6 has `flai serve` ask `flai host` for a release as soon as a look finds the project's history ahead of it. A release is tagged minutes before its binaries are published, and the host refuses a release that is not published. After a refusal `flai serve` asks again no sooner than 15 minutes later. [ADR-0161](0161-flai-serve-s-upgrade-thread-names-a-flai-release-only-once-it-is-published-and.md) made the upgrade thread wait for publication, but left the auto-upgrade's ask as it was.

[I-0471](../issues/I-0471-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md) records the cost. With a release for each accepted story, 44 of the 100 asks in the week from 2026-12-07 were refused as not published ([2026-12-14-all.md](../analysis/2026-12-14-all.md), Finding 3). Each refusal left the host and its MCP servers a release behind main for a quarter of an hour. A sync in that window brings the newer manifest into a story's worktree, and the MCP `test` and `task_done` tools refuse it.

The thread of ADR-0158 point 7 is never resolved once its release is installed. TH-1272 and TH-1442 stayed open while the host ran newer releases.

## Decision

`flai serve` asks `flai host` for a release only once it is published, and resolves its upgrade threads once their release is installed.

1. **Publication first.** Before it asks the host for the release a look chose, `flai serve` asks whether that release is published, as ADR-0161's check does before the thread: one look at the published flai releases, bounded at 30 seconds.
2. **Not published.** It logs at info that the upgrade waits for the release to be published. It asks the host nothing, records no attempt, and holds no job of the verify or kluster passes. The next minute's look asks again.
3. **Published.** It remembers the release as published for as long as it runs and asks the host, as ADR-0158 says.
4. **Cannot tell.** When the releases cannot be listed, or no lookup is wired, it asks the host as before, so a host without a network still upgrades.
5. **The 15 minutes.** They stay for a published release the host refused, and for an ask made without knowing whether the release is published. The thread after an hour of refusals stays as ADR-0158 point 7 says.
6. **The thread resolved.** On its first look at each served project after it starts, `flai serve` resolves each open thread on that project's `system-flow.yaml` that it opened, by author `flai serve` and with the title the upgrade thread takes, whose release, read from that title, is at or below the flai it runs. It resolves as `flai serve`, with a reason naming the flai now installed. The running flai changes only at a restart, so that one look is enough. A thread for a newer release stays open. A development build resolves none, since it compares with no release. A thread that cannot be resolved is logged at warn and left for the next start.

## Consequences

- The host installs a release on the first look after it is published, about a minute after publication, rather than 15 minutes after a refusal.
- In the minutes between tag and publication, each look lists the published releases once, one GitHub API call.
- A release whose publication never completes is never asked for while the lookup works; the inbox's `flai_outdated` still names it.
- TH-1272 and TH-1442 are resolved on the first start of a flai that carries this decision.
- The threads an older `flai serve` opened are recognised by their title. A change to that title leaves the older threads to the operator.

## Alternatives considered

- **Shorten the 15 minutes.** A refused ask still waits, and every unpublished minute costs a host call that downloads nothing.
- **Ask on a release workflow's signal.** flai serve has no channel from CI, and the published list is already what the host checks.
- **Resolve the thread when the ask is answered done.** The restart that follows ends that flai serve before it could write; the next one is where the new version runs.
- **Keep the thread's ID in the serve directory's record.** The two open threads predate any such record, and the title already names the release.
