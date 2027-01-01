<script lang="ts">
	// The waiver of one unticked criterion (S-0969, ADR-0379): a criterion left unticked holds a
	// story's move to review and its acceptance unless it was waived (ADR-0406). It says who waived
	// it, when, on which thread when the delegate did (ADR-0433 §5), and why, or that nobody has, and
	// where the story can be written, waives it for a reason given here or ends the waiver. flai
	// records what is written here as the operator's and commits it. onchange
	// has the page read the story again, told whether flai wrote the change; a refusal stays here.
	import { api } from '$lib/api';
	import { localTime } from '$lib/localtime';
	import { criteriaOf } from '$lib/review';
	import type { OpenCriterion } from '$lib/waivers';
	import IdLink from './IdLink.svelte';
	import LogText from './LogText.svelte';

	let {
		story,
		criterion,
		writable,
		onchange = () => {}
	}: {
		story: string;
		criterion: OpenCriterion;
		writable: boolean;
		onchange?: (written: boolean) => void | Promise<void>;
	} = $props();

	let asking = $state(false);
	let reason = $state('');
	let busy = $state(false);
	let error = $state<string | null>(null);
	const waiver = $derived(criterion.waiver);
	const BUTTON =
		'rounded border border-line-strong px-2 py-0.5 text-xs hover:bg-raised disabled:opacity-60';

	/** Waives the criterion, or ends its waiver, on the story as it is now: the number is sent only
	 * while it still names the criterion shown. */
	async function write(change: Record<string, unknown>) {
		if (busy) return;
		busy = true;
		error = null;
		let written = false;
		try {
			const shown = await api(`/api/items/${story}/edit`);
			const view = await shown.json().catch(() => ({}));
			if (!shown.ok) throw new Error(view.error ?? shown.statusText);
			if (criteriaOf(view.body ?? '')[criterion.n - 1]?.text !== criterion.text)
				throw new Error(`criterion ${criterion.n} changed meanwhile; the story was read again`);
			const r = await api(`/api/items/${story}/criteria`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ hash: view.hash, ...change })
			});
			if (!r.ok) throw new Error((await r.json().catch(() => ({}))).error ?? r.statusText);
			written = true;
			asking = false;
			reason = '';
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
		busy = false;
		await onchange(written);
	}
	function waive(event: SubmitEvent) {
		event.preventDefault();
		if (reason.trim()) void write({ waive: [criterion.n], reason: reason.trim() });
	}
</script>

<div class="text-xs" data-testid="criterion-waiver">
	{#if waiver}
		<p>
			<span class="text-warn">Waived</span> by {waiver.by} on {localTime(
				waiver.at
			)}{#if waiver.thread}, on
				<IdLink id={waiver.thread} />{/if}:
			<span class="break-words"><LogText text={waiver.reason} /></span>
		</p>
	{:else}
		<p class="text-danger">Neither ticked nor waived.</p>
	{/if}
	{#if writable}
		{#if asking}
			<form class="mt-1 flex flex-wrap items-center gap-2" onsubmit={waive}>
				<label class="flex min-w-0 grow items-center gap-2">
					<span class="text-muted">Reason</span>
					<input
						type="text"
						class="min-w-0 grow rounded border border-line-strong bg-surface px-2 py-0.5"
						bind:value={reason}
						placeholder="why the story may be accepted without it"
						data-testid="waiver-reason"
					/>
				</label>
				<button type="submit" class={BUTTON} disabled={busy || !reason.trim()}
					>{busy ? 'Waiving…' : 'Waive'}</button
				>
				<button type="button" class={BUTTON} onclick={() => (asking = false)}>Cancel</button>
			</form>
		{:else}
			<div class="mt-1 flex gap-2">
				<button
					type="button"
					class={BUTTON}
					disabled={busy}
					aria-label="{waiver ? 'Change the waiver of' : 'Waive'} criterion {criterion.n}"
					onclick={() => {
						reason = waiver?.reason ?? '';
						asking = true;
					}}>{waiver ? 'Change reason…' : 'Waive…'}</button
				>
				{#if waiver}
					<button
						type="button"
						class={BUTTON}
						disabled={busy}
						aria-label="End the waiver of criterion {criterion.n}"
						onclick={() => write({ unwaive: [criterion.n] })}>End waiver</button
					>
				{/if}
			</div>
		{/if}
	{/if}
	{#if error}<p class="mt-1 text-danger" role="alert">refused: <LogText text={error} /></p>{/if}
</div>
