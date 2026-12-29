<script lang="ts">
	// Plan on an epic's or a story's page (S-0208): flai starts the planner for the item now, through
	// the plan host action. It shows only while the operator has that action on for the project, asked
	// again for each item and as the project changes, and says when the item's newest planner run has
	// not ended. What flai answered, the run or why it refused, goes to the page's notice, as the
	// page's other actions say theirs; what resolves a refusal, its buttons and any step kept to a
	// shell, shows here (I-0562).
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { follow, listen } from '$lib/events';
	import { localTime } from '$lib/localtime';
	import type { PlanRun } from '$lib/activity';
	import type { Action, RunEnd } from '$lib/actions';
	import { refusalSaid, type Refusal as RefusalData } from '$lib/refusal';
	import { SHELL_ONLY } from './Actions.svelte';
	import Refusal from './Refusal.svelte';

	let { id, onresult }: { id: string; onresult: (text: string) => void } = $props();
	let enabled = $state(false);
	let run = $state<PlanRun | null>(null);
	let starting = $state(false);
	/** What resolves flai's refusal of the last Plan of this item, drawn here beside the button. */
	let rest = $state<RefusalData | undefined>(undefined);

	async function ask(of: string) {
		try {
			const r = await api(`/api/items/${of}/plan`);
			if (!r.ok || of !== id) return;
			const body = (await r.json()) as { plan_enabled?: boolean; run?: PlanRun | null };
			enabled = body.plan_enabled === true;
			run = body.run ?? null;
		} catch {
			// keep what we had
		}
	}
	$effect(() => {
		run = null;
		rest = undefined;
		void ask(id);
	});
	// The planner writes the items it plans, and flai serve says when its run starts or ends.
	onMount(() => {
		const unfollow = follow(['item'], () => void ask(id));
		const unlisten = listen({ agent: (of) => of === id && void ask(id) });
		return () => {
			unfollow();
			unlisten();
		};
	});

	const going = $derived(!!run && !run.ended && !run.error);

	async function plan() {
		if (starting) return;
		starting = true;
		rest = undefined;
		const of = id;
		try {
			const r = await api(`/api/items/${of}/plan`, { method: 'POST' });
			const data = (await r.json().catch(() => ({}))) as Partial<PlanRun>;
			if (!r.ok) {
				const said = refusalSaid(data, r.statusText, SHELL_ONLY);
				onresult(said.text);
				if (of === id) rest = said.rest;
			} else
				onresult(
					`planner started for ${of} (pid ${data.pid})${data.log ? `; its output: ${data.log}` : ''}`
				);
		} catch (e) {
			onresult(`refused: ${e instanceof Error ? e.message : String(e)}`);
		}
		starting = false;
		await ask(id);
	}

	/** An action of the refusal's that passed may have turned plan on or started the planner. */
	function onActionEnded(_: Action, end: RunEnd) {
		if (end.state === 'passed') void ask(id);
	}
</script>

{#if enabled}
	<button
		type="button"
		class="rounded border border-line-strong px-2 py-1 text-xs hover:bg-raised disabled:opacity-60"
		onclick={plan}
		disabled={starting}
		data-testid="item-plan">{starting ? 'Planning…' : 'Plan'}</button
	>
	{#if going && run}
		<span class="self-center text-xs text-muted" data-testid="item-plan-running"
			>planner running since {localTime(run.started)}</span
		>
	{/if}
{/if}
{#if rest}
	<div class="basis-full"><Refusal refusal={rest} onEnded={onActionEnded} /></div>
{/if}
