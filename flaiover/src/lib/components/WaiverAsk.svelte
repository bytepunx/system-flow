<script lang="ts">
	// What a thread asks the operator to waive (S-1075, ADR-0408): each criterion as its story has it
	// now, ticked, waived by whom and why, reworded or removed since, or neither ticked nor waived.
	// While one is neither, the action threads.list serves waives those, with the thread as the
	// reason; a waiver in the operator's own words is given on the story's page, which it links. A
	// criterion's words, a waiver's reason, and a read error link the artifact IDs they name, through
	// LogText (S-1083).
	import { resolve } from '$app/paths';
	import { actionsOf } from '$lib/actions';
	import { localTime } from '$lib/localtime';
	import type { WaiverAsk } from '$lib/waivers';
	import Actions from './Actions.svelte';
	import LogText from './LogText.svelte';

	let {
		ask,
		writable = true,
		here = false,
		onWaived = () => {}
	}: {
		ask: WaiverAsk;
		/** Whether the operator can waive from here; false draws no button. */
		writable?: boolean;
		/** Whether this is the story's own page, which is then not linked. */
		here?: boolean;
		/** Told once the waiving passed. */
		onWaived?: () => void;
	} = $props();

	const actions = $derived(writable ? actionsOf(ask.actions) : []);
</script>

<div class="mt-2 rounded border border-line bg-raised p-2 text-xs" data-testid="waiver-ask">
	<p class="text-muted">
		Asks you to waive, of
		{#if here}{ask.story}{:else}<a
				class="underline"
				href={resolve('/items/[id]', { id: ask.story })}>{ask.story}</a
			>{/if}:
	</p>
	<ul class="mt-1 space-y-1">
		{#each ask.criteria as c (c.text)}
			<li data-criterion={c.n}>
				<span class="break-words">{c.n ? `${c.n}. ` : ''}<LogText text={c.text} /></span>
				{#if ask.error}
					<span class="text-muted">Its state is unknown.</span>
				{:else if !c.n}
					<span class="text-muted">Reworded or removed since.</span>
				{:else if c.ticked}
					<span class="text-good">Ticked.</span>
				{:else if c.waived}
					<span class="text-warn">Waived</span> by {c.waived.by} on {localTime(c.waived.at)}:
					<span class="break-words"><LogText text={c.waived.reason} /></span>
				{:else}
					<span class="text-danger">Neither ticked nor waived.</span>
				{/if}
			</li>
		{/each}
	</ul>
	{#if ask.error}<p class="mt-1 text-danger">
			The story could not be read: <LogText text={ask.error} />
		</p>{/if}
	{#if actions.length}
		<div class="mt-2">
			<Actions {actions} onEnded={(_, end) => end.state === 'passed' && onWaived()} />
		</div>
		{#if !here}
			<p class="mt-1 text-muted">
				To give a reason of your own, waive on
				<a class="underline" href={resolve('/items/[id]', { id: ask.story })}>{ask.story}'s page</a
				>.
			</p>
		{/if}
	{/if}
</div>
