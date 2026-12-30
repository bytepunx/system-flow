<script lang="ts">
	// The orchestrator's page (S-0228), the role page for the orchestrator (S-0420) on the shared agent
	// page (S-0947): its header names it, says whether it is off, held after the operator's Stop,
	// running, or idle, and holds its Stop and Start, which stand for the role page's: Stop ends the
	// run and holds it stopped, and Start lifts the hold, each through /api/orchestrator, saying what
	// flai answered, and the page is asked to load again. Both are disabled, saying why, while the
	// orchestrator is off: on only while its tile on the Agents page is (S-0963), while its block is
	// on there and the orchestrate host action is on; the line under them says which is off and links
	// the tile that turns it on, and, while the orchestrate host action is off, names it with a Turn
	// on (ADR-0402 § 4). Its Overview has whether the orchestrate host action is on, off with its
	// Turn on, or held; the run under way with its stream; and its last decisions, each with
	// its reason, the newest of its whole log whichever page of it is shown. Its runs, its settings,
	// and its log a page at a time are tabs.
	import { api } from '$lib/api';
	import { localTime } from '$lib/localtime';
	import type { OrchestratorAction, OrchestratorRun, OrchestratorView } from '$lib/strategic';
	import type { Snippet } from 'svelte';
	import { agentGate, type AgentTile } from '$lib/agents';
	import { turnOnWords } from './AgentPage.svelte';
	import HostActionNotice from './HostActionNotice.svelte';
	import LogText from './LogText.svelte';
	import type { Action, RunEnd } from '$lib/actions';
	import { refusalSaid, type Said } from '$lib/refusal';
	import { SHELL_ONLY } from './Actions.svelte';
	import Refusal from './Refusal.svelte';
	import RolePage, { roleWithRuns } from './RolePage.svelte';

	let {
		view,
		onchanged,
		onpage,
		error = null,
		settings,
		tiles = null
	}: {
		view: OrchestratorView;
		onchanged?: () => void;
		/** Asks for another page or page size of the log; the caller fetches it. */
		onpage: (asked: { page: number; size: number }) => void;
		/** A reload that failed, said under the header above what was last shown. */
		error?: string | null;
		/** The orchestrator's settings, the Settings tab (S-0533). */
		settings?: Snippet;
		/**
		 * The project's agents as the Agents page shows them (settingsTiles), so that the orchestrator is on
		 * only while its tile is (S-0963); null while not known, when its host action alone decides.
		 */
		tiles?: readonly AgentTile[] | null;
	} = $props();

	/** The orchestrator as the role page reads a role, from its file and from what the view says. */
	const role = $derived(
		roleWithRuns(
			{
				name: 'orchestrator',
				role: 'orchestrate',
				path: 'design/workflows/roles/orchestrator.md',
				item: [],
				trigger: ['asked', 'event', 'schedule'],
				action: { name: 'orchestrate', enabled: view.enabled },
				held: view.held
			},
			view.runs
		)
	);

	/** How the orchestrator stands as its tile on the Agents page says. */
	const gate = $derived(
		agentGate(tiles, view.enabled, { name: 'orchestrator', label: 'Orchestrator' })
	);

	let asking = $state<OrchestratorAction | null>(null);
	let said = $state<Said | null>(null);

	/** What flai did, as its journal words it (hostapi describeOrchestrate). */
	function done(action: OrchestratorAction, run: Partial<OrchestratorRun> | undefined): string {
		const agent = run?.agent ?? 'orchestrator';
		if (action === 'start')
			return `lifted the hold and started ${run?.command ?? 'the orchestrator'} as ${agent} (pid ${run?.pid})`;
		return run?.pid
			? `stopped the orchestrator ${agent} (pid ${run.pid}) and held it stopped`
			: `held the orchestrator ${agent} stopped`;
	}

	async function ask(action: OrchestratorAction) {
		if (asking) return;
		asking = action;
		said = null;
		try {
			const r = await api('/api/orchestrator', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ action })
			});
			const data = (await r.json().catch(() => ({}))) as {
				orchestrator?: Partial<OrchestratorRun>;
			};
			said = r.ok
				? { text: done(action, data.orchestrator) }
				: refusalSaid(data, r.statusText, SHELL_ONLY);
		} catch (err) {
			said = { text: `refused: ${err instanceof Error ? err.message : String(err)}` };
		}
		asking = null;
		onchanged?.();
	}

	/** An action of a refusal's that passed may have changed the role's state or started it. */
	function onActionEnded(_: Action, end: RunEnd) {
		if (end.state === 'passed') onchanged?.();
	}
</script>

{#snippet button(action: OrchestratorAction, label: string, disabled: boolean)}
	<button
		type="button"
		class="rounded border border-line-strong px-2 py-1 hover:bg-raised disabled:opacity-60"
		{disabled}
		onclick={() => void ask(action)}
		data-testid="orchestrator-{action}">{asking === action ? `${label}…` : label}</button
	>
{/snippet}

{#snippet controls()}
	<div class="mt-2 flex flex-wrap items-center gap-2">
		{#if !gate.on}
			{@render button('stop', 'Stop', true)}
			{@render button('start', 'Start', true)}
		{:else if view.held}
			{@render button('start', 'Start', asking !== null)}
		{:else if view.runs.length}
			{@render button('stop', 'Stop', asking !== null)}
		{/if}
	</div>
	{#if !gate.on}
		<p class="mt-2 text-muted" data-testid="orchestrator-controls-off">
			{#if !gate.actionOn}
				The orchestrate host action is off for this project, so flai serve runs no orchestrator to
				stop or start.
			{:else if gate.blockOff}
				The {gate.blockOff.label} is turned off on the Agents page, so flai serve runs no orchestrator
				to stop or start.
			{/if}
			{@render turnOnWords(gate, 'orchestrate')}
		</p>
		{#if !gate.actionOn}
			<div class="mt-1"><HostActionNotice action="orchestrate" onturnedon={onchanged} /></div>
		{/if}
	{/if}
	{#if said}
		<p class="mt-2" role="status" data-testid="orchestrator-said"><LogText text={said.text} /></p>
		{#if said.rest}
			<div class="mt-1"><Refusal refusal={said.rest} onEnded={onActionEnded} /></div>
		{/if}
	{/if}
{/snippet}

{#snippet lastDecisions()}
	<section class="rounded border border-line bg-surface p-4" data-testid="orchestrator-decisions">
		<h2 class="font-semibold text-ink">Last decisions</h2>
		{#if view.decisions.length}
			<ol class="mt-1 space-y-1">
				{#each view.decisions as d (d.at + d.summary)}
					<li data-testid="orchestrator-decision">
						<span class="font-mono text-xs text-muted">{localTime(d.at)}</span>
						<span data-testid="orchestrator-decision-summary"><LogText text={d.summary} /></span>
					</li>
				{/each}
			</ol>
		{:else}
			<p class="mt-1 text-muted" data-testid="orchestrator-decisions-none">
				The orchestrator has decided nothing yet.
			</p>
		{/if}
	</section>
{/snippet}

{#snippet intro()}
	Read from <code>{view.activity.path}</code> and from what flai serve knows of the orchestrator's runs.
{/snippet}

<RolePage
	{role}
	activity={view.activity}
	{onchanged}
	title="Orchestrator"
	{intro}
	page={view.activity_page}
	{onpage}
	{error}
	actions={controls}
	{settings}
	beforeActivity={lastDecisions}
	{tiles}
/>
