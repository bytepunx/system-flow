// Chart option builders: pure functions from a flai stats report to an
// ECharts option, so they are unit-testable without a DOM. One y-axis per
// chart, save the share on time beside Delivery Accuracy's errors, the share
// of exact touches beside Touches Drift's paths, and the batch sizes and
// bisections beside the Merge Queue's hours, and the hours beside Rework's
// send-backs, thin marks, legends for two or more series, tooltips everywhere.
import {
	colorFor,
	modelSlot,
	modelSymbol,
	NATURE_SLOT,
	ORDER_SLOT,
	ORDER_SYMBOL,
	STRATEGIC_SLOT,
	TYPE_SLOT,
	TYPE_SYMBOL,
	type Theme
} from './palette';
import { amount } from '$lib/planning';
import { count, dollars, type PricedBy } from '$lib/usage';
import { localDate, localTime } from '$lib/localtime';
import { kindOrder, overruleRows, type OverruleRow, type Overrules } from '$lib/strategic';
import type { Flow, Lane, LaneKind } from '$lib/lanes';
import { KIND_SLOTS, stateSlot } from '$lib/workflow';
import {
	CLAIMS_KINDS,
	COD_KINDS,
	FORECAST_KINDS,
	STRATEGIC_KINDS,
	TITLES,
	isTimerKind,
	timerName,
	timerTitle,
	type ChartKind,
	type ClaimsKind,
	type ForecastKind,
	type Kind,
	type PlanningKind
} from './catalog';

export type Distribution = {
	count: number;
	p50_seconds: number;
	p85_seconds: number;
	max_seconds: number;
	mean_seconds: number;
};
export type Summary = {
	group?: string;
	completed: number;
	cancelled: number;
	cancellation_rate: number;
	throughput_per_week: number;
	wip: number;
	cycle_time: Distribution;
	lead_time: Distribution;
	queue_time: Distribution;
	flow_efficiency: number;
	time_in_state_share: Record<string, number>;
	/** The distribution of each own timer that takes the report's type, by name (S-0752). */
	timers?: Record<string, Distribution>;
};
export type ItemMetrics = {
	id: string;
	type: string;
	nature: string;
	title: string;
	status: string;
	parent?: string;
	created: string;
	started?: string;
	completed?: string;
	lead_time_seconds?: number;
	cycle_time_seconds?: number;
	queue_time_seconds?: number;
	blocked_seconds: number;
	time_in_state_seconds: Record<string, number>;
	estimate_seconds?: number;
	estimate_error?: number;
	/** The forecast, and the errors against it and the estimate (S-0205); absent from older flai. */
	forecast_seconds?: number;
	forecast_error_seconds?: number;
	delivery_error_seconds?: number;
	estimate_error_seconds?: number;
	/** The item's agent model, `(none)` without one (ADR-0111); absent from an older flai. */
	model?: string;
	age_seconds?: number;
	usage?: ItemUsage;
	/** What its agent waited on threads while in progress, and in review (S-0205); absent when none. */
	wait_threads_seconds?: number;
	wait_review_seconds?: number;
	/**
	 * The parts of its review spent on the required checks and on the reviewers, under pull-request
	 * acceptance with kept forge state (S-0396, ADR-0168); absent otherwise and from older flai.
	 */
	wait_checks_seconds?: number;
	wait_reviewers_seconds?: number;
	/** Its waits in the merge queue that ended in the window, summed (S-0404); absent with none. */
	queue_wait_seconds?: number;
	/** Its value of each own timer that has one, by name (S-0752); absent with none. */
	timers?: Record<string, number>;
	/** Its revalidations, send-backs, and their time in the window (S-1009); absent with none. */
	rework?: ItemRework;
};
/** One of the workflow's own timers, beyond the baseline's four (S-0752, ADR-0317). */
export type Timer = {
	name: string;
	title: string;
	/** The item types it times. */
	types: string[];
	/** The items its distribution is over: those in an accepted state, or cancelled ones too. */
	counts: 'accepted' | 'closed';
};
/** The count of a set of errors and the p50 and p85 of their absolute values, absent when empty. */
export type ErrorSpread = { count: number; p50_seconds?: number; p85_seconds?: number };
/** One kind of error spread over the items that have it, in all, per nature, and per model. */
export type ErrorStats = ErrorSpread & {
	by_nature: Record<string, ErrorSpread>;
	by_model: Record<string, ErrorSpread>;
};
/** How far forecasts and estimates were from what happened, over the items done in the window. */
export type Forecasts = { forecast: ErrorStats; delivery: ErrorStats; estimate: ErrorStats };
/** The reasons a ready story is held for, as `held (…)` names them (ADR-0046, ADR-0113). */
export const HOLD_REASONS = ['overlap', 'after', 'no-touches'] as const;
export type HoldReason = (typeof HOLD_REASONS)[number];
/** The items in progress at a day's end (23:59:59 UTC), and the stories held then. */
export type ClaimsDay = {
	date: string;
	in_progress: number;
	/** Absent from a flai older than S-0214. */
	held?: number;
};
/**
 * One ISO week of the window: the seconds stories were held in it by reason, and of the stories in
 * `drift` completed in it, those whose touches were exact; the three absent when git could not be read.
 */
export type ClaimsWeek = {
	week: string;
	start: string;
	held_seconds: Record<HoldReason, number>;
	stories?: number;
	exact?: number;
	/** `exact` over `stories`; absent when `stories` is 0. */
	exact_share?: number;
};
/** How far a story's touches were from the files its commits changed (S-0205). */
export type TouchDrift = {
	id: string;
	committed: string[];
	outside: string[];
	unchanged: string[];
	outside_count: number;
	unchanged_count: number;
};
/** What claims cost in holds and parallelism, and how far touches drifted (metrics.md). */
export type Claims = {
	/** Absent when the board has no in-progress limit. */
	limit?: number;
	days: ClaimsDay[];
	/** Absent from a flai older than S-0214. */
	weeks?: ClaimsWeek[];
	/** Absent when git could not be read. */
	drift?: TouchDrift[];
};
/**
 * How long, over the window, exactly n items of the report's type were in progress at once
 * (S-0551, metrics.md § Concurrency and the ready wait).
 */
export type Concurrency = {
	window_seconds: number;
	/** The board's in-progress limit today; absent when it has none. */
	limit?: number;
	/** Entry n, from 0, is the whole seconds with exactly n in progress. */
	seconds: number[];
	/** Entry n is `seconds[n]` over `window_seconds`, so the entries sum to 1. */
	share: number[];
	/** The mean n over the seconds with one or more in progress; absent when none was. */
	mean_busy?: number;
};
/**
 * The queue time `summary.queue_time` counts at p50 and p85, under the name the board uses
 * (S-0551); the percentiles are absent when it counts none.
 */
export type ReadyWait = { count: number; p50_seconds?: number; p85_seconds?: number };
/** The conversations between stories of an ISO week, by how they began or ended (ADR-0138). */
export type ConversationCounts = {
	opened: number;
	agreed: number;
	escalated: number;
	closed_with_story: number;
};
/**
 * The conflict log's lines of an ISO week: those a trial merge found while both stories were open,
 * and those a rebase met at sync or at acceptance, each with the paths its lines name.
 */
export type ConflictCounts = {
	found: number;
	found_paths: number;
	met_sync: number;
	met_sync_paths: number;
	met_accept: number;
	met_accept_paths: number;
};
/** One ISO week of coordination; `conflicts` is absent when the conflict log could not be read. */
export type CoordinationWeek = {
	week: string;
	start: string;
	conversations: ConversationCounts;
	conflicts?: ConflictCounts;
	/** The stories started on a share in the week, and the hold each would have waited, summed. */
	shares: { started: number; held_seconds: number };
};
/** How stories coordinated, per ISO week of the window (S-0337, metrics.md § Coordination). */
export type Coordination = {
	/** Whether the conflict log could be read. */
	logged: boolean;
	weeks: CoordinationWeek[];
};
/**
 * One ISO week of the merge queue's event log: the stories it landed and sent back with their
 * queue wait, the batches it built with their size, and its bisections; a mean or a longest is 0
 * with none to take it over.
 */
export type QueueWeek = {
	week: string;
	start: string;
	landed: number;
	sent_back: number;
	wait_mean_seconds: number;
	wait_max_seconds: number;
	batches: number;
	batch_size_mean: number;
	batch_size_max: number;
	bisections: number;
};
/** The merge queue per ISO week of the window (S-0404, metrics.md § Merge queue). */
export type Queue = { weeks: QueueWeek[] };
/** Who asked for a revalidation (ADR-0396). */
export const REWORK_ASKERS = ['flai', 'orchestrator', 'operator', 'agent'] as const;
/** How a revalidation ended (ADR-0396). */
export const REWORK_OUTCOMES = ['passed', 'stopped', 'failed', 'interrupted'] as const;
/** Why a story waiting for its acceptance was sent back (ADR-0396). */
export const REWORK_CAUSES = ['conflict', 'suite', 'kluster', 'queue', 'review', 'hand'] as const;
export type ReworkCause = (typeof REWORK_CAUSES)[number];
/** The revalidations of a week: in all, by who asked, and by how they ended. */
export type Revalidations = {
	total: number;
	by: Partial<Record<(typeof REWORK_ASKERS)[number], number>>;
	outcome: Partial<Record<(typeof REWORK_OUTCOMES)[number], number>>;
};
/** The send-backs of a week or a story: in all, and by cause. */
export type SentBack = { total: number } & Partial<Record<ReworkCause, number>>;
/**
 * One ISO week of the rework section (S-1009, ADR-0396): the stories landed in it, the
 * revalidations of stories waiting for their acceptance, the send-backs by cause, the agent's
 * rework time and the machine's job time, and the stories landed with three or more
 * revalidations. A value whose source flai could not read is absent, never 0.
 */
export type ReworkWeek = {
	week: string;
	start: string;
	landed: number;
	revalidations?: Revalidations;
	revalidations_per_landed?: number;
	sent_back?: SentBack;
	rework_seconds?: number;
	job_seconds?: number;
	repeated?: { id: string; revalidations: number }[];
};
/** Rework per ISO week of the window (S-1009, metrics.md § Rework (E-0041)). */
export type Rework = { weeks: ReworkWeek[] };
/** A story's rework over the window (S-1009); each value absent where the week's is. */
export type ItemRework = {
	revalidations?: number;
	sent_back?: SentBack;
	rework_seconds?: number;
	job_seconds?: number;
};
/**
 * One ISO week of the digest section: the threads opened to the operator in it, the stories
 * completed in it, the threads per completed story, absent in a week with none completed, which
 * has no rate, how many of those threads asked what a digest entry already answered, absent in a
 * week no curator run has reached, and the curator runs that ended in it (S-0504, ADR-0204). A flai
 * older than S-0504 sends `asked_again` 0 in every week and no `curator_runs`.
 */
export type DigestWeek = {
	week: string;
	start: string;
	threads_to_operator: number;
	stories_completed: number;
	per_story?: number;
	asked_again?: number;
	curator_runs?: number;
};
/** The digest's entries now with each status, over the whole digest, not the window. */
export type DigestEntries = { active: number; compacted: number; absorbed: number };
/** The curator's runs over its whole log, and when the newest ended, absent before the first. */
export type DigestCurator = { runs: number; last_run?: string };
/**
 * The threads to the operator per completed story per week (S-0434, metrics.md § Digest). No
 * `curator` from a flai older than S-0504: unknown, not none.
 */
export type Digest = { weeks: DigestWeek[]; entries: DigestEntries; curator?: DigestCurator };
/** The per-item error fields the planning charts read. */
export type ErrorField =
	'forecast_error_seconds' | 'delivery_error_seconds' | 'estimate_error_seconds';
/** What a model spent on an item, or on the items in a window (S-0143). */
export type ModelSpend = {
	model: string;
	tokens: number;
	cost: number;
	/** Absent from a flai older than S-0163, which sends tokens_per_hour. */
	tokens_per_minute?: number;
	tokens_per_hour?: number;
	items?: number;
};
export type ItemUsage = {
	source: string;
	tokens: number;
	cost: number;
	seconds: number;
	tokens_per_minute?: number;
	tokens_per_hour?: number;
	estimated?: boolean;
	models: ModelSpend[];
	/** Absent from a flai older than S-0225. */
	strategic?: StrategicShare[];
};
/**
 * What one kind of strategic agent spent on an item, apart from its agents' figures and every
 * per-model value (S-0225, ADR-0083).
 */
export type StrategicShare = {
	kind: string;
	tokens: number;
	cost: number;
	seconds: number;
	estimated: boolean;
};
/** What strategic agents spent on the items of a set that carry it, apart from its other values. */
export type StrategicSpend = { items: number; tokens: number; cost: number; seconds: number };
/**
 * What was spent on a set of items, and what that comes to per item, per minute of agent work,
 * and per dollar; a value whose divisor is zero is absent (S-0163, ADR-0053).
 */
export type Spend = {
	items: number;
	tokens: number;
	cost: number;
	seconds: number;
	estimated?: boolean;
	/** Absent when no item of the set names a source, from a model's set, and from a flai older than S-0358. */
	priced_by?: PricedBy;
	tokens_per_item?: number;
	cost_per_item?: number;
	/** Absent from a flai older than S-0169; see minutesPerItem. */
	minutes_per_item?: number;
	tokens_per_minute?: number;
	tokens_per_dollar?: number;
};
/**
 * The mean agent minutes an item took (S-0169), worked out from the seconds when a flai older
 * than S-0169 does not send it; none when no item took agent time.
 */
export function minutesPerItem(s: Spend): number | undefined {
	if (s.minutes_per_item !== undefined) return s.minutes_per_item;
	return s.seconds > 0 && s.items > 0 ? s.seconds / 60 / s.items : undefined;
}
export type ModelShare = Spend & { model: string };
/** The items done in one bucket of time, which starts at `at`, with the running means so far. */
export type Bucket = Spend & {
	at: string;
	mean_tokens: number;
	mean_cost: number;
	models?: ModelShare[];
	/** Absent from a flai older than S-0225. */
	strategic?: StrategicSpend;
};
export type TypeSpend = Spend & {
	models: ModelShare[];
	buckets: Bucket[];
	strategic?: StrategicSpend;
};
export const BUCKETS = ['hour', 'day', 'week'] as const;
export type BucketSize = (typeof BUCKETS)[number];
/** The longest window flai lays out by the hour, in days. */
export const MAX_HOUR_WINDOW_DAYS = 31;
export const TYPES = ['epic', 'story', 'task'] as const;
export type UsageReport = {
	items: number;
	tokens: number;
	cost: number;
	seconds: number;
	estimated?: boolean;
	models: ModelSpend[];
	/** Absent from a flai older than S-0163, with spend. */
	bucket?: BucketSize;
	spend?: Record<string, TypeSpend>;
	/** Absent from a flai older than S-0225. */
	strategic?: StrategicSpend & {
		estimated: boolean;
		kinds: (StrategicSpend & { kind: string })[];
	};
};
/** The thread waits of a week that the orchestrator, a confirmation, or a timeout ended (ADR-0091, ADR-0206). */
export type WaitShare = { count: number; total_seconds: number };
/** A wait of a week summed over its items, and over their number, absent with none. */
export type WaitTotal = { total_seconds: number; mean_seconds?: number };
/**
 * One ISO week of waiting (S-0205): the items completed in it, and what their agents waited on
 * threads and in review, summed over them and over their number, absent with none. `checks` and
 * `reviewers` are parts of `review`, never taken out of it, 0 in `local` mode (S-0396).
 */
export type WaitWeek = {
	week: string;
	start: string;
	items: number;
	empty_wakes: number;
	threads: {
		total_seconds: number;
		mean_seconds?: number;
		orchestrator: WaitShare;
		confirmed: WaitShare;
		/** The waits flai serve's confirmation by timeout ended (ADR-0206); absent from a flai older than S-0502. */
		timeout?: WaitShare;
	};
	review: WaitTotal;
	/** Absent from a flai older than S-0396. */
	checks?: WaitTotal;
	reviewers?: WaitTotal;
};
/**
 * One of the longest waits of the window (S-0215, ADR-0114): a thread's, a spell in review, or,
 * under pull-request acceptance, a wait in review on the required checks or on the reviewers
 * (S-0396, ADR-0168), with its seconds in the window; `ended` and `awaited` are absent while it is
 * open, and `awaited` also when a push ended it.
 */
export type LongestWait = {
	item: string;
	kind: 'thread' | 'review' | 'checks' | 'reviewers';
	thread?: string;
	started: string;
	ended?: string;
	seconds: number;
	awaited?: string;
};
/** How long agents waited for someone else, per week of the window (S-0205). */
export type Waiting = {
	weeks: WaitWeek[];
	empty_wakes: { count: number; mean?: number };
	/** Absent from a flai older than S-0215. */
	longest?: LongestWait[];
};
/** What one kind of strategic agent spent on a day, estimated when any of its entries was. */
export type StrategicUse = { cost: number; seconds: number; estimated?: boolean };
/**
 * What the strategic agents spent on one day of the window, per kind with an entry that ended that
 * day and summed, beside the items of the report's type completed that day: the agents' mean cost
 * of those on which agents spent, strategic usage left out, and their mean cycle time, each absent
 * when none has one (S-0205).
 */
export type StrategicDay = {
	date: string;
	agents: Record<string, StrategicUse>;
	cost: number;
	seconds: number;
	completed: number;
	cost_per_item?: number;
	cycle_time_seconds?: number;
};
/**
 * Older flai builds emit null for empty lists; give every list the charts
 * iterate a value so a selection with no items draws an empty chart instead
 * of throwing (S-0045).
 */
export function normalise(r: Report): Report {
	const spend = r.usage?.spend
		? Object.fromEntries(
				Object.entries(r.usage.spend).map(([type, s]) => [
					type,
					{ ...s, models: s?.models ?? [], buckets: s?.buckets ?? [] }
				])
			)
		: undefined;
	return {
		...r,
		items: r.items ?? [],
		throughput: r.throughput ?? [],
		cfd: r.cfd ?? [],
		burnup: r.burnup ?? {},
		strategic_days: r.strategic_days ?? [],
		usage: {
			items: 0,
			tokens: 0,
			cost: 0,
			seconds: 0,
			...r.usage,
			models: r.usage?.models ?? [],
			spend
		},
		waiting: r.waiting && {
			...r.waiting,
			weeks: r.waiting.weeks ?? [],
			longest: r.waiting.longest ?? []
		},
		coordination: r.coordination && {
			...r.coordination,
			weeks: r.coordination.weeks ?? []
		},
		queue: r.queue && { ...r.queue, weeks: r.queue.weeks ?? [] },
		rework: r.rework && { ...r.rework, weeks: r.rework.weeks ?? [] },
		overrules: r.overrules && { ...r.overrules, classes: r.overrules.classes ?? [] },
		digest: r.digest && {
			...r.digest,
			weeks: r.digest.weeks ?? [],
			entries: {
				active: r.digest.entries?.active ?? 0,
				compacted: r.digest.entries?.compacted ?? 0,
				absorbed: r.digest.entries?.absorbed ?? 0
			}
		}
	};
}

export type Report = {
	generated_at: string;
	type: string;
	window_days: number;
	window_start: string;
	summary: Summary;
	groups?: Summary[];
	items: ItemMetrics[];
	throughput: { week: string; start: string; done: number; by_nature: Record<string, number> }[];
	burnup: Record<string, { date: string; scope?: number; done?: number }[]>;
	cfd: { date: string; counts: Record<string, number> }[];
	/** Absent from a flai older than S-0143. */
	usage?: UsageReport;
	/** Absent from a flai older than S-0205. */
	forecasts?: Forecasts;
	/** Absent from a flai older than S-0205. */
	claims?: Claims;
	/** Absent from a flai older than S-0551. */
	concurrency?: Concurrency;
	/** Absent from a flai older than S-0551. */
	ready_wait?: ReadyWait;
	/** Absent from a flai older than S-0205. */
	waiting?: Waiting;
	/** One per day of the window; absent from a flai older than S-0205. */
	strategic_days?: StrategicDay[];
	cost_of_delay?: CostOfDelayReport;
	/** Absent from a flai older than S-0337. */
	coordination?: Coordination;
	/** Absent when the merge queue has no event log, and from a flai older than S-0404. */
	queue?: Queue;
	/** Absent from a flai older than S-1009. */
	rework?: Rework;
	/** Absent from a flai older than S-1143. */
	overrules?: Overrules;
	/** Absent when flai cannot read the digest, and from a flai older than S-0434. */
	digest?: Digest;
	/** The workflow's own timers, in file order; absent with none, and from flai before S-0752. */
	timers?: Timer[];
};

/**
 * The cost of delay of a day: outstanding per column at its end, and what waiting cost in it; the
 * columns are the open states, as codColumns lays them out.
 */
export type CodDay = {
	date: string;
	outstanding: Record<string, number>;
	/** The items per column at the day's end without a value; absent from a flai older than S-0213. */
	without_value?: Record<string, number>;
	incurred: number;
};
/** What waiting cost in an ISO week, which starts on `start`. */
export type CodWeek = { week: string; start: string; incurred: number };
/** The orders the ready column's cost of delay is projected under (S-0213). */
export const ORDERS = ['current', 'cod', 'wsjf'] as const;
export type OrderBy = (typeof ORDERS)[number];
/** A projected pull and the cost of the stories pulled up to it; the first point has no story. */
export type OrderPoint = { at: string; id?: string; incurred: number };
export type OrderSeries = { by: OrderBy; total: number; points: OrderPoint[] };
/** The ready column's cost of delay projected from `at` until each story is pulled (S-0213). */
export type CostOrder = {
	at: string;
	horizon: string;
	series: OrderSeries[];
	saving: number;
	cheaper: Exclude<OrderBy, 'current'>;
	left_out: string[];
};
/** What waiting for the items cost, and what the pull order will cost (S-0205, S-0213). */
export type CostOfDelayReport = {
	days: CodDay[];
	weeks: CodWeek[];
	/** Absent from a flai older than S-0213. */
	order?: CostOrder;
};

// the chart catalogue lives in catalog.ts, which the rail imports without these builders (S-0484)
export {
	CHART_GROUPS,
	CLAIMS_KINDS,
	COD_KINDS,
	FLOW_KINDS,
	FORECAST_KINDS,
	KINDS,
	PLANNING_KINDS,
	STRATEGIC_KINDS,
	TITLES,
	USAGE_KINDS,
	isTimerKind,
	timerCharts,
	timerKind,
	timerName,
	timerTitle
} from './catalog';
export type {
	ChartGroupKey,
	ChartKind,
	ClaimsKind,
	ForecastKind,
	Kind,
	PlanningKind,
	TimerKind
} from './catalog';
/** The charts drawn from spend over time, which flai lays out in buckets (S-0163). */
export const SPEND_KINDS: readonly ChartKind[] = [
	'token-rate',
	'tokens-spent',
	'tokens-per-item',
	'tokens-per-dollar',
	'cost-spent',
	'cost-per-item',
	'time-per-model',
	'cost-per-model'
];
/** The charts per item, one line per item type: every type is drawn, so none is chosen. */
export const PER_ITEM_KINDS: readonly ChartKind[] = ['tokens-per-item', 'cost-per-item'];
/** The windows the charts page offers. */
export const WINDOWS = ['1d', '7d', '30d', '90d', '365d'] as const;
/** The buckets a window can be laid out in: flai lays out by the hour over 31 days or less. */
export function bucketsFor(since: string): BucketSize[] {
	const days = since.endsWith('w') ? parseInt(since) * 7 : parseInt(since);
	return BUCKETS.filter((b) => b !== 'hour' || days <= MAX_HOUR_WINDOW_DAYS);
}
/** Whether a chart is drawn from the forecast errors, and narrowed by nature and model. */
export const isForecastKind = (kind: ChartKind): kind is ForecastKind =>
	(FORECAST_KINDS as readonly string[]).includes(kind);
/** Whether a chart is drawn from `claims`. */
export const isClaimsKind = (kind: ChartKind): kind is ClaimsKind =>
	(CLAIMS_KINDS as readonly string[]).includes(kind);
/** Which of the page's controls a chart offers. */
export type Controls = {
	type: boolean;
	epic: boolean;
	bucket: boolean;
	nature: boolean;
	model: boolean;
};
/**
 * The controls a chart uses. Spend over time and waiting are summed by flai, so no epic narrows
 * them; a chart per item shows every type, so none is chosen. The forecast charts read the
 * stories, narrowed by nature and model; the chart per model shows every model, by the bucket.
 * The claims charts read the stories, which alone are held, by the day, the week, and the story,
 * as flai lays them out. flai lays the strategic charts out by the day over the report's type, so
 * only the type is chosen. Cost of delay takes the window alone, and so does the merge queue,
 * whose weeks flai counts from its event log, whatever the type, rework, whose weeks flai counts
 * from the journal and the stories' moves, and the digest, whose weeks count
 * the stories completed, whatever the type, and the overrule rate, which flai counts from every
 * thread. Concurrency is of the type chosen, over every item of
 * it, so no epic narrows it. A chart of one of the workflow's own timers is chosen as Cycle Time
 * is.
 */
export function controls(kind: ChartKind): Controls {
	if (isTimerKind(kind)) return controls('cycle-time');
	if ((STRATEGIC_KINDS as readonly Kind[]).includes(kind))
		return { type: true, epic: false, bucket: false, nature: false, model: false };
	if (
		isClaimsKind(kind) ||
		kind === 'queue' ||
		kind === 'rework' ||
		kind === 'digest' ||
		kind === 'overrule-rate'
	)
		return { type: false, epic: false, bucket: false, nature: false, model: false };
	if (isForecastKind(kind))
		return {
			type: false,
			epic: false,
			bucket: kind === 'forecast-by-model',
			nature: true,
			model: kind !== 'forecast-by-model'
		};
	const spend = SPEND_KINDS.includes(kind);
	const cod = (COD_KINDS as readonly Kind[]).includes(kind);
	return {
		// the ready column's projection is of stories, whatever the type (ADR-0112)
		type: cod ? kind !== 'cod-order' : !PER_ITEM_KINDS.includes(kind),
		epic: !cod && !spend && !['cfd', 'throughput', 'concurrency', 'agent-waiting'].includes(kind),
		bucket: spend,
		nature: false,
		model: false
	};
}
/** A bucket's name in a title: Hour, Day, Week. */
const titled = (bucket: BucketSize) => bucket[0].toUpperCase() + bucket.slice(1);
/**
 * A chart's title: the charts of what a bucket spent are named for the bucket (S-0169), and the
 * chart of a timer for the timer among those given, else by its name.
 */
export function titleOf(
	kind: ChartKind,
	bucket: BucketSize = 'day',
	timers: readonly Timer[] = []
): string {
	if (isTimerKind(kind)) {
		const name = timerName(kind);
		const timer = timers.find((x) => x.name === name);
		return timer ? timerTitle(timer) : name;
	}
	if (kind === 'tokens-spent') return `Tokens / ${titled(bucket)}`;
	if (kind === 'cost-spent') return `$ / ${titled(bucket)}`;
	return TITLES[kind];
}

/** Whether board.get named the lanes: a flai older than S-0753, or a board not read, names none. */
const hasLanes = (flow?: Flow): flow is Flow => (flow?.lanes.length ?? 0) > 0;
/** The keys of the records in the order first seen. */
const keysOf = (records: Record<string, number>[]) => [
	...new Set(records.flatMap((c) => Object.keys(c)))
];
/**
 * The states a chart stacks: the flow's lanes that `keep` keeps, in board order; with no lanes
 * known, the states the report carries, as `carried` gives them.
 */
function stackedStates(
	flow: Flow | undefined,
	keep: (lane: Lane) => boolean,
	carried: () => string[]
): string[] {
	return hasLanes(flow) ? flow.lanes.filter(keep).map((l) => l.name) : carried();
}
/** The states cumulative flow, time in state, and the share stack: every lane but cancelled. */
const flowStates = (flow: Flow | undefined, carried: () => string[]) =>
	stackedStates(flow, (l) => l.kind !== 'cancelled', carried);
/**
 * Each state's colour: the slot workflow.ts's stateSlot gives its lane by kind; with no lanes
 * known, or once the spare slots run out, the slot of its place among the states drawn.
 */
function stateColors(t: Theme, flow: Flow | undefined, states: string[]): string[] {
	return states.map((state, i) => {
		const slot = (hasLanes(flow) ? stateSlot(flow, state) : undefined) ?? i;
		return t.series[slot % t.series.length];
	});
}
/**
 * The colour a chart that stacks no lanes draws a kind of state in: the nth of the slots
 * workflow.ts's stateSlot gives that kind's lanes in board order.
 */
const kindColor = (t: Theme, kind: LaneKind, nth = 0) => t.series[KIND_SLOTS[kind][nth]];
/** An item type's plural: epics, stories, tasks. */
export const plural = (type: string) => (type === 'story' ? 'stories' : `${type}s`);
export const hours = (s: number) => Math.round((s / 3600) * 10) / 10;
export const days = (s: number) => Math.round((s / 86400) * 100) / 100;

/** Human duration for axes and tooltips. */
export function human(seconds: number): string {
	if (seconds < 3600) return `${Math.round(seconds / 60)}m`;
	if (seconds < 86400) return `${Math.round((seconds / 3600) * 10) / 10}h`;
	return `${Math.round((seconds / 86400) * 10) / 10}d`;
}

/** The window a report covers, in milliseconds, from its start to its now; none when it says neither. */
function windowOf(r: Report): { start: number; end: number } | undefined {
	const start = Date.parse(r.window_start);
	const end = Date.parse(r.generated_at);
	return Number.isNaN(start) || Number.isNaN(end) ? undefined : { start, end };
}
/** Whether an item was completed in the report's window (S-0166): the items a chart per item plots. */
function doneInWindow(r: Report, i: ItemMetrics): boolean {
	if (!i.completed) return false;
	const w = windowOf(r);
	if (!w) return true;
	const at = Date.parse(i.completed);
	return at >= w.start && at <= w.end;
}
/** The items completed in the report's window. */
export const completedIn = (r: Report) => r.items.filter((i) => doneInWindow(r, i));
const DAY_MS = 86400e3;
/** The start of the hour, the UTC day, or the ISO week from its Monday that holds a moment. */
function floorTo(ms: number, bucket: BucketSize): number {
	if (bucket === 'hour') return Math.floor(ms / 3600e3) * 3600e3;
	const day = Math.floor(ms / DAY_MS) * DAY_MS;
	return bucket === 'day' ? day : day - ((new Date(day).getUTCDay() + 6) % 7) * DAY_MS;
}
/**
 * Where a bucket's start is drawn on a time axis, which reads the local zone: an hour at its
 * moment, and a UTC day or week at the local midnight of its own date, so that its mark sits on
 * that date's tick in any zone.
 */
function place(ms: number, bucket: BucketSize): number {
	if (bucket === 'hour') return ms;
	const d = new Date(ms);
	return new Date(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate()).getTime();
}
/**
 * A time axis's ends: the report's window (S-0166), whatever the data it holds. A series by the
 * day, whose dates are drawn at their local midnights, runs from the day that holds the window's
 * start to no earlier than the day that holds now, so that its first and last points are on it.
 */
function span(r: Report, daily = false): Opt {
	const w = windowOf(r);
	if (!w) return {};
	if (!daily) return { min: w.start, max: w.end };
	const day = (ms: number) => place(floorTo(ms, 'day'), 'day');
	return { min: day(w.start), max: Math.max(w.end, day(w.end)) };
}

type Opt = Record<string, unknown>;
function base(t: Theme, extra: Opt = {}): Opt {
	return {
		backgroundColor: 'transparent',
		textStyle: { color: t.text },
		animationDuration: 300,
		grid: { left: 56, right: 24, top: 40, bottom: 48, containLabel: false },
		tooltip: {
			trigger: 'item',
			backgroundColor: t.surface,
			borderColor: t.grid,
			textStyle: { color: t.text }
		},
		...extra
	};
}
function tooltip(t: Theme, extra: Opt = {}): Opt {
	return {
		trigger: 'item',
		backgroundColor: t.surface,
		borderColor: t.grid,
		textStyle: { color: t.text },
		...extra
	};
}
function axisX(t: Theme, extra: Opt = {}): Opt {
	return {
		axisLine: { lineStyle: { color: t.grid } },
		axisLabel: { color: t.textSecondary },
		splitLine: { show: false },
		...extra
	};
}
function axisY(t: Theme, extra: Opt = {}): Opt {
	return {
		axisLine: { show: false },
		axisLabel: { color: t.textSecondary },
		splitLine: { lineStyle: { color: t.grid } },
		...extra
	};
}
function legend(t: Theme, show: boolean): Opt {
	return {
		show,
		top: 0,
		textStyle: { color: t.textSecondary },
		icon: 'circle',
		itemWidth: 10,
		itemHeight: 10
	};
}
/** A legend whose entries carry each series' own mark, where marks tell the series apart too. */
function marks(t: Theme, show: boolean): Opt {
	return { show, top: 0, textStyle: { color: t.textSecondary }, itemWidth: 14, itemHeight: 10 };
}
function refLine(t: Theme, data: Opt[], formatter: string): Opt {
	return {
		silent: true,
		symbol: 'none',
		lineStyle: { type: 'dashed', color: t.textSecondary, width: 1 },
		label: { color: t.textSecondary, formatter },
		data
	};
}

/** What a chart of durations plots: each item's seconds, and the distribution its lines mark. */
type Durations = {
	seconds: (i: ItemMetrics) => number | undefined;
	spread?: Distribution;
};
/**
 * A scatter of durations: one point per item completed in the window with a value, p50 and p85
 * reference lines from the distribution, coloured by nature (at most three groups per the
 * all-pairs rule; the rest fold into Other).
 */
function durationScatter(r: Report, t: Theme, d: Durations, epic?: string): Opt {
	const done = completedIn(r).filter(
		(i) => d.seconds(i) !== undefined && (!epic || i.parent === epic)
	);
	const natures = [...new Set(done.map((i) => i.nature))];
	const top = natures.slice(0, 3);
	const groups = [...top, ...(natures.length > 3 ? ['other'] : [])];
	const series = groups.map((g, gi) => ({
		name: g,
		type: 'scatter',
		symbolSize: 10,
		itemStyle: { color: colorFor(t, NATURE_SLOT, g, gi), borderColor: t.surface, borderWidth: 2 },
		data: done
			.filter((i) => (g === 'other' ? !top.includes(i.nature) : i.nature === g))
			.map((i) => ({
				value: [i.completed, days(d.seconds(i)!)],
				id: i.id,
				title: i.title
			})),
		markLine:
			gi === 0 && d.spread
				? refLine(
						t,
						[
							{ yAxis: days(d.spread.p50_seconds), name: 'p50' },
							{ yAxis: days(d.spread.p85_seconds), name: 'p85' }
						],
						'{b}'
					)
				: undefined
	}));
	return base(t, {
		legend: legend(t, groups.length > 1),
		tooltip: tooltip(t, {
			formatter: (p: { data: { id: string; title: string; value: [string, number] } }) =>
				`${p.data.id} ${p.data.title}<br/>${p.data.value[1]} days · ${localDate(p.data.value[0])}`
		}),
		xAxis: axisX(t, { type: 'time', ...span(r) }),
		yAxis: axisY(t, { type: 'value', name: 'days', nameTextStyle: { color: t.textSecondary } }),
		series
	});
}

/** Cycle time scatter: the baseline's cycle timer, drawn from its own fields. */
export const cycleTime = (r: Report, t: Theme, epic?: string): Opt =>
	durationScatter(
		r,
		t,
		{ seconds: (i) => i.cycle_time_seconds, spread: r.summary.cycle_time },
		epic
	);

/** The report's own timer of that name: undefined when its workflow defines none of that name. */
export const timerOf = (r: Report, name: string): Timer | undefined =>
	r.timers?.find((x) => x.name === name);
/** Whether the report's workflow defines a timer of its own of that name. */
export const hasTimer = (r: Report, name: string) => timerOf(r, name) !== undefined;
/**
 * The scatter of one of the workflow's own timers, drawn as Cycle Time is (S-0754): an unknown
 * timer has no values, so it draws an empty chart.
 */
export const timerChart = (r: Report, t: Theme, name: string, epic?: string): Opt =>
	durationScatter(
		r,
		t,
		{ seconds: (i) => i.timers?.[name], spread: r.summary.timers?.[name] },
		epic
	);

/** Burn-up: scope and done lines for the whole set or one epic. */
export function burnUp(r: Report, t: Theme, epic = 'all'): Opt {
	const pts = r.burnup[epic] ?? r.burnup.all ?? [];
	const line = (name: string, key: 'scope' | 'done', slot: number) => ({
		name,
		type: 'line',
		showSymbol: false,
		lineStyle: { width: 2, color: t.series[slot] },
		itemStyle: { color: t.series[slot] },
		data: pts.map((p) => [p.date, p[key] ?? 0])
	});
	return base(t, {
		legend: legend(t, true),
		tooltip: tooltip(t, {
			trigger: 'axis',
			axisPointer: { type: 'cross', label: { backgroundColor: t.grid, color: t.text } }
		}),
		xAxis: axisX(t, { type: 'time', ...span(r, true) }),
		yAxis: axisY(t, {
			type: 'value',
			name: plural(r.type),
			nameTextStyle: { color: t.textSecondary },
			minInterval: 1
		}),
		series: [line('scope', 'scope', 6), line('done', 'done', 2)]
	});
}

/** A state's band of a stacked area by the day, in the state's colour, with a surface-coloured seam. */
function stateBand(
	t: Theme,
	state: string,
	color: string,
	stack: string,
	data: [string, number][]
) {
	return {
		name: state,
		type: 'line',
		stack,
		showSymbol: false,
		lineStyle: { width: 2, color: t.surface },
		areaStyle: { color, opacity: 1 },
		itemStyle: { color },
		emphasis: { focus: 'series' },
		data
	};
}

/**
 * Cumulative flow: stacked areas per state, the flow's lanes but those cancelling in board order,
 * with a surface-coloured seam between bands.
 */
export function cfd(r: Report, t: Theme, flow?: Flow): Opt {
	const states = flowStates(flow, () => keysOf(r.cfd.map((d) => d.counts)));
	const colors = stateColors(t, flow, states);
	const series = states.map((st, i) =>
		stateBand(
			t,
			st,
			colors[i],
			'flow',
			r.cfd.map((d) => [d.date, d.counts[st] ?? 0])
		)
	);
	return base(t, {
		legend: legend(t, true),
		tooltip: tooltip(t, { trigger: 'axis', axisPointer: { type: 'line' } }),
		xAxis: axisX(t, { type: 'time', ...span(r, true) }),
		yAxis: axisY(t, { type: 'value', minInterval: 1 }),
		series
	});
}

/** The items of a day in time in state: the moment the UTC day starts, and those completed in it. */
type StateDay = { at: number; items: ItemMetrics[] };
/** A state's bar of a day, drawn on its date's tick, with that date as flai names the day. */
type StateBar = { value: [number, number]; ids: string[]; day: string };
/** How many names a tooltip lists before it counts the rest. */
const NAMED = 10;
/** Names for a tooltip: the first NAMED, then how many more. */
const named = (names: string[]) =>
	names.slice(0, NAMED).join(', ') +
	(names.length > NAMED ? ` and ${names.length - NAMED} more` : '');
/**
 * Time in state (S-0168): one stacked bar per UTC day of the window in which items were completed,
 * the mean hours per state of those items, on its date's tick of a time axis that spans the window;
 * the states are the flow's lanes but those cancelling, in board order.
 */
export function timeInState(r: Report, t: Theme, epic?: string, flow?: Flow): Opt {
	const byDay = new Map<number, ItemMetrics[]>();
	for (const i of completedIn(r).filter((i) => !epic || i.parent === epic)) {
		const at = floorTo(Date.parse(i.completed!), 'day');
		byDay.set(at, [...(byDay.get(at) ?? []), i]);
	}
	const daysDone: StateDay[] = [...byDay]
		.map(([at, items]) => ({ at, items }))
		.sort((a, b) => a.at - b.at);
	const mean = (items: ItemMetrics[], st: string) =>
		hours(items.reduce((n, i) => n + (i.time_in_state_seconds[st] ?? 0), 0) / items.length);
	const states = flowStates(flow, () => keysOf(r.items.map((i) => i.time_in_state_seconds ?? {})));
	const colors = stateColors(t, flow, states);
	const series = states.map((st, si) => ({
		name: st,
		type: 'bar',
		stack: 'state',
		barMaxWidth: 24,
		itemStyle: { color: colors[si], borderColor: t.surface, borderWidth: 1 },
		data: daysDone.map((d): StateBar => ({
			value: [place(d.at, 'day'), mean(d.items, st)],
			ids: d.items.map((i) => i.id),
			day: new Date(d.at).toISOString().slice(0, 10)
		}))
	}));
	return base(t, {
		legend: legend(t, true),
		tooltip: tooltip(t, {
			trigger: 'axis',
			axisPointer: { type: 'shadow' },
			formatter: (ps: { marker?: string; seriesName: string; data: StateBar }[]) => {
				const list = ps.filter((p) => p?.data);
				if (list.length === 0) return '';
				const ids = list[0].data.ids;
				const lines = list.map((p) => `${p.marker ?? ''}${p.seriesName}: ${p.data.value[1]} hours`);
				return `${list[0].data.day}, mean of ${ids.length} ${ids.length === 1 ? r.type : plural(r.type)}<br/>${named(ids)}<br/>${lines.join('<br/>')}`;
			}
		}),
		xAxis: axisX(t, {
			type: 'time',
			minInterval: DAY_MS,
			...buckets(
				r,
				'day',
				daysDone.map((d) => d.at)
			)
		}),
		yAxis: axisY(t, {
			type: 'value',
			name: 'mean hours',
			nameTextStyle: { color: t.textSecondary }
		}),
		series
	});
}

/**
 * Time-in-state share as one horizontal 100% bar (the process optimisation view), the flow's lanes
 * but those cancelling in board order.
 */
export function stateShare(r: Report, t: Theme, flow?: Flow): Opt {
	const share = r.summary.time_in_state_share ?? {};
	const states = flowStates(flow, () => keysOf([share]));
	const colors = stateColors(t, flow, states);
	return base(t, {
		grid: { left: 24, right: 24, top: 40, bottom: 24 },
		legend: legend(t, true),
		tooltip: tooltip(t, {
			formatter: (p: { seriesName: string; value: number }) =>
				`${p.seriesName}: ${Math.round(p.value * 100)}%`
		}),
		xAxis: axisX(t, {
			type: 'value',
			max: 1,
			axisLabel: { color: t.textSecondary, formatter: (v: number) => `${Math.round(v * 100)}%` }
		}),
		yAxis: axisY(t, {
			type: 'category',
			data: ['share'],
			axisLabel: { show: false },
			splitLine: { show: false }
		}),
		series: states.map((st, i) => ({
			name: st,
			type: 'bar',
			stack: 'share',
			barMaxWidth: 24,
			itemStyle: { color: colors[i], borderColor: t.surface, borderWidth: 1 },
			label: {
				show: (share[st] ?? 0) > 0.08,
				color: t.surface,
				formatter: () => `${st} ${Math.round((share[st] ?? 0) * 100)}%`
			},
			data: [share[st] ?? 0]
		}))
	});
}

/** Throughput: completed items per ISO week, stacked by nature (fixed slots). */
export function throughput(r: Report, t: Theme): Opt {
	const natures = [...new Set(r.throughput.flatMap((w) => Object.keys(w.by_nature)))].sort();
	const series = natures.map((n, i) => ({
		name: n,
		type: 'bar',
		stack: 'week',
		barMaxWidth: 24,
		itemStyle: { color: colorFor(t, NATURE_SLOT, n, i), borderColor: t.surface, borderWidth: 1 },
		data: r.throughput.map((w) => w.by_nature[n] ?? 0)
	}));
	return base(t, {
		legend: legend(t, natures.length > 1),
		tooltip: tooltip(t, { trigger: 'axis', axisPointer: { type: 'shadow' } }),
		xAxis: axisX(t, { type: 'category', data: r.throughput.map((w) => w.week) }),
		yAxis: axisY(t, {
			type: 'value',
			minInterval: 1,
			name: 'done',
			nameTextStyle: { color: t.textSecondary }
		}),
		series
	});
}

/**
 * The parts of review on the agent-waiting chart (S-0396): slots the threads, 2, and review, 7,
 * do not take, and not 1, which the charts keep for cancelled work and work over the p85.
 */
const WAIT_PART_SLOT = { checks: 6, reviewers: 3 };
/**
 * A week's hours at its Monday; null, a gap in the line, for a mean over a week with no items. The
 * seconds the tooltip names, when they are not the bar's: the whole review, beside its parts.
 */
type WaitPoint = { value: [number, number | null]; week: WaitWeek; seconds?: number };
/**
 * Agent waiting (S-0215): one stacked bar per ISO week of the window, the hours the agents of the
 * items completed in it waited on threads and in review, with the mean of both per item as a line,
 * a gap in a week with no items. flai lays out the weeks from the one that holds the window's
 * start to the one that holds now, and the axis spans them (ADR-0054). When any week has time in
 * review on the required checks or on the reviewers (S-0396), they are series of their own,
 * stacked on the rest of review, which they are parts of, so a bar's height is still the time
 * waited; the tooltip names the whole review above them, as `flai stats` prints it. Without them,
 * in `local` mode or from an older flai, the chart draws as it did.
 */
export function agentWaiting(r: Report, t: Theme): Opt {
	const weeks = r.waiting?.weeks ?? [];
	const point = (wk: WaitWeek, seconds: number | null): WaitPoint => ({
		value: [place(Date.parse(wk.start), 'week'), seconds === null ? null : seconds / 3600],
		week: wk
	});
	const bar = (
		name: string,
		color: string,
		seconds: (wk: WaitWeek) => number,
		named?: (wk: WaitWeek) => number
	) => ({
		name,
		type: 'bar',
		stack: 'waiting',
		barMaxWidth: 24,
		itemStyle: { color, borderColor: t.surface, borderWidth: 1 },
		data: weeks.map((wk) => ({
			...point(wk, seconds(wk)),
			...(named ? { seconds: named(wk) } : {})
		}))
	});
	const checks = (wk: WaitWeek) => wk.checks?.total_seconds ?? 0;
	const reviewers = (wk: WaitWeek) => wk.reviewers?.total_seconds ?? 0;
	const parts = weeks.some((wk) => checks(wk) > 0 || reviewers(wk) > 0);
	// review is the wait on review, drawn in the colour of the lane that waits on it
	const review = kindColor(t, 'waiting');
	const mean = {
		...line(t, `mean per ${r.type}`, t.textSecondary, 'emptyCircle', [], true),
		// a point between two gaps is drawn by its mark alone, so every mark shows
		showSymbol: true,
		connectNulls: false,
		data: weeks.map((wk) =>
			point(
				wk,
				wk.items > 0 ? (wk.threads.total_seconds + wk.review.total_seconds) / wk.items : null
			)
		)
	};
	const series =
		weeks.length > 0
			? [
					bar('threads', t.series[2], (wk) => wk.threads.total_seconds),
					...(parts
						? [
								bar(
									'review',
									review,
									(wk) => Math.max(0, wk.review.total_seconds - checks(wk) - reviewers(wk)),
									(wk) => wk.review.total_seconds
								),
								bar('on checks', t.series[WAIT_PART_SLOT.checks], checks),
								bar('on reviewers', t.series[WAIT_PART_SLOT.reviewers], reviewers)
							]
						: [bar('review', review, (wk) => wk.review.total_seconds)]),
					mean
				]
			: [];
	const noun = (n: number) => (n === 1 ? r.type : plural(r.type));
	const tip = (ps: { marker?: string; seriesName: string; data: WaitPoint }[]) => {
		const list = ps.filter((p) => p?.data && p.data.value[1] !== null);
		if (list.length === 0) return '';
		const wk = list[0].data.week;
		const lines = list.map(
			(p) => `${p.marker ?? ''}${p.seriesName}: ${human(p.data.seconds ?? p.data.value[1]! * 3600)}`
		);
		return `week of ${wk.start} (${wk.week}), ${wk.items} ${noun(wk.items)} done<br/>${lines.join('<br/>')}`;
	};
	return base(t, {
		...bucketAxes(
			t,
			r,
			'week',
			weeks.map((wk) => Date.parse(wk.start)),
			true,
			'hours waited',
			(v) => `${Math.round(v * 10) / 10}`,
			tip
		),
		series
	});
}

/**
 * Whether the report carries the merge queue: none without its event log, or from a flai older
 * than S-0404.
 */
export const hasQueue = (r: Report) => r.queue !== undefined;
/**
 * A week's value at its Monday; null, a gap in the line, for a mean or a longest over a week with
 * nothing to take it over, which flai sends as 0.
 */
type QueuePoint = { value: [number, number | null]; week: QueueWeek };
/**
 * Merge queue (S-0404, ADR-0177): per ISO week of the window, the mean and the longest wait in the
 * queue of the stories it landed or sent back, in hours, and on a second axis the mean size of the
 * batches it built and its bisections. A week with no story out of the queue has no wait, and one
 * with no batch no size: a gap each, not 0. flai lays out the weeks from the one that holds the
 * window's start to the one that holds now, and the axis spans them (ADR-0054).
 */
export function queueChart(r: Report, t: Theme): Opt {
	const weeks = r.queue?.weeks ?? [];
	const point = (wk: QueueWeek, v: number | null): QueuePoint => ({
		value: [place(Date.parse(wk.start), 'week'), v],
		week: wk
	});
	const out = (wk: QueueWeek) => wk.landed + wk.sent_back > 0;
	const waited = (name: string, slot: number, symbol: string, of: (wk: QueueWeek) => number) => ({
		...line(t, name, t.series[slot], symbol, []),
		showSymbol: true,
		connectNulls: false,
		data: weeks.map((wk) => point(wk, out(wk) ? of(wk) / 3600 : null))
	});
	const series =
		weeks.length > 0
			? [
					waited('mean wait', 0, 'circle', (wk) => wk.wait_mean_seconds),
					waited('longest wait', 2, 'triangle', (wk) => wk.wait_max_seconds),
					{
						...line(t, 'mean batch size', t.series[5], 'rect', []),
						showSymbol: true,
						connectNulls: false,
						yAxisIndex: 1,
						data: weeks.map((wk) => point(wk, wk.batches > 0 ? wk.batch_size_mean : null))
					},
					{
						name: 'bisections',
						type: 'bar',
						yAxisIndex: 1,
						barMaxWidth: 12,
						itemStyle: { color: t.series[3], borderColor: t.surface, borderWidth: 1 },
						data: weeks.map((wk) => point(wk, wk.bisections))
					}
				]
			: [];
	const round = (v: number) => Math.round(v * 10) / 10;
	type Hovered = { marker?: string; seriesName: string; data: QueuePoint };
	/** A point's value as its tooltip names it: a wait as a duration, a size with its batches. */
	const say = ({ seriesName, data }: Hovered) => {
		const v = data.value[1] ?? 0;
		const wk = data.week;
		if (seriesName === 'bisections') return `${v}`;
		if (seriesName !== 'mean batch size') return human(v * 3600);
		const batches = `${wk.batches} ${wk.batches === 1 ? 'batch' : 'batches'}`;
		return `${round(v)} (${batches}, largest ${wk.batch_size_max})`;
	};
	const tip = (ps: Hovered[]) => {
		const list = ps.filter((p) => p?.data);
		if (list.length === 0) return '';
		const wk = list[0].data.week;
		const shown = list.filter((p) => p.data.value[1] !== null);
		const lines = shown.map((p) => `${p.marker ?? ''}${p.seriesName}: ${say(p)}`);
		const ended = `${wk.landed} landed, ${wk.sent_back} sent back`;
		return [`week of ${wk.start} (${wk.week}), ${ended}`, ...lines].join('<br/>');
	};
	const axes = bucketAxes(
		t,
		r,
		'week',
		weeks.map((wk) => Date.parse(wk.start)),
		true,
		'hours in queue',
		(v) => `${round(v)}`,
		tip
	);
	return base(t, {
		...axes,
		// room for the counts' labels on the right
		grid: { ...axes.grid, right: 56 },
		yAxis: [
			axes.yAxis,
			axisY(t, {
				type: 'value',
				name: 'batch size, bisections',
				min: 0,
				nameTextStyle: { color: t.textSecondary, align: 'right' },
				splitLine: { show: false }
			})
		],
		series
	});
}

/** Whether the report carries the rework section: a flai older than S-1009 sends none. */
export const hasRework = (r: Report) => r.rework !== undefined;
/**
 * Each send-back cause of the rework chart, the colour slot it keeps and its name in the legend;
 * the slots left, 0 and 5, draw the two lines of hours, and the text colour the rate.
 */
const CAUSE_SERIES: Record<ReworkCause, { name: string; slot: number }> = {
	conflict: { name: 'conflict', slot: 1 },
	suite: { name: 'suite', slot: 3 },
	kluster: { name: 'kluster', slot: 6 },
	queue: { name: 'queue', slot: 2 },
	review: { name: 'review', slot: 4 },
	hand: { name: 'hand', slot: 7 }
};
const PER_LANDED = 'revalidations per landed';
const JOB_HOURS = 'job hours';
const REWORK_HOURS = 'rework hours';
/** A week's value at its Monday; null, a gap, where flai sends none. */
type ReworkPoint = { value: [number, number | null]; week: ReworkWeek };
/**
 * Rework (S-1009, ADR-0396): per ISO week of the window, bars of the send-backs of stories waiting
 * for their acceptance, stacked by cause; the revalidations per story landed as a line; and on a
 * second axis the machine's job time and the agent's rework time, in hours. A value flai sends
 * none of, a source it could not read or a rate in a week with nothing landed, is a gap, not 0.
 * flai lays out the weeks from the one that holds the window's start to the one that holds now,
 * and the axis spans them (ADR-0054).
 */
export function reworkChart(r: Report, t: Theme): Opt {
	const weeks = r.rework?.weeks ?? [];
	const point = (wk: ReworkWeek, v: number | null | undefined): ReworkPoint => ({
		value: [place(Date.parse(wk.start), 'week'), v ?? null],
		week: wk
	});
	const inHours = (s: number | undefined) => (s === undefined ? null : s / 3600);
	const hoursLine = (
		name: string,
		slot: number,
		symbol: string,
		of: (wk: ReworkWeek) => number | undefined
	) => ({
		...line(t, name, t.series[slot], symbol, []),
		showSymbol: true,
		connectNulls: false,
		yAxisIndex: 1,
		data: weeks.map((wk) => point(wk, inHours(of(wk))))
	});
	const series =
		weeks.length > 0
			? [
					...REWORK_CAUSES.map((cause) => ({
						name: CAUSE_SERIES[cause].name,
						type: 'bar',
						stack: 'sent back',
						barMaxWidth: 24,
						itemStyle: {
							color: t.series[CAUSE_SERIES[cause].slot],
							borderColor: t.surface,
							borderWidth: 1
						},
						data: weeks.map((wk) => point(wk, wk.sent_back ? (wk.sent_back[cause] ?? 0) : null))
					})),
					{
						...line(t, PER_LANDED, t.text, 'circle', []),
						showSymbol: true,
						connectNulls: false,
						data: weeks.map((wk) => point(wk, wk.revalidations_per_landed))
					},
					hoursLine(JOB_HOURS, 0, 'triangle', (wk) => wk.job_seconds),
					hoursLine(REWORK_HOURS, 5, 'rect', (wk) => wk.rework_seconds)
				]
			: [];
	type Hovered = { marker?: string; seriesName: string; data: ReworkPoint };
	/** A point's value as its tooltip names it: a count, a rate, or a duration. */
	const say = ({ seriesName, data }: Hovered) => {
		const v = data.value[1] ?? 0;
		if (seriesName === PER_LANDED) return `${Math.round(v * 100) / 100}`;
		if (seriesName === JOB_HOURS || seriesName === REWORK_HOURS) return human(v * 3600);
		return `${v}`;
	};
	const tip = (ps: Hovered[]) => {
		const list = ps.filter((p) => p?.data);
		if (list.length === 0) return '';
		const wk = list[0].data.week;
		// a cause with no send-back says nothing; a gap is left out
		const shown = list.filter(
			(p) => p.data.value[1] !== null && !(p.data.value[1] === 0 && isCause(p.seriesName))
		);
		const lines = shown.map((p) => `${p.marker ?? ''}${p.seriesName}: ${say(p)}`);
		const head = [`${wk.landed} landed`];
		const n = wk.revalidations?.total;
		if (n !== undefined) head.push(`${n} ${n === 1 ? 'revalidation' : 'revalidations'}`);
		if (wk.sent_back) head.push(`${wk.sent_back.total} sent back`);
		return [`week of ${wk.start} (${wk.week}), ${head.join(', ')}`, ...lines].join('<br/>');
	};
	const axes = bucketAxes(
		t,
		r,
		'week',
		weeks.map((wk) => Date.parse(wk.start)),
		true,
		'sent back, per landed',
		(v) => `${Math.round(v * 10) / 10}`,
		tip
	);
	return base(t, {
		...axes,
		// room for the hours' labels on the right
		grid: { ...axes.grid, right: 56 },
		yAxis: [
			{ ...axes.yAxis, min: 0 },
			axisY(t, {
				type: 'value',
				name: 'hours',
				min: 0,
				nameTextStyle: { color: t.textSecondary, align: 'right' },
				splitLine: { show: false }
			})
		],
		series
	});
}
const isCause = (name: string) => Object.values(CAUSE_SERIES).some((s) => s.name === name);
/**
 * A total with its nonzero parts in the order of `keys`, as the rework tables show it: `3 (flai 2,
 * operator 1)`; `-` when flai sends no total.
 */
export function breakdown(
	total: number | undefined,
	parts: Partial<Record<string, number>> | undefined,
	keys: readonly string[]
): string {
	if (total === undefined) return '-';
	const named = keys.flatMap((k) => (parts?.[k] ? [`${k} ${parts[k]}`] : []));
	return named.length > 0 ? `${total} (${named.join(', ')})` : `${total}`;
}
/** A story of the window's rework table: its ID, title, and state, with its rework. */
export type ReworkRow = { id: string; title: string; status: string } & ItemRework;
/**
 * The window's stories with the most revalidations, most first, then the most send-backs, then by
 * ID: at most `limit` of the items that carry `rework` (S-1009).
 */
export function reworkRows(r: Report, limit = 10): ReworkRow[] {
	const sentBack = (i: ReworkRow) => i.sent_back?.total ?? 0;
	return (r.items ?? [])
		.flatMap((i): ReworkRow[] =>
			i.rework ? [{ id: i.id, title: i.title, status: i.status, ...i.rework }] : []
		)
		.sort(
			(a, b) =>
				(b.revalidations ?? 0) - (a.revalidations ?? 0) ||
				sentBack(b) - sentBack(a) ||
				a.id.localeCompare(b.id)
		)
		.slice(0, limit);
}

/**
 * Whether the report carries the digest section: none when flai cannot read the digest, or from a
 * flai older than S-0434.
 */
export const hasDigest = (r: Report) => r.digest !== undefined;
/**
 * The digest chart's three series, the rest below and the repeats stacked on them, and the
 * curator's runs, in the three slots that stay apart for every pair in both modes.
 */
const DIGEST_SERIES = {
	rest: { name: 'other threads', slot: 6 },
	repeats: { name: 'asked again', slot: 4 },
	runs: { name: 'curator runs', slot: 5 }
} as const;
/**
 * A week's threads per completed story at its Monday, or its curator runs; null, a gap, in a week
 * with no rate, and for the repeats in a week no curator run has reached.
 */
type DigestBar = { value: [number, number | null]; threads: number; week: DigestWeek };
/** threads per story as `flai stats` prints them, to two decimals. */
const perStory = (v: number) => v.toFixed(2);
const threadCount = (n: number) => `${n} ${n === 1 ? 'thread' : 'threads'}`;
/**
 * Digest (S-0434, ADR-0200): one stacked bar per ISO week of the window, the threads opened to the
 * operator per story completed in it: the repeats, those that asked what a digest entry already
 * answered, stacked on the rest, so that a bar's height is the week's `per_story`. A week with no
 * story completed has no rate: a gap, not 0. A week no curator run has reached has no repeats
 * counted, so its repeats are a gap too and its whole bar is the rest (S-0504, ADR-0204). On a
 * second axis, the curator runs that ended in each week, drawn only when flai sends the curator: a
 * flai older than S-0504 sends none, and the chart is drawn as before. flai lays out the weeks from
 * the one that holds the window's start to the one that holds now, and the axis spans them
 * (ADR-0054).
 */
export function digestChart(r: Report, t: Theme): Opt {
	const weeks = r.digest?.weeks ?? [];
	const rated = (wk: DigestWeek) => wk.per_story !== undefined && wk.stories_completed > 0;
	/** Whether a curator run has reached the week, so that its repeats were counted. */
	const reached = (wk: DigestWeek) => wk.asked_again !== undefined;
	const at = (wk: DigestWeek) => place(Date.parse(wk.start), 'week');
	const bar = (part: 'rest' | 'repeats', threads: (wk: DigestWeek) => number | null) => ({
		name: DIGEST_SERIES[part].name,
		type: 'bar',
		stack: 'digest',
		barMaxWidth: 24,
		itemStyle: {
			color: t.series[DIGEST_SERIES[part].slot],
			borderColor: t.surface,
			borderWidth: 1
		},
		data: weeks.map((wk): DigestBar => {
			const n = threads(wk);
			const v = rated(wk) && n !== null ? n / wk.stories_completed : null;
			return { value: [at(wk), v], threads: n ?? 0, week: wk };
		})
	});
	const curated = r.digest?.curator !== undefined;
	const runs = {
		...line(t, DIGEST_SERIES.runs.name, t.series[DIGEST_SERIES.runs.slot], 'rect', []),
		showSymbol: true,
		connectNulls: false,
		yAxisIndex: 1,
		data: weeks.map((wk): DigestBar => ({
			value: [at(wk), wk.curator_runs ?? null],
			threads: 0,
			week: wk
		}))
	};
	const series =
		weeks.length > 0
			? [
					bar('rest', (wk) => Math.max(0, wk.threads_to_operator - (wk.asked_again ?? 0))),
					bar('repeats', (wk) => wk.asked_again ?? null),
					...(curated ? [runs] : [])
				]
			: [];
	type Hovered = { marker?: string; seriesName: string; data: DigestBar };
	/** A part of a bar as its tooltip names it: its threads per story, and its threads. */
	const say = ({ marker, seriesName, data }: Hovered) => {
		const rate = `${perStory(data.value[1] ?? 0)} per story`;
		return `${marker ?? ''}${seriesName}: ${rate} (${threadCount(data.threads)})`;
	};
	const tip = (ps: Hovered[]) => {
		const list = ps.filter((p) => p?.data);
		if (list.length === 0) return '';
		const wk = list[0].data.week;
		const n = wk.stories_completed;
		const asked = `${threadCount(wk.threads_to_operator)} to the operator`;
		const stories = `${n} ${n === 1 ? 'story' : 'stories'} completed`;
		const head = `week of ${wk.start} (${wk.week}), ${asked}, ${stories}`;
		const isRuns = (p: Hovered) => p.seriesName === DIGEST_SERIES.runs.name;
		const ran = list
			.filter((p) => isRuns(p) && p.data.value[1] !== null)
			.map((p) => `${p.marker ?? ''}${p.seriesName}: ${p.data.value[1]}`);
		const unmeasured = 'asked again: not measured, no curator run has reached it';
		const tail = [...(reached(wk) ? [] : [unmeasured]), ...ran];
		if (!rated(wk)) return [head, 'no story completed, so no rate', ...tail].join('<br/>');
		// a repeat bar is a gap, so left out, in a week no curator run has reached
		const bars = list.filter((p) => !isRuns(p) && p.data.value[1] !== null);
		return [head, `${perStory(wk.per_story!)} per story`, ...bars.map(say), ...tail].join('<br/>');
	};
	const axes = bucketAxes(
		t,
		r,
		'week',
		weeks.map((wk) => Date.parse(wk.start)),
		true,
		'threads per story',
		(v) => `${Math.round(v * 100) / 100}`,
		tip
	);
	if (!curated) return base(t, { ...axes, series });
	return base(t, {
		...axes,
		// room for the runs' labels on the right
		grid: { ...axes.grid, right: 56 },
		yAxis: [
			axes.yAxis,
			axisY(t, {
				type: 'value',
				name: 'curator runs',
				min: 0,
				minInterval: 1,
				nameTextStyle: { color: t.textSecondary, align: 'right' },
				splitLine: { show: false }
			})
		],
		series
	});
}

/** Every model the report names, in order of name. */
export function models(r: Report): string[] {
	const names = new Set<string>();
	for (const i of r.items) for (const m of i.usage?.models ?? []) names.add(m.model);
	for (const m of r.usage?.models ?? []) names.add(m.model);
	return [...names].sort();
}
/** A model's colour: its family's fixed slot, whichever models a report or a filter leaves. */
function modelColor(t: Theme, model: string): string {
	return t.series[modelSlot(model)];
}
/** The items completed in the window that carry usage, of an epic when one is chosen. */
export const withUsage = (r: Report, epic?: string) =>
	completedIn(r).filter(
		(i) => i.usage && i.usage.models.length > 0 && (!epic || i.parent === epic)
	);
/** The same, with the items only strategic agents spent on: the items $ / Item draws (ADR-0083). */
export const withCost = (r: Report, epic?: string) =>
	completedIn(r).filter(
		(i) =>
			i.usage &&
			(i.usage.models.length > 0 || (i.usage.strategic ?? []).length > 0) &&
			(!epic || i.parent === epic)
	);

/** The series flai laid out for a type; none from a flai older than S-0163. */
export function bucketsOf(r: Report, type: string = r.type): Bucket[] {
	return r.usage?.spend?.[type]?.buckets ?? [];
}
/** Whether the report carries spend over time at all. */
export const hasSpend = (r: Report) => r.usage?.spend !== undefined;
const bucketSize = (r: Report): BucketSize => r.usage?.bucket ?? 'day';
/** A bucket as a reader names it: the hour in the local zone, the day or the week by its own date. */
export function bucketLabel(at: string, bucket: BucketSize): string {
	if (bucket === 'hour') return localTime(at);
	const day = at.slice(0, 10);
	return bucket === 'week' ? `week of ${day}` : day;
}
const share = (b: Bucket, model: string) => (b.models ?? []).find((m) => m.model === model);
/** The models that spent anything in the series, in order of name. */
function modelsIn(buckets: Bucket[]): string[] {
	const names = new Set<string>();
	for (const b of buckets) for (const m of b.models ?? []) names.add(m.model);
	return [...names].sort();
}
const ALL = 'all models';
/**
 * The series of what strategic agents spent, on the cost charts only: apart from the models, and
 * estimated, since every charge is apportioned (S-0225, ADR-0083).
 */
const STRATEGIC = 'strategic';
const strategicColor = (t: Theme) => t.series[STRATEGIC_SLOT];
/** What strategic agents spent on an item, every kind summed, to four decimals as flai rounds it. */
export const strategicCost = (i: ItemMetrics) =>
	Math.round((i.usage?.strategic ?? []).reduce((n, s) => n + s.cost, 0) * 1e4) / 1e4;

/**
 * A bucket's point, drawn where `place` puts the bucket's start `at`; its cost is estimated in
 * part, or all of it is, as strategic spend is.
 */
type Point = { value: [number, number]; at: string; items: number; estimated?: boolean | 'all' };
/** A bucket's point of `v`, over `items`, estimated as `estimated` says. */
const pointAt = (
	at: string,
	bucket: BucketSize,
	v: number,
	items = 0,
	estimated?: boolean | 'all'
): Point => ({ value: [place(Date.parse(at), bucket), v], at, items, estimated });
type Hover = { marker?: string; seriesName: string; data: Point };
/** The tooltip of a chart over time: the bucket, then each series with its value and items. */
function hover(bucket: BucketSize, say: (v: number) => string, per: string) {
	return (ps: Hover | Hover[]) => {
		const list = (Array.isArray(ps) ? ps : [ps]).filter((p) => p?.data);
		if (list.length === 0) return '';
		const lines = list.map((p) => {
			const d = p.data;
			const of = per && d.items > 0 ? ` over ${d.items} ${d.items === 1 ? 'item' : 'items'}` : '';
			const est =
				d.estimated === 'all' ? ' (estimated)' : d.estimated ? ' (estimated in part)' : '';
			return `${p.marker ?? ''}${p.seriesName}: ${say(d.value[1])}${per}${of}${est}`;
		});
		return `${bucketLabel(list[0].data.at, bucket)}<br/>${lines.join('<br/>')}`;
	};
}
const BUCKET_MS: Record<BucketSize, number> = {
	hour: 3600e3,
	day: DAY_MS,
	week: 7 * DAY_MS
};
/**
 * The ends of a time axis of buckets: the report's window (S-0166), from the bucket that holds its
 * start to the one that holds its now, with half a bucket either side so that the mark of each is
 * whole. A report without a window runs from a bucket before the first drawn to one after the last.
 * The buckets' starts `at` are flai's; each is drawn where `place` puts it.
 */
function buckets(r: Report, bucket: BucketSize, at: number[]): Opt {
	const size = BUCKET_MS[bucket];
	const w = windowOf(r);
	const x = (ms: number) => place(ms, bucket);
	if (w)
		return {
			min: x(floorTo(w.start, bucket)) - size / 2,
			max: x(floorTo(w.end, bucket)) + size / 2
		};
	return at.length > 0 ? { min: x(Math.min(...at)) - size, max: x(Math.max(...at)) + size } : {};
}
/** The axes of a chart of flai's spend buckets, in the report's bucket. */
function overTime(
	t: Theme,
	r: Report,
	series: { data: Point[] }[],
	name: string,
	say: (v: number) => string,
	per: string
) {
	const bucket = bucketSize(r);
	return bucketAxes(
		t,
		r,
		bucket,
		series.flatMap((s) => s.data.map((d) => Date.parse(d.at))),
		series.length > 1,
		name,
		say,
		hover(bucket, say, per)
	);
}
/**
 * What the charts over time share: a time axis in the local zone on which each bucket is drawn
 * where `place` puts it; it spans the window as `buckets` has it, or the buckets' starts `at` drawn
 * without one, and its ticks are no finer than a bucket.
 */
function bucketAxes(
	t: Theme,
	r: Report,
	bucket: BucketSize,
	at: number[],
	several: boolean,
	name: string,
	say: (v: number) => string,
	formatter: unknown
) {
	return {
		// room for the legend above the axis name, which a legend of four would run into
		grid: { left: 64, right: 24, top: 64, bottom: 48, containLabel: false },
		legend: marks(t, several),
		tooltip: tooltip(t, {
			trigger: 'axis',
			axisPointer: { type: 'line', lineStyle: { color: t.textSecondary, width: 1 } },
			formatter
		}),
		xAxis: axisX(t, { type: 'time', minInterval: BUCKET_MS[bucket], ...buckets(r, bucket, at) }),
		yAxis: axisY(t, {
			type: 'value',
			name,
			nameTextStyle: { color: t.textSecondary, align: 'left' },
			axisLabel: { color: t.textSecondary, formatter: say }
		})
	};
}
function line(
	t: Theme,
	name: string,
	color: string,
	symbol: string,
	data: Point[],
	dashed = false
) {
	return {
		name,
		type: 'line',
		showSymbol: data.length < 40,
		symbol,
		symbolSize: 9,
		lineStyle: { width: 2, color, type: dashed ? 'dashed' : 'solid' },
		itemStyle: { color, borderColor: t.surface, borderWidth: 2 },
		data
	};
}

/**
 * One line per model over time, of a value each bucket has per model; with two models or more,
 * a dashed line for all of them together.
 */
function perModel(
	r: Report,
	t: Theme,
	pick: (s: Spend) => number | undefined,
	name: string,
	say: (v: number) => string,
	per: string
): Opt {
	const buckets = bucketsOf(r);
	const names = modelsIn(buckets);
	const bucket = bucketSize(r);
	const points = (of: (b: Bucket) => Spend | undefined): Point[] =>
		buckets.flatMap((b) => {
			const s = of(b);
			const v = s && pick(s);
			return s && v !== undefined ? [pointAt(b.at, bucket, v, s.items, s.estimated)] : [];
		});
	const series = names.map((m) =>
		line(
			t,
			m,
			modelColor(t, m),
			modelSymbol(m),
			points((b) => share(b, m))
		)
	);
	if (names.length > 1)
		series.push(
			line(
				t,
				ALL,
				t.textSecondary,
				'emptyCircle',
				points((b) => b),
				true
			)
		);
	return base(t, { ...overTime(t, r, series, name, say, per), series });
}

/**
 * Token rate: per model, the tokens per minute of agent work over the items done in each bucket
 * (S-0163: an hour of agent work is longer than an item takes).
 */
export const tokenRate = (r: Report, t: Theme) =>
	perModel(
		r,
		t,
		(s) => s.tokens_per_minute,
		'tokens per agent minute',
		count,
		' tokens per minute'
	);

/** Tokens per dollar: per model, the tokens a dollar bought over the items done in each bucket. */
export const tokensPerDollar = (r: Report, t: Theme) =>
	perModel(r, t, (s) => s.tokens_per_dollar, 'tokens per US dollar', count, ' tokens per dollar');

/**
 * What each bucket spent, stacked by model, with the running mean per bucket as a line: tokens
 * per day, or cost per day. Cost per day stacks what strategic agents spent on top, as a series
 * of its own, when any bucket has it; the running mean stays the agents' (S-0225).
 */
function spentOverTime(r: Report, t: Theme, what: 'tokens' | 'cost'): Opt {
	const buckets = bucketsOf(r);
	const names = modelsIn(buckets);
	const bucket = bucketSize(r);
	const say = what === 'tokens' ? count : dollars;
	const bar = (name: string, color: string, data: Point[]) => ({
		name,
		type: 'bar',
		stack: 'spent',
		barMaxWidth: 24,
		itemStyle: { color, borderColor: t.surface, borderWidth: 1 },
		data
	});
	const bars = names.map((m) =>
		bar(
			m,
			modelColor(t, m),
			buckets.map((b): Point => {
				const s = share(b, m);
				return pointAt(b.at, bucket, s?.[what] ?? 0, s?.items ?? 0, s?.estimated);
			})
		)
	);
	if (what === 'cost' && buckets.some((b) => (b.strategic?.cost ?? 0) > 0))
		bars.push(
			bar(
				STRATEGIC,
				strategicColor(t),
				buckets.map((b): Point => {
					const c = b.strategic?.cost ?? 0;
					return pointAt(b.at, bucket, c, b.strategic?.items ?? 0, c > 0 ? 'all' : undefined);
				})
			)
		);
	const mean = line(
		t,
		`mean per ${bucket}`,
		t.textSecondary,
		'none',
		buckets.map((b) => pointAt(b.at, bucket, what === 'tokens' ? b.mean_tokens : b.mean_cost)),
		true
	);
	const series = buckets.length > 0 ? [...bars, { ...mean, showSymbol: false }] : [];
	return base(t, {
		...overTime(t, r, series, what === 'tokens' ? 'tokens' : 'US dollars', say, ''),
		series
	});
}
export const tokensSpent = (r: Report, t: Theme) => spentOverTime(r, t, 'tokens');
export const costSpent = (r: Report, t: Theme) => spentOverTime(r, t, 'cost');

/** What an item took on average in each bucket: one line per item type. */
function perItem(r: Report, t: Theme, what: 'tokens' | 'cost'): Opt {
	const pick = (s: Spend) => (what === 'tokens' ? s.tokens_per_item : s.cost_per_item);
	const bucket = bucketSize(r);
	const series = TYPES.filter((type) => bucketsOf(r, type).some((b) => b.items > 0)).map((type) =>
		line(
			t,
			type,
			colorFor(t, TYPE_SLOT, type, 0),
			TYPE_SYMBOL[type],
			bucketsOf(r, type).flatMap((b): Point[] => {
				const v = pick(b);
				return v !== undefined ? [pointAt(b.at, bucket, v, b.items, b.estimated)] : [];
			})
		)
	);
	return base(t, {
		...overTime(
			t,
			r,
			series,
			what === 'tokens' ? 'tokens per item' : 'US dollars per item',
			what === 'tokens' ? count : dollars,
			what === 'tokens' ? ' tokens each' : ' each'
		),
		series
	});
}
export const tokensPerItem = (r: Report, t: Theme) => perItem(r, t, 'tokens');
export const costPerItem = (r: Report, t: Theme) => perItem(r, t, 'cost');
/**
 * Avg. Time / Model (S-0169): per model, the mean agent time an item of the report's type took,
 * over the items done in each bucket that the model worked on.
 */
export const timePerModel = (r: Report, t: Theme) =>
	perModel(r, t, minutesPerItem, `agent minutes per ${r.type}`, (m) => human(m * 60), ' each');
/**
 * Avg. Cost / Model (S-0169): per model, the mean dollars an item of the report's type took over
 * the items done in each bucket that the model worked on.
 */
export const costPerModel = (r: Report, t: Theme) =>
	perModel(r, t, (s) => s.cost_per_item, `US dollars per ${r.type}`, dollars, ' each');

/** One row of a spend chart's table: a bucket, and whose spend in it the row is. */
export type SpendRow = Spend & { at: string; of: string; mean_tokens?: number; mean_cost?: number };
/**
 * What a chart over time plots, as rows: per item, each bucket of each item type in which items
 * were done; otherwise each such bucket of the report's type, whole, with its running means,
 * and then per model, and for cost per bucket what strategic agents spent in it (S-0225), which
 * may be all a bucket holds. Newest first.
 */
export function spendRows(r: Report, kind: ChartKind): SpendRow[] {
	const rows: SpendRow[] = [];
	const put = (b: Bucket, of: string, s: Spend, means: boolean) =>
		rows.push({
			...s,
			at: b.at,
			of,
			mean_tokens: means ? b.mean_tokens : undefined,
			mean_cost: means ? b.mean_cost : undefined
		});
	if (PER_ITEM_KINDS.includes(kind)) {
		for (const type of TYPES)
			for (const b of bucketsOf(r, type)) if (b.items > 0) put(b, type, b, false);
	} else {
		for (const b of bucketsOf(r)) {
			const { models, strategic, ...whole } = b;
			if (b.items > 0) {
				put(b, models && models.length > 1 ? ALL : r.type, whole, true);
				for (const m of models ?? []) put(b, m.model, m, false);
			}
			if (kind === 'cost-spent' && strategic && strategic.items > 0)
				put(b, STRATEGIC, { ...strategic, estimated: true }, false);
		}
	}
	// newest bucket first; within a bucket, the order the rows were put in
	const seq = new Map(rows.map((row, i) => [row, i]));
	return rows.sort((a, b) => (a.at !== b.at ? (a.at < b.at ? 1 : -1) : seq.get(a)! - seq.get(b)!));
}

/**
 * Cost: one bar per completed item with usage, in order of completion, stacked by model, with
 * what strategic agents spent on it on top as a series of its own (S-0225); an item on which only
 * they spent has that alone. An item whose cost is estimated in part, or that carries strategic
 * spend, which is estimated, carries an asterisk on its label and says so in the tooltip, where
 * the total is the agents' and the strategic spend stays apart from it.
 */
export function cost(r: Report, t: Theme, epic?: string): Opt {
	const all = models(r);
	const done = withCost(r, epic).sort((a, b) =>
		a.completed! < b.completed! ? -1 : a.completed! > b.completed! ? 1 : 0
	);
	const present = all.filter((name) =>
		done.some((i) => i.usage!.models.some((m) => m.model === name))
	);
	const bar = (name: string, color: string, data: number[]) => ({
		name,
		type: 'bar',
		stack: 'cost',
		barMaxWidth: 24,
		itemStyle: { color, borderColor: t.surface, borderWidth: 1 },
		data
	});
	const series = present.map((name) =>
		bar(
			name,
			modelColor(t, name),
			done.map((i) => i.usage!.models.find((m) => m.model === name)?.cost ?? 0)
		)
	);
	const strategic = done.map(strategicCost);
	if (strategic.some((c) => c > 0)) series.push(bar(STRATEGIC, strategicColor(t), strategic));
	const planned = (i: ItemMetrics) => (i.usage!.strategic ?? []).some((s) => s.estimated);
	return base(t, {
		legend: legend(t, series.length > 1),
		tooltip: tooltip(t, {
			trigger: 'axis',
			axisPointer: { type: 'shadow' },
			formatter: (ps: { dataIndex: number; seriesName: string; value: number }[]) => {
				const i = done[ps[0]?.dataIndex ?? 0];
				if (!i) return '';
				const lines = ps
					.filter((p) => p.value > 0 && p.seriesName !== STRATEGIC)
					.map((p) => `${p.seriesName}: ${dollars(p.value)}`);
				const agents =
					i.usage!.models.length > 0
						? `${lines.join('<br/>')}<br/>total ${dollars(i.usage!.cost)}${i.usage!.estimated ? ' (estimated in part)' : ''}`
						: 'no agent spend';
				const s = strategicCost(i);
				const apart =
					s > 0 ? `<br/>${STRATEGIC}: ${dollars(s)}${planned(i) ? ' (estimated)' : ''}` : '';
				return `${i.id} ${i.title}<br/>${agents}${apart}`;
			}
		}),
		xAxis: axisX(t, {
			type: 'category',
			data: done.map((i) => (i.usage!.estimated || planned(i) ? `${i.id}*` : i.id)),
			axisLabel: { color: t.textSecondary, rotate: done.length > 12 ? 45 : 0 }
		}),
		yAxis: axisY(t, {
			type: 'value',
			name: 'US dollars',
			nameTextStyle: { color: t.textSecondary }
		}),
		series
	});
}

/** The model of an item whose agent names none, and of every item from a flai before ADR-0111. */
export const NO_MODEL = '(none)';
/** The model an item's errors are grouped under (ADR-0111). */
export const modelOf = (i: ItemMetrics) => i.model ?? NO_MODEL;
/** The nature and the model a planning chart is narrowed to; neither when absent. */
export type ErrorFilter = { nature?: string; model?: string };
/** The errors each forecast chart plots. */
export const ERRORS_OF: Record<ForecastKind, readonly ErrorField[]> = {
	'forecast-accuracy': ['forecast_error_seconds', 'estimate_error_seconds'],
	'delivery-accuracy': ['delivery_error_seconds'],
	'forecast-by-model': ['forecast_error_seconds']
};
/** The items done, not cancelled, in the report's window: those flai spreads the errors over. */
export const doneIn = (r: Report) => completedIn(r).filter((i) => i.status === 'done');
/** Whether an item is of the filter's nature and model. */
const passes = (i: ItemMetrics, f: ErrorFilter) =>
	(!f.nature || i.nature === f.nature) && (!f.model || modelOf(i) === f.model);
/**
 * The natures and the models of the items done in the window that carry an error a planning chart
 * plots, in order of name: what its nature and model selects offer; none for a claims chart, which
 * plots no error.
 */
export function errorFacets(
	report: Report,
	kind: PlanningKind
): { natures: string[]; models: string[] } {
	const fields: readonly ErrorField[] = isForecastKind(kind) ? ERRORS_OF[kind] : [];
	const items = doneIn(normalise(report)).filter((i) => fields.some((f) => i[f] !== undefined));
	return {
		natures: [...new Set(items.map((i) => i.nature))].sort(),
		models: [...new Set(items.map(modelOf))].sort()
	};
}
/** The nearest-rank percentile of values sorted ascending, as flai works it out (rank at least 1). */
export function percentile(sorted: readonly number[], p: number): number {
	return sorted[Math.max(1, Math.ceil((p / 100) * sorted.length)) - 1];
}
/** The count and the p50 and p85 of the absolute values of errors, as flai spreads them. */
export function spreadOf(errors: readonly number[]): ErrorSpread {
	if (errors.length === 0) return { count: 0 };
	const sorted = errors.map(Math.abs).sort((a, b) => a - b);
	return {
		count: sorted.length,
		p50_seconds: percentile(sorted, 50),
		p85_seconds: percentile(sorted, 85)
	};
}
/**
 * The spread of an error under a filter: flai's own, in all, per nature, or per model, so that the
 * figures match `flai stats --json`; under both, worked out from the errors shown.
 */
export function spreadFor(
	r: Report,
	which: keyof Forecasts,
	f: ErrorFilter,
	shown: readonly number[]
): ErrorSpread | undefined {
	const s = r.forecasts?.[which];
	if (f.nature && f.model) return spreadOf(shown);
	if (f.nature) return s?.by_nature?.[f.nature];
	if (f.model) return s?.by_model?.[f.model];
	return s;
}
/** A signed duration for axes and tooltips: later or longer than forecast is positive. */
export const humanSigned = (seconds: number) =>
	seconds < 0 ? `-${human(-seconds)}` : `+${human(seconds)}`;
type ErrorPoint = { value: [string, number]; id: string; title: string };
/** One point per item that carries the error: x completed, y the error in seconds. */
const errorPoints = (items: ItemMetrics[], field: ErrorField): ErrorPoint[] =>
	items.flatMap((i): ErrorPoint[] => {
		const e = i[field];
		return e === undefined ? [] : [{ value: [i.completed!, e], id: i.id, title: i.title }];
	});
/** The p50 and p85 of a spread either side of zero, in seconds over `unit`: the reference lines. */
function band(s: ErrorSpread | undefined, unit = 1): Opt[] {
	const at: [string, number | undefined][] = [
		['p50', s?.p50_seconds],
		['p85', s?.p85_seconds]
	];
	return at.flatMap(([name, v]) =>
		v === undefined ? [] : [v / unit, -v / unit].map((yAxis) => ({ yAxis, name }))
	);
}
/**
 * Forecast accuracy (S-0212): one point per story done in the window with a forecast, x completed,
 * y the forecast error; the estimate error as a second series. The p50 and p85 of the absolute
 * forecast error are drawn either side of zero, the band in which half and 85% of the errors fall.
 */
export function forecastAccuracy(r: Report, t: Theme, f: ErrorFilter = {}): Opt {
	const items = doneIn(r).filter((i) => passes(i, f));
	const forecast = errorPoints(items, 'forecast_error_seconds');
	const estimate = errorPoints(items, 'estimate_error_seconds');
	const s = spreadFor(
		r,
		'forecast',
		f,
		forecast.map((p) => p.value[1])
	);
	const lines = band(s);
	const scatter = (name: string, color: string, symbol: string, data: ErrorPoint[]) => ({
		name,
		type: 'scatter',
		symbol,
		symbolSize: 10,
		itemStyle: { color, borderColor: t.surface, borderWidth: 2 },
		data
	});
	const series = [
		{
			...scatter('forecast error', t.series[0], 'circle', forecast),
			markLine: lines.length > 0 ? refLine(t, lines, '{b}') : undefined
		},
		scatter('estimate error', t.series[3], 'triangle', estimate)
	].filter((x) => x.data.length > 0);
	return base(t, {
		legend: marks(t, series.length > 1),
		tooltip: tooltip(t, {
			formatter: (p: { seriesName: string; data: ErrorPoint }) =>
				`${p.data.id} ${p.data.title}<br/>${p.seriesName}: ${humanSigned(p.data.value[1])} · ${localDate(p.data.value[0])}`
		}),
		xAxis: axisX(t, { type: 'time', ...span(r) }),
		yAxis: axisY(t, {
			type: 'value',
			name: 'actual minus forecast',
			nameTextStyle: { color: t.textSecondary, align: 'left' },
			axisLabel: { color: t.textSecondary, formatter: humanSigned }
		}),
		series
	});
}
const DAY_S = 86400;
/**
 * One ISO week of the delivery-accuracy chart: the stories with a delivery forecast done in it,
 * how many of them on or before the forecast date, and that as a share, absent when none was.
 */
export type OnTimeWeek = {
	week: string;
	start: string;
	count: number;
	on_time: number;
	share?: number;
};
/** The ISO week, as flai names it (2026-W32), that starts on a Monday at a moment in UTC. */
function isoWeek(monday: number): string {
	const thursday = monday + 3 * DAY_MS;
	const year = new Date(thursday).getUTCFullYear();
	const week = Math.floor((thursday - Date.UTC(year, 0, 1)) / BUCKET_MS.week) + 1;
	return `${year}-W${String(week).padStart(2, '0')}`;
}
/**
 * The share of the stories done in the window with a delivery forecast, of the filter's nature and
 * model, delivered on or before the forecast date, per ISO week from the one that holds the
 * window's start to the one that holds now (ADR-0054); none from a report without a window.
 */
export function onTimeShare(report: Report, f: ErrorFilter = {}): OnTimeWeek[] {
	const r = normalise(report);
	const w = windowOf(r);
	if (!w) return [];
	const weeks = new Map<number, OnTimeWeek>();
	for (let m = floorTo(w.start, 'week'); m <= w.end; m += BUCKET_MS.week)
		weeks.set(m, {
			week: isoWeek(m),
			start: new Date(m).toISOString().slice(0, 10),
			count: 0,
			on_time: 0
		});
	for (const i of doneIn(r)) {
		const e = i.delivery_error_seconds;
		const week = weeks.get(floorTo(Date.parse(i.completed!), 'week'));
		if (e === undefined || !week || !passes(i, f)) continue;
		week.count += 1;
		if (e <= 0) week.on_time += 1;
	}
	return [...weeks.values()].map((wk) =>
		wk.count > 0 ? { ...wk, share: wk.on_time / wk.count } : wk
	);
}
/** A share as a whole percentage. */
const percent = (v: number) => `${Math.round(v * 100)}%`;
/** Where a week's share is drawn: the middle of the part of the week from `start` in the window. */
function midWeek(w: { start: number; end: number }, start: string): number {
	const from = Date.parse(start);
	return (Math.max(from, w.start) + Math.min(from + BUCKET_MS.week, w.end)) / 2;
}
/** A week's share on the time axis; null, a gap in the line, for a week without any. */
type SharePoint = OnTimeWeek & { value: [number, number | null] };
/**
 * Delivery accuracy (S-0212): one point per story done in the window with a delivery forecast,
 * x completed, y the days it was delivered after the forecast date, early below zero, with the p50
 * and p85 of the absolute delivery error either side of zero. On a second axis, the share of those
 * stories delivered on or before the forecast date per ISO week, drawn at the middle of the part of
 * the week in the window; a week without any is a gap.
 */
export function deliveryAccuracy(r: Report, t: Theme, f: ErrorFilter = {}): Opt {
	const items = doneIn(r).filter((i) => passes(i, f));
	const errors = errorPoints(items, 'delivery_error_seconds');
	const late = errors.map((p): ErrorPoint => ({
		...p,
		value: [p.value[0], p.value[1] / DAY_S]
	}));
	const s = spreadFor(
		r,
		'delivery',
		f,
		errors.map((p) => p.value[1])
	);
	const lines = band(s, DAY_S);
	const w = windowOf(r);
	const weeks = w
		? onTimeShare(r, f).map((wk): SharePoint => ({
				...wk,
				value: [midWeek(w, wk.start), wk.share ?? null]
			}))
		: [];
	const shares = weeks.some((wk) => wk.share !== undefined) ? weeks : [];
	const series = [
		{
			name: 'delivery error',
			type: 'scatter',
			symbolSize: 10,
			itemStyle: { color: t.series[0], borderColor: t.surface, borderWidth: 2 },
			data: late,
			markLine: lines.length > 0 ? refLine(t, lines, '{b}') : undefined
		},
		{
			name: 'on time per week',
			type: 'line',
			yAxisIndex: 1,
			connectNulls: false,
			symbol: 'emptyCircle',
			symbolSize: 8,
			lineStyle: { width: 2, color: t.series[2] },
			itemStyle: { color: t.series[2] },
			data: shares
		}
	].filter((x) => x.data.length > 0);
	const name = { color: t.textSecondary, align: 'left' };
	return base(t, {
		// room for the legend above the axis names, and for the share's labels on the right
		grid: { left: 56, right: 56, top: 64, bottom: 48, containLabel: false },
		legend: marks(t, series.length > 1),
		tooltip: tooltip(t, {
			formatter: (p: { seriesName: string; data: ErrorPoint | SharePoint }) => {
				const d = p.data;
				if (!('week' in d))
					return `${d.id} ${d.title}<br/>${p.seriesName}: ${humanSigned(d.value[1] * DAY_S)} · ${localDate(d.value[0])}`;
				const of =
					d.share === undefined
						? 'no story with a delivery forecast'
						: `${d.on_time} of ${d.count} on or before the forecast date (${percent(d.share)})`;
				return `week of ${d.start} (${d.week})<br/>${of}`;
			}
		}),
		xAxis: axisX(t, { type: 'time', ...span(r) }),
		yAxis: [
			axisY(t, {
				type: 'value',
				name: 'days after forecast date',
				nameTextStyle: name,
				axisLabel: { color: t.textSecondary, formatter: (v: number) => humanSigned(v * DAY_S) }
			}),
			axisY(t, {
				type: 'value',
				name: 'on time',
				min: 0,
				max: 1,
				nameTextStyle: { ...name, align: 'right' },
				splitLine: { show: false },
				axisLabel: { color: t.textSecondary, formatter: percent }
			})
		],
		series
	});
}
/**
 * A model's p50 absolute forecast error in a bucket, drawn where `place` puts the bucket's start
 * `at`, over the stories done in it; null, a gap in the line, for a bucket without any.
 */
type ModelBucket = { value: [number, number | null]; at: string; count: number };
/** The starts of the buckets from the one holding the window's start to the one holding now. */
function bucketStarts(w: { start: number; end: number }, bucket: BucketSize): number[] {
	const at: number[] = [];
	for (let b = floorTo(w.start, bucket); b <= w.end; b += BUCKET_MS[bucket]) at.push(b);
	return at;
}
/**
 * Forecast error per model (S-0212): one line per model, with a point per bucket of the report's
 * size in which stories of that model with a forecast were done in the window, at the p50 of their
 * absolute forecast error as flai works it out; a bucket without any is a gap, not 0. Narrowed by
 * nature only: the chart shows every model, each in its fixed colour and mark.
 */
export function forecastByModel(r: Report, t: Theme, f: ErrorFilter = {}): Opt {
	const bucket = bucketSize(r);
	const byModel = new Map<string, Map<number, number[]>>();
	for (const i of doneIn(r)) {
		const e = i.forecast_error_seconds;
		if (e === undefined || !passes(i, { nature: f.nature })) continue;
		const at = floorTo(Date.parse(i.completed!), bucket);
		const of = byModel.get(modelOf(i)) ?? new Map<number, number[]>();
		of.set(at, [...(of.get(at) ?? []), e]);
		byModel.set(modelOf(i), of);
	}
	const w = windowOf(r);
	const drawn = [...byModel.values()].flatMap((of) => [...of.keys()]);
	const starts = w ? bucketStarts(w, bucket) : [...new Set(drawn)].sort((a, b) => a - b);
	const series = [...byModel.keys()].sort().map((m) => {
		const of = byModel.get(m)!;
		const data = starts.map((at): ModelBucket => {
			const errors = of.get(at) ?? [];
			return {
				value: [place(at, bucket), spreadOf(errors).p50_seconds ?? null],
				at: new Date(at).toISOString(),
				count: errors.length
			};
		});
		// a point between two gaps is drawn by its mark alone, so every mark shows
		return { ...line(t, m, modelColor(t, m), modelSymbol(m), []), showSymbol: true, data };
	});
	const noun = (n: number) => (n === 1 ? r.type : plural(r.type));
	const tip = (ps: { marker?: string; seriesName: string; data: ModelBucket }[]) => {
		const list = ps.filter((p) => p?.data && p.data.value[1] !== null);
		if (list.length === 0) return '';
		const lines = list.map((p) => {
			const n = p.data.count;
			return `${p.marker ?? ''}${p.seriesName}: p50 ${human(p.data.value[1]!)} over ${n} ${noun(n)}`;
		});
		return `${bucketLabel(list[0].data.at, bucket)}<br/>${lines.join('<br/>')}`;
	};
	return base(t, {
		...bucketAxes(
			t,
			r,
			bucket,
			starts,
			series.length > 1,
			'p50 absolute forecast error',
			human,
			tip
		),
		series
	});
}
/** One story of a planning chart's table: its forecast, its cycle time, and its errors. */
export type ForecastRow = {
	id: string;
	title: string;
	completed: string;
	nature: string;
	model: string;
	forecast_seconds?: number;
	cycle_time_seconds?: number;
	forecast_error_seconds?: number;
	delivery_error_seconds?: number;
	estimate_error_seconds?: number;
};
const ERROR_FIELDS: readonly ErrorField[] = [
	'forecast_error_seconds',
	'delivery_error_seconds',
	'estimate_error_seconds'
];
/**
 * The rows of a planning chart's table: the stories done in the window with a forecast, delivery,
 * or estimate error, of the filter's nature and model, newest first.
 */
export function forecastRows(report: Report, f: ErrorFilter = {}): ForecastRow[] {
	return doneIn(normalise(report))
		.filter((i) => passes(i, f) && ERROR_FIELDS.some((e) => i[e] !== undefined))
		.sort((a, b) => Date.parse(b.completed!) - Date.parse(a.completed!))
		.map((i) => ({
			id: i.id,
			title: i.title,
			completed: i.completed!,
			nature: i.nature,
			model: modelOf(i),
			forecast_seconds: i.forecast_seconds,
			cycle_time_seconds: i.cycle_time_seconds,
			forecast_error_seconds: i.forecast_error_seconds,
			delivery_error_seconds: i.delivery_error_seconds,
			estimate_error_seconds: i.estimate_error_seconds
		}));
}

/** Whether the report carries what the claims charts are drawn from: a flai older than S-0214 does not. */
export const hasClaims = (r: Report) => r.claims?.weeks !== undefined;
type DayPoint = [string, number | null];
/**
 * Parallelism (S-0214): per day of the window, the items in progress at its end as a line and the
 * stories held then as a second, with the board's in-progress limit as a flat dashed line, none
 * when the board has no limit.
 */
export function parallelism(r: Report, t: Theme): Opt {
	const days = r.claims?.days ?? [];
	const limit = r.claims?.limit;
	const daily = (name: string, color: string, data: DayPoint[], dashed = false) => ({
		name,
		type: 'line',
		showSymbol: false,
		lineStyle: { width: dashed ? 1 : 2, color, type: dashed ? 'dashed' : 'solid' },
		itemStyle: { color },
		data
	});
	const series = [
		daily(
			'in progress',
			kindColor(t, 'active'),
			days.map((d) => [d.date, d.in_progress])
		),
		// a held story waits in the queue it is pulled from, the second, and is drawn in its colour
		daily(
			'held',
			kindColor(t, 'queue', 1),
			days.map((d) => [d.date, d.held ?? null])
		)
	];
	if (limit !== undefined)
		series.push(
			daily(
				'limit',
				t.textSecondary,
				days.map((d) => [d.date, limit]),
				true
			)
		);
	return base(t, {
		legend: legend(t, true),
		tooltip: tooltip(t, { trigger: 'axis', axisPointer: { type: 'line' } }),
		xAxis: axisX(t, { type: 'time', ...span(r, true) }),
		yAxis: axisY(t, {
			type: 'value',
			name: plural(r.type),
			nameTextStyle: { color: t.textSecondary },
			minInterval: 1
		}),
		series
	});
}
/** A bar of the concurrency chart: n's share of the window as a percent to a tenth, with its seconds. */
type ConcurrencyBar = { value: number | null; n: number; seconds: number };
/**
 * What the concurrency chart states under its bars: the mean while busy to one decimal, as
 * `flai stats` prints it, and the ready wait's p50 and p85 in hours; each left out when flai sends
 * none.
 */
function concurrencyFigures(r: Report): string[] {
	const mean = r.concurrency?.mean_busy;
	const { count = 0, p50_seconds: p50, p85_seconds: p85 } = r.ready_wait ?? {};
	const waited = count > 0 && p50 !== undefined && p85 !== undefined;
	return [
		...(mean !== undefined ? [`mean ${mean.toFixed(1)} while busy`] : []),
		...(waited ? [`ready wait p50 ${hours(p50)}h · p85 ${hours(p85)}h`] : [])
	];
}
/**
 * Concurrency (S-0551, ADR-0231): one bar per n, from 0, the share of the window in which exactly
 * n items of the report's type were in progress at once, as a percent. For stories, the only type
 * the in-progress limit applies to, the bars above the limit are a series of their own, past the
 * limit, in the colour the charts keep for work over its bound. Under the bars, the mean while
 * busy and the ready wait at p50 and p85.
 */
export function concurrencyChart(r: Report, t: Theme): Opt {
	const c = r.concurrency;
	const share = c?.share ?? [];
	const limit = r.type === 'story' ? c?.limit : undefined;
	const past = (n: number) => limit !== undefined && n > limit;
	const split = share.some((_, n) => past(n));
	const bars = (name: string, color: string, shown: (n: number) => boolean) => ({
		name,
		type: 'bar',
		stack: 'concurrency',
		barMaxWidth: 24,
		itemStyle: { color, borderColor: t.surface, borderWidth: 1 },
		data: share.map((s, n): ConcurrencyBar => {
			// a tenth of a percent is finer than a bar can show
			const value = shown(n) ? Math.round(s * 1000) / 10 : null;
			return { value, n, seconds: c?.seconds[n] ?? 0 };
		})
	});
	const busy = kindColor(t, 'active');
	const series =
		share.length === 0
			? []
			: split
				? [
						bars('within the limit', busy, (n) => !past(n)),
						bars('past the limit', t.series[1], past)
					]
				: [bars('in progress', busy, () => true)];
	const types = plural(r.type);
	return base(t, {
		legend: legend(t, series.length > 1),
		tooltip: tooltip(t, {
			formatter: (p: { data: ConcurrencyBar }) => {
				const { n, seconds } = p.data;
				const what = `${n} ${n === 1 ? r.type : types} in progress`;
				const beyond = past(n) ? `, past the limit of ${limit}` : '';
				return `${what}${beyond}<br/>${percent(share[n])} of the window (${human(seconds)})`;
			}
		}),
		xAxis: axisX(t, {
			type: 'category',
			data: share.map((_, n) => `${n}`),
			name: [`${types} in progress at once`, ...concurrencyFigures(r)].join(' · '),
			nameLocation: 'middle',
			nameGap: 30,
			nameTextStyle: { color: t.textSecondary }
		}),
		yAxis: axisY(t, {
			type: 'value',
			min: 0,
			name: '% of the window',
			nameTextStyle: { color: t.textSecondary },
			axisLabel: { color: t.textSecondary, formatter: (v: number) => `${v}%` }
		}),
		series
	});
}
/** A bar of the overrule rate chart: a class's rate in percent to a tenth, null without decisions. */
type OverruleBar = { value: number | null; row: OverruleRow };
/** The chart width, in pixels, under which nine classes' names no longer fit side by side. */
const OVERRULE_NARROW = 900;
/**
 * Overrule Rate (S-1143, ADR-0438): one bar per class of decision, in flai's order, the share of
 * the delegate's decisions of the class that the operator overruled, as a percent, with its counts
 * under its name, so that no rate stands alone. A class with no decisions has no bar and says so.
 * A dashed line at the rate of all decisions, labelled with their counts. On a narrow chart the
 * names and counts stand upright, so that none is left out.
 */
export function overruleRate(r: Report, t: Theme): Opt {
	const rows = r.overrules && overruleRows(r.overrules);
	const classes = rows?.classes ?? [];
	const total = rows?.total;
	// a tenth of a percent is finer than a bar can show
	const inPercent = (rate: number) => Math.round(rate * 1000) / 10;
	const data = classes.map((row): OverruleBar => {
		const value = row.rate === undefined ? null : inPercent(row.rate);
		return { value, row };
	});
	const overall = total?.rate === undefined ? undefined : inPercent(total.rate);
	// an axis is scaled to its bars, not to its line: with no bar above the line, it ends past it
	const highest = Math.max(0, ...data.map((d) => d.value ?? 0));
	const top =
		overall !== undefined && overall >= highest
			? Math.min(100, (Math.floor(overall / 10) + 1) * 10)
			: undefined;
	const markLine =
		total && overall !== undefined
			? {
					...refLine(
						t,
						[{ yAxis: overall, name: `all decisions ${total.counts} · ${total.percent}` }],
						'{b}'
					),
					// on the surface's colour, since the label can lie over a bar
					label: {
						color: t.textSecondary,
						backgroundColor: t.surface,
						padding: [2, 4],
						formatter: '{b}',
						position: 'insideEndTop'
					}
				}
			: undefined;
	const bars = {
		name: 'overruled',
		type: 'bar',
		barMaxWidth: 48,
		// no border: around a bar of 0 it would rub out the axis
		itemStyle: { color: t.series[0] },
		data,
		markLine
	};
	return base(t, {
		legend: legend(t, false),
		tooltip: tooltip(t, {
			formatter: (p: { data: OverruleBar }) => {
				const { name, counts, percent: rate } = p.data.row;
				return `${name}<br/>${counts} overruled (${rate})`;
			}
		}),
		xAxis: axisX(t, {
			type: 'category',
			data: classes.map((c) => `${c.name}\n${c.counts}`),
			axisLabel: { color: t.textSecondary, interval: 0, lineHeight: 14 }
		}),
		yAxis: axisY(t, {
			type: 'value',
			min: 0,
			max: top,
			minInterval: 1,
			name: '% overruled',
			nameTextStyle: { color: t.textSecondary },
			axisLabel: { color: t.textSecondary, formatter: (v: number) => `${v}%` }
		}),
		series: data.length > 0 ? [bars] : [],
		media: [
			{
				query: { maxWidth: OVERRULE_NARROW },
				option: { grid: { bottom: 104 }, xAxis: { axisLabel: { rotate: 90 } } }
			},
			// what a chart made wide again goes back to
			{ option: { grid: { bottom: 48 }, xAxis: { axisLabel: { rotate: 0 } } } }
		]
	});
}
/**
 * Each reason's series on the hold-time chart: its name, `no-touches` as the empty claim it is,
 * and its colour, of the three slots that stay apart for every pair in both modes.
 */
const HOLD_SERIES: Record<HoldReason, { name: string; slot: number }> = {
	overlap: { name: 'overlap', slot: 6 },
	after: { name: 'after', slot: 4 },
	'no-touches': { name: 'empty claim', slot: 5 }
};
/** A reason's hours held in a week, on its Monday's tick, with its seconds for the tooltip. */
type HoldBar = { value: [number, number]; seconds: number; week: string; start: string };
/**
 * Hold time (S-0214): one bar per ISO week of the window, the hours stories were held in it,
 * stacked by the one reason each hold is named by (ADR-0113), so that a bar's height is the time held.
 */
export function holdTime(r: Report, t: Theme): Opt {
	const weeks = r.claims?.weeks ?? [];
	const series = HOLD_REASONS.map((reason) => ({
		name: HOLD_SERIES[reason].name,
		type: 'bar',
		stack: 'held',
		barMaxWidth: 24,
		itemStyle: {
			color: t.series[HOLD_SERIES[reason].slot],
			borderColor: t.surface,
			borderWidth: 1
		},
		data: weeks.map((wk): HoldBar => {
			const seconds = wk.held_seconds[reason] ?? 0;
			return {
				value: [place(Date.parse(wk.start), 'week'), seconds / 3600],
				seconds,
				week: wk.week,
				start: wk.start
			};
		})
	}));
	return base(t, {
		legend: legend(t, true),
		tooltip: tooltip(t, {
			trigger: 'axis',
			axisPointer: { type: 'shadow' },
			formatter: (ps: { marker?: string; seriesName: string; data: HoldBar }[]) => {
				const list = ps.filter((p) => p?.data);
				if (list.length === 0) return '';
				const { week, start } = list[0].data;
				const held = list.reduce((n, p) => n + p.data.seconds, 0);
				const lines = list.map((p) => `${p.marker ?? ''}${p.seriesName}: ${human(p.data.seconds)}`);
				return `week of ${start} (${week}), ${human(held)} held<br/>${lines.join('<br/>')}`;
			}
		}),
		xAxis: axisX(t, {
			type: 'time',
			minInterval: BUCKET_MS.week,
			...buckets(
				r,
				'week',
				weeks.map((wk) => Date.parse(wk.start))
			)
		}),
		yAxis: axisY(t, {
			type: 'value',
			name: 'hours held',
			nameTextStyle: { color: t.textSecondary }
		}),
		series
	});
}
/** Whether the report carries coordination: a flai older than S-0337 sends none. */
export const hasCoordination = (r: Report) => r.coordination !== undefined;
/** What Coordination states beside it: the stories started on a share, and the hold they saved. */
export type ShareTotals = { started: number; held_seconds: number };
/**
 * The sums of `shares.started` and `shares.held_seconds` over the weeks of the window; none from a
 * flai older than S-0337.
 */
export function shareTotals(r: Report): ShareTotals | undefined {
	if (!r.coordination) return undefined;
	return (r.coordination.weeks ?? []).reduce(
		(n, wk) => ({
			started: n.started + wk.shares.started,
			held_seconds: n.held_seconds + wk.shares.held_seconds
		}),
		{ started: 0, held_seconds: 0 }
	);
}
/** A week's count on its Monday's tick, with what its tooltip adds after the count. */
type CoordPoint = { value: [number, number]; week: string; start: string; detail?: string };
/**
 * Each conversation series of the coordination chart: how they began or ended, a mark each so the
 * four lines are told apart by more than colour, and opened, the count the others come out of, in
 * the text colour.
 */
const CONVERSATION_SERIES: {
	key: keyof ConversationCounts;
	name: string;
	slot?: number;
	symbol: string;
}[] = [
	{ key: 'opened', name: 'opened', symbol: 'circle' },
	{ key: 'agreed', name: 'agreed', slot: 5, symbol: 'rect' },
	{ key: 'escalated', name: 'escalated', slot: 3, symbol: 'triangle' },
	{ key: 'closed_with_story', name: 'closed with story', slot: 6, symbol: 'diamond' }
];
const pathCount = (n: number) => `${n} ${n === 1 ? 'path' : 'paths'}`;
/**
 * Coordination (S-0337, ADR-0138): per ISO week of the window, bars of the conflicts a trial merge
 * found while both stories were open against those a rebase met late, at sync or at acceptance,
 * and a line each for the conversations between stories opened, agreed, escalated, and closed with
 * their story. Without the conflict log, `logged` false, it draws the conversations alone.
 */
export function coordinationChart(r: Report, t: Theme): Opt {
	const weeks = r.coordination?.weeks ?? [];
	const logged = r.coordination?.logged !== false;
	const point = (wk: CoordinationWeek, n: number, detail?: string): CoordPoint => ({
		value: [place(Date.parse(wk.start), 'week'), n],
		week: wk.week,
		start: wk.start,
		detail
	});
	const bar = (name: string, color: string, of: (wk: CoordinationWeek) => CoordPoint) => ({
		name,
		type: 'bar',
		barMaxWidth: 12,
		itemStyle: { color, borderColor: t.surface, borderWidth: 1 },
		data: weeks.map(of)
	});
	const conflicts = logged
		? [
				bar('found early', t.series[2], (wk) => {
					const c = wk.conflicts;
					return point(wk, c?.found ?? 0, pathCount(c?.found_paths ?? 0));
				}),
				bar('met late', t.series[1], (wk) => {
					const c = wk.conflicts;
					const sync = c?.met_sync ?? 0;
					const accept = c?.met_accept ?? 0;
					const n = (c?.met_sync_paths ?? 0) + (c?.met_accept_paths ?? 0);
					return point(
						wk,
						sync + accept,
						`${sync} at sync, ${accept} at acceptance, ${pathCount(n)}`
					);
				})
			]
		: [];
	const conversations = CONVERSATION_SERIES.map((s) => {
		const color = s.slot === undefined ? t.text : t.series[s.slot];
		return {
			...line(t, s.name, color, s.symbol, []),
			showSymbol: true,
			data: weeks.map((wk) => point(wk, wk.conversations[s.key]))
		};
	});
	const tip = (ps: { marker?: string; seriesName: string; data: CoordPoint }[]) => {
		const list = ps.filter((p) => p?.data);
		if (list.length === 0) return '';
		const { week, start } = list[0].data;
		const lines = list.map((p) => {
			const d = p.data;
			return `${p.marker ?? ''}${p.seriesName}: ${d.value[1]}${d.detail ? ` (${d.detail})` : ''}`;
		});
		return `week of ${start} (${week})<br/>${lines.join('<br/>')}`;
	};
	const axes = bucketAxes(
		t,
		r,
		'week',
		weeks.map((wk) => Date.parse(wk.start)),
		true,
		'per week',
		(v) => `${v}`,
		tip
	);
	return base(t, {
		...axes,
		yAxis: { ...axes.yAxis, minInterval: 1 },
		series: [...conflicts, ...conversations]
	});
}
/** A story of the touches-drift chart: its drift as flai reports it, and its title and completion. */
export type DriftedStory = TouchDrift & { title: string; completed: string };
/**
 * The stories of `claims.drift` done in the window, cancelled ones left out, in order of
 * completion: those the touches-drift chart draws; none when git could not be read.
 */
export function driftedIn(report: Report): DriftedStory[] {
	const r = normalise(report);
	const done = new Map(doneIn(r).map((i) => [i.id, i]));
	return (r.claims?.drift ?? [])
		.flatMap((d): DriftedStory[] => {
			const i = done.get(d.id);
			return i ? [{ ...d, title: i.title, completed: i.completed! }] : [];
		})
		.sort((a, b) => Date.parse(a.completed) - Date.parse(b.completed));
}
/** A story's count of paths of one kind of drift, at its completion, with the paths it counts. */
type DriftBar = { value: [string, number]; id: string; title: string; paths: string[] };
/** A week's share of exact touches; null, a gap in the line, for a week without such a story. */
type ExactPoint = ClaimsWeek & { value: [number, number | null] };
/**
 * Touches drift (S-0214): per story of `claims.drift` done in the window, at its completion, the
 * files its commits changed outside its touches and the touches no commit changed, stacked. On a
 * second axis, the share of the stories done in each ISO week whose touches were exact, drawn at
 * the middle of the part of the week in the window; a week without any is a gap.
 */
export function touchesDrift(r: Report, t: Theme): Opt {
	const stories = driftedIn(r);
	const w = windowOf(r);
	const weeks = w
		? (r.claims?.weeks ?? []).map((wk): ExactPoint => ({
				...wk,
				value: [midWeek(w, wk.start), wk.exact_share ?? null]
			}))
		: [];
	const shares = weeks.some((wk) => wk.exact_share !== undefined) ? weeks : [];
	const bar = (name: string, slot: number, of: (s: DriftedStory) => [number, string[]]) => ({
		name,
		type: 'bar',
		stack: 'drift',
		barMaxWidth: 24,
		itemStyle: { color: t.series[slot], borderColor: t.surface, borderWidth: 1 },
		data: stories.map((s): DriftBar => {
			const [n, paths] = of(s);
			return { value: [s.completed, n], id: s.id, title: s.title, paths };
		})
	});
	const series = [
		bar('outside its touches', 4, (s) => [s.outside_count, s.outside]),
		bar('touches unchanged', 6, (s) => [s.unchanged_count, s.unchanged]),
		{
			name: 'exact touches per week',
			type: 'line',
			yAxisIndex: 1,
			connectNulls: false,
			symbol: 'emptyCircle',
			symbolSize: 8,
			lineStyle: { width: 2, color: t.series[5] },
			itemStyle: { color: t.series[5] },
			data: shares
		}
	].filter((x) => x.data.length > 0);
	const noun = (n: number) => (n === 1 ? r.type : plural(r.type));
	const name = { color: t.textSecondary, align: 'left' };
	return base(t, {
		// room for the legend above the axis names, and for the share's labels on the right
		grid: { left: 56, right: 56, top: 64, bottom: 48, containLabel: false },
		legend: marks(t, series.length > 1),
		tooltip: tooltip(t, {
			formatter: (p: { seriesName: string; data: DriftBar | ExactPoint }) => {
				const d = p.data;
				if ('id' in d) {
					const paths = d.paths.length > 0 ? `<br/>${named(d.paths)}` : '';
					return `${d.id} ${d.title} · ${localDate(d.value[0])}<br/>${p.seriesName}: ${d.value[1]}${paths}`;
				}
				const of =
					d.exact_share === undefined
						? `no ${r.type} done`
						: `${d.exact} of ${d.stories} ${noun(d.stories ?? 0)} with exact touches (${percent(d.exact_share)})`;
				return `week of ${d.start} (${d.week})<br/>${of}`;
			}
		}),
		xAxis: axisX(t, { type: 'time', ...span(r) }),
		yAxis: [
			axisY(t, {
				type: 'value',
				name: 'paths',
				minInterval: 1,
				nameTextStyle: name
			}),
			axisY(t, {
				type: 'value',
				name: 'exact touches',
				min: 0,
				max: 1,
				nameTextStyle: { ...name, align: 'right' },
				splitLine: { show: false },
				axisLabel: { color: t.textSecondary, formatter: percent }
			})
		],
		series
	});
}

/**
 * The kinds of strategic usage the days carry under `agents`, a series each on the strategic charts
 * and a column each in their table, in flai's order (ADR-0249): the planner, the orchestrator, the
 * analyzer, and the curator, then every other role by name.
 */
export const strategicKinds = (days: StrategicDay[]): string[] =>
	kindOrder(days.flatMap((d) => Object.keys(d.agents ?? {})));
/**
 * A built-in strategic agent's fixed slot: the planner, the orchestrator, and the analyzer the
 * three that stay apart from each other in both modes for every pair, as the item types' do, and
 * the curator the next.
 */
const AGENT_SLOT: Record<string, number> = { planner: 6, orchestrator: 5, analyzer: 4, curator: 3 };
/** The slots the other roles take in turn, by name, after the built-in agents' (ADR-0249 §7). */
const ROLE_SLOTS = [2, 1, 0, 7];
/**
 * Each kind's palette slot among `kinds`: a built-in agent's own, and each other role, in the order
 * `kinds` has them, the next of `ROLE_SLOTS`, around again past the last.
 */
export function strategicSlots(kinds: string[]): Record<string, number> {
	const others = kinds.filter((k) => AGENT_SLOT[k] === undefined);
	return Object.fromEntries(
		kinds.map((k) => [k, AGENT_SLOT[k] ?? ROLE_SLOTS[others.indexOf(k) % ROLE_SLOTS.length]])
	);
}
/** A strategic day's moment: the start of its UTC day, drawn on its date's tick. */
const dayOf = (d: StrategicDay) => `${d.date}T00:00:00Z`;
/**
 * One bar series per kind of strategic usage, of `only` those when given, with an entry in the
 * window, in flai's order and in the colour each has among every kind the window carries, stacked,
 * with a bar on every day, 0 on a day it has none, estimated as its entries were.
 */
function agentBars(
	t: Theme,
	days: StrategicDay[],
	value: (u: StrategicUse) => number,
	only?: string
) {
	const kinds = strategicKinds(days);
	const slots = strategicSlots(kinds);
	return kinds
		.filter((k) => only === undefined || k === only)
		.map((k) => ({
			name: k,
			type: 'bar',
			stack: 'strategic',
			barMaxWidth: 24,
			itemStyle: { color: colorFor(t, slots, k, 0), borderColor: t.surface, borderWidth: 1 },
			data: days.map((d): Point => {
				const u = d.agents[k];
				return pointAt(dayOf(d), 'day', u ? value(u) : 0, 0, u?.estimated);
			})
		}));
}
/** What the strategic agents spent over the window against what the agents spent per item. */
export type StrategicRatio = {
	/** The sum of `strategic_days[].cost`. */
	cost: number;
	/** The sum of `strategic_days[].completed`. */
	completed: number;
	/** `cost` over `completed`. */
	cost_per_item: number;
	/** The agents' mean cost per item over the window: `usage.cost` over `usage.items`. */
	agent_cost_per_item: number;
	/** `cost_per_item` over `agent_cost_per_item`. */
	share: number;
};
/**
 * The ratio Strategic Cost states (S-0216): what the strategic agents spent over the window per
 * item of the report's type completed in it, as a share of the agents' mean cost per item, the
 * figure `flai stats` prints beside it; none when nothing was completed or agents spent nothing.
 */
export function strategicRatio(report: Report): StrategicRatio | undefined {
	const r = normalise(report);
	const days = r.strategic_days ?? [];
	const cost = Math.round(days.reduce((n, d) => n + d.cost, 0) * 1e4) / 1e4;
	const completed = days.reduce((n, d) => n + d.completed, 0);
	const u = r.usage!;
	if (completed === 0 || u.items === 0 || u.cost === 0) return undefined;
	const perItem = cost / completed;
	const agent = u.cost / u.items;
	return {
		cost,
		completed,
		cost_per_item: perItem,
		agent_cost_per_item: agent,
		share: perItem / agent
	};
}
/**
 * Strategic Cost (S-0216): one bar per day of the window, what each kind of strategic usage, each
 * role by name (ADR-0249), spent that day stacked, a kind's estimated in part when any of its
 * entries was. On
 * the same axis, the agents' mean cost per item completed that day, with no point on a day without
 * one, and a dashed line at what the strategic agents spent per item completed over the window,
 * labelled with its share of the agents' mean cost per item.
 */
export function strategicCostByDay(r: Report, t: Theme): Opt {
	const days = r.strategic_days ?? [];
	const bars = agentBars(t, days, (u) => u.cost);
	const mean = line(
		t,
		`mean per ${r.type}`,
		t.text,
		'circle',
		days.flatMap((d): Point[] =>
			d.cost_per_item === undefined ? [] : [pointAt(dayOf(d), 'day', d.cost_per_item)]
		)
	);
	const ratio = strategicRatio(r);
	const stated = ratio && {
		...refLine(
			t,
			[{ yAxis: ratio.cost_per_item, name: `strategic per ${r.type} ${percent(ratio.share)}` }],
			'{b}'
		),
		label: { color: t.textSecondary, formatter: '{b}', position: 'insideEndTop' }
	};
	const series = days.length > 0 ? [...bars, { ...mean, markLine: stated }] : [];
	return base(t, {
		...bucketAxes(
			t,
			r,
			'day',
			days.map((d) => Date.parse(dayOf(d))),
			series.length > 1,
			'US dollars',
			dollars,
			hover('day', dollars, '')
		),
		series
	});
}
/** A strategic day of a table, with what the agents of the items done that day waited. */
export type StrategicRow = StrategicDay & {
	/**
	 * The mean over those items of `wait_threads_seconds` plus `wait_review_seconds`, a missing wait
	 * counted as 0; absent when none was done that day.
	 */
	wait_seconds?: number;
};
/**
 * The strategic days with their mean waiting (S-0216), over the items `completed` counts: done, not
 * cancelled, by the UTC day of their completion, so the window's first day whole, as flai counts
 * them, where `completedIn` starts at the window's start.
 */
export function strategicRows(report: Report): StrategicRow[] {
	const r = normalise(report);
	const waits = new Map<string, number[]>();
	for (const i of r.items) {
		if (i.status !== 'done' || !i.completed) continue;
		const day = new Date(i.completed).toISOString().slice(0, 10);
		const wait = (i.wait_threads_seconds ?? 0) + (i.wait_review_seconds ?? 0);
		waits.set(day, [...(waits.get(day) ?? []), wait]);
	}
	return r.strategic_days!.map((d) => {
		const w = waits.get(d.date);
		return w ? { ...d, wait_seconds: w.reduce((n, s) => n + s, 0) / w.length } : d;
	});
}
/** Hours on an axis and in a tooltip, to a tenth. */
const inHours = (h: number) => `${Math.round(h * 10) / 10}h`;
/**
 * Strategic Use (S-0216): one bar per day of the window, the hours each kind of strategic usage,
 * each role by name (ADR-0249), worked that day stacked, in Strategic Cost's order and colours, a
 * kind's estimated in part when any of its entries was.
 * On the same axis, in hours, the mean cycle time and the mean waiting of the items done that day,
 * with no point on a day without one.
 */
export function strategicUseByDay(r: Report, t: Theme): Opt {
	const rows = strategicRows(r);
	const bars = agentBars(t, rows, (u) => u.seconds / 3600);
	const mean = (
		name: string,
		color: string,
		symbol: string,
		of: (d: StrategicRow) => number | undefined
	) =>
		line(
			t,
			`${name} per ${r.type}`,
			color,
			symbol,
			rows.flatMap((d): Point[] => {
				const s = of(d);
				return s === undefined ? [] : [pointAt(dayOf(d), 'day', s / 3600)];
			})
		);
	const series =
		rows.length > 0
			? [
					...bars,
					mean('mean cycle time', t.text, 'circle', (d) => d.cycle_time_seconds),
					mean('mean waiting', t.textSecondary, 'diamond', (d) => d.wait_seconds)
				]
			: [];
	return base(t, {
		...bucketAxes(
			t,
			r,
			'day',
			rows.map((d) => Date.parse(dayOf(d))),
			series.length > 1,
			'hours',
			inHours,
			hover('day', inHours, '')
		),
		series
	});
}
/** What a role's page draws of it per day: what it spent, or the hours it worked. */
export type RoleMeasure = 'cost' | 'use';
/**
 * A role's own cost or use per day (ADR-0249 §7), for its page: one bar per day of the window, what
 * the role spent that day or the hours it worked, in the colour the strategic charts give it over
 * the same window, estimated in part when any of its entries was. None when it has no entry in it.
 */
export function roleByDay(r: Report, t: Theme, kind: string, measure: RoleMeasure): Opt {
	const days = r.strategic_days ?? [];
	const cost = measure === 'cost';
	const say = cost ? dollars : inHours;
	const series = agentBars(t, days, (u) => (cost ? u.cost : u.seconds / 3600), kind);
	return base(t, {
		...bucketAxes(
			t,
			r,
			'day',
			days.map((d) => Date.parse(dayOf(d))),
			false,
			cost ? 'US dollars' : 'hours',
			say,
			hover('day', say, '')
		),
		series
	});
}

/** Whether the report carries cost of delay at all: a flai older than S-0205 sends none. */
export const hasCostOfDelay = (r: Report) => r.cost_of_delay !== undefined;
/** Whether it carries the pull order's projection: a flai older than S-0213 sends none. */
export const hasOrder = (r: Report) => r.cost_of_delay?.order !== undefined;
const codDays = (r: Report) => r.cost_of_delay?.days ?? [];
const round2 = (n: number) => Math.round(n * 100) / 100;

/**
 * The items without a cost of delay value now, per column: the last day's count. None from a flai
 * older than S-0213, or from a report without days.
 */
export function withoutValueNow(r: Report): Record<string, number> | undefined {
	const days = codDays(r);
	return days[days.length - 1]?.without_value;
}

/**
 * The columns cost of delay is laid out in (S-0205): the flow's open lanes, neither accepting nor
 * cancelling, in board order; with no lanes known, the columns the report's days carry.
 */
export function codColumns(r: Report, flow?: Flow): string[] {
	return stackedStates(
		flow,
		(l) => l.kind !== 'accepted' && l.kind !== 'cancelled',
		() => keysOf(codDays(r).map((d) => d.outstanding))
	);
}

/** What CoD Outstanding plots, as rows: each day of the window, newest first. */
export const codDayRows = (r: Report): CodDay[] => [...codDays(r)].reverse();

/** A week of CoD Incurred: what waiting cost in it, and the mean per week from the window's first. */
export type CodWeekRow = CodWeek & { mean: number };
/** Each week of the window with its running mean, oldest first, to two decimals as flai rounds. */
function weeksWithMeans(r: Report): CodWeekRow[] {
	let sum = 0;
	return (r.cost_of_delay?.weeks ?? []).map((w, i) => {
		sum += w.incurred;
		return { ...w, mean: round2(sum / (i + 1)) };
	});
}
/** What CoD Incurred plots, as rows: each week of the window with its running mean, newest first. */
export const codWeekRows = (r: Report): CodWeekRow[] => weeksWithMeans(r).reverse();

/** A projected pull under an order, and the cost of the stories pulled up to and including it. */
export type OrderRow = { by: OrderBy; at: string; id: string; incurred: number };
/** What CoD by Order plots, as rows: per order, current, cod, wsjf, each pull in order of pull. */
export function codOrderRows(r: Report): OrderRow[] {
	return (r.cost_of_delay?.order?.series ?? []).flatMap((s) =>
		s.points.flatMap((p) => (p.id ? [{ by: s.by, at: p.at, id: p.id, incurred: p.incurred }] : []))
	);
}

/** What CoD by Order states beside the chart (ADR-0112). */
export type OrderSummary = {
	totals: Record<OrderBy, number>;
	saving: number;
	cheaper: Exclude<OrderBy, 'current'>;
	left_out: string[];
};
/**
 * The total of each order, what the cheaper of cod and wsjf saves over the pull order (negative
 * when the pull order is cheaper), and the ready stories left out; none from a flai older than
 * S-0213.
 */
export function orderSummary(r: Report): OrderSummary | undefined {
	const o = r.cost_of_delay?.order;
	if (!o) return undefined;
	const totals = Object.fromEntries(
		ORDERS.map((by) => [by, o.series.find((s) => s.by === by)?.total ?? 0])
	) as Record<OrderBy, number>;
	return { totals, saving: o.saving, cheaper: o.cheaper, left_out: o.left_out };
}

/**
 * CoD Outstanding (S-0213): per day of the window, the value per week of the items in each column
 * codColumns lays out at the day's end, stacked in board order and coloured as the cumulative flow
 * colours the states.
 */
export function codOutstanding(r: Report, t: Theme, flow?: Flow): Opt {
	const days = codDays(r);
	const columns = codColumns(r, flow);
	const colors = stateColors(t, flow, columns);
	const series =
		days.length === 0
			? []
			: columns.map((col, i) =>
					stateBand(
						t,
						col,
						colors[i],
						'outstanding',
						days.map((d) => [d.date, d.outstanding[col] ?? 0])
					)
				);
	return base(t, {
		legend: legend(t, series.length > 1),
		tooltip: tooltip(t, { trigger: 'axis', axisPointer: { type: 'line' } }),
		xAxis: axisX(t, { type: 'time', ...span(r, true) }),
		yAxis: axisY(t, {
			type: 'value',
			name: 'value per week',
			nameTextStyle: { color: t.textSecondary, align: 'left' },
			axisLabel: { color: t.textSecondary, formatter: amount }
		}),
		series
	});
}

/**
 * CoD Incurred (S-0213): a bar per ISO week of the window, what waiting cost in it, with the
 * running mean per week as a dashed line, on a time axis of weeks as spend over time has it.
 */
export function codIncurred(r: Report, t: Theme): Opt {
	const weeks = weeksWithMeans(r);
	const at = (w: CodWeek) => `${w.start}T00:00:00Z`;
	const series =
		weeks.length === 0
			? []
			: [
					{
						name: 'incurred',
						type: 'bar',
						barMaxWidth: 24,
						itemStyle: { color: t.series[0], borderColor: t.surface, borderWidth: 1 },
						data: weeks.map((w) => pointAt(at(w), 'week', w.incurred))
					},
					{
						...line(
							t,
							'mean per week',
							t.textSecondary,
							'none',
							weeks.map((w) => pointAt(at(w), 'week', w.mean)),
							true
						),
						showSymbol: false
					}
				];
	return base(t, {
		legend: legend(t, series.length > 1),
		tooltip: tooltip(t, {
			trigger: 'axis',
			axisPointer: { type: 'line', lineStyle: { color: t.textSecondary, width: 1 } },
			formatter: hover('week', amount, '')
		}),
		xAxis: axisX(t, {
			type: 'time',
			minInterval: BUCKET_MS.week,
			...buckets(
				r,
				'week',
				weeks.map((w) => Date.parse(at(w)))
			)
		}),
		yAxis: axisY(t, {
			type: 'value',
			name: 'incurred',
			nameTextStyle: { color: t.textSecondary, align: 'left' },
			axisLabel: { color: t.textSecondary, formatter: amount }
		}),
		series
	});
}

/** What each order is called in a legend and a tooltip. */
export const ORDER_LABEL: Record<OrderBy, string> = {
	current: 'pull order',
	cod: 'by cost of delay',
	wsjf: 'by WSJF'
};
type Pull = Point & { id?: string };
/**
 * CoD by Order (S-0213): per order, the cumulative projected cost of the ready stories against
 * each projected pull, as a step line, since a story's cost is counted when it is pulled. Its time
 * axis runs from the projection's start to its last pull, not over the window (ADR-0112).
 */
export function codOrder(r: Report, t: Theme): Opt {
	const order = r.cost_of_delay?.order;
	const series = (order?.series ?? []).map((s) => ({
		...line(
			t,
			ORDER_LABEL[s.by],
			colorFor(t, ORDER_SLOT, s.by, 0),
			ORDER_SYMBOL[s.by],
			s.points.map((p): Pull => ({ ...pointAt(p.at, 'hour', p.incurred), id: p.id }))
		),
		step: 'end'
	}));
	return base(t, {
		legend: marks(t, series.length > 1),
		tooltip: tooltip(t, {
			formatter: (p: { marker?: string; seriesName: string; data: Pull }) => {
				const when = bucketLabel(p.data.at, 'hour');
				const what = p.data.id ? `${p.data.id} pulled ${when}` : `now, ${when}`;
				return `${p.marker ?? ''}${p.seriesName}<br/>${what}<br/>cumulative ${amount(p.data.value[1])}`;
			}
		}),
		xAxis: axisX(
			t,
			order
				? { type: 'time', min: Date.parse(order.at), max: Date.parse(order.horizon) }
				: { type: 'time' }
		),
		yAxis: axisY(t, {
			type: 'value',
			name: 'projected cost',
			nameTextStyle: { color: t.textSecondary, align: 'left' },
			axisLabel: { color: t.textSecondary, formatter: amount }
		}),
		series
	});
}

/**
 * A chart's ECharts option: the planning charts narrowed by the filter, the others by the epic; the
 * charts by state stack the flow's lanes, and a timer's chart draws that timer.
 */
export function build(
	kind: ChartKind,
	report: Report,
	t: Theme,
	epic?: string,
	filter: ErrorFilter = {},
	flow?: Flow
): Opt {
	const r = normalise(report);
	if (isTimerKind(kind)) return timerChart(r, t, timerName(kind), epic);
	switch (kind) {
		case 'cycle-time':
			return cycleTime(r, t, epic);
		case 'burn-up':
			return burnUp(r, t, epic || 'all');
		case 'cfd':
			return cfd(r, t, flow);
		case 'time-in-state':
			return timeInState(r, t, epic, flow);
		case 'throughput':
			return throughput(r, t);
		case 'concurrency':
			return concurrencyChart(r, t);
		case 'agent-waiting':
			return agentWaiting(r, t);
		case 'queue':
			return queueChart(r, t);
		case 'rework':
			return reworkChart(r, t);
		case 'digest':
			return digestChart(r, t);
		case 'token-rate':
			return tokenRate(r, t);
		case 'tokens-spent':
			return tokensSpent(r, t);
		case 'tokens-per-item':
			return tokensPerItem(r, t);
		case 'tokens-per-dollar':
			return tokensPerDollar(r, t);
		case 'cost-spent':
			return costSpent(r, t);
		case 'cost-per-item':
			return costPerItem(r, t);
		case 'cost':
			return cost(r, t, epic);
		case 'time-per-model':
			return timePerModel(r, t);
		case 'cost-per-model':
			return costPerModel(r, t);
		case 'forecast-accuracy':
			return forecastAccuracy(r, t, filter);
		case 'delivery-accuracy':
			return deliveryAccuracy(r, t, filter);
		case 'forecast-by-model':
			return forecastByModel(r, t, filter);
		case 'parallelism':
			return parallelism(r, t);
		case 'hold-time':
			return holdTime(r, t);
		case 'coordination':
			return coordinationChart(r, t);
		case 'touches-drift':
			return touchesDrift(r, t);
		case 'strategic-cost':
			return strategicCostByDay(r, t);
		case 'strategic-use':
			return strategicUseByDay(r, t);
		case 'overrule-rate':
			return overruleRate(r, t);
		case 'cod-outstanding':
			return codOutstanding(r, t, flow);
		case 'cod-incurred':
			return codIncurred(r, t);
		case 'cod-order':
			return codOrder(r, t);
	}
}
