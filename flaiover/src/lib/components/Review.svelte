<script lang="ts">
	// Review of one story (S-0041): what was asked, what the agent says, what
	// is being discussed, what changed, and what accepting will do; then accept
	// as the designer with each step shown, or send back with a reason.
	import UnreleasedList from './UnreleasedList.svelte';
	import WorktreeUncommitted, { otherBlockers } from './WorktreeUncommitted.svelte';
	import AcceptFindings, { findingsOf, unsavedFiles, type Finding } from './AcceptFindings.svelte';
	import { api } from '$lib/api';
	import type { Flow } from '$lib/lanes';
	import { isUnderway, isWaiting, sendBackMove, stateTitle } from '$lib/workflow';
	import { resolve } from '$app/paths';
	import {
		acceptHolds,
		criteriaOf,
		jobElapsed,
		jobView,
		keptStill,
		klusterView,
		klusterWaiting,
		patchLines,
		readKept,
		readNdjson,
		resolveClears,
		sectionOf,
		verifyView,
		writeKept,
		type KeepStore,
		type KeptRemoval,
		type KlusterRunView,
		type KlusterView,
		type PatchKind,
		type CloseoutProgress,
		type JobEndKind,
		type ResolveJob,
		type ResolveStarted,
		type ResolveStatus,
		type VerifyStatus,
		type VerifyView
	} from '$lib/review';
	import LogFeed, { type LogPart } from './LogFeed.svelte';
	import type { LogRead } from '$lib/logs';
	import { acceptLabel, issueRows, type Issue, type IssueRow } from '$lib/issues';
	import DiffView from '$lib/components/DiffView.svelte';
	import PageSidebar from '$lib/components/PageSidebar.svelte';
	import { hashId, type SidebarEntry } from '$lib/pagesidebar.svelte';
	import Threads from '$lib/components/Threads.svelte';
	import ForgeStatus, { type PullRequestStatus } from '$lib/components/ForgeStatus.svelte';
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
	import { tick } from 'svelte';

	type Item = {
		id: string;
		type: string;
		title: string;
		status: string;
		body: string;
		path: string;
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
		/** The sentence saying so, present exactly when protected is. */
		operator_only?: string;
		/** Paths the branch undoes of main's change: each blocks until restored or kept (ADR-0155). */
		undoes_main?: Undone[];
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
		plan?: {
			level: string;
			commits: string[];
			steps: Step[] | null;
			skipped?: string;
			unreleased?: { component: string; files: string[] }[];
		} | null;
	};
	/** A path the branch undoes of main's change, as flai's preview and refusal give it (ADR-0155). */
	type Undone = { path: string; lines: string[]; old_base: string };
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
	type CheckStep = {
		name: string;
		command?: string;
		started?: string;
		ended?: string;
		exit?: number | null;
	};
	type ChecksRun = {
		story?: string;
		running?: boolean;
		current?: string;
		steps?: CheckStep[];
		outcome?: string;
		started?: string;
		ended?: string;
	};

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
	// last said of the job, read again every RESOLVE_EVERY until it ends; on load, a Rebase and
	// resolve or a state job (S-0814) of the story running is followed as one the page started.
	// now is the clock its time counts up on. resolveToken stops a loop from another story's load,
	// or from a page gone.
	let resolveStarted = $state<ResolveStarted | null>(null);
	let resolveJob = $state<ResolveJob | null>(null);
	let resolveFollowError = $state<string | null>(null);
	let resolveOpen = $state(true);
	let now = $state(Date.now());
	let resolveToken = 0;
	const RESOLVE_EVERY = 2000;

	// Paths the branch undoes of main's change (S-0388, ADR-0155): a card each, from the preview or
	// a refusal. Each is restored, and drops out when the preview runs again; or kept with a reason,
	// by path, which Accept passes as keep_removals; or the story goes back naming them. keeping
	// holds the reason typed so far on a card whose Keep is open. A kept removal is held in the
	// browser's storage for the undone record it was kept for, so a reload keeps it until that
	// record changes (S-0866); keptStored is false when the browser would not hold it.
	let undone = $state<Undone[]>([]);
	let kept = $state<Record<string, KeptRemoval>>({});
	let keptStored = $state(true);
	let keeping = $state<Record<string, string>>({});
	let restoring = $state<string | null>(null);
	let undoneErrors = $state<Record<string, string>>({});
	let sendingUndone = $state(false);
	let undoneError = $state<string | null>(null);

	// Issues (S-0198): the open issues no open story links, the story's own
	// first and checked. Accepting makes a backlog story for each checked one,
	// once the acceptance has succeeded.
	let issues = $state<IssueRow[]>([]);
	let issuesError = $state<string | null>(null);
	let creating = $state(false);
	let made = $state<{ issue: string; id: string; title: string; note?: string }[]>([]);
	let unmade = $state<{ issue: string; error: string }[]>([]);

	// Checks (S-0082): the operator's named commands, run in the story's
	// worktree, gated on the checks host action. checksEnabled comes from
	// project.info's host_actions, asked afresh each load; checksRun is the
	// last known state, kept live by watchChecks while a run is active. watchToken guards against a stale loop from a previous
	// story still running after id changes.
	let checksEnabled = $state(false);
	let checksRun = $state<ChecksRun | null>(null);
	let checksLines = $state<string[]>([]);
	let checksBusy = $state<'run' | 'cancel' | null>(null);
	let checksError = $state<string | null>(null);
	let tailOffset = 0;
	let watchToken = 0;

	// Verification (S-0270): the last flai verify stored for the story, read
	// through verify.status; null when there is none or no flai is connected,
	// and then the section is left out. Nothing here runs it.
	let verify = $state<VerifyView | null>(null);
	let verifyError = $state<string | null>(null);
	// The story's kluster namespace (S-0662): its last deploy and checks run against the head, as
	// verify.status reads them on the host with the report; null when none applies, and then the
	// criteria show nothing of it.
	let kluster = $state<KlusterView | null>(null);

	// The pull request (S-0394): the story's, its required checks and its reviews, as flai serve
	// last read them from the forge; null when it has none or it cannot be read, and then the
	// section is left out.
	let pullRequest = $state<PullRequestStatus | null>(null);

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

	function sleep(ms: number): Promise<void> {
		return new Promise((r) => setTimeout(r, ms));
	}

	const v = (x: Version) => (typeof x === 'string' ? x : `${x.Major}.${x.Minor}.${x.Patch}`);
	const criteria = $derived(item ? criteriaOf(item.body) : []);
	const ticked = $derived(criteria.filter((c) => c.checked).length);
	const inReview = $derived(isWaiting(flow, item?.status));
	// Where the send-back moves the story; none when the workflow offers a person no such move.
	const backTo = $derived(item ? sendBackMove(flow, item.status, item.type)?.to : undefined);
	const backToTitle = $derived(stateTitle(flow, backTo));
	const chosen = $derived(issues.filter((r) => r.checked));
	// Another refusal's text, each file it names opening the editor on the story's branch.
	const refusal = $derived(failure ? linkSegments(failure, { story: id }) : []);
	const unsaved = $derived(unsavedFiles(findings, saved));
	// an undone path neither kept nor yet restored holds Accept; its blocker is left to the card
	const unresolved = $derived(undone.filter((u) => !kept[u.path]));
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
		'sent-back': 'text-danger',
		'not-sent-back': 'text-danger',
		'left-review': 'text-warn',
		interrupted: 'text-warn',
		'closed-out': ''
	};
	// What holds Accept, in words, for a kept removal's card to name (S-0866); Accept is on when none.
	const holds = $derived(
		acceptHolds({
			story: id,
			writable,
			inReview,
			accepting: running,
			jobRunning: resolveRunning,
			accepted: !!result,
			previewed: !!preview,
			blockers,
			forge: forgeBlockers.map((b) => b.message),
			worktreeUncommitted: preview?.worktree_uncommitted ?? [],
			unresolved: unresolved.map((u) => u.path),
			unsaved,
			criteria
		})
	);
	const canAccept = $derived(!holds.length);
	// Rebase and resolve is offered once, beside the first of what holds the acceptance: the
	// blockers, then a refused acceptance's text, then the merge queue's refusal. Beside the
	// blockers only when flai's preview says a rebase and close-out clears one of them (I-0438): an
	// undone path, an unticked criterion, or a namespace not yet checked waits on no rebase.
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
	const undoneActive = $derived(
		writable && inReview && !!backTo && !result && !running && !restoring && !sendingUndone
	);

	// a line of the branch's change, as DiffView colours it
	const patchLine: Record<PatchKind, string> = {
		add: 'bg-good-soft text-good',
		del: 'bg-danger-soft text-danger',
		hunk: 'text-muted',
		context: '',
		note: 'text-muted'
	};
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
	const branchFile = (path: string) =>
		((diff?.files ?? []) as DiffFile[]).find((f) => f.path === path);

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
			verifyShown && { id: 'review-verification', label: 'Verification', mode: 'scroll' }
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

	function undoneOf(data: unknown): Undone[] {
		const list = (data as { undoes_main?: unknown } | undefined)?.undoes_main;
		return Array.isArray(list) ? (list as Undone[]) : [];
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
		error = diffError = previewError = failure = null;
		item = null;
		narrative = diff = preview = result = null;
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
		kluster = null;
		pullRequest = null;
		catalogue = null;
		undone = [];
		kept = {};
		keptStored = true;
		keeping = {};
		undoneErrors = {};
		undoneError = null;
		queueEnabled = false;
		queueState = null;
		queueRefusal = null;
		// The board is read beside the item: what loads next depends on the item's state's kind.
		type Board = Partial<Flow> & { writable?: boolean };
		const board: Promise<Board> = api('/api/board')
			.then(async (r) => (r.ok ? await r.json() : {}))
			.catch(() => ({}));
		try {
			item = (await get<{ item: Item }>(`/api/items/${target}`)).item;
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
			return;
		}
		const b = await board;
		writable = b.writable === true;
		flow = { lanes: b.lanes ?? [], transitions: b.transitions ?? [] };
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
		}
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

	// The browser's localStorage, or null where it is missing or refuses to be reached.
	function keepStore(): KeepStore | null {
		try {
			return globalThis.localStorage ?? null;
		} catch {
			// a browser that blocks storage: the page holds kept removals until it is reloaded
			return null;
		}
	}

	function storeKept() {
		keptStored = writeKept(keepStore(), id, kept);
	}

	// The preview's undone paths are the cards: a path restored since drops out (S-0388). A removal
	// kept here or in the browser's storage stays kept while its path's undone record is the same,
	// and is dropped from both once it changes (S-0866).
	async function loadPreview(target: string) {
		try {
			const p = await get<Preview>(`/api/items/${target}/acceptance`);
			if (target !== id) return;
			preview = p;
			undone = p.undoes_main ?? [];
			kept = keptStill({ ...readKept(keepStore(), target), ...kept }, undone);
			storeKept();
		} catch (e) {
			if (target === id) previewError = e instanceof Error ? e.message : String(e);
		}
	}

	// flai's stream.restore commits main's version of the path onto the branch; the preview and the
	// diff are read again, so its card clears and the branch's changes are as they now are.
	async function restore(path: string) {
		restoring = path;
		delete undoneErrors[path];
		try {
			const r = await api(`/api/items/${id}/restore`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ path })
			});
			const data = await r.json().catch(() => ({}));
			if (!r.ok) {
				undoneErrors[path] = data.error ?? r.statusText;
				return;
			}
			await Promise.all([loadPreview(id), loadDiff(id)]);
		} catch (e) {
			undoneErrors[path] = e instanceof Error ? e.message : String(e);
		} finally {
			restoring = null;
		}
	}

	function keep(path: string) {
		const why = keeping[path]?.trim();
		const u = undone.find((x) => x.path === path);
		if (!why || !u) return;
		kept[path] = { old_base: u.old_base, lines: [...u.lines], reason: why };
		delete keeping[path];
		storeKept();
	}

	function unkeep(path: string) {
		delete kept[path];
		storeKept();
	}

	// Two calls in order: a thread on the story naming the paths, for its agent; then the move back,
	// its reason naming them too. The page is loaded again as a send-back does.
	async function sendBackUndone() {
		if (!backTo) return;
		const to = backTo;
		const paths = undone.map((u) => u.path).join(', ');
		const branch = preview?.branch ?? `story/${id}`;
		sendingUndone = true;
		undoneError = null;
		try {
			const t = await api('/api/threads', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({
					on: id,
					title: `${branch} undoes main's change to ${paths}`,
					text: `${branch} removes lines main added since the branch left it, in ${paths}. Restore main's version with flai stream restore ${id} --path <path>, or redo the change, then move ${id} to review again (ADR-0155).`
				})
			});
			if (!t.ok) {
				const data = await t.json().catch(() => ({}));
				undoneError = `No thread was opened, and ${id} stays in review: ${data.error ?? t.statusText}`;
				return;
			}
			const m = await api(`/api/items/${id}/move`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({
					to,
					reason: `${branch} undoes main's change to ${paths}: restore main's version or redo the change (ADR-0155)`
				})
			});
			if (!m.ok) {
				const data = await m.json().catch(() => ({}));
				undoneError = `The thread is open, but ${id} was not moved back: ${data.error ?? m.statusText}`;
				return;
			}
			await load(id);
		} catch (e) {
			undoneError = e instanceof Error ? e.message : String(e);
		} finally {
			sendingUndone = false;
		}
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
			const evidence = report && 'kluster' in report ? report.kluster : undefined;
			kluster = klusterView(evidence, resolve('/ops/deployments'));
		} catch (e) {
			if (target === id) verifyError = e instanceof Error ? e.message : String(e);
		}
	}

	// A Rebase and resolve, or a job a state's runs started (S-0814), of the story running as the
	// page loads, or when flai serve refuses a Rebase and resolve beside it (I-0438), is followed;
	// a state job for the story's state that ended is shown with its log closed, to say how it
	// ended. Anything else, a close-out among them, or a read that fails, shows nothing.
	async function loadResolve(target: string, token: number) {
		try {
			const { job: last } = await get<ResolveStatus>(`/api/items/${target}/resolve`);
			if (token !== resolveToken || !last) return;
			const followed = last.running && (last.kind === 'resolve' || last.kind === 'state');
			const endedHere = !last.running && last.kind === 'state' && last.state === item?.status;
			if (!followed && !endedHere) return;
			resolveJob = last;
			resolveOpen = last.running;
			now = Date.now();
			if (followed) void followResolve(target, token, last.id);
		} catch {
			// an older flai or none connected: the page has no job to follow
		}
	}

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

	async function resolveEnded(target: string) {
		const fresh = await get<{ item: Item }>(`/api/items/${target}`).catch(() => null);
		if (target !== id) return;
		if (fresh) item = fresh.item;
		resolveError = null;
		if (inReview) void loadPreview(target);
		void loadVerify(target);
	}

	// The job's log, read as LogViewer reads one: GET /api/log, flai's log.read.
	async function readResolveLog(offset: number): Promise<LogPart> {
		const r = await api(`/api/log?path=${encodeURIComponent(resolveLog)}&offset=${offset}`);
		const body = await r.json().catch(() => ({}));
		if (!r.ok)
			throw new Error(body.error || r.statusText || `the log could not be read (${r.status})`);
		return body as LogRead;
	}

	async function loadPullRequest(target: string) {
		try {
			const data = await get<{ pull_request?: PullRequestStatus | null }>(
				`/api/items/${target}/forge`
			);
			if (target === id) pullRequest = data.pull_request ?? null;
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
	// a job followed is let go when the page goes
	$effect(() => () => {
		resolveToken++;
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
				checksEnabled = data.checks_enabled === true;
				checksRun = data as ChecksRun;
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

	// Drives the live output while a run is active: checks.status for the
	// summary (which check, pass/fail so far), checks.tail in a loop for
	// the output — each call returns once it has new content or its own
	// wait elapses, then the client calls again with the returned offset
	// (review.ts's readNdjson reads the same NDJSON shape accept already
	// uses). Stops itself once running is false.
	async function watchChecks(target: string, token: number) {
		while (token === watchToken) {
			await refreshChecksStatus(target, token);
			if (token !== watchToken || !checksRun?.running) return;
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
		void watchChecks(target, token);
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
		running = true;
		failure = null;
		findings = [];
		saved = [];
		sentBack = null;
		progress = [];
		warnings = [];
		const keeps = undone
			.filter((u) => kept[u.path])
			.map((u) => ({ path: u.path, reason: kept[u.path].reason }));
		try {
			const r = await api(`/api/items/${id}/accept`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ keep_removals: keeps.length ? keeps : undefined })
			});
			if (!r.ok) {
				failure = (await r.json().catch(() => ({}))).error ?? r.statusText;
				return;
			}
			await readNdjson(r, (l) => {
				if (l.event === 'progress')
					progress = [...progress, { step: String(l.step), msg: String(l.msg) }];
				else if (l.event === 'warning') warnings = [...warnings, String(l.msg)];
				else if (l.event === 'done') result = (l.result ?? {}) as typeof result;
				else if (l.event === 'error') {
					// a rebase that stopped sent the story back to its agent (ADR-0248)
					sentBack = sentBackOf(l.data, String(l.error));
					if (sentBack) return;
					failure = String(l.error);
					findings = findingsOf(l.data);
					// a path only the acceptance's own rebase found joins the cards (S-0388)
					const refused = undoneOf(l.data).filter((u) => !undone.some((x) => x.path === u.path));
					if (refused.length) undone = [...undone, ...refused];
				}
			});
			if (!result && !failure && !sentBack) failure = 'the acceptance ended without a result';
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
		// the keeps went with the acceptance: the browser holds them no longer
		if (result) writeKept(keepStore(), id, {});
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

<!-- Rebase and resolve (ADR-0302), beside what holds the acceptance. -->
{#snippet resolveOffer(storyId: string)}
	<div class="mt-2" data-testid="resolve-offer">
		<button
			type="button"
			class="rounded border border-line-strong bg-surface px-2 py-0.5 text-ink disabled:opacity-50"
			data-testid="resolve"
			disabled={resolving || running}
			onclick={resolveBlockers}>{resolving ? 'Asking flai serve…' : 'Rebase and resolve'}</button
		>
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
						{#if resolveView.state}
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

<!-- A deploy or checks run of the story's namespace (S-0662); a checks log links the Checks section only while the page shows it. -->
{#snippet klusterRun(run: KlusterRunView)}
	<li data-testid="kluster-run">
		<span class="flex flex-wrap items-baseline gap-2">
			<span class="font-medium">{run.label}</span>
			<code class="rounded bg-ground px-1 text-ink">{run.commit}</code>
			<span
				class={run.tone === 'passed'
					? 'text-good'
					: run.tone === 'failed'
						? 'font-medium text-danger'
						: 'text-muted'}>{run.outcome}</span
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
				<span class="text-xs font-normal text-muted">{ticked} of {criteria.length} checked</span>
			</h2>
			{#if criteria.length}
				<ul class="space-y-1">
					{#each criteria as c (c.text)}
						<li class="flex gap-2">
							<span aria-hidden="true" class={c.checked ? 'text-good' : 'text-danger'}
								>{c.checked ? '☑' : '☐'}</span
							>
							<span class:text-muted={c.checked}
								><span class="sr-only">{c.checked ? 'checked: ' : 'not checked: '}</span
								>{c.text}</span
							>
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
		<Threads on={item.id} {writable} />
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
				<span class="text-xs font-normal text-muted">what accepting does</span>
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
						the board or with <code>flai release --pending</code> on the host.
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
					>a backlog story is made for each one checked</span
				>
			</h2>
			{#if issuesError}
				<p class="text-muted">{issuesError}</p>
			{:else}
				<ul class="space-y-1">
					{#each issues as row (row.id)}
						<li>
							<label class="flex items-baseline gap-2">
								<input
									type="checkbox"
									bind:checked={row.checked}
									disabled={running || !!result || !writable}
								/>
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
				<p data-testid="checks-summary">
					{#if checksRun.running}
						Running {checksRun.current}, started {localTime(checksRun.started)}.
					{:else}
						{checksRun.outcome}, started {localTime(checksRun.started)}, ended
						{localTime(checksRun.ended ?? '')}.
					{/if}
				</p>
				{#if checksRun.steps?.length}
					<ul class="mt-1 ml-4 list-disc">
						{#each checksRun.steps as s (s.name)}
							<li>
								{s.name}: {s.exit == null
									? 'did not start'
									: s.exit === 0
										? 'ok'
										: `exit ${s.exit}`}
							</li>
						{/each}
					</ul>
				{/if}
				{#if checksLines.length}
					<pre
						class="mt-2 max-h-64 overflow-y-auto rounded bg-ground p-2 font-mono text-xs whitespace-pre-wrap"
						data-testid="checks-output">{checksLines.join('\n')}</pre>
				{/if}
			{:else if checksEnabled}
				<p class="text-muted">No checks have run yet.</p>
			{/if}

			{#if !checksEnabled}
				<p class="mt-2 text-muted">
					Off: the operator turns this on in a shell on the host with
					<code class="rounded bg-ground px-1 text-ink">flai serve enable checks</code>.
				</p>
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

	<ForgeStatus status={pullRequest} class="mt-4" />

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
				It stays local until it is published: Publish on the board, or
				<code class="rounded bg-surface px-1 text-ink">flai release --pending</code> on the host.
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
	{#if jobAlone}
		<!-- A job a state's runs started, of a story the Acceptance section is left out for (S-0814). -->
		<section class="mb-4 text-sm" data-testid="review-state-job">{@render jobBox(item.id)}</section>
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
				<p class="rounded border border-danger bg-danger-soft p-2 text-danger" role="alert">
					{previewError}
				</p>
			{:else if !preview && !result}
				<p class="text-muted">Working it out…</p>
			{:else if preview}
				<!-- Each path the branch undoes of main's change, to restore or keep (S-0388, ADR-0155). -->
				{#each undone as u (u.path)}
					{@const file = branchFile(u.path)}
					<div
						class="mb-2 rounded border p-2 {kept[u.path]
							? 'border-warn bg-warn-soft'
							: 'border-danger bg-danger-soft'}"
						role="group"
						aria-label="The branch undoes main's change to {u.path}"
						data-testid="undoes-main"
					>
						<p class="font-medium {kept[u.path] ? 'text-warn' : 'text-danger'}">
							<code>{preview.branch ?? `story/${item.id}`}</code> undoes main's change to
							<span class="font-mono">{u.path}</span>: it removes {u.lines.length === 1
								? '1 line'
								: `${u.lines.length} lines`} main added since the branch left it at
							<code>{u.old_base.slice(0, 12)}</code>.
						</p>
						<div class="mt-2 grid grid-cols-1 gap-2 md:grid-cols-2">
							<div class="min-w-0">
								<h3 class="text-xs text-muted">Main's lines the branch removes</h3>
								<pre
									class="mt-1 overflow-x-auto rounded bg-ground p-1 font-mono text-xs leading-snug text-danger"
									data-testid="undoes-main-lines">{u.lines.join('\n')}</pre>
							</div>
							<div class="min-w-0" data-testid="undoes-main-branch">
								<h3 class="text-xs text-muted">The branch's change to it</h3>
								{#if diffError}
									<p class="mt-1 text-muted">{diffError}</p>
								{:else if !diff}
									<p class="mt-1 text-muted">Loading…</p>
								{:else if !file}
									<p class="mt-1">The branch's version of this path is not in its diff.</p>
								{:else if !file.patch}
									<p class="mt-1 text-muted">
										{file.binary
											? 'Binary file, no hunks.'
											: file.truncated
												? 'Left out for size.'
												: 'No textual changes.'}
									</p>
								{:else}
									<div
										class="mt-1 overflow-x-auto rounded bg-ground p-1 font-mono text-xs leading-snug"
									>
										<div class="w-max min-w-full">
											{#each patchLines(file.patch) as l, n (n)}
												<div class="flex {patchLine[l.kind]}" data-line={l.kind}>
													<span class="w-5 shrink-0 text-center select-none">{l.sign}</span><span
														class="pr-2 whitespace-pre">{l.text || ' '}</span
													>
												</div>
											{/each}
										</div>
									</div>
								{/if}
							</div>
						</div>
						{#if kept[u.path]}
							<p class="mt-2" data-testid="undoes-main-kept">
								Kept: {kept[u.path].reason}
								{#if undoneActive}<button
										type="button"
										class="ml-2 rounded border border-line-strong bg-surface px-2 py-0.5 text-ink"
										onclick={() => unkeep(u.path)}>Undo</button
									>{/if}
							</p>
							<!-- The keep is sent with Accept alone (S-0866): say so, and what still holds Accept. -->
							<div class="mt-1 text-xs" data-testid="undoes-main-kept-held">
								{#if result}
									<p>Sent with the acceptance of {item.id}.</p>
								{:else if running}
									<p>Sent with the acceptance now running.</p>
								{:else if holds.length}
									<p>
										Not sent yet: the keep is sent when {item.id} is accepted, and Accept is held by:
									</p>
									<ul class="mt-1 ml-4 list-disc" data-testid="undoes-main-kept-holds">
										{#each holds as h (h)}<li>{h}</li>{/each}
									</ul>
								{:else}
									<p data-testid="undoes-main-kept-ready">
										Not sent yet: the keep is sent when {item.id} is accepted, and Accept is ready.
									</p>
								{/if}
								{#if !keptStored}
									<p class="mt-1 text-muted" data-testid="undoes-main-kept-unstored">
										This browser would not store the reason, so reloading the page drops it.
									</p>
								{/if}
							</div>
						{:else if keeping[u.path] !== undefined}
							<div class="mt-2">
								<label class="block text-xs text-muted" for="keep-{u.path}"
									>Why the removal is kept (recorded in the story's notes)</label
								>
								<input
									id="keep-{u.path}"
									type="text"
									class="mt-1 w-full rounded border border-line bg-ground p-1"
									bind:value={keeping[u.path]}
								/>
								<button
									type="button"
									class="mt-1 rounded border border-line-strong bg-surface px-2 py-0.5 text-ink disabled:opacity-50"
									disabled={!keeping[u.path].trim() || !undoneActive}
									onclick={() => keep(u.path)}>Keep the removal</button
								>
								<button
									type="button"
									class="mt-1 rounded border border-line bg-surface px-2 py-0.5 text-ink"
									onclick={() => delete keeping[u.path]}>Cancel</button
								>
							</div>
						{:else if writable && inReview && !result}
							<p class="mt-2 flex flex-wrap gap-2">
								<button
									type="button"
									class="rounded border border-line-strong bg-surface px-2 py-0.5 text-ink disabled:opacity-50"
									disabled={!undoneActive}
									onclick={() => restore(u.path)}
									>{restoring === u.path ? 'Restoring…' : "Restore main's version"}</button
								>
								<button
									type="button"
									class="rounded border border-line-strong bg-surface px-2 py-0.5 text-ink disabled:opacity-50"
									disabled={!undoneActive}
									onclick={() => (keeping[u.path] = '')}>Keep</button
								>
								<button
									type="button"
									class="rounded border border-line-strong bg-surface px-2 py-0.5 text-ink disabled:opacity-50"
									disabled={!undoneActive}
									onclick={sendBackUndone}
									>{sendingUndone ? 'Sending back…' : 'Send back, naming the undone paths'}</button
								>
							</p>
						{/if}
						{#if undoneErrors[u.path]}
							<p class="mt-2 text-danger" role="alert">
								{u.path} was not restored. flai said: {undoneErrors[u.path]}
							</p>
						{/if}
					</div>
				{/each}
				{#if undone.length && writable && inReview && !result}
					<div class="mb-2">
						{#if unresolved.length}
							<p class="text-xs text-muted">
								Accept is on once each of these is restored or kept; or send {item.id} back for its agent
								to put right.
							</p>
						{/if}
						{#if undoneError}<p class="mt-1 text-danger" role="alert">{undoneError}</p>{/if}
					</div>
				{/if}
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
						<p class="font-medium">This cannot be accepted from here yet:</p>
						<ul class="mt-1 ml-4 list-disc">
							{#each blockers as b (b)}<li>{b}</li>{/each}
						</ul>
						{#if resolveAt === 'blockers'}{@render resolveOffer(item.id)}{/if}
						{#if klusterWait}
							<p class="mt-2" data-testid="kluster-waiting">{klusterWait}</p>
						{/if}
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
				{#if preview.protected?.length}
					<div
						class="mb-2 rounded border border-warn bg-warn-soft p-2 text-warn"
						data-testid="accept-protected"
					>
						<p class="font-medium">{preview.operator_only}</p>
						<ul class="mt-1 ml-4 list-disc font-mono text-xs">
							{#each preview.protected as p (p)}<li>{p}</li>{/each}
						</ul>
					</div>
				{/if}
				<!-- The main checkout's uncommitted files (ADR-0248): the shared set lands with the
				     acceptance, the rest stay as they are; neither asks the designer anything. -->
				{#if preview.shared_uncommitted?.length}
					<div class="mb-2 text-muted" data-testid="shared-uncommitted">
						<p>Committed with the acceptance:</p>
						<ul class="mt-1 ml-4 list-disc font-mono text-xs">
							{#each preview.shared_uncommitted as p (p)}<li>{p}</li>{/each}
						</ul>
					</div>
				{/if}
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
				<AcceptFindings id={item.id} status={item.status} {findings} {saved} onsaved={fileSaved} />
			{:else if failure}
				<div class="mt-3 rounded border border-danger bg-danger-soft p-2 text-danger" role="alert">
					<p class="font-medium">Not accepted. {item.id} is {item.status}. flai said:</p>
					<pre class="mt-1 font-mono text-xs whitespace-pre-wrap">{@render linked(refusal)}</pre>
					{#if resolveAt === 'failure'}{@render resolveOffer(item.id)}{/if}
				</div>
			{/if}

			{#if writable && inReview && !result}
				<div class="mt-3 flex flex-wrap gap-2">
					<button
						type="button"
						class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
						disabled={!canAccept}
						onclick={accept}>{acceptLabel(chosen.length, running)}</button
					>
					<button
						type="button"
						class="rounded border border-line-strong px-3 py-1"
						disabled={running || !backTo}
						onclick={() => (sendingBack = !sendingBack)}>Send back</button
					>
					{#if queueOffered}
						<button
							type="button"
							class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
							disabled={running || queueBusy}
							data-testid="queue-button"
							onclick={() => queueWrite(enqueuedAs ? 'DELETE' : 'POST')}
							>{enqueuedAs ? 'Dequeue' : 'Enqueue'}</button
						>
					{/if}
				</div>
				{#if queueOffered && enqueuedAs}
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
