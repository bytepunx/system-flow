<script lang="ts">
	// Review of one story (S-0041): what was asked, what the agent says, what
	// is being discussed, what changed, and what accepting will do; then accept
	// as the designer with each step shown, or send back with a reason.
	import UnreleasedList from './UnreleasedList.svelte';
	import WorktreeUncommitted, { otherBlockers } from './WorktreeUncommitted.svelte';
	import AcceptFindings, { findingsOf, unsavedFiles, type Finding } from './AcceptFindings.svelte';
	import { api } from '$lib/api';
	import type { Flow } from '$lib/lanes';
	import { isOpen, isUnderway, isWaiting, sendBackMove, stateTitle } from '$lib/workflow';
	import { resolve } from '$app/paths';
	import {
		acceptHolds,
		criteriaEvidence,
		criteriaOf,
		jobElapsed,
		jobView,
		klusterView,
		klusterWaiting,
		changesFor,
		blockingThreads,
		laneStanding,
		readNdjson,
		resolveClears,
		runState,
		sectionOf,
		verifyView,
		type ChecksStatus,
		type KlusterEvidence,
		type KlusterRunView,
		type KlusterView,
		type CloseoutProgress,
		type Evidence,
		type JobEndKind,
		type LaneStanding,
		type LaneView,
		type ResolveJob,
		type ResolveStarted,
		type ResolveStatus,
		type VerifyStatus,
		type VerifyView
	} from '$lib/review';
	import LogFeed, { type LogPart } from './LogFeed.svelte';
	import LogLink from './LogLink.svelte';
	import AgentDot from './AgentDot.svelte';
	import type { CardJob } from './BoardCard.svelte';
	import type { LogRead } from '$lib/logs';
	import { acceptLabel, issueRows, type Issue, type IssueRow } from '$lib/issues';
	import DiffView from '$lib/components/DiffView.svelte';
	import CriterionWaiver from '$lib/components/CriterionWaiver.svelte';
	import { openCriteria, type Waiver } from '$lib/waivers';
	import PageSidebar from '$lib/components/PageSidebar.svelte';
	import { hashId, type SidebarEntry } from '$lib/pagesidebar.svelte';
	import Threads from '$lib/components/Threads.svelte';
	import ForgeStatus, {
		type ForgePush,
		type PullRequestStatus
	} from '$lib/components/ForgeStatus.svelte';
	import {
		refusalOf,
		type MergeQueueState,
		type QueueRefusal
	} from '$lib/components/MergeQueue.svelte';
	import { render, enhance } from '$lib/markdown';
	import { localTime } from '$lib/localtime';
	import { themeState } from '$lib/theme.svelte';
	import { linkSegments, type LinkSegment } from '$lib/filelinks';
	import LogText from './LogText.svelte';
	import VerifySuites, { verifyStep } from './VerifySuites.svelte';
	import { changedComponents, componentFile, diffPaths } from '$lib/explorer/changed';
	import type { Component, ComponentsCatalogue } from '$lib/server/repo';
	import { debounced, follow, listen, type MergeNotice } from '$lib/events';
	import type { Change } from '$lib/changes';
	import { mergeOpen, openBlocks, type MergeView, type RebaseStatus } from '$lib/merge';
	import { actionsOf, type Action, type RunEnd } from '$lib/actions';
	import Actions, { SHELL_ONLY } from './Actions.svelte';
	import ActionButton from './ActionButton.svelte';
	import Refusal from './Refusal.svelte';
	import {
		refusalCase,
		refusalOf as hostRefusalOf,
		type Refusal as HostRefusal
	} from '$lib/refusal';
	import HostActionNotice from './HostActionNotice.svelte';
	import { onMount, tick } from 'svelte';

	type Item = {
		id: string;
		type: string;
		title: string;
		status: string;
		body: string;
		path: string;
		/** The criteria the operator waived: unticked, they hold no acceptance (S-0969, ADR-0406). */
		waivers?: Waiver[];
		/** What showed each ticked criterion met, as its agent ticked it (S-1064, ADR-0404). */
		evidence?: Evidence[];
	};
	type Version = string | { Major: number; Minor: number; Patch: number };
	type Step = {
		component: { name: string };
		delivered: boolean;
		level: string;
		from: Version;
		to: Version;
		files: string[];
	};
	type Preview = {
		branch?: string;
		blockers?: string[];
		/** The main checkout's uncommitted files outside the shared set: the acceptance leaves them as they are (ADR-0248). */
		uncommitted?: string[];
		/** The main checkout's uncommitted files under wip, design, and the shared paths: the acceptance commits them (ADR-0248). */
		shared_uncommitted?: string[];
		/** Uncommitted paths in the story's worktree: they block acceptance (S-0140). */
		worktree_uncommitted?: string[];
		/** Files the branch changes on a path Claude Code protects: only the operator accepts it (ADR-0106). */
		protected?: string[];
		/** The project's workflow file, when the branch changes it: only the operator accepts it (ADR-0301 §7). */
		workflow_file?: string;
		/** The sentence saying only the operator accepts the story, present exactly when protected or workflow_file is. */
		operator_only?: string;
		/** What the pull request holds acceptance on, under pull-request acceptance, each also in blockers (ADR-0169). */
		forge_blockers?: ForgeBlocker[];
		/** The story's pull request's URL, when flai serve kept one. */
		pull_request?: string;
		/** The close-out job running at the story's head, so the preview is as of the last finished flai verify (I-0384). */
		verify_running?: CloseoutProgress;
		/** The sentence saying so, present exactly when verify_running is. */
		verify_running_why?: string;
		/** What holds the story while the kluster host action is on, also in blockers (ADR-0254 §5a). */
		kluster_blocker?: { code: string; message: string };
		/** Whether a Rebase and resolve can clear what holds the story, exactly when resolves is not empty (I-0438). */
		resolvable?: boolean;
		/** What it clears, by code: unverified, verify_behind_main, verify_suites. */
		resolves?: string[];
		/** The validating lane, when accepting is the story's approval for it and lands nothing (ADR-0399). */
		approves?: string;
		/** What the lane waits for before it pulls the story once approved, such as a flai verify still running. */
		approval_waits?: string[];
		plan?: {
			level: string;
			commits: string[];
			steps: Step[] | null;
			skipped?: string;
			unreleased?: { component: string; files: string[] }[];
		} | null;
	};
	/** A send back for a rebase that stopped, as flai's refusal gives it (ADR-0248), or for Rebase and
	 * resolve, as accept.resolve answers it (ADR-0302): the story is in-progress again. */
	type SentBack = {
		reason: string;
		branch?: string;
		conflicts: string[];
		thread?: string;
		/** What held the acceptance, for its agent to resolve: only Rebase and resolve sends them. */
		blockers: string[];
	};
	/** A forge blocker as flai's preview gives it: name is a check's or a reviewer's, url its page (ADR-0169). */
	type ForgeBlocker = { code: string; message: string; name?: string; url?: string };
	/** A file of the story's diff, as /diff gives it and DiffView shows it. */
	type DiffFile = {
		path: string;
		status: string;
		binary: boolean;
		truncated: boolean;
		patch: string;
	};
	type Progress = { step: string; msg: string };
	/** The story's checks run as checks.status answers it, its log and who asked among it (S-0921). */
	type ChecksRun = ChecksStatus;

	let { id }: { id: string } = $props();

	let item = $state<Item | null>(null);
	let narrative = $state<string | null>(null);
	let currentStateHtml = $state('');
	let nextStepsHtml = $state('');
	let narrativeContent: HTMLElement | undefined = $state();
	let diff = $state<Record<string, unknown> | null>(null);
	let diffError = $state<string | null>(null);
	let preview = $state<Preview | null>(null);
	let previewError = $state<string | null>(null);
	// A preview is being read: the one shown may be out of date, so Accept waits for the answer.
	// previewToken passes over a read another one, or another story's load, came after: one takes up
	// to a minute.
	let previewReading = $state(false);
	let previewToken = 0;
	// The same for the reads of the story its waivers' changes make.
	let waiverToken = 0;
	// What the page follows (S-1066): the story's tasks, the threads read on it or them since the page
	// loaded, and what the last read the follow made could not read, shown beside what it kept.
	// state, since the Threads section lists their threads too; replaced only when it differs
	let taskIds = $state<string[]>([]);
	let knownThreads: string[] = [];
	let followError = $state<string | null>(null);
	let followToken = 0;
	// a change that came while an acceptance ran, read once it ended
	let followHeld = $state<boolean | null>(null);
	let error = $state<string | null>(null);
	let writable = $state(false);
	// The board's lanes and moves, as board.get answers them (S-0758): whether the story waits on
	// review, and where sending it back takes it, are the workflow's.
	let flow = $state<Flow>({ lanes: [], transitions: [] });

	let running = $state(false);
	let progress = $state<Progress[]>([]);
	let warnings = $state<string[]>([]);
	// by is who accepted, as the done transition records; verified is the commit the orchestrator's
	// verifier passed (ADR-0093). An older flai sends neither.
	let result = $state<{ tags?: string[]; by?: string; verified?: string } | null>(null);
	let failure = $state<string | null>(null);
	// flai's refusal of the last acceptance (S-1036, ADR-0402), read with hostRefusalOf: what resolves it,
	// Accept again, Upgrade flai, or a Turn on, drawn by Refusal; and, for a connection lost on the
	// way, reload, for a Reload in place of a command. Drawn only while failure is its text.
	let refused = $state<{ text: string; refusal: HostRefusal; reload: boolean } | null>(null);
	const acceptRefused = $derived(refused && refused.text === failure ? refused : null);
	// The refusal without its message, which the failure shows, when it has something to draw.
	const resolvesRefusal = $derived(
		acceptRefused && refusalCase(acceptRefused.refusal, SHELL_ONLY) !== 'plain'
			? { ...acceptRefused.refusal, message: '' }
			: null
	);
	// A refusal for lint the fix left (S-0378): each finding, and the files saved in the editor since,
	// by AcceptFindings' key. Accept is on again once each file the editor can open has been saved.
	let findings = $state<Finding[]>([]);
	let saved = $state<string[]>([]);
	// A rebase that stopped (ADR-0248): flai aborted it, sent the story back to in-progress, and
	// opened a thread naming the paths for its agent. A notice, not a failure of the designer's.
	let sentBack = $state<SentBack | null>(null);

	let sendingBack = $state(false);
	let reason = $state('');

	// Rebase and resolve (S-0804): flai's accept.resolve asks flai serve for a job that rebases the
	// story's branch onto main and closes it out again, with no agent, and answers at once with the
	// job; a refusal is flai's reason. An older flai's answer is a send back, shown as sentBack is.
	let resolving = $state(false);
	let resolveError = $state<string | null>(null);
	// The job followed: resolveStarted is accept.resolve's answer, resolveJob what resolve.status
	// last said of the job, read again every RESOLVE_EVERY until it ends; on load, and on flai
	// serve's resolve message for the story while none is followed (ADR-0355), a Rebase and resolve
	// or a state job (S-0814) of the story running is followed as one the page started.
	// now is the clock its time counts up on. resolveToken stops a loop from another story's load,
	// or from a page gone.
	let resolveStarted = $state<ResolveStarted | null>(null);
	let resolveJob = $state<ResolveJob | null>(null);
	let resolveFollowError = $state<string | null>(null);
	let resolveOpen = $state(true);
	let now = $state(Date.now());
	let resolveToken = 0;
	// The last job of the story resolve.status answered as the page read it, so that a thread's
	// Rebase and resolve that ended is told from the job before its click (S-1032).
	let resolveBefore = '';
	const RESOLVE_EVERY = 2000;

	// The steps the story's open threads offer (ADR-0402 § 2): each thread's newest entry with
	// actions, as threads.list serves them. A send-back's Rebase and resolve takes the place of the
	// page's own button, and follows its job through resolve.status to its end (S-1032).
	let threadActions = $state<Action[]>([]);
	const isResolveOf = (a: Action, story: string) =>
		a.method === 'accept.resolve' && (a.follow.story ?? a.params?.id) === story;
	const resolveAction = $derived(threadActions.find((a) => isResolveOf(a, id)) ?? null);
	/** The actions of the newest of entries that carries any; none when none does. */
	const newestActions = (entries: { actions?: unknown }[]): Action[] =>
		entries.map((e) => actionsOf(e.actions)).findLast((a) => a.length) ?? [];
	// The open threads on the story and its tasks, as the same read gives them (S-1066): each one a
	// blocker of the preview names carries Reply and Resolve in place, beside the blocker.
	type OpenThread = {
		id: string;
		title: string;
		on: string;
		last: { author: string; text: string } | null;
	};
	let openThreads = $state<OpenThread[]>([]);
	let threadReplies = $state<Record<string, string>>({});
	let threadBusy = $state<Record<string, boolean>>({});
	let threadErrors = $state<Record<string, string>>({});

	// The story's open rebase merge (S-1028), as GET /api/merge/[id] answers it: while one is open
	// the page says how many blocks wait for the operator and links the merge page. mergeToken
	// passes over a read another one, or another story's load, came after.
	let merge = $state<(MergeView & { merge: RebaseStatus }) | null>(null);
	let mergeToken = 0;

	// Issues (S-0198): the open issues no open story links, the story's own
	// first and checked. Accepting makes a backlog story for each checked one,
	// once the acceptance has succeeded.
	let issues = $state<IssueRow[]>([]);
	let issuesError = $state<string | null>(null);
	let creating = $state(false);
	let made = $state<{ issue: string; id: string; title: string; note?: string }[]>([]);
	let unmade = $state<{ issue: string; error: string }[]>([]);

	// Checks (S-0082): the project's named commands, run in the story's
	// worktree, gated on the checks host action. checksEnabled comes from
	// project.info's host_actions, asked afresh each load; checksRun is the
	// last known state, kept live by watchChecks while a run is active.
	// watchToken guards against a stale loop from a previous story still
	// running after id changes, or from a page gone; following is the token
	// of the loop that follows a run, so one loop at most follows it. The run,
	// its state, and its log are the open project's own (S-0884, S-0887):
	// api() names that project on every request, so another project's story
	// of the same ID never shows here.
	// A run that starts while the page is open, wherever it was asked for,
	// is followed too: flai serve says as a checks run or a kluster job of
	// the story starts, moves on, and ends, and the page reads the checks
	// status and the namespace again on its word (ADR-0357 §2, S-0921).
	let checksEnabled = $state(false);
	let checksRun = $state<ChecksRun | null>(null);
	let checksLines = $state<string[]>([]);
	let checksBusy = $state<'run' | 'cancel' | null>(null);
	let checksError = $state<string | null>(null);
	let tailOffset = 0;
	let watchToken = 0;
	let following = 0;
	// How often a run whose log flai names is read again: its LogFeed reads the log itself.
	const CHECKS_EVERY = 2000;
	// The run is running, passed, or failed, in words and colour (ADR-0357 §4): a run that timed out
	// or was interrupted failed; a cancelled one is cancelled. While it runs, the board card's pulsing
	// blue checking dot names the check that runs and how long the run has run.
	const checksRunning = $derived(!!checksRun?.running);
	const checksState = $derived(runState(checksRunning ? 'running' : checksRun?.outcome));
	const checksJob = $derived<CardJob | undefined>(
		checksRunning ? { step: checksRun?.current, started: checksRun?.started ?? '' } : undefined
	);
	// its log's pane is open while the run runs and folded once it ended; the reader opens or folds
	// it at any time between
	let checksOpen = $derived(checksRunning);

	// Verification (S-0270): the last flai verify stored for the story, read
	// through verify.status; null when there is none or no flai is connected,
	// and then the section is left out. Nothing here runs it.
	let verify = $state<VerifyView | null>(null);
	let verifyError = $state<string | null>(null);
	// The story's kluster namespace (S-0662): its last deploy and checks run against the head, as
	// verify.status reads them on the host with the report; null when none applies, and then the
	// criteria show nothing of it. A deploy runs while its record says so, and a checks run while
	// the story's checks status says so, which stands in for the last run that ended (S-0921).
	let klusterRecord = $state<KlusterEvidence | null | undefined>(null);
	const kluster = $derived(klusterView(klusterRecord, resolve('/ops/deployments'), checksRun));

	// The pull request (S-0394): the story's, its required checks and its reviews, as flai serve
	// last read them from the forge; null when it has none or it cannot be read, and then the
	// section is left out.
	let pullRequest = $state<PullRequestStatus | null>(null);
	// What flai last did for the story's branch, and while a push is due, Push to the forge as a
	// served action (S-1042), from the same read; the section shows while a push is due, even before
	// a pull request is read, and is read again once the push's run ends.
	let forgePush = $state<ForgePush | null>(null);
	let forgeActions = $state<Action[]>([]);

	// Components (S-0442): the catalogue as the story's worktree has it, so a component the branch
	// adds counts; null while unread, or when it cannot be read, and then nothing is offered.
	let catalogue = $state.raw<ComponentsCatalogue | null>(null);

	// The merge queue (S-0399): its state and whether the merge-queue host action is on, from
	// /api/queue, for a story in review. Enqueue and Dequeue are offered while the action is on and
	// the queue runs, which it does not under pull-request acceptance; a refusal shows flai's sentence
	// and each reason as flai gives them.
	let queueEnabled = $state(false);
	let queueState = $state<MergeQueueState | null>(null);
	let queueBusy = $state(false);
	let queueRefusal = $state<QueueRefusal | null>(null);

	// The validating lane (S-1013): board.get's lane, absent where the workflow has none, and then
	// the page is as it was. Where the story stands with it: approved and its place in the line, or
	// what holds the lane's pull; in the lane, its job's step; and a send-back out of it.
	let lane = $state<LaneView | null>(null);
	const standing = $derived(item ? laneStanding(lane, item.id, item.status, resolveJob) : null);
	// In the state before the lane, accepting is the story's approval: it lands nothing, and the lane
	// tests and lands the story (ADR-0399). One approved already is offered its withdrawal instead.
	const approving = $derived(
		standing?.where === 'unapproved' || standing?.where === 'line' || !!preview?.approves
	);
	const approved = $derived(standing?.where === 'line');
	// An exit's log, read as the job's is (ADR-0300).
	function readExitLog(offset: number): Promise<LogPart> {
		return readLog(standing?.exit?.log ?? '', offset);
	}

	function sleep(ms: number): Promise<void> {
		return new Promise((r) => setTimeout(r, ms));
	}

	const v = (x: Version) => (typeof x === 'string' ? x : `${x.Major}.${x.Minor}.${x.Patch}`);
	const criteria = $derived(item ? criteriaOf(item.body) : []);
	const ticked = $derived(criteria.filter((c) => c.checked).length);
	const open = $derived(item ? openCriteria(item.body, item.waivers) : []);
	const waived = $derived(open.filter((c) => c.waiver).length);
	const counted = $derived(
		`${ticked} of ${criteria.length} checked${waived ? `, ${waived} waived` : ''}`
	);
	const evidence = $derived(criteriaEvidence(criteria, item?.evidence));
	const inReview = $derived(isWaiting(flow, item?.status));
	// Where the send-back moves the story; none when the workflow offers a person no such move.
	const backTo = $derived(item ? sendBackMove(flow, item.status, item.type)?.to : undefined);
	const backToTitle = $derived(stateTitle(flow, backTo));
	// An approval makes no story: the issues the story recorded are on its branch until it lands.
	const chosen = $derived(approving ? [] : issues.filter((r) => r.checked));
	// Another refusal's text, each file it names opening the editor on the story's branch.
	const refusal = $derived(failure ? linkSegments(failure, { story: id }) : []);
	const unsaved = $derived(unsavedFiles(findings, saved));
	// The forge blockers are listed by kind, so the general list leaves out their messages.
	const forgeBlockers = $derived(preview?.forge_blockers ?? []);
	const blockers = $derived.by(() => {
		if (!preview) return [];
		const forge = new Set(forgeBlockers.map((b) => b.message));
		return otherBlockers(preview).filter((b) => !forge.has(b));
	});
	const resolveView = $derived(resolveJob ? jobView(resolveJob) : null);
	// asked for and not yet read, or read and running
	const resolveRunning = $derived(resolveJob ? resolveJob.running : !!resolveStarted);
	const resolveLog = $derived(resolveJob?.log ?? resolveStarted?.log ?? '');
	// where the job is and how long it has run, or how long it ran
	const resolveProgress = $derived.by(() => {
		if (!resolveJob || !resolveView) return 'Waiting for flai serve to start it…';
		const took = jobElapsed(resolveJob, now);
		if (resolveView.end) return `Ran for ${took}.`;
		const at = resolveView.step ? `At ${resolveView.step}` : 'Running';
		return `${at}${resolveView.tiers ? `, tiers ${resolveView.tiers}` : ''}, for ${took}.`;
	});
	const END_TONE: Record<JobEndKind, string> = {
		stayed: 'text-good',
		held: 'text-warn',
		'sent-back': 'text-danger',
		'not-sent-back': 'text-danger',
		'left-review': 'text-warn',
		'head-moved': 'text-warn',
		'main-moved': 'text-warn',
		interrupted: 'text-warn',
		'closed-out': ''
	};
	// What holds Accept, in words (S-0866); Accept is on when none.
	const holds = $derived(
		acceptHolds({
			story: id,
			writable,
			inReview,
			accepting: running,
			approving,
			jobRunning: resolveRunning,
			accepted: !!result,
			// a preview being read again, or kept beside a read that failed, shows, but accepts nothing on
			// what may no longer hold
			previewed: !!preview && !previewReading && !previewError,
			blockers,
			forge: forgeBlockers.map((b) => b.message),
			worktreeUncommitted: preview?.worktree_uncommitted ?? [],
			unsaved,
			open
		})
	);
	const canAccept = $derived(!holds.length);
	// Rebase and resolve is offered once, beside the first of what holds the acceptance: the
	// blockers, then a refused acceptance's text, then the merge queue's refusal. Beside the
	// blockers only when flai's preview says a rebase and close-out clears one of them (I-0438): an
	// unticked criterion or a namespace not yet checked waits on no rebase.
	const resolveAt = $derived.by((): 'blockers' | 'failure' | 'queue' | null => {
		if (!writable || !inReview || result || sentBack || resolveRunning) return null;
		if (blockers.length) return preview?.resolvable ? 'blockers' : null;
		if (failure && !findings.length) return 'failure';
		return queueRefusal ? 'queue' : null;
	});
	const clears = $derived(resolveClears(preview?.resolves));
	// a story its kluster namespace alone holds waits for flai serve's deploy and checks (I-0438)
	const klusterWait = $derived(
		klusterWaiting({ story: id, holds, blocker: preview?.kluster_blocker, kluster })
	);
	const resolveLine = $derived(
		`Asks flai serve to rebase ${preview?.branch ?? `story/${id}`} onto main and close it out again, with no agent: ${id} stays in review when the rebase is clean and the close-out passes, and goes back to its agent only when the rebase stops on conflicts or a step fails.`
	);
	const enqueuedAs = $derived(queueState?.enqueued?.find((e) => e.story === id));
	const queueOffered = $derived(
		writable && inReview && !result && queueEnabled && !!queueState && !queueState.off
	);
	// With the lane the main button approves, so this one only withdraws the approval.
	const queueButton = $derived(queueOffered && (!approving || approved));

	// a forge blocker's kind in plain words, and what its url opens (ADR-0169)
	const forgeKind: Record<string, string> = {
		pull_request_missing: 'No pull request',
		forge_stale: 'Not read at the head',
		check_failing: 'Check failing',
		check_pending: 'Check pending',
		changes_requested: 'Changes requested',
		approvals_missing: 'Approvals missing'
	};
	const forgeLink = (code: string) =>
		code.startsWith('check_') ? 'log' : code === 'changes_requested' ? 'review' : 'pull request';
	// The files that make only the operator's acceptance count: the workflow file, then the protected paths.
	const operatorOnlyPaths = (p: Preview): string[] => [
		...(p.workflow_file ? [p.workflow_file] : []),
		...(p.protected ?? [])
	];
	// The catalogue's components the branch changes, from the diff the page already holds.
	const changedList = $derived.by((): Component[] => {
		if (!catalogue || !diff) return [];
		const changed = changedComponents(catalogue, diffPaths(diff));
		return catalogue.projects.flatMap((p) =>
			p.components.filter((c) => changed.has(componentFile(c)))
		);
	});
	const componentsHref = $derived(
		`${resolve('/design/components')}?story=${encodeURIComponent(id)}`
	);

	// The sidebar (S-0461): a scroll entry for each section the page shows, in its order, and under
	// Changes one for each changed file. A file's id is its path made fit for an id, kept unique.
	// a story sent back is in-progress again, and the section stays to say so (ADR-0248)
	// and a Rebase and resolve followed stays to say how it ended (S-0804); a job a state's runs
	// started does not bring the section in, and shows on its own when the section is left out
	const acceptShown = $derived(
		inReview || !!result || !!sentBack || !!resolveStarted || (!!resolveView && !resolveView.state)
	);
	const jobAlone = $derived(!acceptShown && !!resolveView);
	const issuesShown = $derived(acceptShown && (issues.length > 0 || !!issuesError));
	const checksShown = $derived(inReview || !!checksRun?.started);
	const verifyShown = $derived(!!verify || !!verifyError);
	const committedShown = $derived(acceptShown && !!preview?.shared_uncommitted?.length);
	const fileIds = $derived.by((): Record<string, string> => {
		const files = diff?.files;
		if (!Array.isArray(files)) return {};
		const taken: Record<string, boolean> = {};
		const ids: Record<string, string> = {};
		for (const f of files as DiffFile[]) {
			const base = `review-file-${f.path.replace(/[^A-Za-z0-9_-]+/g, '-')}`;
			let fileId = base;
			for (let n = 2; taken[fileId]; n++) fileId = `${base}-${n}`;
			taken[fileId] = true;
			ids[f.path] = fileId;
		}
		return ids;
	});
	const fileEntries = $derived(
		Object.entries(fileIds).map(([path, fileId]): SidebarEntry => ({
			id: fileId,
			label: path.split('/').pop() || path,
			mode: 'scroll'
		}))
	);
	const sidebarEntries = $derived.by((): SidebarEntry[] => {
		const all: (SidebarEntry | false)[] = [
			{ id: 'review-criteria', label: 'Criteria', mode: 'scroll' },
			{ id: 'review-state', label: 'State', mode: 'scroll' },
			{ id: 'review-threads', label: 'Threads', mode: 'scroll' },
			{ id: 'review-changes', label: 'Changes', mode: 'scroll', children: fileEntries },
			acceptShown && { id: 'review-release', label: 'Release plan', mode: 'scroll' },
			issuesShown && { id: 'review-issues', label: 'Issues', mode: 'scroll' },
			checksShown && { id: 'review-checks', label: 'Checks', mode: 'scroll' },
			verifyShown && { id: 'review-verification', label: 'Verification', mode: 'scroll' },
			committedShown && {
				id: 'review-committed',
				label: 'Committed with acceptance',
				mode: 'scroll'
			}
		];
		return all.filter((e): e is SidebarEntry => !!e);
	});

	// Each file's row in DiffView takes its entry's id, so the sidebar scrolls to it and a link
	// with its hash lands on it.
	let diffView = $state<ReturnType<typeof DiffView>>();

	// A file's panel is opened as its summary line opens it, unless it is open already.
	function openFile(fileId: string) {
		const path = Object.keys(fileIds).find((p) => fileIds[p] === fileId);
		if (path) diffView?.show(path);
	}

	// Choosing a file's entry opens its panel: this runs in the capture phase on an ancestor of the
	// sidebar, before the entry's own handler scrolls to the row. A click that opens the link
	// elsewhere is left alone; the hash opens the file where it lands.
	function openChosenFile(e: MouseEvent) {
		if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
		const entry = (e.target as Element | null)?.closest('[data-sidebar-entry]');
		const fileId = entry?.getAttribute('data-sidebar-entry');
		if (fileId && fileEntries.some((f) => f.id === fileId)) openFile(fileId);
	}

	// Arriving with a file's hash opens its panel and scrolls to it once the diff is drawn.
	async function openArrived(target: string) {
		const fileId = hashId(location.hash);
		if (target !== id || !fileEntries.some((f) => f.id === fileId)) return;
		await tick();
		openFile(fileId);
		await tick();
		document.getElementById(fileId)?.scrollIntoView?.();
	}

	/** The send back a refusal's data carries (ADR-0248), or null when it is another refusal. */
	function sentBackOf(data: unknown, fallback: string): SentBack | null {
		const d = (data ?? {}) as {
			sent_back?: unknown;
			reason?: unknown;
			branch?: unknown;
			conflicts?: unknown;
			thread?: unknown;
			blockers?: unknown;
		};
		if (d.sent_back !== true) return null;
		return {
			reason: typeof d.reason === 'string' && d.reason ? d.reason : fallback,
			branch: typeof d.branch === 'string' ? d.branch : undefined,
			conflicts: Array.isArray(d.conflicts) ? d.conflicts.map(String) : [],
			thread: typeof d.thread === 'string' && d.thread ? d.thread : undefined,
			blockers: Array.isArray(d.blockers) ? d.blockers.map(String) : []
		};
	}

	function fileSaved(key: string) {
		if (!saved.includes(key)) saved = [...saved, key];
	}

	async function get<T>(path: string): Promise<T> {
		const r = await api(path);
		const data = await r.json();
		if (!r.ok) throw new Error(data.error ?? r.statusText);
		return data as T;
	}

	async function renderNarrative(target: string): Promise<void> {
		const docPath = `wip/agents/${target}.md`;
		const body = narrative ?? '';
		currentStateHtml = render(sectionOf(body, 'Current state') || '—', docPath);
		nextStepsHtml = render(sectionOf(body, 'Next steps') || '—', docPath);
		await tick();
		if (narrativeContent) await enhance(narrativeContent, themeState.dark);
	}

	async function load(target: string) {
		error = diffError = previewError = failure = followError = null;
		item = null;
		previewToken++;
		followToken++;
		followHeld = null;
		taskIds = [];
		knownThreads = [];
		narrative = diff = preview = result = null;
		previewReading = false;
		currentStateHtml = nextStepsHtml = '';
		progress = [];
		warnings = [];
		findings = [];
		saved = [];
		sentBack = null;
		resolveError = null;
		resolveStarted = null;
		resolveJob = null;
		resolveFollowError = null;
		const token = ++resolveToken;
		issues = [];
		issuesError = null;
		made = [];
		unmade = [];
		verify = null;
		verifyError = null;
		klusterRecord = null;
		pullRequest = null;
		forgePush = null;
		forgeActions = [];
		catalogue = null;
		queueEnabled = false;
		queueState = null;
		queueRefusal = null;
		lane = null;
		merge = null;
		mergeToken++;
		threadActions = [];
		openThreads = [];
		threadReplies = {};
		threadBusy = {};
		threadErrors = {};
		resolveBefore = '';
		// The board is read beside the item: what loads next depends on the item's state's kind.
		type Board = Partial<Flow> & { writable?: boolean; lane?: LaneView | null };
		const board: Promise<Board> = api('/api/board')
			.then(async (r) => (r.ok ? await r.json() : {}))
			.catch(() => ({}));
		try {
			const read = await get<{ item: Item; children?: { id: string }[] | null }>(
				`/api/items/${target}`
			);
			item = read.item;
			setTasks(read.children);
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
			return;
		}
		const b = await board;
		writable = b.writable === true;
		flow = { lanes: b.lanes ?? [], transitions: b.transitions ?? [] };
		lane = b.lane ?? null;
		get<{ body: string }>(`/api/docs/file?path=${encodeURIComponent(`wip/agents/${target}.md`)}`)
			.then(async (d) => {
				narrative = d.body;
				await renderNarrative(target);
			})
			.catch(() => (narrative = ''));
		void loadDiff(target).then(() => openArrived(target));
		if (isUnderway(flow, item.status)) void loadCatalogue(target);
		if (isWaiting(flow, item.status)) {
			void loadPreview(target);
			void loadIssues(target);
			void loadQueue(target);
		}
		void loadChecks(target);
		void loadVerify(target);
		if (item.type === 'story') {
			void loadPullRequest(target);
			void loadResolve(target, token);
			void loadMerge(target);
			void loadThreadActions(target);
		}
	}

	function setTasks(children: { id: string }[] | null | undefined) {
		const next = (children ?? []).map((t) => t.id);
		if (next.join() !== taskIds.join()) taskIds = next;
	}

	/** The open threads' steps on the story and its tasks, and the threads' IDs, which the follow
	 * tells a changed thread file by (S-1066); a read that fails offers none, and the page's button
	 * stays. Answers the IDs read, or null when the read failed or another story's load came after. */
	async function loadThreadActions(target: string): Promise<string[] | null> {
		type ThreadRead = {
			id?: string;
			title?: string;
			status?: string;
			anchor?: { item?: string };
			entries?: { author?: string; text?: string; actions?: unknown }[] | null;
		};
		const read = (on: string) =>
			get<ThreadRead[] | null>(`/api/threads?on=${encodeURIComponent(on)}`).then((t) => t ?? []);
		try {
			const threads = (await Promise.all([target, ...taskIds].map(read))).flat();
			if (target !== id) return null;
			const open = threads.filter((t) => t.status !== 'resolved');
			threadActions = open.flatMap((t) => newestActions(t.entries ?? []));
			openThreads = open
				.filter((t) => t.id)
				.map((t) => {
					const e = t.entries?.at(-1);
					return {
						id: t.id!,
						title: t.title ?? '',
						on: t.anchor?.item ?? target,
						last: e ? { author: e.author ?? '', text: e.text ?? '' } : null
					};
				});
			const ids = threads.map((t) => t.id ?? '').filter(Boolean);
			knownThreads = [...new Set([...knownThreads, ...ids])];
			return ids;
		} catch {
			// the Threads section says what failed; here the page's own Rebase and resolve stays
			return null;
		}
	}

	/**
	 * A reply or a resolution of a thread a blocker names, written in place (S-1066), through the
	 * same routes as the Threads section. The threads are read again at once, and after a resolve the
	 * preview too, so the blocker clears without waiting for the event; a refusal keeps the blocker
	 * and says why beside the thread.
	 */
	async function threadWrite(thread: string, what: 'reply' | 'resolve') {
		const target = id;
		const text = threadReplies[thread]?.trim() ?? '';
		if (what === 'reply' && !text) return;
		threadBusy[thread] = true;
		delete threadErrors[thread];
		try {
			const r = await api(`/api/threads/${encodeURIComponent(thread)}/${what}`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(what === 'reply' ? { text } : {})
			});
			const data = await r.json().catch(() => ({}));
			if (target !== id) return;
			if (!r.ok) {
				threadErrors[thread] =
					`${what === 'reply' ? 'Reply' : 'Resolve'} refused: ${data.error ?? r.statusText}`;
				return;
			}
			if (what === 'reply') threadReplies[thread] = '';
			await loadThreadActions(target);
			if (what === 'resolve' && inReview) void loadPreview(target);
		} catch (e) {
			if (target === id) threadErrors[thread] = e instanceof Error ? e.message : String(e);
		} finally {
			if (target === id) threadBusy[thread] = false;
		}
	}

	/**
	 * A waiver was given or ended here, or refused (S-0969): the story is read again, and what its
	 * criteria decide with it, so that Accept follows with no reload (ADR-0406). A refusal reads the
	 * acceptance again only when the story it answers for has other criteria or waivers by now. A story
	 * that cannot be read is said so above, as when the page's follow cannot read it.
	 */
	async function waiverChanged(written: boolean) {
		const target = id;
		const token = ++waiverToken;
		const followed = followToken;
		if (written) readAcceptance(target);
		let fresh: Item | null = null;
		let failed: string | null = null;
		try {
			fresh = (await get<{ item: Item }>(`/api/items/${target}`)).item;
		} catch (e) {
			failed = e instanceof Error ? e.message : String(e);
		}
		// the page's follow read the story later (S-1066), and what its criteria decide with it
		if (target !== id || token !== waiverToken || followed !== followToken) return;
		followError = failed;
		if (!fresh) return;
		const read = (i: Item | null) => JSON.stringify([i?.body, i?.waivers ?? []]);
		const moved = read(item) !== read(fresh);
		item = fresh;
		if (!written && moved) readAcceptance(target);
	}

	/** What a story's criteria decide, read again where the page shows it: preview, queue, and lane. */
	function readAcceptance(target: string) {
		if (inReview) {
			void loadPreview(target);
			void loadQueue(target);
		}
		if (lane) void loadLane(target);
	}

	async function loadDiff(target: string) {
		try {
			const d = await get<Record<string, unknown>>(`/api/items/${target}/diff`);
			if (target === id) diff = d;
		} catch (e) {
			if (target === id) diffError = e instanceof Error ? e.message : String(e);
		}
	}

	// The worktree's catalogue, for Open in Components. A refusal (an older flai, no Svelte
	// sub-project, no worktree) leaves catalogue null: the page offers nothing, and says nothing.
	async function loadCatalogue(target: string) {
		try {
			const r = await api(`/api/components?story=${encodeURIComponent(target)}`);
			const body = await r.json().catch(() => null);
			const read = (body as { catalogue?: ComponentsCatalogue } | null)?.catalogue;
			if (target === id && r.ok && Array.isArray(read?.projects)) catalogue = read;
		} catch {
			// the same: a failed read offers nothing rather than an error beside the diff
		}
	}

	// Read again, the preview shown stays until the answer, with Accept off. A read that fails keeps
	// it too, with its error beside it and Accept still off, until one passes.
	async function loadPreview(target: string) {
		const token = ++previewToken;
		previewReading = true;
		try {
			const p = await get<Preview>(`/api/items/${target}/acceptance`);
			if (target !== id || token !== previewToken) return;
			preview = p;
			previewError = null;
		} catch (e) {
			if (target !== id || token !== previewToken) return;
			previewError = e instanceof Error ? e.message : String(e);
		}
		previewReading = false;
	}

	// Where the story stands with the lane, after an approval or its withdrawal.
	async function loadLane(target: string) {
		const b = await get<{ lane?: LaneView | null }>('/api/board').catch(() => null);
		if (b && target === id) lane = b.lane ?? null;
	}

	// The queue as flai reads it now; one that cannot be read offers nothing.
	async function loadQueue(target: string) {
		try {
			const r = await api('/api/queue');
			if (!r.ok || target !== id) return;
			const body = await r.json();
			queueEnabled = body.enabled === true;
			queueState = body.queue ?? null;
		} catch {
			// nothing offered rather than an error beside the acceptance
		}
	}

	// POST enqueues, DELETE dequeues, as the project's owner; the queue is read again after either.
	async function queueWrite(method: 'POST' | 'DELETE') {
		queueBusy = true;
		queueRefusal = null;
		try {
			const r = await api(`/api/items/${id}/queue`, { method });
			const body = await r.json().catch(() => ({}));
			if (!r.ok) queueRefusal = refusalOf(body, r.statusText);
			await loadQueue(id);
			if (lane) await Promise.all([loadLane(id), loadPreview(id)]);
		} catch (e) {
			queueRefusal = { text: e instanceof Error ? e.message : String(e), reasons: [] };
		} finally {
			queueBusy = false;
		}
	}

	async function loadVerify(target: string) {
		try {
			const { report } = await get<{ report: VerifyStatus | null }>(`/api/items/${target}/verify`);
			if (target !== id) return;
			verify = report ? verifyView(report) : null;
			klusterRecord = report && 'kluster' in report ? report.kluster : undefined;
		} catch (e) {
			if (target === id) verifyError = e instanceof Error ? e.message : String(e);
		}
	}

	// A Rebase and resolve, or a job a state's runs started (S-0814), of the story running as the
	// page loads, or when flai serve refuses a Rebase and resolve beside it (I-0438), is followed;
	// a state job for the story's state that ended is shown with its log closed, to say how it
	// ended; and, given the job read before a thread's Rebase and resolve ran (S-1032), a Rebase and
	// resolve other than it that ended is shown as one the page followed, with the story read again.
	// Anything else, a close-out among them, or a read that fails, shows nothing.
	async function loadResolve(target: string, token: number, before?: string) {
		try {
			const { job: last } = await get<ResolveStatus>(`/api/items/${target}/resolve`);
			if (token !== resolveToken || !last) return;
			resolveBefore = last.id;
			const followed = last.running && (last.kind === 'resolve' || last.kind === 'state');
			const endedHere = !last.running && last.kind === 'state' && last.state === item?.status;
			const actionEnded =
				before !== undefined && !last.running && last.kind === 'resolve' && last.id !== before;
			if (!followed && !endedHere && !actionEnded) return;
			resolveJob = last;
			resolveOpen = last.running;
			now = Date.now();
			if (followed) void followResolve(target, token, last.id);
			if (actionEnded) await resolveEnded(target);
		} catch {
			// an older flai or none connected: the page has no job to follow
		}
	}

	// The story's rebase merge, read as the page loads and again on flai serve's notices of it: an
	// open one is kept for the notice, and none, a failed read, or a 501 from an older flai shows none.
	async function loadMerge(target: string) {
		const token = ++mergeToken;
		try {
			const view = await get<MergeView>(`/api/merge/${target}`);
			if (token === mergeToken) merge = mergeOpen(view) ? view : null;
		} catch {
			if (token === mergeToken) merge = null;
		}
	}

	// flai serve's notice of the story's rebase merge (S-1028): one that ended, completed or
	// abandoned, takes the notice down at once; any other has the merge read again, once for a burst.
	function mergeMoved(notice: MergeNotice, again: () => void) {
		if (notice.story !== id || item?.id !== id || item.type !== 'story') return;
		if (notice.step === 'finished' || notice.step === 'abandoned') {
			mergeToken++;
			merge = null;
		} else again();
	}

	// flai serve's resolve message says a job of the story started or moved on (ADR-0355): a state
	// job, or a Rebase and resolve flai serve asked for on its own, that started after the page
	// loaded is read as load reads one. While the page follows a job its own reads see it, and
	// before the story is read load's read comes after the message. A read under way is passed over
	// for this one, so one loop at most follows the job.
	function jobMoved(story: string) {
		if (story !== id || item?.id !== id || item.type !== 'story' || resolveRunning) return;
		void loadResolve(id, ++resolveToken);
	}
	// flai serve's kluster and checks messages say a deploy or a checks run of the story started,
	// moved on, or ended (ADR-0357 §2), wherever it was asked for: the page reads the namespace and
	// the checks status again, once for a burst, so a run that starts while the page is open shows
	// and is followed as one started here, and one that ends shows its outcome with no reload. The
	// preview is read again too, since its namespace's blocker may have cleared (S-1066): such a
	// message changes no file the follow below sees.
	function klusterMoved() {
		const target = id;
		if (item?.id !== target) return;
		void loadVerify(target);
		void checksMoved(target);
		if (inReview) void loadPreview(target);
	}

	// The project's changes to the story's item, its tasks', or a thread on either (S-1066), once
	// for a burst: the story, its threads and their actions, the preview, the lane, and the queue are
	// read again, each replacing only what it answers, so a thread resolved, a criterion ticked or
	// waived, an edit, or a move shows with no reload. A thread file's path names no story, so a
	// thread not yet read on the story or its tasks has the threads read to tell, and nothing else
	// unless it is among them. A socket that reconnects sends the manifest, and everything is read.
	async function changed(changes: Change[]) {
		const target = id;
		if (item?.id !== target || item.type !== 'story') return;
		const what = changesFor(changes, target, taskIds, knownThreads);
		if (!what.all && !what.story) {
			if (!what.threads.length) return;
			const ids = await loadThreadActions(target);
			if (!ids?.some((t) => what.threads.includes(t))) return;
		}
		await catchUp(target, what.all);
	}

	async function catchUp(target: string, all: boolean) {
		if (running) {
			followHeld = followHeld || all;
			return;
		}
		const token = ++followToken;
		const wasWaiting = inReview;
		try {
			const read = await get<{ item: Item; children?: { id: string }[] | null }>(
				`/api/items/${target}`
			);
			if (token !== followToken || target !== id) return;
			item = read.item;
			setTasks(read.children);
			followError = null;
		} catch (e) {
			if (token !== followToken || target !== id) return;
			followError = e instanceof Error ? e.message : String(e);
		}
		void loadThreadActions(target);
		void loadLane(target);
		if (isWaiting(flow, item?.status)) {
			void loadPreview(target);
			void loadQueue(target);
			if (!wasWaiting) void loadIssues(target);
		}
		if (all) {
			void loadVerify(target);
			void loadMerge(target);
			void loadPullRequest(target);
		}
	}

	// what came while an acceptance ran is read once it ended
	$effect(() => {
		if (running || followHeld === null) return;
		const all = followHeld;
		followHeld = null;
		void catchUp(id, all);
	});

	onMount(() => {
		const stopFollow = follow(['item', 'thread'], (changes) => void changed(changes));
		const moved = debounced(klusterMoved);
		const mergeAgain = debounced(() => {
			if (item?.id === id) void loadMerge(id);
		});
		const stop = listen({
			merge: (notice) => mergeMoved(notice, mergeAgain),
			resolve: jobMoved,
			kluster: (story) => {
				if (story === id) moved();
			},
			checks: (story) => {
				if (story === id) moved();
			}
		});
		return () => {
			stop();
			stopFollow();
			moved.stop();
			mergeAgain.stop();
		};
	});

	// resolve.status every RESOLVE_EVERY until the job of that ID ends, an older job read meanwhile
	// passed over; a read that fails is shown and tried again. Once it ended, the story and its
	// preview and verification are read again: a clean one stays in review with its blockers
	// settled, and one sent back is in-progress.
	async function followResolve(target: string, token: number, jobId: string) {
		while (token === resolveToken) {
			try {
				const { job: read } = await get<ResolveStatus>(`/api/items/${target}/resolve`);
				if (token !== resolveToken) return;
				resolveFollowError = null;
				if (read?.id === jobId) {
					resolveJob = read;
					now = Date.now();
					if (!read.running) return resolveEnded(target);
				}
			} catch (e) {
				if (token !== resolveToken) return;
				resolveFollowError = e instanceof Error ? e.message : String(e);
			}
			await sleep(RESOLVE_EVERY);
		}
	}

	// A thread's Rebase and resolve ended, or was refused (S-1032): the job's panel shows the job it
	// ran, or follows the one flai serve refused it beside, as for the page's own button.
	function resolveActionEnded() {
		void loadResolve(id, ++resolveToken, resolveBefore);
	}

	async function resolveEnded(target: string) {
		const fresh = await get<{ item: Item }>(`/api/items/${target}`).catch(() => null);
		if (target !== id) return;
		if (fresh) item = fresh.item;
		resolveError = null;
		if (inReview) void loadPreview(target);
		void loadVerify(target);
	}

	// The job's log, read as LogViewer reads one: GET /api/log, flai's log.read.
	function readResolveLog(offset: number): Promise<LogPart> {
		return readLog(resolveLog, offset);
	}

	// A log on the host from an offset: a job's, or a checks run's (S-0921).
	async function readLog(path: string, offset: number): Promise<LogPart> {
		const r = await api(`/api/log?path=${encodeURIComponent(path)}&offset=${offset}`);
		const body = await r.json().catch(() => ({}));
		if (!r.ok)
			throw new Error(body.error || r.statusText || `the log could not be read (${r.status})`);
		return body as LogRead;
	}

	async function loadPullRequest(target: string) {
		try {
			const data = await get<{
				pull_request?: PullRequestStatus | null;
				push?: ForgePush | null;
				actions?: Action[];
			}>(`/api/items/${target}/forge`);
			if (target !== id) return;
			pullRequest = data.pull_request ?? null;
			forgePush = data.push ?? null;
			forgeActions = data.actions ?? [];
		} catch {
			// no pull request read, or no flai connected: the page leaves the section out
		}
	}

	async function issueList(query: string): Promise<Issue[]> {
		const data = await get<unknown>(`/api/issues${query}`);
		return Array.isArray(data) ? (data as Issue[]) : [];
	}

	// Both lists: the main checkout's, and the story's own, which holds the
	// issues it recorded on its branch until it is accepted.
	async function loadIssues(target: string) {
		try {
			const [main, own] = await Promise.all([
				issueList(''),
				issueList(`?story=${encodeURIComponent(target)}`)
			]);
			if (target === id) issues = issueRows(target, main, own);
		} catch (e) {
			if (target === id) issuesError = e instanceof Error ? e.message : String(e);
		}
	}

	// One at a time, from the main checkout: each makes a commit of its own.
	async function createStories(rows: IssueRow[]) {
		creating = true;
		for (const row of rows) {
			try {
				const r = await api(`/api/issues/${row.id}/story`, {
					method: 'POST',
					headers: { 'content-type': 'application/json' },
					body: '{}'
				});
				const data = await r.json().catch(() => ({}));
				if (!r.ok) unmade = [...unmade, { issue: row.id, error: data.error ?? r.statusText }];
				else
					made = [
						...made,
						{
							issue: row.id,
							id: String(data.id),
							title: String(data.title),
							note: data.commit_error ? `not committed: ${data.commit_error}` : undefined
						}
					];
			} catch (e) {
				unmade = [...unmade, { issue: row.id, error: e instanceof Error ? e.message : String(e) }];
			}
		}
		creating = false;
	}
	$effect(() => {
		void load(id);
	});
	// a job or a checks run followed is let go when the page goes
	$effect(() => () => {
		resolveToken++;
		watchToken++;
	});
	// a running job's time counts up each second
	const ticking = $derived(!!resolveJob?.running);
	$effect(() => {
		if (!ticking) return;
		const timer = setInterval(() => (now = Date.now()), 1000);
		return () => clearInterval(timer);
	});

	async function refreshChecksStatus(target: string, token: number) {
		try {
			const r = await api(`/api/items/${target}/checks`);
			const data = await r.json();
			if (token !== watchToken) return;
			if (r.ok) {
				const read = data as ChecksRun;
				// another run's output starts over: one that started since the last read
				if (checksRun?.started && read.started !== checksRun.started) {
					checksLines = [];
					tailOffset = 0;
				}
				checksEnabled = data.checks_enabled === true;
				checksRun = read;
			}
		} catch {
			// leave the last known state showing rather than clear it
		}
	}

	function resetChecks() {
		// A separate function, not an inline assignment in loadChecks: assigning
		// checksRun = null there and reading it after the await below tripped a
		// TypeScript 6.0 control-flow bug (narrows the read to `never`).
		checksRun = null;
		checksLines = [];
		checksError = null;
		checksBusy = null;
		tailOffset = 0;
	}

	async function loadChecks(target: string) {
		const token = ++watchToken;
		resetChecks();
		await refreshChecksStatus(target, token);
		if (token === watchToken && checksRun?.running) void watchChecks(target, token);
	}

	// flai serve's word on a checks run or a kluster job of the story: the checks status is read
	// again, and a run seen running that no loop follows is followed from here on (S-0921).
	async function checksMoved(target: string) {
		const token = watchToken;
		await refreshChecksStatus(target, token);
		if (token === watchToken && checksRun?.running && following !== token)
			void watchChecks(target, token);
	}

	// Drives the live output while a run is active: checks.status for the
	// summary (which check, pass/fail so far), and, from a flai that names
	// no log for the run's LogFeed to read, checks.tail in a loop for the
	// output — each call returns once it has new content or its own wait
	// elapses, then the client calls again with the returned offset
	// (review.ts's readNdjson reads the same NDJSON shape accept already
	// uses). With a log named, the status is read every CHECKS_EVERY. Stops
	// itself once running is false, and reads the namespace again for its
	// record of the run that ended.
	async function watchChecks(target: string, token: number) {
		following = token;
		try {
			await followChecks(target, token);
		} finally {
			if (following === token) following = 0;
		}
	}

	async function followChecks(target: string, token: number) {
		while (token === watchToken) {
			await refreshChecksStatus(target, token);
			if (token !== watchToken) return;
			if (!checksRun?.running) return void loadVerify(target);
			if (checksRun.log) {
				await sleep(CHECKS_EVERY);
				continue;
			}
			let ok = true;
			try {
				const r = await api(`/api/items/${target}/checks/tail?from=${tailOffset}`);
				if (!r.ok) {
					const data = await r.json().catch(() => ({}));
					if (token === watchToken) checksError = data.error ?? r.statusText;
					return;
				}
				await readNdjson(r, (l) => {
					if (token !== watchToken) return;
					if (l.event === 'line') checksLines = [...checksLines, String(l.text)];
					else if (l.event === 'done') tailOffset = Number(l.offset) || tailOffset;
					else if (l.event === 'error') {
						checksError = String(l.error);
						ok = false;
					}
				});
			} catch (e) {
				if (token === watchToken) checksError = e instanceof Error ? e.message : String(e);
				return;
			}
			if (!ok) return;
		}
	}

	async function runChecks() {
		if (checksBusy || !item) return;
		checksBusy = 'run';
		checksError = null;
		checksLines = [];
		tailOffset = 0;
		const target = id;
		// flai checks run blocks until the whole sequence ends, real minutes:
		// race the request against a short wait and fall back to polling and
		// tailing rather than waiting on this response, the same shape
		// HostPanel's own restart/upgrade already uses for a slow action.
		const attempt = api(`/api/items/${target}/checks`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ action: 'run' })
		})
			.then(async (r) => ({ ok: r.ok, body: await r.json().catch(() => ({})) }))
			.catch((e) => ({ ok: false, body: { error: e instanceof Error ? e.message : String(e) } }));
		const outcome = await Promise.race([attempt, sleep(1500).then(() => 'started' as const)]);
		checksBusy = null;
		if (outcome !== 'started' && !outcome.ok) {
			checksError = (outcome.body as { error?: string })?.error ?? 'could not start the checks run';
			return;
		}
		const token = watchToken;
		await refreshChecksStatus(target, token);
		if (following !== token) void watchChecks(target, token);
		if (outcome === 'started') {
			// The write had not answered within the short wait: it is still
			// running for real, so once it eventually does, take one more look
			// in case watchChecks's own loop had already stopped on a transient
			// tail error before the run was actually done.
			void attempt.then(() => {
				if (token === watchToken) void refreshChecksStatus(target, token);
			});
		}
	}

	async function cancelChecks() {
		if (checksBusy || !item) return;
		checksBusy = 'cancel';
		checksError = null;
		const target = id;
		try {
			const r = await api(`/api/items/${target}/checks`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ action: 'cancel' })
			});
			const data = await r.json().catch(() => ({}));
			if (!r.ok) {
				checksError = data.error ?? r.statusText;
				return;
			}
			await refreshChecksStatus(target, watchToken);
		} finally {
			checksBusy = null;
		}
	}

	async function accept() {
		if (!canAccept) return;
		const toMake = chosen;
		let approval = '';
		running = true;
		failure = null;
		findings = [];
		saved = [];
		sentBack = null;
		progress = [];
		warnings = [];
		try {
			const r = await api(`/api/items/${id}/accept`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: '{}'
			});
			if (!r.ok) {
				failure = (await r.json().catch(() => ({}))).error ?? r.statusText;
				return;
			}
			await readNdjson(r, (l) => {
				if (l.event === 'progress')
					progress = [...progress, { step: String(l.step), msg: String(l.msg) }];
				else if (l.event === 'warning') warnings = [...warnings, String(l.msg)];
				else if (l.event === 'done') {
					const done = (l.result ?? {}) as typeof result & { queue?: { lane?: string } };
					// an approval leaves the story in review, for the lane to land (ADR-0399)
					if (done.queue?.lane) approval = done.queue.lane;
					else result = done;
				} else if (l.event === 'error') {
					// a rebase that stopped sent the story back to its agent (ADR-0248)
					sentBack = sentBackOf(l.data, String(l.error));
					if (sentBack) return;
					const data = l.data && typeof l.data === 'object' ? l.data : {};
					const refusal = hostRefusalOf({ ...data, error: String(l.error) }, String(l.error));
					failure = refusal.message || String(l.error);
					refused = { text: failure, refusal, reload: l.reload === true };
					findings = findingsOf(l.data);
				}
			});
			if (approval) await Promise.all([loadLane(id), loadQueue(id), loadPreview(id)]);
			else if (!result && !failure && !sentBack) failure = 'the acceptance ended without a result';
		} catch (e) {
			failure = e instanceof Error ? e.message : String(e);
		} finally {
			running = false;
			if (failure || sentBack) {
				// flai left the story in review, or sent it back; show it as it is now
				const fresh = await get<{ item: Item }>(`/api/items/${id}`).catch(() => null);
				if (fresh) item = fresh.item;
			}
		}
		// the stories only once the story is accepted: a failed acceptance makes none
		if (result && !failure && toMake.length) await createStories(toMake);
	}

	// flai's accept.resolve (S-0804): flai serve's job is followed to its end. An older flai's
	// answer (ADR-0302) sent the story back to its agent with what holds it, shown as an
	// acceptance's send back is shown, with the story as it is now.
	async function resolveBlockers() {
		resolving = true;
		resolveError = null;
		try {
			const r = await api(`/api/items/${id}/resolve`, { method: 'POST' });
			const data = await r.json().catch(() => ({}));
			if (!r.ok) {
				resolveError = data.error ?? r.statusText;
				// flai serve refuses while a job of the story runs, as its job for the story's entry
				// into review (I-0438): that job is read and followed in place of the offer.
				if (r.status === 422) await loadResolve(id, ++resolveToken);
				return;
			}
			if (typeof data.job === 'string' && data.job) {
				failure = null;
				findings = [];
				queueRefusal = null;
				const token = ++resolveToken;
				resolveStarted = data as ResolveStarted;
				resolveJob = null;
				resolveFollowError = null;
				resolveOpen = true;
				void followResolve(id, token, data.job);
				return;
			}
			const back = sentBackOf(data, `${id} was sent back to in-progress for its agent to resolve`);
			if (!back) {
				await load(id);
				return;
			}
			failure = null;
			findings = [];
			queueRefusal = null;
			sentBack = back;
			const fresh = await get<{ item: Item }>(`/api/items/${id}`).catch(() => null);
			if (fresh) item = fresh.item;
		} catch (e) {
			resolveError = e instanceof Error ? e.message : String(e);
		} finally {
			resolving = false;
		}
	}

	/** A refused acceptance's action ended: once one passes, as Accept again does, the story is read again. */
	function refusalEnded(_: Action, end: RunEnd) {
		if (end.state === 'passed') void load(id);
	}

	async function sendBack() {
		if (!reason.trim() || !backTo) return;
		failure = null;
		const r = await api(`/api/items/${id}/move`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ to: backTo, reason: reason.trim() })
		});
		const data = await r.json().catch(() => ({}));
		if (!r.ok) failure = data.error ?? r.statusText;
		else {
			sendingBack = false;
			reason = '';
			await load(id);
		}
	}
</script>

<!-- A thread a blocker names, with Reply and Resolve in place (S-1066). Resolve alone clears the
     blocker: the operator's reply on a story waiting for its acceptance sends it back to its agent
     (S-1061), so the line beside Reply says so. -->
{#snippet threadInPlace(t: OpenThread)}
	<div
		class="mt-2 rounded border border-line bg-surface p-2 text-sm text-ink"
		data-blocking-thread={t.id}
	>
		<p>
			<!-- eslint-disable svelte/no-navigation-without-resolve -- the page is resolve()d; the rule does not follow the thread added to it -->
			<a
				class="font-mono text-xs underline"
				href={resolve('/threads') + `?thread=${encodeURIComponent(t.id)}`}>{t.id}</a
			>
			<!-- eslint-enable svelte/no-navigation-without-resolve -->
			<span class="font-medium">{t.title}</span>
			{#if t.on !== id}<span class="text-xs text-muted" data-testid="blocking-thread-on"
					>on {t.on}</span
				>{/if}
		</p>
		{#if t.last}
			<p class="mt-1 text-xs text-muted" data-testid="blocking-thread-last">
				{t.last.author}: {t.last.text.split('\n').find((l) => l.trim()) ?? ''}
			</p>
		{/if}
		{#if writable}
			<form
				class="mt-2 flex flex-wrap gap-2"
				onsubmit={(e) => {
					e.preventDefault();
					void threadWrite(t.id, 'reply');
				}}
			>
				<input
					class="min-w-0 flex-1 rounded border border-line-strong px-2 py-1 text-xs"
					placeholder="reply on {t.id}"
					aria-label="reply on {t.id}"
					bind:value={threadReplies[t.id]}
				/>
				<button
					type="submit"
					class="rounded border border-line-strong px-2 py-1 text-xs disabled:opacity-40"
					data-thread-reply={t.id}
					disabled={threadBusy[t.id]}>Reply</button
				>
				<button
					type="button"
					class="rounded bg-primary px-2 py-1 text-xs text-on-primary disabled:opacity-40"
					data-thread-resolve={t.id}
					disabled={threadBusy[t.id]}
					onclick={() => void threadWrite(t.id, 'resolve')}>Resolve</button
				>
			</form>
			<p class="mt-1 text-xs text-muted" data-testid="blocking-thread-note">
				A reply sends {id} back to its agent, to in-progress. Resolve alone clears this blocker.
			</p>
		{/if}
		{#if threadErrors[t.id]}
			<p class="mt-1 text-xs text-danger" role="alert" data-testid="blocking-thread-error">
				{threadErrors[t.id]}
			</p>
		{/if}
	</div>
{/snippet}

<!-- Rebase and resolve (ADR-0302), beside what holds the acceptance. -->
{#snippet resolveOffer(storyId: string)}
	<div class="mt-2" data-testid="resolve-offer">
		<!-- A send-back thread's Rebase and resolve in place of the page's own (S-1032). -->
		{#if resolveAction?.enabled === false}
			<div data-testid="resolve-action"><Actions actions={[resolveAction]} /></div>
		{:else if resolveAction}
			<div data-testid="resolve-action">
				<ActionButton action={resolveAction} onEnded={resolveActionEnded} />
			</div>
		{:else}
			<button
				type="button"
				class="rounded border border-line-strong bg-surface px-2 py-0.5 text-ink disabled:opacity-50"
				data-testid="resolve"
				disabled={resolving || running}
				onclick={resolveBlockers}>{resolving ? 'Asking flai serve…' : 'Rebase and resolve'}</button
			>
		{/if}
		<p class="mt-1 text-xs">{resolveLine}</p>
		{#if resolveAt === 'blockers' && clears.length}
			<p class="mt-1 text-xs" data-testid="resolve-clears">
				A rebase and close-out clears what holds {storyId} here: {clears.join('; ')}.
			</p>
		{/if}
		{#if resolveError}
			<p class="mt-1" data-testid="resolve-error">
				Nothing started for {storyId}. flai said: {resolveError}
			</p>
		{/if}
	</div>
{/snippet}

<!-- A Rebase and resolve (S-0804), or a job a state's runs started (S-0814): flai serve's job, followed to its end. -->
{#snippet jobBox(storyId: string)}
	<div
		class="mt-3 rounded border border-line bg-surface p-2"
		data-testid="resolve-job"
		data-running={resolveRunning}
	>
		<p class="font-medium">{resolveView?.label ?? 'Rebase and resolve'}</p>
		{#if resolveError && resolveRunning && !resolveStarted}
			<p class="mt-1 text-xs text-muted" data-testid="resolve-refused">
				Rebase and resolve did not start for {storyId} while this job runs. flai said: {resolveError}
			</p>
		{/if}
		{#if resolveStarted}
			<p class="mt-1 text-xs text-muted" data-testid="resolve-answer">
				{resolveStarted.reason}
			</p>
		{/if}
		{#if resolveView?.end}
			{@const end = resolveView.end}
			<div role="status" data-testid="resolve-end" data-end={end.kind}>
				<p class="mt-1 font-medium {END_TONE[end.kind]}">{end.headline}</p>
				{#if end.reason}
					<p class="mt-1" data-testid="resolve-reason">{end.reason}</p>
				{/if}
				{#if end.conflicts.length}
					<p class="mt-1 text-muted">The rebase stopped on:</p>
					<ul class="mt-1 ml-4 list-disc font-mono text-xs" data-testid="resolve-conflicts">
						{#each end.conflicts as p (p)}<li>{p}</li>{/each}
					</ul>
				{/if}
				{#if end.thread}
					<p class="mt-1" data-testid="resolve-thread">
						<!-- eslint-disable svelte/no-navigation-without-resolve -- the page is resolve()d; the rule does not follow the thread added to it -->
						<a
							class="font-mono underline"
							href={resolve('/threads') + `?thread=${encodeURIComponent(end.thread)}`}
							>{end.thread}</a
						>
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
						{#if end.kind === 'held'}
							names the conflicts for its agent, which continues the rebase while {storyId} stays in review.
						{:else if resolveView.state}
							names what failed for its agent.
						{:else}
							names it for its agent, which moves {storyId} to review again.
						{/if}
					</p>
				{/if}
				<p class="mt-1 text-xs text-muted">{resolveProgress}</p>
			</div>
		{:else}
			<p class="mt-1" data-testid="resolve-progress">{resolveProgress}</p>
			{#if resolveView?.waits}
				<p class="mt-1" data-testid="resolve-waits">Waits on {resolveView.waits}.</p>
			{/if}
		{/if}
		{#if resolveView?.round}
			<p class="mt-1" data-testid="resolve-round">{resolveView.round}</p>
			{#if resolveView.roundReasons.length}
				<ul class="mt-1 ml-4 list-disc text-xs" data-testid="resolve-round-reasons">
					{#each resolveView.roundReasons as r (r)}<li>{r}</li>{/each}
				</ul>
			{/if}
		{/if}
		{#if resolveFollowError}
			<p class="mt-1 text-xs text-danger" role="alert" data-testid="resolve-follow-error">
				The job could not be read: {resolveFollowError}
			</p>
		{/if}
		{#if resolveLog}
			<div class="mt-2">
				<LogFeed
					step={resolveLog}
					label="Output"
					outcome={resolveRunning ? 'running' : (resolveJob?.verdict ?? '')}
					read={readResolveLog}
					steps={resolveView?.steps ?? []}
					bind:open={resolveOpen}
				/>
			</div>
		{/if}
	</div>
{/snippet}

<!-- Where the story stands with the validating lane (S-1013, ADR-0394, ADR-0397). -->
{#snippet laneBox(s: LaneStanding)}
	<section
		class="mb-4 rounded border border-line bg-surface p-3 text-sm"
		data-testid="review-lane"
		data-where={s.where}
	>
		<h2 class="mb-2 font-medium">The {s.lane} lane</h2>
		{#if s.approval}
			<p data-testid="lane-approval">{s.approval}</p>
		{/if}
		{#if s.place}
			<p class="mt-1 font-medium" data-testid="lane-place">{s.place}.</p>
		{/if}
		{#if s.step}
			<p data-testid="lane-step">{s.step}</p>
		{/if}
		{#if s.where !== 'out'}
			<p class="mt-1 text-xs text-muted" data-testid="lane-room">{s.room}</p>
		{/if}
		{#if s.passedOver.length}
			<div class="mt-2 text-warn" data-testid="lane-passed-over">
				<p class="font-medium">The lane passes it over at its turn, and it keeps its place:</p>
				<ul class="mt-1 ml-4 list-disc">
					{#each s.passedOver as r, i (i)}<li data-kind={r.kind}>{r.text}</li>{/each}
				</ul>
			</div>
		{/if}
		{#if s.holds.length}
			<div
				class="mt-2 rounded border border-warn bg-warn-soft p-2 text-warn"
				data-testid="lane-holds"
			>
				<p class="font-medium">The lane pulls no story while it is held:</p>
				<ul class="mt-1 ml-4 list-disc space-y-1">
					{#each s.holds as h, i (i)}
						<li data-testid="lane-hold" data-kind={h.kind}>
							{h.text}{#if h.since}
								<span class="text-xs">(since {localTime(h.since)})</span>{/if}
							{#if h.thread}
								<!-- eslint-disable svelte/no-navigation-without-resolve -- the page is resolve()d; the rule does not follow the thread added to it -->
								<a
									class="font-mono underline"
									href={resolve('/threads') + `?thread=${encodeURIComponent(h.thread)}`}
									>{h.thread}</a
								>
								<!-- eslint-enable svelte/no-navigation-without-resolve -->
							{/if}
						</li>
					{/each}
				</ul>
			</div>
		{/if}
		{#if s.exit}
			{@const x = s.exit}
			<div class="mt-2" data-testid="lane-exit" data-kind={x.kind}>
				<p class="font-medium {x.kind === 'returned' ? 'text-warn' : 'text-danger'}">
					{x.headline}.
				</p>
				<p class="mt-1">{x.approval} Its job was <code class="font-mono">{x.job}</code>.</p>
				{#if x.reason}
					<p class="mt-1" data-testid="lane-exit-reason">{x.reason}</p>
				{/if}
				{#if x.thread}
					<p class="mt-1" data-testid="lane-exit-thread">
						<!-- eslint-disable svelte/no-navigation-without-resolve -- the page is resolve()d; the rule does not follow the thread added to it -->
						<a
							class="font-mono underline"
							href={resolve('/threads') + `?thread=${encodeURIComponent(x.thread)}`}>{x.thread}</a
						>
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
						names what failed for its agent.
					</p>
				{/if}
				{#if x.log}
					<div class="mt-2" data-testid="lane-exit-log">
						<p class="text-xs text-muted">The failed step's log: <LogLink path={x.log} /></p>
						<div class="mt-1">
							<LogFeed
								step={x.log}
								label="Log of the failed step"
								outcome="failed"
								read={readExitLog}
							/>
						</div>
					</div>
				{/if}
			</div>
		{/if}
	</section>
{/snippet}

<!-- A refusal's text, each file it names a control that opens the editor at its line (S-0378). -->
{#snippet linked(segments: LinkSegment[])}
	{#each segments as s, i (i)}
		{#if s.edit}
			<button
				type="button"
				class="cursor-pointer underline"
				aria-label={s.edit.label}
				onclick={s.edit.open}>{s.text}</button
			>
		{:else}
			{s.text}
		{/if}
	{/each}
{/snippet}

<!-- A deploy or checks run of the story's namespace (S-0662), running, passed, or failed, with the card's pulsing deploying or checking dot while it runs (ADR-0357); a checks log links the Checks section only while the page shows it. -->
{#snippet klusterRun(run: KlusterRunView)}
	<li data-testid="kluster-run" data-kind={run.kind} data-state={run.state}>
		<span class="flex flex-wrap items-center gap-2">
			<span class="font-medium">{run.label}</span>
			<code class="rounded bg-ground px-1 text-ink">{run.commit}</code>
			<span
				class="inline-flex items-center gap-1.5 {run.tone === 'passed'
					? 'text-good'
					: run.tone === 'failed'
						? 'font-medium text-danger'
						: run.tone === 'running'
							? 'text-info'
							: 'text-muted'}"
				data-testid="kluster-run-outcome"
				>{#if run.job && run.kind === 'deploy'}<AgentDot
						deploy={run.job}
					/>{:else if run.job}<AgentDot checks={run.job} />{/if}<span>{run.outcome}</span></span
			>
			<span class="text-xs text-muted"
				>{run.asked}{#if run.endedAt}, ended {localTime(run.endedAt)}{/if}</span
			>
		</span>
		<p class="text-xs" class:text-muted={run.atHead} class:text-warn={!run.atHead}>{run.head}</p>
		{#if run.logHref && (run.kind === 'deploy' || checksShown)}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- the Deployments path is resolve()d; the rest is a hash -->
			<a class="text-xs underline" href={run.logHref} data-testid="kluster-log">{run.logLabel}</a>
		{/if}
	</li>
{/snippet}

<!-- The story's kluster namespace beside the criteria (S-0662): what was deployed and checked, and whether at the head. -->
{#snippet klusterEvidence(k: KlusterView)}
	<div class="mt-3 border-t border-line pt-2" data-testid="kluster-evidence">
		<h3 class="text-xs font-medium text-muted">
			Namespace <code class="rounded bg-ground px-1 text-ink">{k.namespace}</code>
		</h3>
		<p
			class={k.passed ? 'font-medium text-good' : 'font-medium text-danger'}
			data-testid="kluster-headline"
		>
			{k.headline}.
		</p>
		<ul class="mt-1 space-y-1">
			{#if k.deploy}
				{@render klusterRun(k.deploy)}
			{:else}
				<li class="text-muted">{k.noDeploy}</li>
			{/if}
			{#if k.checks}
				{@render klusterRun(k.checks)}
			{:else if k.deploy}
				<li class="text-muted">{k.noChecks}</li>
			{/if}
		</ul>
	</div>
{/snippet}

<!-- The sections the sidebar scrolls to, in its order (S-0461), given the story loaded. -->
{#snippet sections(item: Item)}
	<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
		<section id="review-criteria" class="min-w-0 rounded border border-line bg-surface p-3 text-sm">
			<h2 class="mb-2 font-medium">
				Acceptance criteria
				<span class="text-xs font-normal text-muted">{counted}</span>
			</h2>
			{#if criteria.length}
				<ul class="space-y-1">
					{#each criteria as c, i (i)}
						{@const unticked = open.find((o) => o.n === i + 1)}
						{@const proof = evidence[i]}
						<li class="flex gap-2">
							<span
								aria-hidden="true"
								class={c.checked ? 'text-good' : unticked?.waiver ? 'text-warn' : 'text-danger'}
								>{c.checked ? '☑' : '☐'}</span
							>
							<div class="min-w-0 grow">
								<span class:text-muted={c.checked}
									><span class="sr-only"
										>{c.checked
											? 'checked: '
											: unticked?.waiver
												? 'not checked, waived: '
												: 'not checked: '}</span
									>{c.text}</span
								>
								{#if unticked && item.type === 'story'}
									<CriterionWaiver
										story={id}
										criterion={unticked}
										writable={writable && !result && isOpen(flow, item.status)}
										onchange={waiverChanged}
									/>
								{/if}
								<!-- What showed a ticked criterion met, as its agent ticked it (S-1064, ADR-0404); the operator's tick has none. -->
								{#if proof}
									<div class="mt-1 text-xs text-muted" data-testid="criterion-evidence">
										{#if proof.task}
											<p>Met by the task <code class="text-ink">{proof.task}</code></p>
										{:else}
											<p>At <code class="rounded bg-ground px-1 text-ink">{proof.commit}</code></p>
											<p class="break-words">Shown by {proof.test}</p>
											{#if proof.files.length}
												<p class="font-mono" data-testid="criterion-evidence-files">
													{proof.files.join(', ')}
												</p>
											{/if}
										{/if}
										<p>Ticked by {proof.by} on {localTime(proof.at)}</p>
									</div>
								{/if}
							</div>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="text-muted">The story has no acceptance criteria.</p>
			{/if}
			{#if kluster}
				{@render klusterEvidence(kluster)}
			{/if}
		</section>

		<section id="review-state" class="min-w-0 rounded border border-line bg-surface p-3 text-sm">
			<h2 class="mb-2 font-medium">
				Narrative
				<a
					class="text-xs font-normal underline"
					href={resolve('/docs/[...path]', { path: `wip/agents/${item.id}.md` })}>open</a
				>
			</h2>
			{#if narrative === null}
				<p class="text-muted">Loading…</p>
			{:else if !narrative}
				<p class="text-muted">No narrative for this story.</p>
			{:else}
				<div bind:this={narrativeContent}>
					<h3 class="text-xs font-medium text-muted">Current state</h3>
					<div class="prose mb-2 max-w-none wrap-anywhere">
						<!-- eslint-disable-next-line svelte/no-at-html-tags -- markdown from the narrative, rendered client side -->
						{@html currentStateHtml}
					</div>
					<h3 class="text-xs font-medium text-muted">Next steps</h3>
					<div class="prose max-w-none wrap-anywhere">
						<!-- eslint-disable-next-line svelte/no-at-html-tags -- markdown from the narrative, rendered client side -->
						{@html nextStepsHtml}
					</div>
				</div>
			{/if}
		</section>
	</div>

	<section id="review-threads" class="mt-4">
		<Threads on={item.id} also={taskIds} {writable} />
	</section>

	<section id="review-changes" class="mt-4 rounded border border-line bg-surface p-3 text-sm">
		<h2 class="mb-2 font-medium">Changes on the branch</h2>
		{#if changedList.length}
			<p class="mb-2" data-testid="open-in-components">
				It changes the components
				<span class="font-medium">{changedList.map((c) => c.name).join(', ')}</span>.
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- the path is resolve()d; only ?story= is added -->
				<a class="underline" href={componentsHref}>Open in Components</a>
			</p>
		{/if}
		{#if diffError}
			<p class="text-muted">{diffError}</p>
		{:else if !diff}
			<p class="text-muted">Loading…</p>
		{:else}
			<DiffView bind:this={diffView} diff={diff as never} ids={fileIds} />
		{/if}
	</section>

	{#if acceptShown}
		<section id="review-release" class="mt-4 rounded border border-line bg-surface p-3 text-sm">
			<h2 class="mb-2 font-medium">
				Release plan
				<span class="text-xs font-normal text-muted"
					>{approving
						? 'what the lane does once it has tested the story'
						: 'what accepting does'}</span
				>
			</h2>
			{#if preview}
				<ul class="ml-4 list-disc space-y-1">
					{#if preview.branch}
						<li>
							Rebase <code>{preview.branch}</code>, fast-forward it into main, remove its worktree.
						</li>
					{/if}
					{#if preview.pull_request && !forgeBlockers.length}
						<li data-testid="accept-pull-request">
							Its <a
								class="underline"
								href={preview.pull_request}
								target="_blank"
								rel="external noopener noreferrer">pull request</a
							> passes its required checks and reviews.
						</li>
					{/if}
					<li>Move the story to done, archive it with its tasks and narrative, and commit.</li>
					{#if preview.plan?.skipped}
						<li>
							No release: {preview.plan.skipped}.
							<UnreleasedList unreleased={preview.plan.unreleased} />
						</li>
					{:else if preview.plan?.steps?.length}
						<li>
							Tag a {preview.plan.level} release:
							{#each preview.plan.steps as s, i (s.component.name)}{i ? ', ' : ''}<span
									class="font-medium">{s.component.name}</span
								>
								{v(s.from)} → {v(s.to)}{/each}
						</li>
					{/if}
					{#if chosen.length}
						<li data-testid="accept-makes-stories">
							Then, once it is accepted, make a backlog story for each checked issue: {chosen
								.map((r) => r.id)
								.join(', ')}.
						</li>
					{/if}
					<li data-testid="accept-stays-local">
						Nothing is pushed: the accepted work stays local until it is published, from Publish on
						<a class="underline" href={resolve('/board')}>the board</a>.
					</li>
				</ul>
			{:else if previewError}
				<p class="text-muted">No plan while the preview cannot be read.</p>
			{:else if !result}
				<p class="text-muted">Working it out…</p>
			{/if}
		</section>
	{/if}

	{#if issuesShown}
		<section
			id="review-issues"
			class="mt-4 rounded border border-line bg-surface p-3 text-sm"
			data-testid="issues-section"
		>
			<h2 class="mb-2 font-medium">
				Issues
				<span class="text-xs font-normal text-muted"
					>{approving
						? `approving makes no backlog story: make one on the Issues page`
						: 'a backlog story is made for each one checked'}</span
				>
			</h2>
			{#if issuesError}
				<p class="text-muted">{issuesError}</p>
			{:else}
				<ul class="space-y-1">
					{#each issues as row (row.id)}
						<li>
							<label class="flex items-baseline gap-2">
								{#if !approving}
									<input
										type="checkbox"
										bind:checked={row.checked}
										disabled={running || !!result || !writable}
									/>
								{/if}
								<span>
									<a class="underline" href={resolve('/docs/[...path]', { path: row.doc })}
										>{row.id}</a
									>
									{row.title}
									<span class="text-xs text-muted"
										>{row.class}{row.recorded ? ', recorded by this story' : ''}</span
									>
								</span>
							</label>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}

	{#if checksShown}
		<section
			id="review-checks"
			class="mt-4 rounded border border-line bg-surface p-3 text-sm"
			data-testid="checks-section"
		>
			<h2 class="mb-2 font-medium">Checks</h2>
			{#if checksError}
				<p
					class="mb-2 rounded border border-danger bg-danger-soft p-2 text-danger"
					role="alert"
					data-testid="checks-error"
				>
					<LogText text={checksError} />
				</p>
			{/if}
			{#if checksRun?.started}
				<p
					class="flex items-center gap-1.5 {checksState === 'running'
						? 'text-info'
						: checksState === 'passed'
							? 'text-good-strong'
							: checksState === 'failed'
								? 'text-danger'
								: 'text-muted'}"
					data-testid="checks-summary"
					data-state={checksState}
				>
					{#if checksJob}<AgentDot checks={checksJob} />{/if}<span
						>{#if checksRun.running}
							running{checksRun.current ? `, at its ${checksRun.current} check` : ''}, started
							{localTime(checksRun.started)}.
						{:else}
							{checksState === 'failed' && checksRun.outcome !== 'failed'
								? `failed: ${checksRun.outcome}`
								: checksRun.outcome}, started {localTime(checksRun.started)}, ended
							{localTime(checksRun.ended ?? '')}.
						{/if}</span
					>
				</p>
				{#if checksRun.asked_by}
					<p class="text-xs text-muted" data-testid="checks-asked-by">
						Asked by {checksRun.asked_by}.
					</p>
				{/if}
				{#if checksRun.steps?.length}
					<ul class="mt-1 ml-4 list-disc">
						{#each checksRun.steps as s (s.name)}
							<li>
								{s.name}: {s.exit == null
									? checksRun.running && s.name === checksRun.current
										? 'running'
										: 'did not start'
									: s.exit === 0
										? 'ok'
										: `exit ${s.exit}`}
							</li>
						{/each}
					</ul>
				{/if}
				{#if checksRun.log}
					<!-- the run's log, read through log.read: open and followed while it runs, folded once it ended (ADR-0357 §4) -->
					{@const log = checksRun.log}
					<div class="mt-2" data-testid="checks-log">
						<LogFeed
							step={log}
							label="Its log"
							outcome={checksState}
							follow={checksRunning}
							bind:open={checksOpen}
							read={(offset) => readLog(log, offset)}
						/>
						<p class="mt-1 text-xs text-muted"><LogLink path={log} /></p>
					</div>
				{:else if checksLines.length}
					<!-- a flai that names no log: the tail checks.tail sends -->
					<pre
						class="mt-2 max-h-64 overflow-y-auto rounded bg-ground p-2 font-mono text-xs whitespace-pre-wrap"
						data-testid="checks-output">{checksLines.join('\n')}</pre>
				{/if}
			{:else if checksEnabled}
				<p class="text-muted">No checks have run yet.</p>
			{/if}

			{#if !checksEnabled}
				<div class="mt-2" data-testid="checks-off">
					<HostActionNotice
						action="checks"
						what="Turning it on lets this page run the project's checks in the story's worktree."
						onturnedon={() => void loadChecks(id)}
					/>
				</div>
			{:else if writable && inReview}
				<p class="mt-3 flex flex-wrap gap-2">
					{#if checksRun?.running}
						<button
							type="button"
							class="rounded border border-warn px-2 py-1 text-warn disabled:opacity-60"
							onclick={cancelChecks}
							disabled={checksBusy !== null}
							data-testid="checks-cancel"
							>{checksBusy === 'cancel' ? 'Cancelling…' : 'Cancel'}</button
						>
					{:else}
						<button
							type="button"
							class="rounded border border-line px-2 py-1 disabled:opacity-60"
							onclick={runChecks}
							disabled={checksBusy !== null}
							data-testid="checks-run">{checksBusy === 'run' ? 'Starting…' : 'Run checks'}</button
						>
					{/if}
				</p>
			{/if}
		</section>
	{/if}

	<ForgeStatus
		status={pullRequest}
		push={forgePush}
		actions={forgeActions}
		onrefresh={() => void loadPullRequest(id)}
		class="mt-4"
	/>

	{#if verifyShown}
		<section
			id="review-verification"
			class="mt-4 rounded border border-line bg-surface p-3 text-sm"
			data-testid="verify-section"
		>
			<h2 class="mb-2 font-medium">
				Verification
				<span class="text-xs font-normal text-muted">the last flai verify of the story</span>
			</h2>
			{#if verifyError}
				<p class="text-muted" data-testid="verify-error"><LogText text={verifyError} /></p>
			{:else if verify && !verify.reported}
				<p data-testid="verify-summary">
					<span class="font-medium text-muted">{verify.outcome}</span>.
				</p>
				{#if verify.running}
					<p class="mt-1 text-ink" data-testid="verify-running">{verify.running}</p>
				{/if}
			{:else if verify}
				<p data-testid="verify-summary">
					<span class={verify.passed ? 'font-medium text-good' : 'font-medium text-danger'}
						>{verify.outcome}</span
					>. Verified <code class="rounded bg-ground px-1 text-ink">{verify.commit}</code> against
					<code class="rounded bg-ground px-1 text-ink">{verify.base}</code> at
					{localTime(verify.ranAt)}, in {verify.duration}.
				</p>
				{#if verify.moved}
					<p class="mt-1 font-medium text-warn" data-testid="verify-moved">{verify.moved}</p>
				{/if}
				{#if verify.running}
					<p class="mt-1 text-ink" data-testid="verify-running">{verify.running}</p>
				{/if}
				<ul class="mt-2 space-y-1">
					{#each verify.rows as row, i (i)}
						{#if !row.tier}{@render verifyStep(row)}{/if}
					{/each}
				</ul>
				<VerifySuites class="mt-1" suites={verify.suites} needs={verify.needs} />
				{#if verify.notes.length}
					<details class="mt-2" data-testid="verify-notes">
						<summary class="cursor-pointer text-muted">
							{verify.notes.length}
							{verify.notes.length === 1 ? 'note' : 'notes'} from flai check outside the story; they do
							not fail it
						</summary>
						<ul class="mt-1 ml-4 list-disc font-mono text-xs">
							{#each verify.notes as n, i (i)}
								<li>
									{#if n.where}<span class="font-medium">{n.where}:</span>{/if}
									<span class="whitespace-pre-wrap">{n.message}</span>
								</li>
							{/each}
						</ul>
					</details>
				{/if}
			{/if}
		</section>
	{/if}

	<!-- The main checkout's uncommitted files in the shared set land with the acceptance (ADR-0248);
	     the list has its own section, last, so a long one leaves Accept in view (S-0967). Neither it
	     nor the files left as they are asks the designer anything. -->
	{#if committedShown}
		<section
			id="review-committed"
			class="mt-4 rounded border border-line bg-surface p-3 text-sm"
			data-testid="committed-section"
		>
			<h2 class="mb-2 font-medium">Committed with the acceptance</h2>
			<p class="text-muted">
				The main checkout's uncommitted files in the shared set (wip, design, and the shared paths,
				ADR-0248), which the acceptance commits with the story.
			</p>
			<div class="text-muted" data-testid="shared-uncommitted">
				<ul class="mt-1 ml-4 list-disc font-mono text-xs">
					{#each preview?.shared_uncommitted ?? [] as p (p)}<li>{p}</li>{/each}
				</ul>
			</div>
		</section>
	{/if}
{/snippet}

{#if error}
	<p class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		{error}
	</p>
{:else if !item}
	<p class="text-sm text-muted">Loading…</p>
{:else}
	<div class="mb-4 flex flex-wrap items-baseline gap-3">
		<h1 class="text-xl font-semibold">Review {item.id}</h1>
		<a class="underline" href={resolve('/items/[id]', { id: item.id })}>{item.title}</a>
		<span class="rounded border border-line px-2 py-0.5 text-xs">{item.status}</span>
	</div>
	{#if followError}
		<p
			class="mb-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alert"
			data-testid="follow-error"
		>
			{item.id} could not be read again: {followError}. The page shows it as it was last read.
		</p>
	{/if}

	{#if result}
		<div class="mb-4 rounded border border-good bg-good-soft p-3 text-sm text-good" role="status">
			<p class="font-medium" data-testid="accepted">
				{item.id} is accepted{result.by ? ` by ${result.by}` : ''}{result.verified
					? ` at ${result.verified.slice(0, 12)}`
					: ''}.
			</p>
			{#if result.tags?.length}<p>Released: {result.tags.join(', ')}</p>{:else}<p>
					Nothing was released.
				</p>{/if}
			<p data-testid="accept-unpublished">
				It stays local until it is published: Publish on
				<a class="underline" href={resolve('/board')}>the board</a>.
			</p>
			{#if creating}<p>Making stories for the checked issues…</p>{/if}
			{#each made as m (m.issue)}
				<p data-testid="issue-story-made">
					Made <a class="underline" href={resolve('/items/[id]', { id: m.id })}>{m.id}</a>
					{m.title} from {m.issue}, in backlog.{#if m.note}
						{m.note}{/if}
				</p>
			{/each}
		</div>
		{#if unmade.length}
			<div
				class="mb-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
				role="alert"
				data-testid="issue-story-failed"
			>
				<p class="font-medium">No story was made for these issues. flai said:</p>
				<ul class="mt-1 ml-4 list-disc">
					{#each unmade as u (u.issue)}<li>
							<span class="font-medium">{u.issue}</span>: {u.error}
						</li>{/each}
				</ul>
			</div>
		{/if}
	{:else if !inReview}
		<p class="mb-4 rounded border border-line bg-surface p-3 text-sm" role="status">
			{item.id} is {item.status}, not in review, so there is nothing to accept or send back. What
			follows is how it stands.
		</p>
	{/if}
	<!-- The story's rebase merge, open while the merger and the operator settle its conflicts (S-1028). -->
	{#if merge}
		{@const open = openBlocks(merge)}
		<p
			class="mb-4 rounded border p-3 text-sm {open
				? 'border-warn bg-warn-soft text-warn'
				: 'border-line bg-surface'}"
			role="status"
			data-testid="review-merge"
		>
			Its rebase stopped on conflicts in round {merge.merge.rebase.round}; the merger has them. {open
				? `${open} ${open === 1 ? 'block waits' : 'blocks wait'} for you.`
				: 'No block waits for you yet.'}
			<a
				class="underline"
				href={resolve('/merge/[id]', { id: item.id })}
				data-testid="review-merge-link">Open the merge page</a
			>
		</p>
	{/if}
	{#if jobAlone}
		<!-- A job a state's runs started, of a story the Acceptance section is left out for (S-0814). -->
		<section class="mb-4 text-sm" data-testid="review-state-job">{@render jobBox(item.id)}</section>
	{/if}
	{#if standing}
		{@render laneBox(standing)}
	{/if}

	<!-- What decides Accept stays above the sections (S-0461): the cards, the blockers, and the
	     buttons, with what each step of an acceptance did. -->
	{#if acceptShown}
		<section
			class="mb-4 rounded border border-line bg-surface p-3 text-sm"
			data-testid="review-accept"
		>
			<h2 class="mb-2 font-medium">Acceptance</h2>
			{#if previewError}
				<p
					class="mb-2 rounded border border-danger bg-danger-soft p-2 text-danger"
					role="alert"
					data-testid="preview-error"
				>
					{previewError}{#if preview}
						What follows is the preview as it was last read.{/if}
				</p>
			{/if}
			{#if !preview && !result}
				{#if !previewError}<p class="text-muted">Working it out…</p>{/if}
			{:else if preview}
				<!-- What the pull request holds acceptance on, by kind, under pull-request acceptance (ADR-0169). -->
				{#if forgeBlockers.length}
					<div
						class="mb-2 rounded border border-danger bg-danger-soft p-2 text-danger"
						role="alert"
						data-testid="forge-blockers"
					>
						<p class="font-medium">
							{#if preview.pull_request}The <a
									class="underline"
									href={preview.pull_request}
									target="_blank"
									rel="external noopener noreferrer">pull request</a
								>{:else}The pull request{/if} holds this acceptance:
						</p>
						<ul class="mt-1 ml-4 list-disc space-y-1">
							{#each forgeBlockers as b (b.message)}
								<li data-code={b.code}>
									<span class="flex flex-wrap items-baseline gap-2">
										<span class="font-medium">{forgeKind[b.code] ?? b.code}</span>
										{#if b.name}<span class="font-mono">{b.name}</span>{/if}
										{#if b.url}<a
												class="text-xs underline"
												href={b.url}
												target="_blank"
												rel="external noopener noreferrer"
												aria-label="{b.name ?? forgeKind[b.code] ?? b.code} {forgeLink(b.code)}"
												>{forgeLink(b.code)}</a
											>{/if}
									</span>
									<p class="text-xs">{b.message}</p>
								</li>
							{/each}
						</ul>
					</div>
				{/if}
				{#if preview.verify_running_why}
					<p class="mb-2 text-muted" data-testid="preview-verify-running">
						{preview.verify_running_why}
					</p>
				{/if}
				{#if blockers.length}
					<div
						class="mb-2 rounded border border-danger bg-danger-soft p-2 text-danger"
						role="alert"
					>
						<p class="font-medium">
							{#if approved}The lane cannot land this yet:{:else}This cannot be {approving
									? 'approved'
									: 'accepted'} from here yet:{/if}
						</p>
						<ul class="mt-1 ml-4 list-disc">
							{#each blockers as b (b)}
								<li>
									{b}
									{#each blockingThreads(b, openThreads) as t (t.id)}
										{@render threadInPlace(t)}
									{/each}
								</li>
							{/each}
						</ul>
						{#if resolveAt === 'blockers'}{@render resolveOffer(item.id)}{/if}
						{#if klusterWait}
							<p class="mt-2" data-testid="kluster-waiting">{klusterWait}</p>
						{/if}
					</div>
				{/if}
				{#if preview.approval_waits?.length && !approved}
					<div class="mb-2 text-muted" data-testid="approval-waits">
						<p class="font-medium">You can approve it now. The lane takes it once this clears:</p>
						<ul class="mt-1 ml-4 list-disc">
							{#each preview.approval_waits as w (w)}<li>{w}</li>{/each}
						</ul>
					</div>
				{/if}
				{#if preview.worktree_uncommitted?.length}
					<div class="mb-2">
						<WorktreeUncommitted
							{id}
							paths={preview.worktree_uncommitted}
							branch={preview.branch}
							disabled={running || !writable}
						/>
					</div>
				{/if}
				<!-- Only the operator accepts a branch that changes a protected path (ADR-0106) or
				     the workflow file (ADR-0301 §7): the box lists both, the workflow file first. -->
				{#if preview.operator_only}
					<div
						class="mb-2 rounded border border-warn bg-warn-soft p-2 text-warn"
						data-testid="accept-protected"
					>
						<p class="font-medium">{preview.operator_only}</p>
						<ul class="mt-1 ml-4 list-disc font-mono text-xs">
							{#each operatorOnlyPaths(preview) as p (p)}<li>{p}</li>{/each}
						</ul>
					</div>
				{/if}
				<!-- The main checkout's uncommitted files outside the shared set stay as they are
				     (ADR-0248); the shared set is its own section, Committed with the acceptance (S-0967). -->
				{#if preview.uncommitted?.length}
					<div
						class="mb-2 rounded border border-line bg-surface p-2"
						role="status"
						data-testid="left-uncommitted"
					>
						<p class="font-medium">Left as they are:</p>
						<ul class="mt-1 ml-4 list-disc font-mono text-xs">
							{#each preview.uncommitted as p (p)}<li>{p}</li>{/each}
						</ul>
						<p class="mt-1 text-muted">
							The acceptance refuses only when the story would overwrite one of them.
						</p>
					</div>
				{/if}
			{/if}

			{#if progress.length || running}
				<ol class="mt-3 space-y-1 border-t border-line pt-2" aria-live="polite">
					{#each progress as p (p.step)}
						<li><span class="text-good" aria-hidden="true">✓</span> {p.msg}</li>
					{/each}
					{#if running}<li class="text-muted">Working…</li>{/if}
				</ol>
			{/if}
			{#each warnings as w (w)}
				<p class="mt-2 rounded border border-warn bg-warn-soft p-2 text-warn">{w}</p>
			{/each}
			{#if resolveStarted || resolveJob}
				{@render jobBox(item.id)}
			{/if}
			{#if sentBack}
				<!-- A rebase that stopped (ADR-0248): the story is its agent's again, and the thread names the paths. -->
				<div
					class="mt-3 rounded border border-line bg-surface p-2"
					role="status"
					data-testid="accept-sent-back"
				>
					<p class="font-medium">Sent back to in-progress</p>
					<p class="mt-1">{sentBack.reason}</p>
					{#if sentBack.conflicts.length}
						<p class="mt-1 text-muted">
							The rebase of {sentBack.branch ?? `story/${item.id}`} stopped on:
						</p>
						<ul class="mt-1 ml-4 list-disc font-mono text-xs">
							{#each sentBack.conflicts as p (p)}<li>{p}</li>{/each}
						</ul>
					{/if}
					{#if sentBack.blockers.length}
						<p class="mt-1 text-muted">Its agent resolves:</p>
						<ul class="mt-1 ml-4 list-disc" data-testid="sent-back-blockers">
							{#each sentBack.blockers as b (b)}<li>{b}</li>{/each}
						</ul>
					{/if}
					{#if sentBack.thread}
						<p class="mt-1">
							<!-- eslint-disable svelte/no-navigation-without-resolve -- the page is resolve()d; the rule does not follow the thread added to it -->
							<a
								class="font-mono underline"
								href={resolve('/threads') + `?thread=${encodeURIComponent(sentBack.thread)}`}
								>{sentBack.thread}</a
							>
							<!-- eslint-enable svelte/no-navigation-without-resolve -->
							names them for the story's agent, which resolves them and moves {item.id} to review again.
						</p>
					{/if}
				</div>
			{:else if failure && findings.length}
				<AcceptFindings
					id={item.id}
					status={item.status}
					{findings}
					{saved}
					onsaved={fileSaved}
					refusal={acceptRefused?.refusal}
					onEnded={refusalEnded}
				/>
			{:else if failure}
				<div class="mt-3 rounded border border-danger bg-danger-soft p-2 text-danger" role="alert">
					<p class="font-medium">
						Not {approving ? 'approved' : 'accepted'}. {item.id} is {item.status}. flai said:
					</p>
					<pre class="mt-1 font-mono text-xs whitespace-pre-wrap">{@render linked(refusal)}</pre>
					{#if acceptRefused?.reload}
						<button
							type="button"
							class="mt-2 rounded border border-line-strong bg-surface px-2 py-0.5 text-ink"
							data-testid="accept-reload"
							onclick={() => void load(id)}>Reload</button
						>
					{/if}
					{#if resolveAt === 'failure'}{@render resolveOffer(item.id)}{/if}
				</div>
				{#if resolvesRefusal}
					<div class="mt-2" data-testid="accept-refusal">
						<Refusal refusal={resolvesRefusal} onEnded={refusalEnded} />
					</div>
				{/if}
			{/if}

			{#if writable && inReview && !result}
				<div class="mt-3 flex flex-wrap gap-2">
					{#if !approved}
						<button
							type="button"
							class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
							disabled={!canAccept}
							data-testid="accept-button"
							onclick={accept}>{acceptLabel(chosen.length, running, approving)}</button
						>
					{/if}
					<button
						type="button"
						class="rounded border border-line-strong px-3 py-1"
						disabled={running || !backTo}
						onclick={() => (sendingBack = !sendingBack)}>Send back</button
					>
					{#if queueButton}
						<button
							type="button"
							class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
							disabled={running || queueBusy}
							data-testid="queue-button"
							onclick={() => queueWrite(approving || enqueuedAs ? 'DELETE' : 'POST')}
							>{approving ? 'Withdraw approval' : enqueuedAs ? 'Dequeue' : 'Enqueue'}</button
						>
					{/if}
				</div>
				{#if queueOffered && enqueuedAs && !lane}
					<p class="mt-2 text-xs text-muted" data-testid="queue-enqueued">
						In the merge queue, enqueued by {enqueuedAs.by} at {localTime(enqueuedAs.at)}.
					</p>
				{/if}
				{#if queueRefusal}
					<div
						class="mt-2 rounded border border-danger bg-danger-soft p-2 text-danger"
						role="alert"
						data-testid="queue-refusal"
					>
						<p class="font-medium">The merge queue is unchanged. flai said:</p>
						<p data-testid="queue-refusal-text">{queueRefusal.text}</p>
						{#if queueRefusal.reasons.length}
							<ul class="mt-1 ml-4 list-disc">
								{#each queueRefusal.reasons as r, i (i)}
									<li data-testid="queue-refusal-reason" data-kind={r.kind}>
										<span class="font-mono">{r.kind}</span>: {r.text}
									</li>
								{/each}
							</ul>
						{/if}
						{#if resolveAt === 'queue'}{@render resolveOffer(item.id)}{/if}
					</div>
				{/if}
				{#if sendingBack}
					<div class="mt-2">
						<label class="block text-xs text-muted" for="send-back-reason"
							>Why it goes back to {backToTitle} (recorded in the story's notes)</label
						>
						<textarea
							id="send-back-reason"
							class="mt-1 h-20 w-full rounded border border-line bg-ground p-2"
							bind:value={reason}></textarea>
						<button
							type="button"
							class="mt-1 rounded border border-line-strong px-3 py-1 disabled:opacity-50"
							disabled={!reason.trim()}
							onclick={sendBack}>Send back to {backToTitle}</button
						>
					</div>
				{/if}
			{:else if !writable && inReview}
				<p class="mt-3 text-xs text-muted">Read-only: flai is not available to this dashboard.</p>
			{/if}
		</section>
	{/if}

	<!-- A file's entry opens its panel before the sidebar scrolls to it (openChosenFile). -->
	<div class="min-w-0" onclickcapture={openChosenFile}>
		<PageSidebar label="Review sections" entries={sidebarEntries}>
			{@render sections(item)}
		</PageSidebar>
	</div>
{/if}
