<script lang="ts">
	// The planner's page (S-0259), the role page for the planner (S-0420) on the shared agent page
	// (S-0947): its header names it, says whether it is off, running, or idle, and holds a form that
	// asks flai serve to plan an epic or a story. What flai answered the form is said in its status
	// line, as PlanAction words it, and the page is asked to load again. The form is its own and
	// stands for the role page's Run, which it does not show. Its Overview has whether the plan host
	// action is on, with its Turn on while it is off, and the run under way with its item and its
	// stream; its runs, each with its item and what it cost and how it went, its settings, and its
	// log a page at a time are tabs; the rest is the role page's. The planner is on only while its
	// tile on the Agents page is (S-0963): while its block is on there and the plan host action is
	// on. While it is off, the form is disabled, says which of the two is off, and links the tile
	// that turns it on; while the plan host action is off, it names it with a Turn on (ADR-0402
	// § 4), and the page loads again once that passes.
	import { api } from '$lib/api';
	import type { PlanRun } from '$lib/activity';
	import type { PlannerView } from '$lib/planner';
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
		onplanned,
		onpage,
		error = null,
		settings,
		tiles = null
	}: {
		view: PlannerView;
		onplanned?: () => void;
		/** Asks for another page or page size of the log; the caller fetches it. */
		onpage: (asked: { page: number; size: number }) => void;
		/** A reload that failed, said under the header above what was last shown. */
		error?: string | null;
		/** The planner's settings, the Settings tab (S-0533). */
		settings?: Snippet;
		/**
		 * The project's agents as the Agents page shows them (settingsTiles), so that the planner is on
		 * only while its tile is (S-0963); null while not known, when its host action alone decides.
		 */
		tiles?: readonly AgentTile[] | null;
	} = $props();

	/** The planner as the role page reads a role, from its file and from what the view says. */
	const role = $derived(
		roleWithRuns(
			{
				name: 'planner',
				role: 'plan',
				path: 'design/workflows/roles/planner.md',
				item: ['epic', 'story'],
				trigger: ['asked', 'event', 'schedule'],
				action: { name: 'plan', enabled: view.plan_enabled },
				held: false
			},
			view.runs
		)
	);

	/** How the planner stands as its tile on the Agents page says. */
	const gate = $derived(agentGate(tiles, view.plan_enabled, { name: 'planner', label: 'Planner' }));

	let id = $state('');
	let said = $state<Said | null>(null);
	let planning = $state(false);

	const ITEM_ID = /^[ES]-\d+$/;

	async function plan(e: SubmitEvent) {
		e.preventDefault();
		if (planning) return;
		const of = id.trim().toUpperCase();
		if (!ITEM_ID.test(of)) {
			said = {
				text: `${of || 'nothing'} is not an epic's or a story's ID; give one such as E-0001 or S-0001`
			};
			return;
		}
		planning = true;
		said = null;
		try {
			const r = await api(`/api/items/${of}/plan`, { method: 'POST' });
			const data = (await r.json().catch(() => ({}))) as Partial<PlanRun>;
			said = r.ok
				? {
						text: `planner started for ${of} (pid ${data.pid})${data.log ? `; its output: ${data.log}` : ''}`
					}
				: refusalSaid(data, r.statusText, SHELL_ONLY);
		} catch (err) {
			said = { text: `refused: ${err instanceof Error ? err.message : String(err)}` };
		}
		planning = false;
		onplanned?.();
	}

	/** An action of a refusal's that passed may have changed the role's state or started it. */
	function onActionEnded(_: Action, end: RunEnd) {
		if (end.state === 'passed') onplanned?.();
	}
</script>

{#snippet intro()}
	Read from <code>{view.activity.path}</code> and from what flai serve knows of the planner's runs.
{/snippet}

<!-- in the header, in place of the role page's Run -->
{#snippet planForm()}
	<div class="mt-2" data-testid="planner-ask">
		<form class="flex flex-wrap items-center gap-2" onsubmit={plan} data-testid="planner-form">
			<label class="text-muted" for="planner-id">Plan an epic or a story</label>
			<input
				id="planner-id"
				class="w-40 rounded border border-line-strong bg-surface px-2 py-1 font-mono"
				placeholder="E-0001 or S-0001"
				bind:value={id}
				disabled={!gate.on}
				data-testid="planner-id"
			/>
			<button
				type="submit"
				class="rounded border border-line-strong px-2 py-1 hover:bg-raised disabled:opacity-60"
				disabled={!gate.on || planning}
				data-testid="planner-plan">{planning ? 'Planning…' : 'Plan'}</button
			>
		</form>
		{#if !gate.on}
			<p class="mt-2 text-muted" data-testid="planner-form-off">
				{#if !gate.actionOn}
					The plan host action is off for this project, so flai serve cannot plan here.
				{:else if gate.blockOff}
					The {gate.blockOff.label} is turned off on the Agents page, so flai serve cannot plan here.
				{/if}
				{@render turnOnWords(gate, 'plan')}
			</p>
			{#if !gate.actionOn}
				<div class="mt-1"><HostActionNotice action="plan" onturnedon={onplanned} /></div>
			{/if}
		{/if}
		{#if said}
			<p class="mt-2" role="status" data-testid="planner-said"><LogText text={said.text} /></p>
			{#if said.rest}
				<div class="mt-1"><Refusal refusal={said.rest} onEnded={onActionEnded} /></div>
			{/if}
		{/if}
	</div>
{/snippet}

<RolePage
	{role}
	activity={view.activity}
	onchanged={onplanned}
	title="Planner"
	{intro}
	page={view.activity_page}
	{onpage}
	{error}
	on="flai serve starts the planner when you ask."
	actions={planForm}
	{settings}
	{tiles}
/>
