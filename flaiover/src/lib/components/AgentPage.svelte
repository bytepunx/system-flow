<script module lang="ts">
	import type { AgentRun } from '$lib/activity';
	import { agentGate, tileHref, type AgentGate } from '$lib/agents';
	import type { RunCosted, RunSpan } from '$lib/strategic';

	type StrategicFields = Pick<AgentRun, 'agent' | 'command' | 'harness' | 'model' | 'why' | 'log'>;

	/** What the page reads of a strategic agent's run, whichever agent's it is. */
	export type StrategicRun = RunSpan & StrategicFields & RunCosted & { trigger?: string };

	/** The words and the command that turn a host action on, for a line that says it is off. */
	export { enableCommand };

	/**
	 * The words, with a link, that name the tile on the Agents page that turns an agent on; a
	 * snippet, so it stays in a component while the gate it is given is $lib/agents' (S-0963).
	 */
	export { turnOnWords };
</script>

<script lang="ts" generics="R extends StrategicRun">
	// One page for every strategic agent (S-0947): the Orchestration, Planning, and Analysis pages and
	// each defined role's. Its header names the agent, says in a word how it stands (Off while its
	// block is turned off on the Agents page or its host action is off, as its tile there says, S-0963;
	// Held while the operator holds it stopped, Running while a run is under way, Idle otherwise),
	// holds the operator's controls, and says where the page reads from. A failed reload says so under
	// the header, above what was last shown. Its sections are tabs: Overview, with the host action,
	// which of the two is off, and the tile on the Agents page that turns it on, with the command that
	// turns the action on, the run under way with its stream, and the
	// sections a page adds; Runs, each past run with its cost and how it went, a page at a time in the
	// browser at the size kept for the session (S-0966), unless the page leaves it out; the tabs a
	// page adds; Settings, when the page has any; and Activity, the agent's log one
	// page at a time, or what the page gives in its place, as the assistant's its runs (S-0956). The selected
	// tab is kept in the address's ?tab=, so a reload or a shared link shows the same one. It holds
	// the sections and test IDs the pages had before it (S-0259, S-0228, S-0533, S-0785).
	import type { Snippet } from 'svelte';
	import { localTime } from '$lib/localtime';
	import { dollars } from '$lib/usage';
	import {
		currentRun,
		keptRunsPageSize,
		outcomeWord,
		pageList,
		pastRuns,
		type ActivityDocument,
		type ActivityEntry,
		type ActivityPage,
		type StrategicKind,
		type StreamRole
	} from '$lib/strategic';
	import ActivityLog from './ActivityLog.svelte';
	import AgentStream from './AgentStream.svelte';
	import LogText from './LogText.svelte';
	import RunsPager from './RunsPager.svelte';
	import Tabs from './Tabs.svelte';

	let {
		kind,
		title,
		intro,
		action,
		enabled,
		gate,
		held = false,
		on,
		activity,
		page,
		onpage,
		runs,
		stream,
		error = null,
		actionState,
		actions,
		settings,
		currentFields,
		runHead,
		runCells,
		entryExtra,
		beforeActivity,
		tabs = [],
		runsTab = true,
		activityPanel,
		children
	}: {
		/** The agent, in the page's words and as the prefix of its test IDs. */
		kind: StrategicKind;
		/** The agent's name, the page's heading. */
		title: string;
		/** A line under the heading, such as where the page reads from. */
		intro?: Snippet;
		/** The host action that has flai serve start it: plan, orchestrate, or analyze. */
		action: string;
		/** Whether that host action is on for the project. */
		enabled: boolean;
		/**
		 * How the agent stands as its tile on the Agents page says (agentGate), in place of enabled;
		 * without it, the host action alone decides, and the agent's own tile, kind, turns it on.
		 */
		gate?: AgentGate;
		/** Whether the operator holds the agent stopped (the orchestrator only). */
		held?: boolean;
		/** What the action's state says after "On:" while it is on. */
		on: string;
		/** The agent's activity document with one page of its entries, newest first. */
		activity: ActivityDocument;
		/** Which page of the log the activity holds. */
		page: ActivityPage;
		/** Asks for another page or page size of the log; the caller fetches it. */
		onpage: (asked: { page: number; size: number }) => void;
		/** Every run flai knows of, in any order. */
		runs: R[];
		/** Where the run under way's stream is read: AgentStream's story, and its plan or role. */
		stream: (run: R) => { story: string; plan?: boolean; role?: StreamRole };
		/** A reload that failed, said under the header above what was last shown. */
		error?: string | null;
		/** Said in place of the "On:" line while the action is on, such as the orchestrator held. */
		actionState?: Snippet;
		/** What the operator can have flai do, in the header. */
		actions?: Snippet;
		/** The agent's settings, the Settings tab, which shows only when they are given. */
		settings?: Snippet;
		/** dt/dd pairs of the run under way, before its agent and when it started. */
		currentFields?: Snippet<[R]>;
		/** th cells of the runs table, before when each run started. */
		runHead?: Snippet;
		/** td cells of a run, matching runHead. */
		runCells?: Snippet<[R]>;
		/** What an entry of the log shows after its items, duration, and cost. */
		entryExtra?: Snippet<[ActivityEntry]>;
		/** Sections of the Overview tab after the run under way. */
		beforeActivity?: Snippet;
		/** Further tabs, after Runs and before Settings and Activity. */
		tabs?: { id: string; label: string; panel: Snippet }[];
		/** Whether the Runs tab shows; a page whose Activity lists its runs leaves it out. */
		runsTab?: boolean;
		/** What the Activity tab shows in place of the log, for an agent that keeps no activity document. */
		activityPanel?: Snippet;
		/** Sections of the Overview tab after the rest. */
		children?: Snippet;
	} = $props();

	const current = $derived(currentRun(runs));
	const past = $derived(pastRuns(runs, activity.entries));
	/** The page of the past runs asked for; pageList holds it to the last page a shorter list has. */
	let runsAsked = $state({ page: 1, size: keptRunsPageSize() });
	const pastPage = $derived(pageList(past, runsAsked));
	const g = $derived(gate ?? agentGate(null, enabled, { name: kind, label: title }));

	/** How the agent stands, in a word, with what the word means. */
	const standing = $derived.by(() => {
		if (!g.on)
			return {
				word: 'Off',
				says:
					g.blockOff && g.actionOn
						? `the ${g.blockOff.label} is turned off on the Agents page`
						: `the ${action} host action is off`,
				hue: 'bg-warn-soft text-warn'
			};
		if (held)
			return {
				word: 'Held',
				says: `the operator holds the ${kind} stopped`,
				hue: 'bg-info-soft text-info'
			};
		if (current)
			return {
				word: 'Running',
				says: `${/^[aeiou]/.test(kind) ? 'an' : 'a'} ${kind} has run since ${localTime(current.started)}`,
				hue: 'bg-good-soft text-good-strong'
			};
		return {
			word: 'Idle',
			says: `the ${action} host action is on and no ${kind} is running`,
			hue: 'bg-raised text-muted'
		};
	});

	const sections = $derived([
		{ id: 'overview', label: 'Overview' },
		...(runsTab ? [{ id: 'runs', label: 'Runs' }] : []),
		...tabs.map(({ id, label }) => ({ id, label })),
		...(settings ? [{ id: 'settings', label: 'Settings' }] : []),
		{ id: 'activity', label: 'Activity' }
	]);

	const ended = (r: R) => (r.ended ? localTime(r.ended) : '—');
	const who = (r: R) => [r.harness, r.model].filter(Boolean).join(', ') || r.command;
	const cost = (c: number, estimated: boolean) => `${dollars(c)}${estimated ? ' (estimated)' : ''}`;
</script>

{#snippet enableCommand(name: string)}
	On the host, in the project, run
	<code class="rounded bg-ground px-1 text-ink">flai serve enable {name}</code>.
{/snippet}

<!-- where an agent that is off is turned on: its tile on the Agents page (S-0963) -->
{#snippet turnOnWords(at: AgentGate, hostAction: string)}
	Turn the {at.turnOn.label} on at
	<!-- eslint-disable svelte/no-navigation-without-resolve -- tileHref resolve()s the page; only the tile's hash is added -->
	<a class="underline" href={tileHref(at.turnOn.name)} data-testid="agents-tile-link"
		>its tile on the Agents page</a
	>{at.wakes ? `, which turns the ${hostAction} host action on too` : ''}.
	<!-- eslint-enable svelte/no-navigation-without-resolve -->
{/snippet}

{#snippet overview()}
	<div class="space-y-4">
		<section class="rounded border border-line bg-surface p-4" data-testid="{kind}-action">
			<h2 class="font-semibold text-ink">The {action} host action</h2>
			{#if !g.actionOn}
				<p class="mt-1 text-warn" data-testid="{kind}-action-off">
					Off: flai serve starts no {kind} for this project. {@render enableCommand(action)}
				</p>
			{/if}
			{#if g.blockOff}
				<p class="mt-1 text-warn" data-testid="{kind}-block-off">
					{#if g.actionOn}
						Off: the {g.blockOff.label} is turned off on the Agents page, so flai serve starts no {kind}
						for this project, though the {action} host action is on.
					{:else}
						The {g.blockOff.label} is turned off on the Agents page too.
					{/if}
				</p>
			{/if}
			{#if !g.on}
				<p class="mt-1" data-testid="{kind}-turn-on">{@render turnOnWords(g, action)}</p>
			{:else if actionState}
				{@render actionState()}
			{:else}
				<p class="mt-1" data-testid="{kind}-action-on">On: {on}</p>
			{/if}
		</section>

		<section class="rounded border border-line bg-surface p-4" data-testid="{kind}-current">
			<h2 class="font-semibold text-ink">Running now</h2>
			{#if current}
				{@const read = stream(current)}
				<dl class="mt-1 grid grid-cols-[max-content_1fr] gap-x-4 gap-y-0.5">
					{@render currentFields?.(current)}
					<dt class="text-muted">Agent</dt>
					<dd>{current.agent} ({who(current)})</dd>
					<dt class="text-muted">Started</dt>
					<dd>{localTime(current.started)}</dd>
					{#if current.trigger}
						<dt class="text-muted">Trigger</dt>
						<dd data-testid="{kind}-current-trigger">{current.trigger}</dd>
					{/if}
				</dl>
				<AgentStream
					story={read.story}
					plan={read.plan}
					role={read.role}
					started={current.started}
					log={current.log}
				/>
			{:else}
				<p class="mt-1 text-muted" data-testid="{kind}-current-none">No {kind} is running.</p>
			{/if}
		</section>

		{@render beforeActivity?.()}

		{@render children?.()}
	</div>
{/snippet}

{#snippet runsTable()}
	<section class="rounded border border-line bg-surface p-4" data-testid="{kind}-runs">
		<h2 class="font-semibold text-ink">Runs</h2>
		{#if past.length}
			<table class="mt-2 w-full text-left" data-testid="{kind}-runs-table">
				<thead class="text-muted">
					<tr>
						{@render runHead?.()}
						<th class="py-1 pr-4 font-normal">Started</th>
						<th class="py-1 pr-4 font-normal">Ended</th>
						<th class="py-1 pr-4 font-normal">Outcome</th>
						<th class="py-1 pr-4 font-normal">Cost</th>
						<th class="py-1 font-normal">Why</th>
					</tr>
				</thead>
				<tbody>
					<!-- two runs may start in the same second, so a run is keyed by its place -->
					{#each pastPage.items as { run, cost: c }, i (i)}
						<tr class="border-t border-line" data-testid="{kind}-run">
							{@render runCells?.(run)}
							<td class="py-1 pr-4 whitespace-nowrap">{localTime(run.started)}</td>
							<td class="py-1 pr-4 whitespace-nowrap">{ended(run)}</td>
							<td class="py-1 pr-4" data-testid="{kind}-run-outcome">{outcomeWord(run)}</td>
							<td class="py-1 pr-4" data-testid="{kind}-run-cost"
								>{c.count ? cost(c.cost, c.estimated) : '—'}</td
							>
							<td class="py-1 text-danger" data-testid="{kind}-run-why"
								><LogText text={run.why || run.error || ''} /></td
							>
						</tr>
					{/each}
				</tbody>
			</table>
			<RunsPager
				testid="{kind}-runs"
				page={pastPage.page}
				onpage={(asked) => (runsAsked = asked)}
			/>
		{:else}
			<p class="mt-1 text-muted" data-testid="{kind}-runs-none">
				flai serve has started no {kind} for this project.
			</p>
		{/if}
	</section>
{/snippet}

{#snippet panel(id: string)}
	{@const extra = tabs.find((t) => t.id === id)}
	{#if id === 'overview'}
		{@render overview()}
	{:else if id === 'runs'}
		{@render runsTable()}
	{:else if extra}
		{@render extra.panel()}
	{:else if id === 'settings' && settings}
		<div class="rounded border border-line bg-surface p-4" data-testid="{kind}-settings">
			{@render settings()}
		</div>
	{:else if id === 'activity' && activityPanel}
		{@render activityPanel()}
	{:else if id === 'activity'}
		<ActivityLog {kind} {activity} {page} {onpage} {entryExtra} />
	{/if}
{/snippet}

<div class="space-y-4 text-sm">
	<header data-testid="{kind}-header">
		<div class="flex flex-wrap items-center gap-3">
			<h1 class="text-2xl font-semibold">{title}</h1>
			<span
				class="rounded-full px-2 py-0.5 text-xs font-medium {standing.hue}"
				title={standing.says}
				data-testid="{kind}-state">{standing.word}</span
			>
		</div>
		{@render actions?.()}
		{#if intro}
			<div class="mt-2 text-muted" data-testid="{kind}-intro">{@render intro()}</div>
		{/if}
	</header>

	<!-- a reload that fails says so above what was last shown rather than in its place (S-0178) -->
	{#if error}
		<p class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
			{error}
		</p>
	{/if}

	<Tabs tabs={sections} label="{title} sections" testid="{kind}-tabs" {panel} />
</div>
