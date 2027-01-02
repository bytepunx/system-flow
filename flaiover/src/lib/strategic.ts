// The strategic agents' pages (S-0259, S-0228): a strategic agent's activity document as flai
// answers it for activity.document, the planner's, the orchestrator's, the analyzer's, and any
// role's runs as agent.status reports them (S-0420), the /api/orchestrator and /api/analyzer
// answers, and how the pages read them: the log newest first, each run with what its log entries
// say it cost, the run under way, and each run's outcome. The log is paged (S-0947): an endpoint
// costs every run from the whole log, then sends one page of it, newest first, twenty entries by
// default and never more than a hundred, with the page's place in the log; the page size the
// operator picks is kept for the browser's session. The assistant keeps no log, so its page pages
// its runs instead, in the browser, the same way (S-0956). Also how often the operator overrules the
// delegate, by class of decision, as the charts page shows it (S-1143).

import type { AgentRun } from './activity';

/**
 * A strategic agent that keeps an activity document, wip/agents/<kind>.md, by its role's name: a
 * built-in's, planner, orchestrator, analyzer, or curator, or a role the project defines (S-0420).
 */
export type StrategicKind = string;

/** The built-in strategic agents, in the order every list of strategic kinds starts with (ADR-0249). */
export const BUILT_IN_KINDS = ['planner', 'orchestrator', 'analyzer', 'curator'] as const;

/**
 * Strategic kinds in the order flai lists them wherever it does (ADR-0249 §5): the planner, the
 * orchestrator, the analyzer, and the curator, then every other role by name; each once.
 */
export function kindOrder(kinds: Iterable<StrategicKind>): StrategicKind[] {
	const rank = (k: string) => {
		const i = (BUILT_IN_KINDS as readonly string[]).indexOf(k);
		return i < 0 ? BUILT_IN_KINDS.length : i;
	};
	return [...new Set(kinds)].sort((a, b) => rank(a) - rank(b) || (a < b ? -1 : a > b ? 1 : 0));
}

/** One entry of a strategic agent's activity log: when it ended, what it did, and what that cost. */
export type ActivityEntry = {
	at: string;
	summary: string;
	trigger?: string;
	items: string[];
	seconds: number;
	cost: number;
	estimated: boolean;
};

/** A call flai guard refused a strategic agent, with the permission that would allow it (S-0218). */
export type ActivityRefusal = { at: string; call: string; needs?: string };

/** A strategic agent's activity document: its totals, its last run, its file, and its log oldest first. */
export type ActivityDocument<K extends StrategicKind = StrategicKind> = {
	kind: K;
	accrued_cost: number;
	accrued_seconds: number;
	tasks_completed: number;
	last_run: string;
	path: string;
	entries: ActivityEntry[];
	/** The calls flai guard refused it, oldest first; the orchestrator's alone has any. */
	refusals?: ActivityRefusal[];
};

/** An activity document as flai may answer it, its log or an entry's items null or absent. */
export type RawActivityDocument<K extends StrategicKind = StrategicKind> = Omit<
	ActivityDocument<K>,
	'entries'
> & {
	entries?: (Omit<ActivityEntry, 'items'> & { items?: string[] | null })[] | null;
};

/** The activity document with a missing log, or an entry's missing items, read as empty lists. */
export function activityDocument<K extends StrategicKind>(
	doc: RawActivityDocument<K>
): ActivityDocument<K> {
	return {
		...doc,
		entries: (doc.entries ?? []).map((e) => ({ ...e, items: e.items ?? [] }))
	};
}

/** What the run functions read of a run: when it started and ended, and how it went. */
export type RunSpan = Pick<AgentRun, 'started' | 'ended' | 'error' | 'outcome'>;

/**
 * The project's orchestrator run (S-0218), no story's: `held` while the operator has stopped it and
 * flai serve does not start it again for as long as the orchestrate action stays on (S-0228).
 */
export type OrchestratorRun = AgentRun & { held?: boolean };

/**
 * The project's analyzer run (S-0223), no story's: what it looks for (bottlenecks, intent, risk, or
 * all), what its starter said, and the report it wrote once it has ended, if any.
 */
export type AnalyzerRun = AgentRun & { focus: string; trigger?: string; report?: string };

/**
 * A run of any role as agent.status's roles carry it (S-0420): no story's, on the item its role
 * takes when it takes one, with its role's verb and, for a role the project defines, its name.
 */
export type RoleRun = Omit<AgentRun, 'story'> & {
	story?: string;
	/** The epic or story it is on, for a role that takes one. */
	item?: string;
	/** Its role's verb, on a defined role's run and the curator's. */
	role?: string;
	/** The name of the role the project defines whose run it is. */
	role_name?: string;
	/** What started it: asked, the orchestrator, an event, or a schedule. */
	trigger?: string;
	/** The conversation it is the newest turn of, on an assistant's run (ADR-0373). */
	conversation?: string;
};

/** What the operator may have flai do to the orchestrator from its page. */
export const ORCHESTRATOR_ACTIONS = ['stop', 'start'] as const;
export type OrchestratorAction = (typeof ORCHESTRATOR_ACTIONS)[number];

/** What the operator may ask the analyzer to look for; none asks for all of them. */
export const ANALYZER_FOCUSES = ['bottlenecks', 'intent', 'risk'] as const;
export type AnalyzerFocus = (typeof ANALYZER_FOCUSES)[number];

/**
 * What agent.stream reads a project's newest run of by role: the orchestrator's or the analyzer's by
 * its verb (S-0228), or any role the project runs by its name (S-0420), which flai judges.
 */
export type StreamRole = string;

/** A role's name as a role file gives it, in kebab case, as flai reads one. */
export const ROLE_NAME = /^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$/;

/** Whether role is what agent.stream may be asked to read by role: one word or a role's name. */
export const streamRole = (role: string): boolean => ROLE_NAME.test(role);

/**
 * The /api/orchestrator answer: whether the orchestrate host action is on, whether the operator
 * holds the orchestrator stopped, its activity (its decisions, each summary with its reason), the
 * run under way or null, and every run flai knows of, newest first.
 */
export type OrchestratorView = {
	enabled: boolean;
	held: boolean;
	/** One page of its log, newest first, with the totals of the whole log. */
	activity: ActivityDocument<'orchestrator'>;
	/** Which page of the log the activity holds. */
	activity_page: ActivityPage;
	/** Its last decisions: the newest entries of the whole log, newest first, whichever page is asked. */
	decisions: ActivityEntry[];
	run: (OrchestratorRun & RunCosted) | null;
	runs: (OrchestratorRun & RunCosted)[];
};

/**
 * The /api/analyzer answer: whether the analyze host action is on, the analyzer's activity, the run
 * under way or null, and every run flai knows of, newest first.
 */
export type AnalyzerView = {
	enabled: boolean;
	/** One page of its log, newest first, with the totals of the whole log. */
	activity: ActivityDocument<'analyzer'>;
	/** Which page of the log the activity holds. */
	activity_page: ActivityPage;
	run: (AnalyzerRun & RunCosted) | null;
	runs: (AnalyzerRun & RunCosted)[];
};

/** What flai's analyze.run answers: the analyzer it started now. */
export type AnalyzerStarted = {
	focus: string;
	agent: string;
	harness?: string;
	command: string;
	pid: number;
	log?: string;
	session?: string;
	started: string;
	trigger?: string;
};

/** What a run's log entries say it cost: their cost and seconds summed, whether any is estimated, and how many there are. */
export type RunCost = {
	cost: number;
	seconds: number;
	estimated: boolean;
	count: number;
};

/** A run with what its log entries say it cost. */
export type CostedRun<R extends RunSpan = RunSpan> = { run: R; cost: RunCost };

/** A run as an endpoint answers it: with the cost it computed from the whole log (S-0947). */
export type RunCosted = { cost?: RunCost };

const time = (s: string) => new Date(s).getTime();

/** The log's entries newest first, leaving the list given as it was. */
export function newestFirst(entries: ActivityEntry[]): ActivityEntry[] {
	return [...entries].sort((a, b) => time(b.at) - time(a.at));
}

/** The runs newest first by when they started, leaving the list given as it was. */
export function runsNewestFirst<R extends RunSpan>(runs: R[]): R[] {
	return [...runs].sort((a, b) => time(b.started) - time(a.started));
}

/**
 * What the log entries within a run cost: those logged from its start, truncated to the second, to
 * its end rounded up to the next second, both inclusive, since an agent logs at an activity's end to
 * the second; to now while it runs. A run that could not start, with an error and no end, did no
 * work and counts none.
 */
export function runCost(run: RunSpan, entries: ActivityEntry[], now: Date = new Date()): RunCost {
	const none: RunCost = { cost: 0, seconds: 0, estimated: false, count: 0 };
	if (run.error && !run.ended) return none;
	const from = Math.floor(time(run.started) / 1000) * 1000;
	const to = run.ended ? Math.ceil(time(run.ended) / 1000) * 1000 : now.getTime();
	return entries
		.filter((e) => time(e.at) >= from && time(e.at) <= to)
		.reduce(
			(c, e) => ({
				cost: c.cost + e.cost,
				seconds: c.seconds + e.seconds,
				estimated: c.estimated || e.estimated,
				count: c.count + 1
			}),
			none
		);
}

/** Each run given, in its order, with what the entries given, the whole log, say it cost. */
export function costRuns<R extends RunSpan>(
	runs: R[],
	entries: ActivityEntry[],
	now: Date = new Date()
): (R & { cost: RunCost })[] {
	return runs.map((run) => ({ ...run, cost: runCost(run, entries, now) }));
}

/**
 * Every run given, newest first by when it started, each with the cost it carries, which the
 * endpoint computed from the whole log, or else its cost from the entries given.
 */
export function pastRuns<R extends RunSpan & RunCosted>(
	runs: R[],
	entries: ActivityEntry[],
	now: Date = new Date()
): CostedRun<R>[] {
	return runsNewestFirst(runs).map((run) => ({
		run,
		cost: run.cost ?? runCost(run, entries, now)
	}));
}

/** The page size an activity log is shown at unless the operator picks another. */
export const ACTIVITY_PAGE_SIZE = 20;

/** The most entries of a log an endpoint sends in one page. */
export const ACTIVITY_PAGE_MAX = 100;

/** The page sizes the activity log offers. */
export const ACTIVITY_PAGE_SIZES = [10, 20, 50, 100] as const;

/** Which page of a log an answer holds: the page, from 1, the size used, and the whole log's entries. */
export type ActivityPage = { page: number; size: number; total: number };

const INTEGER = /^-?\d+$/;

/** The integer the parameter holds, or the fallback when it is missing or not one. */
function integerParam(params: URLSearchParams, name: string, fallback: number): number {
	const v = params.get(name)?.trim();
	return v && INTEGER.test(v) ? Number(v) : fallback;
}

const clampSize = (size: number) => Math.min(Math.max(1, size), ACTIVITY_PAGE_MAX);

/**
 * The page and size an address asks for: page 1 and size 20 when missing or not an integer, the
 * size held to 1..ACTIVITY_PAGE_MAX and the page to at least 1.
 */
export function activityPageAsked(params: URLSearchParams): { page: number; size: number } {
	return {
		page: Math.max(1, integerParam(params, 'page', 1)),
		size: clampSize(integerParam(params, 'size', ACTIVITY_PAGE_SIZE))
	};
}

/** How many pages a log of total entries takes at the size given: at least one. */
export const activityPages = (p: Pick<ActivityPage, 'size' | 'total'>): number =>
	Math.max(1, Math.ceil(p.total / p.size));

/**
 * The document with its log replaced by the page asked for, newest first, its totals, path, and
 * refusals as they were, and the page used: one past the last is the last, or 1 for an empty log.
 */
export function pageActivity<K extends StrategicKind>(
	doc: ActivityDocument<K>,
	asked: { page: number; size: number }
): { activity: ActivityDocument<K>; activity_page: ActivityPage } {
	const size = clampSize(asked.size);
	const total = doc.entries.length;
	const page = Math.min(Math.max(1, asked.page), activityPages({ size, total }));
	const entries = newestFirst(doc.entries).slice((page - 1) * size, page * size);
	return { activity: { ...doc, entries }, activity_page: { page, size, total } };
}

/** What a page says it shows, in the noun given for one and for several. */
function pageCount(p: ActivityPage, one: string, several: string): string {
	if (!p.total) return `No ${several.toLowerCase()}`;
	const from = (p.page - 1) * p.size + 1;
	const to = Math.min(p.page * p.size, p.total);
	return from === to ? `${one} ${from} of ${p.total}` : `${several} ${from}–${to} of ${p.total}`;
}

/** What a page of the log says it shows, such as "Entries 21–40 of 57", or "No entries". */
export const activityCount = (p: ActivityPage): string => pageCount(p, 'Entry', 'Entries');

/**
 * The page asked for of the list given, in the order given, and the page used, as pageActivity
 * pages a log: the size held to 1..ACTIVITY_PAGE_MAX, one past the last page is the last, and an
 * empty list is page 1.
 */
export function pageList<T>(
	items: T[],
	asked: { page: number; size: number }
): { items: T[]; page: ActivityPage } {
	const size = clampSize(asked.size);
	const total = items.length;
	const page = Math.min(Math.max(1, asked.page), activityPages({ size, total }));
	return { items: items.slice((page - 1) * size, page * size), page: { page, size, total } };
}

/**
 * The page asked for of the runs given, newest first by when each started, and the page used, as
 * pageList pages a list. For an agent that keeps no activity document, the assistant, whose runs
 * agent.status gives whole (S-0956).
 */
export function pageRuns<R extends RunSpan>(
	runs: R[],
	asked: { page: number; size: number }
): { runs: R[]; page: ActivityPage } {
	const { items, page } = pageList(runsNewestFirst(runs), asked);
	return { runs: items, page };
}

/** What a page of runs says it shows, such as "Runs 21–40 of 57", or "No runs". */
export const runsCount = (p: ActivityPage): string => pageCount(p, 'Run', 'Runs');

/** The query that asks an endpoint for a page of its log, to append to its path. */
export function activityQuery(asked: { page: number; size: number }): string {
	return `?page=${asked.page}&size=${asked.size}`;
}

/** Where the browser keeps the page size the operator picked, for the session. */
export const ACTIVITY_PAGE_SIZE_KEY = 'flaiover.activity-page-size';

/** The page size a list of runs is shown at unless the operator picks another (S-0966). */
export const RUNS_PAGE_SIZE = 25;

/** The page sizes a list of runs offers. */
export const RUNS_PAGE_SIZES = [10, 25, 50, 100] as const;

/** Where the browser keeps the page size the operator picked for runs, for the session. */
export const RUNS_PAGE_SIZE_KEY = 'flaiover.runs-page-size';

/** The browser's session storage, or null where there is none. */
const sessionStore = (): Storage | null => globalThis.sessionStorage ?? null;

/**
 * The size kept under the key when it is one of the sizes offered, else the fallback; the
 * fallback too with no store or one that throws. The store is the session's unless one is given.
 */
function keptSize(
	key: string,
	sizes: readonly number[],
	fallback: number,
	store: Pick<Storage, 'getItem'> | null | undefined
): number {
	try {
		const from = store === undefined ? sessionStore() : store;
		const kept = Number(from?.getItem(key));
		return sizes.includes(kept) ? kept : fallback;
	} catch {
		// storage a browser denies the page reads as nothing kept: the default size
		return fallback;
	}
}

/** Keeps the size under the key, in the session's store unless one is given. */
function keepSize(
	key: string,
	size: number,
	store: Pick<Storage, 'setItem'> | null | undefined
): void {
	try {
		const to = store === undefined ? sessionStore() : store;
		to?.setItem(key, String(size));
	} catch {
		// storage a browser denies or has filled only loses the size after this page: nothing to fix
	}
}

/**
 * The page size kept for the session when it is one the log offers, else ACTIVITY_PAGE_SIZE; the
 * default too with no store or one that throws. The store is the session's unless one is given.
 */
export function keptPageSize(store?: Pick<Storage, 'getItem'> | null): number {
	return keptSize(ACTIVITY_PAGE_SIZE_KEY, ACTIVITY_PAGE_SIZES, ACTIVITY_PAGE_SIZE, store);
}

/** Keeps the page size for the session, in the session's store unless one is given. */
export function keepPageSize(size: number, store?: Pick<Storage, 'setItem'> | null): void {
	keepSize(ACTIVITY_PAGE_SIZE_KEY, size, store);
}

/**
 * The runs' page size kept for the session when it is one the runs offer, else RUNS_PAGE_SIZE;
 * the default too with no store or one that throws. The store is the session's unless one is given.
 */
export function keptRunsPageSize(store?: Pick<Storage, 'getItem'> | null): number {
	return keptSize(RUNS_PAGE_SIZE_KEY, RUNS_PAGE_SIZES, RUNS_PAGE_SIZE, store);
}

/** Keeps the runs' page size for the session, in the session's store unless one is given. */
export function keepRunsPageSize(size: number, store?: Pick<Storage, 'setItem'> | null): void {
	keepSize(RUNS_PAGE_SIZE_KEY, size, store);
}

/** The newest run that has neither ended nor failed to start, or null when none is under way. */
export function currentRun<R extends RunSpan>(runs: R[]): R | null {
	return runsNewestFirst(runs).find((r) => !r.ended && !r.error) ?? null;
}

/**
 * How a run went, in a word: running while it has neither ended nor failed to start, could not start
 * with an error and no outcome, and otherwise its outcome, or ended when flai recorded none.
 */
export function outcomeWord(run: RunSpan): string {
	if (!run.ended && !run.error) return 'running';
	if (run.error && !run.outcome) return 'could not start';
	return run.outcome ?? 'ended';
}

/** Decisions of the delegate's in the window, and those the operator overruled (S-1143, ADR-0438). */
export type OverruleCounts = {
	decisions: number;
	overruled: number;
	/** `overruled` over `decisions`, from 0 to 1; absent when there are no decisions. */
	rate?: number;
};
/** `overrules` of `flai stats --json`: each class of decision in flai's order, and all decisions. */
export type Overrules = {
	classes: (OverruleCounts & { class: string })[];
	/** Each decision once, so the classes can add up to more. */
	total: OverruleCounts;
};
/** One class of decision, or the total, as the chart and its table show it. */
export type OverruleRow = OverruleCounts & {
	/** The class in words, one this dashboard does not know too. */
	name: string;
	/** What stands beside the rate: `3 of 21`, or `no decisions`. */
	counts: string;
	/** The rate in whole percent, `-` where there is none. */
	percent: string;
};

function overruleRow(name: string, c: OverruleCounts): OverruleRow {
	return {
		name: name.replaceAll('_', ' '),
		decisions: c.decisions,
		overruled: c.overruled,
		rate: c.rate,
		counts: c.decisions === 0 ? 'no decisions' : `${c.overruled} of ${c.decisions}`,
		percent: c.rate === undefined ? '-' : `${Math.round(c.rate * 100)}%`
	};
}

/** The overrule rate's rows: one per class in flai's order, and the total of all decisions. */
export function overruleRows(o: Overrules): { classes: OverruleRow[]; total: OverruleRow } {
	return {
		classes: o.classes.map((c) => overruleRow(c.class, c)),
		total: overruleRow('total', o.total)
	};
}
