<script lang="ts">
	// The board's epic filter (S-0869), beside the legend: None, then each epic the board offers.
	// Choosing an epic shows only its card and the stories and tasks of it; None shows every card
	// again. The choice is $lib/boardepic's, kept per browser; one no longer offered reads as None. It
	// shrinks to the width it is given, so a long title never widens a phone's page (S-0971).
	import { boardEpic, effectiveEpic, type BoardEpic, type EpicOption } from '$lib/boardepic.svelte';

	let { options, epic = boardEpic }: { options: EpicOption[]; epic?: BoardEpic } = $props();
	const current = $derived(effectiveEpic(epic.selected, options));
</script>

<label class="flex min-w-0 items-center gap-2 text-xs text-muted">
	epic
	<select
		class="min-w-0 cursor-pointer rounded border border-line-strong bg-surface px-1.5 py-0.5 text-xs text-ink"
		data-testid="epic-filter"
		value={current ?? ''}
		onchange={(e) => {
			const id = e.currentTarget.value;
			if (id) epic.set(id);
			else epic.clear();
		}}
	>
		<option value="">None</option>
		{#each options as o (o.id)}
			<option value={o.id}>{o.id} {o.title}</option>
		{/each}
	</select>
</label>
