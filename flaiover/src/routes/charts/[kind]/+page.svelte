<script lang="ts">
	import { api } from '$lib/api';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { onMount, untrack } from 'svelte';
	import { follow } from '$lib/events';
	import Chart from '$lib/components/Chart.svelte';
	import SpendTable from '$lib/components/SpendTable.svelte';
	import ForecastTable from '$lib/components/ForecastTable.svelte';
	import WaitTable from '$lib/components/WaitTable.svelte';
	import ChartExplainer from '$lib/components/ChartExplainer.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';
	import ForecastEdit from '$lib/components/ForecastEdit.svelte';
	import Actions from '$lib/components/Actions.svelte';
	import IdLink from '$lib/components/IdLink.svelte';
	import type { Action, RunEnd } from '$lib/actions';
	import type { HostAgent } from '$lib/activity';
	import {
		bucketsFor,
		bucketLabel,
		build,
		codColumns,
		COD_KINDS,
		codDayRows,
		codOrderRows,
		codWeekRows,
		completedIn,
		controls,
		driftedIn,
		errorFacets,
		forecastRows,
		hasClaims,
		hasCoordination,
		hasCostOfDelay,
		hasDigest,
		hasOrder,
		hasQueue,
		hasRework,
		reworkRows,
		breakdown,
		REWORK_ASKERS,
		REWORK_CAUSES,
		hasSpend,
		hours,
		human,
		isClaimsKind,
		isForecastKind,
		isTimerKind,
		KINDS,
		normalise,
		PLANNING_KINDS,
		plural,
		ORDER_LABEL,
		ORDERS,
		orderSummary,
		SPEND_KINDS,
		shareTotals,
		spendRows,
		STRATEGIC_KINDS,
		strategicKinds,
		strategicRatio,
		strategicRows,
		timerCharts,
		timerName,
		timerOf,
		titleOf,
		TITLES,
		USAGE_KINDS,
		WINDOWS,
		withUsage,
		withCost,
		spreadFor,
		withoutValueNow,
		strategicCost,
		type BucketSize,
		type ChartKind,
		type ErrorField,
		type ErrorFilter,
		type ErrorSpread,
		type Kind,
		type Report,
		type StrategicUse
	} from '$lib/viz/charts';
	import { count, dollars } from '$lib/usage';
	import { amount } from '$lib/planning';
	import { localDate } from '$lib/localtime';
	import { overruleRows } from '$lib/strategic';
	import { theme } from '$lib/viz/palette';
	import KindChips from '$lib/components/KindChips.svelte';
	import { themeState } from '$lib/theme.svelte';
	import { chartWindow } from '$lib/chartwindow.svelte';
	import type { Flow } from '$lib/lanes';

	// the window chosen last in this browser, whichever chart it was chosen on (S-0168)
	const since = $derived(chartWindow.since);
	let type = $state('story');
	let epic = $state('');
	// what spend over time is laid out in (S-0163)
	let bucket = $state<BucketSize>('day');
	// the nature and the model the planning charts are narrowed to, all when empty (S-0212)
	let nature = $state('');
	let model = $state('');
	let report = $state<Report | null>(null);
	let error = $state<string | null>(null);
	const dark = $derived(themeState.dark);
	let epics = $state<{ id: string; title: string }[]>([]);
	// the board's lanes and moves, which the charts by state stack (S-0754); until board.get answers,
	// and from a flai that sends no lanes, they stack the states the report carries
	let flow = $state<Flow | undefined>(undefined);

	// a catalogue chart, or the chart of one of the workflow's own timers (S-0754); else Cycle Time
	const kind = $derived.by((): ChartKind => {
		const param = page.params.kind ?? '';
		if ((KINDS as readonly string[]).includes(param)) return param as Kind;
		return isTimerKind(param) ? param : 'cycle-time';
	});
	// the name of the timer a timer's chart draws, and the report's definition of it
	const timerShown = $derived(timerName(kind));
	const timer = $derived(
		report && timerShown !== undefined ? timerOf(report, timerShown) : undefined
	);
	const t = $derived(theme(dark));
	const shown = $derived(controls(kind));
	const filter = $derived<ErrorFilter>({
		nature: (shown.nature && nature) || undefined,
		model: (shown.model && model) || undefined
	});
	const option = $derived(report ? build(kind, report, t, epic || undefined, filter, flow) : null);
	const s = $derived(report?.summary);
	/** A duration as the rework tables give it, `-` when flai sends none (S-1009). */
	const timeOr = (seconds: number | undefined) => (seconds === undefined ? '-' : human(seconds));
	const usageKind = $derived((USAGE_KINDS as readonly string[]).includes(kind));
	/** A usage chart whose report has no item that carries usage. */
	const usageNone = $derived(usageKind && !!report && !report.items.some((i) => i.usage));
	const spendKind = $derived(SPEND_KINDS.includes(kind));
	const planningKind = $derived((PLANNING_KINDS as readonly string[]).includes(kind));
	// the forecast charts of the planning group, and the claims charts beside them (S-0214)
	const forecastKind = $derived(isForecastKind(kind));
	const claimsKind = $derived(isClaimsKind(kind));
	const strategicKind = $derived((STRATEGIC_KINDS as readonly string[]).includes(kind));
	// the planning charts read stories, whichever type was chosen on another chart (S-0212)
	const asType = $derived(planningKind ? 'story' : type);
	const facets = $derived(
		report && isForecastKind(kind) ? errorFacets(report, kind) : { natures: [], models: [] }
	);
	const forecasts = $derived(report && forecastKind ? forecastRows(report, filter) : []);
	/** Whether any story done in the window has a forecast of its duration or its delivery. */
	const forecastSet = $derived(
		report !== null &&
			forecastRows(report).some(
				(r) => r.forecast_seconds !== undefined || r.delivery_error_seconds !== undefined
			)
	);
	/**
	 * The open stories, which a forecast can be set on where none done in the window has one (S-1038):
	 * flai edits no closed item, so a forecast is set before a story is done and counts once it is.
	 * The report's items are every item of its type, open ones too.
	 */
	const unforecast = $derived(
		report && report.type === 'story' && forecastKind && !forecastSet
			? report.items
					.filter((i) => i.status !== 'done' && i.status !== 'cancelled')
					.map((i) => ({ id: i.id, title: i.title }))
			: []
	);
	/** What the charts say when none of those stories has a forecast, and how one is set. */
	const forecastNone = $derived(
		`No story done in the window has a forecast. The planner sets one when it plans a story${unforecast.length ? '; set one on an open story here, and it counts once the story is done:' : '.'}`
	);
	/** flai's spread of an error under the filter; under nature and model, from the rows shown. */
	const spread = (which: 'forecast' | 'delivery', field: ErrorField): ErrorSpread | undefined =>
		report
			? spreadFor(
					report,
					which,
					filter,
					forecasts.flatMap((r) => r[field] ?? [])
				)
			: undefined;
	const p = (v: number | undefined) => (v === undefined ? '-' : human(v));
	/** The stories with a forecast and the p50 and p85 of their absolute errors, in a line. */
	const planningSummary = $derived.by(() => {
		if (!report?.forecasts) return '';
		const f = spread('forecast', 'forecast_error_seconds');
		const d = spread('delivery', 'delivery_error_seconds');
		const of = [filter.nature, filter.model].filter(Boolean).join(', ');
		const scope = of ? `(${of})` : 'in the window';
		const n = f?.count ?? 0;
		return [
			`${n} ${n === 1 ? report.type : plural(report.type)} with a forecast ${scope}`,
			`forecast error p50 ${p(f?.p50_seconds)} p85 ${p(f?.p85_seconds)}`,
			`delivery error p50 ${p(d?.p50_seconds)} p85 ${p(d?.p85_seconds)}`
		].join(' · ');
	});
	const codKind = $derived((COD_KINDS as readonly string[]).includes(kind));
	// what the cost of delay charts state under them (S-0213, ADR-0112)
	const unvalued = $derived(report ? withoutValueNow(report) : undefined);
	// the columns CoD Outstanding stacks, which its table and the items without a value list
	const openColumns = $derived(report ? codColumns(report, flow) : []);
	/** The items without a value now in each of those columns, in a sentence. */
	const unvaluedText = $derived.by(() => {
		const cols = openColumns.map((col) => [col, unvalued?.[col] ?? 0] as const);
		return cols.some(([, n]) => n > 0)
			? `Items without a value now, which add nothing to this chart: ${cols.map(([col, n]) => `${col} ${n}`).join(' · ')}.`
			: 'Items without a value now: none.';
	});
	const ordered = $derived(report ? orderSummary(report) : undefined);
	/** What the host's flai cannot do yet that this cost of delay chart needs; empty when nothing. */
	const codMissing = $derived.by(() => {
		if (!codKind || !report) return '';
		if (!hasCostOfDelay(report)) return 'send the cost of delay this chart draws';
		if (kind === 'cod-order' && !hasOrder(report))
			return 'send the projection of the pull order this chart draws';
		if (kind !== 'cod-order' && !unvalued) return 'count the items without a value';
		return '';
	});
	const buckets = $derived(bucketsFor(since));
	const title = $derived(titleOf(kind, report?.usage?.bucket ?? bucket, report?.timers));
	// Cycle Time and the charts of the workflow's own timers link to each other (S-0754)
	const timerLinks = $derived(
		report?.timers?.length && (kind === 'cycle-time' || timerShown !== undefined)
			? [{ kind: 'cycle-time', title: TITLES['cycle-time'] }, ...timerCharts(report.timers)]
			: []
	);
	/** The p50 and p85 the summary shows: the timer's on its chart, else cycle time's. */
	const durationSummary = $derived.by(() => {
		if (timerShown === undefined)
			return s
				? `cycle p50 ${human(s.cycle_time.p50_seconds)} p85 ${human(s.cycle_time.p85_seconds)}`
				: '';
		const d = s?.timers?.[timerShown];
		return `${title} p50 ${p(d?.p50_seconds)} p85 ${p(d?.p85_seconds)}`;
	});
	const spend = $derived(report?.usage?.spend?.[report.type]);
	// the items the window holds, which the tables list as the charts plot them (S-0166)
	// $ / Item also lists the items only strategic agents spent on, as it draws them (ADR-0083)
	const spenders = $derived(
		report ? (kind === 'cost' ? withCost : withUsage)(report, epic || undefined) : []
	);
	const completed = $derived(report ? completedIn(report) : []);
	// the items a timer's chart plots, with their value of it
	const timed = $derived(
		timerShown === undefined
			? []
			: completed.flatMap((i) => {
					const seconds = i.timers?.[timerShown];
					return seconds !== undefined && (!epic || i.parent === epic) ? [{ ...i, seconds }] : [];
				})
	);
	// the stories touches drift draws, done in the window, as it draws them (S-0214)
	const drifted = $derived(report && kind === 'touches-drift' ? driftedIn(report) : []);
	// what Coordination states beside it: the stories started on a share and the hold saved (S-0337)
	const shares = $derived(report && kind === 'coordination' ? shareTotals(report) : undefined);
	const share = (v: number | undefined) => (v === undefined ? '-' : `${Math.round(v * 100)}%`);
	/** What the items done in the window spent, and what that comes to, in a line. */
	const usageSummary = $derived.by(() => {
		const u = report?.usage;
		if (!report || !u) return '';
		const parts = [
			`${u.items} done`,
			`${count(u.tokens)} tokens`,
			dollars(u.cost) + (u.estimated ? ' (estimated in part)' : ''),
			...u.models.map((m) => `${m.model} ${dollars(m.cost)}`)
		];
		if (spend && spend.items > 0) {
			parts.push(
				`per ${report.type} ${count(spend.tokens_per_item ?? 0)} tokens, ${dollars(spend.cost_per_item ?? 0)}`
			);
			if (spend.tokens_per_minute !== undefined)
				parts.push(`${count(spend.tokens_per_minute)} tokens per agent minute`);
			if (spend.tokens_per_dollar !== undefined)
				parts.push(`${count(spend.tokens_per_dollar)} tokens per dollar`);
		}
		return parts.join(' · ');
	});
	/** A rate per agent minute; a flai older than S-0163 sends it per hour. */
	const perMinute = (m: { tokens_per_minute?: number; tokens_per_hour?: number }) =>
		m.tokens_per_minute ?? (m.tokens_per_hour !== undefined ? m.tokens_per_hour / 60 : undefined);
	// flai sends a day for every day of the window: none at all is a flai older than S-0205 (S-0216)
	const strategic = $derived(report && strategicKind ? strategicRows(report) : []);
	const ratio = $derived(report && strategicKind ? strategicRatio(report) : undefined);
	/** The kinds the window's days carry, a column each, in the charts' order (ADR-0249). */
	const strategicColumns = $derived(strategicKinds(strategic));
	/** What the strategic agents spent and worked over the window, and the items completed in it. */
	const strategicTotal = $derived({
		cost: strategic.reduce((n, d) => n + d.cost, 0),
		seconds: strategic.reduce((n, d) => n + d.seconds, 0),
		completed: strategic.reduce((n, d) => n + d.completed, 0)
	});
	/** The overrule rate's classes and total (S-1143); none on another chart or from an older flai. */
	const overrules = $derived(
		kind === 'overrule-rate' && report?.overrules ? overruleRows(report.overrules) : undefined
	);
	/** Whether words stand in place of the chart: the overrule rate with no decision to draw. */
	const chartless = $derived(kind === 'overrule-rate' && !overrules?.total.decisions);
	const inHours = (seconds: number | undefined) =>
		seconds === undefined ? '-' : `${hours(seconds)}h`;
	/** A strategic agent's day in the table: its cost, starred when estimated, or its hours. */
	const agentDay = (u: StrategicUse | undefined) =>
		!u
			? '-'
			: kind === 'strategic-cost'
				? dollars(u.cost) + (u.estimated ? '*' : '')
				: inHours(u.seconds);

	// the latest question asked: an answer to an earlier one, arriving after it, is not drawn
	let asked = 0;
	// the type last asked for: a chart that reads another type asks flai again when it opens
	let askedType = 'story';
	$effect(() => {
		if (asType !== askedType) untrack(() => void load());
	});
	async function load() {
		const mine = ++asked;
		askedType = asType;
		// an hour is laid out over 31 days or less: a longer window goes by the day
		if (!buckets.includes(bucket)) bucket = 'day';
		const r = await api(`/api/stats?since=${since}&type=${asType}&bucket=${bucket}`);
		const body = await r.json();
		if (mine !== asked) return;
		if (!r.ok) {
			error = body.error ?? r.statusText;
			report = null;
			return;
		}
		error = null;
		report = normalise(body);
	}
	/** The epics the per-item charts can be narrowed to; none when they cannot be read. */
	async function loadEpics() {
		const r = await api('/api/items?type=epic');
		const body = r.ok ? await r.json() : [];
		epics = Array.isArray(body)
			? body.map((e: { id: string; title: string }) => ({ id: e.id, title: e.title }))
			: [];
	}
	/** The board's lanes and moves; left unknown when the board cannot be read. */
	async function loadBoard() {
		const r = await api('/api/board');
		if (!r.ok) return;
		const b = await r.json();
		flow = { lanes: b.lanes ?? [], transitions: b.transitions ?? [] };
	}

	// Measure usage (S-1044, ADR-0402): usage.measure measures every story flai serve kept an agent
	// log of and writes its usage, under the agent host action, which is read of agent.status once
	// the usage charts have nothing to draw; a read that fails takes it as off, and Actions then says
	// so in the button's place. The run is detached, followed by its run record, and once it passes
	// the report is read again, so the chart draws what it wrote.
	let agentOn = $state<boolean | null>(null);
	let readingAgent = false;
	async function readAgentOn() {
		try {
			const r = await api('/api/host-agent');
			const body = (await r.json().catch(() => null)) as HostAgent | null;
			agentOn = r.ok && body?.enabled === true;
		} catch {
			agentOn = false;
		}
	}
	$effect(() => {
		if (!usageNone || readingAgent) return;
		readingAgent = true;
		void readAgentOn();
	});
	const measureUsage = (on: boolean): Action => ({
		method: 'usage.measure',
		params: null,
		label: 'Measure usage',
		follow: { kind: 'run' },
		host_action: 'agent',
		enabled: on
	});
	function measured(end: RunEnd) {
		if (end.state === 'passed') void load();
	}

	onMount(() => {
		// the statistics are read from the work items (S-0161)
		const stop = follow(['item'], () => void load());
		// the charts do not wait for the epics or the board, and are drawn without them (S-0168)
		void load();
		void loadEpics();
		void loadBoard();
		return stop;
	});
</script>

<svelte:head><title>{title} · flaiover</title></svelte:head>

{#if error}
	<p class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger">{error}</p>
{:else if option}
	<h1 class="mb-2 text-xl font-semibold">{title}</h1>
	{#if spendKind && report && !hasSpend(report)}
		<div class="mb-2" data-testid="spend-none">
			<UpgradeNotice need={{ what: 'send the spend over time this chart draws' }} />
		</div>
	{:else if codMissing}
		<div class="mb-2" data-testid="cod-none">
			<UpgradeNotice need={{ what: codMissing }} />
		</div>
	{:else if usageNone && report}
		<div class="mb-2" data-testid="usage-none">
			<p class="mb-2 text-sm text-muted">
				No {report.type} here carries usage yet. flai serve records the tokens and cost of the agents
				it starts. Measure usage fills in the stories worked before: it measures every story flai serve
				kept an agent log of and writes their usage.
			</p>
			{#if agentOn !== null}
				<Actions actions={[measureUsage(agentOn)]} onEnded={(_, end) => measured(end)} />
			{/if}
		</div>
	{:else if forecastKind && report && !report.forecasts}
		<div class="mb-2" data-testid="forecasts-older">
			<UpgradeNotice need={{ what: 'send the forecast errors this chart draws' }} />
		</div>
	{:else if kind === 'agent-waiting' && report && !report.waiting}
		<div class="mb-2" data-testid="waiting-older">
			<UpgradeNotice need={{ what: 'send the waiting this chart draws' }} />
		</div>
	{:else if kind === 'queue' && report && !hasQueue(report)}
		<div class="mb-2" data-testid="queue-none">
			<p class="mb-2 text-sm text-muted">
				The flai on the host sends no merge queue, which this chart is drawn from: either the merge
				queue there has logged no event yet, or the flai is older than the dashboard, and then an
				upgrade brings it.
			</p>
			<UpgradeNotice need={{ what: 'send the merge queue this chart draws' }} />
		</div>
	{:else if kind === 'rework' && report && !hasRework(report)}
		<div class="mb-2" data-testid="rework-none">
			<UpgradeNotice need={{ what: 'send the rework this chart draws' }} />
		</div>
	{:else if kind === 'digest' && report && !hasDigest(report)}
		<div class="mb-2" data-testid="digest-none">
			<p class="mb-2 text-sm text-muted">
				The flai on the host sends no digest, which this chart is drawn from: either it could not
				read the digest there, which flai stats warns of, or it is older than the dashboard, and
				then an upgrade brings it.
			</p>
			<UpgradeNotice need={{ what: 'send the digest this chart draws' }} />
		</div>
	{:else if forecastKind && !forecastSet}
		<div class="mb-2" data-testid="forecast-none">
			<p class="text-sm text-muted">{forecastNone}</p>
			{#if unforecast.length}
				<ForecastEdit stories={unforecast} />
			{/if}
		</div>
	{:else if kind === 'coordination' && report && !hasCoordination(report)}
		<div class="mb-2" data-testid="coordination-older">
			<UpgradeNotice need={{ what: 'send the coordination this chart draws' }} />
		</div>
	{:else if kind === 'coordination' && report?.coordination && !report.coordination.logged}
		<p class="mb-2 text-sm text-muted" data-testid="conflicts-unread">
			flai could not read the conflict log on the host, <code>.flai-cache/conflicts.jsonl</code>
			in the main checkout, so this chart draws no conflicts found or met. <code>flai stats</code> says
			why.
		</p>
	{:else if claimsKind && kind !== 'coordination' && report && !hasClaims(report)}
		<div class="mb-2" data-testid="claims-older">
			<UpgradeNotice need={{ what: 'send the held stories and time held this chart draws' }} />
		</div>
	{:else if kind === 'touches-drift' && report?.claims && report.claims.drift === undefined}
		<p class="mb-2 text-sm text-muted" data-testid="drift-none">
			flai could not read git on the host, which touches drift is drawn from: install git there and
			check that the project is a git repository. <code>flai stats</code> says why.
		</p>
	{:else if strategicKind && strategic.length === 0}
		<div class="mb-2" data-testid="strategic-older">
			<UpgradeNotice need={{ what: 'send the strategic use per day this chart draws' }} />
		</div>
	{:else if kind === 'overrule-rate' && report && !overrules}
		<div class="mb-2" data-testid="overrules-older">
			<UpgradeNotice need={{ what: 'send the overrule rates this chart draws' }} />
		</div>
	{:else if overrules && chartless}
		<p class="mb-2 text-sm text-muted" data-testid="overrules-none">
			The delegate made no decision in the window, so there is no overrule rate to draw.
		</p>
	{:else if timerShown !== undefined && report && !timer}
		<div class="mb-2" data-testid="timer-none">
			<p class="mb-2 text-sm text-muted">
				The report has no timer named <code>{timerShown}</code>, which this chart is drawn from:
				either the workflow, <code>design/workflows/board.md</code>, defines none of that name, or
				the flai on the host is older than the dashboard and sends no timers, and then an upgrade
				brings them.
			</p>
			<UpgradeNotice need={{ what: 'send the timers this chart draws' }} />
		</div>
	{:else if timer && report && !timer.types.includes(report.type)}
		<p class="mb-2 text-sm text-muted" data-testid="timer-type">
			{title} does not time {plural(report.type)}: it times {timer.types.map(plural).join(', ')}.
			Choose one of those types.
		</p>
	{/if}
	{#if !chartless}
		<Chart {option} theme={t} height={380} />
	{/if}
	{#if timerLinks.length > 0}
		<p class="mt-2 text-sm" data-testid="timer-charts">
			Timers:
			{#each timerLinks as l (l.kind)}
				{#if l.kind === kind}
					<span class="mx-1 font-medium" aria-current="page">{l.title}</span>
				{:else}
					<a class="mx-1 underline" href={resolve('/charts/[kind]', { kind: l.kind })}>{l.title}</a>
				{/if}
			{/each}
		</p>
	{/if}
	{#if kind === 'strategic-cost' && report && strategic.length > 0}
		<p class="mt-2 text-xs text-muted" data-testid="strategic-figures">
			{#if ratio}<span data-testid="strategic-ratio"
					>Over the window they spent {dollars(ratio.cost)} for {ratio.completed}
					{ratio.completed === 1 ? report.type : plural(report.type)} completed: {dollars(
						ratio.cost_per_item
					)} per {report.type}, {Math.round(ratio.share * 100)}% of the {dollars(
						ratio.agent_cost_per_item
					)} the agents spent per {report.type}.</span
				>{:else if strategicTotal.completed === 0}No {plural(report.type)} were completed in the window,
				so there is no ratio.{:else}The agents spent nothing in the window, so there is no ratio.{/if}
		</p>
	{/if}
	{#if overrules}
		<div class="mt-2 text-sm" data-testid="overrule-notes">
			<p>
				A decision nobody looked at counts as not overruled, so a low rate does not prove that the
				decisions were right.
			</p>
			<p>A decision in two classes counts in both.</p>
			<p>
				Turn a class off on <a
					class="underline"
					href="{resolve('/workflow/[role]', { role: 'delegate' })}?tab=settings"
					data-testid="overrule-delegate">the delegate's page</a
				>.
			</p>
		</div>
	{/if}
	{#if kind === 'time-in-state' && report}
		<h2 class="mt-6 mb-2 text-base font-medium">Share of lead time per state</h2>
		{#await import('$lib/viz/charts') then m}
			<Chart option={m.stateShare(report, t, flow)} theme={t} height={120} />
		{/await}
	{/if}
	{#if kind === 'coordination' && shares}
		<p class="mt-2 text-sm" data-testid="coordination-shares">
			Stories started on a share in the window: {shares.started} · hold time saved: {hours(
				shares.held_seconds
			)}h.
		</p>
	{/if}
	{#if kind === 'digest' && report?.digest}
		{@const e = report.digest.entries}
		<p class="mt-2 text-sm" data-testid="digest-entries">
			Digest entries now: active {e.active} · compacted {e.compacted} · absorbed {e.absorbed}.
		</p>
		{#if report.digest.curator?.runs === 0}
			<p class="mt-2 text-sm text-muted" data-testid="digest-never-curated">
				The curator has never run, so no repeat was measured: curate is off on the host, or its
				first run is still to come.
			</p>
		{/if}
	{/if}
	{#if kind === 'agent-waiting' && report?.waiting}
		<h2 class="mt-6 mb-2 text-base font-medium">Longest waits</h2>
		<div class="overflow-x-auto text-xs">
			<WaitTable rows={report.waiting.longest ?? []} type={report.type} />
		</div>
	{/if}
	{#if kind === 'rework' && report && hasRework(report)}
		{@const rows = reworkRows(report)}
		<h2 class="mt-6 mb-2 text-base font-medium">Most revalidations</h2>
		<div class="overflow-x-auto text-xs">
			{#if rows.length === 0}
				<p class="text-sm text-muted" data-testid="rework-stories-none">
					No story of the window was revalidated or sent back.
				</p>
			{:else}
				<table class="min-w-full" data-testid="rework-stories">
					<thead>
						<tr class="text-left text-muted">
							<th class="pr-4">story</th>
							<th class="pr-4">title</th>
							<th class="pr-4">status</th>
							<th class="pr-4">revalidations</th>
							<th class="pr-4">sent back</th>
							<th class="pr-4">rework</th>
							<th>jobs</th>
						</tr>
					</thead>
					<tbody>
						{#each rows as row (row.id)}
							{@const sent = breakdown(row.sent_back?.total, row.sent_back, REWORK_CAUSES)}
							<tr>
								<td class="pr-4">
									<IdLink id={row.id} />
								</td>
								<td class="pr-4">{row.title}</td>
								<td class="pr-4">{row.status}</td>
								<td class="pr-4">{row.revalidations ?? '-'}</td>
								<td class="pr-4">{sent}</td>
								<td class="pr-4">{timeOr(row.rework_seconds)}</td>
								<td>{timeOr(row.job_seconds)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{/if}
		</div>
	{/if}
	{#if kind === 'cod-order' && ordered}
		<p class="mt-2 text-sm" data-testid="cod-saving">
			{#if ordered.saving > 0}Ordering {ORDER_LABEL[ordered.cheaper]} would save {amount(
					ordered.saving
				)} on the pull order.{:else}The pull order is already the cheapest of the three.{/if}
		</p>
		<p class="text-xs text-muted" data-testid="cod-totals">
			Projected from now until each ready story is pulled, in the project's currency: {ORDERS.map(
				(by) => `${ORDER_LABEL[by]} ${amount(ordered.totals[by])}`
			).join(' · ')}.
		</p>
		<p class="text-xs text-muted" data-testid="cod-left-out">
			Ready stories left out, without a value or a forecast duration: {#each ordered.left_out as id, n (id)}{n
					? ', '
					: ''}<IdLink {id} />{:else}none{/each}.
		</p>
	{/if}
	{#if codKind && unvalued}
		<p class="mt-2 text-xs text-muted" data-testid="cod-without-value">{unvaluedText}</p>
	{/if}
	<div class="mt-4">
		<ChartExplainer
			{kind}
			{timer}
			type={report?.type ?? asType}
			bucket={report?.usage?.bucket ?? bucket}
		/>
	</div>
{:else}
	<p class="text-sm text-muted">Loading…</p>
{/if}
<div class="mt-4 flex flex-wrap items-center gap-3 text-sm">
	<label
		>window <select
			class="rounded border border-line-strong bg-surface px-2 py-1"
			value={since}
			onchange={(e) => {
				chartWindow.set(e.currentTarget.value);
				void load();
			}}
			data-testid="window"
			>{#each WINDOWS as w (w)}<option value={w}>{w}</option>{/each}</select
		></label
	>
	{#if shown.bucket}
		<label
			>per <select
				class="rounded border border-line-strong bg-surface px-2 py-1"
				bind:value={bucket}
				onchange={load}
				data-testid="bucket"
				>{#each buckets as b (b)}<option value={b}>{b}</option>{/each}</select
			></label
		>
	{/if}
	{#if shown.type}
		<label
			>type <select
				class="rounded border border-line-strong bg-surface px-2 py-1"
				bind:value={type}
				onchange={load}
				>{#each ['story', 'task', 'epic'] as ty (ty)}<option value={ty}>{ty}</option>{/each}</select
			></label
		>
	{/if}
	{#if shown.epic}
		<label
			>epic <select
				class="max-w-64 rounded border border-line-strong bg-surface px-2 py-1"
				bind:value={epic}
				><option value="">all</option>{#each epics as e (e.id)}<option value={e.id}
						>{e.id} {e.title}</option
					>{/each}</select
			></label
		>
	{/if}
	{#if shown.nature}
		<label
			>nature <select
				class="rounded border border-line-strong bg-surface px-2 py-1"
				bind:value={nature}
				data-testid="nature"
				><option value="">all</option>{#each facets.natures as n (n)}<option value={n}>{n}</option
					>{/each}</select
			></label
		>
	{/if}
	{#if shown.model}
		<label
			>model <select
				class="rounded border border-line-strong bg-surface px-2 py-1"
				bind:value={model}
				data-testid="model"
				><option value="">all</option>{#each facets.models as m (m)}<option value={m}>{m}</option
					>{/each}</select
			></label
		>
	{/if}
	{#if forecastKind && planningSummary}
		<span class="text-xs text-muted" data-testid="planning-summary">{planningSummary}</span>
	{:else if usageKind && report?.usage && report.usage.items > 0}
		<span class="text-xs text-muted" data-testid="usage-summary">{usageSummary}</span>
	{:else if strategicKind && report && strategic.length > 0}
		<span class="text-xs text-muted" data-testid="strategic-summary"
			>strategic agents {dollars(strategicTotal.cost)} · {inHours(strategicTotal.seconds)} · {strategicTotal.completed}
			{strategicTotal.completed === 1 ? report.type : plural(report.type)} completed</span
		>
	{:else if s}
		<span class="text-xs text-muted"
			>completed {s.completed} · cancelled {s.cancelled} · WIP {s.wip} · throughput {s.throughput_per_week.toFixed(
				1
			)}/week · {durationSummary}</span
		>
	{/if}
</div>
{#if option && !error}
	<details class="mt-4 text-xs">
		<summary class="cursor-pointer text-muted">table view</summary>
		<div class="mt-2 overflow-x-auto">
			{#if forecastKind}
				<ForecastTable rows={forecasts} />
			{:else if kind === 'cod-outstanding' && report}
				<table class="min-w-full" data-testid="cod-day-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">date</th>{#each openColumns as col (col)}<th class="pr-4">{col}</th
								>{/each}<th>without value</th></tr
						></thead
					><tbody
						>{#each codDayRows(report) as d (d.date)}<tr
								><td class="pr-4 font-mono">{d.date}</td>{#each openColumns as col (col)}<td
										class="pr-4">{amount(d.outstanding[col] ?? 0)}</td
									>{/each}<td
									>{d.without_value
										? openColumns.reduce((n, col) => n + (d.without_value?.[col] ?? 0), 0)
										: '-'}</td
								></tr
							>{/each}</tbody
					>
				</table>
			{:else if kind === 'cod-incurred' && report}
				<table class="min-w-full" data-testid="cod-week-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">week</th><th class="pr-4">start</th><th class="pr-4">incurred</th
							><th>mean per week</th></tr
						></thead
					><tbody
						>{#each codWeekRows(report) as w (w.week)}<tr
								><td class="pr-4 font-mono">{w.week}</td><td class="pr-4 font-mono">{w.start}</td
								><td class="pr-4">{amount(w.incurred)}</td><td>{amount(w.mean)}</td></tr
							>{/each}</tbody
					>
				</table>
			{:else if kind === 'cod-order' && report}
				<table class="min-w-full" data-testid="cod-order-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">order</th><th class="pr-4">pulled</th><th class="pr-4">story</th><th
								>cumulative incurred</th
							></tr
						></thead
					><tbody
						>{#each codOrderRows(report) as p (`${p.by} ${p.id}`)}<tr
								><td class="pr-4">{ORDER_LABEL[p.by]}</td><td
									class="pr-4 font-mono whitespace-nowrap">{bucketLabel(p.at, 'hour')}</td
								><td class="pr-4"><IdLink id={p.id} /></td><td>{amount(p.incurred)}</td></tr
							>{/each}</tbody
					>
				</table>
			{:else if kind === 'parallelism' && report}
				<table class="min-w-full" data-testid="parallelism-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">day</th><th class="pr-4">in progress</th><th class="pr-4">held</th
							><th>limit</th></tr
						></thead
					><tbody
						>{#each report.claims?.days ?? [] as d (d.date)}<tr
								><td class="pr-4 font-mono">{d.date}</td><td class="pr-4">{d.in_progress}</td><td
									class="pr-4">{d.held ?? '-'}</td
								><td>{report.claims?.limit ?? '-'}</td></tr
							>{/each}</tbody
					>
				</table>
			{:else if kind === 'hold-time' && report}
				<table class="min-w-full" data-testid="hold-time-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">week</th><th class="pr-4">start</th><th class="pr-4">overlap</th><th
								class="pr-4">after</th
							><th class="pr-4">empty claim</th><th>held</th></tr
						></thead
					><tbody
						>{#each report.claims?.weeks ?? [] as w (w.week)}<tr
								><td class="pr-4 font-mono">{w.week}</td><td class="pr-4 font-mono">{w.start}</td
								><td class="pr-4">{human(w.held_seconds.overlap)}</td><td class="pr-4"
									>{human(w.held_seconds.after)}</td
								><td class="pr-4">{human(w.held_seconds['no-touches'])}</td><td
									>{human(
										w.held_seconds.overlap + w.held_seconds.after + w.held_seconds['no-touches']
									)}</td
								></tr
							>{/each}</tbody
					>
				</table>
			{:else if kind === 'coordination' && report}
				<table class="min-w-full" data-testid="coordination-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">week</th><th class="pr-4">start</th><th class="pr-4">opened</th><th
								class="pr-4">agreed</th
							><th class="pr-4">escalated</th><th class="pr-4">closed with story</th><th
								class="pr-4">found early</th
							><th class="pr-4">met at sync</th><th class="pr-4">met at acceptance</th><th
								class="pr-4">started on a share</th
							><th>hold saved</th></tr
						></thead
					><tbody
						>{#each report.coordination?.weeks ?? [] as w (w.week)}<tr
								><td class="pr-4 font-mono">{w.week}</td><td class="pr-4 font-mono">{w.start}</td
								><td class="pr-4">{w.conversations.opened}</td><td class="pr-4"
									>{w.conversations.agreed}</td
								><td class="pr-4">{w.conversations.escalated}</td><td class="pr-4"
									>{w.conversations.closed_with_story}</td
								><td class="pr-4">{w.conflicts?.found ?? '-'}</td><td class="pr-4"
									>{w.conflicts?.met_sync ?? '-'}</td
								><td class="pr-4">{w.conflicts?.met_accept ?? '-'}</td><td class="pr-4"
									>{w.shares.started}</td
								><td>{human(w.shares.held_seconds)}</td></tr
							>{/each}</tbody
					>
				</table>
			{:else if kind === 'queue' && report}
				<table class="min-w-full" data-testid="queue-table">
					<thead>
						<tr class="text-left text-muted">
							<th class="pr-4">week</th>
							<th class="pr-4">start</th>
							<th class="pr-4">landed</th>
							<th class="pr-4">sent back</th>
							<th class="pr-4">mean wait</th>
							<th class="pr-4">longest wait</th>
							<th class="pr-4">batches</th>
							<th class="pr-4">mean batch size</th>
							<th class="pr-4">largest batch</th>
							<th>bisections</th>
						</tr>
					</thead>
					<tbody>
						{#each report.queue?.weeks ?? [] as w (w.week)}
							{@const out = w.landed + w.sent_back > 0}
							{@const batched = w.batches > 0}
							<tr>
								<td class="pr-4 font-mono">{w.week}</td>
								<td class="pr-4 font-mono">{w.start}</td>
								<td class="pr-4">{w.landed}</td>
								<td class="pr-4">{w.sent_back}</td>
								<td class="pr-4">{out ? human(w.wait_mean_seconds) : '-'}</td>
								<td class="pr-4">{out ? human(w.wait_max_seconds) : '-'}</td>
								<td class="pr-4">{w.batches}</td>
								<td class="pr-4">{batched ? Math.round(w.batch_size_mean * 10) / 10 : '-'}</td>
								<td class="pr-4">{batched ? w.batch_size_max : '-'}</td>
								<td>{w.bisections}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{:else if kind === 'rework' && report}
				<table class="min-w-full" data-testid="rework-table">
					<thead>
						<tr class="text-left text-muted">
							<th class="pr-4">week</th>
							<th class="pr-4">start</th>
							<th class="pr-4">landed</th>
							<th class="pr-4">revalidations</th>
							<th class="pr-4">per landed</th>
							<th class="pr-4">sent back</th>
							<th class="pr-4">rework</th>
							<th class="pr-4">jobs</th>
							<th>most revalidated</th>
						</tr>
					</thead>
					<tbody>
						{#each report.rework?.weeks ?? [] as w (w.week)}
							{@const rate = w.revalidations_per_landed}
							{@const by = breakdown(w.revalidations?.total, w.revalidations?.by, REWORK_ASKERS)}
							<tr>
								<td class="pr-4 font-mono">{w.week}</td>
								<td class="pr-4 font-mono">{w.start}</td>
								<td class="pr-4">{w.landed}</td>
								<td class="pr-4">{by}</td>
								<td class="pr-4">{rate === undefined ? '-' : Math.round(rate * 100) / 100}</td>
								<td class="pr-4">{breakdown(w.sent_back?.total, w.sent_back, REWORK_CAUSES)}</td>
								<td class="pr-4">{timeOr(w.rework_seconds)}</td>
								<td class="pr-4">{timeOr(w.job_seconds)}</td>
								<td class="font-mono"
									>{#each w.repeated ?? [] as x, n (x.id)}{n ? ', ' : ''}<IdLink id={x.id} /> ({x.revalidations}){:else}-{/each}</td
								>
							</tr>
						{/each}
					</tbody>
				</table>
			{:else if kind === 'digest' && report}
				<table class="min-w-full" data-testid="digest-table">
					<thead>
						<tr class="text-left text-muted">
							<th class="pr-4">week</th>
							<th class="pr-4">start</th>
							<th class="pr-4">threads to the operator</th>
							<th class="pr-4">stories completed</th>
							<th class="pr-4">per story</th>
							<th class="pr-4">asked again</th>
							<th>curator runs</th>
						</tr>
					</thead>
					<tbody>
						{#each report.digest?.weeks ?? [] as w (w.week)}
							<tr>
								<td class="pr-4 font-mono">{w.week}</td>
								<td class="pr-4 font-mono">{w.start}</td>
								<td class="pr-4">{w.threads_to_operator}</td>
								<td class="pr-4">{w.stories_completed}</td>
								<td class="pr-4">{w.per_story === undefined ? '-' : w.per_story.toFixed(2)}</td>
								<td class="pr-4">{w.asked_again ?? '-'}</td>
								<td>{w.curator_runs ?? '-'}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{:else if kind === 'touches-drift' && report}
				<table class="min-w-full" data-testid="drift-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">story</th><th class="pr-4">completed</th><th class="pr-4"
								>outside its touches</th
							><th>touches unchanged</th></tr
						></thead
					><tbody
						>{#each drifted as d (d.id)}<tr
								><td class="pr-4"
									><IdLink id={d.id} />
									{d.title}</td
								><td class="pr-4 font-mono">{localDate(d.completed)}</td><td class="pr-4"
									>{d.outside_count}</td
								><td>{d.unchanged_count}</td></tr
							>{/each}</tbody
					>
				</table>
				<table class="mt-4 min-w-full" data-testid="exact-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">week</th><th class="pr-4">start</th><th class="pr-4">stories</th><th
								class="pr-4">exact</th
							><th>share</th></tr
						></thead
					><tbody
						>{#each report.claims?.weeks ?? [] as w (w.week)}<tr
								><td class="pr-4 font-mono">{w.week}</td><td class="pr-4 font-mono">{w.start}</td
								><td class="pr-4">{w.stories ?? '-'}</td><td class="pr-4">{w.exact ?? '-'}</td><td
									>{share(w.exact_share)}</td
								></tr
							>{/each}</tbody
					>
				</table>
			{:else if spendKind && report}
				<SpendTable rows={spendRows(report, kind)} bucket={report.usage?.bucket ?? bucket} />
			{:else if usageKind && report}
				<table class="min-w-full" data-testid="usage-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">item</th><th class="pr-4">completed</th><th class="pr-4">model</th
							><th class="pr-4">tokens</th><th class="pr-4">tokens/agent minute</th><th>cost</th
							></tr
						></thead
					><tbody
						>{#each spenders as i (i.id)}{#each i.usage?.models ?? [] as m (m.model)}<tr
									><td class="pr-4"><IdLink id={i.id} /></td><td class="pr-4"
										>{i.completed ? localDate(i.completed) : '-'}</td
									><td class="pr-4">{m.model}</td><td class="pr-4">{count(m.tokens)}</td><td
										class="pr-4">{perMinute(m) !== undefined ? count(perMinute(m)!) : '-'}</td
									><td>{dollars(m.cost)}{i.usage?.estimated ? '*' : ''}</td></tr
								>{/each}{#if kind === 'cost' && strategicCost(i) > 0}<tr
									data-testid="usage-strategic"
									><td class="pr-4"><IdLink id={i.id} /></td><td class="pr-4"
										>{i.completed ? localDate(i.completed) : '-'}</td
									><td class="pr-4">strategic</td><td class="pr-4"
										>{count((i.usage?.strategic ?? []).reduce((n, x) => n + x.tokens, 0))}</td
									><td class="pr-4">-</td><td>{dollars(strategicCost(i))}*</td></tr
								>{/if}{/each}</tbody
					>
				</table>
			{:else if strategicKind && report}
				<table class="min-w-full" data-testid="strategic-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">day</th>{#each strategicColumns as a (a)}<th class="pr-4">{a}</th
								>{/each}<th class="pr-4">total</th><th class="pr-4">completed</th
							>{#if kind === 'strategic-cost'}<th>mean per {report.type}</th>{:else}<th class="pr-4"
									>mean cycle time</th
								><th>mean waiting</th>{/if}</tr
						></thead
					><tbody
						>{#each strategic as d (d.date)}<tr
								><td class="pr-4 font-mono">{d.date}</td>{#each strategicColumns as a (a)}<td
										class="pr-4">{agentDay(d.agents[a])}</td
									>{/each}<td class="pr-4"
									>{kind === 'strategic-cost' ? dollars(d.cost) : inHours(d.seconds)}</td
								><td class="pr-4">{d.completed}</td>{#if kind === 'strategic-cost'}<td
										>{d.cost_per_item !== undefined ? dollars(d.cost_per_item) : '-'}</td
									>{:else}<td class="pr-4">{inHours(d.cycle_time_seconds)}</td><td
										>{inHours(d.wait_seconds)}</td
									>{/if}</tr
							>{/each}</tbody
					>
				</table>
			{:else if kind === 'overrule-rate'}
				<table class="min-w-full" data-testid="overrule-table">
					<thead>
						<tr class="text-left text-muted">
							<th class="pr-4">class</th>
							<th class="pr-4">decisions</th>
							<th class="pr-4">overruled</th>
							<th>rate</th>
						</tr>
					</thead>
					<tbody>
						{#each overrules ? [...overrules.classes, overrules.total] : [] as row, n (n)}
							<tr>
								<td class="pr-4">{row.name}</td>
								<td class="pr-4">{row.decisions}</td>
								<td class="pr-4">{row.overruled}</td>
								<td>{row.percent}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{:else if kind === 'throughput' && report}
				<table class="min-w-full">
					<thead
						><tr class="text-left text-muted"><th class="pr-4">week</th><th>done</th></tr></thead
					><tbody
						>{#each report.throughput as w (w.week)}<tr
								><td class="pr-4 font-mono">{w.week}</td><td>{w.done}</td></tr
							>{/each}</tbody
					>
				</table>
			{:else if timerShown !== undefined}
				<table class="min-w-full" data-testid="timer-table">
					<thead>
						<tr class="text-left text-muted">
							<th class="pr-4">item</th>
							<th class="pr-4">nature</th>
							<th class="pr-4">completed</th>
							<th>{title}</th>
						</tr>
					</thead>
					<tbody>
						{#each timed as i (i.id)}
							<tr>
								<td class="pr-4"><IdLink id={i.id} /></td>
								<td class="py-0.5 pr-4"><KindChips nature={i.nature} /></td>
								<td class="pr-4">{i.completed ? localDate(i.completed) : ''}</td>
								<td>{human(i.seconds)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{:else if report}
				<table class="min-w-full" data-testid="completed-table">
					<thead
						><tr class="text-left text-muted"
							><th class="pr-4">item</th><th class="pr-4">nature</th><th class="pr-4">completed</th
							><th class="pr-4">cycle</th><th class="pr-4">lead</th><th>blocked</th></tr
						></thead
					><tbody
						>{#each completed as i (i.id)}<tr
								><td class="pr-4"><IdLink id={i.id} /></td><td class="py-0.5 pr-4"
									><KindChips nature={i.nature} /></td
								><td class="pr-4">{i.completed ? localDate(i.completed) : ''}</td><td class="pr-4"
									>{i.cycle_time_seconds !== undefined ? human(i.cycle_time_seconds) : '-'}</td
								><td class="pr-4"
									>{i.lead_time_seconds !== undefined ? human(i.lead_time_seconds) : '-'}</td
								><td>{human(i.blocked_seconds)}</td></tr
							>{/each}</tbody
					>
				</table>
			{/if}
		</div>
	</details>
{/if}
