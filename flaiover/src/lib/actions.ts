// Actions a message carries (ADR-0402): a step the operator is told to take, as a host API write the
// dashboard draws as a button, and how its run is followed to its outcome. flai serves an action as
// hostapi.ServedAction (flai/internal/actions and flai/internal/hostapi): a method, its params, a
// label, a follow of § 5's vocabulary, an optional confirm, and the host action it needs with
// whether it is on. run() posts the action to /api/actions with a request ID and follows the run by
// the read and the event its kind names, as the page that shows the run reads it: an event asks
// for a read at once, and a poll reads on a timer, slower where an event can ask sooner.

import { shellStepOf, type ShellStep } from '$lib/shellstep';
import { resolve } from '$app/paths';
import { api } from '$lib/api';
import { debounced, listen, onReconnect, type Listener } from '$lib/events';
import { jobView, laneStanding, type LaneView, type ResolveStatus } from '$lib/review';
import type { ImageJob, ImagesState } from '$lib/images';
import type { HostAgent } from '$lib/activity';
import type { ChecksStatus } from '$lib/components/DeploymentRow.svelte';
import type { MergeQueueState } from '$lib/components/MergeQueue.svelte';
import type { KlusterDeployment, KlusterJob } from '$lib/server/repo';

/** The follow vocabulary of ADR-0402 § 5, in its order (Go's actions.FollowKinds). */
export const FOLLOW_KINDS = [
	'answer',
	'run',
	'resolve',
	'kluster',
	'checks',
	'image',
	'agent',
	'close-out',
	'upgrade',
	'template-upgrade',
	'queue',
	'lane'
] as const;
export type FollowKind = (typeof FOLLOW_KINDS)[number];

/** How the dashboard follows an action's run: a kind, and the story a kind finds its run by. */
export type Follow = { kind: FollowKind; story?: string };

/**
 * An action as the host API serves it (hostapi.ServedAction): the write method, its params without
 * project and request_id, the button's words, how its run is followed, the question asked before
 * a step hard to reverse, and the host action the method needs with whether it is on.
 */
export type Action = {
	method: string;
	params: Record<string, unknown> | null;
	label: string;
	follow: Follow;
	confirm?: string;
	host_action?: string;
	enabled?: boolean;
};

/**
 * Where an action's run stands, for its button: idle before the click; running, with where the run
 * shows and what it is doing; passed, with what came of it; or failed, with the refusal's message,
 * or why the run failed, the refusal's own actions, and the step it names as kept to a shell.
 */
export type RunState =
	| { state: 'idle' }
	| { state: 'running'; link?: string; detail?: string }
	| { state: 'passed'; link?: string; detail?: string }
	| { state: 'failed'; reason: string; actions?: Action[]; shell?: ShellStep; link?: string };

/** A run's end: passed or failed. */
export type RunEnd = Extract<RunState, { state: 'passed' | 'failed' }>;

/** What run.status answers through GET /api/actions?request_id= (ADR-0402 § 5). */
export type RunRecord = {
	request_id: string;
	method: string;
	state: 'running' | 'ended';
	started: string;
	ended?: string;
	outcome?: 'done' | 'failed' | 'refused' | 'disabled';
	detail?: string;
	link?: string;
};

/** How often a follower reads when no event says its run moved. */
export const POLL_MS = 3000;
/** How often a follower reads when an event says its run moved, in case one was missed. */
export const FALLBACK_MS = 10_000;
/** How often a Rebase and resolve's job is read while it runs, as the review page reads it. */
export const RESOLVE_EVERY = 2000;
/** The longest a run waits for its follower's first read before it posts. */
export const BASELINE_WAIT_MS = 3000;
/** The wait after which an upgrade's request that has not answered is taken as the host restarting. */
export const DISCONNECT_MS = 4000;
/** How often an upgrade asks whether the host or the dashboard is back. */
export const RECONNECT_POLL_MS = 1500;
/** How long an upgrade of flai on the host waits for it to come back, as the Host page does. */
export const HOST_BACK_MS = 90_000;
/** How long an upgrade of the dashboard waits for it to come back, as the Host page does. */
export const DASHBOARD_BACK_MS = 60_000;

const isKind = (k: unknown): k is FollowKind => FOLLOW_KINDS.some((x) => x === k);

/** The actions a refusal or a thread entry carries, each that reads as an action; [] for anything else. */
export function actionsOf(v: unknown): Action[] {
	if (!Array.isArray(v)) return [];
	return v.flatMap((a): Action[] => {
		if (!a || typeof a !== 'object') return [];
		const { method, params, label, follow, confirm, host_action, enabled } = a as Record<
			string,
			unknown
		>;
		const f = (follow ?? {}) as { kind?: unknown; story?: unknown };
		if (typeof method !== 'string' || !method || typeof label !== 'string' || !isKind(f.kind))
			return [];
		return [
			{
				method,
				params: params && typeof params === 'object' ? (params as Record<string, unknown>) : null,
				label,
				follow:
					typeof f.story === 'string' && f.story
						? { kind: f.kind, story: f.story }
						: { kind: f.kind },
				...(typeof confirm === 'string' && confirm ? { confirm } : {}),
				...(typeof host_action === 'string' ? { host_action } : {}),
				...(typeof enabled === 'boolean' ? { enabled } : {})
			}
		];
	});
}

/**
 * The operator's opening, or reopening, of a story's narrative and worktree, as flai stream open
 * does: stream.open, which ends with its answer (Go's actions.OpenNarrative). The item page of a
 * story in progress or in review with no narrative draws it.
 */
export function openNarrative(story: string): Action {
	return {
		method: 'stream.open',
		params: { id: story },
		label: 'Open the narrative',
		follow: { kind: 'answer' }
	};
}

/**
 * A new request ID: crypto.randomUUID(), or a version 4 UUID made from random bytes on a page
 * served over plain http to another machine, where the browser offers no randomUUID.
 */
export function requestID(): string {
	if (typeof crypto.randomUUID === 'function') return crypto.randomUUID();
	const b = crypto.getRandomValues(new Uint8Array(16));
	b[6] = (b[6] & 0x0f) | 0x40;
	b[8] = (b[8] & 0x3f) | 0x80;
	const h = [...b].map((x) => x.toString(16).padStart(2, '0')).join('');
	return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}

/** An answer: whether it was 2xx, its status, and its JSON body, {} when it had none. */
type Answer = { ok: boolean; status: number; body: Record<string, unknown> };

async function answerOf(r: Response): Promise<Answer> {
	const body = await r.json().catch(() => ({}));
	return { ok: r.ok, status: r.status, body: body && typeof body === 'object' ? body : {} };
}

/** A read's body when it answered 2xx, else null: a follower takes a failed read as no news. */
async function readOK<T>(path: string): Promise<T | null> {
	try {
		const a = await answerOf(await api(path));
		return a.ok ? (a.body as T) : null;
	} catch {
		return null;
	}
}

/** What a follower is given: the action, its request ID, the story it follows, and its state. */
type Ctx = {
	action: Action;
	requestId: string;
	story: string;
	/** The run is still running, with what it is doing now and where it shows. */
	running(detail?: string, link?: string): void;
	/** The run ended; later calls are passed over. */
	end(s: RunEnd): void;
};

/** A read of how the run stands: its end, or null while it runs or the read said nothing. */
type Probe = () => Promise<RunEnd | null>;

/**
 * A follower: where the run shows; a first read taken before the action is posted, so that a
 * later read tells this run's record from the last one; what it does with the write's answer;
 * whether a request that lost its connection goes on; and stop.
 */
type Follower = {
	link?: string;
	baseline?: () => Promise<void>;
	answered(data: unknown): void;
	/** Given, the run goes on when its request loses its connection or does not answer in time. */
	gone?(): void;
	stop(): void;
};

/**
 * Reads with probe once begun, then every `every` ms and whenever an event pokes, one read at a
 * time, until the probe gives the run's end or stop is called. An event before begin is answered
 * by begin's own read; reconnect has each ready after a dropped socket poke too.
 */
function watcher(
	ctx: Ctx,
	probe: Probe,
	every: number,
	listener?: (poke: () => void) => Listener,
	reconnect = false
): { begin(): void; stop(): void } {
	let begun = false;
	let stopped = false;
	let reading = false;
	let again = false;
	let timer: ReturnType<typeof setTimeout> | null = null;
	const clear = () => {
		if (timer) clearTimeout(timer);
		timer = null;
	};
	async function poke() {
		if (!begun || stopped) return;
		if (reading) {
			again = true;
			return;
		}
		reading = true;
		clear();
		const ended = await probe().catch(() => null);
		reading = false;
		if (stopped) return;
		if (ended) {
			stop();
			ctx.end(ended);
		} else if (again) {
			again = false;
			void poke();
		} else timer = setTimeout(poke, every);
	}
	const unlisten = listener ? listen(listener(() => void poke())) : () => {};
	const unreconnect = reconnect ? onReconnect(() => void poke()) : () => {};
	function stop() {
		stopped = true;
		clear();
		unlisten();
		unreconnect();
	}
	return {
		begin() {
			if (begun) return;
			begun = true;
			void poke();
		},
		stop
	};
}

/** A follower that reads from the write's answer on, after a first read when baseline is given. */
function watched(
	ctx: Ctx,
	link: string | undefined,
	probe: Probe,
	every: number,
	listener?: (poke: () => void) => Listener,
	baseline?: () => Promise<void>
): Follower {
	const w = watcher(ctx, probe, every, listener);
	return { link, baseline, answered: () => w.begin(), stop: w.stop };
}

const storyPage = (story: string) => (story ? resolve('/review/[id]', { id: story }) : undefined);
const short = (commit: string | undefined) => (commit ? commit.slice(0, 12) : '');

function readRecord(ctx: Ctx): Promise<RunRecord | null> {
	return readOK<RunRecord>(`/api/actions?request_id=${encodeURIComponent(ctx.requestId)}`);
}

/** The run's record as an end: done passed, any other outcome failed with its detail; null while it runs. */
function recordEnd(ctx: Ctx, rec: RunRecord | null, link: string | undefined): RunEnd | null {
	if (!rec) return null;
	const at = rec.link || link;
	if (rec.state !== 'ended') {
		ctx.running(undefined, at);
		return null;
	}
	if (rec.outcome === 'done') return { state: 'passed', link: at, detail: rec.detail || undefined };
	const reason = rec.detail || `${ctx.action.label} ${rec.outcome ?? 'failed'}`;
	return { state: 'failed', link: at, reason };
}

/** The run event for this request pokes, beside the events the kind names. */
function runListener(ctx: Ctx, poke: () => void, also: Listener = {}): Listener {
	return {
		...also,
		run: (id) => {
			if (id === ctx.requestId) poke();
		}
	};
}

/** answer: the write's answer is its outcome, shown on the button itself. */
function followAnswer(ctx: Ctx): Follower {
	return { answered: () => ctx.end({ state: 'passed' }), stop: () => {} };
}

/**
 * run, close-out, and template-upgrade: the run record by request ID through run.status, read on
 * the run event and polled. The template upgrade session's upgrade message pokes too; close-out's
 * verified message is not on the socket, so its poll reads it.
 */
function followRun(ctx: Ctx): Follower {
	const kind = ctx.action.follow.kind;
	const upgrade = kind === 'template-upgrade';
	const link =
		kind === 'close-out'
			? storyPage(ctx.story)
			: upgrade
				? resolve('/template-upgrade')
				: undefined;
	return watched(
		ctx,
		link,
		async () => recordEnd(ctx, await readRecord(ctx), link),
		POLL_MS,
		(poke) => runListener(ctx, poke, upgrade ? { upgrade: () => poke() } : {})
	);
}

/** Where an agent shows: the orchestrator's, the analyzer's, or a role's page, or the item's. */
function agentPage(method: string, story: string, params: Record<string, unknown>): string {
	if (method === 'orchestrate.start') return resolve('/workflow/orchestrator');
	if (method === 'analyze.run') return resolve('/workflow/analyzer');
	if (method === 'curate.run') return resolve('/workflow/[role]', { role: 'curator' });
	if (method === 'role.run' && typeof params.role === 'string' && params.role)
		return resolve('/workflow/[role]', { role: params.role });
	const item = story || (typeof params.id === 'string' ? params.id : '');
	return item ? resolve('/items/[id]', { id: item }) : resolve('/workflow/planner');
}

/**
 * agent: a start, restart, stop, or role's run ends its record when the start ends (ADR-0402 § 5),
 * so the record is followed as run's is, the agent message poking too. Once done, a story's agent
 * is read through agent.status as the dots read it: one this start began that failed fails the run
 * with flai's why, else the run passes saying what the agent is doing.
 */
function followAgent(ctx: Ctx): Follower {
	const { method } = ctx.action;
	const link = agentPage(method, ctx.story, ctx.action.params ?? {});
	const probe: Probe = async () => {
		const rec = await readRecord(ctx);
		const ended = recordEnd(ctx, rec, link);
		if (!ended || ended.state === 'failed' || !ctx.story || method === 'agent.stop') return ended;
		const activity = (await readOK<HostAgent>('/api/host-agent'))?.state?.stories?.[ctx.story];
		if (!activity) return ended;
		const ours = !rec?.started || activity.run.started >= rec.started;
		if (ours && activity.state === 'failed') {
			const reason = activity.why || activity.run.error || `${ctx.story}'s agent failed`;
			return { state: 'failed', link, reason };
		}
		return { ...ended, detail: ended.detail || `${ctx.story}'s agent is ${activity.state}` };
	};
	return watched(ctx, link, probe, POLL_MS, (poke) =>
		runListener(ctx, poke, {
			agent: (story) => {
				if (story === ctx.story || !story) poke();
			}
		})
	);
}

/**
 * resolve: the job accept.resolve answers, read through resolve.status every RESOLVE_EVERY, as the
 * review page follows it, and on flai serve's resolve message for the story, until that job ends:
 * a story that stayed in review passes, any other end fails with the review page's words for it.
 * Without a job's ID in the answer, the first job other than the one read before the click is it.
 */
function followResolve(ctx: Ctx): Follower {
	const link = storyPage(ctx.story);
	const path = `/api/items/${encodeURIComponent(ctx.story)}/resolve`;
	let before = '';
	let job = '';
	const probe: Probe = async () => {
		const last = (await readOK<ResolveStatus>(path))?.job;
		if (!last || (job ? last.id !== job : last.id === before)) return null;
		job = last.id;
		const view = jobView(last);
		if (last.running || !view.end) {
			ctx.running(view.step || undefined);
			return null;
		}
		const { kind, headline, reason } = view.end;
		if (kind === 'stayed') return { state: 'passed', link, detail: headline };
		return { state: 'failed', link, reason: reason ? `${headline}: ${reason}` : headline };
	};
	const w = watcher(ctx, probe, RESOLVE_EVERY, (poke) => ({
		resolve: (story) => {
			if (story === ctx.story) poke();
		}
	}));
	return {
		link,
		baseline: async () => {
			before = (await readOK<ResolveStatus>(path))?.job?.id ?? '';
		},
		answered: (data) => {
			const started = (data ?? {}) as { job?: unknown };
			job = typeof started.job === 'string' ? started.job : '';
			w.begin();
		},
		stop: w.stop
	};
}

/**
 * kluster: kluster.deploy, teardown, and promote's job read through kluster.deployments, and
 * kluster.up and down's through kluster.status, on flai serve's kluster message for the job and
 * polled. A deploy or a promotion ends with its namespace's record, a teardown, an up, or a down
 * with the last job of its kind and story, each newer than the one read before the click.
 */
function followKluster(ctx: Ctx): Follower {
	const kind = ctx.action.method.split('.')[1] ?? '';
	const cluster = kind === 'up' || kind === 'down';
	const link = cluster ? resolve('/ops/klusters') : resolve('/ops/deployments');
	const path = cluster ? '/api/kluster' : '/api/kluster/deployments';
	const byRecord = kind === 'deploy' || kind === 'promote';
	type Read = { running?: KlusterJob; last?: KlusterJob; deployments?: KlusterDeployment[] };
	const mine = (j: KlusterJob | undefined): j is KlusterJob =>
		!!j && j.action === kind && (j.story ?? '') === ctx.story;
	const recordOf = (a: Read) =>
		byRecord
			? a.deployments?.find((d) => (kind === 'promote' ? d.default : d.story === ctx.story))
			: undefined;
	let lastBefore = '';
	let recordBefore = '';
	const probe: Probe = async () => {
		const a = await readOK<Read>(path);
		if (!a) return null;
		const rec = recordOf(a);
		if (rec && rec.started_at !== recordBefore && rec.outcome !== 'running') {
			if (rec.outcome === 'passed')
				return { state: 'passed', link, detail: `Deployed ${short(rec.commit)}` };
			const at = rec.failed_step ? ` at ${rec.failed_step}` : '';
			return { state: 'failed', link, reason: rec.error || `The ${kind} ${rec.outcome}${at}` };
		}
		if (mine(a.running)) {
			ctx.running(`kluster ${kind} running`);
			return null;
		}
		const last = a.last;
		if (byRecord || !mine(last) || last.started_at === lastBefore || !last.ended_at) return null;
		if (last.outcome === 'done') return { state: 'passed', link };
		return { state: 'failed', link, reason: last.error || `kluster ${kind} failed` };
	};
	const baseline = async () => {
		const a = await readOK<Read>(path);
		if (!a) return;
		lastBefore = mine(a.last) ? a.last.started_at : '';
		recordBefore = recordOf(a)?.started_at ?? '';
	};
	return watched(
		ctx,
		link,
		probe,
		cluster ? POLL_MS : FALLBACK_MS,
		(poke) => ({
			kluster: (story, k) => {
				if (story === ctx.story && k === kind) poke();
			}
		}),
		baseline
	);
}

/**
 * checks: the story's checks run read through checks.status, on flai serve's checks message for
 * the story and polled, until a run newer than the one read before the click has ended: passed
 * passes, any other outcome fails.
 */
function followChecks(ctx: Ctx): Follower {
	const link = storyPage(ctx.story);
	const path = `/api/items/${encodeURIComponent(ctx.story)}/checks`;
	let before = '';
	const probe: Probe = async () => {
		const r = await readOK<ChecksStatus>(path);
		if (!r) return null;
		if (r.running) {
			ctx.running(r.current ? `At ${r.current}` : undefined);
			return null;
		}
		if (!r.started || r.started === before) return null;
		if (r.outcome === 'passed') return { state: 'passed', link, detail: 'The checks passed' };
		return { state: 'failed', link, reason: `The checks ${r.outcome || 'failed'}` };
	};
	const baseline = async () => {
		before = (await readOK<ChecksStatus>(path))?.started ?? '';
	};
	return watched(
		ctx,
		link,
		probe,
		FALLBACK_MS,
		(poke) => ({
			checks: (story) => {
				if (story === ctx.story) poke();
			}
		}),
		baseline
	);
}

/**
 * image: the image job images.ensure answers, found by its ID among images.get's jobs as the
 * Images page reads them, polled until it ended: passed passes, failed or stopped fails with its
 * cause. Its link is the job's card on that page.
 */
function followImage(ctx: Ctx): Follower {
	let id = '';
	const linkOf = () =>
		id ? `${resolve('/ops/images')}#image-job-${encodeURIComponent(id)}` : resolve('/ops/images');
	const probe: Probe = async () => {
		const s = await readOK<ImagesState>('/api/images');
		if (!s) return null;
		const job = [s.running, ...(s.queued ?? []), ...(s.ended ?? [])].find(
			(j): j is ImageJob => !!j && j.id === id
		);
		if (job?.state !== 'ended') {
			ctx.running(job?.state === 'queued' ? 'Waiting its turn' : job?.step, linkOf());
			return null;
		}
		if (job.outcome === 'passed') return { state: 'passed', link: linkOf() };
		const reason = job.cause || `The image job ${job.outcome ?? 'failed'}`;
		return { state: 'failed', link: linkOf(), reason };
	};
	const w = watcher(ctx, probe, POLL_MS);
	return {
		link: linkOf(),
		answered: (data) => {
			const started = (data ?? {}) as { id?: unknown };
			id = typeof started.id === 'string' ? started.id : '';
			if (!id) return ctx.end({ state: 'passed', link: linkOf() });
			ctx.running(undefined, linkOf());
			w.begin();
		},
		stop: w.stop
	};
}

/**
 * upgrade: host.upgrade and dashboard.upgrade restart what answers the request, so a request that
 * loses its connection, answers 502, or does not answer within DISCONNECT_MS goes on. The run stays
 * running until the host answers on the version asked for, or another than it ran, or the
 * dashboard answers on another image, as the Host page's watch does, each ready after a dropped
 * socket poking; and says the host did not come back in time when it does not.
 */
function followUpgrade(ctx: Ctx): Follower {
	const link = resolve('/host');
	const host = ctx.action.method === 'host.upgrade';
	const asked = ctx.action.params?.version;
	const version = typeof asked === 'string' ? asked : '';
	type HostRead = { running?: boolean; version?: string };
	type DashboardRead = { image?: string };
	let before = '';
	let deadline = 0;
	const probe: Probe = async () => {
		if (host) {
			const v = await readOK<HostRead>('/api/host');
			if (v?.running && v.version && (version ? v.version === version : v.version !== before))
				return { state: 'passed', link, detail: `flai ${v.version} runs on the host` };
		} else {
			const v = await readOK<DashboardRead>('/api/dashboard');
			if (v && (!before || v.image !== before)) {
				const detail = v.image ? `The dashboard runs ${v.image}` : 'The dashboard is back';
				return { state: 'passed', link, detail };
			}
		}
		if (Date.now() < deadline) return null;
		const what = host ? (version ? `flai ${version}` : 'a newer flai') : 'a new dashboard';
		return { state: 'failed', link, reason: `The host did not come back on ${what} in time` };
	};
	const w = watcher(ctx, probe, RECONNECT_POLL_MS, undefined, true);
	const wait = () => {
		deadline = Date.now() + (host ? HOST_BACK_MS : DASHBOARD_BACK_MS);
		ctx.running('Waiting for the host to come back', link);
		w.begin();
	};
	return {
		link,
		baseline: async () => {
			if (host) {
				const v = await readOK<HostRead>('/api/host');
				before = v?.running ? (v.version ?? '') : '';
			} else before = (await readOK<DashboardRead>('/api/dashboard'))?.image ?? '';
		},
		answered: (data) => {
			const d = (data ?? {}) as {
				restarting?: boolean;
				upgrade?: { current?: string };
				outcome?: string;
			};
			if (host && d.restarting === false) {
				const detail = `flai ${d.upgrade?.current ?? before} is already the latest`;
				return ctx.end({ state: 'passed', link, detail });
			}
			if (!host && d.outcome !== 'upgraded') {
				const detail = d.outcome === 'up-to-date' ? 'Already running the latest' : 'Started';
				return ctx.end({ state: 'passed', link, detail });
			}
			wait();
		},
		gone: wait,
		stop: w.stop
	};
}

/** What a board follower reads of board.get: each card's state, the merge queue, and the lane. */
type BoardRead = {
	columns?: Record<string, { id: string; status: string }[]>;
	queue?: MergeQueueState;
	lane?: LaneView;
};

/** A follower of board.get, read on any change, gathered as the board page gathers them, and polled. */
function boardWatched(
	ctx: Ctx,
	link: string,
	probe: Probe,
	baseline: () => Promise<void>
): Follower {
	let gathered: { stop(): void } | null = null;
	const w = watcher(ctx, probe, FALLBACK_MS, (poke) => {
		const later = debounced(poke);
		gathered = later;
		return { change: () => later() };
	});
	return {
		link,
		baseline,
		answered: () => w.begin(),
		stop: () => {
			w.stop();
			gathered?.stop();
		}
	};
}

const readBoard = () => readOK<BoardRead>('/api/board');

/**
 * queue: the story's turn in the merge queue, read through board.get's merge queue, until it has
 * an outcome newer than the one read before the click: landed or accepted by hand passes, any
 * other fails with flai's detail. With no story, as for a hold, the write's answer is the outcome.
 */
function followQueue(ctx: Ctx): Follower {
	const link = resolve('/board');
	if (!ctx.story) return { ...followAnswer(ctx), link };
	const outcomeOf = (b: BoardRead | null) => b?.queue?.outcomes?.find((o) => o.story === ctx.story);
	let before = '';
	const probe: Probe = async () => {
		const b = await readBoard();
		const q = b?.queue;
		if (!q) return null;
		const o = outcomeOf(b);
		if (o && o.at !== before) {
			const said = o.detail || `${ctx.story} ${o.outcome.replaceAll('_', ' ')}`;
			if (o.outcome === 'landed' || o.outcome === 'accepted_by_hand')
				return { state: 'passed', link, detail: said };
			return { state: 'failed', link, reason: said };
		}
		if (q.batch?.stories.includes(ctx.story)) ctx.running(`In the batch, at ${q.batch.step}`);
		else if (q.enqueued?.some((e) => e.story === ctx.story)) ctx.running('Queued');
		return null;
	};
	return boardWatched(ctx, link, probe, async () => {
		before = outcomeOf(await readBoard())?.at ?? '';
	});
}

/**
 * lane: a story moved into the validating lane, read through board.get's card and lane while it
 * waits in line or is in the lane. One sent back or returned out of the lane since the click fails
 * with the review page's words for it; one that went on passes, once it was seen in the lane or
 * its state is no longer the one read before the click.
 */
function followLane(ctx: Ctx): Follower {
	const link = resolve('/board');
	const statusOf = (b: BoardRead | null) =>
		Object.values(b?.columns ?? {})
			.flat()
			.find((c) => c.id === ctx.story)?.status ?? '';
	const exitOf = (b: BoardRead | null) => b?.lane?.sent_back.find((e) => e.story === ctx.story);
	let exitBefore = '';
	let statusBefore = '';
	let seen = false;
	const probe: Probe = async () => {
		const b = await readBoard();
		const lane = b?.lane;
		if (!lane) return null;
		const status = statusOf(b);
		if (status === lane.state || status === lane.approve) {
			seen = true;
			ctx.running(status === lane.state ? `In ${lane.state}` : `In line for ${lane.state}`);
			return null;
		}
		const exit = exitOf(b);
		if (exit && exit.at !== exitBefore) {
			const reason = laneStanding(lane, ctx.story, status)?.exit?.headline || exit.detail;
			return { state: 'failed', link, reason };
		}
		if (!seen && status === statusBefore) return null;
		return { state: 'passed', link, detail: status ? `${ctx.story} is in ${status}` : undefined };
	};
	return boardWatched(ctx, link, probe, async () => {
		const b = await readBoard();
		exitBefore = exitOf(b)?.at ?? '';
		statusBefore = statusOf(b);
	});
}

const FOLLOWERS: Record<FollowKind, (ctx: Ctx) => Follower> = {
	answer: followAnswer,
	run: followRun,
	resolve: followResolve,
	kluster: followKluster,
	checks: followChecks,
	image: followImage,
	agent: followAgent,
	'close-out': followRun,
	upgrade: followUpgrade,
	'template-upgrade': followRun,
	queue: followQueue,
	lane: followLane
};

/**
 * Runs an action and follows it to its outcome, telling onState each state it passes through:
 * running at once, with where the run shows; then passed, or failed with the refusal's message, its
 * actions, and any step kept to a shell. It makes a request ID, starts the follower its kind names, posts {method, params,
 * host_action, request_id} to /api/actions, and follows the run from the answer. The function it
 * returns stops following, as when the button goes away; the run itself goes on.
 *
 * A Svelte 5 component keeps the state in a rune and stops on destroy:
 *   let state = $state<RunState>({ state: 'idle' });
 *   let stop = () => {};
 *   const click = () => { stop(); stop = run(action, (s) => (state = s)); };
 *   onDestroy(() => stop());
 */
export function run(action: Action, onState: (s: RunState) => void): () => void {
	let over = false;
	let follower: Follower | null = null;
	const ctx: Ctx = {
		action,
		requestId: requestID(),
		story: action.follow.story ?? '',
		running(detail, link) {
			if (over) return;
			const at = link ?? follower?.link;
			onState({ state: 'running', ...(at ? { link: at } : {}), ...(detail ? { detail } : {}) });
		},
		end(s) {
			if (over) return;
			over = true;
			follower?.stop();
			onState(s.link || !follower?.link ? s : { ...s, link: follower.link });
		}
	};
	follower = FOLLOWERS[action.follow.kind](ctx);
	ctx.running();
	void post(ctx, follower, () => over);
	return () => {
		over = true;
		follower?.stop();
	};
}

/** Takes the follower's first read, then posts the action and hands the follower its answer. */
async function post(ctx: Ctx, f: Follower, over: () => boolean): Promise<void> {
	const { action } = ctx;
	if (f.baseline) {
		const waited = new Promise<void>((done) => setTimeout(done, BASELINE_WAIT_MS));
		await Promise.race([f.baseline().catch(() => {}), waited]);
	}
	if (over()) return;
	const asked = api('/api/actions', {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({
			method: action.method,
			params: action.params ?? {},
			...(action.host_action ? { host_action: action.host_action } : {}),
			request_id: ctx.requestId
		})
	}).then(answerOf);
	let answer: Answer | 'gone';
	try {
		answer = f.gone
			? await Promise.race([
					asked.catch(() => 'gone' as const),
					new Promise<'gone'>((done) => setTimeout(() => done('gone'), DISCONNECT_MS))
				])
			: await asked;
	} catch (e) {
		if (over()) return;
		const why = e instanceof Error ? e.message : String(e);
		return ctx.end({ state: 'failed', reason: `${action.label} could not be asked for: ${why}` });
	}
	if (over()) return;
	// the dashboard outlives serve: a 502 is serve gone before it answered, the work going ahead
	if (answer === 'gone' || (f.gone && answer.status === 502)) return f.gone?.();
	if (!answer.ok) {
		const e = answer.body.error;
		const reason =
			typeof e === 'string' && e ? e : `${action.label} was refused (${answer.status})`;
		const shell = shellStepOf(answer.body);
		return ctx.end({
			state: 'failed',
			reason,
			actions: actionsOf(answer.body.actions),
			...(shell ? { shell } : {})
		});
	}
	f.answered(answer.body.data ?? null);
}
