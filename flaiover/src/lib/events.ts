// The project's live events (/api/events) for everything on a page that follows them (S-0154):
// one WebSocket per project for the whole tab, opened by the first listener and closed with the
// last, rather than one each (ADR-0182). A story page has the inbox, the item, its threads, and its
// agent panel all listening. A socket that drops is opened again after a backoff while anyone
// listens, and since a new socket does not resume where the dropped one left off, every listener
// is then told to ask again for what it shows.
import { projectState } from '$lib/project.svelte';
import { affects, MANIFEST, type Change, type ChangeKind } from '$lib/changes';

export type Listener = {
	/** A file of the project changed: `path` is repo-relative, `kind` what the server read it as (S-0161). */
	change?: (path: string, kind: ChangeKind) => void;
	/** A story's agent, the planner for an epic or a story, or the orchestrator, started or
	 * ended (flai serve's `agent`), which changes no file. */
	agent?: (story: string) => void;
	/** A story's rebase and resolve job started its rebase, started its close-out, or ended, or its
	 * state's runs job started (flai serve's `resolve`, S-0867, ADR-0355): `step` is rebase,
	 * close-out, ended, or state. */
	resolve?: (story: string, step: string) => void;
	/** The project's kluster job started, started a step, or ended (flai serve's `kluster`,
	 * ADR-0357): `story` is empty for a promotion, `kind` is deploy, teardown, or promote, and `step`
	 * is started, a step's name, or ended. */
	kluster?: (story: string, kind: string, step: string) => void;
	/** A story's checks run started, started a check, or ended (flai serve's `checks`, ADR-0357):
	 * `step` is started, a check's name, or ended. */
	checks?: (story: string, step: string) => void;
	/** A turn of the operator's assistant started, wrote more of its reply, or ended (flai serve's
	 * `assistant`, ADR-0374 §3): `text`, sent with the step text, is the whole reply so far. */
	assistant?: (conversation: string, step: AssistantStep, text?: string) => void;
	/** The project's template upgrade session changed (flai serve's `upgrade` with no story,
	 * ADR-0398): it started, a file was written, approved, or had a block decided, or it finished or
	 * was abandoned. */
	upgrade?: (notice: UpgradeNotice) => void;
	/** A story's rebase merge changed, as a template upgrade session does (flai serve's `upgrade`
	 * with a story, S-1028, ADR-0400). */
	merge?: (notice: MergeNotice) => void;
	/** The run record of a write began or ended (flai serve's `run`, ADR-0402 §5): `request_id` is
	 * the one the write was sent with, and `state` is running or ended. */
	run?: (request_id: string, state: string) => void;
};

/** The steps of an assistant turn a tab is told of. */
export const ASSISTANT_STEPS = ['started', 'text', 'ended'] as const;
export type AssistantStep = (typeof ASSISTANT_STEPS)[number];

/** The steps of a template upgrade session a tab is told of. */
export const UPGRADE_STEPS = [
	'started',
	'file',
	'status',
	'block',
	'said',
	'finished',
	'abandoned'
] as const;
export type UpgradeStep = (typeof UPGRADE_STEPS)[number];

/** A change to a template upgrade session or a rebase merge: the step, with the file's path for
 * file, status, block, and said, its new status for status, the block's number and decision for
 * block, and the block's number for said, a message added to its conversation. */
export type UpgradeChange = {
	step: UpgradeStep;
	path?: string;
	block?: number;
	status?: string;
	decision?: string;
};

/** A change to the template upgrade session, with the version applied. */
export type UpgradeNotice = UpgradeChange & { to: string };

/** A change to a story's rebase merge, with the story's ID. */
export type MergeNotice = UpgradeChange & { story: string };

/** The first wait before opening a dropped socket again, doubled after each drop until a `ready`. */
export const RETRY_MS = 1000;
/** The longest wait between attempts to open a dropped socket again. */
export const RETRY_MAX_MS = 30000;

type Stream = {
	url: string;
	listeners: Set<Listener>;
	socket: WebSocket | null;
	retry: ReturnType<typeof setTimeout> | null;
	delay: number;
	/** The socket open now replaces one that dropped, so its `ready` is a reconnection. */
	reconnecting: boolean;
};
const streams = new Map<string, Stream>();
const reconnected = new Set<() => void>();

/** Calls f each time a dropped socket is ready again, until the returned function is called: the
 * server was away, so it may be another build of the dashboard (S-0942). */
export function onReconnect(f: () => void): () => void {
	reconnected.add(f);
	return () => void reconnected.delete(f);
}

/** The socket URL of a same-origin path, ws: or wss: as the page's own protocol. */
function socketURL(path: string): string {
	return `${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}${path}`;
}

function text(v: unknown): string {
	return typeof v === 'string' ? v : '';
}

/** Every listener asks again for all it shows: the manifest changing affects every kind
 * (changes.ts), and an agent with no story is any agent. */
function askAgain(s: Stream) {
	for (const x of [...s.listeners]) {
		x.change?.(MANIFEST, 'project');
		x.agent?.('');
	}
}

function receive(s: Stream, data: unknown) {
	let m: {
		type?: unknown;
		path?: unknown;
		kind?: unknown;
		story?: unknown;
		step?: unknown;
		conversation?: unknown;
		text?: unknown;
		to?: unknown;
		block?: unknown;
		status?: unknown;
		decision?: unknown;
		request_id?: unknown;
		state?: unknown;
	};
	try {
		m = JSON.parse(text(data)) ?? {};
	} catch {
		return;
	}
	if (m.type === 'ready') {
		s.delay = RETRY_MS;
		if (s.reconnecting) {
			s.reconnecting = false;
			askAgain(s);
			for (const f of [...reconnected]) f();
		}
	} else if (m.type === 'change') {
		const path = text(m.path);
		const kind = (text(m.kind) || 'other') as ChangeKind;
		for (const x of [...s.listeners]) x.change?.(path, kind);
	} else if (m.type === 'agent') {
		for (const x of [...s.listeners]) x.agent?.(text(m.story));
	} else if (m.type === 'resolve') {
		for (const x of [...s.listeners]) x.resolve?.(text(m.story), text(m.step));
	} else if (m.type === 'kluster') {
		for (const x of [...s.listeners]) x.kluster?.(text(m.story), text(m.kind), text(m.step));
	} else if (m.type === 'checks') {
		for (const x of [...s.listeners]) x.checks?.(text(m.story), text(m.step));
	} else if (m.type === 'assistant') {
		const conversation = text(m.conversation);
		const step = ASSISTANT_STEPS.find((st) => st === m.step);
		if (!conversation || !step) return;
		const reply = typeof m.text === 'string' ? m.text : undefined;
		for (const x of [...s.listeners]) x.assistant?.(conversation, step, reply);
	} else if (m.type === 'upgrade') {
		const step = UPGRADE_STEPS.find((st) => st === m.step);
		if (!step) return;
		const change: UpgradeChange = { step };
		if (typeof m.path === 'string') change.path = m.path;
		if (typeof m.status === 'string') change.status = m.status;
		if (typeof m.decision === 'string') change.decision = m.decision;
		if (typeof m.block === 'number') change.block = m.block;
		// a notice with a story is its rebase merge's, never the template upgrade session's
		const story = text(m.story);
		if (story) for (const x of [...s.listeners]) x.merge?.({ ...change, story });
		else for (const x of [...s.listeners]) x.upgrade?.({ ...change, to: text(m.to) });
	} else if (m.type === 'run') {
		const id = text(m.request_id);
		if (!id) return;
		for (const x of [...s.listeners]) x.run?.(id, text(m.state));
	}
}

function connect(s: Stream) {
	const socket = new WebSocket(s.url);
	s.socket = socket;
	socket.onmessage = (e) => receive(s, e.data);
	socket.onclose = () => {
		// the last listener leaving closes it on purpose and forgets it first
		if (s.socket !== socket) return;
		s.socket = null;
		s.reconnecting = true;
		s.retry = setTimeout(() => {
			s.retry = null;
			connect(s);
		}, s.delay);
		s.delay = Math.min(s.delay * 2, RETRY_MAX_MS);
	};
}

function disconnect(s: Stream) {
	if (s.retry) clearTimeout(s.retry);
	s.retry = null;
	const socket = s.socket;
	s.socket = null;
	socket?.close();
}

/** Follows the current project's events until the returned function is called; nothing where
 * there is no WebSocket to follow them with. */
export function listen(l: Listener): () => void {
	if (typeof WebSocket === 'undefined' || typeof location === 'undefined') return () => {};
	const path = projectState.tag('/api/events');
	let s = streams.get(path);
	if (!s) {
		const stream: Stream = {
			url: socketURL(path),
			listeners: new Set(),
			socket: null,
			retry: null,
			delay: RETRY_MS,
			reconnecting: false
		};
		connect(stream);
		streams.set(path, stream);
		s = stream;
	}
	const mine = s;
	mine.listeners.add(l);
	return () => {
		if (!mine.listeners.delete(l) || mine.listeners.size) return;
		disconnect(mine);
		if (streams.get(path) === mine) streams.delete(path);
	};
}

/** How long a page waits for changes that arrive together before it asks again (S-0161). */
export const GATHER_MS = 500;
/** The longest a burst of changes that never settles holds a page back. */
export const GATHER_MAX_MS = 2000;

/**
 * Calls f once calls have settled for ms, with every value they were given (S-0161): a save or an
 * agent's commit touches several files. A burst that never settles still calls f every maxMs.
 * Cancel with stop().
 */
export function debounced<T = unknown>(
	f: (gathered: T[]) => void,
	ms = GATHER_MS,
	maxMs = GATHER_MAX_MS
): { (x?: T): void; stop: () => void } {
	let timer: ReturnType<typeof setTimeout> | null = null;
	let first = 0;
	let gathered: T[] = [];
	const fire = () => {
		timer = null;
		const xs = gathered;
		gathered = [];
		f(xs);
	};
	const call = (x?: T) => {
		if (x !== undefined) gathered.push(x);
		const now = Date.now();
		if (timer) clearTimeout(timer);
		else first = now;
		timer = setTimeout(fire, Math.max(0, Math.min(ms, first + maxMs - now)));
	};
	call.stop = () => {
		if (timer) clearTimeout(timer);
		timer = null;
		gathered = [];
	};
	return call;
}

/**
 * Follows the current project's changes of the kinds a page shows (S-0161): f is called once for
 * the changes that arrive within GATHER_MS of each other, and only when one of them is of kinds, of
 * the manifest, or of a file the server could not tell apart. Stop with the returned function.
 */
export function follow(kinds: ChangeKind[], f: (changes: Change[]) => void): () => void {
	const later = debounced<Change>(f);
	const stop = listen({
		change: (path, kind) => {
			const c = { path, kind };
			if (affects([c], ...kinds)) later(c);
		}
	});
	return () => {
		stop();
		later.stop();
	};
}
